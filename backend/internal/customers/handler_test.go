package customers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/auth"
	"github.com/marianop/snailey-walker-rewards/backend/internal/customers"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"context"
)

var customerColumns = []string{
	"id", "phone", "email", "first_name", "last_name", "birthday",
	"current_points", "lifetime_points", "visit_count", "fcm_token",
	"locale", "created_at", "updated_at", "last_visit_at", "tier_id",
}

func newTestRouter(t *testing.T) (*chi.Mux, sqlmock.Sqlmock, *db.Queries) {
	t.Helper()
	sqlDb, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	t.Cleanup(func() { sqlDb.Close() })

	queries := db.New(sqlDb)
	handler := customers.NewHandler(queries)

	r := chi.NewRouter()
	// Inject admin claims into context
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			adminID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
			claims := &auth.CustomClaims{AdminID: &adminID}
			ctx := context.WithValue(r.Context(), auth.ClaimsContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	r.Route("/v1/admin/customers", func(r chi.Router) {
		handler.RegisterAdminRoutes(r)
	})
	return r, mock, queries
}

func TestListCustomers_ReturnsEmptyArray(t *testing.T) {
	r, mock, _ := newTestRouter(t)

	mock.ExpectQuery(`SELECT (.+) FROM customers`).
		WillReturnRows(sqlmock.NewRows(customerColumns))

	req := httptest.NewRequest("GET", "/v1/admin/customers", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var result []json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("expected JSON array: %v, body: %s", err, w.Body.String())
	}
	if len(result) != 0 {
		t.Fatalf("expected 0 results, got %d", len(result))
	}
}

func TestCreateCustomer_ReturnsCreated(t *testing.T) {
	r, mock, _ := newTestRouter(t)

	// GetCustomerByPhone returns no rows (no duplicate)
	mock.ExpectQuery(`SELECT (.+) FROM customers WHERE phone`).
		WillReturnRows(sqlmock.NewRows(customerColumns))

	// CreateCustomer
	mock.ExpectQuery(`INSERT INTO customers`).
		WillReturnRows(sqlmock.NewRows(customerColumns).
			AddRow(uuid.New(), "+5491199990001", nil, "Test", nil, nil,
				int64(0), int64(0), int32(0), nil, "es_AR",
				time.Now(), time.Now(), nil, nil))

	body := `{"phone":"+5491199990001","first_name":"Test"}`
	req := httptest.NewRequest("POST", "/v1/admin/customers", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateCustomer_MissingPhone(t *testing.T) {
	r, _, _ := newTestRouter(t)

	body := `{"first_name":"Test"}`
	req := httptest.NewRequest("POST", "/v1/admin/customers", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing phone, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGetCustomer_InvalidID(t *testing.T) {
	r, _, _ := newTestRouter(t)

	req := httptest.NewRequest("GET", "/v1/admin/customers/not-a-uuid", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid ID, got %d", w.Code)
	}
}

func TestAdjustPoints_MissingReason(t *testing.T) {
	r, _, _ := newTestRouter(t)

	id := uuid.New().String()
	body := `{"delta":500}`
	req := httptest.NewRequest("POST", "/v1/admin/customers/"+id+"/adjust-points", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing reason, got %d: %s", w.Code, w.Body.String())
	}
}
