package notifications

import (
	"testing"
)

func TestBuildNotificationBody_CustomMessage(t *testing.T) {
	p := EventNotificationPayload{
		EventTitle:    "Noche de Mezcal",
		EventLocation: "Honduras 5618",
		HoursBefore:   24,
		CustomMessage: "Mañana en {location}: {title}. ¡Te esperamos!",
	}
	body := BuildNotificationBody(p)
	expected := "Mañana en Honduras 5618: Noche de Mezcal. ¡Te esperamos!"
	if body != expected {
		t.Fatalf("expected %q, got %q", expected, body)
	}
}

func TestBuildNotificationBody_CustomMessageEmptyLocation(t *testing.T) {
	p := EventNotificationPayload{
		EventTitle:    "Jazz Night",
		EventLocation: "",
		HoursBefore:   3,
		CustomMessage: "Esta noche en {location}: {title}",
	}
	body := BuildNotificationBody(p)
	expected := "Esta noche en Snailey Walker: Jazz Night"
	if body != expected {
		t.Fatalf("expected %q, got %q", expected, body)
	}
}

func TestBuildNotificationBody_DefaultTemplate24h(t *testing.T) {
	p := EventNotificationPayload{
		EventTitle:  "Test Event",
		HoursBefore: 24,
	}
	body := BuildNotificationBody(p)
	expected := "Mañana: Test Event"
	if body != expected {
		t.Fatalf("expected %q, got %q", expected, body)
	}
}

func TestBuildNotificationBody_DefaultTemplate3h(t *testing.T) {
	p := EventNotificationPayload{
		EventTitle:  "Test Event",
		HoursBefore: 3,
	}
	body := BuildNotificationBody(p)
	expected := "En 3hs: Test Event"
	if body != expected {
		t.Fatalf("expected %q, got %q", expected, body)
	}
}

func TestBuildNotificationBody_DefaultTemplate1h(t *testing.T) {
	p := EventNotificationPayload{
		EventTitle:  "Test Event",
		HoursBefore: 1,
	}
	body := BuildNotificationBody(p)
	expected := "¡Empieza pronto! Test Event"
	if body != expected {
		t.Fatalf("expected %q, got %q", expected, body)
	}
}
