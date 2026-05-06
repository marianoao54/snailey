// Package <feature> provides HTTP handlers for the <feature> domain.
//
// TEMPLATE USAGE:
//   1. Copy to backend/internal/<feature>/handler.go
//   2. Replace <Feature> (PascalCase) and <feature> (lowercase) globally
//   3. Adjust request/response structs to match types.go
//   4. Wire into cmd/api/main.go via NewHandler(svc).Routes()
//
// Conventions enforced:
//   - All public methods take ctx via r.Context()
//   - Domain errors -> mapped via httperr.Map (one place)
//   - JSON encoding via render.JSON (chi/render)
//   - Validation via go-playground/validator on request structs
//   - Pagination via cursor (opaque string), not offset
package <feature>

import (
	"encoding/json"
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

// Routes returns a sub-router mounted by the parent.
//
// Mounted at /v1/<feature> for customer-facing routes,
// or /v1/admin/<feature> for admin routes (use AdminRoutes).
func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.list)
	r.Post("/", h.create)
	r.Get("/{id}", h.get)
	r.Patch("/{id}", h.update)
	r.Delete("/{id}", h.delete)
	return r
}

// ---- Handlers ----

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := ListQuery{
		Cursor: r.URL.Query().Get("cursor"),
		Limit:  parseLimit(r.URL.Query().Get("limit"), 20, 100),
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
