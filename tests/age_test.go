package models

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name     string
		dob      time.Time
		expected int
	}{
		{
			name:     "birthday has passed this year",
			dob:      time.Date(1990, 1, 15, 0, 0, 0, 0, time.UTC),
			expected: time.Now().Year() - 1990,
		},
		{
			name:     "birthday has not passed this year",
			dob:      time.Date(1990, 12, 25, 0, 0, 0, 0, time.UTC),
			expected: time.Now().Year() - 1990 - 1,
		},
		{
			name:     "birthday is today",
			dob:      time.Date(time.Now().Year()-30, time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC),
			expected: 30,
		},
		{
			name:     "recent birthday (one day before today)",
			dob:      time.Date(time.Now().Year()-25, time.Now().Month(), time.Now().Day()-1, 0, 0, 0, 0, time.UTC),
			expected: 25,
		},
		{
			name:     "upcoming birthday (one day after today)",
			dob:      time.Date(time.Now().Year()-25, time.Now().Month(), time.Now().Day()+1, 0, 0, 0, 0, time.UTC),
			expected: 24,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			age := CalculateAge(tt.dob)
			if age != tt.expected {
				t.Errorf("CalculateAge(%v) = %d, want %d", tt.dob, age, tt.expected)
			}
		})
	}
}

func TestCalculateAge_Specific_Dates(t *testing.T) {
	// Test with specific dates to avoid year-dependent tests
	today := time.Now()

	tests := []struct {
		name     string
		dob      time.Time
		expected int
	}{
		{
			name: "exactly 35 years old (birthday passed)",
			dob: time.Date(
				today.Year()-35,
				time.Month(5),
				10,
				0, 0, 0, 0,
				time.UTC,
			),
			expected: 35,
		},
		{
			name: "exactly 25 years old (birthday passed)",
			dob: time.Date(
				today.Year()-25,
				time.Month(3),
				15,
				0, 0, 0, 0,
				time.UTC,
			),
			expected: 25,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			age := CalculateAge(tt.dob)

			// For dates in the past months, age should be correct
			if today.Month() > time.Month(5) {
				if age != tt.expected {
					t.Errorf("CalculateAge(%v) = %d, want %d", tt.dob, age, tt.expected)
				}
			}
		})
	}
}

func BenchmarkCalculateAge(b *testing.B) {
	dob := time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CalculateAge(dob)
	}
}
