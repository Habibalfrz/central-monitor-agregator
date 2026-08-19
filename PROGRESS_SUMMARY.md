# Rangkuman Progress: ICU Central Monitor Aggregator

**Terakhir Diperbarui:** 19 Agustus 2026  
**Status Keseluruhan:** Menuju Milestone 3 (Frontend & Real-Time Waveform)

Proyek ini menggunakan arsitektur Monorepo yang memisahkan Backend (Golang) dan Frontend (Vue 3 + TypeScript). Sistem ini bertujuan untuk mengagregasi data dari alat medis (seperti Pasien Monitor dan Ventilator) secara *real-time* ke *dashboard* terpusat.

---

## 🟢 Milestone 1: Setup Workspace & Monorepo (100% Selesai)
*Fokus: Membangun fondasi folder dan inisiasi project.*

- **Backend:** 
  - Folder `/backend` diinisialisasi dengan Go 1.26.6 (`go mod init`).
  - Kerangka kerja menggunakan *Standard Go Layout* (`cmd/`, `internal/`, `pkg/`).
- **Frontend:**
  - Folder `/frontend` diinisialisasi menggunakan Vue 3 + TypeScript + Vite.
  - State management (Pinia) dan Router (Vue Router) sudah dikonfigurasi.
  - *Boilerplate* standar telah dibersihkan sehingga siap untuk dikembangkan.

---

## 🟢 Milestone 2: Core Ingestion Engine - Backend (100% Selesai)
*Fokus: Membangun mesin utama backend untuk menerima, memproses, dan memancarkan data alat medis.*

Semua Task pada fase ini dikerjakan melalui siklus *Subagent-Driven Development* (SDD), di-review secara independen, dan telah lulus uji kompilasi serta *unit testing*.

### 1. Domain Models (Canonical)
- **Lokasi:** `backend/internal/models/canonical.go`
- **Pencapaian:** Membuat struktur data baku (`struct`) untuk `Numeric` (seperti HR, SpO2 menggunakan `map[string]float64` untuk fleksibilitas) dan `Waveform` (menggunakan `[]int32` untuk efisiensi memori). Keduanya dibungkus dalam struct `Event` untuk keperluan *multiplexing* di *Event Bus*. Telah lulus tes serialisasi JSON yang super cepat.

### 2. Parser Engine (Dummy)
- **Lokasi:** `backend/internal/parser/engine.go`
- **Pencapaian:** Mendefinisikan antarmuka (`Interface`) `Parser` standar. Dibuatkan implementasi `DummyParser` yang mensimulasikan proses ekstraksi data HL7/Serial menjadi objek model Kanonikal menggunakan RNG (Random Number Generator).

### 3. TCP Listener (Simulasi Pasien Monitor)
- **Lokasi:** `backend/internal/ingestion/tcp_listener.go`
- **Pencapaian:** Server TCP berjalan di port `9000`. Mampu menerima koneksi paralel via Goroutine. Diimplementasikan perlindungan terhadap "zombie connections" menggunakan `ReadDeadline`. Parser diinisialisasi *per-koneksi* demi menjamin *thread-safety*. Mengirim hasil ke pipa utama secara non-blocking (*drop if full* untuk mencegah *backpressure*).

### 4. MQTT Subscriber (Simulasi Ventilator)
- **Lokasi:** `backend/internal/ingestion/mqtt_subscriber.go`
- **Pencapaian:** Menggunakan library industri `eclipse/paho.mqtt.golang`. Mendengarkan topik `icu/ventilators/#` pada broker lokal di port `1883`. Menangani koneksi terputus dengan sistem *auto-reconnect* otomatis, mem-parsing pesan yang masuk, dan mem-push-nya ke Event Bus.

### 5. WebSocket Broadcaster
- **Lokasi:** `backend/internal/broadcast/websocket_hub.go`
- **Pencapaian:** Menggunakan library `gorilla/websocket`. Bertindak sebagai terminal akhir (Hub) yang memegang *state* koneksi dari berbagai klien UI (Browser). Menerima aliran data berkecepatan tinggi dari Event Bus, mengubahnya menjadi JSON, lalu melakukan _broadcast_ ke semua klien terhubung secara aman menggunakan `sync.RWMutex`. Dilengkapi siklus Ping/Pong memori dan koneksi bersih saat klien terputus.

### 6. Main Event Bus & Application Wiring
- **Lokasi:** `backend/cmd/server/main.go`
- **Pencapaian:** Menjahit semua komponen (TCP, MQTT, WebSocket Hub) menggunakan satu *channel* utama `MainEventBus`. 
- **Keamanan:** Memasang *Graceful Shutdown* menggunakan `context.Context` dan `os.Signal`. Apabila aplikasi dihentikan (SIGINT/SIGTERM), server HTTP, koneksi TCP, dan koneksi MQTT dipastikan tertutup dengan sempurna (menunggu proses selesai tanpa ada *goroutine leak*).

---

## 🔵 Milestone 3: UI Vue 3 & Real-Time Waveform (Target Selanjutnya)
*Fokus: Menangkap data dari Backend dan merendernya di layar browser secara efisien.*

**Daftar Tugas (*To-Do*):**
1. **WebSocket Composable:** `useWebsocket.ts` untuk koneksi tangguh dan *auto-reconnect* ke backend.
2. **Pinia State Management:** `vitalsStore.ts` untuk menangkap data Numerik.
3. **Komponen UI Numerik:** Merancang "Single Bed View" untuk merender data HR, SpO2, dll.
4. **Integrasi Canvas API (Waveform):** Membuat komponen `<WaveformCanvas />` menggunakan Vanilla JS `requestAnimationFrame` untuk menghindari *overhead* reaktivitas Vue saat menggambar ratusan piksel gelombang (ECG/Pleth) per detik.

---

## ⚪ Milestone 4: Persistence & Aggregation (Database) - *Pending*
- **Tujuan:** Menyimpan data numerik secara efisien dengan skema TimescaleDB/Postgres. Menulisnya dalam bentuk *bulk-insert* dengan sistem *buffer*. Menampilkan data historis grafik tren di UI dan membangun UI sistem monitoring tersentralisasi (Central Station).

## ⚪ Milestone 5: Deployment & Edge Setup (Podman) - *Pending*
- **Tujuan:** Membuat Containerfile terpisah untuk Go dan Vue. Menghubungkannya dengan Podman Compose dan menjadikannya sebuah *Systemd auto-start service*.

---
