package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/auth"
	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
)

// Dummy handler that returns 200 OK if reached
func dummyHandler(w http.ResponseWriter, r *http.Request) {
	httperr.RespondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func TestAdminAuth_NoToken_Returns401(t *testing.T) {
	tokenSvc := auth.NewTokenService()

	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(auth.AuthMiddleware(tokenSvc))
		r.Use(auth.RequireAdmin)
		r.Get("/admin/test", dummyHandler)
	})

	req := httptest.NewRequest("GET", "/admin/test", nil)
	// No Authorization header
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d: %s", w.Code, w.Body.String())
	}
}

func TestAdminAuth_CustomerToken_Returns401(t *testing.T) {
	tokenSvc := auth.NewTokenService()

	// Generate a customer token (not admin)
	customerID := uuid.New()
	token, err := tokenSvc.GenerateCustomerToken(customerID)
	if err != nil {
		t.Fatalf("failed to generate customer token: %v", err)
	}

	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(auth.AuthMiddleware(tokenSvc))
		r.Use(auth.RequireAdmin)
		r.Get("/admin/test", dummyHandler)
	})

	req := httptest.NewRequest("GET", "/admin/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with customer token on admin route, got %d: %s", w.Code, w.Body.String())
	}
}

func TestAdminAuth_AdminToken_Returns200(t *testing.T) {
	tokenSvc := auth.NewTokenService()

	adminID := uuid.New()
	token, err := tokenSvc.GenerateAdminToken(adminID, "superadmin")
	if err != nil {
		t.Fatalf("failed to generate admin token: %v", err)
	}

	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(auth.AuthMiddleware(tokenSvc))
		r.Use(auth.RequireAdmin)
		r.Get("/admin/test", dummyHandler)
	})

	req := httptest.NewRequest("GET", "/admin/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 with admin token, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSuperAdminAuth_StaffToken_Returns403(t *testing.T) {
	tokenSvc := auth.NewTokenService()

	adminID := uuid.New()
	token, err := tokenSvc.GenerateAdminToken(adminID, "staff")
	if err != nil {
		t.Fatalf("failed to generate staff token: %v", err)
	}

	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(auth.AuthMiddleware(tokenSvc))
		r.Use(auth.RequireSuperAdmin)
		r.Get("/admin/test", dummyHandler)
	})

	req := httptest.NewRequest("GET", "/admin/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 with staff token on superadmin route, got %d: %s", w.Code, w.Body.String())
	}
}

func TestSuperAdminAuth_SuperadminToken_Returns200(t *testing.T) {
	tokenSvc := auth.NewTokenService()

	adminID := uuid.New()
	token, err := tokenSvc.GenerateAdminToken(adminID, "superadmin")
	if err != nil {
		t.Fatalf("failed to generate superadmin token: %v", err)
	}

	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(auth.AuthMiddleware(tokenSvc))
		r.Use(auth.RequireSuperAdmin)
		r.Get("/admin/test", dummyHandler)
	})

	req := httptest.NewRequest("GET", "/admin/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 with superadmin token, got %d: %s", w.Code, w.Body.String())
	}
}

// TestClaimsInjection verifies that context without AuthMiddleware has no claims
func TestAdminMiddleware_NoClaims_Returns401(t *testing.T) {
	r := chi.NewRouter()
	r.Use(auth.RequireAdmin)
	r.Get("/test", dummyHandler)

	req := httptest.NewRequest("GET", "/test", nil)
	// Empty context — no claims at all
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without any claims in context, got %d", w.Code)
	}
}

// Verify RequireCustomer blocks admin tokens
func TestRequireCustomer_AdminToken_Returns401(t *testing.T) {
	adminID := uuid.New()
	claims := &auth.CustomClaims{AdminID: &adminID, Role: "superadmin"}

	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), auth.ClaimsContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	r.Use(auth.RequireCustomer)
	r.Get("/test", dummyHandler)

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when admin token hits RequireCustomer, got %d", w.Code)
	}
}
