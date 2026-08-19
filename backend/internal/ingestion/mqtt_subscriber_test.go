package ingestion

import (
	"context"
	"testing"
	"time"

	"sistem-icu-backend/internal/models"
)

func TestMQTTSubscriber_HandleMessage(t *testing.T) {
	// A simple test since we use a real MQTT client which is hard to mock without interfaces
	// This just tests that our subscriber struct can be initialized
	eventBus := MainEventBus{
		Numerics:  make(chan models.Numeric, 10),
		Waveforms: make(chan models.Waveform, 10),
	}

	sub := MQTTSubscriber{
		BrokerURL: "tcp://localhost:1883",
		Topic:     "icu/ventilators/#",
		ClientID:  "test-client",
		EventBus:  eventBus,
	}

	if sub.BrokerURL != "tcp://localhost:1883" {
		t.Errorf("Expected BrokerURL tcp://localhost:1883, got %s", sub.BrokerURL)
	}

	// For a more comprehensive test, we would need to mock the mqtt.Client
	// or run a local MQTT broker in the tests (e.g., using testcontainers)
}

func TestMQTTSubscriber_Start_Cancellation(t *testing.T) {
	eventBus := MainEventBus{
		Numerics:  make(chan models.Numeric, 10),
		Waveforms: make(chan models.Waveform, 10),
	}

	sub := MQTTSubscriber{
		BrokerURL: "tcp://invalid-host:1883", // This will fail to connect
		Topic:     "icu/ventilators/#",
		ClientID:  "test-client",
		EventBus:  eventBus,
	}

	ctx, cancel := context.WithCancel(context.Background())

	errChan := make(chan error)
	go func() {
		errChan <- sub.Start(ctx)
	}()

	// Since it's an invalid host, it should fail to connect immediately
	// If it was a valid host, it would block until we cancel the context

	// Wait a bit and then cancel just in case
	time.Sleep(100 * time.Millisecond)
	cancel()

	err := <-errChan
	if err == nil {
		t.Error("Expected error connecting to invalid host, got nil")
	}
}
