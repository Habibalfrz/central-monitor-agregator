# 03 - UI/UX Concept: Central Station & Bed View

> **Versi:** 1.1  
> **Fokus:** Visualisasi gabungan Pasien Monitor & Ventilator dalam satu layar dashboard dengan Vue 3.

Frontend Vue.js akan menggunakan **Dark Mode** secara default (latar hitam pekat / `#000000`) untuk memberikan kontras tinggi pada angka dan gelombang, layaknya monitor medis asli.

## 1. Central Station View (Dashboard Utama)
Tampilan layar besar (TV/Monitor) di stasiun perawat. Menampilkan banyak *Bed* sekaligus (Grid 4x4 atau 2x4).

### Grid Card Layout (Per Bed)
Setiap kotak/kartu mewakili 1 Tempat Tidur (Bed). Kartu ini mengagregasi data monitor dan ventilator.

**Header Kartu:**
*   Nomor Bed (misal: "Bed 01").
*   Nama Pasien (opsional/Privacy mode).
*   Indikator Status (Titik hijau: Online, Abu-abu: Offline).

**Body Kartu (Split Layout):**
Dua pertiga (2/3) area untuk vital signs dasar, sepertiga (1/3) untuk ventilator.

*   **Sisi Kiri (Monitor):**
    *   Angka besar **HR** (Hijau) dengan mini waveform ECG (Canvas).
    *   Angka besar **SpO2** (Biru/Cyan) dengan mini waveform Pleth (Canvas).
    *   Angka menengah **NIBP** (Putih).
*   **Sisi Kanan (Ventilator):**
    *   Mode Nafas (misal: "VCV").
    *   Angka **FiO2** (Kuning) & **PEEP**.
    *   Angka **VTe** & **PIP**.
    *   Mini indikator paru-paru bergerak / wave flow statis.

**Footer/Alarm Area:**
Baris bawah kartu akan berkedip merah terang dan memunculkan teks jika ada alarm aktif dari Canonical Alarm payload.

## 2. Single Bed Detail View
Jika satu kartu di Central Station di-klik, layar akan masuk ke mode perbesaran (1 layar penuh untuk 1 pasien).

### Layout Single Bed:
Meniru persis susunan fisik ruang ICU (Monitor di atas/kiri, Ventilator di bawah/kanan).

*   **Kolom Kiri (Waveforms - 60% Width):**
    *   Deretan grafik gelombang real-time yang mengalir dari kanan ke kiri.
    *   Baris 1: ECG (Hijau)
    *   Baris 2: SpO2 Pleth (Biru)
    *   Baris 3: Respiration / CO2 (Kuning)
    *   Baris 4: Vent Flow (Putih)
    *   Baris 5: Vent Pressure (Jingga)
*   **Kolom Kanan (Numerics - 40% Width):**
    *   Disusun vertikal berderet, blok angka berukuran raksasa.
    *   Blok HR, Blok SpO2, Blok NIBP (Diambil dari data Monitor).
    *   Blok Parameter Vent: PIP, PEEP, FiO2, MVE (Diambil dari data Vent).
*   **Bottom Bar (History/Tabs):**
    *   Tombol untuk memunculkan "Trend Chart" historis 24 jam (mengambil data dari TimescaleDB via REST API).
    *   Tombol pengaturan batas alarm.

## 3. Optimasi Rendering UI (Vue 3 + Canvas)
*   **Vue DOM & Pinia:** Hanya digunakan untuk me-render angka numerik (HR: 85, SpO2: 98). Karena sistem reaktivitas Vue berbasis *Proxy*, hanya angka (DOM node spesifik) yang akan diperbarui di layar tanpa me-render ulang seluruh komponen.
*   **HTML5 Canvas API:** Digunakan murni untuk menggambar kurva cepat (ECG, Flow). Komponen Vue (dalam `onMounted`) hanya menyediakan `<canvas ref="ecgCanvas">` kosong, lalu *vanilla JS loop* (`requestAnimationFrame`) membaca dari *buffer WebSocket* dan menggambar piksel secara manual. Ini mencegah *render loop* Vue mati lemas akibat ratusan pembaruan data per detik.
