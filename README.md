# YUME CBT

Aplikasi Computer-Based Test (CBT) multi-sekolah untuk ujian online berbasis web. Backend dibangun dengan Go (`chi` + `pgx` + PostgreSQL) dan frontend dengan React (`Vite` + `Tailwind CSS`), dikemas dalam satu container Docker yang ringan untuk deployment.

![Lembar Ujian Siswa](docs/screenshots/exam-workspace.png)

## Tampilan Aplikasi

### Portal Siswa

| Dashboard Jadwal Ujian | Verifikasi Token & Aturan |
| --- | --- |
| ![Dashboard Siswa](docs/screenshots/student-dashboard.png) | ![Modal Token Ujian](docs/screenshots/token-modal.png) |

<p align="center">
  <img src="docs/screenshots/student-login-mobile.png" alt="Login Siswa (Mobile)" width="260" />
  <br />
  <sub>Tampilan login peserta di perangkat mobile</sub>
</p>

### Panel Admin & Pengawas

| Dashboard Admin | Bank Soal (6 Tipe + KaTeX) |
| --- | --- |
| ![Dashboard Admin](docs/screenshots/admin-dashboard.png) | ![Bank Soal](docs/screenshots/question-bank.png) |

| Live Monitoring Ujian | Laporan Nilai & Export Excel |
| --- | --- |
| ![Live Monitoring](docs/screenshots/live-monitoring.png) | ![Laporan Nilai](docs/screenshots/reports.png) |

| Cetak Kartu Peserta + QR Code |
| --- |
| ![Cetak Kartu Peserta](docs/screenshots/print-cards.png) |

## Fitur Utama

- **Multi-Sekolah & Back-Office Superadmin**: manajemen sekolah, status aktif/masa sewa, admin sekolah, impersonation, monitoring ujian live lintas sekolah, serta metrik server (CPU, RAM, jaringan, proses, pool DB).
- **Portal Admin & Guru**:
  - Master data mata pelajaran, kelas, guru (terikat mata pelajaran), dan peserta.
  - Bank soal 6 tipe: Pilihan Ganda, PG Kompleks, Benar/Salah, Menjodohkan, Isian Singkat, dan Uraian/Esai dengan dukungan rumus matematika **KaTeX** dan gambar.
  - Import soal massal dari Excel (`.xlsx`) dan Word (`.docx`), serta import data siswa dari Excel.
  - Manajemen paket ujian, pengacakan soal, sesi ujian dengan token 6 karakter & auto-refresh, serta enrollment peserta.
  - Live monitoring peserta (Online, Selesai, Diblokir), buka blokir, finalisasi, dan reset login.
  - Laporan nilai otomatis, koreksi esai, analisis jawaban, export Excel (`.xlsx`), dan cetak kartu peserta dengan QR code.
- **Portal Siswa**:
  - Single-device login (sesi baru menggantikan perangkat sebelumnya).
  - Verifikasi token ujian, opsi wajib mode full-screen, deteksi pindah tab/keluar layar penuh, auto-block, dan waktu minimal selesai.
  - Sinkronisasi jawaban berkala (offline-first draft sync) agar jawaban tetap aman saat koneksi terganggu.
- **Keamanan Dasar**:
  - Autentikasi JWT (`Authorization: Bearer` + cookie `HttpOnly`, `SameSite=Lax`, dan `Secure` otomatis pada HTTPS).
  - Header keamanan HTTP (`X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`, dan HSTS di HTTPS).
  - Rate limiting per IP pada endpoint login dan reset data, serta validasi `RESET_DATA_PIN` dengan `subtle.ConstantTimeCompare`.

## Tech Stack

| Layer | Teknologi |
| --- | --- |
| Backend | Go `1.27`, `chi/v5`, `pgx/v5`, `golang-jwt/jwt/v5`, `excelize/v2`, `go-qrcode`, `gopsutil/v4` |
| Database | PostgreSQL 16 (migrasi SQL tertanam otomatis saat server start) |
| Frontend | React 19, Vite 6, Tailwind CSS 4, React Router 7, TanStack Query, Zustand, Axios, Chart.js, KaTeX |
| Deployment | Multi-stage Dockerfile (`node:22-alpine` → `golang:alpine` → `alpine:3.21`) & Docker Compose |

## Struktur Proyek

```text
.
├── backend/
│   ├── cmd/
│   │   ├── server/       # Entrypoint HTTP server (auto-migrate & seed default)
│   │   ├── seed/         # Seeder data dummy (mapel, kelas, guru, siswa, soal)
│   │   └── loadseed/     # Seeder peserta untuk pengujian beban k6
│   ├── internal/
│   │   ├── app/          # Router & integration tests
│   │   ├── config/       # Loader environment variables
│   │   ├── database/     # Koneksi PostgreSQL, migrasi embedded, seed default
│   │   ├── handler/      # HTTP handlers (auth, admin, guru, student, superadmin)
│   │   ├── middleware/   # CORS, auth, role guard, subscription guard, security & rate limit
│   │   ├── repository/   # Query PostgreSQL
│   │   └── service/      # Bisnis logic (JWT, import Excel/Word, QR, metrics, storage)
│   └── storage/
│       ├── questions/    # Upload gambar soal (runtime)
│       ├── settings/     # Upload logo & tanda tangan (runtime)
│       └── templates/    # Template import soal Word bawaan
├── frontend/
│   └── src/
│       ├── api/          # Axios client & endpoints
│       ├── components/   # Komponen UI, editor, exam, auth, layout
│       ├── hooks/        # Anti-cheat & offline sync
│       ├── pages/        # Halaman auth, student, admin/guru, superadmin
│       └── stores/       # State Zustand (auth & exam)
├── loadtest/             # Script k6 untuk uji beban 500 siswa
├── docs/screenshots/     # Screenshot antarmuka untuk README
├── Dockerfile
└── docker-compose.yml
```

## Menjalankan Secara Lokal

### Prasyarat
- Go `>= 1.27`
- Node.js `>= 22` dan `npm`
- PostgreSQL 16 (atau gunakan `docker compose`)

### 1. Dengan Docker Compose (Tercepat)

1. Sesuaikan `POSTGRES_PASSWORD`, `DATABASE_URL`, `JWT_SECRET`, dan `RESET_DATA_PIN` di [docker-compose.yml](docker-compose.yml).
2. Jalankan:
   ```bash
   docker compose up --build -d
   ```
3. Akses aplikasi di `http://localhost:8080`.

### 2. Mode Development (Terpisah)

**Backend:**
```bash
cd backend
cp .env.example .env
# Edit DATABASE_URL, JWT_SECRET, dan RESET_DATA_PIN di backend/.env
go run ./cmd/server
```
Backend berjalan di `http://localhost:8080` dan otomatis menjalankan migrasi serta membuat akun awal.

*(Opsional)* Isi data contoh (5 mapel, 6 kelas, 4 guru, siswa, dan soal):
```bash
cd backend
go run ./cmd/seed
```

**Frontend:**
```bash
cd frontend
npm install
npm run dev
```
Frontend berjalan di `http://localhost:5173` dengan proxy `/api` dan `/storage` ke `http://localhost:8080`.

## Konfigurasi Environment

Variabel utama di `backend/.env` (lihat [backend/.env.example](backend/.env.example)):

| Variabel | Keterangan | Default |
| --- | --- | --- |
| `APP_NAME` | Nama aplikasi/sekolah default | `YUME CBT` |
| `APP_PORT` | Port HTTP server | `8080` |
| `APP_TIMEZONE` | Zona waktu aplikasi | `Asia/Jakarta` |
| `APP_EXPIRED_AT` | Batas masa aktif opsional (kosong = tanpa batas) | *(kosong)* |
| `APP_MAX_STUDENTS` | Batas jumlah siswa opsional (kosong = tanpa batas) | *(kosong)* |
| `DATABASE_URL` | Connection string PostgreSQL | `postgres://localhost:5432/cbt?sslmode=disable` |
| `DB_MAX_CONNS` / `DB_MIN_CONNS` | Ukuran pool koneksi PostgreSQL | `20` / `2` |
| `JWT_SECRET` | Secret signing JWT (**wajib diganti di production**) | *(fallback dev)* |
| `JWT_EXPIRES_HOURS` | Masa berlaku JWT dalam jam | `12` |
| `RESET_DATA_PIN` | PIN untuk fitur reset data akademik (**wajib diganti di production**) | `12345678` |
| `STORAGE_PATH` | Direktori penyimpanan upload & template | `./storage` |
| `FRONTEND_DIST_PATH` | Path build React SPA untuk mode single-binary/container | *(kosong)* |
| `CORS_ALLOWED_ORIGIN` | Origin yang diizinkan untuk CORS | `http://localhost:5173` |

## Akun Awal (Seed Default)

Saat database kosong, server otomatis membuat akun awal berikut:

| Role | URL Login | Email | Password |
| --- | --- | --- | --- |
| Admin Sekolah | `/login` | `admin@admin.com` | `password` |
| Superadmin | `/login` | `superadmin@admin.com` | `password` |

> **Penting:** Segera ganti password akun default, `JWT_SECRET`, dan `RESET_DATA_PIN` sebelum digunakan di lingkungan produksi. Generate secret acak dengan `openssl rand -hex 32`.

## Pengujian

```bash
cd backend
go test -v ./...
```

Catatan: sebagian test di `internal/app` merupakan integration test yang membutuhkan PostgreSQL lokal (default `postgres://localhost:5432/cbt_test?sslmode=disable`).

## Catatan Keamanan & Rate Limit

- `POST /api/auth/login`: dibatasi `20` request/menit/IP.
- `POST /api/student/login`: dibatasi `60` request/menit/IP (disesuaikan untuk jaringan sekolah/lab dengan IP NAT bersama; jika menjalankan load test k6 dari 1 IP, perhatikan batas ini).
- `POST /api/admin/settings/reset-data`: dibatasi `5` request/menit/IP.
- Pastikan deployment produksi menggunakan **HTTPS** agar cookie `cbt_token` otomatis diset dengan flag `Secure` dan header HSTS aktif.

## Dokumentasi Lainnya

- [Panduan Deploy ke EasyPanel](DEPLOY_EASYPANEL.md)
- [Panduan Pengujian Manual](MANUAL_TESTING.md)
- [Panduan Load Test k6](loadtest/README.md)

## Lisensi

Proyek ini dirilis di bawah lisensi [MIT](LICENSE).
