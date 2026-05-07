package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	_ "github.com/lib/pq"

	"github.com/marianop/snailey-walker-rewards/backend/internal/auth"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/events"
	"github.com/marianop/snailey-walker-rewards/backend/internal/notifications"
	"github.com/marianop/snailey-walker-rewards/backend/internal/scanner"
	"github.com/marianop/snailey-walker-rewards/backend/internal/settings"
	"github.com/marianop/snailey-walker-rewards/backend/internal/checkins"
	"github.com/marianop/snailey-walker-rewards/backend/internal/coupons"
	"github.com/marianop/snailey-walker-rewards/backend/internal/customers"
	"github.com/marianop/snailey-walker-rewards/backend/internal/tiers"
	"github.com/marianop/snailey-walker-rewards/backend/internal/transactions"
)

func main() {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/snaileywalker?sslmode=disable"
	}

	conn, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to db: %v", err)
	}

	queries := db.New(conn)
	tokenSvc := auth.NewTokenService()
	otpSvc := auth.NewOTPService()
	emailSvc := notifications.NewEmailService()
	waSvc := notifications.NewWhatsAppService(os.Getenv("USE_WHATSAPP_OTP") == "true")

	authHandler := auth.NewHandler(queries, tokenSvc, otpSvc, emailSvc, waSvc)
	adminAuthHandler := auth.NewAdminHandler(queries, tokenSvc, authHandler)

	tiersSvc := tiers.NewService(queries)
	tiersHandler := tiers.NewHandler(queries)
	txHandler := transactions.NewHandler(queries, tiersSvc)
	settingsHandler := settings.NewHandler(queries)
	eventsHandler := events.NewHandler(queries, conn)
	scannerHandler := scanner.NewHandler(queries, tokenSvc)
	checkinsHandler := checkins.NewHandler(queries)
	couponsHandler := coupons.NewHandler(queries, tokenSvc)
	customersHandler := customers.NewHandler(queries)

	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:8080", "https://*.snaileywalker.com"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(middleware.Logger)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	r.Route("/v1", func(r chi.Router) {
		checkinsHandler.RegisterRoutes(r)
		couponsHandler.RegisterRoutes(r)

		r.Route("/auth", func(r chi.Router) {
			authHandler.RegisterRoutes(r)
		})
		r.Route("/tiers", func(r chi.Router) {
			tiersHandler.RegisterPublicRoutes(r)
		})
		r.Route("/events", func(r chi.Router) {
			eventsHandler.RegisterPublicRoutes(r)
		})

		r.Route("/admin", func(r chi.Router) {
			r.Route("/auth", func(r chi.Router) {
				adminAuthHandler.RegisterRoutes(r)
			})

			r.Group(func(r chi.Router) {
				r.Use(auth.AuthMiddleware(tokenSvc))
				r.Use(auth.RequireAdmin)

				r.Route("/tiers", func(r chi.Router) {
					tiersHandler.RegisterAdminRoutes(r)
				})
				r.Route("/transactions", func(r chi.Router) {
					txHandler.RegisterAdminRoutes(r)
				})
				r.Route("/settings", func(r chi.Router) {
					settingsHandler.RegisterAdminRoutes(r)
				})
				r.Route("/events", func(r chi.Router) {
					eventsHandler.RegisterAdminRoutes(r)
				})
				r.Route("/scanner", func(r chi.Router) {
					scannerHandler.RegisterAdminRoutes(r)
				})
				r.Route("/coupons", func(r chi.Router) {
					couponsHandler.RegisterAdminRoutes(r)
				})
				r.Route("/customers", func(r chi.Router) {
					customersHandler.RegisterAdminRoutes(r)
				})
				r.Route("/tables", func(r chi.Router) {
					checkinsHandler.RegisterAdminRoutes(r)
				})
			})
		})
	})

	log.Println("API server listening on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
