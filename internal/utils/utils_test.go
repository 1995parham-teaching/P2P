package utils

import (
	"testing"
)

func TestFillString(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		length   int
		padding  byte
		expected string
	}{
		{
			name:     "needs padding",
			s:        "test",
			length:   10,
			padding:  ':',
			expected: "test::::::",
		},
		{
			name:     "exact length",
			s:        "test",
			length:   4,
			padding:  ':',
			expected: "test",
		},
		{
			name:     "longer than length",
			s:        "teststring",
			length:   4,
			padding:  ':',
			expected: "test",
		},
		{
			name:     "empty string",
			s:        "",
			length:   5,
			padding:  ':',
			expected: ":::::",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FillString(tt.s, tt.length, tt.padding)
			if result != tt.expected {
				t.Errorf("FillString() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestTrimPadding(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		padding  string
		expected string
	}{
		{
			name:     "with padding",
			s:        "test::::::",
			padding:  ":",
			expected: "test",
		},
		{
			name:     "no padding",
			s:        "test",
			padding:  ":",
			expected: "test",
		},
		{
			name:     "all padding",
			s:        "::::::",
			padding:  ":",
			expected: "",
		},
		{
			name:     "empty string",
			s:        "",
			padding:  ":",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TrimPadding(tt.s, tt.padding)
			if result != tt.expected {
				t.Errorf("TrimPadding() = %q, want %q", result, tt.expected)
			}
		})
	}
}
