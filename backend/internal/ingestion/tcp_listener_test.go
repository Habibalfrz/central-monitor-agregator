package ingestion

import (
	"context"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"sistem-icu-backend/internal/models"
)

func TestTCPListener(t *testing.T) {
	// Create channels for the event bus
	numChan := make(chan models.Numeric, 100)
	waveChan := make(chan models.Waveform, 100)

	eventBus := MainEventBus{
		Numerics:  numChan,
		Waveforms: waveChan,
	}

	// Find an available port
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to find available port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	// Initialize TCP Listener
	tcpListener := TCPListener{
		Port:     port,
		EventBus: eventBus,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(1)

	// Start listener in background
	go func() {
		defer wg.Done()
		err := tcpListener.Start(ctx)
		if err != nil {
			t.Errorf("TCPListener.Start returned error: %v", err)
		}
	}()

	// Wait a moment for server to start
	time.Sleep(100 * time.Millisecond)

	// Connect to the server
	conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Fatalf("Failed to connect to listener: %v", err)
	}
	defer conn.Close()

	// Send some dummy data
	testData := []byte("OBX|1|NM|12345^MDC_ECG_HEART_RATE^MDC||85|bpm|||||R\nOBX|2|WAV|12345^MDC_ECG_ELEC_POTL_I^MDC||-10 0 10 20||||||R\n")
	_, err = conn.Write(testData)
	if err != nil {
		t.Fatalf("Failed to write to connection: %v", err)
	}

	// Verify we receive parsed data on the event bus channels
	// The DummyParser always returns 1 Numeric and 1 Waveform per Parse call
	timeout := time.After(2 * time.Second)

	receivedNum := false
	receivedWave := false

	for !receivedNum || !receivedWave {
		select {
		case num := <-numChan:
			if num.BedID == "" || num.PatientID == "" {
				t.Errorf("Received invalid Numeric: %+v", num)
			}
			if len(num.Values) == 0 {
				t.Errorf("Received Numeric with no values")
			}
			receivedNum = true
		case wave := <-waveChan:
			if wave.BedID == "" || wave.PatientID == "" {
				t.Errorf("Received invalid Waveform: %+v", wave)
			}
			if len(wave.Values) == 0 {
				t.Errorf("Received Waveform with no values")
			}
			receivedWave = true
		case <-timeout:
			t.Fatalf("Timed out waiting for parsed data on event bus channels. Num received: %v, Wave received: %v", receivedNum, receivedWave)
		}
	}

	// Cancel context to stop server
	cancel()

	// Wait for server to shut down (with timeout)
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Server shut down successfully
	case <-time.After(2 * time.Second):
		t.Error("Timed out waiting for server to shut down")
	}
}

func TestTCPListener_ContextCancellation(t *testing.T) {
	// Find an available port
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to find available port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()

	tcpListener := TCPListener{
		Port: port,
		EventBus: MainEventBus{
			Numerics:  make(chan models.Numeric, 1),
			Waveforms: make(chan models.Waveform, 1),
		},
	}

	ctx, cancel := context.WithCancel(context.Background())

	// Cancel immediately to test shutdown
	cancel()

	err = tcpListener.Start(ctx)
	if err != nil {
		t.Errorf("Expected nil error on context cancellation, got: %v", err)
	}
}
