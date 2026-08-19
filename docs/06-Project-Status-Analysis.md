# Project Status Analysis: ICU Central Monitor Aggregator

## Posisi Saat Ini
Proyek saat ini berada di pertengahan **Milestone 2: Core Ingestion Engine (Backend)**. 
Milestone 1 (Setup Workspace & Monorepo) sudah selesai 100% sebelumnya.

## Progress Milestone 2
Milestone 2 terdiri dari 6 task utama. Berikut adalah statusnya:

**Selesai (Sudah di-commit di `main`):**
1. [x] **Domain Models:** `backend/internal/models/canonical.go` (Struct Numeric, Waveform, Event).
2. [x] **Parser Engine:** `backend/internal/parser/engine.go` (Interface Parser & DummyParser).
3. [x] **TCP Listener:** `backend/internal/ingestion/tcp_listener.go` (Server di port 9000, context graceful shutdown, passing data ke Event Bus).

**Belum Selesai (Akan dikerjakan sekarang):**
4. [ ] **MQTT Subscriber (Ventilator):** `backend/internal/ingestion/mqtt_subscriber.go` (Koneksi ke port 1883, subscribe topic, parse payload ke Event Bus).
5. [ ] **WebSocket Broadcaster:** `backend/internal/broadcast/websocket_hub.go` (Server port 3000, broadcast JSON ke frontend).
6. [ ] **Main Event Bus & Wiring:** `backend/cmd/server/main.go` (Menyatukan semua komponen, inisiasi channel `dataStream`, graceful shutdown aplikasi).

## Rencana Lanjutan
Kita akan langsung mengeksekusi Task 4, 5, dan 6 secara berurutan untuk menuntaskan Milestone 2.
