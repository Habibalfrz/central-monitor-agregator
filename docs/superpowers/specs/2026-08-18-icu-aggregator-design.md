# Spesifikasi Arsitektur: Sistem Agregator ICU (Central Monitor)

## 1. Konteks dan Tujuan
Sistem ini merupakan evolusi dari arsitektur OTRIS (Operating Theater Real-time Integration System) yang disesuaikan untuk ruang ICU (Intensive Care Unit). Jika OTRIS berfokus pada integrasi video dan alat medis dalam satu ruang operasi (single-room) secara in-memory, sistem ICU ini berfungsi sebagai **Central Monitor** yang mengagregasi data dari banyak tempat tidur (multi-bed) yang mencakup Pasien Monitor dan Ventilator. Sistem juga harus mendukung persistensi data untuk grafik tren historis dan kemampuan akses online (pemantauan jarak jauh).

## 2. Arsitektur Komponen (High-Level)
Sistem ini menggunakan arsitektur *event-driven* modular berbasis **Go (Golang)** untuk backend dan React untuk frontend, dikemas dalam container Docker. Go dipilih karena keunggulannya dalam menangani konkurensi (goroutines), efisiensi memori, dan performa I/O networking yang sangat tinggi, yang krusial untuk menangani ribuan koneksi TCP dan WebSocket secara serentak dari puluhan tempat tidur ICU.

### 2.1 Backend (Go / Golang)
1.  **Ingestion Layer (Multi-Protocol Listener)**
    *   **TCP Server (Port 9000):** Menangani aliran data HL7 MLLP dari Pasien Monitor. Diimplementasikan menggunakan `net` package bawaan Go.
    *   **MQTT Client/Broker:** Terhubung ke MQTT Broker terpisah (misal Eclipse Mosquitto) atau menggunakan embedded broker (seperti Mochi-MQTT di Go) untuk menerima data dari IoT Gateway/Ventilator.
    *   **HTTP/REST Server (Port 3000):** Menerima injeksi data via standard REST atau HL7 FHIR. Diimplementasikan menggunakan *framework* ringan seperti Fiber, Gin, atau `net/http` standar (terutama untuk Go 1.22+).
2.  **Processing & Standardization Layer**
    *   **Parser & Canonical Mapper:** Goroutines yang mengonversi input mentah (HL7, MQTT JSON, FHIR) menjadi *Unified Canonical Model* (struktur struct internal Go).
    *   **Device State Engine (FSM):** Mengelola siklus hidup koneksi per perangkat/bed (`ONLINE`, `DEGRADED`, `OFFLINE`).
3.  **Storage Layer (Database)**
    *   Menggunakan **PostgreSQL** (untuk data relasional pasien, perangkat, bed) dan ekstensi **TimescaleDB** (di atas PostgreSQL) untuk log *time-series* vital signs yang sangat efisien.
    *   Penyimpanan menggunakan *batching/buffering* via *channels* Go (misal: agregasi tiap 10 detik/1 menit untuk tren, di-insert secara *bulk* ke DB).
4.  **Real-Time Output Layer**
    *   **WebSocket Server:** *Push* data *sub-second* ke dashboard web lokal.
    *   **MQTT Bridging:** Meneruskan (*forward*) subset data penting ke *Cloud MQTT Broker* eksternal untuk konsumsi aplikasi mobile atau dashboard jarak jauh.

### 2.2 Frontend (React + Vite + Zustand)
1.  **Central Station Dashboard (Multi-Bed Grid)**
    *   Tampilan *grid layout* (contoh: 4, 8, atau 16 bed).
    *   Setiap *cell* menampilkan *critical vital signs* (HR, SpO2, RR, NIBP) dan status ventilator (Mode, FiO2, PEEP) dengan warna indikator status (Normal, Warning, Critical).
2.  **Single Bed View (Drill-down)**
    *   Detail per pasien saat diklik.
    *   Menampilkan grafik tren (*time-series chart*) 24 jam terakhir yang diambil dari REST API/Database.
3.  **State Management & Networking**
    *   Zustand untuk *global state* ringan.
    *   Koneksi WebSocket *persistent* dengan mekanisme *auto-reconnect*.

## 3. Penjelasan Detail: Aliran Data IoT Gateway & MQTT
Terkait pertanyaan apakah diperlukan program di luar Go yang diinstal di hardware: **Ya, bergantung pada kemampuan bawaan alat medisnya.**

Berikut adalah rincian 3 skenario bagaimana data sampai ke MQTT Broker dan Backend Go kita:

### Skenario 1: Alat Medis Modern (Sudah Mendukung MQTT)
Jika ventilator atau pasien monitor sudah *smart* dan memiliki fitur MQTT bawaan:
*   **Hardware:** Tidak perlu hardware/gateway tambahan.
*   **Program Tambahan:** Tidak perlu.
*   **Alur:** Alat Medis -> (Konek ke Wi-Fi/LAN RS) -> Publish langsung ke MQTT Broker (Mosquitto) server kita.

### Skenario 2: Menggunakan IoT Gateway Komersial (Siap Pakai)
Jika alat menggunakan protokol lama (RS-232/Serial) dan Rumah Sakit membeli IoT Gateway komersial (contoh: Moxa NPort, perangkat konverter medis khusus):
*   **Hardware:** Box IoT Gateway (dicolok ke alat medis via kabel Serial/USB, dan ke tembok via kabel LAN).
*   **Program Tambahan:** Tidak perlu *coding*. Kita hanya melakukan *konfigurasi* di antarmuka web alat gateway tersebut untuk mengarahkannya ke IP MQTT Broker kita.
*   **Alur:** Alat Medis -> (Kabel Serial) -> IoT Gateway -> (Protokol internal konverter) -> MQTT Broker kita. Backend Go kita mungkin perlu *parser* khusus untuk menerjemahkan format JSON bawaan dari pabrik gateway tersebut.

### Skenario 3: IoT Gateway Custom (Misal: ESP32 / Raspberry Pi)
Jika kita membangun sendiri alat pengonversinya karena keterbatasan budget atau butuh pembacaan custom dari alat medis lama:
*   **Hardware:** Mikrokontroler (ESP32) atau mini-komputer (Raspberry Pi).
*   **Program Tambahan:** **YA**. Perlu ada program kecil terpisah yang berjalan di perangkat ini.
    *   Jika pakai ESP32: Program C++ (Arduino IDE/ESP-IDF) yang bertugas membaca pin Serial RX/TX, membungkusnya jadi JSON, dan mem-publish ke MQTT.
    *   Jika pakai Raspberry Pi: Script Python ringan (menggunakan library `pyserial` dan `paho-mqtt`) yang membaca port USB dan mengirim via MQTT.
*   **Alur:** Alat Medis -> (Kabel Serial/USB) -> ESP32/Raspberry Pi (menjalankan script C++/Python) -> Publish MQTT -> MQTT Broker kita.

**Posisi Backend Go Kita:**
Terlepas dari Skenario 1, 2, atau 3 yang terjadi di lapangan, **kode di sistem Agregator ICU (Golang) ini tidak berubah**. Sistem Golang kita hanya bertindak sebagai **Subscriber**. Begitu data (apapun formatnya) masuk ke topik MQTT (misal: `icu/bed-1/vent`), program Go kita menerimanya, mem-parsing-nya, lalu memprosesnya ke Dashboard dan Database.

## 4. Mekanisme Online (Remote Access)
Untuk memenuhi syarat "dapat di-online-kan", kita menerapkan pendekatan hybrid:
1.  **Secure Tunneling (Primary Web Access):** 
    Menggunakan *Cloudflare Tunnel* (atau solusi reverse proxy serupa) yang berjalan sebagai container di server lokal RS. Ini mengekspos Web Dashboard (Port 3000) ke URL publik secara aman via HTTPS tanpa membuka *inbound port* di router/firewall Rumah Sakit.
2.  **MQTT Telemetry (Mobile/3rd Party):**
    Backend Go secara proaktif mem-*publish* data *telemetry* yang sudah dirapikan (dari Canonical Model) ke broker MQTT *cloud* (misal di AWS/GCP). Aplikasi seluler dokter dapat langsung melakukan *subscribe* ke broker *cloud* ini, sehingga mereka bisa memantau pasien dari rumah tanpa memberikan beban atau risiko keamanan tambahan pada jaringan internal Rumah Sakit.

## 5. Keamanan
*   **Database:** Wajib menggunakan autentikasi kuat.
*   **Frontend/API:** Karena dapat diakses online, perlu ditambahkan JWT Authentication (berbeda dengan OTRIS yang open tanpa auth).
*   **Tunneling:** Akses via Cloudflare wajib dibatasi dengan Access Policy (contoh: OTP via email atau whitelist IP/Email dari dokter/perawat terkait).

## 6. Testing & Deployment
*   Semua komponen (Backend Go, Frontend React, PostgreSQL+Timescale, Mosquitto, Tunnel) di-deploy menggunakan `docker-compose`.
*   Aplikasi Go dikompilasi menjadi *binary* mandiri berukuran kecil, dimasukkan ke dalam container *scratch* atau *alpine*, sehingga *footprint* memori sangat minimal dan proses *startup* sangat instan.
