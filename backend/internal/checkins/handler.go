package checkins

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/auth"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
)

type Handler struct {
	queries  *db.Queries
	validate *validator.Validate
}

func NewHandler(queries *db.Queries) *Handler {
	return &Handler{
		queries:  queries,
		validate: validator.New(),
	}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireCustomer)
		r.Post("/checkin", h.Checkin)
	})
}

func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Get("/", h.ListTables)
	r.Post("/", h.CreateTable)
	r.Get("/qr-stickers.pdf", h.GenerateQRStickersPDF)
	r.Put("/{id}", h.UpdateTable)
	r.Delete("/{id}", h.DeleteTable)
}

// ----------------------------------------------------------------------------
// Customer Routes
// ----------------------------------------------------------------------------

type CheckinPayload struct {
	QRToken string `json:"qr_token" validate:"required"`
}

func (h *Handler) Checkin(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(auth.ClaimsContextKey).(*auth.CustomClaims)

	var payload CheckinPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}
	if err := h.validate.Struct(payload); err != nil {
		httperr.RespondError(w, err, "VALIDATION_FAILED", err.Error(), http.StatusBadRequest)
		return
	}

	// Find table by QR
	table, err := h.queries.GetTableByToken(r.Context(), payload.QRToken)
	if err != nil {
		httperr.RespondError(w, err, "NOT_FOUND", "QR de mesa inválido", http.StatusNotFound)
		return
	}

	// Idempotency check: customer cannot check-in to the same table twice in the same day
	count, err := h.queries.CheckCheckinExistsToday(r.Context(), db.CheckCheckinExistsTodayParams{
		CustomerID: *claims.CustomerID,
		TableID:    table.ID,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Error al verificar check-in", http.StatusInternalServerError)
		return
	}
	if count > 0 {
		httperr.RespondError(w, nil, "BAD_REQUEST", "Ya hiciste check-in en esta mesa el día de hoy", http.StatusBadRequest)
		return
	}

	checkinID, _ := uuid.NewV7()
	_, err = h.queries.CreateCheckin(r.Context(), db.CreateCheckinParams{
		ID:         checkinID,
		CustomerID: *claims.CustomerID,
		TableID:    table.ID,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Error al registrar checkin", http.StatusInternalServerError)
		return
	}

	// Increment visits
	_ = h.queries.IncrementCustomerVisitCount(r.Context(), *claims.CustomerID)

	httperr.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "¡Bienvenido a " + table.Name + "!",
		"table":   table,
	})
}

// ----------------------------------------------------------------------------
// Admin Routes
// ----------------------------------------------------------------------------

func (h *Handler) ListTables(w http.ResponseWriter, r *http.Request) {
	tables, err := h.queries.ListTables(r.Context())
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to list tables", http.StatusInternalServerError)
		return
	}
	httperr.RespondJSON(w, http.StatusOK, tables)
}

type CreateTablePayload struct {
	Name string `json:"name" validate:"required"`
	Zone string `json:"zone"`
}

func (h *Handler) CreateTable(w http.ResponseWriter, r *http.Request) {
	var payload CreateTablePayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}
	if err := h.validate.Struct(payload); err != nil {
		httperr.RespondError(w, err, "VALIDATION_FAILED", err.Error(), http.StatusBadRequest)
		return
	}

	id, _ := uuid.NewV7()
	qrToken := uuid.New().String() // Simple unique token for the QR

	table, err := h.queries.CreateTable(r.Context(), db.CreateTableParams{
		ID:      id,
		Name:    payload.Name,
		Zone:    payload.Zone,
		QrToken: qrToken,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to create table", http.StatusInternalServerError)
		return
	}
	httperr.RespondJSON(w, http.StatusCreated, table)
}

func (h *Handler) UpdateTable(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	var payload struct {
		Name string `json:"name" validate:"required"`
		Zone string `json:"zone"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}

	table, err := h.queries.UpdateTable(r.Context(), db.UpdateTableParams{
		ID:   id,
		Name: payload.Name,
		Zone: payload.Zone,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to update table", http.StatusInternalServerError)
		return
	}
	httperr.RespondJSON(w, http.StatusOK, table)
}

func (h *Handler) DeleteTable(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	if err := h.queries.DeleteTable(r.Context(), id); err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to delete table", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
