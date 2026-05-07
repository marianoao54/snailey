package notifications

import (
	"testing"
	"time"
)

func TestRenderTemplate_AllPlaceholders(t *testing.T) {
	ctx := TemplateContext{
		Title:         "Noche de Mezcal",
		Location:      "Honduras 5618",
		EventStartsAt: time.Date(2026, 5, 15, 21, 30, 0, 0, time.UTC),
		FirstName:     "Mariano",
		CouponValue:   5000,
		ValidityDays:  15,
	}
	tpl := "{title} en {location} el {date} a las {time}. Hola {first_name}, ganaste {coupon_value} por {validity_days}."
	result := RenderTemplate(tpl, ctx)
	expected := "Noche de Mezcal en Honduras 5618 el 15/05 a las 21:30. Hola Mariano, ganaste $5.000 por 15 días."
	if result != expected {
		t.Fatalf("expected %q, got %q", expected, result)
	}
}

func TestRenderTemplate_EmptyLocation(t *testing.T) {
	ctx := TemplateContext{
		Title: "Jazz Night",
	}
	result := RenderTemplate("{title} en {location}", ctx)
	expected := "Jazz Night en Snailey Walker"
	if result != expected {
		t.Fatalf("expected %q, got %q", expected, result)
	}
}

func TestRenderTemplate_EmptyFirstName(t *testing.T) {
	ctx := TemplateContext{}
	result := RenderTemplate("Hola {first_name}", ctx)
	if result != "Hola vos" {
		t.Fatalf("expected 'Hola vos', got %q", result)
	}
}

func TestRenderTemplate_UnsupportedPlaceholder(t *testing.T) {
	ctx := TemplateContext{Title: "Test"}
	result := RenderTemplate("{title} {unsupported}", ctx)
	// Unsupported placeholders should remain as-is
	expected := "Test {unsupported}"
	if result != expected {
		t.Fatalf("expected %q, got %q", expected, result)
	}
}

func TestFormatCurrency(t *testing.T) {
	tests := []struct {
		input    int
		expected string
	}{
		{0, "$0"},
		{-1, "$0"},
		{500, "$500"},
		{1000, "$1.000"},
		{5000, "$5.000"},
		{10000, "$10.000"},
		{100000, "$100.000"},
		{1000000, "$1.000.000"},
	}
	for _, tt := range tests {
		got := formatCurrency(tt.input)
		if got != tt.expected {
			t.Errorf("formatCurrency(%d) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestValidateTemplatePlaceholders_EventValid(t *testing.T) {
	err := ValidateTemplatePlaceholders("template_event_far", "Mañana: {title} en {location} a las {time}")
	if err != nil {
		t.Fatalf("expected valid, got: %v", err)
	}
}

func TestValidateTemplatePlaceholders_EventInvalid(t *testing.T) {
	err := ValidateTemplatePlaceholders("template_event_far", "Hola {first_name}, mañana hay {title}")
	if err == nil {
		t.Fatal("expected error for {first_name} in event template")
	}
}

func TestValidateTemplatePlaceholders_BirthdayValid(t *testing.T) {
	err := ValidateTemplatePlaceholders("template_birthday_coupon", "¡Feliz cumple, {first_name}! Ganaste {coupon_value} por {validity_days}.")
	if err != nil {
		t.Fatalf("expected valid, got: %v", err)
	}
}

func TestValidateTemplatePlaceholders_BirthdayInvalid(t *testing.T) {
	err := ValidateTemplatePlaceholders("template_birthday_coupon", "{first_name}, hay un evento: {title}")
	if err == nil {
		t.Fatal("expected error for {title} in birthday template")
	}
}

func TestValidateTemplatePlaceholders_NonTemplateKey(t *testing.T) {
	err := ValidateTemplatePlaceholders("points_per_ars", "anything {title} goes")
	if err != nil {
		t.Fatalf("non-template keys should not be validated, got: %v", err)
	}
}
