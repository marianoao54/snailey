package auth

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name     string
		birthday time.Time
		wantMin  int
		wantMax  int
	}{
		{"30 years ago", time.Now().AddDate(-30, 0, 0), 29, 30},
		{"18 years ago", time.Now().AddDate(-18, 0, 0), 17, 18},
		{"17 years ago", time.Now().AddDate(-17, 0, 0), 16, 17},
		{"100 years ago", time.Now().AddDate(-100, 0, 0), 99, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			age := calculateAge(tt.birthday)
			if age < tt.wantMin || age > tt.wantMax {
				t.Errorf("calculateAge(%v) = %d, want between %d and %d", tt.birthday, age, tt.wantMin, tt.wantMax)
			}
		})
	}
}

func TestJoinQuoted(t *testing.T) {
	tests := []struct {
		input    []string
		expected string
	}{
		{[]string{"first_name"}, `"first_name"`},
		{[]string{"first_name", "birthday"}, `"first_name","birthday"`},
		{[]string{}, ""},
	}
	for _, tt := range tests {
		got := joinQuoted(tt.input)
		if got != tt.expected {
			t.Errorf("joinQuoted(%v) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestUpdateMePayloadValidation_BirthdayTooYoung(t *testing.T) {
	bday := time.Now().AddDate(-17, 0, 0)
	age := calculateAge(bday)
	if age >= 18 {
		t.Fatalf("expected age < 18, got %d", age)
	}
}

func TestUpdateMePayloadValidation_BirthdayTooOld(t *testing.T) {
	bday := time.Now().AddDate(-101, 0, 0)
	age := calculateAge(bday)
	if age <= 100 {
		t.Fatalf("expected age > 100, got %d", age)
	}
}

func TestUpdateMePayloadValidation_BirthdayValid(t *testing.T) {
	bday := time.Now().AddDate(-25, 0, 0)
	age := calculateAge(bday)
	if age < 18 || age > 100 {
		t.Fatalf("expected age 18-100, got %d", age)
	}
}
