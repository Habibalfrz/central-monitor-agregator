package parser

import (
	"testing"
)

func TestMDCMapper_Map(t *testing.T) {
	mapper := NewMDCMapper()

	tests := []struct {
		name     string
		rawCode  string
		expected string
	}{
		{
			name:     "Exact match",
			rawCode:  "MDC_ECG_HEART_RATE",
			expected: "HR",
		},
		{
			name:     "Substring match with prefix",
			rawCode:  "VENDOR_XYZ_HEART_RATE",
			expected: "HR",
		},
		{
			name:     "Substring match with suffix",
			rawCode:  "PULS_OXIM_SAT_O2_RAW",
			expected: "SpO2",
		},
		{
			name:     "No match falls back to original",
			rawCode:  "UNKNOWN_CODE_123",
			expected: "UNKNOWN_CODE_123",
		},
		{
			name:     "Empty string",
			rawCode:  "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mapper.Map(tt.rawCode); got != tt.expected {
				t.Errorf("MDCMapper.Map(%q) = %q, want %q", tt.rawCode, got, tt.expected)
			}
		})
	}
}
