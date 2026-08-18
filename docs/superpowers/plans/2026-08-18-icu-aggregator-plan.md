# ICU Central Monitor Aggregator Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a central monitoring aggregator for ICU beds that ingests multi-protocol data (HL7 MLLP, MQTT, REST), standardizes it, stores it in PostgreSQL/TimescaleDB, and broadcasts it real-time to a React-based multi-bed web dashboard.

**Architecture:** Event-driven modular backend in Go (Golang) handling ingestion, standardization, FSM state, and dual-output (WebSocket for local dashboard, MQTT for cloud bridging). Frontend in React + Vite + Zustand focusing on a multi-bed grid view and single-bed drill-down.

**Tech Stack:** 
- **Backend:** Go (Golang), `net` (TCP), Eclipse Mosquitto (MQTT), Gorilla WebSocket / `nhooyr.io/websocket`, `net/http` (REST), `pgx` (PostgreSQL driver).
- **Storage:** PostgreSQL + TimescaleDB extension.
- **Frontend:** React 19, TypeScript, Vite, Tailwind CSS v4, Zustand.
- **Infrastructure:** Docker, docker-compose.

**Spec:** `docs/architecture/master-architecture-icu.md`

## Global Constraints
- **Language/Runtime:** Go 1.22+ for backend, Node.js 20+ (for frontend tooling).
- **Architecture:** Zero shared global state where possible; pass dependencies. Use goroutines and channels for concurrent data processing.
- **Data Model:** All raw inputs must map to the internal `CanonicalData` struct before processing.
- **Database:** Must use TimescaleDB for telemetry data for performance.
- **Security:** JWT authentication required for web access (API and WS).

---

### Task 1: Initialize Project Structure & Docker Development Environment

**Files:**
- Create: `docker-compose.yml`
- Create: `backend/Dockerfile`
- Create: `backend/go.mod`
- Create: `backend/cmd/server/main.go`
- Create: `mosquitto/config/mosquitto.conf`

**Interfaces:**
- Consumes: None
- Produces: Base running infrastructure (PostgreSQL, Mosquitto, Go Backend)

- [ ] **Step 1: Create backend module and main entrypoint**

```bash
mkdir -p backend/cmd/server
cd backend
go mod init github.com/icu-aggregator/backend
```

```go
// backend/cmd/server/main.go
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status": "ok"}`)
	})
	log.Println("Server starting on :3000")
	if err := http.ListenAndServe(":3000", nil); err != nil {
		log.Fatal(err)
	}
}
```

- [ ] **Step 2: Create backend Dockerfile**

```dockerfile
# backend/Dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod ./
# COPY go.sum ./ (uncomment when we have dependencies)
RUN go mod download
COPY . .
RUN go build -o /app/server ./cmd/server/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/server .
EXPOSE 3000 9000
CMD ["./server"]
```

- [ ] **Step 3: Create docker-compose.yml**

```yaml
# docker-compose.yml
version: '3.8'
services:
  db:
    image: timescale/timescaledb:latest-pg15
    environment:
      POSTGRES_USER: icu_admin
      POSTGRES_PASSWORD: icu_password
      POSTGRES_DB: icu_db
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data
  
  mqtt:
    image: eclipse-mosquitto:2
    ports:
      - "1883:1883"
    volumes:
      - ./mosquitto/config/mosquitto.conf:/mosquitto/config/mosquitto.conf
  
  backend:
    build: ./backend
    ports:
      - "3000:3000" # HTTP/WS
      - "9000:9000" # HL7 TCP
    depends_on:
      - db
      - mqtt
    environment:
      - DB_URL=postgres://icu_admin:icu_password@db:5432/icu_db
      - MQTT_BROKER=tcp://mqtt:1883

volumes:
  pgdata:
```

- [ ] **Step 4: Create Mosquitto config**

```bash
mkdir -p mosquitto/config
```

```text
# mosquitto/config/mosquitto.conf
listener 1883
allow_anonymous true
```

- [ ] **Step 5: Verify environment builds**

Run: `docker-compose up -d --build`
Expected: All containers start successfully. Check `http://localhost:3000/health` (returns `{"status": "ok"}`).

- [ ] **Step 6: Commit**

```bash
git add docker-compose.yml backend/ mosquitto/
git commit -m "chore: setup docker-compose infrastructure and basic backend scaffold"
```

---

### Task 2: Backend - Domain Models and Core Interfaces

**Files:**
- Create: `backend/internal/models/canonical.go`
- Create: `backend/internal/models/state.go`

**Interfaces:**
- Consumes: None
- Produces: `models.CanonicalData`, `models.VitalSigns`, `models.DeviceState` structs used by all subsequent backend tasks.

- [ ] **Step 1: Define Canonical Data Model**

```bash
mkdir -p backend/internal/models
```

```go
// backend/internal/models/canonical.go
package models

import "time"

// VitalSigns represents standardized clinical data
type VitalSigns struct {
	HeartRate   *int     `json:"hr,omitempty"`
	SpO2        *int     `json:"spo2,omitempty"`
	RespRate    *int     `json:"rr,omitempty"`
	SysBP       *int     `json:"sys_bp,omitempty"`
	DiaBP       *int     `json:"dia_bp,omitempty"`
	Temperature *float64 `json:"temp,omitempty"`
}

// CanonicalData is the unified internal representation of ingested data
type CanonicalData struct {
	DeviceID   string     `json:"device_id"`
	BedID      string     `json:"bed_id"`
	Source     string     `json:"source"` // "hl7", "mqtt", "fhir"
	Timestamp  time.Time  `json:"timestamp"`
	Vitals     VitalSigns `json:"vitals"`
	RawPayload string     `json:"-"` // Omitted from JSON output
}
```

- [ ] **Step 2: Define Device State Model**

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
	LastError     string    `json:"last_error,omitempty"`
}
```

- [ ] **Step 3: Commit**

```bash
git add backend/internal/models
git commit -m "feat: define core canonical and state domain models"
```

---

### Task 3: Backend - Ingestion Layer (HL7 TCP Server & MQTT Subscriber)

**Files:**
- Modify: `backend/go.mod`
- Modify: `backend/go.sum`
- Create: `backend/internal/ingestion/tcp_hl7_listener.go`
- Create: `backend/internal/ingestion/mqtt_subscriber.go`
- Create: `backend/internal/parsers/hl7_parser.go`
- Create: `backend/internal/parsers/ventilator_parser.go`
- Create: `backend/internal/ingestion/tcp_hl7_listener_test.go`
- Modify: `backend/cmd/server/main.go`

**Interfaces:**
- Consumes: `models.CanonicalData`
- Produces: `ingestion.StartHL7Listener(port string, outChan chan<- models.CanonicalData)`
- Produces: `ingestion.StartMQTTSubscriber(brokerURL string, outChan chan<- models.CanonicalData)`

- [ ] **Step 1: Add MQTT dependency**

```bash
cd backend
go get github.com/eclipse/paho.mqtt.golang
```

- [ ] **Step 2: Implement Parsers (Stubs for now)**

```bash
mkdir -p backend/internal/parsers
```

```go
// backend/internal/parsers/hl7_parser.go
package parsers

import (
	"strings"
	"time"

	"github.com/icu-aggregator/backend/internal/models"
)

// ParseHL7 is a stub for HL7 MLLP parsing
func ParseHL7(raw string) (*models.CanonicalData, error) {
	// Stub implementation
	hr := 80
	return &models.CanonicalData{
		DeviceID:   "monitor-1", // Extracted from MSH
		BedID:      "bed-1",
		Source:     "hl7",
		Timestamp:  time.Now(),
		Vitals: models.VitalSigns{
			HeartRate: &hr, // Extracted from OBX
		},
		RawPayload: raw,
	}, nil
}
```

```go
// backend/internal/parsers/ventilator_parser.go
package parsers

import (
	"encoding/json"
	"time"

	"github.com/icu-aggregator/backend/internal/models"
)

// ParseVentilatorJSON is a stub for MQTT JSON parsing
func ParseVentilatorJSON(payload []byte, topic string) (*models.CanonicalData, error) {
	var vitals models.VitalSigns
	if err := json.Unmarshal(payload, &vitals); err != nil {
		return nil, err
	}
	
	return &models.CanonicalData{
		DeviceID:  "vent-1",
		BedID:     "bed-2", // Would extract from topic in prod
		Source:    "mqtt",
		Timestamp: time.Now(),
		Vitals:    vitals,
	}, nil
}
```

- [ ] **Step 3: Implement HL7 TCP Server**

```bash
mkdir -p backend/internal/ingestion
```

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

// StartHL7Listener listens for MLLP TCP connections and parses HL7
func StartHL7Listener(port string, outChan chan<- models.CanonicalData) {
	ln, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("Failed to start HL7 server: %v", err)
	}
	log.Printf("HL7 TCP Server listening on %s", port)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("HL7 Accept error: %v", err)
			continue
		}
		go handleHL7Connection(conn, outChan)
	}
}

func handleHL7Connection(conn net.Conn, outChan chan<- models.CanonicalData) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	for {
		// Simplified read for stub
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		data, err := parsers.ParseHL7(line)
		if err == nil && data != nil {
			outChan <- *data
		}
		
		// Send ACK
		conn.Write([]byte("MSH|^~\\&|OTRIS||DEVICE||||ACK\r\n"))
	}
}
```

- [ ] **Step 4: Implement MQTT Subscriber**

```go
// backend/internal/ingestion/mqtt_subscriber.go
package ingestion

import (
	"log"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/icu-aggregator/backend/internal/models"
	"github.com/icu-aggregator/backend/internal/parsers"
)

func StartMQTTSubscriber(brokerURL string, outChan chan<- models.CanonicalData) {
	opts := mqtt.NewClientOptions().AddBroker(brokerURL)
	opts.SetClientID("icu-backend-subscriber")

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("MQTT Connect error: %v", token.Error())
	}
	log.Printf("Connected to MQTT broker at %s", brokerURL)

	topic := "icu/+/vitals"
	if token := client.Subscribe(topic, 0, func(client mqtt.Client, msg mqtt.Message) {
		data, err := parsers.ParseVentilatorJSON(msg.Payload(), msg.Topic())
		if err == nil && data != nil {
			outChan <- *data
		} else {
			log.Printf("MQTT parse error: %v", err)
		}
	}); token.Wait() && token.Error() != nil {
		log.Fatalf("MQTT Subscribe error: %v", token.Error())
	}
}
```

- [ ] **Step 5: Write Test for HL7 Ingestion**

```go
// backend/internal/ingestion/tcp_hl7_listener_test.go
package ingestion

import (
	"net"
	"testing"
	"time"

	"github.com/icu-aggregator/backend/internal/models"
)

func TestHL7Ingestion(t *testing.T) {
	outChan := make(chan models.CanonicalData, 1)
	go StartHL7Listener(":9001", outChan)
	time.Sleep(100 * time.Millisecond) // wait for server start

	conn, err := net.Dial("tcp", "localhost:9001")
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	conn.Write([]byte("MSH|^~\\&|SIMULATOR\n"))

	select {
	case data := <-outChan:
		if data.Source != "hl7" {
			t.Errorf("Expected source hl7, got %s", data.Source)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Timeout waiting for parsed data")
	}
}
```

- [ ] **Step 6: Run test to verify it passes**

Run: `cd backend && go test ./internal/ingestion/...`
Expected: PASS

- [ ] **Step 7: Wire Ingestion to Main**

```go
// backend/cmd/server/main.go
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/icu-aggregator/backend/internal/ingestion"
	"github.com/icu-aggregator/backend/internal/models"
)

func main() {
	// Central channel for all ingested data
	dataStream := make(chan models.CanonicalData, 100)

	// Start Ingestion Layers
	go ingestion.StartHL7Listener(":9000", dataStream)
	
	mqttBroker := os.Getenv("MQTT_BROKER")
	if mqttBroker == "" {
		mqttBroker = "tcp://localhost:1883"
	}
	go ingestion.StartMQTTSubscriber(mqttBroker, dataStream)

	// Stub Data Processor
	go func() {
		for data := range dataStream {
			log.Printf("Received Canonical Data: %+v", data)
		}
	}()

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status": "ok"}`)
	})
	log.Println("HTTP Server starting on :3000")
	if err := http.ListenAndServe(":3000", nil); err != nil {
		log.Fatal(err)
	}
}
```

- [ ] **Step 8: Commit**

```bash
git add backend/
git commit -m "feat: implement HL7 TCP and MQTT ingestion layers with parsers"
```

---

### Task 4: Backend - State Engine & Output Dispatcher (WebSocket)

**Files:**
- Modify: `backend/go.mod`
- Modify: `backend/go.sum`
- Create: `backend/internal/state/fsm_engine.go`
- Create: `backend/internal/output/websocket_hub.go`
- Modify: `backend/cmd/server/main.go`

**Interfaces:**
- Consumes: `models.CanonicalData` stream from `dataStream`.
- Produces: Maintains `map[string]*models.DeviceState`, broadcasts JSON via HTTP WS endpoint `/ws`.

- [ ] **Step 1: Add WebSocket dependency**

```bash
cd backend
go get github.com/gorilla/websocket
```

- [ ] **Step 2: Implement WebSocket Hub**

```bash
mkdir -p backend/internal/output
```

```go
// backend/internal/output/websocket_hub.go
package output

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/icu-aggregator/backend/internal/models"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // Allow all for dev
}

type WSHub struct {
	clients map[*websocket.Conn]bool
	mu      sync.Mutex
}

func NewWSHub() *WSHub {
	return &WSHub{
		clients: make(map[*websocket.Conn]bool),
	}
}

func (hub *WSHub) HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WS Upgrade error: %v", err)
		return
	}
	hub.mu.Lock()
	hub.clients[conn] = true
	hub.mu.Unlock()

	defer func() {
		hub.mu.Lock()
		delete(hub.clients, conn)
		hub.mu.Unlock()
		conn.Close()
	}()

	// Keep alive loop
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}

func (hub *WSHub) Broadcast(data models.CanonicalData) {
	payload, err := json.Marshal(data)
	if err != nil {
		return
	}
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

- [ ] **Step 3: Implement basic FSM (State Engine)**

```bash
mkdir -p backend/internal/state
```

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

func (fsm *FSMEngine) ProcessTelemetry(data models.CanonicalData) {
	fsm.mu.Lock()
	defer fsm.mu.Unlock()
	
	state, exists := fsm.devices[data.DeviceID]
	if !exists {
		state = &models.DeviceState{
			DeviceID: data.DeviceID,
			BedID:    data.BedID,
		}
		fsm.devices[data.DeviceID] = state
	}
	
	state.CurrentState = models.StateOnline
	state.LastHeartbeat = data.Timestamp
}

// TODO: Watchdog loop to mark DEGRADED/OFFLINE (Task 5)
```

- [ ] **Step 4: Wire FSM and WS to Main**

```go
// backend/cmd/server/main.go
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/icu-aggregator/backend/internal/ingestion"
	"github.com/icu-aggregator/backend/internal/models"
	"github.com/icu-aggregator/backend/internal/output"
	"github.com/icu-aggregator/backend/internal/state"
)

func main() {
	dataStream := make(chan models.CanonicalData, 100)
	
	fsmEngine := state.NewFSMEngine()
	wsHub := output.NewWSHub()

	go ingestion.StartHL7Listener(":9000", dataStream)
	
	mqttBroker := os.Getenv("MQTT_BROKER")
	if mqttBroker == "" {
		mqttBroker = "tcp://localhost:1883"
	}
	go ingestion.StartMQTTSubscriber(mqttBroker, dataStream)

	// Processing & Output Layer Loop
	go func() {
		for data := range dataStream {
			fsmEngine.ProcessTelemetry(data)
			wsHub.Broadcast(data) // Push to frontend
		}
	}()

	http.HandleFunc("/ws", wsHub.HandleWS)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status": "ok"}`)
	})
	
	log.Println("HTTP Server starting on :3000")
	if err := http.ListenAndServe(":3000", nil); err != nil {
		log.Fatal(err)
	}
}
```

- [ ] **Step 5: Commit**

```bash
git add backend/
git commit -m "feat: implement FSM registry and WebSocket broadcaster"
```

---

### Task 5: Frontend - Vite Initialization & Multi-Bed Grid Layout

**Files:**
- Modify: `frontend/package.json`
- Modify: `frontend/vite.config.ts`
- Modify: `frontend/src/index.css` (Tailwind config)
- Create: `frontend/src/store/useClinicalStore.ts`
- Create: `frontend/src/hooks/useWebsocket.ts`
- Create: `frontend/src/components/bed/BedGridCard.tsx`
- Modify: `frontend/src/App.tsx`
- Modify: `frontend/src/main.tsx`

**Interfaces:**
- Consumes: WS connection to `ws://localhost:3000/ws` returning JSON mapping to `CanonicalData`.

- [ ] **Step 1: Scaffold frontend with Vite**

```bash
# From root directory
npm create vite@latest frontend -- --template react-ts
cd frontend
npm install
npm install tailwindcss @tailwindcss/vite zustand
```

- [ ] **Step 2: Configure Vite for Tailwind v4**

```typescript
// frontend/vite.config.ts
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss()],
})
```

- [ ] **Step 3: Configure Tailwind CSS**

```css
/* frontend/src/index.css */
@import "tailwindcss";

@theme {
  --color-icu-bg: #1e1e24;
  --color-icu-card: #2b2b36;
  --color-icu-text: #ffffff;
  --color-icu-primary: #00a8cc;
  --color-icu-alert: #ff4757;
  --color-icu-warn: #ffa502;
  --color-icu-success: #2ed573;
}

body {
  background-color: var(--color-icu-bg);
  color: var(--color-icu-text);
  font-family: ui-sans-serif, system-ui, sans-serif;
}
```

- [ ] **Step 4: Create Zustand Store**

```bash
mkdir -p frontend/src/store frontend/src/hooks frontend/src/components/bed frontend/src/pages
```

```typescript
// frontend/src/store/useClinicalStore.ts
import { create } from 'zustand';

export interface Vitals {
  hr?: number;
  spo2?: number;
  rr?: number;
  sys_bp?: number;
  dia_bp?: number;
  temp?: number;
}

export interface BedData {
  device_id: string;
  bed_id: string;
  source: string;
  timestamp: string;
  vitals: Vitals;
}

interface ClinicalState {
  beds: Record<string, BedData>;
  updateBedData: (data: BedData) => void;
}

export const useClinicalStore = create<ClinicalState>((set) => ({
  beds: {},
  updateBedData: (data) => set((state) => ({
    beds: {
      ...state.beds,
      [data.bed_id || data.device_id]: data // Use device_id as fallback if bed_id missing
    }
  }))
}));
```

- [ ] **Step 5: Create WebSocket Hook**

```typescript
// frontend/src/hooks/useWebsocket.ts
import { useEffect, useRef } from 'react';
import { useClinicalStore, BedData } from '../store/useClinicalStore';

export const useWebsocket = (url: string) => {
  const ws = useRef<WebSocket | null>(null);
  const updateBedData = useClinicalStore(state => state.updateBedData);

  useEffect(() => {
    ws.current = new WebSocket(url);
    
    ws.current.onmessage = (event) => {
      try {
        const raw = JSON.parse(event.data);
        const data: BedData = raw;
        updateBedData(data);
      } catch (e) {
        console.error("WS Parse Error:", e);
      }
    };

    return () => {
      ws.current?.close();
    };
  }, [url, updateBedData]);
};
```

- [ ] **Step 6: Create BedGridCard Component**

```tsx
// frontend/src/components/bed/BedGridCard.tsx
import { BedData } from '../../store/useClinicalStore';

interface Props {
  data: BedData | null;
  bedId: string;
}

export const BedGridCard = ({ data, bedId }: Props) => {
  const v = data?.vitals || {};
  
  return (
    <div className="bg-[#2b2b36] rounded-xl p-4 border border-gray-700 shadow-lg flex flex-col h-64">
      <div className="flex justify-between items-center mb-4 border-b border-gray-700 pb-2">
        <h2 className="text-xl font-bold text-white">BED {bedId}</h2>
        <span className="text-xs bg-green-500/20 text-green-400 px-2 py-1 rounded">ONLINE</span>
      </div>
      
      <div className="grid grid-cols-2 gap-4 flex-grow">
        <div className="flex flex-col">
          <span className="text-green-400 text-sm font-semibold tracking-wider">HR (bpm)</span>
          <span className="text-4xl text-green-400 font-mono">{v.hr ?? '--'}</span>
        </div>
        <div className="flex flex-col">
          <span className="text-cyan-400 text-sm font-semibold tracking-wider">SpO2 (%)</span>
          <span className="text-4xl text-cyan-400 font-mono">{v.spo2 ?? '--'}</span>
        </div>
        <div className="flex flex-col">
          <span className="text-yellow-400 text-sm font-semibold tracking-wider">RR (rpm)</span>
          <span className="text-4xl text-yellow-400 font-mono">{v.rr ?? '--'}</span>
        </div>
        <div className="flex flex-col">
          <span className="text-red-400 text-sm font-semibold tracking-wider">NIBP (mmHg)</span>
          <span className="text-4xl text-red-400 font-mono">
            {v.sys_bp ? `${v.sys_bp}/${v.dia_bp}` : '--/--'}
          </span>
        </div>
      </div>
      
      <div className="text-xs text-gray-500 mt-2 text-right">
        Last updated: {data ? new Date(data.timestamp).toLocaleTimeString() : 'Never'}
      </div>
    </div>
  );
};
```

- [ ] **Step 7: Assemble App.tsx**

```tsx
// frontend/src/App.tsx
import { useWebsocket } from './hooks/useWebsocket';
import { useClinicalStore } from './store/useClinicalStore';
import { BedGridCard } from './components/bed/BedGridCard';

function App() {
  // Connect to local dev WS
  useWebsocket('ws://localhost:3000/ws');
  const beds = useClinicalStore(state => state.beds);

  // Generate 8 mock bed slots to fill grid if empty
  const gridSlots = ['1', '2', '3', '4', '5', '6', '7', '8'];

  return (
    <div className="min-h-screen p-6">
      <header className="mb-8 flex justify-between items-end border-b border-gray-700 pb-4">
        <div>
          <h1 className="text-3xl font-bold text-white tracking-wide">ICU CENTRAL MONITOR</h1>
          <p className="text-gray-400">Aggregated Telemetry Dashboard</p>
        </div>
      </header>
      
      <main className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-6">
        {gridSlots.map(slotId => {
          const bedKey = `bed-${slotId}`;
          const activeBedKeys = Object.keys(beds);
          const realDataKey = activeBedKeys.find(k => k.includes(slotId)) || bedKey;
          
          return (
            <BedGridCard 
              key={slotId} 
              bedId={slotId} 
              data={beds[realDataKey] || null} 
            />
          );
        })}
      </main>
    </div>
  );
}

export default App;
```

- [ ] **Step 8: Update main.tsx**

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

- [ ] **Step 9: Commit**

```bash
git add frontend/
git commit -m "feat: initialize Vite React app with multi-bed grid UI and WebSocket integration"
```

