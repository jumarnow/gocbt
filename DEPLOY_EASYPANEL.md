# Panduan Deploy Aplikasi CBT ke EasyPanel (GitHub + Docker)

Panduan ini menjelaskan langkah deploy aplikasi **YUME CBT** (Golang + React JS + PostgreSQL) ke VPS menggunakan **EasyPanel** dengan source dari **GitHub** dan build **Docker** multi-stage.

---

## Arsitektur Deployment

Pada [Dockerfile](Dockerfile), frontend React (`frontend/dist`) dan backend Golang (`cbt-server`) dikemas menjadi **1 container tunggal** yang ringan (~35 MB runtime Alpine) dan melayani:
- `/*` → React SPA dari `FRONTEND_DIST_PATH=/app/frontend_dist`
- `/api/*` → REST API Golang
- `/storage/*` → Gambar soal, logo instansi, tanda tangan kartu, dan template Word

Sehingga di EasyPanel Anda hanya perlu membuat **2 service** dalam 1 project:
1. **Service PostgreSQL** (`postgres`)
2. **Service App** (`cbt-app`) dari GitHub + `Dockerfile`

---

## 1. Persiapan Repository di GitHub

1. Pastikan file sensitif tidak ikut ter-commit (sudah diatur di `.gitignore`, termasuk `backend/.env`, `backend/tmp/`, `frontend/node_modules/`, `backend/storage/questions/*`, `backend/storage/settings/*`).
2. **Base image Go pada `Dockerfile`:**
   - Stage `backend-builder` di [Dockerfile](Dockerfile) sudah menggunakan `FROM golang:alpine` dengan `ENV GOTOOLCHAIN=auto` agar kompatibel dengan versi Go pada `backend/go.mod`.
3. Push seluruh source code ke GitHub (branch `main`):
   ```bash
   git status
   git add .
   git commit -m "chore: ready for easypanel deployment"
   git push -u origin main
   ```

---

## 2. Buat Project & Database PostgreSQL di EasyPanel

1. Login ke dashboard **EasyPanel** di VPS Anda.
2. Klik **+ Create Project**, beri nama misalnya `yume-cbt`.
3. Di dalam project `yume-cbt`, klik **+ Service** → pilih **PostgreSQL** (`postgres:16`):
   - **Service Name:** `postgres`
   - **Database Name:** `cbt`
   - **Username:** `cbt`
   - **Password:** buat password acak yang kuat (misal `cbt_prod_password_kuat`)
4. Klik **Create** dan tunggu status database **Running / Healthy**.
5. Catat connection string internal Docker EasyPanel (tidak perlu expose port `5432` ke publik):
   ```text
   postgres://cbt:PASSWORD_ANDA@yume-cbt_postgres:5432/cbt?sslmode=disable
   ```
   > **Catatan Nama Host Internal EasyPanel:**  
   > Di EasyPanel, hostname internal antar-service dalam 1 project biasanya berformat `$(PROJECT_NAME)_$(SERVICE_NAME)` (contoh: `yume-cbt_postgres`) atau langsung `postgres` tergantung versi EasyPanel Anda. Pastikan cek tab **Environment / Connection** pada service PostgreSQL di EasyPanel dan salin **Internal Connection URL**-nya langsung.

---

## 3. Buat Service Aplikasi (`cbt-app`) dari GitHub + Docker

1. Masih di dalam project yang sama, klik **+ Service** → pilih **App**.
2. Beri nama service, misalnya `cbt-app`.
3. Pada tab **Source**:
   - Pilih **GitHub** (hubungkan akun/GitHub App jika belum terhubung).
   - **Repository:** pilih repo CBT Anda.
   - **Branch:** `main`.
   - **Build Path:** `/` (root repository).
4. Pada tab **Build**:
   - Pilih **Dockerfile**.
   - **Dockerfile Path:** `./Dockerfile` (atau `Dockerfile`).

---

## 4. Konfigurasi Environment Variables

Buka tab **Environment** pada service `cbt-app` dan masukkan variabel sesuai `backend/internal/config/config.go`:

```env
APP_NAME=YUME CBT
APP_PORT=8080
APP_TIMEZONE=Asia/Jakarta
APP_EXPIRED_AT=
APP_MAX_STUDENTS=

# Ganti dengan PIN rahasia untuk fitur Reset Data di menu Pengaturan
RESET_DATA_PIN=12345678

# Gunakan Internal Connection URL dari service PostgreSQL EasyPanel
DATABASE_URL=postgres://cbt:PASSWORD_ANDA@HOST_POSTGRES_INTERNAL:5432/cbt?sslmode=disable
DB_MAX_CONNS=20
DB_MIN_CONNS=2

# Wajib diganti string acak panjang (minimal 32 karakter)
JWT_SECRET=ganti-dengan-random-secret-minimal-32-karakter
JWT_EXPIRES_HOURS=12

STORAGE_PATH=/app/storage
FRONTEND_DIST_PATH=/app/frontend_dist
CORS_ALLOWED_ORIGIN=https://cbt.domainanda.com
```

> [!IMPORTANT]
> - Jangan pernah gunakan `JWT_SECRET` atau `RESET_DATA_PIN` default di production.
> - Generate random secret yang aman di terminal lokal: `openssl rand -hex 32`.
> - Untuk VPS kecil (1–2 vCPU / 1–2 GB RAM), `DB_MAX_CONNS=20` dan `DB_MIN_CONNS=2` sudah optimal. Jika peserta ujian serentak >300 orang, Anda bisa naikkan `DB_MAX_CONNS=40` (pastikan `max_connections` PostgreSQL lebih besar).

---

## 5. Konfigurasi Persistent Storage (Volume)

Agar gambar soal, logo sekolah, dan gambar tanda tangan **tidak hilang saat redeploy**, buka tab **Mounts / Storage** pada service `cbt-app` dan tambahkan 2 mount volume:

| Tipe Mount | Volume Name | Mount Path di Container | Fungsi |
| --- | --- | --- | --- |
| Volume | `cbt_questions` | `/app/storage/questions` | Gambar soal & opsi jawaban |
| Volume | `cbt_settings` | `/app/storage/settings` | Logo sekolah, logo kedua, tanda tangan |

> [!WARNING]
> Disarankan me-mount `/app/storage/questions` dan `/app/storage/settings` secara terpisah (bukan `/app/storage` langsung) agar file template bawaan image di `/app/storage/templates/format-import-soal.docx` tetap tersedia saat container baru di-deploy.

---

## 6. Konfigurasi Domain, Port, & Healthcheck

1. **Ports / Domains (Tab Domains):**
   - Klik **Add Domain**.
   - Masukkan domain/subdomain Anda, misal: `cbt.domainanda.com`.
   - Aktifkan **HTTPS / SSL (Let's Encrypt)** otomatis dari EasyPanel.
   - Set **Container Port:** `8080` (sesuai `EXPOSE 8080` di `Dockerfile` dan `APP_PORT=8080`).
2. **Healthcheck (Opsional, direkomendasikan di Tab Advanced / Deploy):**
   - Path: `/api/health`
   - Port: `8080`
3. **Upload File Besar (Import Word / Gambar):**
   - Jika upload `.docx` atau gambar soal berukuran >1–2 MB terkena `413 Request Entity Too Large` dari reverse proxy EasyPanel, pastikan pengaturan proxy/body limit domain mengizinkan minimal `20M`.

---

## 7. Deploy & Verifikasi Awal

1. Klik **Deploy** pada service `cbt-app` dan pantau tab **Logs** saat proses build 3 stage berjalan (`frontend-builder` → `backend-builder` → Alpine runtime).
2. Saat container pertama kali menyala, backend otomatis menjalankan:
   - `database.Migrate`: membuat seluruh tabel PostgreSQL secara idempoten.
   - `database.SeedDefault`: membuat akun admin default dan baris `settings`.
3. Cek log startup memastikan server berjalan di port `8080` tanpa error koneksi PostgreSQL.
4. Buka `https://cbt.domainanda.com`:
   - Uji endpoint health: `https://cbt.domainanda.com/api/health`
   - Login backoffice via `https://cbt.domainanda.com/login` dengan akun awal:
     - **Email:** `admin@admin.com`
     - **Password:** `password`
5. **Segera ganti password admin** melalui menu **Dropdown Pengguna Kanan Atas → Profil Saya** setelah login pertama kali!

### (Opsional) Mengisi Data Dummy Master & Soal

Jika ingin langsung mengisi data contoh (5 mapel, 6 kelas, 4 guru, 18 peserta, dan 20 soal dari seluruh 6 tipe), buka tab **Console** pada service `cbt-app` di EasyPanel lalu jalankan:
```sh
/app/cbt-seed
```
Perintah ini **idempoten** (aman dijalankan ulang tanpa menduplikasi data yang sudah ada) dan otomatis membaca `DATABASE_URL` dari environment container.

---

## 8. Auto-Deploy Saat Push ke GitHub

Agar setiap `git push origin main` otomatis men-deploy versi terbaru ke EasyPanel:
1. Di service `cbt-app` EasyPanel, buka tab **Deploy / Source**.
2. Aktifkan **Auto Deploy** (atau salin **Deploy Webhook URL** dari EasyPanel lalu pasang di **GitHub Repository → Settings → Webhooks** dengan event `Just the push event`).

---

## 9. Backup Database & Troubleshooting Singkat

- **Backup Database PostgreSQL (via console VPS / container):**
  ```bash
  docker exec -t NAMA_CONTAINER_POSTGRES pg_dump -U cbt -d cbt > backup_cbt_$(date +%F).sql
  ```
- **Error `database connect error` di log:**
  - Cek kembali `DATABASE_URL` — pastikan hostname PostgreSQL menggunakan internal host EasyPanel (`yume-cbt_postgres` / sesuai tab Environment service Postgres), bukan `localhost`.
- **Error build Go version mismatch (`go.mod requires go >= 1.27`):**
  - Pastikan base image stage `backend-builder` di `Dockerfile` menggunakan versi Go yang sesuai (`FROM golang:alpine` atau tag Go ≥ versi di `backend/go.mod`).
- **Tampilan lama masih muncul setelah deploy:**
  - Hard refresh browser (`Ctrl + Shift + R` / `Cmd + Shift + R`) atau cek hash file JS/CSS di `dist/assets/`.
