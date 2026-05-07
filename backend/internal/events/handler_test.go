package events

import (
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
