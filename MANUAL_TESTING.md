# Panduan Tes Manual di Browser (YUME CBT)

Panduan ini berisi langkah demi langkah pengujian manual di browser (disarankan Google Chrome atau Microsoft Edge) untuk memverifikasi halaman **Login Peserta** (`/`), **Login Backoffice** (`/login`), **Dashboard Siswa** (`/student/dashboard`), serta **Panel Admin** (`/admin/*`).

---

## 1. Persiapan Sebelum Pengujian

1. **Pastikan PostgreSQL berjalan** dan file konfigurasi `backend/.env` sudah terisi (lihat `backend/.env.example`).
2. **Jalankan ulang Backend Go** (wajib agar perubahan field `questions_count` pada `/api/student/dashboard` ikut aktif):
   ```bash
   cd backend
   go run ./cmd/server
   ```
   Pastikan muncul log: `CBT Go Backend listening on :8080 (Postgres)`.
3. **Jalankan Frontend Vite**:
   ```bash
   cd frontend
   npm run dev
   ```
   Buka URL `http://localhost:5173` di browser.
4. **Siapkan Chrome DevTools** (`F12` atau `Cmd+Option+I` di macOS):
   - Buka tab **Console** untuk memastikan tidak ada JavaScript runtime error atau warning React yang tidak terduga.
   - Buka tab **Network** untuk memeriksa status HTTP (`200`) aset gambar dan respons API.
   - Siapkan **Device Toolbar** (`Cmd+Shift+M` di macOS / `Ctrl+Shift+M` di Windows) untuk menguji tiga ukuran layar:
     - **Desktop:** `1280 × 800`
     - **Tablet:** `768 × 1024`
     - **Mobile:** `375 × 812`
5. **Siapkan akun uji**:
   - **Akun Admin default (jika DB baru di-seed):** Email `admin@admin.com`, Password `password`.
   - **Akun Siswa:** gunakan NISN dan password siswa yang terdaftar di database (atau buat/cek melalui menu **Data Siswa** di Panel Admin `/login`), lalu pastikan siswa tersebut sudah di-enroll ke minimal satu sesi ujian untuk menguji seluruh state dashboard.

---

## 2. Tes Halaman Login Peserta (`/`)

Buka `http://localhost:5173/` dalam kondisi belum login.

### 2.1 Tampilan Visual & Aset
1. Pada viewport **Desktop (`1280 × 800`)**, periksa kolom kiri berwarna navy (`#1E2A5E`):
   - **Yang harus terlihat:** foto latar meja belajar & laptop tampil halus di balik overlay scrim navy; logo sekolah/aplikasi, nama instansi, deskripsi, dan 3 poin **Sebelum Memulai Ujian** seluruhnya tajam dan mudah dibaca.
2. Pada tab **Network**, pastikan aset berikut dimuat dengan status `200` atau `304`:
   - `/login-bg-student.webp`
   - `/logo_yume.png` (atau logo instansi di `/storage/settings/...`)
3. Periksa judul tab browser: tertulis `Masuk Peserta - <Nama Aplikasi>`.

### 2.2 Pengalih Portal (Portal Switcher)
1. Periksa dua tab switcher di atas form: **Peserta Ujian** dan **Admin & Guru**.
2. Pastikan tab **Peserta Ujian** terlihat aktif (latar putih).
3. Tekan `Tab` di keyboard hingga fokus berada pada link **Admin & Guru**, lalu tekan `Enter`:
   - Halaman berpindah ke `/login`.
4. Klik kembali **Peserta Ujian** untuk kembali ke `/`.

### 2.3 Validasi Form, Show/Hide Password, dan Caps Lock
1. **Submit kosong:** Klik tombol **Masuk ke Ruang Ujian** tanpa mengisi apa pun.
   - **Hasil yang diharapkan:** Muncul pesan inline `NISN atau Nomor Peserta wajib diisi.` dan `Password wajib diisi.`, border kedua input menjadi merah, dan fokus otomatis berpindah ke input **NISN / Nomor Peserta**.
2. **Submit hanya spasi:** Isi NISN dengan spasi saja (`   `) lalu klik **Masuk ke Ruang Ujian**.
   - **Hasil yang diharapkan:** Tetap muncul pesan `NISN atau Nomor Peserta wajib diisi.`.
3. **Show/Hide Password:**
   - Ketik `tes12345` pada kolom **Password**. Pastikan karakter tampil sebagai titik/masking (`type="password"`).
   - Klik ikon mata di sisi kanan kolom **Password**.
   - **Hasil yang diharapkan:** Teks `tes12345` terlihat jelas, ikon berubah menjadi mata tercoret, dan tombol tetap mudah ditekan dengan jarak yang nyaman dari teks.
   - Klik lagi ikon mata tersebut: teks kembali tersembunyi.
4. **Indikator Caps Lock:**
   - Aktifkan tombol **Caps Lock** di keyboard lalu tekan satu tombol huruf di dalam kolom **Password**.
   - **Hasil yang diharapkan:** Muncul peringatan `Caps Lock sedang aktif.` di bawah kolom password.
   - Matikan **Caps Lock** dan tekan tombol lain (atau klik di luar input): peringatan hilang.
5. **Kredensial Salah:**
   - Isi NISN sembarang (misal `000000`) dan password salah, lalu klik **Masuk ke Ruang Ujian**.
   - **Hasil yang diharapkan:** Tombol sempat berubah menjadi `Memverifikasi...` dalam kondisi disabled, kemudian muncul banner merah bertuliskan **Gagal Masuk** beserta pesan error dari server (`NISN atau Password salah.`), kolom password dikosongkan, dan fokus kursor kembali ke kolom password agar bisa langsung mengetik ulang.

### 2.4 Simulasi Notifikasi Sesi Diakhiri (Multi-Device Kick)
1. Buka tab **Console** di DevTools, jalankan:
   ```js
   localStorage.setItem('cbt_session_kicked', 'Akun Anda telah login di perangkat lain.');
   location.reload();
   ```
2. **Hasil yang diharapkan:** Muncul banner peringatan kuning bertuliskan **Sesi Diakhiri** dan pesan `Akun Anda telah login di perangkat lain.`. Jika halaman di-reload lagi, banner tersebut tidak muncul ulang.

### 2.5 Navigasi Keyboard & Responsivitas Login Peserta
1. Tekan `Tab` berurutan dari input **NISN / Nomor Peserta** -> input **Password** -> tombol **Tampilkan/Sembunyikan password** -> tombol **Masuk ke Ruang Ujian**.
   - **Hasil yang diharapkan:** Setiap elemen menampilkan ring fokus biru yang tegas dan tidak ada elemen yang terlewati.
2. Ubah viewport ke **Tablet (`768 × 1024`)** dan **Mobile (`375 × 812`)**:
   - **Hasil yang diharapkan:**
     - Kolom kiri disembunyikan; muncul header ringkas di atas dengan logo dan nama aplikasi.
     - Form login langsung terlihat di bagian atas layar tanpa perlu scroll.
     - Placeholder `Masukkan password` tidak terpotong di sebelah kiri ikon mata.
     - Tidak ada scroll horizontal (`scrollWidth <= innerWidth`).
     - Di bawah kartu form terdapat panel lipat **Panduan sebelum memulai ujian**. Klik untuk membuka 3 aturan ujian, lalu klik lagi untuk menutupnya.

---

## 3. Tes Halaman Login Admin & Guru (`/login`)

Buka `http://localhost:5173/login`.

1. **Tampilan Desktop (`1280 × 800`):**
   - Pastikan panel kiri berwarna slate gelap (`#0F172A`) dengan foto latar perpustakaan (`/login-bg-staff.webp` status `200`) di balik scrim, judul **Portal Admin & Guru**, dan 4 poin daftar **Ruang Kerja Panel Admin & Guru**.
   - Judul tab browser terbaca `Login Backoffice - <Nama Aplikasi>`.
2. **Validasi Email:**
   - Isi kolom **Email** dengan `bukan-email`, isi password bebas, lalu klik **Masuk ke Panel**.
   - **Hasil yang diharapkan:** Muncul pesan inline `Format email tidak valid.` dan fokus berpindah ke kolom Email.
3. **Show/Hide Password & Caps Lock:**
   - Uji klik tombol mata pada kolom password serta aktifkan **Caps Lock** untuk memastikan perilaku sama konsistennya dengan halaman login siswa.
4. **Login Staff Valid:**
   - Masukkan email dan password Admin/Guru yang valid (misal `admin@admin.com` / `password`), klik **Masuk ke Panel**.
   - **Hasil yang diharapkan:** Toast sukses muncul dan halaman diarahkan ke `/admin/dashboard` atau `/guru/dashboard`.
   - Setelah memeriksa, klik **Logout** dari menu backoffice agar sesi bersih sebelum menguji sisi siswa.

---

## 4. Tes Halaman Dashboard Siswa (`/student/dashboard`)

Login dari `/` menggunakan akun siswa yang valid agar diarahkan otomatis ke `/student/dashboard`.

### 4.1 Pemeriksaan API `questions_count` di DevTools
1. Sebelum atau sesudah login, buka tab **Network** -> filter `dashboard`.
2. Klik request `GET /api/student/dashboard` -> buka sub-tab **Response** (atau **Preview**).
3. **Yang harus diperiksa:**
   - Status HTTP `200`.
   - Setiap item di array `data` memiliki properti `exam.questions_count` berupa angka bulat (jumlah soal pada paket ujian tersebut).

### 4.2 Topbar Navy (`StudentLayout`)
1. Periksa header atas berwarna navy penuh (`#1E2A5E`):
   - **Kiri:** Logo dan nama aplikasi/sekolah (`appName`). Mengklik area logo/nama akan tetap mengarah ke `/student/dashboard`.
   - **Kanan:** Nama lengkap siswa, baris kedua `NISN <nomor>`, dan tombol **Keluar** bergaris tepi putih halus.
2. Pada viewport **Mobile (`375 × 812`)**:
   - **Hasil yang diharapkan:** Nama siswa yang panjang terpotong rapi dengan elipsis (`...`), nomor NISN tetap terbaca utuh, tombol **Keluar** tetap memiliki area klik nyaman (`>= 44px`), dan topbar tidak melebar keluar layar.

### 4.3 Greeting & Hero Ujian Aktif
1. Periksa teks judul `<h1>` di bawah topbar:
   - Jika ada ujian yang sedang berlangsung atau jendela waktunya terbuka: tertulis `Halo, <NamaDepan>. Ada <N> ujian yang bisa dikerjakan.`
   - Di bawahnya tertulis tanggal hari ini dalam format Indonesia (contoh: `Rabu, 16 Desember 2026`).
2. Jika ada ujian aktif (**Sedang berlangsung** atau **Sedang dikerjakan**), periksa banner biru cobalt (`#1D4ED8`):
   - Baris atas: `Sedang berlangsung` (atau `Sedang dikerjakan` jika siswa sudah sempat memulai ujian).
   - Judul besar: nama mapel / judul ujian (tidak menduplikasi teks jika nama mapel dan judul ujian sama).
   - Baris metadata: `<N> soal, <M> menit. Ditutup hari ini pukul <HH.mm>` (atau `Ditutup besok...` / `Ditutup <tgl>...`). Jika ujian memiliki 0 soal, bagian `soal` otomatis tidak ditampilkan.
   - Tombol CTA kuning di kanan (atau di bawah pada mobile): bertuliskan **Mulai ujian** (atau **Lanjutkan ujian**).
3. Klik tombol **Mulai ujian** / **Lanjutkan ujian**:
   - **Hasil yang diharapkan:** Halaman berpindah ke `/student/exams/<id>/confirm`. Uji klik kembali ke dashboard setelah selesai memeriksa.

### 4.4 Kartu Jadwal Berikutnya, Riwayat Ujian, dan Sebelum Mulai
Pada **Desktop (`1280 × 800`)**, pastikan tata letak terbagi dua kolom (`8` kolom kiri, `4` kolom kanan):

1. **Kartu `Jadwal berikutnya` (kiri atas):**
   - Berisi daftar ujian yang `start_time`-nya belum dimulai.
   - Tiap baris menampilkan judul mapel/ujian, jadwal (`Hari, Tgl Bln, Jam, Durasi menit, N soal`), dan label waktu relatif di kanan (`Hari ini`, `Besok`, atau `<N> hari lagi`).
   - Jika tidak ada jadwal mendatang, tertulis `Tidak ada jadwal ujian mendatang.`.
2. **Kartu `Riwayat ujian` (kiri bawah):**
   - Berisi daftar ujian yang sudah selesai dikerjakan atau sudah lewat `end_time`.
   - **Jika siswa sudah menyelesaikan ujian:**
     - Muncul tombol **Lihat hasil** yang mengarah ke `/student/exams/<id>/result` (dan halaman hasil tetap memakai topbar navy `StudentLayout` yang sama).
     - Jika pengaturan ujian menampilkan nilai (`show_answer = 'Y'`), muncul badge hijau `Nilai <angka>`.
     - Jika ada soal isian/uraian yang belum dikoreksi guru, muncul badge kuning `Menunggu koreksi`.
   - **Jika waktu sesi sudah habis tanpa dikerjakan:** muncul pill abu-abu `Sesi berakhir`.
3. **Kartu `Sebelum mulai` (kanan):**
   - Menampilkan 4 poin panduan persiapan ujian.
   - Pada **Tablet (`768 × 1024`)** dan **Mobile (`375 × 812`)**, kartu ini otomatis berpindah ke bawah kolom jadwal/riwayat tanpa tumpang tindih atau scroll horizontal.

### 4.5 Uji State Khusus (Error, Loading, Blokir, Kosong, Zoom, Logout)
1. **Loading Skeleton:**
   - Di DevTools tab **Network**, ubah throttling ke **Slow 3G**, lalu refresh `/student/dashboard`.
   - **Hasil yang diharapkan:** Terlihat kerangka skeleton abu-abu/biru lembut berbentuk header, hero banner, dan dua kolom kartu sebelum data tampil. Kembalikan throttling ke **No throttling**.
2. **Error State & Muat Ulang:**
   - Di DevTools tab **Network**, ubah throttling ke **Offline**, lalu refresh `/student/dashboard` (atau picu refetch).
   - **Hasil yang diharapkan:** Muncul banner merah **Gagal memuat jadwal ujian** beserta tombol **Muat Ulang**.
   - Kembalikan ke **No throttling** lalu klik **Muat Ulang**: dashboard kembali memuat data normal.
3. **Ujian Diblokir (opsional jika ada data terblokir):**
   - Jika akun siswa diblokir pada suatu sesi, pastikan muncul kartu peringatan merah `<Judul Ujian> diblokir` dengan badge **Menunggu Buka Blokir** di atas daftar jadwal.
4. **Akun Tanpa Jadwal Ujian (opsional):**
   - Jika login dengan akun siswa yang belum di-enroll ke ujian mana pun, judul sapaan tertulis `Halo, <NamaDepan>. Belum ada ujian yang dijadwalkan.` dan kolom kiri menampilkan kartu **Belum Ada Jadwal Ujian**.
5. **Zoom 200%:**
   - Atur zoom browser ke `200%` pada layar desktop atau mobile. Pastikan tidak ada teks yang terpotong dan tombol tetap bisa diklik.
6. **Tombol Keluar:**
   - Klik tombol **Keluar** pada topbar kanan atas.
   - **Hasil yang diharapkan:** Token dihapus dan browser diarahkan kembali ke `/`. Jika mengetik manual `/student/dashboard` di address bar setelah logout, sistem otomatis mengembalikan ke `/`.

---

## 5. Tes Halaman Panel Admin (`/admin/*`)

Login melalui `/login` menggunakan akun Admin yang valid (default seed: `admin@admin.com` / `password`), lalu pastikan diarahkan ke `/admin/dashboard`.

### 5.1 Navigasi Sidebar, Topbar, Profil, dan Proteksi Rute
1. **Sidebar Desktop (`1280 × 800`):**
   - Pastikan seluruh grup menu tampil lengkap di sidebar kiri:
     - `Dashboard` (`/admin/dashboard`)
     - **Master Data:** `Mata Pelajaran` (`/admin/lessons`), `Kelas` (`/admin/classrooms`), `Guru` (`/admin/users`), `Data Peserta` (`/admin/students`)
     - **Pelaksanaan Ujian:** `Bank Soal` (`/admin/questions`), `Paket Ujian` (`/admin/exams`), `Sesi Ujian` (`/admin/sessions`), `Live Monitoring` (`/admin/monitoring`)
     - **Laporan & Sistem:** `Laporan Hasil` (`/admin/reports`), `Cetak Kartu` (`/admin/print-cards`), `Pengaturan` (`/admin/settings`)
2. **Menu Mobile (`375 × 812`):**
   - Pastikan sidebar tersembunyi di layar kecil dan muncul tombol menu garis tiga di pojok kiri atas header.
   - Klik tombol tersebut: drawer sidebar terbuka dengan backdrop gelap; klik tombol silang (`X`) atau klik salah satu menu untuk menutup drawer kembali.
3. **Dropdown Pengguna & Profil (`/admin/profile`):**
   - Klik nama/avatar pengguna di kanan atas header. Pastikan menu dropdown terbuka menampilkan nama, email, **Profil Saya**, dan **Logout**.
   - Tekan `Escape` (atau klik di luar menu) untuk memastikan dropdown tertutup.
   - Buka menu **Profil Saya** (`/admin/profile`), uji ubah nama/email lalu klik **Simpan Perubahan** (pastikan muncul notifikasi toast sukses; kosongkan password baru jika tidak ingin mengganti).
4. **Proteksi Role (Opsional jika ada akun Guru):**
   - Jika login sebagai akun ber-role `guru`, coba akses manual URL `/admin/settings` atau `/admin/users`: pastikan sistem mengarahkan kembali ke `/guru/dashboard`.

### 5.2 Dashboard Admin (`/admin/dashboard`)
1. Pastikan judul halaman `Dashboard Admin` tampil beserta 4 kartu ringkasan metrik dan grafik distribusi nilai tanpa error console.
2. Periksa tabel **Sesi Ujian Berjalan (Live)**: jika ada sesi aktif, pastikan token, jumlah peserta, badge `Live`, dan tautan **Monitor** menuju `/admin/monitoring?session=<id>` berfungsi.
3. Periksa panel **Aksi Cepat**: klik tombol `+ Tambah Soal Baru`, `+ Kelola Paket Ujian`, `+ Kelola Sesi & Token`, dan `+ Laporan & Koreksi Nilai` untuk memastikan rute tujuannya valid.
4. Periksa info **Kuota Peserta** dan **Masa Aktif** lisensi di bagian bawah panel **Aksi Cepat**.

### 5.3 Master Data (`/admin/lessons`, `/admin/classrooms`, `/admin/users`, `/admin/students`)
1. **Mata Pelajaran (`/admin/lessons`):**
   - Klik **Tambah Mapel**, isi nama mata pelajaran uji, klik **Simpan**. Pastikan data muncul di tabel.
   - Uji tombol **Edit** dan **Hapus** pada data uji tersebut.
2. **Kelas (`/admin/classrooms`):**
   - Klik **Tambah Kelas**, isi nama kelas uji, klik **Simpan**, lalu uji **Edit** dan **Hapus**.
3. **Manajemen Guru (`/admin/users`):**
   - Klik **Tambah Guru**, isi nama, email, password, dan mata pelajaran yang diampu, lalu klik **Simpan**. Uji pencarian dan **Edit**/**Hapus** pada data uji.
4. **Data Peserta / Siswa (`/admin/students`):**
   - Uji kolom pencarian `Cari nama atau NISN...`, dropdown filter `Semua Kelas`, dropdown jumlah baris per halaman (`20/25/50/100`), dan pagination.
   - Klik **Tambah Siswa**, buat satu akun siswa uji (misal NISN `9990001`), simpan, lalu pastikan siswa muncul di tabel dan bisa dipakai login di `/`.
   - Klik **Import Excel** untuk memastikan modal upload terbuka dan dapat ditutup kembali. Jika `max_students` aktif dan kuota penuh, pastikan tombol **Tambah Siswa** & **Import Excel** dalam kondisi disabled dengan banner kuota penuh.

### 5.4 Pelaksanaan Ujian (Bank Soal, Paket Ujian, Sesi Ujian, Live Monitoring)
1. **Bank Soal (`/admin/questions`, `/admin/questions/create`, `/admin/questions/:id/edit`):**
   - Uji filter dan tombol **Reset Filter**.
   - Uji membuka modal **Import Excel** dan **Import Word** (pastikan modal bisa dibuka dan ditutup).
   - Klik **Tambah Soal** (`/admin/questions/create`), buat 1 soal uji (misal Pilihan Ganda), klik **Preview Tampilan Soal (Siswa)** untuk memeriksa modal preview, lalu klik **Simpan Soal** (atau **Simpan & Tambah Soal Lagi**).
   - Buka **Edit** pada soal tersebut (`/admin/questions/:id/edit`), ubah teks, dan simpan ulang.
2. **Paket Ujian (`/admin/exams`, `/admin/exams/:id`):**
   - Klik **Buat Paket Ujian**, pilih mapel, durasi (menit), dan pengaturan acak/tampilkan nilai, lalu klik **Simpan**.
   - Klik aksi **Kelola Soal Ujian** menuju `/admin/exams/:id`:
     - Uji tombol **Tambah Soal Acak** dan **Pilih Soal Manual** untuk memasukkan soal ke paket ujian.
     - Pastikan jumlah soal di paket ujian bertambah, lalu uji melepas satu soal (`Lepas dari ujian`).
3. **Sesi Ujian & Token (`/admin/sessions`, `/admin/sessions/:id/enroll`):**
   - Klik **Buat Sesi Ujian**, hubungkan dengan paket ujian, atur `start_time` dan `end_time` (buat satu sesi yang sedang aktif sekarang dan satu sesi untuk jadwal besok agar bisa sekalian diuji di `/student/dashboard`), lalu klik **Simpan**.
   - Pada tabel sesi, uji tombol **Salin token** (muncul toast `Token disalin!`) dan **Generate token baru**.
   - Buka halaman enroll peserta (`/admin/sessions/:id/enroll`), klik **Tambah Peserta (Enroll)**, dan daftarkan siswa uji ke sesi tersebut.
4. **Live Monitoring (`/admin/monitoring`):**
   - Pilih sesi ujian aktif dari dropdown.
   - Saat siswa uji login dan mulai mengerjakan ujian, pastikan status peserta tampil secara live.
   - Uji tombol aksi bila tersedia pada peserta aktif/terblokir: **Buka Blokir**, **Force Finalize**, dan **Reset Login Perangkat**.

### 5.5 Laporan Hasil, Cetak Kartu, dan Pengaturan
1. **Laporan Hasil (`/admin/reports`, `/admin/reports/:id`, `/admin/reports/:id/analyze/:studentId`):**
   - Pada `/admin/reports`, uji filter mata pelajaran, kelas, dan status (`Berlangsung` / `Selesai`).
   - Buka detail laporan (`/admin/reports/:id`), periksa 4 kartu statistik (termasuk `Total Peserta`, `Rata-rata Nilai`), filter kelas, dan klik **Export Excel** untuk memastikan file `.xlsx` terunduh tanpa error.
   - Buka halaman analisis/koreksi siswa (`/admin/reports/:id/analyze/:studentId`) jika ada peserta yang sudah mengumpulkan jawaban.
2. **Cetak Kartu Peserta (`/admin/print-cards`):**
   - Pilih kelas/peserta, klik **Simpan Desain Kartu** jika mengubah konfigurasi kartu (atau **Reset** untuk mengembalikan), lalu klik **Preview** untuk memastikan modal **Preview Cetak** dan tombol **Cetak Sekarang** tampil rapi (atau klik **Cetak (<N> Kartu)** untuk mencetak langsung).
3. **Pengaturan Aplikasi (`/admin/settings`):**
   - Ubah **Nama Aplikasi / Sekolah** atau unggah **Logo Aplikasi** uji, lalu klik **Simpan Pengaturan**.
   - Buka tab baru ke `/` dan `/student/dashboard`: pastikan nama instansi dan logo baru langsung terpakai di halaman login dan topbar siswa.
   - Uji toggle checkbox aturan ujian (**Aktifkan Waktu Minimal Selesai Ujian**, **Blokir Otomatis Jika Siswa Meninggalkan Halaman Ujian (Anti-Cheat)**, **Auto-Refresh Token Sesi Berkala**) dan klik **Simpan Pengaturan**.
   - **Peringatan Zona Berbahaya:** Jangan klik **Ya, Reset Semua Data** di modal **Konfirmasi Reset Data Akademik** pada database berisi data nyata/produksi (hanya uji alur buka-tutup modal atau test PIN salah di lingkungan dummy/staging).

---

## 6. Daftar Periksa Cepat (Checklist QA)

- [ ] Backend dijalankan ulang dan `GET /api/student/dashboard` mengembalikan `questions_count`.
- [ ] Login Peserta (`/`) tampil rapi di desktop (`1280×800`), tablet (`768×1024`), dan mobile (`375×812`) tanpa scroll horizontal.
- [ ] Login Backoffice (`/login`) tampil rapi dengan foto latar perpustakaan dan portal switcher berfungsi dua arah.
- [ ] Tombol Show/Hide password berfungsi pada `/` dan `/login` serta mudah ditekan di layar sentuh.
- [ ] Peringatan `Caps Lock sedang aktif.` muncul saat Caps Lock aktif.
- [ ] Validasi input kosong, format email salah, dan error server (`401`) tampil jelas dan mengarahkan fokus ke field terkait.
- [ ] Dashboard siswa (`/student/dashboard`) menampilkan topbar navy, greeting + tanggal, banner ujian aktif + tombol **Mulai ujian**/**Lanjutkan ujian**, **Jadwal berikutnya**, **Riwayat ujian**, dan **Sebelum mulai**.
- [ ] Navigasi ke konfirmasi ujian, hasil ujian, dan tombol **Keluar** di sisi siswa bekerja tanpa console error.
- [ ] Panel Admin (`/admin/dashboard` hingga `/admin/settings`) dapat diakses sesuai role, seluruh CRUD Master Data, Bank Soal, Paket & Sesi Ujian, Token, Live Monitoring, Laporan/Export Excel, Cetak Kartu, dan Pengaturan berjalan tanpa console error.
