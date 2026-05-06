package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/nulls"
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
	ctx := context.Background()

	// Add default setting
	adminId := nulls.NullUUID{Valid: false}
	_, err = queries.UpsertSetting(ctx, db.UpsertSettingParams{
		Key:              "points_per_ars",
		ValueJson:        []byte("1"),
		UpdatedByAdminID: adminId,
	})
	if err != nil {
		log.Printf("Failed to seed setting: %v", err)
	} else {
		log.Println("Seeded settings")
	}

	baseURL := os.Getenv("PUBLIC_WEB_URL")
	if baseURL == "" {
		baseURL = "http://localhost:3000" // Default for dev, flutter might need 10.0.2.2 depending on emulator but usually they replace localhost internally or we can pass it via env
	}

	tiers := []struct {
		Name           string
		Slug           string
		PointsRequired int64
		SortOrder      int32
	}{
		{"The Regular", "the-regular", 0, 1},
		{"The Classic", "the-classic", 50000, 2},
		{"The Ritual", "the-ritual", 100000, 3},
		{"The House Legend", "the-house-legend", 250000, 4},
		{"The Inner Circle", "the-inner-circle", 500000, 5},
	}

	for _, t := range tiers {
		id, _ := uuid.NewV7()
		imageUrl := baseURL + "/images/tiers/" + t.Slug + ".png"
		
		_, err := queries.CreateTier(ctx, db.CreateTierParams{
			ID:             id,
			Name:           t.Name,
			Slug:           t.Slug,
			PointsRequired: t.PointsRequired,
			SortOrder:      t.SortOrder,
			ImageUrl:       nulls.NewNullStringValid(imageUrl),
			BenefitsJson:   []byte("[]"),
		})
		if err != nil {
			log.Printf("Failed to seed tier %s: %v", t.Name, err)
		} else {
			log.Printf("Seeded tier %s", t.Name)
		}
	}
}
