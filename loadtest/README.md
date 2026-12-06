# Load Testing CBT dengan k6 (500 Siswa Serentak)

Suite ini menguji alur lengkap peserta ujian secara bersamaan:
`Login → Dashboard → Konfirmasi → Start (Token) → Workspace → Sync Batch + Timer Heartbeat → End Exam → Result → Logout`.

Karena sistem CBT membatasi **1 sesi aktif per NISN** (`SESSION_CONFLICT`), skrip memakai **500 akun terpisah** (`LOADTEST_0001` s/d `LOADTEST_0500`) sehingga 1 Virtual User = 1 peserta unik.

---

## 1. Siapkan 500 Data Siswa & Sesi Ujian Dummy

Jalankan dari folder `backend`:

```bash
cd backend
go run ./cmd/loadseed -count 500 -token LOAD50
```

> **Catatan sebelum menjalankan seeder & k6:**
> - Pastikan `APP_MAX_STUDENTS` di environment server kosong (*unlimited*) atau `>= 550`.
> - Pastikan pengaturan **Minimal Waktu Submit** (`enable_min_time_submit`) dimatikan di menu Pengaturan bila ingin menguji submit akhir (`POST /api/student/exams/end`) dalam simulasi cepat.

---

## 2. Jalankan Server Backend

Pastikan backend berjalan (misal lokal port `8080`, atau arahkan `BASE_URL` ke domain VPS/EasyPanel):

```bash
cd backend
go run ./cmd/server
```

---

## 3. Jalankan Load Test k6

### A. Smoke Test (10 siswa dulu)
```bash
k6 run -e VUS=10 -e RAMP_JITTER_SEC=2 loadtest/k6_500_students.js
```

### B. Simulasi Realistis 500 Siswa Serentak (gelombang login 10 detik)
```bash
k6 run loadtest/k6_500_students.js
```

### C. Simulasi Extreme Burst (500 siswa menembak detik ke-0 tanpa jitter)
```bash
k6 run -e RAMP_JITTER_SEC=0 loadtest/k6_500_students.js
```

### D. Uji ke Server VPS / EasyPanel
1. Pastikan container sudah di-deploy ulang dengan image terbaru (berisi `/app/cbt-loadseed`).
2. Di tab **Console** service aplikasi di EasyPanel, siapkan 500 data uji:
   ```sh
   /app/cbt-loadseed -count 500 -token LOAD50
   ```
3. Jalankan `k6` dari MacBook Anda ke domain VPS:
   ```bash
   k6 run -e BASE_URL=https://cbt.domainanda.com -e VUS=500 -e RAMP_JITTER_SEC=15 loadtest/k6_500_students.js
   ```
4. Reset antar uji coba atau bersihkan kembali dari Console EasyPanel:
   ```sh
   /app/cbt-loadseed -reset -token LOAD50
   /app/cbt-loadseed -cleanup
   ```

---

## 4. Reset Antar Uji Coba / Bersihkan Data

- **Reset progres ujian saja** (hapus `grades` & `answers` sesi loadtest agar siap di-run ulang <1 detik):
  ```bash
  cd backend && go run ./cmd/loadseed -reset -token LOAD50
  ```
- **Hapus seluruh data `[LOADTEST]` dari database:**
  ```bash
  cd backend && go run ./cmd/loadseed -cleanup
  ```
