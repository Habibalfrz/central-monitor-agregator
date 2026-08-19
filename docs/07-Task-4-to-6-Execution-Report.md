# Execution Report: Milestone 2 (Tasks 4 - 6)

## Status
**Milestone 2 Selesai 100%.** 
Semua komponen *Core Ingestion Engine* (Backend) berhasil dibangun, dihubungkan, di-test, dan di-commit.

## Detail Pengerjaan (Part 2)

### Task 4: MQTT Subscriber (Ventilator)
- **Lokasi File:** `backend/internal/ingestion/mqtt_subscriber.go`
- **Hasil:**
  - Menggunakan library standar industri `github.com/eclipse/paho.mqtt.golang`.
  - Terhubung ke broker (default: `tcp://localhost:1883`) dengan auto-reconnect, *keep-alive*, dan handler saat koneksi terputus.
  - Subscribe ke topik `icu/ventilators/#`.
  - Membuat instance `DummyParser` per-pesan secara *thread-safe* (sesuai *finding* Task 2/3).
  - Melakukan *parsing* dan mem-push model kanonikal (Event) ke `MainEventBus` secara non-blocking.

### Task 5: WebSocket Broadcaster
- **Lokasi File:** `backend/internal/broadcast/websocket_hub.go`
- **Hasil:**
  - Mengimplementasikan pola Pub/Sub menggunakan `github.com/gorilla/websocket`.
  - Mengelola *registration*/*unregistration* klien (Vue Frontend) dengan aman (menggunakan goroutine dan channel internal `hub.Run()`).
  - Menerima `models.Event` apa saja dari input channel, me-serialize-nya menjadi JSON, dan melakukan *broadcast*.
  - Menangani siklus *ping/pong* untuk mendeteksi _client disconnects_ secara akurat.

### Task 6: Main Event Bus & Application Wiring
- **Lokasi File:** `backend/cmd/server/main.go`
- **Hasil:**
  - Menyatukan seluruh komponen: membuat channel `MainEventBus`.
  - Menjalankan `TCPListener` di goroutine.
  - Menjalankan `MQTTSubscriber` di goroutine.
  - Menjalankan HTTP server untuk WebSocket (`/ws`) di goroutine pada port `:3000`.
  - Menerapkan **Graceful Shutdown**: menangkap `SIGINT`/`SIGTERM` untuk menutup HTTP server, TCP listener, dan koneksi MQTT dengan rapi tanpa _goroutine leaks_ (menggunakan `sync.WaitGroup` dan `context.Context`).
  - Menyediakan *forwarding goroutine* untuk mentransfer data dari Ingestion (`MainEventBus`) ke `WebSocket Hub` dengan sistem *drop-on-full* untuk menghindari efek antrean (*backpressure*).

## Commit Log Terbaru
1. `feat: wire application components and implement graceful shutdown` (Task 6)
2. `feat: implement WebSocket hub for data broadcasting` (Task 5)
3. `feat: add MQTT subscriber for ventilators` (Task 4)
Seluruh tes aplikasi Backend (`go test ./...`) dinyatakan lulus (*PASS*).

## Langkah Selanjutnya
Milestone 2 (Backend) sudah rampung.
Fase berikutnya adalah **Milestone 3: UI Vue 3 & Real-Time Waveform (Frontend)** di mana kita akan berpindah ke folder `/frontend` untuk membangun sistem reaktivitas, Pinia store, dan *Canvas Renderer* untuk menampilkan gelombang monitor secara langsung.
