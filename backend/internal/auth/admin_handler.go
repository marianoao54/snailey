package auth

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
	"golang.org/x/crypto/bcrypt"
)

type AdminHandler struct {
	queries  *db.Queries
	tokenSvc *TokenService
	authH    *Handler // shared reference for issueAndPersistRefreshToken
	validate *validator.Validate
}

func NewAdminHandler(queries *db.Queries, tokenSvc *TokenService, authH *Handler) *AdminHandler {
	return &AdminHandler{
		queries:  queries,
		tokenSvc: tokenSvc,
		authH:    authH,
		validate: validator.New(),
	}
}

func (h *AdminHandler) RegisterRoutes(r chi.Router) {
	r.Post("/login", h.Login)
}

func (h *AdminHandler) Login(w http.ResponseWriter, r *http.Request) {
	var payload AdminLoginPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httperr.RespondError(w, err, "BAD_REQUEST", "Invalid body", http.StatusBadRequest)
		return
	}
	if err := h.validate.Struct(payload); err != nil {
		httperr.RespondError(w, err, "VALIDATION_FAILED", err.Error(), http.StatusBadRequest)
		return
	}

	admin, err := h.queries.GetAdminByEmail(r.Context(), payload.Email)
	if err != nil {
		httperr.RespondError(w, nil, "INVALID_CREDENTIALS", "Credenciales incorrectas", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(payload.Password)); err != nil {
		httperr.RespondError(w, nil, "INVALID_CREDENTIALS", "Credenciales incorrectas", http.StatusUnauthorized)
		return
	}

	access, _ := h.tokenSvc.GenerateAdminToken(admin.ID, admin.Role)
	refreshPlain, err := h.authH.issueAndPersistRefreshToken(r, nil, &admin.ID)
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to create session", http.StatusInternalServerError)
		return
	}

	httperr.RespondJSON(w, http.StatusOK, AdminLoginResponse{
		AccessToken:  access,
		RefreshToken: refreshPlain,
		Admin:        admin,
	})
}
