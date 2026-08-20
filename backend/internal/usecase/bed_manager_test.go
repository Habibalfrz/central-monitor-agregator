package usecase

import (
	"context"
	"testing"
	"time"

	"sistem-icu-backend/internal/models"
)

func TestBedManager(t *testing.T) {
	broadcastChan := make(chan interface{}, 10)
	bm := NewBedManager(50*time.Millisecond, broadcastChan)

	// Test UpdateFromNumeric
	num := &models.Numeric{
		BedID:     "bed-1",
		PatientID: "patient-1",
		Timestamp: time.Now(),
		Values:    map[string]float64{"HR": 80.0},
	}
	bm.UpdateFromNumeric(num)

	// Check status transition event was emitted
	select {
	case rawEvent := <-broadcastChan:
		event := rawEvent.(models.Event)
		if event.Type != models.EventTypeStatus {
			t.Errorf("Expected status event, got %v", event.Type)
		}
	default:
		t.Error("Expected status event but channel was empty")
	}

	// Check numeric event was forwarded
	select {
	case rawEvent := <-broadcastChan:
		event := rawEvent.(models.Event)
		if event.Type != models.EventTypeNumeric {
			t.Errorf("Expected numeric event, got %v", event.Type)
		}
	default:
		t.Error("Expected numeric event but channel was empty")
	}

	// Check state
	state, exists := bm.GetBedState("bed-1")
	if !exists {
		t.Fatal("Expected bed-1 to exist")
	}
	if state.Status != models.StatusConnected {
		t.Errorf("Expected connected status, got %v", state.Status)
	}
	if state.Numerics["HR"] != 80.0 {
		t.Errorf("Expected HR 80.0, got %v", state.Numerics["HR"])
	}

	// Start watchdog
	ctx, cancel := context.WithCancel(context.Background())
	bm.StartWatchdog(ctx)

	// Wait for timeout
	time.Sleep(100 * time.Millisecond)

	// Check state became disconnected
	state, _ = bm.GetBedState("bed-1")
	if state.Status != models.StatusDisconnected {
		t.Errorf("Expected disconnected status after timeout, got %v", state.Status)
	}

	cancel()
}
