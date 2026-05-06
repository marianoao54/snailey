package tiers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/auth"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/tiers"
)

func TestListTiers(t *testing.T) {
	sqlDb, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer sqlDb.Close()

	queries := db.New(sqlDb)
	handler := tiers.NewHandler(queries)

	mock.ExpectQuery(`SELECT (.+) FROM tiers`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "slug", "points_required", "sort_order", "image_url", "description", "benefits_json", "created_at", "updated_at"}).
			AddRow("00000000-0000-0000-0000-000000000000", "Tier 1", "tier-1", 4, 5, "img", "desc", []byte("{}"), time.Now(), time.Now()))

	req, _ := http.NewRequest("GET", "/tiers", nil)
	rr := httptest.NewRecorder()

	handler.ListTiers(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}

func TestTiersHandlersErrorPaths(t *testing.T) {
	handler := tiers.NewHandler(nil)
	reqs := []struct {
		method string
		path   string
		fn     func(w http.ResponseWriter, r *http.Request)
	}{
		{"POST", "/", handler.CreateTier},
		{"PATCH", "/bad-id", handler.UpdateTier},
		{"DELETE", "/bad-id", handler.DeleteTier},
	}

	for _, tc := range reqs {
		req, _ := http.NewRequest(tc.method, tc.path, strings.NewReader("{")) // Invalid JSON
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		tc.fn(rr, req)
	}
}

func TestDeleteTier_StaffReturns403(t *testing.T) {
	tokenSvc := auth.NewTokenService()
	sqlDb, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer sqlDb.Close()

	queries := db.New(sqlDb)
	handler := tiers.NewHandler(queries)

	r := chi.NewRouter()
	r.Use(auth.AuthMiddleware(tokenSvc))
	r.Use(auth.RequireAdmin)
	r.Route("/tiers", func(r chi.Router) {
		handler.RegisterAdminRoutes(r)
	})

	_ = mock // no DB calls expected — middleware blocks first

	staffID := uuid.New()
	token, _ := tokenSvc.GenerateAdminToken(staffID, "staff")

	req, _ := http.NewRequest("DELETE", "/tiers/"+uuid.New().String(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for staff delete tier, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestDeleteTier_SuperadminReturns204(t *testing.T) {
	tokenSvc := auth.NewTokenService()
	sqlDb, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer sqlDb.Close()

	queries := db.New(sqlDb)
	handler := tiers.NewHandler(queries)

	r := chi.NewRouter()
	r.Use(auth.AuthMiddleware(tokenSvc))
	r.Use(auth.RequireAdmin)
	r.Route("/tiers", func(r chi.Router) {
		handler.RegisterAdminRoutes(r)
	})

	tierID := uuid.New()
	mock.ExpectExec(`DELETE FROM tiers`).
		WithArgs(tierID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	adminID := uuid.New()
	token, _ := tokenSvc.GenerateAdminToken(adminID, "superadmin")

	req, _ := http.NewRequest("DELETE", "/tiers/"+tierID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204 for superadmin delete tier, got %d: %s", rr.Code, rr.Body.String())
	}
}
