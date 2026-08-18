# 01 - System Architecture: ICU Central Monitor Aggregator

> **Versi:** 1.1  
> **Fokus:** Ingestion Numerik & Waveform, Edge Computing, Real-time Aggregation, Monorepo

## 1. Topologi Sistem & Infrastruktur
Sistem dirancang untuk berjalan di lingkungan *Edge* (Mini PC di dalam ruang ICU) guna menjamin latensi serendah mungkin (sub-second) dan ketersediaan tinggi tanpa bergantung pada koneksi internet eksternal.

*   **Edge Server:** Mini PC (Intel NUC/sejenisnya) menjalankan seluruh stack via Docker / Script Start terpusat.
*   **Networking:** Jaringan LAN/WLAN lokal khusus ICU.
*   **Sumber Data:**
    *   **Pasien Monitor:** via TCP/IP (HL7 MLLP) atau gateway RS-232 to TCP.
    *   **Ventilator:** via MQTT (via built-in Wi-Fi atau IoT Gateway).

## 2. Struktur Repository (Monorepo)
Agar memudahkan instalasi dan manajemen kode di Mini PC, project menggunakan arsitektur **Monorepo** yang sangat sederhana:

```text
system-agregator-icu/
├── backend/                # Root aplikasi Golang
│   ├── cmd/
│   ├── internal/
│   ├── go.mod
│   └── ...
├── frontend/               # Root aplikasi Vue.js + TypeScript
│   ├── src/
│   ├── package.json
│   └── ...
├── docs/                   # Spesifikasi & Dokumentasi
├── docker-compose.yml      # Orkestrasi Database (Postgres, Mosquitto)
└── start.sh                # Single Script Runner (Mematikan/Menyalakan seluruh sistem)
```
Dengan struktur ini, teknisi di RS hanya perlu menjalankan `./start.sh` di folder *root*, dan seluruh sistem (*backend, frontend, database*) akan menyala bersamaan.

## 3. Aliran Data (Dual-Pipeline Architecture)
Karena sistem menangani dua jenis beban kerja yang bertolak belakang (Numerik lambat vs Waveform sangat cepat), arsitektur dibagi menjadi *Dual-Pipeline*:

### A. Pipeline Numerik & Alarm (Low Frequency)
Menangani parameter seperti HR, SpO2, NIBP, FiO2, PEEP, dan status Alarm.
1.  **Ingestion:** Listener TCP (Port 9000) & MQTT Subscriber (Port 1883) menerima data.
2.  **Parsing:** Diubah menjadi format `CanonicalNumeric` dan `CanonicalAlarm`.
3.  **State & Storage:** Dikirim ke *Device State Engine*, lalu di-buffer dan disimpan ke **PostgreSQL + TimescaleDB** (misal: agregasi per 5 detik).
4.  **Broadcast:** Dikirim ke UI via **WebSocket** (JSON).

### B. Pipeline Waveform / Gelombang (High Frequency)
Menangani kurva real-time seperti ECG, Pleth, dan kurva Flow/Volume Ventilator (bisa mencapai 100-250 Hz atau data per detik).
1.  **Ingestion:** Diterima oleh listener yang sama.
2.  **Parsing:** Diubah menjadi paket byte kecil/array *float* `CanonicalWaveform`.
3.  **Bypass Storage:** **TIDAK** disimpan ke database utama secara persisten untuk mencegah matinya disk (I/O exhaustion) di Mini PC.
4.  **Direct Broadcast:** Langsung dilempar/di-pipe ke UI via **WebSocket**.

## 4. Komponen Backend (Golang)
Sistem menggunakan *Goroutines* dan *Channels* untuk menghindari *blocking*:
*   **Ingestor Service:** `tcp_listener`, `mqtt_subscriber`.
*   **Parser Engine:** Mengubah raw payload ke format Canonical.
*   **Aggregator Hub:** Menerima data dari berbagai alat di satu Bed ID dan menggabungkannya.
*   **WebSocket Broadcaster:** Memelihara *pool* koneksi ke layar Central Monitor.

## 5. Stack Teknologi Terpilih
| Komponen | Teknologi | Alasan |
| :--- | :--- | :--- |
| **Backend** | Golang 1.22+ | *High concurrency*, RAM footprint sangat kecil, unggul untuk TCP/WebSocket. |
| **Frontend** | Vue 3 (Composition API), TS, Vite, Pinia | *Proxy-based Reactivity* murni yang menolak *re-render* tidak perlu. Sangat efisien untuk *dashboard* padat data. TypeScript memastikan keamanan *mapping* data dari sensor. |
| **Render Gelombang** | HTML5 Canvas / WebGL | DOM (Vue/React) terlalu lambat untuk render 250fps. Gelombang digambar murni via Canvas API secara *native*. |
| **Database** | PostgreSQL + TimescaleDB | Stabil, dukungan *time-series* untuk grafik tren historis numerik. |
| **Broker IoT** | Eclipse Mosquitto | Ringan, standar industri untuk MQTT lokal. |
