package auth

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
	"github.com/marianop/snailey-walker-rewards/backend/internal/notifications"
	"github.com/marianop/snailey-walker-rewards/backend/internal/nulls"
	"github.com/rs/zerolog/log"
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
	// Public routes (no auth required)
	r.Post("/request-otp", h.RequestOTP)
	r.Post("/verify-otp", h.VerifyOTP)
	r.Post("/refresh", h.Refresh) // refresh token is in body, not Bearer JWT
	r.Get("/.well-known/jwks.json", h.JWKS)

	// Routes requiring a valid JWT
	r.Group(func(r chi.Router) {
		r.Use(AuthMiddleware(h.tokenSvc))
		r.Post("/register", h.Register)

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
	refreshPlain, err := h.issueAndPersistRefreshToken(r, &cust.ID, nil)
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to create session", http.StatusInternalServerError)
		return
	}
	httperr.RespondJSON(w, http.StatusOK, VerifyOTPResponse{
		AccessToken:  access,
		RefreshToken: refreshPlain,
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

	email := nulls.NewNullString(payload.Email)
	// TODO: parse birthday

	cust, err := h.queries.CreateCustomer(r.Context(), db.CreateCustomerParams{
		ID:        id,
		Phone:     claims.Subject,
		Email:     email,
		FirstName: payload.FirstName,
		LastName:  nulls.NewNullString(payload.LastName),
		Locale:    "es_AR",
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to create customer", http.StatusInternalServerError)
		return
	}

	access, _ := h.tokenSvc.GenerateCustomerToken(cust.ID)
	refreshPlain, err := h.issueAndPersistRefreshToken(r, &cust.ID, nil)
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to create session", http.StatusInternalServerError)
		return
	}

	httperr.RespondJSON(w, http.StatusOK, RegisterResponse{
		AccessToken:  access,
		RefreshToken: refreshPlain,
		Customer:     cust,
	})
}

// refreshTokenTTL returns the configured TTL for refresh tokens.
// Default: 720h (30 days) per spec §10.
func refreshTokenTTL() time.Duration {
	if v := os.Getenv("REFRESH_TOKEN_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return 720 * time.Hour
}

// issueAndPersistRefreshToken generates a refresh token, hashes it, persists to DB,
// and returns the plaintext for the client. Exactly one of customerID or adminID must be non-nil.
func (h *Handler) issueAndPersistRefreshToken(r *http.Request, customerID *uuid.UUID, adminID *uuid.UUID) (string, error) {
	plaintext, err := h.tokenSvc.GenerateRefreshToken()
	if err != nil {
		return "", err
	}
	hash := HashRefreshToken(plaintext)

	id, _ := uuid.NewV7()
	now := time.Now()

	var custID nulls.NullUUID
	var admID nulls.NullUUID
	if customerID != nil {
		custID = nulls.NewNullUUID(*customerID)
	}
	if adminID != nil {
		admID = nulls.NewNullUUID(*adminID)
	}

	_, err = h.queries.CreateRefreshToken(r.Context(), db.CreateRefreshTokenParams{
		ID:         id,
		TokenHash:  hash,
		CustomerID: custID,
		AdminID:    admID,
		IssuedAt:   now,
		ExpiresAt:  now.Add(refreshTokenTTL()),
		UserAgent:  nulls.NewNullString(r.UserAgent()),
		IpAddress:  nulls.NewNullString(r.RemoteAddr),
	})
	if err != nil {
		return "", err
	}
	return plaintext, nil
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var payload RefreshPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}
	if err := h.validate.Struct(payload); err != nil {
		httperr.RespondError(w, err, "VALIDATION_FAILED", err.Error(), http.StatusBadRequest)
		return
	}

	hash := HashRefreshToken(payload.RefreshToken)

	// 1. Try to find an active (non-revoked, non-expired) token
	oldToken, err := h.queries.GetActiveRefreshTokenByHash(r.Context(), hash)
	if err != nil {
		if err == sql.ErrNoRows {
			// Token not found as active — check if it was ever issued (reuse detection)
			h.handleInactiveRefreshToken(w, r, hash)
			return
		}
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Database error", http.StatusInternalServerError)
		return
	}

	// 2. Generate new refresh token first (so rotated_to_id FK target exists)
	newPlaintext, err := h.tokenSvc.GenerateRefreshToken()
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to generate token", http.StatusInternalServerError)
		return
	}
	newHash := HashRefreshToken(newPlaintext)
	newTokenID, _ := uuid.NewV7()
	now := time.Now()

	// 3. Generate new access token
	var accessToken string

	if oldToken.CustomerID.Valid {
		cid := oldToken.CustomerID.UUID
		accessToken, _ = h.tokenSvc.GenerateCustomerToken(cid)
	} else if oldToken.AdminID.Valid {
		aid := oldToken.AdminID.UUID
		admin, adminErr := h.queries.GetAdminByID(r.Context(), aid)
		role := "staff"
		if adminErr == nil {
			role = admin.Role
		}
		accessToken, _ = h.tokenSvc.GenerateAdminToken(aid, role)
	}

	// 4. Persist new refresh token (FK target must exist before RotateRefreshToken sets rotated_to_id)
	_, err = h.queries.CreateRefreshToken(r.Context(), db.CreateRefreshTokenParams{
		ID:         newTokenID,
		TokenHash:  newHash,
		CustomerID: oldToken.CustomerID,
		AdminID:    oldToken.AdminID,
		IssuedAt:   now,
		ExpiresAt:  now.Add(refreshTokenTTL()),
		UserAgent:  nulls.NewNullString(r.UserAgent()),
		IpAddress:  nulls.NewNullString(r.RemoteAddr),
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to persist token", http.StatusInternalServerError)
		return
	}

	// 5. Attempt rotation — WHERE revoked_at IS NULL serializes concurrent requests
	rowsAffected, err := h.queries.RotateRefreshToken(r.Context(), db.RotateRefreshTokenParams{
		ID:          oldToken.ID,
		RotatedToID: nulls.NewNullUUID(newTokenID),
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to rotate token", http.StatusInternalServerError)
		return
	}
	if rowsAffected == 0 {
		// Another concurrent request already rotated this token — not theft, just a race.
		// The new token we just created is orphaned — revoke it immediately.
		_, _ = h.queries.RotateRefreshToken(r.Context(), db.RotateRefreshTokenParams{
			ID:          newTokenID,
			RotatedToID: nulls.NullUUID{}, // no successor
		})
		httperr.RespondError(w, nil, "TOKEN_ALREADY_ROTATED", "Token ya fue rotado, volvé a iniciar sesión", http.StatusUnauthorized)
		return
	}

	httperr.RespondJSON(w, http.StatusOK, RefreshResponse{
		AccessToken:  accessToken,
		RefreshToken: newPlaintext,
		ExpiresIn:    900, // 15 minutes
	})
}

// handleInactiveRefreshToken checks whether a token was revoked (potential theft)
// or simply never existed.
func (h *Handler) handleInactiveRefreshToken(w http.ResponseWriter, r *http.Request, hash string) {
	old, err := h.queries.GetRefreshTokenByHashIncludingRevoked(r.Context(), hash)
	if err != nil {
		// Token never existed at all
		httperr.RespondError(w, nil, "INVALID_REFRESH_TOKEN", "Token inválido", http.StatusUnauthorized)
		return
	}

	// Token exists but is revoked — this is potential token theft.
	// Revoke ALL tokens for the affected subject.
	if old.CustomerID.Valid {
		log.Warn().Str("customer_id", old.CustomerID.UUID.String()).Msg("refresh token reuse detected — revoking all customer tokens")
		_ = h.queries.RevokeAllRefreshTokensForCustomer(r.Context(), old.CustomerID)
	} else if old.AdminID.Valid {
		log.Warn().Str("admin_id", old.AdminID.UUID.String()).Msg("refresh token reuse detected — revoking all admin tokens")
		_ = h.queries.RevokeAllRefreshTokensForAdmin(r.Context(), old.AdminID)
	}

	httperr.RespondError(w, nil, "REFRESH_TOKEN_REUSED", "Sesión comprometida — todas las sesiones fueron revocadas", http.StatusUnauthorized)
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
		FcmToken: nulls.NewNullString(payload.FCMToken),
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to update FCM token", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
