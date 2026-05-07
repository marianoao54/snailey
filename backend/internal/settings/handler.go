package settings

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/marianop/snailey-walker-rewards/backend/internal/auth"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
	"github.com/marianop/snailey-walker-rewards/backend/internal/notifications"
	"github.com/marianop/snailey-walker-rewards/backend/internal/nulls"
)

type Handler struct {
	queries *db.Queries
}

func NewHandler(queries *db.Queries) *Handler {
	return &Handler{queries: queries}
}

func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Get("/", h.ListSettings)
	r.Patch("/", h.UpdateSetting)
}

func (h *Handler) ListSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.queries.GetAllSettings(r.Context())
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to fetch settings", http.StatusInternalServerError)
		return
	}
	httperr.RespondJSON(w, http.StatusOK, settings)
}

type UpsertSettingPayload struct {
	Key       string `json:"key"`
	ValueJSON string `json:"value_json"` // Raw json
}

func (h *Handler) UpdateSetting(w http.ResponseWriter, r *http.Request) {
	adminClaims, ok := r.Context().Value(auth.ClaimsContextKey).(*auth.CustomClaims)
	if !ok || adminClaims.AdminID == nil {
		httperr.RespondError(w, httperr.ErrUnauthorized, "UNAUTHORIZED", "Admin required", http.StatusUnauthorized)
		return
	}

	var payload UpsertSettingPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}

	// Validate template placeholders if this is a template setting
	if isTemplateSetting(payload.Key) {
		// value_json is stored as JSONB — for string values it's a quoted JSON string
		// Strip the outer quotes to get the raw template text for validation
		rawTemplate := payload.ValueJSON
		if len(rawTemplate) >= 2 && rawTemplate[0] == '"' && rawTemplate[len(rawTemplate)-1] == '"' {
			// Unquote the JSON string
			var unquoted string
			if err := json.Unmarshal([]byte(rawTemplate), &unquoted); err == nil {
				rawTemplate = unquoted
			}
		}

		if len(rawTemplate) > 200 {
			httperr.RespondError(w, nil, "VALIDATION_FAILED", "El template no puede superar 200 caracteres", http.StatusBadRequest)
			return
		}

		if err := notifications.ValidateTemplatePlaceholders(payload.Key, rawTemplate); err != nil {
			httperr.RespondError(w, nil, "VALIDATION_FAILED", err.Error(), http.StatusBadRequest)
			return
		}
	}

	adminID := nulls.NewNullUUID(*adminClaims.AdminID)

	val := []byte(payload.ValueJSON)

	setting, err := h.queries.UpsertSetting(r.Context(), db.UpsertSettingParams{
		Key:              payload.Key,
		ValueJson:        val,
		UpdatedByAdminID: adminID,
	})
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to upsert setting", http.StatusInternalServerError)
		return
	}

	httperr.RespondJSON(w, http.StatusOK, setting)
}

// isTemplateSetting returns true if the key is a notification template setting.
func isTemplateSetting(key string) bool {
	templateKeys := []string{
		"template_event_far",
		"template_event_near",
		"template_event_imminent",
		"template_event_starting",
		"template_birthday_coupon",
	}
	for _, k := range templateKeys {
		if key == k {
			return true
		}
	}
	return false
}
