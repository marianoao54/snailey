package checkins_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/checkins"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/DATA-DOG/go-sqlmock"
)

func TestIdempotency(t *testing.T) {
	sqlDb, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock db: %v", err)
	}
	defer sqlDb.Close()

	queries := db.New(sqlDb)
	_ = checkins.NewHandler(queries)

	ctx := context.Background()
	customerID := uuid.New()
	tableID := uuid.New()

	mock.ExpectQuery(`SELECT count\(\*\)`).
		WithArgs(customerID, tableID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	count, err := queries.CheckCheckinExistsToday(ctx, db.CheckCheckinExistsTodayParams{
		CustomerID: customerID,
		TableID:    tableID,
	})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if count != 1 {
		t.Errorf("Expected count 1, got %d", count)
	}
}
