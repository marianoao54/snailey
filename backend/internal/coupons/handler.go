package coupons

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/auth"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
	"github.com/sqlc-dev/pqtype"
)

type Handler struct {
	queries  *db.Queries
	tokenSvc *auth.TokenService
	validate *validator.Validate
}

func NewHandler(queries *db.Queries, tokenSvc *auth.TokenService) *Handler {
	return &Handler{
		queries:  queries,
		tokenSvc: tokenSvc,
		validate: validator.New(),
	}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireCustomer)
		r.Get("/coupons", h.ListMyCoupons)
	})
}

func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Post("/", h.AdminIssueCoupon)
	r.Post("/validate", h.AdminValidateCoupon)
}

// ----------------------------------------------------------------------------
// Customer Routes
// ----------------------------------------------------------------------------

func (h *Handler) ListMyCoupons(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(auth.ClaimsContextKey).(*auth.CustomClaims)

	coupons, err := h.queries.ListCustomerCoupons(r.Context(), *claims.CustomerID)
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to list coupons", http.StatusInternalServerError)
		return
	}

	// We might need to generate a short-lived QR code or use the static qr_token
	// The frontend will render the qr_token as a QR code or barcode
	httperr.RespondJSON(w, http.StatusOK, coupons)
}

// ----------------------------------------------------------------------------
// Admin Routes
// ----------------------------------------------------------------------------

type IssueCouponPayload struct {
	CustomerID string `json:"customer_id" validate:"required"`
	RewardType string `json:"reward_type" validate:"required"` // "manual", "birthday", etc.
	DaysValid  int    `json:"days_valid" validate:"required"`
}

func (h *Handler) AdminIssueCoupon(w http.ResponseWriter, r *http.Request) {
	var payload IssueCouponPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}
	if err := h.validate.Struct(payload); err != nil {
		httperr.RespondError(w, err, "VALIDATION_FAILED", err.Error(), http.StatusBadRequest)
		return
	}

	custID, err := uuid.Parse(payload.CustomerID)
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid customer ID format", http.StatusBadRequest)
		return
	}

	// Verify customer exists
	if _, err := h.queries.GetCustomerByID(r.Context(), custID); err != nil {
		httperr.RespondError(w, err, "NOT_FOUND", "Customer not found", http.StatusNotFound)
		return
	}

	id, _ := uuid.NewV7()
	qrToken := uuid.New().String()

	coupon, err := h.queries.CreateCoupon(r.Context(), db.CreateCouponParams{
		ID:         id,
		CustomerID: custID,
		RewardType: payload.RewardType,
		QrToken:    qrToken,
		Status:     "active",
		ExpiresAt:  time.Now().Add(time.Duration(payload.DaysValid) * 24 * time.Hour),
	})

	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to issue coupon", http.StatusInternalServerError)
		return
	}

	// Also insert a notification job for this coupon? We can queue it via DB
	jobID, _ := uuid.NewV7()
	payloadJSON, _ := json.Marshal(map[string]string{
		"coupon_id":   coupon.ID.String(),
		"reward_type": payload.RewardType,
	})
	_, _ = h.queries.CreateNotificationJob(r.Context(), db.CreateNotificationJobParams{
		ID:          jobID,
		CustomerID:  uuid.NullUUID{UUID: custID, Valid: true},
		JobType:     "coupon_issued", // Let worker handle this
		Payload:     pqtype.NullRawMessage{RawMessage: payloadJSON, Valid: true},
		ScheduledAt: time.Now(),
	})

	httperr.RespondJSON(w, http.StatusOK, coupon)
}

type ValidateCouponPayload struct {
	QRToken string `json:"qr_token" validate:"required"`
}

func (h *Handler) AdminValidateCoupon(w http.ResponseWriter, r *http.Request) {
	adminClaims := r.Context().Value(auth.ClaimsContextKey).(*auth.CustomClaims)

	var payload ValidateCouponPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}
	if err := h.validate.Struct(payload); err != nil {
		httperr.RespondError(w, err, "VALIDATION_FAILED", err.Error(), http.StatusBadRequest)
		return
	}

	// Find active coupon
	coupon, err := h.queries.GetCouponByToken(r.Context(), payload.QRToken)
	if err != nil {
		httperr.RespondError(w, err, "NOT_FOUND", "Cupón no encontrado", http.StatusNotFound)
		return
	}

	if coupon.Status != "active" {
		httperr.RespondError(w, nil, "BAD_REQUEST", "Cupón ya fue canjeado o está expirado", http.StatusBadRequest)
		return
	}

	if time.Now().After(coupon.ExpiresAt) {
		httperr.RespondError(w, nil, "BAD_REQUEST", "Cupón expirado", http.StatusBadRequest)
		return
	}

	// Redeem it
	redeemed, err := h.queries.RedeemCoupon(r.Context(), coupon.ID)
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Error al canjear cupón", http.StatusInternalServerError)
		return
	}

	// Register benefit claim
	claimID, _ := uuid.NewV7()
	adminUUID := uuid.NullUUID{UUID: *adminClaims.AdminID, Valid: true}
	claim, _ := h.queries.CreateBenefitClaim(r.Context(), db.CreateBenefitClaimParams{
		ID:               claimID,
		CustomerID:       coupon.CustomerID,
		BenefitType:      "coupon_" + coupon.RewardType,
		ReferenceID:      uuid.NullUUID{UUID: coupon.ID, Valid: true},
		ScannedByAdminID: adminUUID.UUID,
	})

	httperr.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"success":       true,
		"message":       "Cupón canjeado exitosamente",
		"coupon":        redeemed,
		"benefit_claim": claim,
	})
}
