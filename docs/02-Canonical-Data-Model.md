# 02 - Canonical Data Model

> **Versi:** 1.0  
> **Fokus:** Standardisasi payload agar Backend tidak peduli merk alat apa yang terhubung.

Semua data mentah yang masuk akan di-parse ke dalam 3 struktur JSON (Canonical) berikut sebelum disebar ke Frontend atau Database.

## 1. Canonical Numeric & Vitals
Digunakan untuk data statis atau data yang berubah lambat (tiap 1 detik). Data dari Pasien Monitor dan Ventilator akan di-merger ke dalam satu objek berdasarkan `bed_id`.

```json
{
  "bed_id": "BED-01",
  "timestamp": "2026-08-18T10:00:00Z",
  "devices": {
    "monitor_status": "ONLINE",
    "ventilator_status": "ONLINE"
  },
  "vitals": {
    "hr": 85,
    "spo2": 98,
    "rr": 18,
    "nibp_sys": 120,
    "nibp_dia": 80,
    "nibp_mean": 95,
    "temp": 36.5
  },
  "ventilation": {
    "mode": "VCV",
    "fio2": 40,
    "peep": 5.0,
    "pip": 20.0,
    "vte": 450,
    "mve": 6.5
  }
}
```

## 2. Canonical Waveform (Gelombang)
Dikirim secara kontinu ke UI. Untuk menghemat *bandwidth* WebSocket, data dikirim dalam bentuk *array batch* (misal per 100ms) bukan per 1 titik.

```json
{
  "bed_id": "BED-01",
  "timestamp": "2026-08-18T10:00:00.100Z",
  "type": "WAVEFORM",
  "waveforms": {
    "ecg_ii": [0.1, 0.2, 0.8, -0.2, 0.1, ...],
    "pleth": [50, 52, 55, 60, 58, ...],
    "vent_flow": [10.5, 20.1, 15.0, -5.0, ...]
  }
}
```
*(Catatan: Untuk optimasi ekstrim saat development, ini bisa dikonversi menjadi Protobuf atau flat Binary array, namun JSON array adalah titik mulai yang baik).*

## 3. Canonical Alarm & Alerts
Standar untuk mengomunikasikan kondisi bahaya ke UI agar memicu kedipan merah/kuning dan bunyi.

```json
{
  "bed_id": "BED-01",
  "timestamp": "2026-08-18T10:00:05Z",
  "type": "ALARM",
  "alarms": [
    {
      "source": "MONITOR",
      "priority": "HIGH", 
      "message": "SpO2 LOW (88%)",
      "is_active": true
    },
    {
      "source": "VENTILATOR",
      "priority": "MEDIUM",
      "message": "High Airway Pressure",
      "is_active": true
    }
  ]
}
```
*   `priority`: `HIGH` (Merah, kedip cepat), `MEDIUM` (Kuning, kedip lambat), `LOW` (Cyan/Biru, diam).
