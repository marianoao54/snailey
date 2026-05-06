package auth_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/auth"
)

func TestTokenService(t *testing.T) {
	svc := auth.NewTokenService()

	// Test GenerateCustomerToken
	custID := uuid.New()
	token, err := svc.GenerateCustomerToken(custID)
	if err != nil || token == "" {
		t.Fatalf("Failed to generate customer token: %v", err)
	}

	// Test VerifyToken
	claims, err := svc.VerifyToken(token)
	if err != nil {
		t.Fatalf("Failed to verify token: %v", err)
	}
	if claims.CustomerID.String() != custID.String() {
		t.Errorf("Expected %s, got %s", custID, claims.CustomerID)
	}

	// Test GenerateAdminToken
	adminToken, err := svc.GenerateAdminToken(uuid.New(), "admin")
	if err != nil || adminToken == "" {
		t.Fatalf("Failed to generate admin token")
	}

	// Test GenerateQRToken
	qr, err := svc.GenerateQRToken(custID)
	if err != nil || qr == "" {
		t.Fatalf("Failed to generate QR token")
	}

	// Test GenerateRegistrationToken
	reg, err := svc.GenerateRegistrationToken("+123456789")
	if err != nil || reg == "" {
		t.Fatalf("Failed to generate reg token")
	}

	// Test GenerateRefreshToken
	refresh, err := svc.GenerateRefreshToken()
	if err != nil || refresh == "" {
		t.Fatalf("Failed to generate refresh token")
	}

	// Test JWKS
	jwks := svc.JWKS()
	if len(jwks) == 0 {
		t.Fatalf("Failed to get JWKS")
	}
}

func TestAuthHandlersErrorPaths(t *testing.T) {
	handler := auth.NewHandler(nil, auth.NewTokenService(), nil, nil, nil)

	reqs := []struct {
		method string
		path   string
		fn     func(w http.ResponseWriter, r *http.Request)
	}{
		{"POST", "/request-otp", handler.RequestOTP},
		{"POST", "/verify-otp", handler.VerifyOTP},
		{"POST", "/register", handler.Register},
		{"POST", "/refresh", handler.Refresh},
		{"GET", "/qr", handler.GenerateQR},
		{"PUT", "/me/fcm", handler.UpdateFCM},
	}

	for _, tc := range reqs {
		req, _ := http.NewRequest(tc.method, tc.path, strings.NewReader("{")) // Invalid JSON
		req.Header.Set("Content-Type", "application/json")
		
		// Inject claims to prevent panic
		claims := &auth.CustomClaims{}
		ctx := context.WithValue(req.Context(), auth.ClaimsContextKey, claims)
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		tc.fn(rr, req)
	}
}
