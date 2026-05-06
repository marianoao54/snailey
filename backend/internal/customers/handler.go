package customers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/auth"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
	"github.com/sqlc-dev/pqtype"
)

type Handler struct {
	queries *db.Queries
}

func NewHandler(queries *db.Queries) *Handler {
	return &Handler{queries: queries}
}

func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Get("/", h.ListCustomers)
	r.Post("/", h.CreateCustomer)
	r.Get("/{id}", h.GetCustomer)
	r.Patch("/{id}", h.UpdateCustomer)
	r.Post("/{id}/adjust-points", h.AdjustPoints)
	r.Get("/{id}/transactions", h.GetCustomerTransactions)
	r.Get("/{id}/checkins", h.GetCustomerCheckins)
	r.Get("/{id}/coupons", h.GetCustomerCoupons)
}

// --- LIST ---

func (h *Handler) ListCustomers(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	tierFilter := r.URL.Query().Get("tier_id")
	var limit int32 = 50

	var customers []db.Customer
	var err error

	switch {
	case tierFilter == "none":
		customers, err = h.queries.ListCustomersNoTier(r.Context(), db.ListCustomersNoTierParams{
			Column1: search,
			Limit:   limit,
		})
	case tierFilter != "":
		tierID, parseErr := uuid.Parse(tierFilter)
		if parseErr != nil {
			httperr.RespondError(w, parseErr, "BAD_REQUEST", "Invalid tier_id", http.StatusBadRequest)
			return
		}
		customers, err = h.queries.ListCustomersByTier(r.Context(), db.ListCustomersByTierParams{
			Column1: search,
			TierID:  uuid.NullUUID{UUID: tierID, Valid: true},
			Limit:   limit,
		})
	default:
		customers, err = h.queries.ListCustomers(r.Context(), db.ListCustomersParams{
			Column1: search,
			Limit:   limit,
		})
	}

	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to list customers", http.StatusInternalServerError)
		return
	}

	if customers == nil {
		customers = []db.Customer{}
	}
	httperr.RespondJSON(w, http.StatusOK, customers)
}

// --- GET ---

func (h *Handler) GetCustomer(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	cust, err := h.queries.GetCustomerByID(r.Context(), id)
	if err != nil {
		httperr.RespondError(w, err, "NOT_FOUND", "Customer not found", http.StatusNotFound)
		return
	}

	httperr.RespondJSON(w, http.StatusOK, cust)
}

// --- CREATE ---

func (h *Handler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	var payload CreateCustomerPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}
	if payload.Phone == "" || payload.FirstName == "" {
		httperr.RespondError(w, nil, "VALIDATION_FAILED", "phone and first_name are required", http.StatusBadRequest)
		return
	}

	// Check duplicate phone
	if _, err := h.queries.GetCustomerByPhone(r.Context(), payload.Phone); err == nil {
		httperr.RespondError(w, nil, "DUPLICATE", "Ya existe un cliente con este teléfono", http.StatusConflict)
		return
	}

	id, _ := uuid.NewV7()
	var birthday sql.NullTime
	if payload.Birthday != "" {
		if t, err := time.Parse("2006-01-02", payload.Birthday); err == nil {
			birthday = sql.NullTime{Time: t, Valid: true}
		}
	}

	cust, err := h.queries.CreateCustomer(r.Context(), db.CreateCustomerParams{
		ID:        id,
		Phone:     payload.Phone,
		Email:     sql.NullString{String: payload.Email, Valid: payload.Email != ""},
		FirstName: payload.FirstName,
		LastName:  sql.NullString{String: payload.LastName, Valid: payload.LastName != ""},
		Birthday:  birthday,
		Locale:    "es_AR",
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to create customer", http.StatusInternalServerError)
		return
	}

	httperr.RespondJSON(w, http.StatusCreated, cust)
}

// --- UPDATE ---

func (h *Handler) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	var payload UpdateCustomerPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}

	var birthday sql.NullTime
	if payload.Birthday != "" {
		if t, err := time.Parse("2006-01-02", payload.Birthday); err == nil {
			birthday = sql.NullTime{Time: t, Valid: true}
		}
	}

	cust, err := h.queries.UpdateCustomer(r.Context(), db.UpdateCustomerParams{
		ID:        id,
		FirstName: payload.FirstName,
		LastName:  sql.NullString{String: payload.LastName, Valid: payload.LastName != ""},
		Email:     sql.NullString{String: payload.Email, Valid: payload.Email != ""},
		Birthday:  birthday,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to update customer", http.StatusInternalServerError)
		return
	}

	httperr.RespondJSON(w, http.StatusOK, cust)
}

// --- ADJUST POINTS ---

func (h *Handler) AdjustPoints(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	adminClaims, ok := r.Context().Value(auth.ClaimsContextKey).(*auth.CustomClaims)
	if !ok || adminClaims.AdminID == nil {
		httperr.RespondError(w, httperr.ErrUnauthorized, "UNAUTHORIZED", "Admin required", http.StatusUnauthorized)
		return
	}

	var payload AdjustPointsPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}
	if payload.Reason == "" {
		httperr.RespondError(w, nil, "VALIDATION_FAILED", "reason is required", http.StatusBadRequest)
		return
	}

	// Get before state for audit
	before, err := h.queries.GetCustomerByID(r.Context(), id)
	if err != nil {
		httperr.RespondError(w, err, "NOT_FOUND", "Customer not found", http.StatusNotFound)
		return
	}

	// Adjust points
	after, err := h.queries.AdjustCustomerPoints(r.Context(), db.AdjustCustomerPointsParams{
		ID:            id,
		CurrentPoints: payload.Delta,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to adjust points", http.StatusInternalServerError)
		return
	}

	// Audit log
	auditID, _ := uuid.NewV7()
	beforeJSON, _ := json.Marshal(map[string]interface{}{
		"current_points": before.CurrentPoints,
		"reason":         payload.Reason,
	})
	afterJSON, _ := json.Marshal(map[string]interface{}{
		"current_points": after.CurrentPoints,
		"delta":          payload.Delta,
		"reason":         payload.Reason,
	})
	_, _ = h.queries.CreateAuditLog(r.Context(), db.CreateAuditLogParams{
		ID:         auditID,
		AdminID:    uuid.NullUUID{UUID: *adminClaims.AdminID, Valid: true},
		Action:     "adjust_points",
		EntityType: "customer",
		EntityID:   id,
		BeforeJson: pqtype.NullRawMessage{RawMessage: beforeJSON, Valid: true},
		AfterJson:  pqtype.NullRawMessage{RawMessage: afterJSON, Valid: true},
	})

	httperr.RespondJSON(w, http.StatusOK, after)
}

// --- RELATIONAL SUB-ROUTES ---

func (h *Handler) GetCustomerTransactions(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	txs, err := h.queries.GetTransactionsByCustomer(r.Context(), db.GetTransactionsByCustomerParams{
		CustomerID: id,
		Limit:      100,
		Offset:     0,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to fetch transactions", http.StatusInternalServerError)
		return
	}
	if txs == nil {
		txs = []db.Transaction{}
	}
	httperr.RespondJSON(w, http.StatusOK, txs)
}

func (h *Handler) GetCustomerCheckins(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	checkins, err := h.queries.GetCheckinsByCustomer(r.Context(), db.GetCheckinsByCustomerParams{
		CustomerID: id,
		Limit:      100,
		Offset:     0,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to fetch checkins", http.StatusInternalServerError)
		return
	}
	if checkins == nil {
		checkins = []db.GetCheckinsByCustomerRow{}
	}
	httperr.RespondJSON(w, http.StatusOK, checkins)
}

func (h *Handler) GetCustomerCoupons(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	coupons, err := h.queries.ListCouponsByCustomer(r.Context(), db.ListCouponsByCustomerParams{
		CustomerID: id,
		Limit:      100,
		Offset:     0,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to fetch coupons", http.StatusInternalServerError)
		return
	}
	if coupons == nil {
		coupons = []db.Coupon{}
	}
	httperr.RespondJSON(w, http.StatusOK, coupons)
}
