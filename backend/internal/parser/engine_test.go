package parser

import (
	"testing"
)

func TestDummyParser_Parse(t *testing.T) {
	parser := NewDummyParser("bed-1", "pat-1")

	// Test data generation
	result, err := parser.Parse([]byte("dummy raw data"))

	if err != nil {
		t.Fatalf("Parse failed with error: %v", err)
	}

	if len(result.Numerics) != 1 {
		t.Errorf("Expected 1 numeric record, got %d", len(result.Numerics))
	} else {
		num := result.Numerics[0]
		if num.BedID != "bed-1" || num.PatientID != "pat-1" {
			t.Errorf("Numeric IDs mismatched. Bed: %s, Patient: %s", num.BedID, num.PatientID)
		}

		if _, ok := num.Values["HR"]; !ok {
			t.Errorf("Missing HR value in numeric record")
		}
		if _, ok := num.Values["SpO2"]; !ok {
			t.Errorf("Missing SpO2 value in numeric record")
		}
	}

	if len(result.Waveforms) != 1 {
		t.Errorf("Expected 1 waveform record, got %d", len(result.Waveforms))
	} else {
		wave := result.Waveforms[0]
		if wave.BedID != "bed-1" || wave.PatientID != "pat-1" {
			t.Errorf("Waveform IDs mismatched. Bed: %s, Patient: %s", wave.BedID, wave.PatientID)
		}
		if wave.SignalType != "ECG" {
			t.Errorf("Expected ECG signal type, got %s", wave.SignalType)
		}
		if len(wave.Values) != 20 {
			t.Errorf("Expected 20 waveform points, got %d", len(wave.Values))
		}
	}
}
