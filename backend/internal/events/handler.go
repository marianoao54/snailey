package events

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
	"github.com/marianop/snailey-walker-rewards/backend/internal/nulls"
)

type Handler struct {
	queries *db.Queries
}

func NewHandler(queries *db.Queries) *Handler {
	return &Handler{queries: queries}
}

func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/", h.ListEvents)
}

func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Get("/", h.ListEvents)
	r.Post("/", h.CreateEvent)
	r.Patch("/{id}", h.UpdateEvent)
	r.Delete("/{id}", h.DeleteEvent)
}

func (h *Handler) ListEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.queries.GetAllEvents(r.Context())
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to fetch events", http.StatusInternalServerError)
		return
	}
	httperr.RespondJSON(w, http.StatusOK, events)
}

type EventPayload struct {
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	Date           time.Time `json:"date"`
	ImageURL       string    `json:"image_url"`
	RequiredTierID string    `json:"required_tier_id"`
}

func (h *Handler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var payload EventPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}

	id, _ := uuid.NewV7()

	tierID := nulls.NullUUID{}
	if payload.RequiredTierID != "" {
		if tID, err := uuid.Parse(payload.RequiredTierID); err == nil {
			tierID = nulls.NullUUID{UUID: tID, Valid: true}
		}
	}

	ev, err := h.queries.CreateEvent(r.Context(), db.CreateEventParams{
		ID:             id,
		Title:          payload.Title,
		Description:    nulls.NewNullString(payload.Description),
		Date:           payload.Date,
		ImageUrl:       nulls.NewNullString(payload.ImageURL),
		RequiredTierID: tierID,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to create event", http.StatusInternalServerError)
		return
	}

	httperr.RespondJSON(w, http.StatusCreated, ev)
}

func (h *Handler) UpdateEvent(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	var payload EventPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}

	tierID := nulls.NullUUID{}
	if payload.RequiredTierID != "" {
		if tID, err := uuid.Parse(payload.RequiredTierID); err == nil {
			tierID = nulls.NullUUID{UUID: tID, Valid: true}
		}
	}

	ev, err := h.queries.UpdateEvent(r.Context(), db.UpdateEventParams{
		ID:             id,
		Title:          payload.Title,
		Description:    nulls.NewNullString(payload.Description),
		Date:           payload.Date,
		ImageUrl:       nulls.NewNullString(payload.ImageURL),
		RequiredTierID: tierID,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to update event", http.StatusInternalServerError)
		return
	}

	httperr.RespondJSON(w, http.StatusOK, ev)
}

func (h *Handler) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	err = h.queries.DeleteEvent(r.Context(), id)
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to delete event", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
