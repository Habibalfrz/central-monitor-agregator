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
