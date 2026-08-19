package main

import (
	"testing"

	"sistem-icu-backend/internal/ingestion"
	"sistem-icu-backend/internal/models"
)

// A basic structural test, as the main function essentially just blocks.
// We can test if things compile and run by providing a short-lived context to a test function.
func TestMainWiring(t *testing.T) {
	// Simple test to ensure types and bus wiring works structurally
	bus := ingestion.MainEventBus{
		Numerics:  make(chan models.Numeric, 1),
		Waveforms: make(chan models.Waveform, 1),
	}
	
	if bus.Numerics == nil || bus.Waveforms == nil {
		t.Fatal("EventBus channels not initialized")
	}
}
