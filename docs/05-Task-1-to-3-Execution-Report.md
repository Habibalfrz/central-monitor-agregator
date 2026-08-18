# Execution Report: Milestone 2 (Tasks 1 - 3)

## Status
**Berhasil Diselesaikan** untuk Task 1, Task 2, dan Task 3 dari Milestone 2. Sesuai instruksi Anda, eksekusi dihentikan sementara di titik ini.

## Detail Pengerjaan

### Task 1: Domain Models (Canonical)
- **Lokasi File:** `backend/internal/models/canonical.go`
- **Hasil:**
  - Struct `Numeric` (HR, SpO2, dll) dibuat fleksibel menggunakan `map[string]float64`.
  - Struct `Waveform` dibuat efisien untuk array point gelombang menggunakan `[]int32`.
  - Struct `Event` (Wrapper) dibuat untuk mem-multiplexing payload melalui event bus.
  - Dilakukan testing penuh untuk validasi serialisasi `encoding/json` stdlib. Sangat ringan dan cepat.

### Task 2: Parser Engine (Dummy)
- **Lokasi File:** `backend/internal/parser/engine.go`
- **Hasil:**
  - Interface `Parser` dibuat baku.
  - `DummyParser` diimplementasikan untuk melakukan _mocking_ sinyal Numerik dan Gelombang secara berkesinambungan.
  - Minor Finding (Deferred): `*rand.Rand` tidak thread-safe. Keputusan: parser akan di-instantiate per-koneksi client di sisi Ingestion, sehingga aman.

### Task 3: TCP Listener (Patient Monitor)
- **Lokasi File:** `backend/internal/ingestion/tcp_listener.go`
- **Hasil:**
  - Goroutine TCP Server aktif pada port `9000`.
  - Mendukung _graceful shutdown_ (terhubung langsung dengan `context.Context`).
  - Mengimplementasikan `ReadDeadline` untuk mencegah zombie connection.
  - Membuat `DummyParser` lokal pada setiap *incoming connection* (mengatasi thread-safety isu dari Task 2).
  - Melakukan tembakan data (*non-blocking send*) secara berkelanjutan (streaming) ke `Main Event Bus`.

## Minor Findings yang Ditangguhkan (Deferred)
Selama fase *Subagent Code Review*, ditemukan beberapa optimasi minor yang sengaja dilewati agar tidak memperlambat laju *Proof of Concept*:
1. Di bawah _stress-test_ yang sangat ekstrem, mengirim log warning pada setiap *dropped packet* di dalam channel Event Bus bisa menyebabkan "Log Spamming". Saran untuk ke depan: gunakan _rate-limiter_ log atau sekedar *metrics counter*.

## Commit Log
Semua _code_ di atas sudah lolos tes (`go test ./...`) dan di-*commit* dengan rapi ke branch `main`.

## Langkah Selanjutnya
Jika Anda sudah siap melanjutkan, kita bisa memutar ulang proses *Subagent-Driven Development* untuk menyelesaikan sisa Task di Milestone 2:
- **Task 4:** MQTT Subscriber
- **Task 5:** WebSocket Broadcaster
- **Task 6:** Main Event Bus & Application Wiring (`main.go`)
