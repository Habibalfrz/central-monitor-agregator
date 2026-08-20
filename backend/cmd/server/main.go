package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"sistem-icu-backend/internal/broadcast"
	"sistem-icu-backend/internal/ingestion"
	"sistem-icu-backend/internal/models"
)

func main() {
	// Initialize context that listens for OS signals
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle SIGINT and SIGTERM for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		log.Println("Received termination signal. Initiating graceful shutdown...")
		cancel()
	}()

	log.Println("Starting ICU Aggregator Backend...")

	// Initialize the Main Event Bus channels
	mainEventBus := ingestion.MainEventBus{
		Numerics:  make(chan models.Numeric, 1000),
		Waveforms: make(chan models.Waveform, 5000),
	}

	// Initialize WebSocket Hub
	hub := broadcast.NewHub()

	var wg sync.WaitGroup

	// Start WebSocket Hub in a goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		hub.Run()
	}()

	// Start HTTP Server for WebSockets on :3000
	wg.Add(1)
	go func() {
		defer wg.Done()

		mux := http.NewServeMux()
		mux.Handle("/ws", hub)

		server := &http.Server{
			Addr:    ":3000",
			Handler: mux,
		}

		// Run server in a goroutine so it doesn't block
		go func() {
			log.Println("WebSocket server starting on :3000/ws")
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("WebSocket server error: %v", err)
			}
		}()

		// Wait for context cancellation to shutdown the server
		<-ctx.Done()
		log.Println("Shutting down WebSocket server...")

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("WebSocket server shutdown error: %v", err)
		}
		hub.Stop()
	}()

	// Start a goroutine to forward Main Event Bus messages to the WebSocket Hub
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case num := <-mainEventBus.Numerics:
				event := models.Event{
					Type:    models.EventTypeNumeric,
					Numeric: &num,
				}
				select {
				case hub.Broadcast <- event:
				default:
					log.Println("Warning: WebSocket broadcast channel full, dropping numeric")
				}
			case wave := <-mainEventBus.Waveforms:
				event := models.Event{
					Type:     models.EventTypeWaveform,
					Waveform: &wave,
				}
				select {
				case hub.Broadcast <- event:
				default:
					log.Println("Warning: WebSocket broadcast channel full, dropping waveform")
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	// Start TCP Listener
	tcpListener := ingestion.TCPListener{
		Port:     9000,
		EventBus: mainEventBus,
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := tcpListener.Start(ctx); err != nil {
			log.Printf("TCP Listener stopped with error: %v", err)
		}
	}()

	// Start MQTT Subscriber
	mqttSubscriber := ingestion.MQTTSubscriber{
		BrokerURL: "tcp://localhost:1883",
		Topic:     "icu/+/data", // Subscribe to all beds data
		ClientID:  "icu-aggregator-backend",
		EventBus:  mainEventBus,
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := mqttSubscriber.Start(ctx); err != nil {
			log.Printf("MQTT Subscriber stopped with error: %v", err)
		}
	}()

	// Wait for all components to finish shutdown
	<-ctx.Done()
	log.Println("Waiting for components to shut down...")
	wg.Wait()
	log.Println("Shutdown complete.")
}
