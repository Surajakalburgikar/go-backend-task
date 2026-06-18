package utils

import (
	"testing"
	"time"
)

func TestCalculateAgeAt(t *testing.T) {
	tests := []struct {
		name     string
		dob      time.Time
		at       time.Time
		expected int
	}{
		{
			name:     "regular birthday not reached yet",
			dob:      time.Date(1990, time.May, 10, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2025, time.May, 9, 0, 0, 0, 0, time.UTC),
			expected: 34,
		},
		{
			name:     "regular birthday reached today",
			dob:      time.Date(1990, time.May, 10, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2025, time.May, 10, 0, 0, 0, 0, time.UTC),
			expected: 35,
		},
		{
			name:     "regular birthday passed",
			dob:      time.Date(1990, time.May, 10, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2025, time.May, 11, 0, 0, 0, 0, time.UTC),
			expected: 35,
		},
		{
			name:     "leap year birthday in leap year - day before",
			dob:      time.Date(2000, time.February, 29, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2004, time.February, 28, 0, 0, 0, 0, time.UTC),
			expected: 3,
		},
		{
			name:     "leap year birthday in leap year - day of",
			dob:      time.Date(2000, time.February, 29, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2004, time.February, 29, 0, 0, 0, 0, time.UTC),
			expected: 4,
		},
		{
			name:     "leap year birthday in non-leap year - day before (Feb 28)",
			dob:      time.Date(2000, time.February, 29, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2001, time.February, 28, 0, 0, 0, 0, time.UTC),
			expected: 0,
		},
		{
			name:     "leap year birthday in non-leap year - day of (March 1)",
			dob:      time.Date(2000, time.February, 29, 0, 0, 0, 0, time.UTC),
			at:       time.Date(2001, time.March, 1, 0, 0, 0, 0, time.UTC),
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateAgeAt(tt.dob, tt.at)
			if result != tt.expected {
				t.Errorf("CalculateAgeAt(%v, %v) = %d; expected %d", tt.dob, tt.at, result, tt.expected)
			}
		})
	}
}
