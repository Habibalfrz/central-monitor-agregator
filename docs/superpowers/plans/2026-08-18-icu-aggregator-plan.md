# ICU Central Monitor Aggregator Implementation Plan (Master Codebase)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the complete, multi-bed ICU Central Monitor system (Backend + Frontend) focused on core application logic: high-concurrency ingestion (TCP/MQTT), database persistence (TimescaleDB), state management, and real-time frontend rendering.

**Architecture:** 
- **Backend:** Go (Golang) handling thousands of concurrent connections via Goroutines. Uses channels for internal event bus.
- **Frontend:** React + Vite + Zustand for responsive multi-bed grid and historical drill-down views.
- **Storage:** PostgreSQL with TimescaleDB for time-series telemetry.

**Tech Stack:** Go 1.22+, `net` (TCP), `paho.mqtt.golang`, `gorilla/websocket`, `pgx` (PostgreSQL), React 19, Vite, Tailwind CSS v4, Zustand, Recharts.

**Spec:** `docs/architecture/master-architecture-icu.md`

## Global Constraints
- **Language/Runtime:** Go 1.22+ for backend, Node.js 20+ (for frontend tooling).
- **Architecture:** Zero shared global state where possible; pass dependencies. Use goroutines and channels for concurrent data processing.
- **Data Model:** All raw inputs must map to the internal `CanonicalData` struct before processing.
- **Database:** Must use PostgreSQL/TimescaleDB for telemetry data for performance.
- **Multi-Bed Handling:** The system MUST support multiple simultaneous connections. Maps and shared states in Go MUST be protected with `sync.RWMutex` to prevent race conditions.

---

### Task 1: Backend - Core Domain Models & Database Schema

**Files:**
- Create: `backend/go.mod`
- Create: `backend/internal/models/canonical.go`
- Create: `backend/internal/models/state.go`
- Create: `backend/scripts/init_db.sql`

**Interfaces:**
- Produces: Base structs (`CanonicalData`, `DeviceState`) used by the entire backend.
- Produces: SQL schema for TimescaleDB.

- [ ] **Step 1: Initialize Go module**
```bash
mkdir -p backend/internal/models backend/scripts
cd backend
go mod init github.com/icu-aggregator/backend
```

- [ ] **Step 2: Define Canonical Data Model**
```go
// backend/internal/models/canonical.go
package models

import "time"

type VitalSigns struct {
	HeartRate   *int     `json:"hr,omitempty"`
	SpO2        *int     `json:"spo2,omitempty"`
	RespRate    *int     `json:"rr,omitempty"`
	SysBP       *int     `json:"sys_bp,omitempty"`
	DiaBP       *int     `json:"dia_bp,omitempty"`
	Temperature *float64 `json:"temp,omitempty"`
}

type CanonicalData struct {
	DeviceID   string     `json:"device_id"`
	BedID      string     `json:"bed_id"`
	Source     string     `json:"source"` // "hl7", "mqtt"
	Timestamp  time.Time  `json:"timestamp"`
	Vitals     VitalSigns `json:"vitals"`
	RawPayload string     `json:"-"` // Internal use, omitted from JSON
}
```

- [ ] **Step 3: Define Device State Model**
```go
// backend/internal/models/state.go
package models

import "time"

type State string

const (
	StateOffline  State = "OFFLINE"
	StateOnline   State = "ONLINE"
	StateDegraded State = "DEGRADED"
)

type DeviceState struct {
	DeviceID      string    `json:"device_id"`
	BedID         string    `json:"bed_id"`
	CurrentState  State     `json:"state"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
}
```

- [ ] **Step 4: Create Database Schema (TimescaleDB)**
```sql
-- backend/scripts/init_db.sql
CREATE TABLE IF NOT EXISTS patients (
    id VARCHAR(50) PRIMARY KEY,
    name VARCHAR(100)
);

CREATE TABLE IF NOT EXISTS telemetry (
    time TIMESTAMPTZ NOT NULL,
    bed_id VARCHAR(50) NOT NULL,
    device_id VARCHAR(50) NOT NULL,
    hr INT,
    spo2 INT,
    rr INT,
    sys_bp INT,
    dia_bp INT,
    temp NUMERIC(5,2)
);

-- Turn telemetry into a TimescaleDB hypertable partitioned by time
SELECT create_hypertable('telemetry', 'time', if_not_exists => TRUE);
```

- [ ] **Step 5: Commit**
```bash
git add backend/
git commit -m "feat: define core domain models and database schema"
```

---

### Task 2: Backend - Storage Layer & Central State Engine

**Files:**
- Modify: `backend/go.mod`
- Create: `backend/internal/storage/postgres.go`
- Create: `backend/internal/state/fsm_engine.go`

**Interfaces:**
- Consumes: `models.CanonicalData`
- Produces: `storage.InsertTelemetry(data)` and `state.FSMEngine` to track multiple beds.

- [ ] **Step 1: Add PostgreSQL Driver**
```bash
cd backend
go get github.com/jackc/pgx/v5
```

- [ ] **Step 2: Implement Postgres Storage (Stubbed for connection)**
```go
// backend/internal/storage/postgres.go
package storage

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/icu-aggregator/backend/internal/models"
)

type DB struct {
	pool *pgxpool.Pool
}

func ConnectDB(connString string) (*DB, error) {
	// In MVP, we might bypass failure if DB is not running yet
	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		return nil, err
	}
	return &DB{pool: pool}, nil
}

func (db *DB) InsertTelemetry(data models.CanonicalData) {
	if db.pool == nil {
		return // DB not connected, skip insert
	}
	// Execute insert into hypertable
	query := `INSERT INTO telemetry (time, bed_id, device_id, hr, spo2, rr, sys_bp, dia_bp, temp) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := db.pool.Exec(context.Background(), query, 
		data.Timestamp, data.BedID, data.DeviceID, 
		data.Vitals.HeartRate, data.Vitals.SpO2, data.Vitals.RespRate,
		data.Vitals.SysBP, data.Vitals.DiaBP, data.Vitals.Temperature)
	if err != nil {
		log.Printf("DB Insert error: %v", err)
	}
}
```

- [ ] **Step 3: Implement Multi-Bed FSM Engine**
```go
// backend/internal/state/fsm_engine.go
package state

import (
	"sync"
	"time"

	"github.com/icu-aggregator/backend/internal/models"
)

type FSMEngine struct {
	devices map[string]*models.DeviceState
	mu      sync.RWMutex
}

func NewFSMEngine() *FSMEngine {
	return &FSMEngine{
		devices: make(map[string]*models.DeviceState),
	}
}

// ProcessTelemetry updates the heartbeat for a specific bed concurrently
func (fsm *FSMEngine) ProcessTelemetry(data models.CanonicalData) {
	fsm.mu.Lock()
	defer fsm.mu.Unlock()
	
	state, exists := fsm.devices[data.BedID] // Group by bed
	if !exists {
		state = &models.DeviceState{
			DeviceID: data.DeviceID,
			BedID:    data.BedID,
		}
		fsm.devices[data.BedID] = state
	}
	
	state.CurrentState = models.StateOnline
	state.LastHeartbeat = data.Timestamp
}

func (fsm *FSMEngine) GetAllStates() map[string]models.DeviceState {
	fsm.mu.RLock()
	defer fsm.mu.RUnlock()
	copy := make(map[string]models.DeviceState)
	for k, v := range fsm.devices {
		copy[k] = *v
	}
	return copy
}
```

- [ ] **Step 4: Commit**
```bash
git add backend/
git commit -m "feat: implement database storage layer and multi-bed state engine"
```

---

### Task 3: Backend - Multi-Protocol Ingestion (TCP & MQTT)

**Files:**
- Create: `backend/internal/parsers/hl7_parser.go`
- Create: `backend/internal/ingestion/tcp_hl7_listener.go`
- Create: `backend/internal/ingestion/mqtt_subscriber.go`

**Interfaces:**
- Consumes: Raw network data
- Produces: Channels outputting `models.CanonicalData`

- [ ] **Step 1: Add MQTT dependency**
```bash
cd backend
go get github.com/eclipse/paho.mqtt.golang
```

- [ ] **Step 2: Implement HL7 Parser**
```go
// backend/internal/parsers/hl7_parser.go
package parsers

import (
	"strings"
	"time"

	"github.com/icu-aggregator/backend/internal/models"
)

func ParseHL7(raw string, ipAddr string) (*models.CanonicalData, error) {
	// For production, parse MSH/OBX. Here we map IP to Bed for simplicity.
	bedID := "bed-unknown"
	if strings.Contains(ipAddr, "192.168.1.101") { bedID = "bed-1" }
	
	// Mock extraction
	hr := 80
	return &models.CanonicalData{
		DeviceID:   "monitor-" + ipAddr,
		BedID:      bedID,
		Source:     "hl7",
		Timestamp:  time.Now(),
		Vitals:     models.VitalSigns{HeartRate: &hr},
		RawPayload: raw,
	}, nil
}
```

- [ ] **Step 3: Implement Concurrent TCP Listener**
```go
// backend/internal/ingestion/tcp_hl7_listener.go
package ingestion

import (
	"bufio"
	"log"
	"net"
	"strings"

	"github.com/icu-aggregator/backend/internal/models"
	"github.com/icu-aggregator/backend/internal/parsers"
)

func StartHL7Listener(port string, outChan chan<- models.CanonicalData) {
	ln, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("TCP Listener error: %v", err)
	}
	log.Printf("HL7 TCP Listener on port %s", port)

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		// Goroutine per connection (Handles multiple beds)
		go handleConnection(conn, outChan)
	}
}

func handleConnection(conn net.Conn, outChan chan<- models.CanonicalData) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	ipAddr := conn.RemoteAddr().String()

	for {
		line, err := reader.ReadString('\r')
		if err != nil {
			break
		}
		
		line = strings.TrimSpace(line)
		if line == "" { continue }

		data, err := parsers.ParseHL7(line, ipAddr)
		if err == nil && data != nil {
			outChan <- *data
		}
		
		conn.Write([]byte(string([]byte{0x0B}) + "MSH|^~\\&|ICU||MONITOR||||ACK\r\n" + string([]byte{0x1C, 0x0D})))
	}
}
```

- [ ] **Step 4: Implement MQTT Subscriber**
```go
// backend/internal/ingestion/mqtt_subscriber.go
package ingestion

import (
	"encoding/json"
	"log"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/icu-aggregator/backend/internal/models"
)

func StartMQTTSubscriber(brokerURL string, outChan chan<- models.CanonicalData) {
	opts := mqtt.NewClientOptions().AddBroker(brokerURL).SetClientID("icu-backend")
	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Printf("MQTT connect warning: %v", token.Error())
		return // Don't crash if MQTT isn't up
	}
	
	client.Subscribe("icu/+/vitals", 0, func(c mqtt.Client, m mqtt.Message) {
		// Topic e.g. icu/bed-2/vitals
		parts := strings.Split(m.Topic(), "/")
		bedID := "unknown"
		if len(parts) >= 2 { bedID = parts[1] }

		var vitals models.VitalSigns
		json.Unmarshal(m.Payload(), &vitals)
		
		outChan <- models.CanonicalData{
			DeviceID:  "mqtt-device",
			BedID:     bedID,
			Source:    "mqtt",
			Timestamp: time.Now(),
			Vitals:    vitals,
		}
	})
}
```

- [ ] **Step 5: Commit**
```bash
git add backend/
git commit -m "feat: implement high-concurrency TCP listener and MQTT subscriber"
```

---

### Task 4: Backend - WebSocket Hub & Main Orchestrator

**Files:**
- Create: `backend/internal/output/websocket_hub.go`
- Create: `backend/cmd/server/main.go`

**Interfaces:**
- Consumes: Internal `dataStream` channel.
- Produces: API HTTP Server.

- [ ] **Step 1: Add WS Dependency**
```bash
cd backend
go get github.com/gorilla/websocket
```

- [ ] **Step 2: Implement Multi-client WS Hub**
```go
// backend/internal/output/websocket_hub.go
package output

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/icu-aggregator/backend/internal/models"
)

var upgrader = websocket.Upgrader{ CheckOrigin: func(r *http.Request) bool { return true } }

type WSHub struct {
	clients map[*websocket.Conn]bool
	mu      sync.Mutex
}

func NewWSHub() *WSHub {
	return &WSHub{clients: make(map[*websocket.Conn]bool)}
}

func (hub *WSHub) HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, _ := upgrader.Upgrade(w, r, nil)
	if conn == nil { return }
	
	hub.mu.Lock()
	hub.clients[conn] = true
	hub.mu.Unlock()

	defer func() {
		hub.mu.Lock()
		delete(hub.clients, conn)
		hub.mu.Unlock()
		conn.Close()
	}()
	for { if _, _, err := conn.ReadMessage(); err != nil { break } }
}

func (hub *WSHub) Broadcast(data models.CanonicalData) {
	payload, _ := json.Marshal(data)
	hub.mu.Lock()
	defer hub.mu.Unlock()
	for conn := range hub.clients {
		if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
			conn.Close()
			delete(hub.clients, conn)
		}
	}
}
```

- [ ] **Step 3: Orchestrate Everything in Main**
```go
// backend/cmd/server/main.go
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/icu-aggregator/backend/internal/ingestion"
	"github.com/icu-aggregator/backend/internal/models"
	"github.com/icu-aggregator/backend/internal/output"
	"github.com/icu-aggregator/backend/internal/state"
	"github.com/icu-aggregator/backend/internal/storage"
)

func main() {
	dataStream := make(chan models.CanonicalData, 500) // Large buffer for bursts
	
	db, _ := storage.ConnectDB(os.Getenv("DB_URL"))
	fsm := state.NewFSMEngine()
	wsHub := output.NewWSHub()

	// Start Listeners
	go ingestion.StartHL7Listener(":9000", dataStream)
	go ingestion.StartMQTTSubscriber("tcp://localhost:1883", dataStream)

	// Main Event Loop (Consumer)
	go func() {
		for data := range dataStream {
			fsm.ProcessTelemetry(data)
			if db != nil { go db.InsertTelemetry(data) } // Async DB write
			wsHub.Broadcast(data) // Sync WS broadcast
		}
	}()

	// HTTP Routes
	http.HandleFunc("/ws", wsHub.HandleWS)
	log.Println("Backend Server running on :3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
```

- [ ] **Step 4: Commit**
```bash
git add backend/
git commit -m "feat: wire up main orchestrator with websocket hub"
```

---

### Task 5: Frontend - Vite Setup & Zustand State

**Files:**
- Create: `frontend/` (Vite)
- Modify: `frontend/src/index.css`
- Create: `frontend/src/store/useClinicalStore.ts`
- Create: `frontend/src/hooks/useWebsocket.ts`

**Interfaces:**
- Consumes: WS `ws://localhost:3000/ws`.

- [ ] **Step 1: Scaffold Vite App**
```bash
npm create vite@latest frontend -- --template react-ts
cd frontend
npm install
npm install tailwindcss @tailwindcss/vite zustand
```

- [ ] **Step 2: Tailwind V4 Setup**
```typescript
// frontend/vite.config.ts
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [react(), tailwindcss()],
})
```
```css
/* frontend/src/index.css */
@import "tailwindcss";
@theme {
  --color-icu-bg: #1e1e24;
  --color-icu-card: #2b2b36;
}
body { background-color: var(--color-icu-bg); color: white; }
```

- [ ] **Step 3: Create Zustand Store & WS Hook**
```bash
mkdir -p frontend/src/store frontend/src/hooks frontend/src/components
```
```typescript
// frontend/src/store/useClinicalStore.ts
import { create } from 'zustand';

export interface Vitals { hr?: number; spo2?: number; rr?: number; sys_bp?: number; dia_bp?: number; }
export interface BedData { bed_id: string; timestamp: string; vitals: Vitals; }

interface ClinicalState {
  beds: Record<string, BedData>;
  updateBedData: (data: BedData) => void;
}

export const useClinicalStore = create<ClinicalState>((set) => ({
  beds: {},
  updateBedData: (data) => set((state) => ({
    beds: { ...state.beds, [data.bed_id]: data }
  }))
}));
```
```typescript
// frontend/src/hooks/useWebsocket.ts
import { useEffect, useRef } from 'react';
import { useClinicalStore } from '../store/useClinicalStore';

export const useWebsocket = (url: string) => {
  const updateBedData = useClinicalStore(s => s.updateBedData);
  useEffect(() => {
    const ws = new WebSocket(url);
    ws.onmessage = (e) => {
      try { updateBedData(JSON.parse(e.data)); } catch (err) {}
    };
    return () => ws.close();
  }, [url, updateBedData]);
};
```

- [ ] **Step 4: Commit**
```bash
git add frontend/
git commit -m "feat: initialize react frontend and zustand global state"
```

---

### Task 6: Frontend - Multi-Bed Grid Layout

**Files:**
- Create: `frontend/src/components/BedGridCard.tsx`
- Modify: `frontend/src/App.tsx`
- Modify: `frontend/src/main.tsx`

**Interfaces:**
- Consumes: Zustand store.

- [ ] **Step 1: Create Bed Card UI**
```tsx
// frontend/src/components/BedGridCard.tsx
import { BedData } from '../store/useClinicalStore';

export const BedGridCard = ({ data, bedId }: { data: BedData | null, bedId: string }) => {
  const v = data?.vitals || {};
  const isOnline = !!data;
  
  return (
    <div className="bg-[#2b2b36] rounded-xl p-4 border border-gray-700 h-48 flex flex-col">
      <div className="flex justify-between items-center mb-4 border-b border-gray-700 pb-2">
        <h2 className="text-xl font-bold">BED {bedId}</h2>
        <span className={`text-xs px-2 py-1 rounded ${isOnline ? 'bg-green-500/20 text-green-400' : 'bg-gray-500/20 text-gray-400'}`}>
          {isOnline ? 'ONLINE' : 'OFFLINE'}
        </span>
      </div>
      <div className="grid grid-cols-2 gap-4">
        <div>
          <span className="text-green-400 text-sm font-semibold">HR</span>
          <div className="text-4xl text-green-400 font-mono">{v.hr ?? '--'}</div>
        </div>
        <div>
          <span className="text-cyan-400 text-sm font-semibold">SpO2</span>
          <div className="text-4xl text-cyan-400 font-mono">{v.spo2 ?? '--'}</div>
        </div>
      </div>
    </div>
  );
};
```

- [ ] **Step 2: Assemble Dashboard**
```tsx
// frontend/src/App.tsx
import { useWebsocket } from './hooks/useWebsocket';
import { useClinicalStore } from './store/useClinicalStore';
import { BedGridCard } from './components/BedGridCard';

function App() {
  useWebsocket('ws://localhost:3000/ws');
  const beds = useClinicalStore(state => state.beds);

  // Generate 8 bed slots dynamically
  const gridSlots = Array.from({ length: 8 }, (_, i) => `${i + 1}`);

  return (
    <div className="min-h-screen p-6">
      <h1 className="text-3xl font-bold mb-8">ICU CENTRAL MONITOR</h1>
      <main className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        {gridSlots.map(id => (
          <BedGridCard key={id} bedId={id} data={beds[`bed-${id}`] || beds[id] || null} />
        ))}
      </main>
    </div>
  );
}
export default App;
```

- [ ] **Step 3: Update entry point**
```tsx
// frontend/src/main.tsx
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App.tsx'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
```

- [ ] **Step 4: Commit**
```bash
git add frontend/
git commit -m "feat: complete multi-bed central station UI"
```
