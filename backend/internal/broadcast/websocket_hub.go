package broadcast

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"sistem-icu-backend/internal/models"
)

const (
	writeWait = 10 * time.Second
	pingPeriod = 54 * time.Second
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for the aggregator
	},
}

// Hub manages websocket clients and broadcasts data to them.
type Hub struct {
	clients    map[*websocket.Conn]bool
	clientsMu  sync.RWMutex
	Broadcast  chan models.Event
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
	stop       chan struct{}
}

// NewHub creates a new Hub instance.
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*websocket.Conn]bool),
		Broadcast:  make(chan models.Event, 256), // Buffer the broadcast channel
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
		stop:       make(chan struct{}),
	}
}

// Run starts the hub's main loop.
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clientsMu.Lock()
			h.clients[client] = true
			h.clientsMu.Unlock()
		case client := <-h.unregister:
			h.clientsMu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				client.Close()
			}
			h.clientsMu.Unlock()
		case message := <-h.Broadcast:
			h.clientsMu.RLock()
			for client := range h.clients {
				client.SetWriteDeadline(time.Now().Add(writeWait))
				err := client.WriteJSON(message)
				if err != nil {
					// Cannot easily delete from map while iterating in RLock
					// Send to unregister channel instead
					go func(c *websocket.Conn) {
						h.unregister <- c
					}(client)
				}
			}
			h.clientsMu.RUnlock()
		case <-h.stop:
			h.clientsMu.Lock()
			for client := range h.clients {
				client.Close()
				delete(h.clients, client)
			}
			h.clientsMu.Unlock()
			return
		}
	}
}

// Stop stops the hub.
func (h *Hub) Stop() {
	close(h.stop)
}

// ServeHTTP handles websocket upgrade requests.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("websocket upgrade error: %v", err)
		return
	}
	h.register <- conn

	// Basic read loop to handle ping/pong and close events
	go func() {
		defer func() {
			h.unregister <- conn
		}()
		conn.SetReadLimit(512)
		// We don't expect messages from client, but we need to read to process control messages
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Printf("websocket read error: %v", err)
				}
				break
			}
		}
	}()
}
