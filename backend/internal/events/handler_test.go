package events

import (
	"encoding/json"
	"testing"
)

func TestValidateSchedules_Default(t *testing.T) {
	schedules := []NotificationSchedule{
		{HoursBefore: 24},
		{HoursBefore: 3},
	}
	if err := validateSchedules(schedules); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

func TestValidateSchedules_DuplicateHoursBefore(t *testing.T) {
	schedules := []NotificationSchedule{
		{HoursBefore: 24, CustomMessage: "first"},
		{HoursBefore: 24, CustomMessage: "second"},
	}
	err := validateSchedules(schedules)
	if err == nil {
		t.Fatal("expected error for duplicate hours_before")
	}
}

func TestValidateSchedules_NegativeHoursBefore(t *testing.T) {
	schedules := []NotificationSchedule{
		{HoursBefore: -1},
	}
	err := validateSchedules(schedules)
	if err == nil {
		t.Fatal("expected error for negative hours_before")
	}
}

func TestValidateSchedules_ExceedsMax(t *testing.T) {
	schedules := []NotificationSchedule{
		{HoursBefore: 9000},
	}
	err := validateSchedules(schedules)
	if err == nil {
		t.Fatal("expected error for hours_before > 8760")
	}
}

func TestValidateSchedules_CustomMessageTooLong(t *testing.T) {
	longMsg := ""
	for i := 0; i < 201; i++ {
		longMsg += "x"
	}
	schedules := []NotificationSchedule{
		{HoursBefore: 24, CustomMessage: longMsg},
	}
	err := validateSchedules(schedules)
	if err == nil {
		t.Fatal("expected error for custom_message > 200 chars")
	}
}

func TestValidateSchedules_TooManySchedules(t *testing.T) {
	schedules := make([]NotificationSchedule, 11)
	for i := 0; i < 11; i++ {
		schedules[i] = NotificationSchedule{HoursBefore: i + 1}
	}
	err := validateSchedules(schedules)
	if err == nil {
		t.Fatal("expected error for > 10 schedules")
	}
}

func TestValidateSchedules_Empty(t *testing.T) {
	err := validateSchedules([]NotificationSchedule{})
	if err != nil {
		t.Fatalf("empty schedules should be valid, got: %v", err)
	}
}

func TestSortSchedulesDesc(t *testing.T) {
	schedules := []NotificationSchedule{
		{HoursBefore: 3},
		{HoursBefore: 168},
		{HoursBefore: 24},
		{HoursBefore: 1},
	}
	sortSchedulesDesc(schedules)
	if schedules[0].HoursBefore != 168 || schedules[3].HoursBefore != 1 {
		t.Fatalf("expected descending order, got: %v", schedules)
	}
}

func TestUpdateEventPayload_IsPublishedFieldExists(t *testing.T) {
	// Verify the IsPublished field is parsed from JSON so the handler can detect and reject it
	payload := `{"is_published": true}`
	var p UpdateEventPayload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		t.Fatalf("failed to parse payload: %v", err)
	}
	if p.IsPublished == nil || *p.IsPublished != true {
		t.Fatal("expected is_published to be parsed so handler can reject it")
	}
}

func TestUpdateEventPayload_IsPublishedOmitted(t *testing.T) {
	// When is_published is not in the payload, the field should be nil
	payload := `{"title": "test"}`
	var p UpdateEventPayload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		t.Fatalf("failed to parse payload: %v", err)
	}
	if p.IsPublished != nil {
		t.Fatal("expected is_published to be nil when omitted from payload")
	}
}

func TestValidateSchedules_ZeroHoursBefore(t *testing.T) {
	schedules := []NotificationSchedule{
		{HoursBefore: 0},
	}
	err := validateSchedules(schedules)
	if err == nil {
		t.Fatal("expected error for hours_before = 0")
	}
}

func TestValidateSchedules_MaxBoundary(t *testing.T) {
	// 8760 should be valid (exactly 1 year)
	schedules := []NotificationSchedule{
		{HoursBefore: 8760},
	}
	if err := validateSchedules(schedules); err != nil {
		t.Fatalf("expected 8760 to be valid, got: %v", err)
	}

	// 8761 should be invalid
	schedules = []NotificationSchedule{
		{HoursBefore: 8761},
	}
	if err := validateSchedules(schedules); err == nil {
		t.Fatal("expected error for hours_before = 8761")
	}
}

// NOTE: Integration tests for auto-regeneration (edit published event → cancel+recreate jobs),
// PATCH is_published → 400, starts_at past on published → 400, and unpublish behavior
// require DB access. Documented in TD-226, will be added with testcontainers-go (TD-209).
