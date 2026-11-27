# 🎓 SiapKonsul — Antrean & Booking Bimbingan Dosen

Sistem booking slot bimbingan dengan nomor antrean otomatis + catatan hasil bimbingan terdokumentasi.

**Masalah:** mahasiswa sulit bimbingan, jadwal dosen tidak jelas, antre depan ruangan berjam-jam, catatan hilang.
**Solusi:** mahasiswa booking slot → dapat nomor antrean → dosen approve → bimbingan → dosen tulis catatan → tersimpan.

## Anggota & Jobdesk

| Nama | NIM | Jobdesk | Endpoint / Halaman |
|---|---|---|---|
| Anggota 1 | H1H0240xx | CRUD Dosen | `/api/dosen`, halaman Dosen |
| Anggota 2 | H1H0240xx | CRUD Slot | `/api/slots`, halaman Slot |
| Anggota 3 | H1H0240xx | CRUD Booking + catatan | `/api/bookings`, halaman Booking/Dashboard |
| Bersama | — | Autentikasi + deployment + integrasi + README | `/api/auth/*`, halaman login & register |

> Kelompok ini 3 orang: masing-masing pegang 1 CRUD, autentikasi + deployment + integrasi dikerjakan bersama. Ganti nama dan NIM di atas dengan data asli. Setiap anggota wajib commit dari akun GitHub sendiri.

## Teknologi

- Backend: Go + Fiber v3 + GORM + validator + JWT v5 + bcrypt
- DB: SQLite (lokal), Postgres/MySQL (produksi, via env) — migrasi otomatis
- Frontend: HTML/CSS/Vanilla JS (bebas, tanpa backend lain)
- Deploy: backend Render/Railway/VPS, frontend Vercel/Netlify

## Cara Menjalankan Lokal

Backend:
```bash
cd backend
cp .env.example .env
go mod tidy
go run ./cmd/api
# API di http://localhost:3000, cek GET /api/status
```

Frontend (tanpa build):
```bash
cd frontend
# edit config.js -> window.API_URL = "http://localhost:3000"
npx serve . -l 5173
# buka http://localhost:5173
```

Akun demo (seeder otomatis):
- admin: `admin@siapkonsul.id` / `admin123`
- dosen: `dosen@siapkonsul.id` / `dosen123`
- mahasiswa: `mhs@siapkonsul.id` / `mhs12345` (atau register baru → role mahasiswa)

## Deployment

1. Buat DB Postgres gratis (Neon/Supabase/Render). Salin `DATABASE_URL`.
2. Deploy backend (Render): root `backend/`, build `go build -o server ./cmd/api`, start `./server`. Env: `PORT=10000`, `DB_DRIVER=postgres`, `DATABASE_URL=...`, `JWT_SECRET=<acak 32+ char>`, `FRONTEND_URL=https://fe-kamu.vercel.app`, `GO_VERSION=1.23`.
   Dockerfile juga tersedia.
3. Deploy frontend (Vercel): root `frontend/`, edit `config.js` → `window.API_URL="https://api-kamu.onrender.com"`. Vercel rewrite SPA sudah di `vercel.json` agar refresh tidak 404.
4. Cek produksi: `GET /api/status` 200, CORS origin FE, HTTPS keduanya, register/login/3 CRUD + tolak role 403 di incognito.

## Dokumentasi API

Base URL lokal: `http://localhost:3000`. Auth: `Authorization: Bearer <token>`.

| Method | Endpoint | Keterangan | Auth | Role |
|---|---|---|---|---|
| GET | /api/status | Cek hidup | — | — |
| POST | /api/auth/register | Daftar mahasiswa | — | publik |
| POST | /api/auth/login | Login → JWT | — | publik |
| GET | /api/auth/profil | Profil saya | Ya | semua |
| POST | /api/auth/logout | Logout (hapus token di FE) | Ya | semua |
| GET | /api/dosen?search=&page=&limit= | List + search + pagination | Ya | semua |
| GET | /api/dosen/:id | Detail | Ya | semua |
| POST | /api/dosen | Buat | Ya | admin |
| PUT | /api/dosen/:id | Ubah | Ya | admin |
| DELETE | /api/dosen/:id | Hapus | Ya | admin |
| GET | /api/slots?tanggal=&status=&dosen_id=&page= | List + filter + preload dosen | Ya | semua |
| GET | /api/slots/:id | Detail | Ya | semua |
| POST | /api/slots | Buat | Ya | dosen, admin |
| PUT | /api/slots/:id | Ubah (dosen hanya miliknya) | Ya | dosen, admin |
| DELETE | /api/slots/:id | Hapus | Ya | dosen, admin |
| GET | /api/bookings?status= | List (mahasiswa: miliknya, dosen: slotnya) + preload | Ya | semua login |
| GET | /api/bookings/:id | Detail | Ya | pemilik/terkait |
| POST | /api/bookings | Booking (mahasiswa) → no antrean | Ya | mahasiswa, admin |
| PUT | /api/bookings/:id/status | Setujui/tolak/selesai/batal | Ya | dosen, admin |
| PUT | /api/bookings/:id/catatan | Tulis catatan → selesai | Ya | dosen, admin |
| DELETE | /api/bookings/:id | Batalkan/hapus | Ya | pemilik/admin |

Respons konsisten: sukses `{sukses:true, pesan, data}`, gagal `{sukses:false, pesan, errors?}`. Validasi gagal → 422. Role ditolak → 403. Token hilang/salah → 401.

Koleksi Postman: import `openapi.yaml` / gunakan tabel di atas.

## URL Deployment

- Frontend: `https://...vercel.app` (ganti)
- Backend: `https://...onrender.com` (ganti, cek `/api/status`)
- Video: `https://youtube.com/...` (Public/Unlisted ±5 mnt)

## Catatan Middleware Role

Fiber v3 menjalankan handler sesuai urutan. Role dicek SEBELUM handler:
```go
slot.Delete("/:id", middleware.HanyaPeran("admin"), handler.HapusSlot)
```
Jangan tiru urutan contoh Modul 8 yang menaruh role setelah handler.
