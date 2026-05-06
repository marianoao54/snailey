// Package <feature> provides HTTP handlers for the <feature> domain.
//
// TEMPLATE USAGE:
//   1. Copy to backend/internal/<feature>/handler.go
//   2. Replace <Feature> (PascalCase) and <feature> (lowercase) globally
//   3. Adjust request/response structs to match types.go
//   4. Wire into cmd/api/main.go via NewHandler(svc).RegisterRoutes() / RegisterAdminRoutes()
//
// Conventions enforced:
//   - All public methods take ctx via r.Context()
//   - Domain errors -> mapped via httperr.Map (one place)
//   - JSON encoding via render.JSON (chi/render)
//   - Validation via go-playground/validator on request structs
//   - Pagination via cursor (opaque string), not offset
//   - Admin routes registered separately so middleware can be applied at parent route
package <feature>

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
)

// Handler exposes <feature> HTTP endpoints.
type Handler struct {
	svc      *Service
	validate *validator.Validate
}

// NewHandler wires the handler with its dependencies.
func NewHandler(svc *Service) *Handler {
	return &Handler{
		svc:      svc,
		validate: validator.New(validator.WithRequiredStructEnabled()),
	}
}

// RegisterRoutes mounts customer-facing routes (no admin auth required).
// Mount at /v1/<features> in cmd/api/main.go.
func (h *Handler) RegisterRoutes(r chi.Router) {
	// Customer-facing routes go here. For admin-only entities, leave empty
	// and use only RegisterAdminRoutes below.
}

// RegisterAdminRoutes mounts admin-only routes.
// Mount at /v1/admin/<features> in cmd/api/main.go INSIDE the admin auth group.
// Do NOT apply middleware here — it must be applied by the parent route in main.go.
func (h *Handler) RegisterAdminRoutes(r chi.Router) {
	r.Get("/", h.list)
	r.Post("/", h.create)
	r.Get("/{id}", h.get)
	r.Patch("/{id}", h.update)
	r.Delete("/{id}", h.delete)
}

// ---- Handlers ----

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := ListQuery{
		Cursor: r.URL.Query().Get("cursor"),
		Limit:  parseLimit(r.URL.Query().Get("limit"), 20, 100),
		Search: r.URL.Query().Get("search"),
		Filter: r.URL.Query().Get("filter"),
	}
	res, err := h.svc.List(r.Context(), q)
	if err != nil {
		httperr.Render(w, r, err)
		return
	}
	render.JSON(w, r, res)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperr.Render(w, r, httperr.BadRequest("invalid_json", err.Error()))
		return
	}
	if err := h.validate.Struct(req); err != nil {
		httperr.Render(w, r, httperr.Validation(err))
		return
	}
	out, err := h.svc.Create(r.Context(), req)
	if err != nil {
		httperr.Render(w, r, err)
		return
	}
	render.Status(r, http.StatusCreated)
	render.JSON(w, r, out)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.Render(w, r, httperr.BadRequest("invalid_id", "id must be UUID"))
		return
	}
	out, err := h.svc.Get(r.Context(), id)
	if err != nil {
		httperr.Render(w, r, err)
		return
	}
	render.JSON(w, r, out)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.Render(w, r, httperr.BadRequest("invalid_id", "id must be UUID"))
		return
	}
	var req UpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperr.Render(w, r, httperr.BadRequest("invalid_json", err.Error()))
		return
	}
	if err := h.validate.Struct(req); err != nil {
		httperr.Render(w, r, httperr.Validation(err))
		return
	}
	out, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		httperr.Render(w, r, err)
		return
	}
	render.JSON(w, r, out)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httperr.Render(w, r, httperr.BadRequest("invalid_id", "id must be UUID"))
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		httperr.Render(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- Helpers ----

func parseLimit(raw string, def, max int) int {
	if raw == "" {
		return def
	}
	var n int
	if _, err := fmt.Sscanf(raw, "%d", &n); err != nil || n <= 0 {
		return def
	}
	if n > max {
		return max
	}
	return n
}
