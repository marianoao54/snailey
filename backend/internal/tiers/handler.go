package tiers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/auth"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
)

type Handler struct {
	queries *db.Queries
}

func NewHandler(queries *db.Queries) *Handler {
	return &Handler{queries: queries}
}

func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/tiers", h.ListTiers)
}

func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Get("/", h.ListTiers)
	r.Post("/", h.CreateTier)
	r.Patch("/{id}", h.UpdateTier)
	r.With(auth.RequireSuperAdmin).Delete("/{id}", h.DeleteTier)
}

func (h *Handler) ListTiers(w http.ResponseWriter, r *http.Request) {
	tiers, err := h.queries.GetAllTiers(r.Context())
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to fetch tiers", http.StatusInternalServerError)
		return
	}
	httperr.RespondJSON(w, http.StatusOK, tiers)
}

type TierPayload struct {
	Name           string `json:"name"`
	Slug           string `json:"slug"`
	PointsRequired int64  `json:"points_required"`
	SortOrder      int32  `json:"sort_order"`
	ImageURL       string `json:"image_url"`
	Description    string `json:"description"`
	BenefitsJSON   string `json:"benefits_json"` // JSON encoded string or raw depending on API
}

func (h *Handler) CreateTier(w http.ResponseWriter, r *http.Request) {
	var payload TierPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}

	id, _ := uuid.NewV7()

	// Use raw json from body directly or cast string
	benefits := []byte(payload.BenefitsJSON)
	if len(benefits) == 0 {
		benefits = []byte("[]")
	}

	tier, err := h.queries.CreateTier(r.Context(), db.CreateTierParams{
		ID:             id,
		Name:           payload.Name,
		Slug:           payload.Slug,
		PointsRequired: payload.PointsRequired,
		SortOrder:      payload.SortOrder,
		ImageUrl:       sql.NullString{String: payload.ImageURL, Valid: payload.ImageURL != ""},
		Description:    sql.NullString{String: payload.Description, Valid: payload.Description != ""},
		BenefitsJson:   benefits,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to create tier", http.StatusInternalServerError)
		return
	}

	httperr.RespondJSON(w, http.StatusCreated, tier)
}

func (h *Handler) UpdateTier(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	var payload TierPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}

	benefits := []byte(payload.BenefitsJSON)
	if len(benefits) == 0 {
		benefits = []byte("[]")
	}

	tier, err := h.queries.UpdateTier(r.Context(), db.UpdateTierParams{
		ID:             id,
		Name:           payload.Name,
		Slug:           payload.Slug,
		PointsRequired: payload.PointsRequired,
		SortOrder:      payload.SortOrder,
		ImageUrl:       sql.NullString{String: payload.ImageURL, Valid: payload.ImageURL != ""},
		Description:    sql.NullString{String: payload.Description, Valid: payload.Description != ""},
		BenefitsJson:   benefits,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to update tier", http.StatusInternalServerError)
		return
	}

	httperr.RespondJSON(w, http.StatusOK, tier)
}

func (h *Handler) DeleteTier(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	err = h.queries.DeleteTier(r.Context(), id)
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to delete tier", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
