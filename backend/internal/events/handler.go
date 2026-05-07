package events

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/auth"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
	"github.com/marianop/snailey-walker-rewards/backend/internal/nulls"
	"github.com/rs/zerolog/log"
	"github.com/sqlc-dev/pqtype"
)

// NotificationSchedule represents a single notification reminder for an event.
type NotificationSchedule struct {
	HoursBefore   int    `json:"hours_before"`
	CustomMessage string `json:"custom_message,omitempty"`
}

func validateSchedules(schedules []NotificationSchedule) error {
	if len(schedules) > 10 {
		return errors.New("máximo 10 recordatorios por evento")
	}
	seen := make(map[int]bool)
	for _, s := range schedules {
		if s.HoursBefore <= 0 {
			return errors.New("hours_before debe ser positivo")
		}
		if s.HoursBefore > 8760 {
			return errors.New("hours_before máximo 8760 (1 año)")
		}
		if seen[s.HoursBefore] {
			return fmt.Errorf("offset duplicado: %d horas", s.HoursBefore)
		}
		seen[s.HoursBefore] = true
		if len(s.CustomMessage) > 200 {
			return errors.New("custom_message máximo 200 caracteres")
		}
	}
	return nil
}

// defaultSchedules returns the default notification schedules for new events.
func defaultSchedules() []NotificationSchedule {
	return []NotificationSchedule{
		{HoursBefore: 24},
		{HoursBefore: 3},
	}
}

// sortSchedulesDesc sorts schedules by HoursBefore descending for consistent UX.
func sortSchedulesDesc(s []NotificationSchedule) {
	sort.Slice(s, func(i, j int) bool {
		return s[i].HoursBefore > s[j].HoursBefore
	})
}

type Handler struct {
	queries *db.Queries
	sqlDB   *sql.DB
}

func NewHandler(queries *db.Queries, sqlDB *sql.DB) *Handler {
	return &Handler{queries: queries, sqlDB: sqlDB}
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
	r.Post("/{id}/publish", h.PublishEvent)
	r.Post("/{id}/unpublish", h.UnpublishEvent)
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
	Title                 string                 `json:"title"`
	Description           string                 `json:"description"`
	HeroImageURL          string                 `json:"hero_image_url"`
	StartsAt              string                 `json:"starts_at"`
	EndsAt                string                 `json:"ends_at"`
	Location              string                 `json:"location"`
	TicketURL             string                 `json:"ticket_url"`
	NotificationSchedules *[]NotificationSchedule `json:"notification_schedules"`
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

	// Notification schedules: use provided or default
	schedules := defaultSchedules()
	if payload.NotificationSchedules != nil {
		schedules = *payload.NotificationSchedules
	}
	if err := validateSchedules(schedules); err != nil {
		httperr.RespondError(w, nil, "VALIDATION_FAILED", err.Error(), http.StatusBadRequest)
		return
	}
	sortSchedulesDesc(schedules)

	schedulesJSON, _ := json.Marshal(schedules)

	id, _ := uuid.NewV7()
	ev, err := h.queries.CreateEvent(r.Context(), db.CreateEventParams{
		ID:                    id,
		Title:                 payload.Title,
		Description:           nulls.NewNullString(payload.Description),
		HeroImageUrl:          nulls.NewNullString(payload.HeroImageURL),
		StartsAt:              startsAt,
		EndsAt:                endsAt,
		Location:              location,
		TicketUrl:             nulls.NewNullString(payload.TicketURL),
		IsPublished:           false,
		NotificationSchedules: schedulesJSON,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to create event", http.StatusInternalServerError)
		return
	}
	httperr.RespondJSON(w, http.StatusCreated, ev)
}

type UpdateEventPayload struct {
	Title                 *string                 `json:"title"`
	Description           *string                 `json:"description"`
	HeroImageURL          *string                 `json:"hero_image_url"`
	StartsAt              *string                 `json:"starts_at"`
	EndsAt                *string                 `json:"ends_at"`
	Location              *string                 `json:"location"`
	TicketURL             *string                 `json:"ticket_url"`
	IsPublished           *bool                   `json:"is_published"` // blocked: must use /publish or /unpublish
	NotificationSchedules *[]NotificationSchedule `json:"notification_schedules"`
}

func (h *Handler) UpdateEvent(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	adminClaims, ok := r.Context().Value(auth.ClaimsContextKey).(*auth.CustomClaims)
	if !ok || adminClaims.AdminID == nil {
		httperr.RespondError(w, nil, "UNAUTHORIZED", "Admin required", http.StatusUnauthorized)
		return
	}

	var payload UpdateEventPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}

	// Block is_published via PATCH — must use /publish or /unpublish
	if payload.IsPublished != nil {
		httperr.RespondError(w, nil, "VALIDATION_FAILED", "Usá /publish o /unpublish para cambiar el estado de publicación", http.StatusBadRequest)
		return
	}

	// Fetch current event for validation and regeneration logic
	currentEvent, err := h.queries.GetEventByID(r.Context(), id)
	if err != nil {
		httperr.RespondError(w, nil, "NOT_FOUND", "Evento no encontrado", http.StatusNotFound)
		return
	}

	// Validate starts_at not in past if event is published
	if payload.StartsAt != nil && currentEvent.IsPublished {
		t, parseErr := time.Parse(time.RFC3339, *payload.StartsAt)
		if parseErr == nil && t.Before(time.Now()) {
			httperr.RespondError(w, nil, "VALIDATION_FAILED", "No podés cambiar starts_at a fecha pasada en un evento publicado", http.StatusBadRequest)
			return
		}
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
	if payload.NotificationSchedules != nil {
		schedules := *payload.NotificationSchedules
		if err := validateSchedules(schedules); err != nil {
			httperr.RespondError(w, nil, "VALIDATION_FAILED", err.Error(), http.StatusBadRequest)
			return
		}
		sortSchedulesDesc(schedules)
		schedulesJSON, _ := json.Marshal(schedules)
		params.NotificationSchedules = pqtype.NullRawMessage{RawMessage: schedulesJSON, Valid: true}
	}

	// If event is published, wrap everything in a transaction and regenerate jobs
	if currentEvent.IsPublished {
		h.updatePublishedEvent(w, r, params, currentEvent, *adminClaims.AdminID)
		return
	}

	// Non-published: simple update
	ev, err := h.queries.UpdateEvent(r.Context(), params)
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to update event", http.StatusInternalServerError)
		return
	}
	httperr.RespondJSON(w, http.StatusOK, ev)
}

// updatePublishedEvent handles updating a published event within a transaction,
// cancelling existing pending jobs and creating new ones based on updated schedules.
func (h *Handler) updatePublishedEvent(w http.ResponseWriter, r *http.Request, params db.UpdateEventParams, currentEvent db.Event, adminID uuid.UUID) {
	tx, err := h.sqlDB.BeginTx(r.Context(), nil)
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to start transaction", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	qtx := h.queries.WithTx(tx)

	// 1. Update the event
	updatedEv, err := qtx.UpdateEvent(r.Context(), params)
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to update event", http.StatusInternalServerError)
		return
	}

	// 2. Cancel ALL pending jobs for this event
	if err := qtx.CancelPendingJobsByEventID(r.Context(), nulls.NullUUID{UUID: params.ID, Valid: true}); err != nil {
		log.Error().Err(err).Str("event_id", params.ID.String()).Msg("failed to cancel pending jobs during update")
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to cancel pending jobs", http.StatusInternalServerError)
		return
	}

	// 3. Parse updated schedules and create new broadcast jobs
	var schedules []NotificationSchedule
	if err := json.Unmarshal(updatedEv.NotificationSchedules, &schedules); err != nil {
		log.Error().Err(err).Str("event_id", params.ID.String()).Msg("invalid notification_schedules JSON after update")
		schedules = nil
	}

	now := time.Now()
	notificationsRegenerated := 0

	for _, sched := range schedules {
		scheduledAt := updatedEv.StartsAt.Add(-time.Duration(sched.HoursBefore) * time.Hour)
		if scheduledAt.Before(now) || scheduledAt.Equal(now) {
			log.Warn().
				Str("event_id", params.ID.String()).
				Int("hours_before", sched.HoursBefore).
				Msg("regenerated schedule offset in the past, skipping")
			continue
		}

		payloadData := map[string]interface{}{
			"event_title":    updatedEv.Title,
			"event_location": updatedEv.Location,
			"event_starts_at": updatedEv.StartsAt.Format(time.RFC3339),
			"hours_before":   sched.HoursBefore,
			"custom_message": sched.CustomMessage,
		}
		payloadJSON, _ := json.Marshal(payloadData)

		jobID, _ := uuid.NewV7()
		_, err := qtx.CreateNotificationJob(r.Context(), db.CreateNotificationJobParams{
			ID:          jobID,
			CustomerID:  nulls.NullUUID{Valid: false},
			JobType:     "event_notification",
			Payload:     pqtype.NullRawMessage{RawMessage: payloadJSON, Valid: true},
			ScheduledAt: scheduledAt,
			EventID:     nulls.NullUUID{UUID: params.ID, Valid: true},
			TargetType:  "all_customers",
		})
		if err != nil {
			log.Error().Err(err).Str("event_id", params.ID.String()).Msg("failed to create regenerated notification job")
			httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to regenerate notification jobs", http.StatusInternalServerError)
			return
		}
		notificationsRegenerated++
	}

	// 4. Audit log
	auditID, _ := uuid.NewV7()
	afterJSON, _ := json.Marshal(map[string]interface{}{
		"notifications_regenerated": notificationsRegenerated,
	})
	_, _ = qtx.CreateAuditLog(r.Context(), db.CreateAuditLogParams{
		ID:         auditID,
		AdminID:    nulls.NewNullUUID(adminID),
		Action:     "event.updated_with_regeneration",
		EntityType: "event",
		EntityID:   params.ID,
		AfterJson:  pqtype.NullRawMessage{RawMessage: afterJSON, Valid: true},
	})

	if err := tx.Commit(); err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to commit", http.StatusInternalServerError)
		return
	}

	type UpdateResponse struct {
		db.Event
		NotificationsRegenerated int `json:"notifications_regenerated"`
	}
	httperr.RespondJSON(w, http.StatusOK, UpdateResponse{
		Event:                    updatedEv,
		NotificationsRegenerated: notificationsRegenerated,
	})
}

// PublishEvent publishes an event and creates broadcast notification jobs.
func (h *Handler) PublishEvent(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	adminClaims, ok := r.Context().Value(auth.ClaimsContextKey).(*auth.CustomClaims)
	if !ok || adminClaims.AdminID == nil {
		httperr.RespondError(w, nil, "UNAUTHORIZED", "Admin required", http.StatusUnauthorized)
		return
	}

	// Fetch event first for validations
	ev, err := h.queries.GetEventByID(r.Context(), id)
	if err != nil {
		httperr.RespondError(w, nil, "NOT_FOUND", "Evento no encontrado", http.StatusNotFound)
		return
	}
	if ev.IsPublished {
		httperr.RespondError(w, nil, "ALREADY_PUBLISHED", "El evento ya está publicado", http.StatusConflict)
		return
	}
	if ev.StartsAt.Before(time.Now()) {
		httperr.RespondError(w, nil, "EVENT_PAST", "El evento ya empezó, no se puede publicar", http.StatusBadRequest)
		return
	}
	if ev.Title == "" {
		httperr.RespondError(w, nil, "VALIDATION_FAILED", "El evento necesita título para publicarse", http.StatusBadRequest)
		return
	}

	// Parse notification schedules
	var schedules []NotificationSchedule
	if err := json.Unmarshal(ev.NotificationSchedules, &schedules); err != nil {
		log.Error().Err(err).Str("event_id", id.String()).Msg("invalid notification_schedules JSON")
		schedules = nil
	}

	// Begin transaction: publish event + create broadcast jobs
	tx, err := h.sqlDB.BeginTx(r.Context(), nil)
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to start transaction", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	qtx := h.queries.WithTx(tx)

	// Atomically set is_published = true (only if still false)
	updatedEv, err := qtx.PublishEvent(r.Context(), id)
	if err != nil {
		httperr.RespondError(w, nil, "ALREADY_PUBLISHED", "El evento ya está publicado", http.StatusConflict)
		return
	}

	// Create broadcast jobs for each schedule
	now := time.Now()
	notificationsScheduled := 0

	for _, sched := range schedules {
		scheduledAt := ev.StartsAt.Add(-time.Duration(sched.HoursBefore) * time.Hour)
		if scheduledAt.Before(now) || scheduledAt.Equal(now) {
			log.Warn().
				Str("event_id", id.String()).
				Int("hours_before", sched.HoursBefore).
				Time("scheduled_at", scheduledAt).
				Msg("notification offset in the past, skipping")
			continue
		}

		// Build payload for the broadcast job
		payloadData := map[string]interface{}{
			"event_title":    ev.Title,
			"event_location": ev.Location,
			"event_starts_at": ev.StartsAt.Format(time.RFC3339),
			"hours_before":   sched.HoursBefore,
			"custom_message": sched.CustomMessage,
		}
		payloadJSON, _ := json.Marshal(payloadData)

		jobID, _ := uuid.NewV7()
		_, err := qtx.CreateNotificationJob(r.Context(), db.CreateNotificationJobParams{
			ID:          jobID,
			CustomerID:  nulls.NullUUID{Valid: false}, // broadcast — no specific customer
			JobType:     "event_notification",
			Payload:     pqtype.NullRawMessage{RawMessage: payloadJSON, Valid: true},
			ScheduledAt: scheduledAt,
			EventID:     nulls.NullUUID{UUID: id, Valid: true},
			TargetType:  "all_customers",
		})
		if err != nil {
			log.Error().Err(err).Str("event_id", id.String()).Msg("failed to create notification job")
			httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to create notification jobs", http.StatusInternalServerError)
			return
		}
		notificationsScheduled++
	}

	// Audit log
	auditID, _ := uuid.NewV7()
	afterJSON, _ := json.Marshal(map[string]interface{}{
		"notifications_scheduled": notificationsScheduled,
	})
	_, _ = qtx.CreateAuditLog(r.Context(), db.CreateAuditLogParams{
		ID:         auditID,
		AdminID:    nulls.NewNullUUID(*adminClaims.AdminID),
		Action:     "event.published",
		EntityType: "event",
		EntityID:   id,
		AfterJson:  pqtype.NullRawMessage{RawMessage: afterJSON, Valid: true},
	})

	if err := tx.Commit(); err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to commit", http.StatusInternalServerError)
		return
	}

	if notificationsScheduled == 0 && len(schedules) > 0 {
		log.Warn().Str("event_id", id.String()).Msg("event published but all notification offsets were in the past")
	}

	// Response with extra field
	type PublishResponse struct {
		db.Event
		NotificationsScheduled int `json:"notifications_scheduled"`
	}
	httperr.RespondJSON(w, http.StatusOK, PublishResponse{
		Event:                  updatedEv,
		NotificationsScheduled: notificationsScheduled,
	})
}

// UnpublishEvent unpublishes an event and cancels pending notification jobs.
func (h *Handler) UnpublishEvent(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid ID", http.StatusBadRequest)
		return
	}

	adminClaims, ok := r.Context().Value(auth.ClaimsContextKey).(*auth.CustomClaims)
	if !ok || adminClaims.AdminID == nil {
		httperr.RespondError(w, nil, "UNAUTHORIZED", "Admin required", http.StatusUnauthorized)
		return
	}

	// Atomically unpublish (only if currently published)
	ev, err := h.queries.UnpublishEvent(r.Context(), id)
	if err != nil {
		// Could be not found or not published
		existing, fetchErr := h.queries.GetEventByID(r.Context(), id)
		if fetchErr != nil {
			httperr.RespondError(w, nil, "NOT_FOUND", "Evento no encontrado", http.StatusNotFound)
			return
		}
		if !existing.IsPublished {
			httperr.RespondError(w, nil, "NOT_PUBLISHED", "El evento no está publicado", http.StatusConflict)
			return
		}
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to unpublish event", http.StatusInternalServerError)
		return
	}

	// Cancel pending notification jobs
	if err := h.queries.CancelPendingJobsByEventID(r.Context(), nulls.NullUUID{UUID: id, Valid: true}); err != nil {
		log.Error().Err(err).Str("event_id", id.String()).Msg("failed to cancel pending notification jobs")
	}

	// Audit log
	auditID, _ := uuid.NewV7()
	_, _ = h.queries.CreateAuditLog(r.Context(), db.CreateAuditLogParams{
		ID:         auditID,
		AdminID:    nulls.NewNullUUID(*adminClaims.AdminID),
		Action:     "event.unpublished",
		EntityType: "event",
		EntityID:   id,
	})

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
