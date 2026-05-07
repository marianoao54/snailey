package notifications

import (
	"fmt"
	"strings"
	"time"
)

// TemplateContext provides all values available for placeholder replacement in notification templates.
type TemplateContext struct {
	Title         string
	Location      string
	EventStartsAt time.Time
	FirstName     string // only for personalized templates (birthday)
	CouponValue   int    // only for birthday
	ValidityDays  int    // only for birthday
}

// RenderTemplate replaces all supported placeholders in a template string.
func RenderTemplate(template string, ctx TemplateContext) string {
	location := ctx.Location
	if location == "" {
		location = "Snailey Walker"
	}

	firstName := ctx.FirstName
	if firstName == "" {
		firstName = "vos"
	}

	replacements := map[string]string{
		"{title}":         ctx.Title,
		"{location}":      location,
		"{date}":          ctx.EventStartsAt.Format("02/01"),
		"{time}":          formatTime(ctx.EventStartsAt),
		"{first_name}":    firstName,
		"{coupon_value}":  formatCurrency(ctx.CouponValue),
		"{validity_days}": fmt.Sprintf("%d días", ctx.ValidityDays),
	}

	result := template
	for placeholder, value := range replacements {
		result = strings.ReplaceAll(result, placeholder, value)
	}
	return result
}

// formatTime returns time in HH:MM format, or empty string if zero time.
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("15:04")
}

// formatCurrency formats an integer (pesos) to AR style: 5000 → "$5.000"
func formatCurrency(n int) string {
	if n <= 0 {
		return "$0"
	}

	s := fmt.Sprintf("%d", n)
	// Insert dots as thousands separator from right to left
	var result []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result = append(result, '.')
		}
		result = append(result, byte(c))
	}
	return "$" + string(result)
}

// allowedPlaceholders defines which placeholders are valid for each template key prefix.
var allowedPlaceholders = map[string][]string{
	"template_event_":          {"{title}", "{location}", "{date}", "{time}"},
	"template_birthday_coupon": {"{first_name}", "{coupon_value}", "{validity_days}"},
}

// ValidateTemplatePlaceholders checks that a template string only uses allowed placeholders
// for the given setting key. Returns an error message if invalid placeholders are found.
func ValidateTemplatePlaceholders(settingKey, template string) error {
	// Find the matching allowed set
	var allowed []string
	for prefix, placeholders := range allowedPlaceholders {
		if strings.HasPrefix(settingKey, prefix) {
			allowed = placeholders
			break
		}
	}
	if allowed == nil {
		// Not a template key, no validation needed
		return nil
	}

	// Build set of allowed placeholders
	allowedSet := make(map[string]bool, len(allowed))
	for _, p := range allowed {
		allowedSet[p] = true
	}

	// All possible placeholders
	allPlaceholders := []string{"{title}", "{location}", "{date}", "{time}", "{first_name}", "{coupon_value}", "{validity_days}"}

	// Check for disallowed placeholders in template
	var invalid []string
	for _, p := range allPlaceholders {
		if strings.Contains(template, p) && !allowedSet[p] {
			invalid = append(invalid, p)
		}
	}

	if len(invalid) > 0 {
		allowedList := strings.Join(allowed, ", ")
		return fmt.Errorf("Los templates de %s no pueden usar %s. Usá %s.",
			templateTypeLabel(settingKey), strings.Join(invalid, ", "), allowedList)
	}
	return nil
}

// templateTypeLabel returns a human-readable label for a template setting key.
func templateTypeLabel(key string) string {
	if strings.HasPrefix(key, "template_event_") {
		return "evento"
	}
	if strings.HasPrefix(key, "template_birthday_") {
		return "cumpleaños"
	}
	return key
}
