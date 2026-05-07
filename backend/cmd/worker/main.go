package main

import (
	"context"
	"database/sql"
	encoding_json "encoding/json"
	"os"
	"time"

	github_uuid "github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/notifications"
	"github.com/marianop/snailey-walker-rewards/backend/internal/nulls"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/sqlc-dev/pqtype"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})
	log.Info().Msg("Worker starting...")

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = os.Getenv("DATABASE_URL") // fallback for compatibility
	}
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/snaileywalker?sslmode=disable"
	}

	conn, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to db")
	}
	defer conn.Close()

	if err := conn.Ping(); err != nil {
		log.Fatal().Err(err).Msg("failed to ping db")
	}

	queries := db.New(conn)
	fcmCredsPath := os.Getenv("FCM_CREDENTIALS_JSON_PATH") // empty means will try default

	notifService, err := notifications.NewService(context.Background(), queries, fcmCredsPath)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to init notification service")
	}

	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	log.Info().Msg("Worker heartbeat started - 60s loop")

	lastBirthdayRun := time.Time{}
	lastTokenCleanup := time.Time{}

	runPoll := func() {
		log.Info().Msg("Worker running polling loop")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		if err := notifService.ProcessPendingJobs(ctx, 100); err != nil {
			log.Error().Err(err).Msg("error processing pending jobs")
		}
		cancel()

		// Daily birthday cron job at 09:00 ART
		loc, _ := time.LoadLocation("America/Argentina/Buenos_Aires")
		now := time.Now().In(loc)
		if now.Hour() == 9 && (lastBirthdayRun.IsZero() || lastBirthdayRun.Day() != now.Day()) {
			log.Info().Msg("Running daily birthday cron job")
			ctxBg, cancelBg := context.WithTimeout(context.Background(), 2*time.Minute)
			processBirthdays(ctxBg, queries, notifService)
			cancelBg()
			lastBirthdayRun = now
		}

		// Daily cleanup of expired refresh tokens at 04:00 ART
		if now.Hour() == 4 && (lastTokenCleanup.IsZero() || lastTokenCleanup.Day() != now.Day()) {
			log.Info().Msg("Running daily refresh token cleanup")
			ctxClean, cancelClean := context.WithTimeout(context.Background(), 30*time.Second)
			if err := queries.DeleteExpiredRefreshTokens(ctxClean); err != nil {
				log.Error().Err(err).Msg("failed to cleanup expired refresh tokens")
			} else {
				log.Info().Msg("expired refresh tokens cleaned up")
			}
			cancelClean()
			lastTokenCleanup = now
		}
	}

	// Run immediately
	runPoll()

	for range ticker.C {
		runPoll()
	}
}

func processBirthdays(ctx context.Context, q *db.Queries, notifService *notifications.Service) {
	customers, err := q.GetCustomersWithBirthdayToday(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to fetch customers with birthday today")
		return
	}

	// Read birthday config from settings cache
	validityDays := notifService.Settings.GetInt(ctx, "birthday_coupon_validity_days", 15)
	couponValue := notifService.Settings.GetInt(ctx, "birthday_coupon_value", 5000)

	log.Info().
		Int("validity_days", validityDays).
		Int("coupon_value", couponValue).
		Msg("Birthday config loaded from settings")

	for _, c := range customers {
		// Create birthday coupon
		couponID, _ := github_uuid.NewV7()
		qrToken := github_uuid.New().String()
		_, err := q.CreateCoupon(ctx, db.CreateCouponParams{
			ID:         couponID,
			CustomerID: c.ID,
			RewardType: "birthday",
			QrToken:    qrToken,
			Status:     "active",
			ExpiresAt:  time.Now().Add(time.Duration(validityDays) * 24 * time.Hour),
		})
		if err != nil {
			log.Error().Err(err).Str("customer_id", c.ID.String()).Msg("Failed to issue birthday coupon")
			continue
		}

		// Queue notification with birthday context
		jobID, _ := github_uuid.NewV7()
		payloadJSON, _ := encoding_json.Marshal(map[string]interface{}{
			"coupon_id":      couponID.String(),
			"reward_type":    "birthday",
			"coupon_value":   couponValue,
			"validity_days":  validityDays,
			"first_name":     c.FirstName,
		})
		_, _ = q.CreateNotificationJob(ctx, db.CreateNotificationJobParams{
			ID:          jobID,
			CustomerID:  nulls.NullUUID{UUID: c.ID, Valid: true},
			JobType:     "birthday",
			Payload:     pqtype.NullRawMessage{RawMessage: payloadJSON, Valid: true},
			ScheduledAt: time.Now(),
			EventID:     nulls.NullUUID{Valid: false},
			TargetType:  "specific_customer",
		})
	}
	log.Info().Int("count", len(customers)).Msg("Issued birthday coupons")
}
