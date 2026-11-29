# 🎓 SiapKonsul — Antrean & Booking Bimbingan Dosen

Sistem booking slot bimbingan akademik dengan nomor antrean otomatis dan dokumentasi catatan hasil bimbingan.

**Masalah:** Mahasiswa kesulitan menentukan jadwal bimbingan karena jadwal dosen tidak transparan, antrean depan ruangan memakan waktu lama, dan catatan hasil bimbingan sering hilang.  
**Solusi:** Dosen membuka slot jadwal dengan kuota tertentu → mahasiswa memesan slot dan mendapat nomor antrean otomatis → dosen menyetujui booking → setelah bimbingan, dosen menuliskan catatan hasil yang tersimpan permanen dan mengubah status menjadi selesai.

## Anggota & Jobdesk

| Nama | NIM | Jobdesk | Endpoint / Halaman |
|---|---|---|---|
| MUHAMMAD FAIZAL KHABIBI | H1H024003 | CRUD Dosen | `/api/dosen`, halaman Dosen (`#/dosen`) |
| Kaira Meilasya Nayada | H1H024020 | CRUD Booking + catatan | `/api/bookings`, halaman Booking (`#/bookings`) & Dashboard |
| Bahtiar Rizqi Efendy | H1H024006 | CRUD Slot | `/api/slots`, halaman Slot (`#/slots`) |
| Bersama | — | Autentikasi, integrasi, deployment, README | `/api/auth/*`, halaman Login, Register, Profil, config & docs |

> Setiap anggota wajib melakukan commit dari akun GitHub masing-masing sesuai jobdesknya dan menjelaskan kode yang dikerjakan pada video demonstrasi.

## Teknologi

- **Backend:** Go 1.26.0, Fiber v3, GORM, `go-playground/validator/v10`, `golang-jwt/jwt/v5`, `bcrypt`
- **Database:** SQLite (`github.com/glebarez/sqlite` pure-Go untuk lokal/testing tanpa CGO), PostgreSQL / MySQL untuk produksi via env
- **Frontend:** HTML, CSS, Vanilla JS (SPA di `frontend/` dengan `vercel.json` rewrite)
- **Deployment:** Backend di Render (atau Docker), Database di Neon/Supabase/Render Postgres, Frontend di Vercel

## Cara Menjalankan Lokal

### 1. Backend
```bash
cd backend
cp .env.example .env
# Edit backend/.env dan isi JWT_SECRET dengan string acak >= 32 karakter (contoh: openssl rand -hex 32)
go mod tidy
go run ./cmd/api
# API aktif di http://localhost:3000 (cek GET /api/status)
```

### 2. Frontend
```bash
cd frontend
# Pastikan frontend/config.js berisi:
# window.API_URL = window.API_URL || "http://localhost:3000";
npx serve . -l 5173
# Buka http://localhost:5173
```

### 3. Pengujian & Cek Kualitas Kode
```bash
cd backend
go build ./...
go vet ./...
go test ./...

cd ../frontend
node --check app.js
```

## Akun Uji (Seeder Otomatis)

Saat database kosong, backend membuat 3 akun demo, 2 data dosen, dan 2 slot contoh secara otomatis:

| Role | Email | Password |
|---|---|---|
| Admin | `admin@siapkonsul.id` | `admin123` |
| Dosen | `dosen@siapkonsul.id` | `dosen123` |
| Mahasiswa | `mhs@siapkonsul.id` | `mhs12345` |

> Admin juga dapat membuat akun login dosen baru langsung melalui `POST /api/dosen` (atau form Tambah Dosen di UI) dengan mengisi field opsional `email` dan `password`. Registrasi publik (`POST /api/auth/register`) selalu membuat role `mahasiswa`.

## Deployment Produksi (Render + Neon/Postgres + Vercel)

1. **Siapkan Database Postgres** (Neon/Supabase/Render) dan salin `DATABASE_URL` (dengan `?sslmode=require`).
2. **Deploy Backend ke Render** (memakai `render.yaml` atau `backend/Dockerfile`, keduanya memakai **Go 1.26.0**):
   - Build command (`render.yaml`): `cd backend && go build -o server ./cmd/api`
   - Start command (`render.yaml`): `cd backend && ./server`
   - Set Environment Variables di dashboard Render:
     - `PORT` = `10000` (Render mengisi `PORT` otomatis)
     - `DB_DRIVER` = `postgres`
     - `DATABASE_URL` = `<connection string Postgres>`
     - `JWT_SECRET` = `<string acak minimal 32 karakter, bukan nilai contoh>`
     - `FRONTEND_URL` = `https://<domain-frontend>.vercel.app`
   - Verifikasi backend hidup di `https://<domain-backend>.onrender.com/api/status`.
3. **Konfigurasi & Deploy Frontend ke Vercel**:
   - Buka `frontend/config.js` dan ubah `window.API_URL` menjadi URL backend HTTPS produksi:
     ```js
     window.API_URL = "https://<domain-backend>.onrender.com";
     ```
   - Deploy folder `frontend/` ke Vercel. File `frontend/vercel.json` sudah mengatur SPA rewrite ke `/index.html` sehingga refresh di halaman selain beranda tidak 404.
4. **Uji Produksi (Incognito):** Cek `GET /api/status` 200, pastikan kedua URL memakai HTTPS, CORS hanya mengizinkan origin frontend, lalu uji register, login 3 role, seluruh CRUD, dan penolakan akses 403.

## Dokumentasi API

Base URL lokal: `http://localhost:3000`. Header otentikasi: `Authorization: Bearer <token>`.

| Method | Endpoint | Keterangan | Auth | Role |
|---|---|---|---|---|
| `GET` | `/api/status` | Cek status API hidup | Tidak | Publik |
| `POST` | `/api/auth/register` | Daftar akun baru (selalu `mahasiswa`) | Tidak | Publik |
| `POST` | `/api/auth/login` | Login dan dapatkan token JWT (rate limited) | Tidak | Publik |
| `GET` | `/api/auth/profil` | Ambil profil pengguna saat ini | Ya | Semua |
| `POST` | `/api/auth/logout` | Logout (token dihapus di frontend) | Ya | Semua |
| `GET` | `/api/dosen?search=&page=&limit=` | Daftar dosen + search case-insensitive + pagination | Ya | Semua |
| `GET` | `/api/dosen/:id` | Detail dosen + akun terhubung | Ya | Semua |
| `POST` | `/api/dosen` | Tambah dosen (+ opsional buat akun login dosen via `email` & `password`) | Ya | `admin` |
| `PUT` | `/api/dosen/:id` | Ubah data dosen | Ya | `admin` |
| `DELETE` | `/api/dosen/:id` | Hapus dosen (409 jika masih memiliki slot) | Ya | `admin` |
| `GET` | `/api/slots?tanggal=&status=&dosen_id=&search=&page=&limit=` | Daftar slot + filter + search + pagination + preload dosen | Ya | Semua |
| `GET` | `/api/slots/:id` | Detail slot + preload dosen | Ya | Semua |
| `POST` | `/api/slots` | Buat slot (validasi tanggal, jam HH:MM, kuota 1-50, status buka/tutup) | Ya | `dosen`, `admin` |
| `PUT` | `/api/slots/:id` | Ubah slot (dosen hanya miliknya; validasi sama dengan create) | Ya | `dosen`, `admin` |
| `DELETE` | `/api/slots/:id` | Hapus slot (dosen hanya miliknya; 409 jika ada booking aktif) | Ya | `dosen`, `admin` |
| `GET` | `/api/bookings?status=&page=&limit=` | Daftar booking per scope role + pagination + preload | Ya | Semua |
| `GET` | `/api/bookings/:id` | Detail booking (mahasiswa miliknya, dosen slotnya, admin semua) | Ya | Pemilik / terkait / `admin` |
| `POST` | `/api/bookings` | Buat booking dalam transaksi DB → `no_antrean` = MAX+1, kurangi kuota | Ya | `mahasiswa`, `admin` |
| `PUT` | `/api/bookings/:id` | Ubah `topik`/`deskripsi` booking (hanya pemilik/admin, hanya saat `menunggu`) | Ya | Pemilik / `admin` |
| `PUT` | `/api/bookings/:id/status` | Ubah status (`menunggu`→`disetujui`/`ditolak`/`dibatalkan`; `disetujui`→`selesai`/`dibatalkan`) | Ya | `dosen` (pemilik slot), `admin` |
| `PUT` | `/api/bookings/:id/catatan` | Tulis catatan hasil bimbingan (hanya saat `disetujui` → otomatis `selesai`) | Ya | `dosen` (pemilik slot), `admin` |
| `DELETE` | `/api/bookings/:id` | Batalkan booking (mahasiswa/dosen ubah ke `dibatalkan`, kuota kembali sekali) | Ya | Pemilik / `admin` |

**Format Respons Konsisten:**
- Sukses: `{"sukses": true, "pesan": "...", "data": ...}` (daftar: `data = {"items": [...], "total": N, "page": P, "limit": L}`)
- Gagal: `{"sukses": false, "pesan": "...", "errors": {"field_json": "pesan"}}`
- Kode status: `401` token hilang/salah, `403` role/kepemilikan ditolak, `404` tidak ditemukan, `409` konflik/duplikat/relasi aktif, `422` validasi atau transisi bisnis tidak valid.

Spesifikasi OpenAPI tersedia di [openapi.yaml](backend/openapi.yaml).

## URL Deployment & Video Demonstrasi

- **Frontend (Vercel):** `TODO: isi URL deploy frontend HTTPS setelah deploy`
- **Backend (Render):** `TODO: isi URL deploy backend HTTPS setelah deploy (cek /api/status)`
- **Video Demonstrasi (YouTube):** `TODO: isi tautan YouTube Unlisted/Public setelah rekaman selesai`

## Catatan Middleware Role

Fiber v3 mengeksekusi handler berurutan sesuai penulisan route. Middleware `middleware.HanyaPeran(...)` selalu dipasang **sebelum** handler pada [router.go](backend/internal/router/router.go).
