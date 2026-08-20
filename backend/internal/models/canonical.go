package models

import "time"

// EventType categorizes the type of medical data event.
type EventType string

const (
	EventTypeNumeric  EventType = "numeric"
	EventTypeWaveform EventType = "waveform"
	EventTypeStatus   EventType = "status"
)

// ConnectionStatus represents the device connection status.
type ConnectionStatus string

const (
	StatusConnected    ConnectionStatus = "connected"
	StatusDisconnected ConnectionStatus = "disconnected"
)

// BedState holds the current state of a patient bed.
type BedState struct {
	BedID      string             `json:"bed_id"`
	PatientID  string             `json:"patient_id"`
	Status     ConnectionStatus   `json:"status"`
	LastUpdate time.Time          `json:"last_update"`
	Numerics   map[string]float64 `json:"numerics,omitempty"`
}

// Numeric represents scalar medical measurements (e.g., HR, SpO2, NIBP).
type Numeric struct {
	BedID     string    `json:"bed_id"`
	PatientID string    `json:"patient_id"`
	Timestamp time.Time `json:"timestamp"`
	// Values uses a map to support multiple measurements simultaneously
	// e.g., "HR": 80, "SpO2": 98
	Values map[string]float64 `json:"values"`
}

// Waveform represents continuous signal data (e.g., ECG, Pleth).
type Waveform struct {
	BedID      string    `json:"bed_id"`
	PatientID  string    `json:"patient_id"`
	Timestamp  time.Time `json:"timestamp"`
	SignalType string    `json:"signal_type"`
	// Values contains the sequential signal data points
	Values []int32 `json:"values"`
}

// Event is the wrapper structure for multiplexing data over the event bus
// and websocket broadcasts.
type Event struct {
	Type     EventType `json:"type"`
	Numeric  *Numeric  `json:"numeric,omitempty"`
	Waveform *Waveform `json:"waveform,omitempty"`
	Status   *BedState `json:"status,omitempty"`
}
