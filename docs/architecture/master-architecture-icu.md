# 🏛️ MASTER ARCHITECTURE DOCUMENT: ICU CENTRAL MONITOR AGGREGATOR

> **Versi**: 1.0 | **Tanggal**: 18 Agustus 2026 | **Tech Stack**: Golang, React, PostgreSQL, TimescaleDB, MQTT

---

## 1. PENDAHULUAN & KONSEP UTAMA
Sistem **ICU Central Monitor Aggregator** adalah platform pemantauan terpusat yang dirancang khusus untuk ruang Intensive Care Unit (ICU). Sistem ini mengumpulkan, menstandardisasi, dan menampilkan data vital (telemetri) dari puluhan tempat tidur (Bed) yang dilengkapi dengan berbagai alat medis seperti Pasien Monitor dan Ventilator.

### Perbedaan Fundamental dengan OTRIS (Sistem Sebelumnya)
| Parameter | OTRIS (Ruang Operasi) | ICU Central Monitor |
| :--- | :--- | :--- |
| **Fokus Area** | 1 Ruangan (Single-room), Banyak Alat, + Kamera. | 1 Bangsal (Multi-room/Bed), Pasien Monitor & Ventilator. |
| **Penyimpanan** | Murni *In-Memory* (hilang saat server mati). | **Database Persisten** (PostgreSQL + TimescaleDB) untuk histori. |
| **Durasi Data** | Hanya selama operasi berlangsung (beberapa jam). | Terus menerus 24/7 (pemantauan berhari-hari). |
| **Akses Jaringan** | Tertutup di dalam jaringan lokal RS (LAN). | **Hybrid** (Lokal RS + Akses Online via Tunnel/Cloud MQTT). |
| **Tech Backend** | Node.js (Single-threaded). | **Go / Golang** (Multi-threaded / Goroutines) untuk performa I/O tinggi. |

---

## 2. TOPOLOGI JARINGAN & ALIRAN DATA (THE DATA FLOW)

Aliran data dari pasien hingga ke layar perawat/dokter melewati 4 fase utama (Pipeline):

### Fase 1: Akuisisi Data di Sisi Ranjang (Bedside Ingestion)
Bagaimana alat medis mengirim data ke server? Terbagi dalam 3 skenario:
1.  **Alat Lama (Legacy TCP/HL7):** Pasien monitor langsung disambungkan ke kabel LAN, mengirim data TCP murni (HL7 MLLP) ke Port `9000` di server kita.
2.  **Alat IoT Modern:** Alat medis (misal ventilator baru) yang sudah memiliki fitur MQTT langsung terhubung ke Wi-Fi dan mem-publish data ke MQTT Broker (Port `1883`) di server kita.
3.  **Alat Lama via IoT Gateway (Custom/Komersial):** Alat medis (RS-232/Serial) disambungkan ke kotak **IoT Gateway** (seperti Raspberry Pi / ESP32). Gateway ini membaca kabel serial, menerjemahkan datanya menjadi JSON, lalu mengirimkannya via Wi-Fi (MQTT) ke server kita. Backend kita hanya bertugas sebagai "Pendengar" (Subscriber).

### Fase 2: Standardisasi & State Management (Di Dalam Backend Go)
Data yang masuk bentuknya bermacam-macam (HL7, JSON Ventilator, dll).
*   **Parser:** Mengubah bentuk mentah tersebut menjadi satu struktur seragam yang disebut **Canonical Model**.
*   **Event Bus (Channels Go):** Data yang sudah seragam dimasukkan ke "ban berjalan" internal.
*   **Device State Machine (FSM):** Mesin pendeteksi status. Jika alat berhenti mengirim data selama X detik, status diubah menjadi `DEGRADED`. Jika lebih lama lagi, menjadi `OFFLINE`.

### Fase 3: Distribusi (Output Cabang Tiga)
Dari "ban berjalan", data dicabang menjadi tiga jalur secara bersamaan:
1.  **Jalur Real-Time (Web):** Dikirim via **WebSocket** ke layar TV / Komputer Perawat di Central Station dengan jeda kurang dari 1 detik.
2.  **Jalur Histori (Database):** Ditampung (*buffer*) selama beberapa detik, lalu disimpan secara *bulk/batch* ke **TimescaleDB**. Ini menjaga Harddisk (I/O) tidak jebol.
3.  **Jalur Eksternal (Cloud):** Data vital (yang sudah disaring) dikirim ke Cloud MQTT Broker untuk memicu notifikasi di aplikasi HP dokter yang sedang berada di luar RS.

---

## 3. ARSITEKTUR BACKEND (GOLANG)
Backend dibangun menggunakan prinsip *Domain-Driven Design* yang sangat modular.

### 3.1. Struktur Folder (Standard Go Layout)
```text
backend/
├── cmd/
│   └── server/
│       └── main.go                  # Entry point: Inisiasi DB, MQTT, WS, dan Goroutines
├── internal/
│   ├── config/                      # Manajemen variabel environment (.env)
│   ├── models/                      
│   │   ├── canonical.go             # Struct standar (Canonical Data Model)
│   │   └── state.go                 # Struct FSM (ONLINE, DEGRADED, OFFLINE)
│   ├── ingestion/                   # Layer Pintu Masuk
│   │   ├── tcp_hl7_listener.go      # Pekerja (Goroutine) menangkap HL7 MLLP
│   │   └── mqtt_subscriber.go       # Pekerja (Goroutine) menangkap topik MQTT dari IoT
│   ├── parsers/                     # Layer Penerjemah
│   │   ├── hl7_parser.go            # Mengubah string HL7 ke model Canonical
│   │   └── ventilator_parser.go     # Mengubah JSON alat khusus ke model Canonical
│   ├── state/
│   │   └── fsm_engine.go            # Memantau kapan alat hidup/mati (Watchdog)
│   ├── storage/                     # Layer Penyimpanan
│   │   ├── postgres_conn.go         # Manajemen pool koneksi database
│   │   └── timeseries_repo.go       # Query & Bulk insert untuk grafik tren
│   ├── output/                      # Layer Pintu Keluar
│   │   ├── websocket_hub.go         # Pengelola client web yang terkoneksi
│   │   └── mqtt_bridge.go           # Mengirim data keluar ke Cloud
│   └── api/
│       └── rest_handlers.go         # Endpoint HTTP GET (misal: /api/history?bed=1)
├── pkg/
│   └── logger/                      # Standard logger terpusat
├── go.mod
└── Dockerfile
```

---

## 4. ARSITEKTUR FRONTEND (REACT + VITE)
Frontend berupa Single Page Application (SPA) yang sangat reaktif. Tidak me-render ulang seluruh halaman jika 1 angka detak jantung berubah, berkat penggunaan **Zustand**.

### 4.1. Struktur Folder
```text
frontend/
├── index.html
├── vite.config.ts
├── src/
│   ├── main.tsx
│   ├── App.tsx                      # Router (Central Station vs Bed Detail)
│   ├── index.css                    # Tailwind CSS v4 & Tema Warna (Merah Kritis, dll)
│   ├── store/                       # State Management (Tanpa Redux)
│   │   ├── useClinicalStore.ts      # Menyimpan data Live Vital Signs dari WS
│   │   └── useUiStore.ts            # Menyimpan state menu & interaksi layar
│   ├── hooks/
│   │   └── useWebsocket.ts          # Menghubungkan ke Backend, auto-reconnect jika putus
│   ├── services/
│   │   └── api.ts                   # Memanggil REST API (histori pasien) via Axios
│   ├── components/
│   │   ├── bed/                     # Komponen spesifik tempat tidur
│   │   │   ├── BedGridCard.tsx      # Kartu kecil pasien (Grid View)
│   │   │   └── VitalSignBlock.tsx   # Blok tulisan HR, SpO2 dengan animasi detak
│   │   ├── charts/
│   │   │   └── TrendChart.tsx       # Grafik interaktif 24 jam (misal pakai Recharts)
│   │   └── layout/
│   │       ├── Header.tsx           # Jam lokal, Status Jaringan, Indikator Alarm Global
│   │       └── Sidebar.tsx
│   └── pages/
│       ├── CentralStation.tsx       # Tampilan Utama: Grid 8/16 Bed
│       ├── BedDetail.tsx            # Tampilan Detail 1 Pasien: Grafik & Info Lengkap
│       └── Settings.tsx             # Konfigurasi batas Alarm (Threshold) per bed
```

---

## 5. DESAIN DATABASE (POSTGRESQL + TIMESCALEDB)
Karena kita menangani deret waktu (time-series) yang sangat masif, relational DB biasa akan lambat jika tabelnya membengkak. **TimescaleDB** (ekstensi PostgreSQL) adalah solusinya.

### 5.1. Skema Tabel Konseptual
1.  **Table `patients` (Relational):** Data demografi (ID, Nama, Tgl Lahir, Tgl Masuk).
2.  **Table `beds` (Relational):** Data tempat tidur (Bed ID, Ruangan, Status Kosong/Terisi).
3.  **Table `devices` (Relational):** Inventaris alat (Device ID, Tipe, Mac Address).
4.  **Table `telemetry` (Hypertable / Time-Series):** 
    *   Kolom: `time` (Timestamp), `bed_id`, `device_id`, `hr`, `spo2`, `rr`, `nibp_sys`, `nibp_dia`.
    *   Sifat: Otomatis di-partisi oleh TimescaleDB berdasarkan waktu (misal: partisi per hari). Pencarian data 3 hari lalu akan langsung lompat ke partisi yang tepat tanpa membaca seluruh tabel.

---

## 6. MEKANISME ONLINE (REMOTE ACCESS)

Agar dokter dapat memantau pasien dari luar rumah sakit tanpa membongkar keamanan firewall rumah sakit:

1.  **Akses Dashboard Web (Cloudflare Tunnel):**
    *   Kita menginstal daemon `cloudflared` di server lokal ICU.
    *   Tunnel ini membuka koneksi keluar (outbound) yang aman ke server Cloudflare.
    *   Dokter mengetik URL `https://icu.rumahsakit.com` di browser, Cloudflare akan meneruskannya lewat tunnel ke port `3000` (Frontend) di dalam.
    *   Dilengkapi **Cloudflare Access** (Zero Trust) meminta PIN via Email dokter sebelum bisa melihat halaman web.
2.  **Akses Aplikasi Mobile (Cloud MQTT):**
    *   Golang backend memiliki modul `mqtt_bridge.go`.
    *   Modul ini mem-publish data ringan (hanya vital sign kritis/alarm) ke broker publik aman (seperti AWS IoT atau HiveMQ Cloud).
    *   Aplikasi Android/iOS milik dokter "mendengarkan" broker publik ini. Jika ada alarm berbunyi, HP langsung bergetar.

---

## 7. DEPLOYMENT & INFRASTRUKTUR

Semua dibungkus rapi dalam **Docker** agar mudah dipasang di server rumah sakit.

### `docker-compose.yml` (Gambaran Sistem Berjalan)
*   Container 1: **PostgreSQL + TimescaleDB** (Database).
*   Container 2: **Mosquitto** (Local MQTT Broker untuk IoT Gateway).
*   Container 3: **Backend Go** (Mengolah data, mengonsumsi sangat sedikit RAM ~50MB).
*   Container 4: **Frontend React/Vite** (Dilayani via Nginx/Node).
*   Container 5: **Cloudflare Tunnel** (Jembatan ke dunia luar).

Server lokal cukup menggunakan Mini PC (Intel NUC/Dell Optiplex) atau Server Rak standar dengan sistem operasi Linux (Ubuntu Server). Tidak butuh spek super tinggi karena Go sangat efisien.

---

## 8. ALUR EKSEKUSI & SIKLUS HIDUP DATA (LIFECYCLE)

Bagian ini menjelaskan *step-by-step* apa yang terjadi sejak detik pertama server dinyalakan (`main.go` dieksekusi) hingga data muncul di layar perawat. Ini juga menjelaskan interaksi antar-file di dalam folder `backend/`.

### 8.1. Fase Startup (Saat Server Dinyalakan)
Ketika operator menjalankan aplikasi backend (mengeksekusi `main.go`), inilah urutan kejadiannya:

1.  **Membaca Konfigurasi:** `main.go` memanggil fungsi di `internal/config/config.go` untuk membaca *environment variables* (contoh: Port TCP 9000, alamat URL Database, URL MQTT Broker lokal).
2.  **Menyiapkan Saluran (Channel):** `main.go` membuat sebuah **Go Channel** besar (misal bernama `dataStream`). Bayangkan ini seperti pipa pralon raksasa yang akan menerima air dari berbagai sumber.
3.  **Membuka Pintu (Listeners):** `main.go` secara bersamaan (menggunakan *Goroutines*) menjalankan dua file penjaga pintu:
    *   Mengeksekusi fungsi di `internal/ingestion/tcp_hl7_listener.go`. File ini akan membuka Port 9000 dan bersiap menerima koneksi TCP dari Pasien Monitor yang menggunakan kabel LAN langsung.
    *   Mengeksekusi fungsi di `internal/ingestion/mqtt_subscriber.go`. File ini akan terkoneksi ke Mosquitto (Broker MQTT) dan melakukan *Subscribe* (berlangganan) ke topik tertentu (misal `icu/+/vitals`). *Betul, untuk alat medis yang terhubung lewat IoT Gateway, alurnya menggunakan MQTT*.
4.  **Menyiapkan Pintu Keluar (Output):** `main.go` juga menjalankan `internal/output/websocket_hub.go` untuk membuka koneksi WebSocket di Port 3000, siap jika ada *browser* frontend yang terkoneksi.
5.  **Menjalankan Mesin Pemroses:** `main.go` menjalankan *loop* utama (sebuah goroutine) yang terus-menerus memantau ujung pralon `dataStream`.

### 8.2. Fase Ingestion (Saat Alat Medis Mengirim Data)

Mari kita ambil contoh 2 alat yang berbeda: **Pasien Monitor A (Kabel LAN)** dan **Ventilator B (IoT Gateway/MQTT)**. Keduanya mengirim data secara bersamaan.

**Skenario A: Pasien Monitor A (Kabel LAN langsung - TCP)**
1.  Pasien Monitor A mengirim teks mentah HL7 MLLP ke IP Server Port 9000.
2.  File `tcp_hl7_listener.go` menerima teks ini. Karena masih berbentuk HL7 mentah, ia langsung mengoper teks ini ke penerjemahnya, yaitu `internal/parsers/hl7_parser.go`.
3.  Fungsi di `hl7_parser.go` membongkar teks HL7, mengambil angka Heart Rate, SpO2, dll. Lalu membungkusnya ke dalam sebuah cetakan standar Go yang disebut `CanonicalData` (didefinisikan di `internal/models/canonical.go`).
4.  Data standar ini kemudian dimasukkan ke dalam pipa pralon utama (`dataStream`).

**Skenario B: Ventilator B (IoT Gateway - MQTT)**
1.  IoT Gateway membaca data dari Ventilator B, mengubahnya jadi JSON, dan mem-publish-nya ke Mosquitto (Broker MQTT).
2.  File `mqtt_subscriber.go` yang sedari tadi mendengarkan (subscribe), akan bereaksi menangkap JSON tersebut.
3.  Ia mengoper JSON ini ke `internal/parsers/ventilator_parser.go`.
4.  Fungsi di `ventilator_parser.go` menerjemahkan JSON spesifik alat tersebut ke dalam cetakan standar yang sama, `CanonicalData`.
5.  Data standar ini kemudian juga dimasukkan ke dalam pipa pralon utama (`dataStream`).

> **Poin Penting:** Terlihat bahwa apapun alatnya dan bagaimana cara masuknya, ujung-ujungnya data akan berubah menjadi cetakan yang seragam (Canonical) sebelum diproses lebih lanjut.

### 8.3. Fase Pemrosesan (Di Dalam Loop Utama)

Sekarang, ada banyak data Canonical mengalir keluar dari pipa `dataStream`. Di dalam `main.go`, *loop* utama akan mengambil data ini satu per satu dengan kecepatan sangat tinggi dan melakukan 3 hal:

1.  **Pembaruan Status (FSM):**
    Data dioper ke `internal/state/fsm_engine.go`. File ini mencatat: *"Oh, Bed 1 dan Bed 2 baru saja mengirim data, berarti status mereka ONLINE"*. Ia mencatat waktu terakhir alat mengirim data (*Last Heartbeat*). Jika ada alat yang berhenti mengirim data, fungsi di file ini akan menyadarinya dan mengubah statusnya menjadi `DEGRADED` atau `OFFLINE`.
2.  **Siaran Real-Time (Web):**
    Data dioper ke `internal/output/websocket_hub.go`. File ini bertugas sebagai penyiar. Ia langsung meneriakkan data tersebut melalui koneksi WebSocket ke semua layar Frontend (React) yang sedang terbuka. Hasilnya: angka di layar TV perawat berkedip berubah detik itu juga.
3.  **Penyimpanan ke Database (Buffered Storage):**
    Data dioper ke `internal/storage/timeseries_repo.go`. Alih-alih menyimpan tiap 1 data secara langsung ke database (yang akan membuat database kewalahan), file ini akan mengumpulkan data-data tersebut di memori (dalam sebuah *array* atau *buffer*). Begitu terkumpul (misal setiap 10 detik, atau saat jumlahnya mencapai 500 data), barulah file ini mengirim perintah `INSERT` masal (*bulk insert*) ke **PostgreSQL (TimescaleDB)**. Ini adalah cara yang benar untuk menangani data skala besar.

### 8.4. Fase Akses Frontend (Ketika Dokter Membuka Web)

Bagaimana Frontend menampilkan data historis?
1.  Dokter mengklik tombol grafik pada Bed 1 di Frontend (React).
2.  File `services/api.ts` di Frontend akan memanggil alamat REST API: `GET /api/history?bed=1`.
3.  Di Backend, file `internal/api/rest_handlers.go` menerima permintaan ini.
4.  Ia akan memanggil fungsi di `internal/storage/timeseries_repo.go` untuk mengambil data tren grafik dari PostgreSQL.
5.  Data grafik (JSON) dikirim kembali ke Frontend, dan grafik (*chart*) 24 jam digambar di layar.

Dengan alur dan pemisahan file ini, kode menjadi sangat modular, mudah dites, dan yang terpenting: **Tidak terjadi bottleneck (antrean macet)** karena setiap proses (menerima, menerjemahkan, menyimpan, menyiarkan) dikerjakan oleh *Goroutine* (pekerja) yang berbeda secara asinkron.

### 8.5. Flowchart Hubungan Antar File (Visualisasi Pipeline)

Berikut adalah representasi visual (Mermaid Flowchart) dari bagaimana file-file di backend Go berinteraksi secara *real-time*:

```mermaid
graph TD
    %% Eksternal Inputs
    PM[Pasien Monitor <br/> TCP HL7] -.->|Port 9000| TCP[tcp_hl7_listener.go]
    VENT[Ventilator <br/> via IoT Gateway] -.->|MQTT Publish| MQTT_BROKER[(Mosquitto Broker <br/> Port 1883)]
    MQTT_BROKER -.-> MQTT_SUB[mqtt_subscriber.go]

    %% Ingestion & Parsing Layer
    subgraph INGESTION LAYER
        TCP -->|Teks HL7| PARSER_HL7[hl7_parser.go]
        MQTT_SUB -->|JSON Mentah| PARSER_VENT[ventilator_parser.go]
    end

    %% Canonical Model & Data Stream
    CANONICAL((Model Standar <br/> canonical.go))
    PARSER_HL7 -->|Konversi ke| CANONICAL
    PARSER_VENT -->|Konversi ke| CANONICAL
    
    CANONICAL -->|Push ke Channel| STREAM{dataStream <br/> Go Channel}

    %% Processing & Output Layer
    subgraph PROCESSING & OUTPUT LAYER (main.go loop)
        STREAM -->|Data| FSM[fsm_engine.go <br/> Status Tracker]
        STREAM -->|Data| WS_HUB[websocket_hub.go <br/> Broadcaster]
        STREAM -->|Data| DB_BUFFER[timeseries_repo.go <br/> Data Buffer]
    end

    %% Frontend & Database
    WS_HUB ==>|WebSocket Push| FRONTEND[React Frontend <br/> Zustand Store]
    DB_BUFFER -.->|Bulk Insert 10s| DB[(PostgreSQL + <br/> TimescaleDB)]

    %% REST API Flow (Client Request)
    FRONTEND -.->|HTTP GET /api/history| API_REST[rest_handlers.go]
    API_REST -.->|Query| DB_BUFFER
```

**Penjelasan Singkat Flowchart:**
1. Dua sumber data masuk melalui `tcp_hl7_listener.go` dan `mqtt_subscriber.go`.
2. Masing-masing file listener menyerahkan data mentah ke *parser*-nya masing-masing.
3. *Parser* mengubah data tersebut menjadi bentuk seragam yang disebut `CanonicalData`.
4. Data seragam ini dilemparkan ke dalam satu antrean besar, yaitu `dataStream` (sebuah Channel di Golang).
5. Di ujung antrean, *loop* utama mengambil data dan langsung mendistribusikannya secara simultan ke 3 tempat: mesin status (`fsm_engine.go`), pemancar web (`websocket_hub.go`), dan penampung sementara (`timeseries_repo.go`) sebelum di-insert masal ke Database.
6. Frontend React akan menerima *update* langsung via WebSocket dari pemancar web, namun jika butuh data historis, ia akan meminta ke API REST.
