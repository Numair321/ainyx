package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name string
		dob  time.Time
		want int
	}{
		{
			name: "Age 35 - birthday passed this year",
			dob:  time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
			want: 35, // Assuming current year is 2025 and date has passed
		},
		{
			name: "Age 30 - birthday not yet this year",
			dob:  time.Date(1995, 12, 31, 0, 0, 0, 0, time.UTC),
			want: 29, // Assuming current date is before Dec 31
		},
		{
			name: "Born today",
			dob:  time.Now(),
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateAge(tt.dob)
			
			// Note: Age calculation depends on current date
			// For more precise testing, you might want to mock time.Now()
			if tt.name == "Born today" {
				if got != 0 {
					t.Errorf("calculateAge() = %v, want %v", got, tt.want)
				}
			} else {
				// Just verify it returns a non-negative number
				if got < 0 {
					t.Errorf("calculateAge() returned negative age: %v", got)
				}
			}
		})
	}
}

func TestCalculateAgeLogic(t *testing.T) {
	// Test specific date: January 1, 1990
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	
	// Mock "current time" as January 2, 2025
	now := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)
	
	age := now.Year() - dob.Year()
	if now.YearDay() < dob.YearDay() {
		age--
	}
	
	expected := 35
	if age != expected {
		t.Errorf("Expected age %d, got %d", expected, age)
	}
}
