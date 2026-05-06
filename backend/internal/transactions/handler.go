package transactions

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/auth"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
	"github.com/marianop/snailey-walker-rewards/backend/internal/tiers"
)

type Handler struct {
	queries  *db.Queries
	tiersSvc *tiers.Service
}

func NewHandler(queries *db.Queries, tiersSvc *tiers.Service) *Handler {
	return &Handler{queries: queries, tiersSvc: tiersSvc}
}

func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Get("/", h.ListTransactions)
	r.Post("/", h.CreateTransaction)
}

type CreateTxPayload struct {
	CustomerID          uuid.UUID `json:"customer_id"`
	AmountCents         int64     `json:"amount_cents"`
	Source              string    `json:"source"`
	ReferenceExternalID string    `json:"reference_external_id"`
	Notes               string    `json:"notes"`
}

func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	adminClaims, ok := r.Context().Value(auth.ClaimsContextKey).(*auth.CustomClaims)
	if !ok || adminClaims.AdminID == nil {
		httperr.RespondError(w, httperr.ErrUnauthorized, "UNAUTHORIZED", "Admin required", http.StatusUnauthorized)
		return
	}

	var payload CreateTxPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}

	// Calculate points. Fetch multiplier from settings.
	// For simplicity, default to 1 ARS = 1 point if setting doesn't exist.
	var multiplier int64 = 1
	setting, err := h.queries.GetSetting(r.Context(), "points_per_ars")
	if err == nil {
		var multVal int64
		if err := json.Unmarshal(setting.ValueJson, &multVal); err == nil {
			multiplier = multVal
		}
	}

	// amount_cents is in cents, so amount is amount_cents / 100
	pointsEarned := (payload.AmountCents / 100) * multiplier

	id, _ := uuid.NewV7()

	adminID := uuid.NullUUID{UUID: *adminClaims.AdminID, Valid: true}

	tx, err := h.queries.CreateTransaction(r.Context(), db.CreateTransactionParams{
		ID:                  id,
		CustomerID:          payload.CustomerID,
		AmountCents:         payload.AmountCents,
		PointsEarned:        pointsEarned,
		Source:              payload.Source,
		ReferenceExternalID: sql.NullString{String: payload.ReferenceExternalID, Valid: payload.ReferenceExternalID != ""},
		Notes:               sql.NullString{String: payload.Notes, Valid: payload.Notes != ""},
		CreatedByAdminID:    adminID,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to create tx", http.StatusInternalServerError)
		return
	}

	// Update customer points
	cust, err := h.queries.GetCustomerByID(r.Context(), payload.CustomerID)
	if err == nil {
		newCurrent := cust.CurrentPoints + pointsEarned
		newLifetime := cust.LifetimePoints + pointsEarned
		_ = h.queries.UpdateCustomerTier(r.Context(), db.UpdateCustomerTierParams{
			ID:             cust.ID,
			TierID:         cust.TierID,
			CurrentPoints:  newCurrent,
			LifetimePoints: newLifetime,
		})
	}

	// Recompute tier
	_ = h.tiersSvc.RecomputeTier(r.Context(), payload.CustomerID)

	httperr.RespondJSON(w, http.StatusCreated, tx)
}

func (h *Handler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	txs, err := h.queries.GetAllTransactions(r.Context(), db.GetAllTransactionsParams{
		Limit:  100,
		Offset: 0,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to fetch txs", http.StatusInternalServerError)
		return
	}
	httperr.RespondJSON(w, http.StatusOK, txs)
}
