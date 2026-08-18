# 04 - Development Roadmap & Plan

> **Versi:** 2.0  
> **Fokus:** Eksekusi terstruktur dengan arsitektur Monorepo, Backend (Go), Frontend (Vue 3 + TS), dan Deployment (Podman/Edge Server).

Pembangunan sistem **ICU Central Monitor Aggregator** dibagi menjadi 5 Milestone utama. Pekerjaan dilakukan secara sekuensial (berurutan) agar *Proof of Concept* bisa diuji pada setiap fasenya.

---

## Milestone 1: Setup Workspace & Monorepo
*Fokus: Membangun struktur folder dasar agar pengembangan Backend dan Frontend dapat berjalan secara berdampingan tanpa script deployment yang kompleks di awal.*

*   [ ] **Inisiasi Root Folder:** Buat struktur utama proyek.
*   [ ] **Setup Backend (Golang):**
    *   Buat folder `/backend`.
    *   Jalankan `go mod init sistem-icu-backend`.
    *   Buat kerangka *Standard Go Layout* (`/cmd`, `/internal`, `/pkg`).
*   [ ] **Setup Frontend (Vue 3):**
    *   Buat folder `/frontend`.
    *   Jalankan `npm create vue@latest` di dalam `/frontend` (Pilih: TypeScript, JSX, Vue Router, dan Pinia).
    *   Bersihkan *boilerplate* bawaan Vue, pastikan aplikasi bisa berjalan dengan `npm run dev` berupa halaman kosong.

---

## Milestone 2: Core Ingestion Engine (Backend)
*Fokus: Membuat server Golang yang mampu menerima data dari alat medis, menerjemahkannya, dan memancarkannya kembali ke web.*

*   [ ] **Domain Models:** Buat file `internal/models/canonical.go`. Definisikan `struct` baku untuk Numerik (HR, SpO2) dan Waveform (Gelombang).
*   [ ] **TCP Listener (Pasien Monitor):** Buat Goroutine di `internal/ingestion/tcp_listener.go` yang membuka koneksi TCP di Port 9000 untuk mendengarkan kiriman data (HL7/Serial).
*   [ ] **MQTT Subscriber (Ventilator):** Buat Goroutine di `internal/ingestion/mqtt_subscriber.go` yang terkoneksi ke broker MQTT (Port 1883) untuk menangkap payload ventilator.
*   [ ] **Parser Engine:** Buat fungsi *dummy* pembongkar *payload* (parser). Fungsi ini menerima *string/json* mentah dan merubahnya menjadi struct `Canonical`.
*   [ ] **Main Event Bus (Go Channel):** Buat sebuah saluran pipa utama (`dataStream` channel) di `main.go`. Semua data hasil *parsing* akan dilempar ke pipa ini.
*   [ ] **WebSocket Broadcaster:** Buat `websocket_hub.go` di port 3000. Fungsi ini akan mengambil data dari `dataStream` dan memancarkannya (*broadcast*) dalam format JSON ke semua *browser* yang terkoneksi.

---

## Milestone 3: UI Vue 3 & Real-Time Waveform (Frontend)
*Fokus: Menangkap data dari Backend dan merendernya di layar browser secara sangat efisien.*

*   [ ] **WebSocket Composable:** Buat rutin khusus `src/composables/useWebsocket.ts` untuk mengurus koneksi WebSocket dan fitur *auto-reconnect* jika sinyal putus.
*   [ ] **Pinia State Management:** Buat `src/stores/vitalsStore.ts` untuk menyimpan *state* numerik. (Vue secara otomatis hanya akan merender ulang DOM yang angkanya berubah berkat *Proxy Reactivity*).
*   [ ] **Komponen UI Numerik:** Buat rancangan **"Single Bed View"**. Ikat (*bind*) data dari Pinia ke komponen Vue untuk menampilkan angka raksasa HR, SpO2, dan NIBP.
*   [ ] **Integrasi Canvas (Waveform):** Ini krusial! Buat komponen `<WaveformCanvas />`. 
    *   *Rule:* **Dilarang** menyimpan array gelombang ke dalam *state reactive* Vue.
    *   Gunakan hook `onMounted` untuk menempelkan siklus *Vanilla Javascript* (`requestAnimationFrame`). 
    *   Gambar piksel gelombang (ECG/Pleth) langsung ke HTML5 Canvas API berdasarkan *buffer* dari WebSocket agar peramban (*browser*) tidak *crash*.

---

## Milestone 4: Persistence & Aggregation (Database)
*Fokus: Menyimpan data angka (numerik) untuk keperluan grafik tren masa lalu, dan agregasi multi-bed.*

*   [ ] **Setup Local DB:** Gunakan Docker/Podman lokal untuk menjalankan PostgreSQL + TimescaleDB.
*   [ ] **Database Schema:** Terapkan desain tabel relasional (`patients`, `beds`) dan *hypertable* TimescaleDB (`telemetry`).
*   [ ] **Buffered DB Writer (Backend):** Tambahkan Goroutine baru di Golang (`timeseries_repo.go`). Ia akan menangkap data dari `dataStream`, menimbunnya (*buffer*) selama 5 detik, lalu melakukan perintah `Bulk Insert` ke database.
*   [ ] **REST API Endpoint:** Buat API `/api/history?bed=1` di Golang untuk membaca tabel historis.
*   [ ] **Trend Chart UI:** Di Frontend, pasang *library chart* (seperti Apache ECharts atau Recharts) untuk menampilkan grafik 24 jam terakhir berdasarkan data dari REST API.
*   [ ] **Central Station Aggregation:** Buat halaman beranda UI yang menampilkan *Grid* kotak kecil berisi 8-16 *Bed Card* secara serentak. Uji coba dengan melakukan *Load Test* (simulasi alat medis) dari terminal.

---

## Milestone 5: Deployment & Edge Setup (Podman)
*Fokus: Membungkus seluruh aplikasi menjadi container yang aman, *rootless*, dan dapat menyala otomatis saat Mini PC ICU dihidupkan.*

*   [ ] **Containerization Backend:** Buat `Containerfile` (sama seperti Dockerfile) untuk Go Backend (metode *Multi-stage build* agar ukurannya di bawah 50MB).
*   [ ] **Containerization Frontend:** Buat `Containerfile` untuk Vue (Di-*build* statis, lalu disajikan menggunakan server Nginx Alpine).
*   [ ] **Podman Compose:** Buat file `podman-compose.yml` di *root* yang mengatur *networking* antara:
    1.  Postgres + TimescaleDB
    2.  Mosquitto MQTT
    3.  Backend (Go)
    4.  Frontend (Nginx)
*   [ ] **Persistent Volumes:** Atur *volume mapping* untuk direktori Postgres agar data pasien tidak lenyap saat container di-restart.
*   [ ] **Systemd Auto-Start Integration:** Eksport *compose file* menjadi layanan *systemd* (menggunakan `podman generate systemd`). Daftarkan sebagai servis OS Linux sehingga sistem 100% otomatis menyala (*auto-boot*) saat Mini PC dinyalakan, tanpa perlu klik atau *script* manual.
