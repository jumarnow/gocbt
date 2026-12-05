# Plan Fase Implementasi Frontend — Aplikasi CBT Baru (React JS)

> **Referensi Tampilan & UX (Design System & Layout):** `../yuma-cbt`  
> **Referensi Fitur & Alur Data:** `../ujian-online`  
> **Backend API Target:** Golang + PostgreSQL (lihat [PLAN_BACKEND.md](file:///Users/jumarno-/Desktop/Project/umardev/cbt/PLAN_BACKEND.md))  
> **Tujuan Utama:** Membangun aplikasi **React JS SPA** yang ringan, responsif, dan *offline-resilient*, mengadopsi **visual & UX modern dari `yuma-cbt`** serta mencakup **100% fitur dari `ujian-online`** untuk role **Admin**, **Guru**, dan **Siswa**.

---

## 1. Rekomendasi Stack & Library Frontend (`frontend/`)

| Komponen | Pilihan Rekomendasi | Alasan |
|---|---|---|
| **Build Tool & Runtime** | Vite + React 19 (atau 18) | Build produksi berupa static files (`dist/`) super ringan, bisa di-serve langsung oleh Go/Nginx tanpa Node.js di VPS. |
| **Styling** | Tailwind CSS v4 (`@tailwindcss/vite`) | Mengadopsi 1:1 token `@theme` dari `yuma-cbt/resources/css/app.css` (warna navy `#1E2A5E`, primary `#2563EB`, success `#16A34A`, accent `#7C3AED`, warning `#F59E0B`, danger `#DC2626`, surface slate). |
| **Routing** | `react-router-dom` (v7 / v6) | Client-side routing dengan `ProtectedRoute` berbasis role (`admin`, `guru`, `student`) & lazy-loaded pages (`React.lazy`). |
| **State Management** | `zustand` (+ `persist` middleware) | Ringan (~1 KB), ideal untuk `useAuthStore` dan `useExamStore` (state lembar ujian + mirror `localStorage`). |
| **Server State & HTTP** | `@tanstack/react-query` + `axios` | Caching query master data, pagination, auto-refresh monitoring, interceptor `401` single-session kick & `403` subscription expired. |
| **Icons** | `@heroicons/react` | Konsisten dengan ikonografi pada `yuma-cbt` (`24/outline` & `24/solid`). |
| **Rich Text & Math** | `@tiptap/react` (atau `react-quill-new`) + `katex` | Editor soal untuk Guru/Admin (dengan upload image ke `/api/editor/upload-image`) dan render rumus matematika LaTeX dari import Word OMML (`$...$` / `$$...$$`). |
| **Charts** | `chart.js` (`react-chartjs-2`) atau `recharts` | Grafik partisipasi Top 10 Ujian & Distribusi Nilai (`0-20` s/d `81-100`) di Dashboard Admin. |
| **Notifications** | `sonner` atau `react-hot-toast` | Toast feedback ringan untuk aksi CRUD, import, dan sinkronisasi. |

---

## 2. Arsitektur Folder Frontend (`frontend/`)

```text
frontend/
├── index.html
├── package.json
├── vite.config.js                   # Proxy /api & /storage ke Go backend saat dev
└── src/
    ├── styles/
    │   └── app.css                  # Design tokens YUME CBT (warna, .card, .btn, .question-grid-item, .timer-badge, .sync-badge)
    ├── api/
    │   ├── client.js                # Axios instance, auth header/cookie, interceptor 401/403/419
    │   ├── auth.api.js
    │   ├── admin.api.js             # Lessons, Classrooms, Users, Students, Questions, Exams, Sessions, Reports, Monitoring, PrintCards, Settings
    │   ├── teacher.api.js           # Endpoint /api/guru/* (scoped mapel)
    │   └── student.api.js           # Dashboard, Confirmation, Start, Workspace, Sync, Leave, End, Result
    ├── stores/
    │   ├── useAuthStore.js          # User/Student session, role, app settings (app_name, app_logo)
    │   └── useExamStore.js          # State ujian aktif (questions, answers, marked, activeIndex, remainingMs, syncQueue)
    ├── hooks/
    │   ├── useAntiCheat.js          # Visibility/blur tracking, disable klik kanan/copy/DevTools, auto-flush & report /leave
    │   ├── useOfflineSync.js        # Debounced batch sync (500ms), auto-retry queue (5s), keepalive/sendBeacon on pagehide
    │   └── useExamTimer.js          # Countdown lokal + sync periodik jam server
    ├── components/
    │   ├── common/                  # Modal, ConfirmDialog, DataTable, Pagination, SearchInput, Badge, RichHtmlMath (KaTeX renderer)
    │   ├── editor/                  # RichTextEditor + upload image ke /api/editor/upload-image
    │   ├── layout/
    │   │   ├── AdminLayout.jsx      # Dark sidebar (#0F172A / #1E2A5E) + Topbar + responsive drawer ala yuma-cbt
    │   │   ├── StudentLayout.jsx    # Sidebar siswa + Topbar ala yuma-cbt
    │   │   └── ProtectedRoute.jsx   # Guard role & expired notice
    │   └── exam/                    # Komponen Lembar Kerja Ujian ala yuma-cbt
    │       ├── ExamHeader.jsx
    │       ├── StickyTimer.jsx
    │       ├── SyncIndicator.jsx    # Badge Awan Hijau (Synced) / Merah + Counter (Unsynced)
    │       ├── QuestionGrid.jsx     # Grid nomor soal (Hijau/Biru/Kuning/Putih)
    │       ├── QuestionContent.jsx  # Render soal HTML + gambar + KaTeX
    │       ├── AnswerOptions.jsx    # Mendukung 6 tipe soal ujian-online (PG, PG Kompleks, Benar/Salah, Menjodohkan, Isian, Uraian)
    │       ├── NavigationButtons.jsx
    │       ├── SubmitModal.jsx
    │       └── CheatWarningModal.jsx
    └── pages/
        ├── auth/
        │   ├── StudentLoginPage.jsx # Split-screen login ala yuma-cbt (branding + tips kiri, form NISN/Password kanan)
        │   └── StaffLoginPage.jsx   # Login Admin & Guru (email/password + optional 2FA)
        ├── admin/
        │   ├── DashboardPage.jsx    # 4 stat cards + sesi live + grafik partisipasi & distribusi nilai + aksi cepat
        │   ├── LessonsPage.jsx
        │   ├── ClassroomsPage.jsx
        │   ├── UsersPage.jsx        # Manajemen Guru + multi-select mapel
        │   ├── StudentsPage.jsx     # CRUD + Import Excel + Kuota banner
        │   ├── QuestionBankPage.jsx # List, filter (mapel, kelas/umum, tipe), bulk delete, Import Excel & Word (.docx)
        │   ├── QuestionFormPage.jsx # Create/Edit dinamis untuk 6 tipe soal + upload gambar soal & opsi
        │   ├── ExamsPage.jsx        # List & Form Ujian (multi-kelas, bobot 6 tipe soal = 100%)
        │   ├── ExamDetailPage.jsx   # Assign soal acak (filter kelas/umum) & manual + daftar soal terpasang
        │   ├── ExamSessionsPage.jsx # Jadwal sesi, Token dinamis + countdown auto-refresh, Enrollment peserta
        │   ├── LiveMonitoringPage.jsx # Monitoring real-time peserta sesi ala yuma-cbt (online/offline, pelanggaran, unblock/force-finalize/reset)
        │   ├── ReportsPage.jsx      # Filter laporan ujian & daftar ujian
        │   ├── ReportDetailPage.jsx # Statistik (Total/Avg/Max/Min), filter kelas, pending koreksi, export .xlsx, unblock, finalize
        │   ├── ReportAnalyzePage.jsx # Detail jawaban per siswa + form koreksi manual Isian/Uraian + recalculate
        │   ├── PrintCardsPage.jsx   # Pilih kelas/siswa, Live Preview & Kustomisasi Template Kartu + QR Code + Print CSS
        │   ├── SettingsPage.jsx     # App name/logo, aturan ujian (min_time_submit, auto_block, auto_refresh_token), Reset Data PIN
        │   └── ProfilePage.jsx
        ├── teacher/                 # Reuse/wrapper halaman Admin yang otomatis memakai teacher.api.js & scoped mapel
        └── student/
            ├── DashboardPage.jsx    # Daftar kartu ujian yang di-enroll + status (Belum Mulai/Berlangsung/Diblokir/Selesai) + info koreksi
            ├── ExamConfirmationPage.jsx # Info aturan ujian, durasi, input Token 6-karakter ala TokenVerification yuma-cbt
            ├── ExamWorkspacePage.jsx # Workspace ujian full-featured ala yuma-cbt + 6 tipe soal ujian-online
            └── ExamResultPage.jsx   # Skor akhir, breakdown per tipe soal, & status jawaban manual
```

---

## 3. Design System & Identitas Visual (`yuma-cbt`)

Seluruh komponen React mengikuti sistem desain `yuma-cbt/resources/css/app.css`:
- **Font:** `Inter` + fallback sans-serif (`ui-sans-serif`, `system-ui`).
- **Palet Warna:**
  - Sidebar & Branding Login: Navy gelap `--color-sidebar` (`#1E2A5E`) / `surface-900` (`#0F172A`).
  - Aksi Utama & Soal Aktif: Primary Blue (`#2563EB`).
  - Terjawab & Status Synced: Success Green (`#16A34A` / `#22C55E`).
  - Tombol Aksi Ujian / Highlight: Accent Purple (`#7C3AED`).
  - Ragu-ragu / Peringatan: Warning Amber (`#F59E0B`).
  - Pelanggaran / Error / Unsynced / Live Badge: Danger Red (`#DC2626` / `#EF4444`).
  - Background Utama: `surface-50` (`#F8FAFC`) dengan `.card` putih radius `12px`.
- **Branding Dinamis (`ujian-online`):** Nama aplikasi dan logo mengambil dari `GET /api/public/settings` (`app_name`, `app_logo`), dengan fallback branding aplikasi jika belum dikustomisasi.

---

## 4. Fase Implementasi Frontend (React JS)

### Fase 1: Setup Project, Design System, Routing, & API Client
**Target:** Kerangka SPA React + Tailwind v4 ala `yuma-cbt` siap, lengkap dengan interceptor auth & expired guard.
- [ ] Init Vite + React (`npm create vite@latest frontend -- --template react`), install `react-router-dom`, `axios`, `zustand`, `@tanstack/react-query`, `@heroicons/react`, `katex`, `sonner`, dan Tailwind v4.
- [ ] Porting seluruh CSS variables & utility classes dari `yuma-cbt/resources/css/app.css` ke `src/styles/app.css` (`.card`, `.btn-*`, `.form-input`, `.question-grid-item--*`, `.answer-option`, `.sync-badge`, `.timer-badge`, `.sidebar-link`, `.modal-overlay`).
- [ ] Setup `src/api/client.js`:
  - Base URL `/api` (dengan proxy Vite ke backend Go saat development).
  - Interceptor response:
    - `401` pada route siswa -> tampilkan pesan `"Akun Anda telah login di perangkat lain"` / sesi berakhir dan redirect ke login siswa.
    - `403` dengan flag `expired: true` -> tampilkan halaman/banner masa sewa habis (`ExpiredPage`).
- [ ] Implementasi `useAuthStore` + `GET /api/public/settings` & `GET /api/auth/me` saat app bootstrap.
- [ ] Implementasi `ProtectedRoute` untuk memisahkan area `/admin/*`, `/guru/*`, dan `/student/*`.

### Fase 2: Halaman Autentikasi & Layout Utama (`yuma-cbt` Style)
**Target:** Tampilan login split-screen, layout Admin/Guru, layout Siswa, & profil pengguna.
- [ ] **Student Login (`/`)**:
  - Layout split-screen 2 kolom ala `yuma-cbt/Pages/Auth/StudentLogin.vue` (panel kiri navy dengan logo aplikasi dinamis, deskripsi, dan kotak *Tips Ujian*; panel kanan form login **NISN + Password**).
  - Tampilkan error alert yang jelas jika NISN/password salah atau jika ditendang oleh single-session lock.
- [ ] **Admin & Guru Login (`/login`)**:
  - Layout split-screen senada untuk login staf (**Email + Password**), plus input kode 2FA jika akun mengaktifkan Two-Factor Authentication.
  - Redirect otomatis ke `/admin/dashboard` atau `/guru/dashboard` sesuai `role`.
- [ ] **Layouts (`AdminLayout` & `StudentLayout`)**:
  - Sidebar responsif (`260px` desktop, slide-over drawer + backdrop blur di mobile), Topbar sticky `64px` (`backdrop-blur-xl`) dengan sapaan `"Selamat datang, {user.name}"`, indikator notifikasi/kuota, dan dropdown Profil / Logout.
  - Menu navigasi dinamis berdasarkan `role`:
    - **Admin:** Dashboard, Mata Pelajaran, Kelas, Guru, Data Peserta, Bank Soal, Paket Ujian, Sesi Ujian, Live Monitoring, Laporan Hasil, Cetak Kartu, Pengaturan.
    - **Guru:** Dashboard, Mata Pelajaran Saya, Bank Soal, Paket Ujian, Sesi Ujian, Live Monitoring, Laporan Hasil, Cetak Kartu.
- [ ] **Profile Page (`/profile`)**: Form update nama, email, dan ubah password.

### Fase 3: Backoffice Master Data & Bank Soal (Admin & Guru)
**Target:** Seluruh CRUD master data + manajemen Bank Soal lengkap 6 tipe + Import Excel & Word.
- [ ] **Komponen Reusable Backoffice**:
  - `DataTable` dengan search debounce, selector `per_page` (`20`, `25`, `50`, `100`), pagination, dan empty state.
  - `RichHtmlMath` component: merender HTML soal secara aman + auto-render ekspresi LaTeX (`$...$`, `$$...$$`) via `katex`.
  - `RichTextEditor` (TipTap/Quill) dengan toolbar format + tombol upload gambar langsung ke `POST /api/editor/upload-image` + sisip rumus LaTeX.
- [ ] **Lessons, Classrooms, & Teachers/Users**:
  - CRUD Mata Pelajaran (Admin full CRUD; Guru read-only daftar mapelnya).
  - CRUD Kelas.
  - CRUD Akun Guru dengan multi-select checklist Mata Pelajaran (`lesson_ids`).
- [ ] **Students Management & Import Excel**:
  - CRUD Siswa (NISN, Nama, Gender L/P, Kelas, Password) + banner informasi kuota siswa (`APP_MAX_STUDENTS`).
  - Halaman/Modal **Import Excel Siswa**: tombol download template `.xlsx`, drag-and-drop upload, tampilkan hasil `rows_imported`, `skipped_limit`, dan tabel error validasi per baris.
- [ ] **Question Bank (6 Tipe Soal + Import Excel & Word `.docx`)**:
  - List Bank Soal dengan filter `q`, `lesson_id`, `classroom_id` (opsi `"Semua"` & `"Umum / Semua Kelas"`), `type`, `difficulty`, serta checkbox seleksi untuk **Bulk Delete**.
  - **QuestionForm (Create & Edit)** dinamis berdasarkan tipe soal:
    - `pg` (Pilihan Ganda): `option_1..5` teks + upload/hapus gambar per opsi + radio kunci jawaban (`1..5`).
    - `pg_kompleks`: `option_1..5` teks/gambar + checkbox multi kunci jawaban.
    - `benar_salah`: radio kunci jawaban `Benar` / `Salah`.
    - `menjodohkan`: builder dinamis array pasangan `{ premis, respon }` (tambah/hapus baris).
    - `isian`: input teks kunci jawaban singkat.
    - `uraian`: textarea rubrik penilaian / referensi jawaban (opsional).
    - Metadata: `lesson_id`, `classroom_id` (opsional/Umum), `difficulty` (`mudah`/`sedang`/`sulit`), `kompetensi`, gambar utama soal, + opsi *"Simpan & Tambah Lagi"*.
  - **Import Soal (Excel & Word `.docx`)**: modal/tab Import Excel & Import Word (dengan info dukungan rumus Equation/OMML Word & gambar dalam tabel), tombol download template `.xlsx` & `.docx`, dan panel laporan baris gagal/berhasil.

### Fase 4: Paket Ujian, Sesi Ujian, Token, & Enrollment
**Target:** Konfigurasi ujian lengkap beserta bobot nilai, penjadwalan sesi, dan manajemen peserta sesi.
- [ ] **Exams (Paket Ujian)**:
  - Form Ujian: judul, mapel, durasi (menit), deskripsi (RichText), multi-select kelas (`classroom_ids`), toggle `random_question`, `random_answer`, `show_answer`, serta input **Bobot Nilai per Tipe Soal** (`pg`, `pg_kompleks`, `benar_salah`, `menjodohkan`, `isian`, `uraian`) dengan indikator total = 100%.
  - **ExamDetailPage**: dua panel untuk **Tambah Soal Manual** (tabel bank soal mapel terkait yang belum terpasang) dan **Tambah Soal Acak** (input jumlah soal + filter kelas/include Umum), serta daftar soal terpasang + tombol lepas soal.
- [ ] **Exam Sessions (Sesi Ujian) & Enrollment**:
  - Tabel sesi ujian menampilkan token 6 karakter menonjol (`font-mono tracking-widest`), tombol copy token, tombol manual refresh token, rentang waktu (`start_time`–`end_time`), status (`Akan Datang`/`Berlangsung`/`Selesai`), dan timer hitung mundur auto-refresh token jika fitur aktif di settings.
  - Halaman/Modal **Enrollment (`exam_groups`)**: pilih kelas/cari siswa yang belum terdaftar, check-all, lalu enroll massal; plus daftar peserta terdaftar & tombol hapus dari sesi.

### Fase 5: Dashboard Admin/Guru, Live Monitoring (`yuma-cbt`), Laporan, & Cetak Kartu
**Target:** Backoffice analytics, proctoring real-time, koreksi manual, dan cetak kartu ujian kustom.
- [ ] **Admin & Teacher Dashboard**:
  - Layout ala `yuma-cbt/Pages/Admin/Dashboard.vue`: 4 stat cards (Total Siswa, Paket Ujian, Sesi Ujian, Kelas / atau metrik guru), tabel *Sesi Ujian Berjalan (Live)* + tombol cepat *Monitor*, kartu *Aksi Cepat*, dan **2 Grafik `ujian-online`** (Bar Chart Top 10 Partisipasi Ujian & Doughnut/Bar Distribusi Nilai).
- [ ] **Live Monitoring Page (`yuma-cbt` UX)**:
  - Dropdown pilih Sesi Ujian aktif, auto-polling tiap 5–10 detik (dengan indikator Live & tombol pause/refresh manual).
  - 4 mini-card statistik sesi: Total Peserta, Online, Offline, Total Pelanggaran/Diblokir.
  - Filter status (`online`, `offline`, `belum_mulai`, `diblokir`, `selesai`) & pencarian nama/NISN.
  - Tabel peserta: sisa waktu aktual, progress soal terjawab (`X / Y`), badge `leave_count` (pelanggaran), status blokir, dan tombol aksi cepat: **Unblock**, **Force Finalize**, dan **Reset Login Session** (kick/allow device baru).
- [ ] **Laporan Nilai & Koreksi Manual**:
  - `ReportsPage`: filter mapel, kelas, dan status ujian (`berlangsung`/`selesai`).
  - `ReportDetailPage`: 4 kartu statistik (Total Peserta, Rata-rata, Tertinggi, Terendah), filter kelas, badge jumlah soal `isian`/`uraian` yang belum dikoreksi per siswa, tombol **Export Excel (.xlsx)**, **Analisis**, **Unblock**, dan **Finalisasi**.
  - `ReportAnalyzePage`: menampilkan semua soal & jawaban siswa (dengan render KaTeX + gambar), status benar/salah otomatis, bobot per tipe, input nilai manual (`0–100`) untuk soal `isian`/`uraian`, dan tombol **Hitung Ulang Nilai**.
- [ ] **Print Exam Cards (Cetak Kartu Peserta)**:
  - Pilih kelas -> checklist siswa (support Select All) -> pilih ukuran kertas (`A4`, `F4`, `Letter`, `Legal`).
  - **Editor Template Kartu Live Preview** (hanya Admin; Guru hanya cetak): pilih tema (`classic`, `modern`, `official`, `compact`), preset ukuran kartu (`id_card`, `medium`, `large`, `custom`), warna header/aksen/border, font family & size, teks judul/footer, upload `secondary_logo` & `signature_image`, toggle QR Code (`nisn` vs `login_info`), serta tombol Reset Default.
  - Halaman/Modal **Print View**: render grid kartu sesuai kalkulasi mm kertas + CSS `@media print` (`@page { size: ... }`, `break-inside: avoid`) dan trigger `window.print()`.
- [ ] **Settings & Reset Data (Admin)**:
  - Form pengaturan: `app_name`, upload `app_logo` dengan preview, toggle & input `min_time_submit` (menit), toggle `enable_auto_block`, toggle & interval `auto_refresh_token_time` (menit).
  - Zona Berbahaya (**Reset Data Akademik**): modal konfirmasi ganda dengan input PIN (`12345678` / sesuai backend) untuk menghapus data ujian/siswa/soal tahun ajaran lama.

### Fase 6: Portal Siswa & Exam Workspace (`yuma-cbt` Resilience + 6 Tipe Soal `ujian-online`)
**Target:** Pengalaman ujian siswa yang cepat, tahan putus koneksi, anti-cheat aktif, dan mendukung seluruh 6 tipe soal.
- [ ] **Student Dashboard (`/student/dashboard`)**:
  - Kartu daftar ujian/sesi yang diikuti siswa (gaya kartu bersih ala `yuma-cbt`).
  - Menampilkan detail mapel, nama ujian, waktu mulai–selesai sesi, durasi, serta badge status dinamis:
    - *Belum Dimulai* / *Siap Dikerjakan* (tombol **Kerjakan**)
    - *Sedang Dikerjakan* (tombol **Lanjutkan**)
    - *Diblokir* (alert merah: hubungi pengawas)
    - *Selesai* (tombol **Lihat Hasil** + info jika masih ada soal `isian`/`uraian` menunggu koreksi, atau nilai disembunyikan bila `show_answer = 'N'`).
- [ ] **Konfirmasi & Verifikasi Token (`/student/exams/:examGroupId/confirm`)**:
  - Desain kartu fokus ala `yuma-cbt/TokenVerification.vue`: ringkasan ujian & aturan (`min_time_submit`, `auto_block`), input **Token 6 karakter** (`uppercase font-mono tracking-widest`), dan tombol **Mulai Ujian**.
- [ ] **Exam Workspace (`/student/exams/:examGroupId/work`)**:
  - **One-Time Hydration**: saat mount, fetch 1x payload dari `GET /api/student/exams/:examGroupId/workspace` dan simpan ke `useExamStore` (Zustand + `localStorage` key spesifik `cbt_exam_{examGroupId}_{studentId}`). Jika halaman di-refresh saat offline, state jawaban lokal tetap utuh!
  - **UI Workspace ala `yuma-cbt`**:
    - `ExamHeader` + `StickyTimer` (berubah kuning saat `< 5 menit`, merah berdenyut saat `< 1 menit`).
    - `SyncIndicator` (awan hijau *Tersinkron* vs awan merah + spinner *N jawaban belum tersinkron*).
    - `QuestionContent`: nomor soal, badge tipe soal, tombol tandai **Ragu-ragu** (kuning), konten HTML + gambar zoomable + KaTeX.
    - `AnswerOptions` adaptif untuk **6 tipe soal**:
      1. `pg`: kartu pilihan A–E (teks + gambar opsi) sesuai urutan `answer_order`.
      2. `pg_kompleks`: kartu pilihan multi-select (checkbox) sesuai `answer_order`.
      3. `benar_salah`: dua kartu pilihan jelas (`Benar` / `Salah`).
      4. `menjodohkan`: UI interaktif memasangkan setiap `premis` dengan `respon` (dropdown/click-to-pair yang mobile-friendly, menghasilkan array `[{ premis, respon }]`).
      5. `isian`: input teks jawaban singkat.
      6. `uraian`: textarea jawaban esai dengan penghitung karakter.
    - `QuestionGrid`: panel navigasi nomor soal dengan legenda warna (`Hijau` terjawab, `Biru` aktif, `Kuning` ragu-ragu, `Putih` belum dijawab).
    - `NavigationButtons`: Sebelumnya, Ragu-ragu, Selanjutnya, dan tombol **Selesai Ujian** (menghormati sisa waktu minimum `min_time_submit` jika aktif).
  - **Offline-First Sync (`useOfflineSync`)**:
    - Simpan instan ke `localStorage` pada setiap klik/ketik jawaban.
    - Debounce `500ms` -> `POST /api/student/exams/sync` berisi dirty answers + `duration` (ms).
    - Retry loop otomatis tiap `5s` saat offline / gagal.
    - Listener `pagehide` / `beforeunload` memakai `fetch(..., { keepalive: true })` / `navigator.sendBeacon`.
  - **Anti-Cheat (`useAntiCheat` + `CheatWarningModal`)**:
    - Blokir klik kanan, copy/cut/paste pada area soal, dan shortcut DevTools (`F12`, `Ctrl+Shift+I/J/U`).
    - Deteksi `visibilitychange` & `window.blur` -> flush jawaban tertunda + panggil `POST /api/student/exams/:id/leave` -> tampilkan `CheatWarningModal`. Jika `is_blocked: true` (karena `enable_auto_block` aktif), kunci workspace dan arahkan kembali ke dashboard dengan pesan terblokir.
  - **Submit & Cleanup**:
    - Modal konfirmasi submit (menampilkan jumlah soal terjawab, ragu-ragu, dan belum dijawab).
    - Setelah `POST /api/student/exams/end` sukses, bersihkan data `localStorage` sesi tersebut dan redirect ke `ExamResultPage`.
- [ ] **Exam Result (`/student/exams/:examGroupId/result`)**:
  - Jika `show_answer === 'Y'`: tampilkan kartu skor besar, total benar, waktu selesai, dan tabel **Breakdown Nilai per Tipe Soal** (PG, PG Kompleks, Benar/Salah, Menjodohkan, Isian, Uraian) beserta status koreksi manual.
  - Jika `show_answer === 'N'`: tampilkan pesan konfirmasi ujian telah selesai & nilai disimpan oleh panitia/guru.

### Fase 7: Optimasi Performa Bundle, Pengujian UI, & Integrasi Build
**Target:** Bundle React JS sekecil mungkin, cepat dimuat di jaringan sekolah/hotspot, dan lolos verifikasi end-to-end.
- [ ] **Code Splitting & Bundle Optimization**:
  - Pisahkan chunk `/admin/*` & `/guru/*` (beserta TipTap & Chart.js) dari chunk `/student/*` menggunakan `React.lazy` + `Suspense` agar **siswa yang login hanya mengunduh JS minimal (< 150 KB gzip)** tanpa kode backoffice/editor.
  - Preload/bundle font `Inter` & KaTeX CSS secara lokal agar aplikasi CBT berjalan mulus di jaringan intranet sekolah tanpa internet eksternal.
- [ ] **Testing & E2E Flow Verification**:
  - Test alur lengkap Admin/Guru: import siswa -> import soal `.docx`/`.xlsx` -> buat ujian & sesi -> enroll siswa -> monitor live -> koreksi manual `uraian` -> export `.xlsx` -> cetak kartu.
  - Test alur Siswa: single-session kick antar browser -> verifikasi token -> kerjakan 6 tipe soal -> simulasi offline (DevTools Offline) lalu online kembali -> simulasi tab switch (`leaveExam` auto-block) + unblock admin -> submit ujian & cek hasil.
- [ ] **Production Build & Serving**:
  - `npm run build` menghasilkan `frontend/dist/` untuk di-serve oleh Nginx/Caddy atau embed di binary Go (`embed.FS`), lengkap dengan fallback SPA routing (`try_files $uri /index.html`).

---

## 5. Urutan Eksekusi Disarankan (Backend + Frontend Paralel / Bertahap)

1. **Milestone 1 (Core Auth & Master):** Backend Fase 1–3 + Frontend Fase 1–2 & Master Data (Fase 3 bagian 1).
2. **Milestone 2 (Bank Soal & Ujian):** Backend Fase 4–5 + Frontend Fase 3 (Bank Soal + Import) & Fase 4.
3. **Milestone 3 (Exam Runner & Proctoring):** Backend Fase 6 + Frontend Fase 6 (Workspace, Offline Sync, Anti-Cheat).
4. **Milestone 4 (Reports, Cards, & Launch):** Backend Fase 7–8 + Frontend Fase 5 & Fase 7.
