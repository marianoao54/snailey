package auth

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
	"github.com/marianop/snailey-walker-rewards/backend/internal/notifications"
)

type Handler struct {
	queries  *db.Queries
	tokenSvc *TokenService
	otpSvc   *OTPService
	emailSvc *notifications.EmailService
	waSvc    *notifications.WhatsAppService
	validate *validator.Validate
}

func NewHandler(
	queries *db.Queries,
	tokenSvc *TokenService,
	otpSvc *OTPService,
	emailSvc *notifications.EmailService,
	waSvc *notifications.WhatsAppService,
) *Handler {
	return &Handler{
		queries:  queries,
		tokenSvc: tokenSvc,
		otpSvc:   otpSvc,
		emailSvc: emailSvc,
		waSvc:    waSvc,
		validate: validator.New(),
	}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/request-otp", h.RequestOTP)
	r.Post("/verify-otp", h.VerifyOTP)
	r.Get("/.well-known/jwks.json", h.JWKS)

	r.Group(func(r chi.Router) {
		r.Use(AuthMiddleware(h.tokenSvc))
		r.Post("/register", h.Register)
		r.Post("/refresh", h.Refresh)

		r.Group(func(r chi.Router) {
			r.Use(RequireCustomer)
			r.Get("/me", h.Me)
			r.Put("/me/fcm", h.UpdateFCM)
			r.Get("/qr", h.GenerateQR)
		})
	})
}

type QRResponse struct {
	QRToken string `json:"qr_token"`
}

func (h *Handler) GenerateQR(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(ClaimsContextKey).(*CustomClaims)
	if !ok || claims.CustomerID == nil {
		httperr.RespondError(w, httperr.ErrUnauthorized, "UNAUTHORIZED", "Customer required", http.StatusUnauthorized)
		return
	}

	token, err := h.tokenSvc.GenerateQRToken(*claims.CustomerID)
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to generate QR", http.StatusInternalServerError)
		return
	}

	httperr.RespondJSON(w, http.StatusOK, QRResponse{QRToken: token})
}

func (h *Handler) RequestOTP(w http.ResponseWriter, r *http.Request) {
	var payload RequestOTPPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}
	if err := h.validate.Struct(payload); err != nil {
		httperr.RespondError(w, err, "VALIDATION_FAILED", err.Error(), http.StatusBadRequest)
		return
	}

	code, hash, err := h.otpSvc.GenerateCode()
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to generate OTP", http.StatusInternalServerError)
		return
	}

	id, _ := uuid.NewV7()
	_, err = h.queries.CreateOTP(r.Context(), db.CreateOTPParams{
		ID:        id,
		Phone:     payload.Phone,
		CodeHash:  hash,
		Purpose:   "login",
		ExpiresAt: time.Now().Add(5 * time.Minute),
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to save OTP", http.StatusInternalServerError)
		return
	}

	// Try WA first, fallback email
	err = h.waSvc.SendOTP(r.Context(), payload.Phone, code)
	if err != nil {
		// Try email fallback if customer exists and has email
		cust, errCust := h.queries.GetCustomerByPhone(r.Context(), payload.Phone)
		if errCust == nil && cust.Email.Valid {
			_ = h.emailSvc.SendOTP(r.Context(), cust.Email.String, code)
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	var payload VerifyOTPPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}
	if err := h.validate.Struct(payload); err != nil {
		httperr.RespondError(w, err, "VALIDATION_FAILED", err.Error(), http.StatusBadRequest)
		return
	}

	otp, err := h.queries.GetLatestOTP(r.Context(), db.GetLatestOTPParams{
		Phone:   payload.Phone,
		Purpose: "login",
	})
	if err != nil {
		httperr.RespondError(w, err, "INVALID_OTP", "El código es incorrecto o expiró", http.StatusBadRequest)
		return
	}

	if otp.ConsumedAt.Valid || time.Now().After(otp.ExpiresAt) || otp.Attempts >= 5 {
		httperr.RespondError(w, nil, "INVALID_OTP", "El código expiró", http.StatusBadRequest)
		return
	}

	_ = h.queries.IncrementOTPAttempts(r.Context(), otp.ID)

	if !h.otpSvc.VerifyCode(payload.Code, otp.CodeHash) {
		httperr.RespondError(w, nil, "INVALID_OTP", "El código es incorrecto", http.StatusBadRequest)
		return
	}

	_ = h.queries.ConsumeOTP(r.Context(), otp.ID)

	// Check if customer exists
	cust, err := h.queries.GetCustomerByPhone(r.Context(), payload.Phone)
	if err != nil {
		// New customer -> return registration token
		regToken, _ := h.tokenSvc.GenerateRegistrationToken(payload.Phone)
		httperr.RespondJSON(w, http.StatusOK, VerifyOTPResponse{
			RegistrationToken: regToken,
			IsNew:             true,
		})
		return
	}

	// Existing customer
	access, _ := h.tokenSvc.GenerateCustomerToken(cust.ID)
	refresh, _ := h.tokenSvc.GenerateRefreshToken()
	httperr.RespondJSON(w, http.StatusOK, VerifyOTPResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		Customer:     cust,
		IsNew:        false,
	})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(ClaimsContextKey).(*CustomClaims)
	if !ok || !claims.IsNew {
		httperr.RespondError(w, httperr.ErrUnauthorized, "UNAUTHORIZED", "Registration token required", http.StatusUnauthorized)
		return
	}

	var payload RegisterPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}
	if err := h.validate.Struct(payload); err != nil {
		httperr.RespondError(w, err, "VALIDATION_FAILED", err.Error(), http.StatusBadRequest)
		return
	}

	id, _ := uuid.NewV7()

	email := sql.NullString{String: payload.Email, Valid: payload.Email != ""}
	// TODO: parse birthday

	cust, err := h.queries.CreateCustomer(r.Context(), db.CreateCustomerParams{
		ID:        id,
		Phone:     claims.Subject,
		Email:     email,
		FirstName: payload.FirstName,
		LastName:  sql.NullString{String: payload.LastName, Valid: payload.LastName != ""},
		Locale:    "es_AR",
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to create customer", http.StatusInternalServerError)
		return
	}

	access, _ := h.tokenSvc.GenerateCustomerToken(cust.ID)
	refresh, _ := h.tokenSvc.GenerateRefreshToken()

	httperr.RespondJSON(w, http.StatusOK, RegisterResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		Customer:     cust,
	})
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	// Simple stub for MVP
	httperr.RespondJSON(w, http.StatusOK, map[string]string{"access_token": "new_token"})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(ClaimsContextKey).(*CustomClaims)
	cust, err := h.queries.GetCustomerByID(r.Context(), *claims.CustomerID)
	if err != nil {
		httperr.RespondError(w, err, "NOT_FOUND", "Customer not found", http.StatusNotFound)
		return
	}
	httperr.RespondJSON(w, http.StatusOK, cust)
}

func (h *Handler) JWKS(w http.ResponseWriter, r *http.Request) {
	httperr.RespondJSON(w, http.StatusOK, h.tokenSvc.JWKS())
}

func (h *Handler) UpdateFCM(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(ClaimsContextKey).(*CustomClaims)
	
	var payload struct {
		FCMToken string `json:"fcm_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}

	err := h.queries.UpdateCustomerFCMToken(r.Context(), db.UpdateCustomerFCMTokenParams{
		ID:       *claims.CustomerID,
		FcmToken: sql.NullString{String: payload.FCMToken, Valid: payload.FCMToken != ""},
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to update FCM token", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
