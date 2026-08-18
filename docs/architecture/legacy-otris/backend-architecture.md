# 📋 LAPORAN ANALISIS MENDALAM BACKEND OTRIS
## Operating Theater Real-time Integration System
> **Tanggal Analisis**: 10 Juli 2026 | **Versi**: 1.0.0 | **Status**: ✅ Pipeline End-to-End Selesai

---

## 1. GAMBARAN UMUM SISTEM

**OTRIS** adalah sistem integrasi data real-time ruang operasi yang menghubungkan perangkat medis (patient monitor, mesin anestesi) dan kamera bedah ke ekosistem kesehatan nasional Indonesia (SATUSEHAT) melalui standar HL7 FHIR. Sistem ini dibangun sebagai **event-driven pipeline** yang berjalan pada Node.js, tanpa framework HTTP eksternal, dan sepenuhnya menggunakan penyimpanan **in-memory** (tanpa database).

---

## 2. TECH STACK LENGKAP

| Komponen | Teknologi | Versi | Kegunaan |
|---|---|---|---|
| **Runtime** | Node.js | v20 (Alpine Docker) | Server-side JavaScript |
| **Module System** | CommonJS | - | `require()`/`module.exports` |
| **HTTP Server** | `http` (built-in Node.js) | - | REST API server (port 3000) — tanpa Express/Koa |
| **TCP Server** | `net` (built-in Node.js) | - | HL7 listener (port 9000) |
| **WebSocket** | `ws` | ^8.20.0 | Real-time push ke browser dashboard |
| **MQTT Broker** | `aedes` | ^0.51.3 | Embedded MQTT broker (port 1883) |
| **MQTT Client** | `mqtt` | ^5.15.1 | Koneksi ke broker internal |
| **HTTP Client** | `axios` | ^1.15.0 | Pengiriman FHIR Bundle ke SATUSEHAT |
| **Crypto** | `crypto` (built-in) | - | Pembuatan UUID event |
| **File System** | `fs` (built-in) | - | Logging & staging bundle |
| **Containerisasi** | Docker | Multi-stage Alpine | Deployment ke Jetson Nano |
| **Frontend (Legacy)** | HTML + TailwindCSS CDN | - | Dashboard validasi |
| **Hardware Adapter** | TypeScript (stub) | - | Jetson Nano adapter (belum implementasi) |

### Dependencies (`package.json`)
```json
{
  "aedes": "^0.51.3",
  "axios": "^1.15.0",
  "mqtt": "^5.15.1",
  "ws": "^8.20.0"
}
```

### Port Allocation
| Port | Protokol | Fungsi |
|---|---|---|
| `3000` | HTTP + WebSocket | REST API + Realtime Events |
| `9000` | TCP Raw | HL7 Listener (input alat medis) |
| `1883` | MQTT TCP | Embedded broker (fallback: 1884) |

---

## 3. DIRECTORY TREE LENGKAP

```
backend/
├── otris_backend_architecture.md          # Dokumen arsitektur
├── package-lock.json
│
├── otris-core/                            # ★ CORE BACKEND SERVICE
│   ├── Dockerfile                         # Multi-stage Alpine build
│   ├── package.json                       # Dependencies
│   ├── package-lock.json
│   │
│   ├── server/
│   │   └── server.js                      # 🏠 ENTRY POINT — Master Orchestrator (318 baris)
│   │
│   ├── drivers/
│   │   └── hl7.driver.js                  # TCP Socket listener port 9000
│   │
│   ├── parsers/
│   │   ├── hl7.parser.js                  # Raw HL7 string → JSON
│   │   └── mdc.mapper.js                  # Kamus MDC IEEE 11073 → key OTRIS
│   │
│   ├── canonical/
│   │   ├── canonical.builder.js           # JSON → Canonical Envelope
│   │   ├── canonical.validator.js         # Gatekeeper: error vs warning
│   │   └── canonical.selector.js          # Pilih field klinis untuk FHIR
│   │
│   ├── state/
│   │   ├── device.state.engine.js         # FSM: CONNECTING→READY→ACTIVE→DEGRADED→OFFLINE (364 baris)
│   │   ├── device.state.rules.js          # Transition rules + timeout config
│   │   ├── device.state.store.js          # In-memory Map untuk device state
│   │   └── telemetry.buffer.js            # Last Known State cache
│   │
│   ├── fhir/
│   │   ├── fhir.builder.js               # Orchestrator: Canonical → FHIR Bundle
│   │   ├── fhir.validator.js              # Validasi sebelum build
│   │   ├── patient.builder.js             # Build FHIR Patient
│   │   ├── device.builder.js              # Build FHIR Device
│   │   ├── encounter.builder.js           # Build FHIR Encounter
│   │   ├── procedure.builder.js           # Build FHIR Procedure
│   │   ├── observation.builder.js         # Build FHIR Observation (LOINC)
│   │   ├── bundle.builder.js              # Wrap resources → Bundle
│   │   └── fhir.log.js                    # Logger proses build
│   │
│   ├── mappers/
│   │   └── canonical.to.fhir.js           # Bridge: canonical → staging
│   │
│   ├── output/
│   │   ├── output.processor.js            # Orchestrator: validate → send → retry
│   │   ├── output.validator.js            # Validasi bundle sebelum kirim
│   │   ├── satusehat.sender.js            # HTTP POST ke SATUSEHAT / Mock
│   │   ├── fhir.staging.writer.js         # Simpan bundle JSON ke disk
│   │   ├── fhir.api.client.js             # ⚪ LEGACY (tidak dipakai)
│   │   └── retry.queue.js                 # Auto-retry queue (max 3x, jeda 7s)
│   │
│   ├── realtime/
│   │   ├── event.emitter.js               # Dual broadcast: WS + MQTT
│   │   ├── event.envelope.js              # Bungkus event dengan metadata
│   │   ├── event.types.js                 # Enum 21+ tipe event
│   │   ├── event.channels.js              # Resolve target channel
│   │   ├── event.logger.js                # Console log setiap event
│   │   ├── websocket.server.js            # WebSocket server setup
│   │   ├── clinical.simulator.js          # Mock clinical data generator
│   │   ├── broadcaster.js                 # ⚪ LEGACY
│   │   └── telemetry.simulator.js         # ⚪ LEGACY
│   │
│   ├── mqtt/
│   │   ├── mqtt.broker.js                 # Embedded Aedes MQTT broker
│   │   ├── mqtt.publisher.js              # High-level publish API
│   │   └── mqtt.topics.js                 # Topic constants & parser
│   │
│   ├── logs/
│   │   ├── transmission.log.js            # Transparency Log (async file+memory)
│   │   └── transmission_history.jsonl     # Persistent log file (305KB, 1429 entries)
│   │
│   ├── dashboard/
│   │   └── transparency.service.js        # Service layer untuk dashboard data
│   │
│   ├── frontend/
│   │   ├── index.html                     # Dashboard UI (TailwindCSS)
│   │   └── app.js                         # Dashboard WS logic
│   │
│   └── src/                               # Domain-Driven Modules (OOP)
│       ├── health/
│       │   ├── api/
│       │   │   ├── health.controller.js
│       │   │   └── health.routes.js
│       │   ├── engine/
│       │   │   ├── stream-health.evaluator.js
│       │   │   └── unified-health.watchdog.js
│       │   ├── store/
│       │   │   └── health.store.js
│       │   └── events/
│       │       └── health.publisher.js
│       │
│       ├── sessions/
│       │   ├── api/
│       │   │   ├── session.controller.js
│       │   │   └── session.routes.js
│       │   ├── services/
│       │   │   └── session.service.js
│       │   ├── store/
│       │   │   └── session.store.js
│       │   └── events/
│       │       └── session.publisher.js
│       │
│       ├── sources/
│       │   ├── api/
│       │   │   ├── source.controller.js
│       │   │   └── source.routes.js
│       │   ├── registry/
│       │   │   └── source.registry.js
│       │   ├── services/
│       │   │   └── source.service.js
│       │   └── events/
│       │       └── source.publisher.js
│       │
│       └── streams/
│           ├── api/
│           │   ├── stream.controller.js
│           │   └── stream.routes.js
│           ├── registry/
│           │   ├── stream-slot.registry.js
│           │   ├── stream-slot.types.js
│           │   ├── stream-slot.manager.js
│           │   └── stream-slot.validator.js
│           ├── services/
│           │   ├── stream-register.service.js
│           │   ├── stream-primary.service.js
│           │   └── stream-status.service.js
│           └── events/
│               └── stream-event.publisher.js
│
├── otris-docs/                            # Dokumentasi
│   ├── otris_full_context.md              # Full context (23KB)
│   ├── otris_system_analysis.md           # System analysis terkini (32KB)
│   ├── otris_system_analysis-ori.md       # System analysis original
│   └── system_analysis.md                 # Analisa sistem awal (9KB)

src/ (Root — Hardware Integration)
├── config/                                # Konfigurasi (kosong)
└── hardware-integration/
    ├── README.md                          # Dokumentasi RTSP & USB capture
    └── adapters/
        └── jetsonAdapter.ts              # Adapter Jetson Nano (stub/TODO)
```

---

## 4. DESIGN PATTERNS YANG DIGUNAKAN

### 4.1 Pola Arsitektur Utama
- **Event-Driven Pipeline Architecture** — Data mengalir melalui pipeline berurutan (Driver → Parser → Canonical → State Engine → Output) dengan event sebagai mekanisme komunikasi antar komponen.
- **Domain-Driven Modular Design** — Modul `src/` diorganisasi per domain bisnis (health, sessions, sources, streams), masing-masing memiliki api/services/store/events.

### 4.2 Design Patterns Detail

| Pattern | Implementasi | Lokasi |
|---|---|---|
| **Finite State Machine** | Device lifecycle: OFFLINE→CONNECTING→READY→ACTIVE→DEGRADED→ERROR | `device.state.engine.js` |
| **Builder Pattern** | FHIR resource builders (Patient, Device, Encounter, Observation, Bundle) | `fhir/*.builder.js` |
| **Orchestrator Pattern** | `fhir.builder.js` mengorkestrasikan semua resource builders; `output.processor.js` mengorkestrasikan validate→send→retry | `fhir.builder.js`, `output.processor.js` |
| **Canonical Model / Anti-Corruption Layer** | Format internal tunggal (`canonical.builder.js`) sebagai lingua franca antara HL7 dan FHIR | `canonical/` |
| **Observer/EventEmitter** | `DeviceStateEngine extends EventEmitter` — emits events yang didengarkan oleh `server.js` | `device.state.engine.js` |
| **Dual-Channel Broadcast** | Setiap event dipublish ke WebSocket (legacy) + MQTT (scalable) secara paralel | `event.emitter.js` |
| **Retry/Circuit Breaker** | Auto-retry queue dengan max 3x percobaan, jeda 7 detik | `retry.queue.js` |
| **Registry Pattern** | Source registry (5 perangkat pre-seeded) dan stream slot registry (4 slot per room) | `source.registry.js`, `stream-slot.registry.js` |
| **Service Layer** | Business logic dipisahkan dari controller (session.service, source.service, stream-*.service) | `src/*/services/` |
| **Transition Guard** | Matriks transisi status yang diizinkan dengan `ALLOWED_TRANSITIONS` | `device.state.rules.js` |
| **Transparency/Audit Log** | Log terstruktur JSONL + memory buffer untuk dashboard | `transmission.log.js` |

---

## 5. DATABASE SCHEMA & MODELS

### ⚠️ OTRIS TIDAK MENGGUNAKAN DATABASE

Seluruh state disimpan **in-memory** menggunakan JavaScript `Map()` dan `Array`:

| Store | File | Tipe | Struktur Data |
|---|---|---|---|
| `deviceStore` | `device.state.store.js` | `Map<deviceId, Object>` | `{ device_id, socket_id, status, reason, remote_address, timestamp, last_updated }` |
| `socketToDeviceMap` | `device.state.store.js` | `Map<socketId, Object>` | `{ socket_id, remote_address, remote_port, device_id, connected_at }` |
| `telemetry buffer` | `telemetry.buffer.js` | `Map<key, Object>` | `{ hr, spo2, rr, temp, etco2, nibp_sys, nibp_dia, ... }` (key: `sessionId_deviceId`) |
| `health.devices` | `health.store.js` | `Map<deviceId, Object>` | `{ device_id, type, status, uptime_sec, last_heartbeat, signal_loss_count }` |
| `health.streams` | `health.store.js` | `Map<slotId, Object>` | `{ slot_id, status, fps, bitrate, drop_count, device_id, last_frame_timestamp }` |
| `roomRegistry` | `stream-slot.registry.js` | `Map<roomId, Map<slotId, Object>>` | `{ room_id, session_id, slot_id, stream_id, device_id, stream_type, status, is_primary }` |
| `sessionMap` | `session.store.js` | `Map<sessionId, Object>` | `{ session_id, room_id, status, created_at, started_at, ended_at, meta }` |
| `sourceRegistry` | `source.registry.js` | `Map<sourceId, Object>` | `{ source_id, name, type, is_main, connected, metadata }` |
| `retryQueue` | `retry.queue.js` | `Array<Object>` | `{ bundle, eventId, patientId, attempts, maxRetries, status }` |
| `logBuffer` | `transmission.log.js` | `Array<Object>` (max 500) | `{ timestamp, event_id, status, details, patient, source, destination }` |
| `errorCounters` | `device.state.engine.js` | `Map<deviceId, Number>` | Hitungan error berturut-turut per device |
| `lastFhirSaveTime` | `server.js` | `Map<deviceId, Number>` | Timestamp terakhir FHIR disimpan per device |

### Source Registry (Pre-seeded)

| source_id | name | type | is_main | metadata |
|---|---|---|---|---|
| `fx3_main` | Sony FX3 — Main Camera | camera | ✅ true | `{ resolution: '4K', location: 'overhead' }` |
| `fx3_secondary` | Sony FX3 — Secondary Camera | camera | false | `{ resolution: '4K', location: 'side_angle' }` |
| `endoscope_01` | Endoscope Camera | camera | false | `{ resolution: '1080p', location: 'endoscope' }` |
| `patient_monitor` | Patient Monitor HL7 | monitor | false | `{ protocol: 'HL7', port: 9000 }` |
| `anesthesia_machine` | Anesthesia Machine | monitor | false | `{ protocol: 'HL7', port: 9000 }` |

### Stream Slots (Per Room)

4 slot video tetap: `SLOT_1`, `SLOT_2`, `SLOT_3`, `SLOT_4`

Status: `EMPTY` → `REGISTERED` → `READY` → `ACTIVE` → `DEGRADED` → `ERROR` → `DISABLED`

### Session Lifecycle

Status: `idle` → `live` → `ended` (unidirectional)

### Persistensi Disk
- `transmission_history.jsonl` — Log audit transmisi (JSONL, append-only, async)
- `staging/*.json` — Bundle FHIR backup (writeFileSync, tanpa cleanup)

---

## 6. DAFTAR SEMUA API ENDPOINTS

### 6.1 Health API

| Method | Path | Deskripsi | Request Body | Response |
|---|---|---|---|---|
| `GET` | `/api/health/overview` | Snapshot realtime seluruh device + 4 stream slot | - | `{ success, data: { timestamp, devices[], streams[] } }` |
| `POST` | `/api/health/stream/frame` | Laporan frame WebRTC (simulasi) | `{ slot_id, device_id, fps, bitrate }` | `{ success, message }` |

### 6.2 Session API

| Method | Path | Deskripsi | Request Body | Response |
|---|---|---|---|---|
| `POST` | `/api/sessions` | Buat sesi operasi baru (status: idle) | `{ room_id, meta?: { created_by, notes } }` | `{ success, data: session }` |
| `GET` | `/api/sessions/active` | Semua sesi yang sedang live | - | `{ success, data: session[] }` |
| `GET` | `/api/sessions/all` | Seluruh history sesi | - | `{ success, data: session[] }` |
| `GET` | `/api/sessions/:id` | Detail satu sesi | - | `{ success, data: session }` |
| `PATCH` | `/api/sessions/:id/status` | Update status (idle→live, live→ended) | `{ status: 'live' \| 'ended' }` | `{ success, data: session }` |

### 6.3 Source API

| Method | Path | Deskripsi | Request Body | Response |
|---|---|---|---|---|
| `GET` | `/api/sources` | List semua source + flag is_main | - | `{ success, data: source[] }` |
| `POST` | `/api/commands/switch-main-source` | Ganti main source kamera aktif | `{ sourceId, room_id? }` | `{ success, data: { previous_main, new_main, changed } }` |

### 6.4 Stream API

| Method | Path | Deskripsi | Request Body | Response |
|---|---|---|---|---|
| `GET` | `/api/streams/room/:room_id` | List stream slots untuk room | - | `{ success, data: slot[] }` |
| `POST` | `/api/streams/register` | Register stream ke slot | `{ room_id, session_id, slot_id, stream_id, device_id, stream_type }` | `{ success, data: slot }` |
| `POST` | `/api/streams/:slot_id/primary` | Set slot sebagai primary display | `{ room_id }` | `{ success, data: slot }` |
| `PATCH` | `/api/streams/:slot_id/status` | Update status stream | `{ room_id, status, reason }` | `{ success, data: slot }` |
| `DELETE` | `/api/streams/:room_id/:slot_id` | Unregister stream dari slot | - | `{ success, data: slot }` |

### 6.5 TCP Endpoints (Non-HTTP)

| Port | Protokol | Fungsi |
|---|---|---|
| `9000` | TCP Raw HL7/MLLP | Menerima data dari patient monitor/anesthesia machine |
| `1883` | MQTT TCP | Broker untuk edge devices, MQTT Explorer |
| `3000` | WebSocket | Real-time push events ke browser |

---

## 7. MIDDLEWARE PIPELINE

OTRIS **tidak menggunakan framework middleware** seperti Express. Semua routing dilakukan secara manual dalam `server.js` menggunakan `http.createServer()`:

### HTTP Request Pipeline:
```
1. CORS Headers (manual)
   - Access-Control-Allow-Origin: * (semua origin)
   - Allow-Methods: GET, POST, PATCH, DELETE, OPTIONS
   - OPTIONS → 200 (preflight)

2. URL-Based Routing (if-else chain):
   /api/streams/*  → handleStreamRoutes()
   /api/health/*   → handleHealthRoutes()
   /api/sessions/* → handleSessionRoutes()
   /api/sources/*  → handleSourceRoutes()
   /api/commands/* → handleSourceRoutes()
   default         → 404 Not Found

3. Body Parsing (per-route, manual Promise-based)
   req.on('data') → JSON.parse()

4. Response Helpers (monkey-patched per route):
   res.json() → res.end(JSON.stringify(data))
   res.status() → res.statusCode = code
```

### Data Ingestion Pipeline (TCP Port 9000):
```
1. TCP Socket Connect → engine.handleSocketConnect() → status CONNECTING
2. Raw Data In → strip MLLP chars (0x0b, 0x1c)
3. Parse HL7 → parseHL7() → { patient_id, payload }
4. Promote → engine.promoteToReady() → status READY
5. Canonical → buildCanonical() → envelope { id, time, source, context, kind, data, meta }
6. Validate → validateCanonical() → { valid, errors, warnings }
7. Gatekeeper → error? BLOCK & log : continue
8. State Update → engine.updateDeviceState() → status ACTIVE
9. FHIR Guard → engine.isSafeForFHIR() → only READY & ACTIVE
10. SPLIT:
    a. Realtime Path (setiap detik) → updateTelemetry() → emitEvent(DEVICE_TELEMETRY_UPDATED)
    b. FHIR Path (throttled 10s) → buildFHIRBundle() → mapCanonicalToFHIR() → processOutput()
11. ACK → kirim MSA|AA ke alat medis
12. Socket Close → engine.handleSocketDisconnect() → status OFFLINE
```

---

## 8. AUTHENTICATION & AUTHORIZATION

### ⚠️ TIDAK ADA MEKANISME AUTENTIKASI/OTORISASI

| Layer | Status Auth |
|---|---|
| REST API (port 3000) | ❌ Terbuka tanpa auth |
| WebSocket (port 3000) | ❌ Terbuka tanpa auth |
| TCP HL7 (port 9000) | ❌ Terbuka tanpa auth |
| MQTT (port 1883) | ❌ Tanpa ACL — semua client bisa publish/subscribe |
| SATUSEHAT API | Mode MOCK (httpbin.org), Production URL tersedia tapi belum diaktifkan |
| HTTPS/TLS | ❌ Semua komunikasi plaintext |
| CORS | `Access-Control-Allow-Origin: *` — terbuka untuk semua domain |

### Konfigurasi SATUSEHAT (satusehat.sender.js):
```javascript
SATUSEHAT_CONFIG = {
  mode: 'MOCK',  // 'MOCK' | 'PRODUCTION'
  endpoints: {
    MOCK: { url: 'https://httpbin.org/post' },
    PRODUCTION: { url: 'https://api.satusehat.kemkes.go.id/fhir/Bundle' }
  },
  timeout: 5000,
  headers: {
    'Content-Type': 'application/fhir+json',
    'Accept': 'application/fhir+json'
  }
}
```

---

## 9. SERVICE LAYER ARCHITECTURE

### Arsitektur berlapis per domain di `src/`:

```
┌─────────────────────────────────────────┐
│              server.js                   │ ← Master Orchestrator
│  (routing, lifecycle hooks, init)        │
└──────────────┬──────────────────────────┘
               │
    ┌──────────┴──────────┐
    │                     │
┌───┴───┐ ┌───────────────┴───────────────┐
│Legacy │ │     Domain Modules (src/)      │
│Modules│ │ ┌──────┐ ┌────────┐ ┌───────┐ │
│drivers│ │ │health│ │sessions│ │sources│ │
│parsers│ │ │      │ │        │ │       │ │
│state  │ │ │ api/ │ │  api/  │ │  api/ │ │
│fhir   │ │ │engine│ │service │ │service│ │
│output │ │ │store │ │ store  │ │regist │ │
│mqtt   │ │ │events│ │ events │ │events │ │
│realtime│ │ └──────┘ └────────┘ └───────┘ │
│logs   │ │ ┌───────┐                      │
└───────┘ │ │streams│                      │
          │ │  api/ │                      │
          │ │service│                      │
          │ │regist │                      │
          │ │events │                      │
          │ └───────┘                      │
          └────────────────────────────────┘
```

Setiap domain module mengikuti pola:
- **api/** — Routes (URL pattern matching) + Controller (request handler)
- **services/** — Business logic, orchestration, guards
- **store/** atau **registry/** — In-memory data storage (Map)
- **events/** — Event publisher (emit ke WebSocket + MQTT via `eventSystem`)

---

## 10. ERROR HANDLING PATTERNS

### 10.1 Validasi Berlapis (Dual Validation)

**Layer 1 — Canonical Validator** (`canonical.validator.js`):
- **ERROR (blocking)**: `time` kosong, `source.id` kosong, `kind` kosong → Data dibuang
- **WARNING (non-blocking)**: `data` kosong, `patient` UNKNOWN, HR outlier (>220), SpO2 outlier (<50) → Data tetap diteruskan

**Layer 2 — FHIR Validator** (`fhir.validator.js`):
- **ERROR**: `id/time/source.id/source.type/context.session/context.patient/kind/data` kosong → Bundle tidak dibuat
- **WARNING**: field null/undefined, HR di luar 20-300, SpO2 <40, room kosong

**Layer 3 — Output Validator** (`output.validator.js`):
- **ERROR**: Bundle null, resourceType bukan 'Bundle', entry kosong, tidak ada Patient/Encounter
- **WARNING**: tidak ada Observation, tidak ada Device

### 10.2 Error Counter & Auto-Recovery

- `DeviceStateEngine.recordValidationError()` — Hitung error berturut-turut per device
- Setelah **3x error berturut-turut** → device masuk status `ERROR`
- Error counter **di-reset** ketika data valid masuk kembali
- Device di status `ERROR` bisa recovery via `forced_reconnect` → `CONNECTING`

### 10.3 Retry Queue

- Bundle gagal dikirim → masuk `retryQueue` array
- Auto-retry setiap **15 detik** (processor interval)
- Jeda antar retry: **7 detik** per item
- Maksimal **3 percobaan**, setelah itu data dibuang dari memori
- Status tracking: `QUEUED` → `RETRY` → `SENT` atau `FAILED`

### 10.4 Error Handling Umum (try-catch)

Semua controller menggunakan try-catch dengan respons JSON konsisten:
```javascript
try { ... } catch (error) {
  res.status(400|404|500).json({ success: false, error: error.message });
}
```

### 10.5 MQTT Error Isolation

MQTT publish errors di-catch secara silent agar tidak mengganggu pipeline utama:
```javascript
try { this.mqttPublisher.publishTelemetry(...); }
catch (err) { console.error(`⚠️ [MQTT Publisher] Error: ${err.message}`); }
```

---

## 11. CONFIGURATION MANAGEMENT

### Konfigurasi Tersebar (Hardcoded)

Tidak ada file `.env` atau konfigurasi terpusat. Semua parameter dikonfigurasi langsung di source code:

| Parameter | Lokasi | Nilai | Dampak |
|---|---|---|---|
| `FHIR_SAVE_INTERVAL_MS` | `server.js:31` | 10000ms | Throttle FHIR pipeline (1x per 10 detik per device) |
| `MAX_RETRIES` | `retry.queue.js:13` | 3 | Maks percobaan retry |
| `RETRY_DELAY_MS` | `retry.queue.js:14` | 7000ms | Jeda antar retry |
| `ERROR_THRESHOLD` | `device.state.rules.js:40` | 3 | 3x validation error → status ERROR |
| `DEGRADED_MS` | `device.state.rules.js:33` | 5000 | 5 detik tanpa data → DEGRADED |
| `OFFLINE_MS` | `device.state.rules.js:34` | 15000 | 15 detik tanpa data → OFFLINE |
| `WATCHDOG_INTERVAL` | `device.state.rules.js:35` | 1000 | Cek timeout device setiap 1 detik |
| `CONNECTING_TIMEOUT_MS` | `device.state.rules.js:36` | 30000 | 30 detik stuck CONNECTING → OFFLINE |
| `SATUSEHAT mode` | `satusehat.sender.js:9` | 'MOCK' | Mode testing (httpbin.org) |
| `SATUSEHAT timeout` | `satusehat.sender.js:23` | 5000ms | Timeout HTTP request |
| `STREAM_DEGRADED_MS` | `stream-health.evaluator.js:5` | 3000 | 3 detik tanpa frame → DEGRADED |
| `STREAM_LOST_MS` | `stream-health.evaluator.js:6` | 10000 | 10 detik tanpa frame → LOST |
| `HEALTH_WATCHDOG_INTERVAL` | `unified-health.watchdog.js:12` | 2000 | Evaluasi stream health setiap 2 detik |
| `MAX_BUFFER_SIZE` | `transmission.log.js:19` | 500 | Maks log entry di memori |
| `Retry Processor Interval` | `output.processor.js:132` | 15000 | Cek retry queue setiap 15 detik |
| `MQTT Heartbeat Interval` | `mqtt.broker.js:77` | 5000 | Heartbeat publish setiap 5 detik |
| `Room ID` | `server.js:87` | 'OR-01' | ⚠️ Hardcoded untuk satu ruang |
| `USE_MOCK_CLINICAL` | `clinical.simulator.js:70` | env variable | Toggle simulator klinis |

### Docker Configuration (Dockerfile)
- Multi-stage build: `node:20-alpine`
- Expose: 3000, 9000, 1883
- Healthcheck: `curl -f http://localhost:3000/api/health || exit 1` (setiap 30 detik)
- Entry point: `node server/server.js`

---

## 12. EXTERNAL SERVICE INTEGRATIONS

### 12.1 SATUSEHAT API (Kementerian Kesehatan)
- **URL Production**: `https://api.satusehat.kemkes.go.id/fhir/Bundle`
- **URL Mock**: `https://httpbin.org/post`
- **Mode Saat Ini**: MOCK
- **Metode**: HTTP POST
- **Content-Type**: `application/fhir+json`
- **Timeout**: 5000ms
- **Payload**: FHIR Bundle (collection) berisi Patient, Encounter, Device, Procedure, Observation

### 12.2 WebSocket (ws)
- Port 3000 (shared dengan HTTP)
- Broadcast ke semua client yang terhubung
- Events: 21+ tipe event (device status, telemetry, FHIR pipeline, session, source, stream)
- Auto-reconnect di frontend (setiap 3 detik)

### 12.3 MQTT Broker (Aedes)
- Embedded broker di proses Node.js (tidak perlu Mosquitto terpisah)
- Port 1883 TCP (fallback: 1884)
- Topic Schema: `otris/{room_id}/{device_id}/{data_type}`
- 8 kategori topic: telemetry, state, alarms, fhir, transmission, heartbeat, roomAll, deviceAll
- QoS: 0 (fire-and-forget)
- System heartbeat: publish `otris/system/heartbeat` setiap 5 detik

### 12.4 HL7 TCP (Medical Device Integration)
- Port 9000 Raw TCP
- Protokol MLLP (Minimal Lower Layer Protocol) — strip `0x0b` dan `0x1c`
- ACK response: `MSH|^~\\&|OTRIS||DEVICE||||ACK|||2.3\rMSA|AA|1\r`
- Mendukung multiple concurrent device connections
- Parsing segmen: MSH (header), PID (patient ID), OBX (observation values)

### 12.5 Hardware Integration (Jetson Nano)
- TypeScript adapter stub: `jetsonAdapter.ts` — `JetsonAdapter` class dengan `connect()` (belum implementasi)
- Direncanakan menghubungkan ke WebRTC atau MQTT untuk streaming video
- Rule: UI code tidak boleh import langsung dari hardware adapter

---

## 13. EVENT SYSTEM (21+ Event Types)

| Kategori | Event Type | Deskripsi |
|---|---|---|
| Device | `DEVICE_REGISTERED` | Device terdaftar |
| Device | `DEVICE_CONNECTED` | Device terhubung |
| Device | `DEVICE_CONNECTING` | TCP socket terbuka |
| Device | `DEVICE_READY` | HL7 header tervalidasi |
| Device | `DEVICE_DISCONNECTED` | Koneksi terputus |
| Device | `DEVICE_STATUS_UPDATED` | Perubahan status FSM |
| Device | `DEVICE_TELEMETRY_UPDATED` | Data vital sign masuk |
| Device | `DEVICE_DEGRADED` | Timeout warning 5s |
| Device | `DEVICE_ERROR` | 3x validation error |
| FHIR | `FHIR_BUNDLE_CREATED` | Bundle berhasil dibangun |
| FHIR | `FHIR_BUNDLE_FAILED` | Bundle gagal |
| Transmission | `TRANSMISSION_STATUS_UPDATED` | Hasil kirim ke SATUSEHAT |
| Command | `COMMAND_RECEIVED` | Command diterima |
| Command | `COMMAND_VALIDATED` | Command valid |
| Command | `COMMAND_REJECTED` | Command ditolak |
| Command | `COMMAND_EXECUTED` | Command dieksekusi |
| Command | `COMMAND_FAILED` | Command gagal |
| Session | `SESSION_CREATED` | Sesi baru dibuat (idle) |
| Session | `SESSION_STARTED` | Sesi dimulai (live) |
| Session | `SESSION_ENDED` | Sesi selesai |
| Source | `SOURCE_CHANGED` | Main source berganti |
| Source | `ACTIVE_MENTOR_CHANGED` | Mentor aktif berubah |
| Stream | `STREAM_REGISTERED` | Stream terdaftar ke slot |
| Stream | `STREAM_PRIMARY_CHANGED` | Primary stream berganti |
| Stream | `STREAM_SIGNAL_LOST` | Signal stream hilang |
| Stream | `STREAM_STATUS_UPDATED` | Status stream berubah |

### MQTT Topic Mapping

| Topic Pattern | Data |
|---|---|
| `otris/{room}/{device}/telemetry` | Vital signs real-time |
| `otris/{room}/{device}/state` | Status FSM device |
| `otris/{room}/system/alarms` | Alarm kritis |
| `otris/{room}/pipeline/fhir` | Status FHIR pipeline |
| `otris/{room}/pipeline/transmission` | Status transmisi SATUSEHAT |
| `otris/system/heartbeat` | Server alive signal (5s) |

---

## 14. DEVICE STATE MACHINE (FSM)

```
                    ┌──────────────┐
          ┌────────→│  CONNECTING  │←──────────────────────┐
          │         └──────┬───────┘                       │
          │                │ promoteToReady()               │
          │                ↓                               │
          │         ┌──────────────┐                       │
          │    ┌───→│    READY     │                       │
          │    │    └──────┬───────┘                       │
          │    │           │ updateDeviceState()            │
          │    │           ↓                               │
          │    │    ┌──────────────┐                       │
          │    │    │    ACTIVE    │←──┐                    │
          │    │    └──────┬───────┘   │ recovery           │
          │    │           │ 5s timeout│                    │
          │    │           ↓           │                    │
          │    │    ┌──────────────┐   │                    │
          │    │    │   DEGRADED   │───┘                    │
          │    │    └──────┬───────┘                       │
          │    │           │ 15s timeout                    │
          │    │           ↓                               │
          │    │    ┌──────────────┐        ┌──────────────┐│
          │    │    │   OFFLINE    │        │    ERROR     ││
          │    │    └──────────────┘        │ (3x val fail)││
          │    │                            └──────────────┘│
          │    └──── data_resumed ──────────────────────────┘
          └──── socket_disconnect / 30s CONNECTING timeout ─┘
```

**Transition Guard Matrix** (`ALLOWED_TRANSITIONS`):
```
null         → [CONNECTING]
OFFLINE      → [CONNECTING]
CONNECTING   → [READY, OFFLINE, ERROR]
READY        → [ACTIVE, DEGRADED, OFFLINE, ERROR]
ACTIVE       → [DEGRADED, ERROR, OFFLINE]
DEGRADED     → [ACTIVE, OFFLINE, ERROR]
ERROR        → [CONNECTING, OFFLINE]
```

---

## 15. FHIR RESOURCE MODEL

Setiap 10 detik, data canonical ditransformasi ke FHIR Bundle berisi:

| Resource | Builder | FHIR Fields |
|---|---|---|
| **Patient** | `patient.builder.js` | `resourceType, id, identifier[system=https://otris.id/patient]` |
| **Encounter** | `encounter.builder.js` | `resourceType, id, status=in-progress, subject → Patient, identifier` |
| **Device** | `device.builder.js` | `resourceType, id, status=active, type.text, identifier` |
| **Procedure** | `procedure.builder.js` | `resourceType, status, subject → Patient, encounter → Encounter, code, performedPeriod` (null jika kind ≠ 'procedure') |
| **Observation** (N buah) | `observation.builder.js` | `resourceType, status=final, code.coding[LOINC], subject → Patient, effectiveDateTime, valueQuantity` |

### LOINC Code Mapping

| Parameter | LOINC Code | Display | Unit |
|---|---|---|---|
| `hr` | 8867-4 | Heart Rate | bpm |
| `spo2` | 2708-6 | Oxygen Saturation | % |
| `rr` | 9279-1 | Respiratory Rate | breaths/min |
| `etco2` | 19889-5 | End Tidal CO2 | mmHg |
| `fio2` | 3150-0 | Oxygen Fraction | % |
| `mac` | 60810-8 | MAC | % |

### MDC (IEEE 11073) Dictionary

Mendukung 18 mapping termasuk vital signs scalar (HR, SpO2, RR, Temp, NIBP, EtCO2) dan waveform (ECG, SpO2 plethysmograph, IBP, capnography) plus fallback untuk nama sederhana dari alat lama.

---

## 16. KEAMANAN & KERENTANAN

| # | Kerentanan | Severity |
|---|---|---|
| 1 | Tidak ada autentikasi di semua layer | 🔴 CRITICAL |
| 2 | Tidak ada HTTPS/TLS | 🔴 CRITICAL |
| 3 | CORS wildcard `*` | 🟡 MEDIUM |
| 4 | Tidak ada rate limiting | 🟡 MEDIUM |
| 5 | Tidak ada input sanitization HL7 | 🟡 MEDIUM |
| 6 | MQTT tanpa ACL | 🟡 MEDIUM |
| 7 | Source registry hardcoded | 🟠 LOW |
| 8 | Tidak ada audit trail akses | 🟠 LOW |

---

## 17. FILE LEGACY / TIDAK AKTIF

| File | Status | Pengganti |
|---|---|---|
| `output/fhir.api.client.js` | ⚪ LEGACY | `satusehat.sender.js` |
| `realtime/broadcaster.js` | ⚪ LEGACY | `event.emitter.js` |
| `realtime/telemetry.simulator.js` | ⚪ LEGACY | `clinical.simulator.js` |

---

## 18. RINGKASAN

OTRIS adalah sistem pipeline data real-time yang **sepenuhnya fungsional end-to-end** untuk integrasi ruang operasi ke ekosistem kesehatan nasional Indonesia. Sistem ini dibangun dengan arsitektur event-driven modular di atas Node.js, menggunakan penyimpanan in-memory tanpa database, dan mendukung dual-channel broadcast (WebSocket + MQTT). Total **~55 file source code aktif** dengan 4 domain module (health, sessions, sources, streams) dan pipeline HL7→Canonical→FHIR→SATUSEHAT yang mature.

Kelemahan utama: zero security, state volatile, single-room hardcode, dan staging files tanpa cleanup. Semua dikategorikan sebagai prioritas perbaikan sebelum production deployment.
