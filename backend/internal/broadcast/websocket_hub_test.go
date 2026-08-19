package broadcast

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type TestMessage struct {
	Text string `json:"text"`
}

func TestHub_Broadcast(t *testing.T) {
	hub := NewHub()
	go hub.Run()
	defer hub.Stop()

	server := httptest.NewServer(hub)
	defer server.Close()

	// Convert http:// to ws://
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	// Connect two clients
	ws1, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to connect client 1: %v", err)
	}
	defer ws1.Close()

	ws2, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to connect client 2: %v", err)
	}
	defer ws2.Close()

	// Wait briefly for registration
	time.Sleep(100 * time.Millisecond)

	hub.clientsMu.RLock()
	if len(hub.clients) != 2 {
		hub.clientsMu.RUnlock()
		t.Fatalf("Expected 2 clients, got %d", len(hub.clients))
	}
	hub.clientsMu.RUnlock()

	// Send a message
	msg := TestMessage{Text: "hello world"}
	hub.Broadcast <- msg

	// Read from clients
	var received1, received2 TestMessage
	ws1.SetReadDeadline(time.Now().Add(time.Second))
	err = ws1.ReadJSON(&received1)
	if err != nil {
		t.Fatalf("Client 1 read error: %v", err)
	}

	ws2.SetReadDeadline(time.Now().Add(time.Second))
	err = ws2.ReadJSON(&received2)
	if err != nil {
		t.Fatalf("Client 2 read error: %v", err)
	}

	if received1.Text != msg.Text || received2.Text != msg.Text {
		t.Errorf("Broadcast failed. Expected %s, got %s and %s", msg.Text, received1.Text, received2.Text)
	}

	// Disconnect client 1
	ws1.Close()
	
	// Wait briefly for unregistration
	time.Sleep(100 * time.Millisecond)
	
	hub.clientsMu.RLock()
	if len(hub.clients) != 1 {
		hub.clientsMu.RUnlock()
		t.Errorf("Expected 1 client after disconnect, got %d", len(hub.clients))
	} else {
		hub.clientsMu.RUnlock()
	}
}
