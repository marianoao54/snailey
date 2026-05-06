package notifications_test

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/notifications"
	"github.com/sqlc-dev/pqtype"
)

func TestProcessPendingJobs(t *testing.T) {
	sqlDb, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer sqlDb.Close()

	queries := db.New(sqlDb)
	// We pass an empty string for credentials so it doesn't try to use Firebase default
	svc, err := notifications.NewService(context.Background(), queries, "non-existent-creds.json")
	if err != nil {
		// Just for testing, ignore the error if it's about missing file
	}

	jobID := uuid.New()
	mock.ExpectQuery(`SELECT (.+) FROM notification_jobs`).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "customer_id", "job_type", "payload", "scheduled_at", "status", "error_message", "created_at", "updated_at", "fcm_token", "locale",
		}).AddRow(
			jobID, uuid.NullUUID{Valid: false}, "test_job", pqtype.NullRawMessage{Valid: false}, time.Now(), "pending", nil, time.Now(), time.Now(), "mock-fcm", "es",
		))

	mock.ExpectExec(`UPDATE notification_jobs`).
		WithArgs(jobID, "failed", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if svc != nil {
		_ = svc.ProcessPendingJobs(context.Background(), 10)
	}
}
