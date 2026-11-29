# SiapKonsul
> Sistem Antrean dan Booking Bimbingan Akademik Dosen

---

## 📌 Informasi Kelompok
- **Nomor Kelompok:** A4
- **Shift Praktikum:** A

---

## 👥 Anggota Kelompok

| No | Nama Lengkap | NIM | Shift Awal | Shift Akhir | Jobdesk / Kontribusi | Link Video Penjelasan |
|---|---|---|---|---|---|---|
| 1 | Muhammad Faizal Khabibi | H1H024003 | A | A | CRUD Dosen; API `/api/dosen`; halaman Dosen (`#/dosen`) | [VIDEO PENJELASAN CRUD DOSEN](https://youtu.be/IHt5KmBrsAc) |
| 2 | Kaira Meilasya Nayada | H1H024020 | Belum diisi | Belum diisi | CRUD Booking dan catatan; API `/api/bookings`; halaman Booking (`#/bookings`) dan Dashboard | https://youtu.be/sktojfGUAIk |
| 3 | Bahtiar Rizqi Efendy | H1H024006 | C | A | CRUD Slot; API `/api/slots`; halaman Slot (`#/slots`) | [VIDEO PENJELASAN CRUD SLOT](https://youtu.be/JOUSySvi104) |

**Kontribusi bersama:** Autentikasi, integrasi frontend-backend, deployment, konfigurasi, dan dokumentasi README.

> Setiap anggota wajib melakukan commit menggunakan akun GitHub masing-masing sesuai jobdesk dan menjelaskan kode yang dikerjakan dalam video demonstrasi.

---

## 📖 Deskripsi Aplikasi

SiapKonsul merupakan aplikasi berbasis web untuk membantu mahasiswa melakukan booking jadwal bimbingan akademik dengan dosen secara lebih terstruktur. Aplikasi ini dikembangkan untuk mengatasi kesulitan mahasiswa dalam mengetahui ketersediaan jadwal dosen, antrean bimbingan yang masih dilakukan secara langsung di depan ruangan, serta catatan hasil bimbingan yang berisiko hilang atau tidak terdokumentasi.

Melalui SiapKonsul, dosen dapat membuat slot bimbingan dengan waktu dan kuota tertentu. Mahasiswa kemudian dapat melihat slot yang tersedia, memilih jadwal, dan mengajukan booking untuk memperoleh nomor antrean secara otomatis. Booking tersebut perlu disetujui oleh dosen sebelum bimbingan dilaksanakan. Setelah sesi bimbingan selesai, dosen dapat menuliskan catatan hasil bimbingan yang tersimpan di dalam sistem dan mengubah status booking menjadi selesai.

Aplikasi ini memiliki tiga role utama, yaitu **admin**, **dosen**, dan **mahasiswa**, dengan hak akses yang disesuaikan berdasarkan tanggung jawab masing-masing pengguna.

---

## ⚙️ Penjelasan Teknis

### 1. Teknologi (Tech Stack)

- **Backend:** Go 1.26.0 dan Fiber v3
- **ORM:** GORM
- **Validasi:** `go-playground/validator/v10`
- **Autentikasi:** JWT menggunakan `golang-jwt/jwt/v5`
- **Password Hashing:** bcrypt
- **Database Lokal / Testing:** SQLite menggunakan `github.com/glebarez/sqlite` (pure-Go, tanpa CGO)
- **Database Produksi:** PostgreSQL atau MySQL melalui konfigurasi environment
- **Frontend:** HTML, CSS, dan Vanilla JavaScript
- **Arsitektur Frontend:** Single Page Application (SPA) pada folder `frontend/`
- **Deployment Backend:** Render atau Docker
- **Database Produksi:** Neon, Supabase, atau Render PostgreSQL
- **Deployment Frontend:** Vercel

### 2. Fitur Utama & Modul

- **Autentikasi dan Otorisasi**
  - Registrasi akun mahasiswa dan login menggunakan JWT.
  - Role pengguna terdiri dari `admin`, `dosen`, dan `mahasiswa`.
  - Password disimpan dalam bentuk hash menggunakan bcrypt.
  - Middleware membatasi akses berdasarkan role dan kepemilikan data.
  - Registrasi publik selalu membuat akun dengan role `mahasiswa`.

- **Modul Dosen**
  - Admin dapat menambah, melihat, mengubah, dan menghapus data dosen.
  - Admin dapat membuat akun login dosen baru melalui data `email` dan `password` opsional.
  - Daftar dosen mendukung pencarian dan pagination.
  - Data dosen yang masih memiliki slot tidak dapat dihapus dan akan menghasilkan respons `409 Conflict`.

- **Modul Slot Bimbingan**
  - Dosen dan admin dapat membuat slot bimbingan.
  - Slot memiliki informasi dosen, tanggal, jam, kuota, dan status buka/tutup.
  - Validasi mencakup tanggal, format jam `HH:MM`, kuota 1–50, dan status slot.
  - Dosen hanya dapat mengubah atau menghapus slot miliknya.
  - Slot yang masih memiliki booking aktif tidak dapat dihapus.

- **Modul Booking dan Antrean**
  - Mahasiswa dapat memilih slot dan mengajukan booking.
  - Nomor antrean dibuat otomatis berdasarkan nomor antrean terbesar pada slot terkait.
  - Proses booking menggunakan transaksi database dan mengurangi kuota slot.
  - Mahasiswa dapat mengubah topik atau deskripsi selama booking masih berstatus `menunggu`.
  - Dosen pemilik slot dapat menyetujui atau menolak booking.
  - Booking dapat dibatalkan sesuai aturan status dan hak akses.
  - Kuota slot dikembalikan satu kali ketika booking dibatalkan.

- **Modul Catatan Hasil Bimbingan**
  - Dosen pemilik slot dapat menuliskan catatan hasil bimbingan.
  - Catatan hanya dapat ditulis ketika booking berstatus `disetujui`.
  - Setelah catatan disimpan, status booking otomatis berubah menjadi `selesai`.
  - Catatan tersimpan pada data booking sehingga dapat didokumentasikan kembali.

- **Dashboard dan Antarmuka**
  - Dashboard menampilkan informasi booking.
  - Halaman utama aplikasi terdiri dari Login, Register, Profil, Dosen, Slot, dan Booking.
  - Frontend menggunakan Vanilla JavaScript dengan navigasi SPA berbasis hash route.

- **Pencarian dan Pagination**
  - Daftar dosen mendukung parameter pencarian dan pagination.
  - Daftar slot mendukung filter tanggal, status, dosen, pencarian, dan pagination.
  - Daftar booking mendukung filter status dan pagination serta menyesuaikan data berdasarkan role pengguna.

### 3. Skema Data Singkat

Gambaran relasi data berdasarkan modul aplikasi:

- `users` menyimpan akun pengguna beserta role `admin`, `dosen`, atau `mahasiswa`.
- `users` terhubung dengan data `dosen` untuk akun pengguna yang berperan sebagai dosen.
- `dosen` (1 : N) `slots` — satu dosen dapat memiliki beberapa slot bimbingan.
- `slots` (1 : N) `bookings` — satu slot dapat menerima beberapa booking sesuai kuota.
- `users` dengan role mahasiswa (1 : N) `bookings` — satu mahasiswa dapat membuat beberapa booking.
- `bookings` menyimpan topik, deskripsi, nomor antrean, status, dan catatan hasil bimbingan.

---

## 🚀 Panduan Instalasi Lokal

### 1. Persiapan Backend

Pastikan Go 1.26.0 telah terpasang. Kemudian jalankan perintah berikut dari terminal:

```bash
# Clone repository
git clone <URL_REPOSITORY>
cd <NAMA_FOLDER>

# Masuk ke folder backend
cd backend

# Salin konfigurasi environment
cp .env.example .env

# Edit backend/.env dan isi JWT_SECRET
# Gunakan string acak minimal 32 karakter.
# Contoh membuat secret di Linux/macOS:
openssl rand -hex 32

# Unduh dan rapikan dependensi
go mod tidy

# Jalankan backend
go run ./cmd/api
```

Backend berjalan pada:

```text
http://localhost:3000
```

Periksa status API melalui endpoint:

```text
http://localhost:3000/api/status
```

### 2. Menjalankan Frontend

Buka terminal baru, lalu jalankan:

```bash
# Masuk ke folder frontend dari root repository
cd frontend

# Pastikan frontend/config.js berisi:
# window.API_URL = window.API_URL || "http://localhost:3000";

# Jalankan static server
npx serve . -l 5173
```

Buka aplikasi melalui:

```text
http://localhost:5173
```

### 3. Pengujian dan Pemeriksaan Kualitas Kode

Jalankan pemeriksaan backend:

```bash
cd backend

go build ./...
go vet ./...
go test ./...
```

Jalankan pemeriksaan sintaks JavaScript:

```bash
cd frontend
node --check app.js
```

---

## 🔐 Akun Uji (Seeder Otomatis)

Ketika database masih kosong, backend secara otomatis membuat tiga akun demo, dua data dosen, dan dua slot contoh.

| Role | Email | Password |
|---|---|---|
| Admin | `admin@siapkonsul.id` | `admin123` |
| Dosen | `dosen@siapkonsul.id` | `dosen123` |
| Mahasiswa | `mhs@siapkonsul.id` | `mhs12345` |

**Catatan:**
- Akun demo dibuat otomatis ketika database kosong.
- Admin dapat membuat akun login dosen baru melalui `POST /api/dosen` atau form **Tambah Dosen** pada UI dengan mengisi field opsional `email` dan `password`.
- Registrasi publik melalui `POST /api/auth/register` selalu membuat pengguna dengan role `mahasiswa`.

---

## 🔌 Dokumentasi API

Base URL lokal:

```text
http://localhost:3000
```

Endpoint yang memerlukan autentikasi menggunakan header:

```http
Authorization: Bearer <token>
```

### 1. Status dan Autentikasi

| Method | Endpoint | Keterangan | Hak Akses |
|---|---|---|---|
| `GET` | `/api/status` | Memeriksa status API | Publik |
| `POST` | `/api/auth/register` | Registrasi akun mahasiswa | Publik |
| `POST` | `/api/auth/login` | Login dan memperoleh token JWT (rate limited) | Publik |
| `GET` | `/api/auth/profil` | Mengambil profil pengguna saat ini | Semua role |
| `POST` | `/api/auth/logout` | Logout; token dihapus pada frontend | Semua role |

### 2. Dosen

| Method | Endpoint | Keterangan | Hak Akses |
|---|---|---|---|
| `GET` | `/api/dosen?search=&page=&limit=` | Daftar dosen, pencarian, dan pagination | Semua role |
| `GET` | `/api/dosen/:id` | Detail dosen dan akun terhubung | Semua role |
| `POST` | `/api/dosen` | Menambahkan dosen; dapat sekaligus membuat akun login dosen | Admin |
| `PUT` | `/api/dosen/:id` | Mengubah data dosen | Admin |
| `DELETE` | `/api/dosen/:id` | Menghapus dosen; `409` jika masih memiliki slot | Admin |

### 3. Slot Bimbingan

| Method | Endpoint | Keterangan | Hak Akses |
|---|---|---|---|
| `GET` | `/api/slots?tanggal=&status=&dosen_id=&search=&page=&limit=` | Daftar slot dengan filter, pencarian, pagination, dan data dosen | Semua role |
| `GET` | `/api/slots/:id` | Detail slot dan data dosen | Semua role |
| `POST` | `/api/slots` | Membuat slot bimbingan | Dosen, Admin |
| `PUT` | `/api/slots/:id` | Mengubah slot; dosen hanya dapat mengubah miliknya | Dosen pemilik, Admin |
| `DELETE` | `/api/slots/:id` | Menghapus slot; `409` jika memiliki booking aktif | Dosen pemilik, Admin |

### 4. Booking dan Catatan

| Method | Endpoint | Keterangan | Hak Akses |
|---|---|---|---|
| `GET` | `/api/bookings?status=&page=&limit=` | Daftar booking sesuai cakupan role | Semua role |
| `GET` | `/api/bookings/:id` | Detail booking | Mahasiswa pemilik, dosen terkait, Admin |
| `POST` | `/api/bookings` | Membuat booking, menghasilkan nomor antrean otomatis, dan mengurangi kuota | Mahasiswa, Admin |
| `PUT` | `/api/bookings/:id` | Mengubah topik/deskripsi saat status `menunggu` | Mahasiswa pemilik, Admin |
| `PUT` | `/api/bookings/:id/status` | Mengubah status booking | Dosen pemilik slot, Admin |
| `PUT` | `/api/bookings/:id/catatan` | Menyimpan catatan hasil bimbingan dan otomatis mengubah status menjadi `selesai` | Dosen pemilik slot, Admin |
| `DELETE` | `/api/bookings/:id` | Membatalkan booking dan mengembalikan kuota satu kali | Pemilik, Admin |

### 5. Alur Status Booking

Transisi status booking yang didukung:

- `menunggu` → `disetujui`
- `menunggu` → `ditolak`
- `menunggu` → `dibatalkan`
- `disetujui` → `selesai`
- `disetujui` → `dibatalkan`

Catatan hasil bimbingan hanya dapat disimpan ketika booking berstatus `disetujui`. Setelah catatan berhasil disimpan, status otomatis berubah menjadi `selesai`.

### 6. Format Respons API

**Respons sukses:**

```json
{
  "sukses": true,
  "pesan": "...",
  "data": {}
}
```

Untuk respons daftar, objek `data` berisi:

```json
{
  "items": [],
  "total": 0,
  "page": 1,
  "limit": 10
}
```

**Respons gagal:**

```json
{
  "sukses": false,
  "pesan": "...",
  "errors": {
    "field_json": "pesan"
  }
}
```

**Kode status HTTP utama:**

| Kode | Keterangan |
|---|---|
| `401` | Token tidak tersedia atau tidak valid |
| `403` | Role atau kepemilikan data tidak memiliki izin |
| `404` | Data atau endpoint tidak ditemukan |
| `409` | Konflik, duplikasi, atau relasi data masih aktif |
| `422` | Validasi atau transisi status tidak valid |

Spesifikasi OpenAPI tersedia pada:

```text
backend/openapi.yaml
```

---

## ☁️ Deployment Produksi

Arsitektur deployment yang digunakan:

- **Frontend:** Vercel
- **Backend:** Render
- **Database:** Neon, Supabase, atau Render PostgreSQL

### 1. Menyiapkan Database PostgreSQL

Buat database PostgreSQL pada Neon, Supabase, atau Render. Salin connection string database dan siapkan sebagai environment variable `DATABASE_URL`. Gunakan parameter SSL sesuai ketentuan penyedia database, misalnya `?sslmode=require`.

### 2. Deploy Backend ke Render

Backend dapat di-deploy menggunakan `render.yaml` atau `backend/Dockerfile`. Konfigurasi build dan start command pada `render.yaml`:

```bash
# Build command
cd backend && go build -o server ./cmd/api

# Start command
cd backend && ./server
```

Atur environment variables pada dashboard Render:

| Variable | Nilai |
|---|---|
| `PORT` | `10000` (Render juga menyediakan PORT secara otomatis) |
| `DB_DRIVER` | `postgres` |
| `DATABASE_URL` | Connection string PostgreSQL |
| `JWT_SECRET` | String acak minimal 32 karakter; jangan gunakan nilai contoh |
| `FRONTEND_URL` | URL HTTPS frontend Vercel |

Setelah deployment, periksa backend melalui:

```text
https://<domain-backend>.onrender.com/api/status
```

### 3. Deploy Frontend ke Vercel

Ubah `frontend/config.js` agar mengarah ke URL backend produksi:

```javascript
window.API_URL = "https://<domain-backend>.onrender.com";
```

Deploy folder `frontend/` ke Vercel. File `frontend/vercel.json` telah mengatur SPA rewrite menuju `/index.html`, sehingga refresh pada halaman selain beranda tidak menghasilkan 404.

### 4. Pengujian Setelah Deployment

Lakukan pengujian menggunakan browser incognito:

1. Pastikan `GET /api/status` memberikan respons HTTP `200`.
2. Pastikan URL frontend dan backend menggunakan HTTPS.
3. Pastikan konfigurasi CORS hanya mengizinkan origin frontend yang digunakan.
4. Uji registrasi dan login untuk ketiga role.
5. Uji seluruh fitur CRUD dosen, slot, dan booking.
6. Uji proses persetujuan, penolakan, pembatalan, dan penyelesaian booking.
7. Uji penyimpanan catatan hasil bimbingan.
8. Pastikan akses yang tidak sesuai role atau kepemilikan ditolak dengan respons `403`.

---

## 🔗 URL Deployment & Video Demonstrasi

- **Repository GitHub:** [Repository Siapkonsul](https://github.com/Y4Rz/Praktikum_Pemweb2-Responsi2-A4)
- **Frontend (Vercel):** [siapkonsul frontend](http://aa4.athafa.cloud/)
- **Backend (Render):** [siapkonsul backend](https://web2.athafa.cloud:7800/apsess_C67DZm1QnmNByZrX8fhgYGfTtEH70tkA/files)
- **Video Demonstrasi (YouTube):** (https://youtu.be/ruZPowRbWkA)

Tautan deployment dan video demonstrasi dapat diperbarui setelah proses deployment serta perekaman selesai.

---

## 📝 Catatan Middleware Role

Fiber v3 mengeksekusi handler secara berurutan sesuai urutan penulisan route. Oleh karena itu, middleware `middleware.HanyaPeran(...)` harus dipasang **sebelum handler** pada file:

```text
backend/internal/router/router.go
```

Pengaturan ini memastikan pemeriksaan role dijalankan sebelum pengguna mengakses handler yang dilindungi.
