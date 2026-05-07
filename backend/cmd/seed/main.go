package main

import (
	"context"
	"database/sql"
	"encoding/json"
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

	// Add default setting (legacy — uses UpsertSetting so it always overwrites)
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

	// Seed notification templates and birthday config (ON CONFLICT DO NOTHING — won't overwrite admin customizations)
	seedSettings := map[string]interface{}{
		"template_event_far":       "Mañana en Snailey Walker: {title}",
		"template_event_near":      "Hoy: {title} a las {time}",
		"template_event_imminent":  "En unas horas: {title}",
		"template_event_starting":  "¡Empieza pronto! {title}",
		"template_birthday_coupon": "¡Feliz cumpleaños, {first_name}! Te regalamos {coupon_value}. Válido por {validity_days}.",

		"birthday_coupon_validity_days": 15,
		"birthday_coupon_value":         5000,
	}

	seededCount := 0
	for key, value := range seedSettings {
		valJSON, _ := json.Marshal(value)
		if err := queries.SeedSetting(ctx, db.SeedSettingParams{
			Key:       key,
			ValueJson: valJSON,
		}); err != nil {
			log.Printf("Failed to seed setting %s: %v", key, err)
		} else {
			seededCount++
		}
	}
	log.Printf("Seeded %d notification/birthday settings (skipped existing)", seededCount)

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
