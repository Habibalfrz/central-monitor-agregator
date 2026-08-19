# ICU Central Monitor Aggregator - Master Plan & Roadmap v2.1

## 1. Project Overview & Core Philosophy
Sistem ini adalah **Universal ICU Aggregator**. Berfungsi sebagai gerbang tunggal (*multiplexer*) untuk mengumpulkan data dari berbagai jenis dan merk Patient Monitor serta Ventilator secara *real-time*. 
*   **Arsitektur:** Monorepo (Backend Go 1.26.6, Frontend Vue 3 + TS).
*   **Komunikasi Inti:** TCP Sockets (Ingestion), Main Event Bus (Go Channels), WebSocket (Broadcast ke Web).
*   **Aturan Emas (Strict Rule):** Sistem bersifat **Brand-Agnostic**. Dilarang keras menuliskan nama merk spesifik di dalam variabel, struct, fungsi, atau nama file (misal: gunakan `PragmaticParser` atau `HL7Parser`, bukan nama merk).

## 2. Current State (Per 19 Agustus 2026)
Proyek saat ini berada di fase transisi antara Backend Ingestion dan Frontend UI. 

*   **Milestone 1 (Setup):** 100% Selesai.
*   **Milestone 2 (Core Ingestion):** 100% Selesai secara infrastruktur. `TCPListener`, `MQTTSubscriber`, `WebSocket Hub`, dan `MainEventBus` sudah berjalan stabil. 
*   **Gap Saat Ini:** `Parser` yang terpasang di `TCPListener` masih berupa `DummyParser` (menghasilkan angka RNG). Kita perlu menggantinya dengan Parser riil sebelum merender UI.

## 3. Struktur Direktori Fokus Saat Ini
```text
backend/
├── cmd/server/main.go                   # Main Event Bus & Wiring
├── internal/
│   ├── ingestion/tcp_listener.go        # TCP Server (Port 9000)
│   ├── ingestion/mqtt_subscriber.go     # MQTT (Port 1883)
│   ├── broadcast/websocket_hub.go       # WebSocket (Port 3000)
│   ├── models/canonical.go              # Struct standar: Numeric, Waveform
│   └── parser/                          # [FOKUS PENGERJAAN SAAT INI]
│       ├── engine.go                    # Interface Parser Universal
│       ├── mdc_mapper.go                # Agnostic Dictionary Mapper (MDC/IEEE)
│       └── pragmatic_hl7.go             # Universal HL7 Parser (String manipulation)


## 
4. Development Roadmap v2.1
🟢 Milestone 1: Setup Workspace & Monorepo (100% Selesai)
[x] Inisiasi Root Folder & Go Layout.

[x] Inisiasi Frontend Vue 3 + Vite + TS.

🟢 Milestone 2: Core Ingestion Engine (100% Selesai)
[x] Domain Models (canonical.go).

[x] TCP Listener & MQTT Subscriber.

[x] Event Bus & WebSocket Hub.

[x] Graceful Shutdown.

🟡 Milestone 2.5: Universal Parser Integration (Fokus Eksekusi Saat Ini)
Fokus: Mengganti Dummy Parser dengan Parser HL7 yang pragmatis dan toleran terhadap deviasi format.

[x] Engine [ ] Engine & Interface Interface: Modifikasi engine.go untuk mendefinisikan interface Parser yang mengembalikan struct ParseResult.

[x] Agnostic Dictionary: Buat mdc_mapper.go berisi map/dictionary kode MDC ke struktur kanonikal (exact & substring match).

[ ] Pragmatic HL7 Parser: Buat pragmatic_hl7.go yang mem-parsing data menggunakan standar manipulasi string/regex murni bawaan Go (tanpa library HL7 eksternal). Harus kebal terhadap perbedaan line-break (CR/LF) dan deviasi struktur OBX.

[ ] TCP Injector: Ubah implementasi pada tcp_listener.go untuk menggunakan PragmaticHL7Parser dan mendistribusikan datanya ke EventBus.

⚪ Milestone 3: UI Vue 3 & Real-Time Waveform (Frontend) - Next
[ ] WebSocket Composable (useWebsocket.ts).

[ ] Pinia State Management (vitalsStore.ts).

[ ] Single Bed View UI.

[ ] Integrasi HTML5 Canvas (<WaveformCanvas />) via requestAnimationFrame.

⚪ Milestone 4 & 5: Database & Deployment - Pending
[ ] TimescaleDB Buffered Writer.

[ ] UI Central Station & Trend Chart.

[ ] Podman Containerization & Systemd.