package models

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNumericJSONSerialization(t *testing.T) {
	now := time.Now()
	n := Numeric{
		BedID:     "bed-1",
		PatientID: "patient-1",
		Timestamp: now,
		Values: map[string]float64{
			"HR":   80.0,
			"SpO2": 98.0,
		},
	}

	b, err := json.Marshal(n)
	if err != nil {
		t.Fatalf("failed to marshal Numeric: %v", err)
	}

	var n2 Numeric
	if err := json.Unmarshal(b, &n2); err != nil {
		t.Fatalf("failed to unmarshal Numeric: %v", err)
	}

	if n2.BedID != n.BedID {
		t.Errorf("expected BedID %s, got %s", n.BedID, n2.BedID)
	}
	if !n2.Timestamp.Equal(n.Timestamp) {
		t.Errorf("expected Timestamp %v, got %v", n.Timestamp, n2.Timestamp)
	}
	if n2.Values["HR"] != n.Values["HR"] {
		t.Errorf("expected HR %f, got %f", n.Values["HR"], n2.Values["HR"])
	}
}

func TestWaveformJSONSerialization(t *testing.T) {
	now := time.Now()
	w := Waveform{
		BedID:      "bed-2",
		PatientID:  "patient-2",
		Timestamp:  now,
		SignalType: "ECG",
		Values:     []int32{1, 2, 3, 4, 5},
	}

	b, err := json.Marshal(w)
	if err != nil {
		t.Fatalf("failed to marshal Waveform: %v", err)
	}

	var w2 Waveform
	if err := json.Unmarshal(b, &w2); err != nil {
		t.Fatalf("failed to unmarshal Waveform: %v", err)
	}

	if w2.BedID != w.BedID {
		t.Errorf("expected BedID %s, got %s", w.BedID, w2.BedID)
	}
	if len(w2.Values) != len(w.Values) {
		t.Errorf("expected %d values, got %d", len(w.Values), len(w2.Values))
	}
	for i, v := range w.Values {
		if w2.Values[i] != v {
			t.Errorf("expected value at %d to be %d, got %d", i, v, w2.Values[i])
		}
	}
}

func TestEventWrapper(t *testing.T) {
	n := &Numeric{
		BedID: "bed-1",
	}
	e := Event{
		Type:    EventTypeNumeric,
		Numeric: n,
	}

	b, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("failed to marshal Event: %v", err)
	}

	var e2 Event
	if err := json.Unmarshal(b, &e2); err != nil {
		t.Fatalf("failed to unmarshal Event: %v", err)
	}

	if e2.Type != e.Type {
		t.Errorf("expected Event Type %s, got %s", e.Type, e2.Type)
	}
	if e2.Numeric == nil {
		t.Fatalf("expected Numeric to not be nil")
	}
	if e2.Numeric.BedID != n.BedID {
		t.Errorf("expected Numeric BedID %s, got %s", n.BedID, e2.Numeric.BedID)
	}
	if e2.Waveform != nil {
		t.Errorf("expected Waveform to be nil")
	}
}