package events

import (
	"database/sql"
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

// RegisterPublicRoutes — customer-facing, no auth required
func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/", h.ListPublishedEvents)
	r.Get("/{id}", h.GetPublishedEvent)
}

// RegisterAdminRoutes — admin-facing, requires AuthMiddleware + RequireAdmin
func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Get("/", h.ListAllEvents)
	r.Get("/{id}", h.GetEvent)
	r.Post("/", h.CreateEvent)
	r.Patch("/{id}", h.UpdateEvent)
	r.Delete("/{id}", h.DeleteEvent)
}

// --- Customer endpoints ---

func (h *Handler) ListPublishedEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.queries.GetPublishedEvents(r.Context())
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to fetch events", http.StatusInternalServerError)
		return
	}
	if events == nil {
		events = []db.Event{}
	}
	httperr.RespondJSON(w, http.StatusOK, events)
}

func (h *Handler) GetPublishedEvent(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	ev, err := h.queries.GetPublishedEventByID(r.Context(), id)
	if err != nil {
		// Return 404 for unpublished events — don't reveal they exist
		httperr.RespondError(w, nil, "NOT_FOUND", "Evento no encontrado", http.StatusNotFound)
		return
	}
	httperr.RespondJSON(w, http.StatusOK, ev)
}

// --- Admin endpoints ---

func (h *Handler) ListAllEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.queries.GetAllEvents(r.Context())
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to fetch events", http.StatusInternalServerError)
		return
	}
	if events == nil {
		events = []db.Event{}
	}
	httperr.RespondJSON(w, http.StatusOK, events)
}

func (h *Handler) GetEvent(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	ev, err := h.queries.GetEventByID(r.Context(), id)
	if err != nil {
		httperr.RespondError(w, nil, "NOT_FOUND", "Evento no encontrado", http.StatusNotFound)
		return
	}
	httperr.RespondJSON(w, http.StatusOK, ev)
}

type CreateEventPayload struct {
	Title                     string  `json:"title" validate:"required"`
	Description               string  `json:"description"`
	HeroImageURL              string  `json:"hero_image_url"`
	StartsAt                  string  `json:"starts_at" validate:"required"`
	EndsAt                    string  `json:"ends_at"`
	Location                  string  `json:"location"`
	TicketURL                 string  `json:"ticket_url"`
	Send24hNotification       *bool   `json:"send_24h_notification"`
	Send3hNotification        *bool   `json:"send_3h_notification"`
	CustomNotificationMessage string  `json:"custom_notification_message"`
}

func (h *Handler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var payload CreateEventPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}
	if payload.Title == "" {
		httperr.RespondError(w, nil, "VALIDATION_FAILED", "title is required", http.StatusBadRequest)
		return
	}

	startsAt, err := time.Parse(time.RFC3339, payload.StartsAt)
	if err != nil {
		httperr.RespondError(w, err, "VALIDATION_FAILED", "starts_at must be RFC3339 format", http.StatusBadRequest)
		return
	}

	var endsAt nulls.NullTime
	if payload.EndsAt != "" {
		if t, err := time.Parse(time.RFC3339, payload.EndsAt); err == nil {
			endsAt = nulls.NewNullTime(t)
		}
	}

	location := payload.Location
	if location == "" {
		location = "Snailey Walker"
	}

	send24h := true
	if payload.Send24hNotification != nil {
		send24h = *payload.Send24hNotification
	}
	send3h := true
	if payload.Send3hNotification != nil {
		send3h = *payload.Send3hNotification
	}

	id, _ := uuid.NewV7()
	ev, err := h.queries.CreateEvent(r.Context(), db.CreateEventParams{
		ID:                        id,
		Title:                     payload.Title,
		Description:               nulls.NewNullString(payload.Description),
		HeroImageUrl:              nulls.NewNullString(payload.HeroImageURL),
		StartsAt:                  startsAt,
		EndsAt:                    endsAt,
		Location:                  location,
		TicketUrl:                 nulls.NewNullString(payload.TicketURL),
		IsPublished:               false, // always draft on create
		Send24hNotification:       send24h,
		Send3hNotification:        send3h,
		CustomNotificationMessage: nulls.NewNullString(payload.CustomNotificationMessage),
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to create event", http.StatusInternalServerError)
		return
	}

	httperr.RespondJSON(w, http.StatusCreated, ev)
}

type UpdateEventPayload struct {
	Title                     *string `json:"title"`
	Description               *string `json:"description"`
	HeroImageURL              *string `json:"hero_image_url"`
	StartsAt                  *string `json:"starts_at"`
	EndsAt                    *string `json:"ends_at"`
	Location                  *string `json:"location"`
	TicketURL                 *string `json:"ticket_url"`
	IsPublished               *bool   `json:"is_published"`
	Send24hNotification       *bool   `json:"send_24h_notification"`
	Send3hNotification        *bool   `json:"send_3h_notification"`
	CustomNotificationMessage *string `json:"custom_notification_message"`
}

func (h *Handler) UpdateEvent(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	var payload UpdateEventPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}

	params := db.UpdateEventParams{ID: id}

	if payload.Title != nil {
		params.Title = nulls.NewNullString(*payload.Title)
	}
	if payload.Description != nil {
		params.Description = nulls.NewNullString(*payload.Description)
	}
	if payload.HeroImageURL != nil {
		params.HeroImageUrl = nulls.NewNullString(*payload.HeroImageURL)
	}
	if payload.StartsAt != nil {
		if t, err := time.Parse(time.RFC3339, *payload.StartsAt); err == nil {
			params.StartsAt = nulls.NewNullTime(t)
		}
	}
	if payload.EndsAt != nil {
		if t, err := time.Parse(time.RFC3339, *payload.EndsAt); err == nil {
			params.EndsAt = nulls.NewNullTime(t)
		}
	}
	if payload.Location != nil {
		params.Location = nulls.NewNullString(*payload.Location)
	}
	if payload.TicketURL != nil {
		params.TicketUrl = nulls.NewNullString(*payload.TicketURL)
	}
	if payload.IsPublished != nil {
		params.IsPublished = sql.NullBool{Bool: *payload.IsPublished, Valid: true}
	}
	if payload.Send24hNotification != nil {
		params.Send24hNotification = sql.NullBool{Bool: *payload.Send24hNotification, Valid: true}
	}
	if payload.Send3hNotification != nil {
		params.Send3hNotification = sql.NullBool{Bool: *payload.Send3hNotification, Valid: true}
	}
	if payload.CustomNotificationMessage != nil {
		params.CustomNotificationMessage = nulls.NewNullString(*payload.CustomNotificationMessage)
	}

	ev, err := h.queries.UpdateEvent(r.Context(), params)
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to update event", http.StatusInternalServerError)
		return
	}

	httperr.RespondJSON(w, http.StatusOK, ev)
}

func (h *Handler) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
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
