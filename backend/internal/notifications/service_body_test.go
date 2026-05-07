package notifications

import (
	"testing"
)

// Tests for custom_message path (uses RenderTemplate directly, no cache needed)

func TestBuildNotificationBody_CustomMessage(t *testing.T) {
	p := EventNotificationPayload{
		EventTitle:    "Noche de Mezcal",
		EventLocation: "Honduras 5618",
		HoursBefore:   24,
		CustomMessage: "Mañana en {location}: {title}. ¡Te esperamos!",
	}
	result := RenderTemplate(p.CustomMessage, TemplateContext{
		Title:    p.EventTitle,
		Location: p.EventLocation,
	})
	expected := "Mañana en Honduras 5618: Noche de Mezcal. ¡Te esperamos!"
	if result != expected {
		t.Fatalf("expected %q, got %q", expected, result)
	}
}

func TestBuildNotificationBody_CustomMessageEmptyLocation(t *testing.T) {
	p := EventNotificationPayload{
		EventTitle:    "Jazz Night",
		EventLocation: "",
		HoursBefore:   3,
		CustomMessage: "Esta noche en {location}: {title}",
	}
	result := RenderTemplate(p.CustomMessage, TemplateContext{
		Title:    p.EventTitle,
		Location: p.EventLocation,
	})
	expected := "Esta noche en Snailey Walker: Jazz Night"
	if result != expected {
		t.Fatalf("expected %q, got %q", expected, result)
	}
}

// NOTE: Tests for default template selection (24h, 3h, 1h) now require
// a SettingsCache with seeded values. These are covered by templates_test.go
// (RenderTemplate unit tests) and E2E verification.
// Integration tests with mock DB will be added in TD-209 (testcontainers-go).
