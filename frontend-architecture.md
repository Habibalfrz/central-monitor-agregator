# 📋 LAPORAN ANALISIS MENDALAM FRONTEND OTRIS
**Operating Theater Real-time Integration System**
*Tanggal Analisis: 10 Juli 2026 — Versi Codebase: v0.0.0*

---

## 1. TECH STACK & DEPENDENCIES LENGKAP

### Framework & Runtime
| Teknologi | Versi | Peran |
|---|---|---|
| React | ^19.2.7 | UI Library utama (latest, dengan StrictMode) |
| React DOM | ^19.2.7 | DOM Renderer |
| TypeScript | ~6.0.2 | Bahasa & type checker |
| Vite | ^8.1.1 | Build tool & dev server |
| Node.js | ES2023 target | Runtime untuk tooling |

### Dependencies Produksi (4 paket)
| Paket | Versi | Fungsi |
|---|---|---|
| `axios` | ^1.18.1 | HTTP client REST API ke backend OTRIS |
| `lucide-react` | ^1.23.0 | Icon library (SVG React components) |
| `react` | ^19.2.7 | Core UI framework |
| `zustand` | ^5.0.14 | State management global (6 stores) |

### DevDependencies (10 paket)
| Paket | Versi | Fungsi |
|---|---|---|
| `@tailwindcss/vite` | ^4.3.2 | Plugin Vite untuk Tailwind CSS v4 |
| `tailwindcss` | ^4.3.2 | Utility-first CSS framework |
| `@vitejs/plugin-react` | ^6.0.3 | Plugin React untuk Vite (menggunakan Oxc) |
| `@types/node` | ^24.13.2 | TypeScript types untuk Node.js |
| `@types/react` | ^19.2.17 | TypeScript types untuk React |
| `@types/react-dom` | ^19.2.3 | TypeScript types untuk React DOM |
| `eslint` | ^10.6.0 | Linter JavaScript/TypeScript |
| `eslint-plugin-react-hooks` | ^7.1.1 | Lint rules untuk React Hooks |
| `eslint-plugin-react-refresh` | ^0.5.3 | Lint rules untuk React Refresh |
| `typescript-eslint` | ^8.62.0 | ESLint parser TypeScript |

---

## 2. DIRECTORY TREE LENGKAP

```
frontend/
├── .env                              # Environment variables (3 variabel)
├── .gitignore                        # Git ignore rules
├── README.md                         # Dokumentasi template Vite+React
├── otris_frontend_architecture.md    # Spesifikasi arsitektur detail (200 baris)
├── index.html                        # Entry point HTML (SPA)
├── package.json                      # Dependencies & scripts
├── package-lock.json                 # Lock file (118KB)
├── vite.config.ts                    # Konfigurasi Vite
├── tsconfig.json                     # Root TypeScript config (project references)
├── tsconfig.app.json                 # TypeScript config untuk source code
├── tsconfig.node.json                # TypeScript config untuk Vite config
├── eslint.config.js                  # ESLint flat config
├── public/
│   ├── favicon.svg                   # Ikon favicon Vite (9.5KB SVG)
│   └── icons.svg                     # Sprite ikon tambahan (5KB)
├── dist/                             # Build output
│   ├── index.html                    # HTML tercompile
│   ├── favicon.svg                   # Copy dari public
│   ├── icons.svg                     # Copy dari public
│   └── assets/
│       ├── index-CIHtJ-S9.js        # Bundle JS (353KB)
│       └── index-DRFAAzv-.css        # Bundle CSS (52KB)
└── src/
    ├── main.tsx                      # Entry point React (StrictMode)
    ├── App.tsx                       # Root component & router sederhana
    ├── App.css                       # CSS legacy (template Vite)
    ├── index.css                     # Global CSS + Tailwind + Design Tokens
    ├── assets/
    │   ├── hero.png                  # Gambar hero (unused/template)
    │   ├── react.svg                 # Logo React (template)
    │   └── vite.svg                  # Logo Vite (template)
    ├── shared/                       # ═══ LAYER PONDASI GLOBAL ═══
    │   ├── components/
    │   │   └── MicroToast.tsx        # Komponen toast notifikasi global
    │   ├── config/
    │   │   └── integrationMode.ts    # Switch MOCK/REAL integration mode
    │   ├── contracts/
    │   │   ├── event.contract.ts     # Kontrak event WebSocket (10 event types)
    │   │   └── ui-command.contract.ts # Kontrak command bus antar-tab (8 commands)
    │   ├── hooks/
    │   │   └── useOtrisSocket.ts     # WebSocket client + auto-reconnect + heartbeat
    │   ├── lib/
    │   │   └── api.ts                # Axios REST client (Session, Source, Command API)
    │   ├── stores/
    │   │   ├── sessionStore.ts       # State sesi operasi (318 baris)
    │   │   ├── interactionStore.ts   # State interaksi UI & Command Bus (232 baris)
    │   │   ├── sourceStore.ts        # Registry sumber video/kamera (261 baris)
    │   │   ├── sovereigntyStore.ts   # State kedaulatan medis (225 baris)
    │   │   ├── clinicalStore.ts      # State telemetri klinis real-time (29 baris)
    │   │   └── mentorStore.ts        # State mentor/spesialis (66 baris)
    │   └── types/
    │       ├── otris.types.ts        # Unified type definitions (107 baris)
    │       └── hardware.types.ts     # Hardware device types (66 baris)
    ├── ifp/                          # ═══ DOMAIN: IFP MASTER CLINICAL WALL ═══
    │   ├── IFPPage.tsx               # Entry layout 5-zona (109 baris)
    │   ├── IFPHeader.tsx             # Strip info pasien & timer (111 baris)
    │   ├── IFPMainCanvas.tsx         # Area video utama 3 mode (332 baris)
    │   ├── IFPOverlayRoot.tsx        # Container overlay transparan (23 baris)
    │   ├── clinical/
    │   │   └── ClinicalStripPlaceholder.tsx  # Strip vital signs bawah (175 baris)
    │   ├── dock/
    │   │   └── IFPSpecialistDock.tsx  # Dock spesialis bedah (68 baris)
    │   ├── overlays/
    │   │   ├── MentorOverlay.tsx     # Video mentor draggable (83 baris)
    │   │   ├── SnapshotDrawer.tsx    # Drawer galeri snapshot (86 baris)
    │   │   ├── SnapshotTray.tsx      # Tray preview snapshot auto-hide (103 baris)
    │   │   └── SoftPointerPulse.tsx  # Efek pointer laser pulsing (75 baris)
    │   └── panels/
    │       ├── VitalsSummaryPanel.tsx          # Panel vital signs kanan (89 baris)
    │       ├── AnesthesiaSummaryPanel.tsx      # Panel anestesi kanan (74 baris)
    │       ├── ActiveMentorSummaryPanel.tsx    # Panel info mentor kanan (62 baris)
    │       ├── DeviceSummaryPanel.tsx          # Panel status device kanan (72 baris)
    │       ├── MultiSourcePreviewStrip.tsx     # Strip preview multi-kamera (88 baris)
    │       ├── RightSidePanelContainer.tsx     # Orkestrator panel detail sliding (75 baris)
    │       └── details/
    │           ├── MonitorDetailPanel.tsx      # Detail vital signs besar (118 baris)
    │           └── AnesthesiaDetailPanel.tsx   # Detail anestesi lengkap (113 baris)
    ├── sovereignty/                  # ═══ DOMAIN: KEDAULATAN MEDIS ═══
    │   └── IFPSovereigntyBadgeBar.tsx # Bar badge sovereignty IFP (103 baris)
    ├── tablet/                       # ═══ DOMAIN: REMOTE OPERATOR TABLET ═══
    │   ├── TabletPage.tsx            # Root page tablet, 6-tab nav (111 baris)
    │   ├── TabletShell.tsx           # Shell layout wrapper (24 baris)
    │   ├── TabletHeader.tsx          # Header tablet + debug panel (187 baris)
    │   ├── components/
    │   │   ├── MentorCard.tsx        # Kartu mentor reusable (66 baris)
    │   │   ├── PointerTriggerPad.tsx # Pad pointer sentuh (92 baris)
    │   │   ├── SessionBadge.tsx      # Badge status sesi (25 baris)
    │   │   ├── SourceCard.tsx        # Kartu source reusable (74 baris)
    │   │   └── TabletSovereigntyBadgeBar.tsx # Bar sovereignty tablet (62 baris)
    │   ├── screens/
    │   │   ├── ActionGridScreen.tsx      # Grid navigasi + aksi cepat (227 baris)
    │   │   ├── MentorControlScreen.tsx   # Manajemen mentor (55 baris)
    │   │   ├── SessionControlScreen.tsx  # Kontrol sesi operasi (138 baris)
    │   │   ├── SourceControlScreen.tsx   # Kontrol sumber video (60 baris)
    │   │   └── SovereigntyPanel.tsx      # Panel kedaulatan + timeline (136 baris)
    │   └── tabs/
    │       ├── SessionTab.tsx          # Tab sesi (Start/Pause/End) (127 baris)
    │       ├── SourcesTab.tsx          # Tab pin video ke IFP (83 baris)
    │       ├── ClinicalPanelsTab.tsx   # Tab pemanggil panel klinis (64 baris)
    │       ├── CameraControlTab.tsx    # Tab switch display mode (61 baris)
    │       ├── OrControlTab.tsx        # Tab lingkungan OR (106 baris)
    │       └── QuickActionsTab.tsx     # Tab aksi cepat (99 baris)
    └── integration/                  # ═══ LAYER INTEGRASI HARDWARE EDGE ═══
        ├── README.md                 # Aturan integrasi hardware
        ├── README_JETSON_INTEGRATION.md # Spesifikasi Jetson Nano (110 baris)
        ├── useClinicalSource.ts      # Adapter hook Mock-to-Real (56 baris)
        └── adapters/
            └── jetsonAdapter.ts      # Stub adapter Jetson (13 baris)
```

**Total: 63 file, ~5.100+ baris kode sumber TypeScript/TSX/CSS**

---

## 3. ARSITEKTUR KOMPONEN & HIERARKI

### 3.1 Pendekatan Arsitektur
Proyek ini menggunakan **Domain-Driven Layered Architecture** dengan pemisahan tegas antar domain:

```mermaid
graph TD
    A["main.tsx"] --> B["App.tsx (Router)"]
    B -->|"/ifp"| C["IFPPage.tsx"]
    B -->|"/tablet"| D["TabletPage.tsx"]
    B -->|"/"| E["Home Landing"]
    
    C --> F["shared/ (Stores, Hooks, Types)"]
    D --> F
    
    C --> G["ifp/ Domain"]
    D --> H["tablet/ Domain"]
    C --> I["sovereignty/ Domain"]
    G --> J["integration/ Layer"]
```

### 3.2 Hierarki Komponen IFP (Master Clinical Wall)

```
IFPPage (Root - 5 Zona Grid)
├── IFPHeader (Zona 1: Patient Info + Timer + Status)
├── [Grid Tengah]
│   ├── [Konten Kiri]
│   │   ├── IFPMainCanvas (Zona 2: Video Feed)
│   │   │   ├── FloatingConsultLayout (Default)
│   │   │   │   ├── FeedBackground
│   │   │   │   ├── SourceInfo
│   │   │   │   ├── SessionPill
│   │   │   │   └── Watermark
│   │   │   ├── SplitConsultLayout (60:40 split)
│   │   │   ├── SpecialistFocusLayout (fullscreen mentor)
│   │   │   └── AudioPriorityFallback (degraded mode)
│   │   ├── IFPOverlayRoot (Floating Elements)
│   │   │   ├── MentorOverlay (Draggable Video Window)
│   │   │   ├── SoftPointerPulse (Laser Pointer Effect)
│   │   │   └── SnapshotTray (Auto-hide Notification)
│   │   └── MultiSourcePreviewStrip (Zona 4: Camera Thumbnails)
│   ├── [Panel Kanan - Zona 3]
│   │   ├── VitalsSummaryPanel (HR, SpO2, NIBP, RR)
│   │   ├── AnesthesiaSummaryPanel (EtCO2, Agent, MAC)
│   │   ├── ActiveMentorSummaryPanel (Specialist Info)
│   │   └── DeviceSummaryPanel (Pipeline Health)
│   └── RightSidePanelContainer (Detail Panel Sliding)
│       ├── MonitorDetailPanel (Vital Signs Besar)
│       ├── AnesthesiaDetailPanel (Gas Agent Detail)
│       ├── Equipment Placeholder
│       └── Source Capabilities Placeholder
├── [Zona 5: Lower Band]
│   ├── ClinicalStripPlaceholder (Live Vitals Strip)
│   ├── IFPSovereigntyBadgeBar (Network/Power/Queue)
│   └── IFPSpecialistDock (Specialist Row)
├── SnapshotDrawer (Fixed Bottom Drawer)
└── MicroToast (Global Toast Notification)
```

### 3.3 Hierarki Komponen Tablet (Remote Operator)

```
TabletPage (Root - 6-Tab Bottom Nav)
├── TabletHeader (Sticky Header + Debug Panel)
│   └── SessionBadge
├── TabletSovereigntyBadgeBar (Status Alert)
├── [Tab Content Area]
│   ├── SessionTab (Start/Pause/End Controls)
│   ├── SourcesTab (Pin Camera ke IFP)
│   ├── ClinicalPanelsTab (Remote Panel Caller → IFP)
│   ├── CameraControlTab (Switch Display Mode IFP)
│   ├── OrControlTab (Lights/Temp/HEPA Controls)
│   └── QuickActionsTab (Snapshot, Pointer, Drawer, Call)
├── [Bottom Navigation Bar - 6 Tabs]
└── MicroToast
```

---

## 4. STATE MANAGEMENT (ZUSTAND)

Proyek menggunakan **Zustand v5** dengan 6 store independen, tanpa provider wrapping.

### 4.1 Peta Store

| Store | File | State Keys | Baris | Deskripsi |
|---|---|---|---|---|
| `useSessionStore` | `sessionStore.ts` | 12 state + 10 actions | 318 | Lifecycle sesi operasi, data pasien, timer |
| `useInteractionStore` | `interactionStore.ts` | 7 state + 11 actions | 232 | Display mode, snapshots, pointer, command bus |
| `useSourceStore` | `sourceStore.ts` | 5 state + 6 actions | 261 | Registry kamera/sumber video |
| `useSovereigntyStore` | `sovereigntyStore.ts` | 10 state + 9 actions | 225 | Mode kedaulatan jaringan/daya, FHIR queue |
| `useClinicalStore` | `clinicalStore.ts` | 3 state + 2 actions | 29 | Real-time vital signs telemetry |
| `useMentorStore` | `mentorStore.ts` | 2 state + 3 actions | 66 | Daftar & mentor aktif |

### 4.2 Mekanisme Sinkronisasi Antar-Tab (BroadcastChannel)

Proyek menggunakan **3 BroadcastChannel** untuk sinkronisasi state tanpa round-trip backend:

| Channel | Nama | Digunakan Oleh | Pesan |
|---|---|---|---|
| Session Bus | `otris_session_bus` | `sessionStore` | Sinkronisasi seluruh state sesi (serialized non-function keys) |
| Mock Events | `otris_mock_events` | `interactionStore`, `sourceStore`, `sovereigntyStore` | `SET_DISPLAY_MODE`, `ADD_SNAPSHOT`, `TRIGGER_POINTER`, `SWITCH_MAIN_SOURCE`, `SET_NETWORK_MODE`, `SET_POWER_MODE`, `SIMULATE_DATA_DROP`, `SYNC_DECREMENT` |
| Command Bus | `otris_command_bus` | `interactionStore` | UICommandEnvelope: `OPEN_MONITOR_PANEL`, `OPEN_ANESTHESIA_PANEL`, `TAKE_SNAPSHOT`, `TRIGGER_POINTER_PULSE`, dll. |

### 4.3 Pola Data Flow

```
Backend OTRIS (WS:3000)
        │ WebSocket Events
        ▼
useOtrisSocket (dispatch by event_type)
        │
        ├──► sessionStore.handleSessionEvent()
        ├──► sourceStore.handleSourceEvent()
        ├──► clinicalStore.updateVitals()
        ├──► interactionStore.handleSnapshotEvent()
        ├──► interactionStore.handlePointerEvent()
        └──► sovereigntyStore.setLatency()

Tablet (Tab Browser)
        │ dispatchCommand() → BroadcastChannel
        ▼
IFP (Tab Browser)
        │ commandChannel.onmessage → setState()
        ▼
UI re-render
```

---

## 5. ROUTING STRUCTURE

Proyek TIDAK menggunakan router library (React Router, dll). Routing dilakukan secara manual di `App.tsx` dengan membaca `window.location.pathname`:

| Path | Komponen | Deskripsi |
|---|---|---|
| `/` | Home Landing Page | Selector dua tampilan (IFP / Tablet) dengan link `<a>` |
| `/ifp` | `IFPPage` | Master Clinical Wall — layar monitor ruang operasi |
| `/tablet` | `TabletPage` | Remote Operator Tablet — panel kontrol iPad |

**Navigasi Internal Tablet:** Menggunakan `useState<TabletTab>` untuk switching 6 tab: `session`, `sources`, `clinical`, `camera`, `or`, `quick`.

**Navigasi Internal IFP:** Tidak ada navigasi internal — semua zona ditampilkan serentak dalam grid layout.

---

## 6. API INTEGRATION

### 6.1 REST API Client (`api.ts`)

**Base URL:** `import.meta.env.VITE_API_URL` → default `http://localhost:3000`
**Timeout:** 8000ms
**Content-Type:** `application/json`
**Library:** Axios

| Modul | Method | Endpoint | Payload |
|---|---|---|---|
| `sessionApi.create` | POST | `/api/sessions` | `{ room_id, meta }` |
| `sessionApi.getActive` | GET | `/api/sessions/active` | — |
| `sessionApi.getAll` | GET | `/api/sessions/all` | — |
| `sessionApi.getById` | GET | `/api/sessions/:id` | — |
| `sessionApi.setStatus` | PATCH | `/api/sessions/:id/status` | `{ status: 'idle'\|'live'\|'ended' }` |
| `sourceApi.list` | GET | `/api/sources` | — |
| `sourceApi.switchMain` | POST | `/api/commands/switch-main-source` | `{ sourceId, room_id }` |
| `commandApi.switchMainSource` | POST | `/api/commands/switch-main-source` | `{ source_id, room_id }` |
| `commandApi.setActiveMentor` | — | Mock (Promise.resolve) | — |
| `commandApi.captureSnapshot` | — | Mock (Promise.resolve) | — |

**Catatan:** `setActiveMentor` dan `captureSnapshot` masih berupa mock Promise — belum ada endpoint backend.

### 6.2 WebSocket Client (`useOtrisSocket.ts`)

**URL:** `VITE_WS_URL` → default `ws://localhost:3000`, jika `INTEGRATION_MODE === 'REAL'` → `ws://jetson-gateway.local:8080`
**Auto-reconnect:** Ya, delay 3 detik, maks 10 percobaan
**Heartbeat:** Ping setiap 5 detik (mengirim `{ type: 'PING', timestamp }`)
**Latency Tracking:** Dari PONG response `Date.now() - sendTime`

**Event Types yang Di-handle:**

| Event Type | Handler | Store Target |
|---|---|---|
| `SESSION_CREATED` | `handleSessionEvent` | sessionStore |
| `SESSION_STARTED` | `handleSessionEvent` | sessionStore |
| `SESSION_ENDED` | `handleSessionEvent` | sessionStore |
| `SESSION_STATUS_CHANGED` | `handleSessionEvent` | sessionStore |
| `SOURCE_CHANGED` | `handleSourceEvent` | sourceStore |
| `DEVICE_TELEMETRY_UPDATED` | `updateVitals` (if target.id === 'patient_monitor') | clinicalStore |
| `SNAPSHOT_CREATED` | `handleSnapshotEvent` | interactionStore |
| `POINTER_PULSE_CREATED` | `handlePointerEvent` | interactionStore |

### 6.3 Error Handling & Fallback

- **Offline Resilience:** Semua store menerapkan **fallback ke mock data** ketika API gagal. Contoh: `sourceStore.fetchSources()` akan fallback ke `INITIAL_MOCK_SOURCES` jika API offline.
- **Optimistic Updates:** `sourceStore.setMainSource()` melakukan optimistic update state lokal meskipun API gagal, lalu broadcast via `BroadcastChannel`.
- **Error State:** `sessionStore` dan `sourceStore` memiliki property `error: string | null` dan `isLoading: boolean` untuk menampilkan feedback ke UI.
- **snake_case → camelCase Mapping:** Fungsi `mapApiToSession()` dan `mapApiToSource()` menerjemahkan response API (snake_case) ke model frontend (camelCase), sambil mempertahankan fallback properties.

---

## 7. TYPESCRIPT CONFIGURATION & TYPE SYSTEM

### 7.1 Konfigurasi TypeScript

**Strategi:** Project References — `tsconfig.json` mereferensikan `tsconfig.app.json` dan `tsconfig.node.json`.

**tsconfig.app.json (Source code):**
- Target: ES2023
- Module: ESNext dengan Bundler mode resolution
- JSX: react-jsx (automatic runtime)
- Strict checks: `noUnusedLocals`, `noUnusedParameters`, `noFallthroughCasesInSwitch`, `erasableSyntaxOnly`
- `verbatimModuleSyntax`: true
- DOM library included

**tsconfig.node.json (Vite config):**
- Target: ES2023
- Module: NodeNext
- Hanya include `vite.config.ts`

### 7.2 Type Definitions

**File utama:** `otris.types.ts` — re-exports dari hardware.types.ts

**Tipe-tipe kunci:**

| Type | Definisi |
|---|---|
| `SessionStatus` | `'idle' \| 'live' \| 'ended'` |
| `Session` | Interface dengan `sessionId`, `roomId`, `status`, `meta`, + fallback `session_id`, `room_id` |
| `SourceType` | `'camera_primary' \| 'camera_secondary' \| 'patient_monitor' \| 'anesthesia' \| 'camera' \| 'monitor'` |
| `Source` | Interface dengan `id`, `label`, `type`, `isMain`, `status`, `expected`, `detected` + fallbacks |
| `Mentor` | Interface dengan `mentor_id`, `name`, `role`, `institution`, `is_active`, `stream_url` |
| `VitalSign` | `{ value: number; unit: string; label: string }` |
| `NIBPVital` | `{ systolic: number; diastolic: number; unit: string; label: string }` |
| `ClinicalPayload` | Payload telemetri vital signs (HR, SpO2, RR, NIBP) |
| `IFPDisplayMode` | `'floating_consult' \| 'split_consult' \| 'specialist_focus'` |
| `SnapshotPayload` | `{ snapshot_id, source_id, session_id, image_url, timestamp }` |
| `PointerPulsePayload` | `{ pulse_id, x, y, sender, timestamp }` |
| `OtrisEventEnvelope<T>` | Generic envelope dengan `event_id`, `event_type`, `timestamp`, `session_id`, `room_id`, `target`, `payload` |
| `NetworkMode` | `'NORMAL' \| 'DEGRADED' \| 'AUDIO_DATA_PRIORITY' \| 'LOCAL_ONLY' \| 'RECOVERY' \| 'OFFLINE'` |
| `PowerMode` | `'PLN_NORMAL' \| 'GENSET_ACTIVE' \| 'UPS_BACKUP' \| 'BATTERY_CRITICAL' \| 'SAFE_SHUTDOWN'` |
| `VitalsPayload` | Hardware-level vitals (heartRate, spo2, bloodPressure) |
| `DeviceTelemetryEnvelope` | Hardware device telemetry wrapper |

### 7.3 Contract-Driven Types

**Event Contract** (`event.contract.ts`):
10 event types sebagai `const` object → type-safe enum pattern.

**UI Command Contract** (`ui-command.contract.ts`):
8 UI commands: `OPEN_MONITOR_PANEL`, `OPEN_ANESTHESIA_PANEL`, `OPEN_EQUIPMENT_PANEL`, `OPEN_SOURCE_PANEL`, `OPEN_SNAPSHOT_DRAWER`, `RETURN_TO_CLINICAL_WALL`, `TAKE_SNAPSHOT`, `TRIGGER_POINTER_PULSE`.

---

## 8. BUILD TOOLING & DEV SERVER

### 8.1 Vite Configuration (`vite.config.ts`)

```typescript
plugins: [
  react(),           // @vitejs/plugin-react (Oxc compiler)
  tailwindcss(),     // @tailwindcss/vite (v4 native plugin)
]
```

**Fitur:** Tidak ada alias paths, proxy, atau konfigurasi custom tambahan.

### 8.2 NPM Scripts

| Script | Command | Fungsi |
|---|---|---|
| `dev` | `vite` | Development server dengan HMR |
| `build` | `tsc -b && vite build` | Type-check lalu build produksi |
| `lint` | `eslint .` | Jalankan ESLint |
| `preview` | `vite preview` | Preview build produksi |

### 8.3 ESLint Configuration (`eslint.config.js`)

- Format: Flat config (ESLint v10)
- Target: `**/*.{ts,tsx}`
- Extends: `js.configs.recommended`, `tseslint.configs.recommended`, `reactHooks.configs.flat.recommended`, `reactRefresh.configs.vite`
- Globals: `browser`
- Ignore: `dist/`

### 8.4 Build Output

- **JS Bundle:** `index-CIHtJ-S9.js` → **353KB** (uncompressed)
- **CSS Bundle:** `index-DRFAAzv-.css` → **52KB** (uncompressed)
- **Single Page App:** Satu `index.html` untuk semua routes

---

## 9. ENVIRONMENT VARIABLES

| Variable | Nilai Default | Digunakan Di | Deskripsi |
|---|---|---|---|
| `VITE_API_URL` | `http://localhost:3000` | `api.ts` | Base URL REST API backend |
| `VITE_WS_URL` | `ws://localhost:3000` | `useOtrisSocket.ts` | URL WebSocket backend |
| `VITE_ROOM_ID` | `OR-01` | `IFPPage.tsx`, `TabletPage.tsx`, `TabletHeader.tsx` | ID ruang operasi target |
| `VITE_INTEGRATION_MODE` | `MOCK` (implicit) | `integrationMode.ts` | Switch `MOCK`/`REAL` untuk hardware adapter |

---

## 10. UI FRAMEWORK & DESIGN SYSTEM

### 10.1 CSS Framework: Tailwind CSS v4

Menggunakan **Tailwind CSS v4** via plugin Vite native (`@tailwindcss/vite`), dengan konfigurasi `@theme` di `index.css`.

### 10.2 Design Tokens (Custom Theme)

| Token | Nilai | Penggunaan |
|---|---|---|
| `--color-otris-primary` | `#0D47A1` (Dark Blue) | Warna utama, heading, tombol aktif |
| `--color-otris-accent` | `#1976D2` (Medium Blue) | Aksen, link, badge |
| `--color-otris-bg` | `#F5F7FA` (Light Gray) | Background halaman |
| `--color-otris-surface` | `#FFFFFF` | Background kartu/panel |
| `--color-otris-text` | `#1A1A2E` | Teks utama |
| `--color-otris-text-muted` | `#4A4A4A` | Teks sekunder |
| `--color-otris-success` | `#4CAF50` (Green) | Status aktif, connected |
| `--color-otris-warning` | `#FF9800` (Orange) | Status degraded, idle |
| `--color-otris-danger` | `#F44336` (Red) | Error, critical, offline |
| `--color-otris-inactive` | `#9E9E9E` (Gray) | Status tidak aktif |

### 10.3 Font & Typography

- **Font Family:** Inter (Google Fonts) — weights 300-700
- **Monospace:** `font-mono` untuk data klinis, timer, ID teknis
- **Tracking:** Extensive use of `tracking-wider`, `tracking-widest`, `tracking-[0.2em]` untuk label medis

### 10.4 Ikon: Lucide React

Menggunakan `lucide-react` v1.23.0 — semua ikon adalah SVG React components. Digunakan ~40+ ikon berbeda seperti `Activity`, `Heart`, `Wifi`, `Camera`, `Shield`, `Clock`, dll.

### 10.5 Pola UI Medis

- **High Contrast Typography:** Font besar, bold, monospace untuk data vital signs
- **Color-coded Status:** Green=connected, Orange=warning, Red=critical
- **Pulse Animations:** `animate-pulse` untuk indikator live/critical
- **Touch-friendly Buttons:** Tablet menggunakan tombol besar (h-28, h-20) dengan `active:scale-95`
- **Rounded Surfaces:** Konsisten `rounded-2xl` untuk kartu dan panel
- **Border System:** `border-gray-200` standar, berubah warna sesuai status

---

## 11. AUTHENTICATION FLOW

**Tidak ada sistem autentikasi.** Proyek ini tidak memiliki:
- Login/logout
- Token management
- Protected routes
- User session persistence
- Role-based access control

Semua endpoint API dipanggil tanpa header Authorization. Ini sesuai dengan konteks penggunaan: sistem tertutup di ruang operasi rumah sakit.

---

## 12. FORM HANDLING PATTERNS

Proyek ini **tidak menggunakan form library** (react-hook-form, Formik, dll). Interaksi pengguna ditangani melalui:

1. **Button Actions:** Sebagian besar interaksi adalah klik tombol (Start Session, End Session, Pin Source, Set Mentor)
2. **Range Input:** Slider intensitas lampu di `OrControlTab.tsx` menggunakan native `<input type="range">`
3. **Touch Interactions:** `PointerTriggerPad.tsx` menangkap koordinat mouse/touch untuk laser pointer
4. **Toggle Buttons:** Switch display mode, airflow mode menggunakan `useState` toggle
5. **Debug Panel:** `TabletHeader.tsx` memiliki dropdown debug untuk mock network/power modes

---

## 13. ERROR HANDLING & LOADING STATES

### 13.1 Loading States

| Store | Property | Digunakan Oleh |
|---|---|---|
| `sessionStore` | `isLoading: boolean` | `SessionControlScreen` — disabled buttons + spinner |
| `sourceStore` | `isLoading: boolean` | `SourceControlScreen`, `SourceCard` — disabled + `animate-spin` |

Komponen menggunakan `<Loader2 className="animate-spin" />` dari lucide-react untuk loading indicator.

### 13.2 Error States

| Store | Property | Tampilan |
|---|---|---|
| `sessionStore` | `error: string \| null` | Alert card merah dengan ikon `AlertCircle` + tombol dismiss |
| `sourceStore` | `error: string \| null` | Banner merah di atas daftar source |

### 13.3 Error Handling Patterns

- **Try-Catch dengan Fallback:** Setiap API call di-wrap dalam try-catch, dengan fallback ke mock data atau forced local state update
- **Graceful Degradation:** Jika WebSocket gagal, app tetap berfungsi dengan mock data
- **Toast Notifications:** `MicroToast` component menampilkan pesan sukses/info selama 3 detik lalu auto-hide
- **Connection Recovery:** WebSocket auto-reconnect sampai 10x, dengan delay 3 detik
- **Vital Signs Status:** `ClinicalStripPlaceholder` memiliki helper functions (`getHrStatus`, `getSpo2Status`, `getRrStatus`, `getNibpStatus`) yang mengembalikan `'normal' | 'warning' | 'critical'` berdasarkan threshold klinis

### 13.4 Sovereignty/Degraded Mode Handling

- **Network DEGRADED:** Video feed mendapat overlay grayscale + blur + label "SD QUALITY"
- **AUDIO_DATA_PRIORITY:** Video feed diganti dengan fallback screen hitam + pesan "VIDEO PAUSED"
- **OFFLINE/LOCAL_ONLY:** Sovereignty badge berubah merah, data di-queue ke FHIR offline buffer
- **Recovery:** Auto-sync queue ketika network kembali NORMAL (decremental flush setiap 500ms)

---

## 14. FITUR-FITUR KHUSUS

### 14.1 Draggable Mentor Overlay
`MentorOverlay.tsx` mengimplementasikan drag-and-drop manual dengan `onMouseDown/onMouseMove/onMouseUp` — tanpa library drag-and-drop.

### 14.2 Mock-to-Real Adapter Pattern
`useClinicalSource.ts` adalah Anti-Corruption Layer yang memungkinkan swap dari mock WebSocket data ke real Jetson hardware tanpa mengubah komponen UI.

### 14.3 FHIR Queue Simulation
`sovereigntyStore` dapat mensimulasikan data drops saat offline dan recovery sync — fitur untuk demo UAT.

### 14.4 Heartbeat & Latency Monitoring
WebSocket mengirim PING setiap 5 detik dan mengukur round-trip latency dari PONG response.
