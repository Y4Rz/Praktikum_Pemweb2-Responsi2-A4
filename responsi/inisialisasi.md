# 00 - Inisialisasi Proyek & Aturan Kelompok

Dokumen ini dibaca semua anggota sebelum mulai. Tujuannya satu: environment sama, repo sama, alur git sama, dan tiap jobdesk bisa kerja paralel tanpa menunggu yang lain.

Repo: branch `main`. Aplikasi yang dibangun: **SiapKonsul**, antrean & booking bimbingan dosen (dosen, slot, booking + catatan hasil) dengan backend Go Fiber v3 + frontend HTML/CSS/JS biasa (tanpa build).

## 1. Spesifikasi dependency (wajib sama)

| Tools | Versi minimal |
| ----- | ------------- |
| Go | >= 1.26 (`go version`, go.mod menulis `go 1.26.0`) |
| Node.js | >= 20 LTS, disarankan 24 (`node -v`) |
| Git | wajib |
| Basis data lokal | SQLite (tanpa install, file `siapkonsul.db`). Postgres/MySQL hanya untuk produksi via env |

Kenapa disamakan: beda versi Go bikin build gagal, beda versi Node bikin perilaku serve lokal beda.

## 2. Proyek awal

Clone lalu siapkan `.env` sendiri (jangan commit `.env`):

```bash
git clone <url-repo-kelompok>
cd <nama-repo>
```

Struktur repo (yang dikerjakan ada di `backend/` dan `frontend/`, panduan di `responsi/`):

```text
<repo>/
  README.md
  render.yaml               # deploy backend (milik jobdesk-3)
  .gitignore                # .env, *.db (jangan diubah)
  backend/                  # Go Fiber v3 + GORM
    go.mod
    .env.example
    Dockerfile              # (milik jobdesk-1)
    openapi.yaml
    cmd/api/main.go
    internal/config/ internal/model/ internal/handler/
    internal/middleware/ internal/router/ internal/util/
  frontend/                 # HTML/CSS/JS biasa, tanpa build
    index.html  styles.css  app.js  config.js  vercel.json
  responsi/                 # panduan ini
    inisialisasi.md  jobdesk-1.md  jobdesk-2.md  jobdesk-3.md
```

Siapkan environment backend (dibuat sendiri dari contoh, jangan di-commit):

```bash
cp backend/.env.example backend/.env
# JWT_SECRET: nilai acak yang panjang, contoh: openssl rand -hex 32
# DB_DRIVER=sqlite untuk lokal. Jangan ubah ke postgres/mysql di lokal.
```

Siapkan dependency:

```bash
cd backend && go mod tidy   # membuat backend/go.sum
```

Frontend tanpa install tanpa build, cukup serve statis:

```bash
cd frontend
npx serve . -l 5173   # buka http://localhost:5173
```

Jalankan backend:

```bash
cd backend
go run ./cmd/api      # API di http://localhost:3000
```

## 3. Kontrak bersama (dibaca semua anggota)

Kontrak ini yang membuat tiap jobdesk bisa kerja paralel. Jangan ubah kontrak tanpa sepakat bertiga.

### 3.1 Format respons API

Semua endpoint menjawab JSON dengan bentuk yang sama:

```json
{ "sukses": true, "pesan": "...", "data": ... }
```

Error: `sukses` false, `pesan` berisi bahasa Indonesia, tanpa detail error internal. Validasi gagal dijawab 422 dengan peta field:

```json
{ "sukses": false, "pesan": "Validasi gagal", "errors": { "Email": "validasi gagal pada 'Email' (email)" } }
```

Daftar memakai bentuk:

```json
{ "sukses": true, "pesan": "...", "data": { "items": [ ... ], "total": 8, "page": 1, "limit": 10 } }
```

### 3.2 Tabel route API (lengkap, jangan diubah)

| Method | Endpoint | Keterangan | Auth | Role |
|--------|----------|------------|------|------|
| GET | /api/status | Cek API hidup | Tidak | - |
| POST | /api/auth/register | Registrasi (role selalu mahasiswa) | Tidak | - |
| POST | /api/auth/login | Login, mengembalikan JWT | Tidak | - |
| GET | /api/auth/profil | Profil pengguna login | Ya | Semua |
| POST | /api/auth/logout | Logout (token dihapus di frontend) | Ya | Semua |
| GET | /api/dosen?search=&page=&limit= | Daftar dosen + pencarian + pagination | Ya | Semua |
| GET | /api/dosen/:id | Detail dosen | Ya | Semua |
| POST | /api/dosen | Tambah dosen | Ya | admin |
| PUT | /api/dosen/:id | Ubah dosen | Ya | admin |
| DELETE | /api/dosen/:id | Hapus dosen | Ya | admin |
| GET | /api/slots?tanggal=&status=&dosen_id=&page=&limit= | Daftar slot + filter + Preload dosen | Ya | Semua |
| GET | /api/slots/:id | Detail slot + dosen | Ya | Semua |
| POST | /api/slots | Tambah slot | Ya | dosen, admin |
| PUT | /api/slots/:id | Ubah slot (dosen hanya miliknya) | Ya | dosen, admin |
| DELETE | /api/slots/:id | Hapus slot | Ya | dosen, admin |
| GET | /api/bookings?status=&limit= | Daftar booking + Preload slot, dosen, mahasiswa | Ya | Semua login (ruang lingkup per role) |
| GET | /api/bookings/:id | Detail booking | Ya | Pemilik / terkait |
| POST | /api/bookings | Buat booking + nomor antrean | Ya | mahasiswa, admin |
| PUT | /api/bookings/:id/status | Ubah status booking | Ya | dosen, admin |
| PUT | /api/bookings/:id/catatan | Tulis catatan hasil, status jadi selesai | Ya | dosen, admin |
| DELETE | /api/bookings/:id | Batalkan / hapus booking | Ya | Pemilik / admin |

### 3.3 Field tiap model (JSON)

**User** (`users`): `id`, `nama`, `email` (unik), `password` (tidak pernah muncul di respons, `json:"-"`), `role` (`admin`, `dosen`, atau `mahasiswa`, default `mahasiswa`), `nim`, `created_at`, `updated_at`. Tabel user tidak dihitung sebagai CRUD.

**Dosen** (`dosens`): `id`, `user_id` (opsional, relasi ke user dosen), `user` (objek user hasil Preload), `nip` (unik), `nama`, `jurusan`, `ruangan`, `minat`, `created_at`, `updated_at`.

> Perhatian kolom `nip`: GORM memetakan field `NIP` menjadi kolom `n_ip`, bukan `nip`. Karena itu field ini wajib memakai tag `gorm:"...column:nip"`. Tanpa tag itu, pencarian `WHERE nip LIKE` gagal dengan `no such column`. Jangan hapus tag `column:nip` (dan `column:nim` untuk jaga-jaga).

**Slot** (`slots`): `id`, `dosen_id`, `dosen` (objek dosen hasil Preload), `tanggal` (`YYYY-MM-DD`), `jam_mulai`, `jam_selesai` (`HH:MM`), `kuota`, `tersisa`, `lokasi`, `status` (`buka` atau `tutup`, default `buka`), `created_at`, `updated_at`.

**Booking** (`bookings`): `id`, `slot_id`, `slot` (objek slot hasil Preload, slot membawa dosen), `mahasiswa_id`, `mahasiswa` (objek user hasil Preload), `topik`, `deskripsi`, `status` (`menunggu`, `disetujui`, `ditolak`, `selesai`, `dibatalkan`, default `menunggu`), `catatan_dosen`, `no_antrean`, `created_at`, `updated_at`.

Aturan antrean: `no_antrean` = jumlah booking di slot itu + 1 saat dibuat. `tersisa` slot berkurang 1 saat booking dibuat, bertambah 1 saat booking dibatalkan/ditolak dari status aktif. Booking ditolak kalau slot tutup atau tersisa 0.

### 3.4 Helper backend (kontrak, jangan ubah signature)

File `backend/internal/util/response.go` (milik jobdesk-1):

- `Success(c, pesan, data, code...)` - respons `{sukses: true, pesan, data}`. Default 200.
- `Fail(c, pesan, code, errors...)` - respons `{sukses: false, pesan}` + `errors` kalau diisi.
- `Pagination(c)` - baca query `page` dan `limit`, kembalikan `(page, limit, offset)`. Default page 1, limit 10, limit maksimal 100.

File `backend/internal/util/validate.go` (milik jobdesk-1):

- `Validate(s)` - validasi struct, kembalikan `map[field]pesan` atau `nil` kalau lolos. Handler menjawab 422 kalau tidak nil.

File `backend/internal/middleware/auth.go` (milik jobdesk-2):

- `Auth(secret)` - cek `Authorization: Bearer <token>`, simpan `user_id` dan `role` di `c.Locals`. Token salah/kedaluwarsa dijawab 401.
- `HanyaPeran(roles...)` - tolak role yang tidak diizinkan dengan 403. Wajib ditulis SEBELUM handler.
- `CurrentUser(c)` - kembalikan `(user_id, role)` dari `c.Locals`.

### 3.5 Klien frontend (kontrak, jangan ubah signature)

File `frontend/config.js` (milik jobdesk-3):

- `window.API_URL` - URL dasar API backend. Lokal `http://localhost:3000`, produksi diganti URL deploy.

File `frontend/app.js` (milik bersama, satu pemilik per fungsi):

- `store.token` / `store.user` - baca sesi dari `localStorage` (kunci `token` dan `user`).
- `store.set(token, user)` / `store.clear()` - simpan / hapus sesi.
- `api(path, opt)` - `fetch` ke `API_URL + path`, kirim token sebagai `Authorization: Bearer <token>`. Kalau server menjawab 401, sesi dihapus dan pengguna dilempar ke `#/login`, lalu error dilempar dengan pesan dari server. Validasi 422 dari server tampil via toast beserta rinciannya.
- `renderNav()` - menu atas sesuai status login dan role.
- `routes` - peta hash ke fungsi view: `/` (vHome), `/login`, `/register`, `/dashboard`, `/dosen`, `/slots`, `/bookings`, `/profil`.
- `render()` - penjaga login (tanpa token dilempar ke `#/login`), kartu `Gagal memuat` + detail kalau fetch gagal.
- `badge(s)` - label status. `toast(msg, type)` - notifikasi. `loading(v)` - indikator muat. `esc(s)` - escape HTML. `openModal(html)` / `closeModal()` - dialog (tutup dengan klik luar atau Escape).
- View milik jobdesk-1: `vDosen`, `formDosen`, `saveDosen`, `delDosen`, `cariDosen`, `pageDosen`.
- View milik jobdesk-2: `vLogin`, `doLogin`, `vRegister`, `doReg`, `vBookings`, `setStatus`, `formCatatan`, `saveCatatan`, `delBooking`, `bookingSlot`, `saveBooking`.
- View milik jobdesk-3: `vHome`, `vDashboard`, `vSlots`, `formSlot`, `saveSlot`, `delSlot`, `cariSlot`, `vProfil`.

### 3.6 Aturan role

- Baca data (GET) boleh semua role yang sudah login.
- Tulis dosen (POST, PUT, DELETE `/api/dosen`) hanya admin.
- Tulis slot hanya dosen dan admin; dosen hanya boleh ubah/hapus slot miliknya (dicek via profil dosen `user_id`).
- Buat booking hanya mahasiswa (dan admin). Ubah status dan tulis catatan hanya dosen dan admin. Batalkan hanya pemilik atau admin.
- Pelanggaran role dijawab 403. Tanpa token dijawab 401.
- Middleware role ditulis SEBELUM handler di route. Kalau ditulis setelah handler, handler langsung menjawab tanpa memanggil `c.Next()`, sehingga role tidak pernah diperiksa (Fiber v3 menjalankan handler sesuai urutan penulisan).
- Registrasi publik tidak boleh memilih role. Role akun baru selalu `mahasiswa`.
- Di frontend, tombol tulis disembunyikan total untuk role yang tidak berhak (bukan dinonaktifkan). Halaman yang butuh login dijaga `guard()` di `render()` (tanpa token dilempar ke `#/login`).

### 3.7 Akun demo (dibuat otomatis oleh seed)

| Role | Email | Kata sandi |
|------|-------|------------|
| Admin | admin@siapkonsul.id | admin123 |
| Dosen | dosen@siapkonsul.id | dosen123 |
| Mahasiswa | mhs@siapkonsul.id | mhs12345 |

Akun demo hanya untuk pengujian. Seed memastikan akun ini ada di setiap boot, plus 2 profil dosen dan 2 slot contoh kalau tabel masih kosong.

## 4. Branch per jobdesk + aturan merge ke main

Jangan coding di `main`. Masing-masing buat branch sendiri dari `main` terbaru:

```bash
git checkout main && git pull
git checkout -b jobdesk-1   # Jobdesk 1: fondasi backend + CRUD Dosen
git checkout -b jobdesk-2   # Jobdesk 2: autentikasi + CRUD Booking
git checkout -b jobdesk-3   # Jobdesk 3: CRUD Slot + frontend + integrasi
```

Push branch + buka Pull Request ke `main`, minta 1 approve teman, lalu merge. Selesaikan konflik di branch sendiri, jangan di `main`.

**Kapan merge ke main (sampai mana):**

| Branch | Merge saat |
| ------ | ---------- |
| `jobdesk-1` | Checklist serah terima jobdesk-1 hijau: `go build ./...` lolos, `GET /api/status` 200, `GET /api/dosen` menjawab bentuk pagination |
| `jobdesk-2` | Checkout dari `main` yang sudah ada `jobdesk-1`; merge saat checklist serah terima jobdesk-2 hijau (login 3 role, 403, CRUD booking lolos curl) |
| `jobdesk-3` | Checkout dari `main` yang sudah ada `jobdesk-1`; merge saat checklist akhir hijau + `node --check frontend/app.js` lolos + verifikasi akhir di jobdesk-3 hijau |

Aturan: `jobdesk-1` dulu (fondasi). `jobdesk-2` dan `jobdesk-3` mulai setelah `jobdesk-1` merge, dan kerja paralel dari `main` terbaru. Bila `main` maju saat kamu kerja: `git checkout main && git pull`, kembali ke branch, `git merge main`, selesaikan konflik, push lagi.

**Titik gabung (file bersama, satu pemilik per bagian):**

| File | Pemilik | Yang ditambahkan jobdesk lain |
| ---- | ------- | ------- |
| `backend/internal/model/models.go` | Jobdesk 1 (lengkap: semua struct + DTO) | Tidak ada. File ini final sejak jobdesk-1, jangan diubah jobdesk lain |
| `backend/internal/router/router.go` | Jobdesk 1 (status + dosen, tanpa middleware) | Jobdesk 2: import middleware, route `/api/auth` + `/api/bookings`, pasang `Auth` dan `HanyaPeran`. Jobdesk 3: route `/api/slots` |
| `backend/cmd/api/main.go` | Jobdesk 1 (final: migrasi 4 model + seed) | Tidak ada. Jobdesk 2 dan 3 tidak menyentuh file ini |
| `frontend/app.js` | Jobdesk 3 (kerangka: store, api, nav, render, vHome, vDashboard, vProfil) | Jobdesk 1: fungsi view Dosen. Jobdesk 2: fungsi view auth + Booking |
| `frontend/index.html` | Jobdesk 3 | Tidak ada |
| `README.md` | Jobdesk 3 (update jobdesk + video) | - |

Kalau dua branch mengubah baris yang sama di file bersama, yang merge belakangan menyelesaikan konflik dengan memakai versi final yang tertulis di md jobdesk-3.

## 5. Aturan commit & push

Format pesan: `tipe: penjelasan singkat`

| Tipe | Pakai untuk |
| ---- | ----------- |
| `feat` | fitur baru |
| `fix` | perbaikan bug |
| `chore` | setup, config, dependency, deploy |
| `docs` | dokumentasi |

Contoh: `feat: CRUD Dosen + pagination + pencarian`, `fix: mahasiswa tidak boleh hapus slot`.

**Kapan push:** setiap 1 langkah besar selesai DAN sudah lolos cek di bawah. Jangan menumpuk 10 file tanpa commit.

Cek wajib sebelum push:

```bash
# backend (dari folder backend/)
go build ./...
go vet ./...

# frontend (dari folder frontend/, tanpa build)
node --check app.js
```

Merge ke `main` via Pull Request, 1 approve teman. Konflik `go.sum`: jangan edit manual, jalankan `go mod tidy` lalu commit hasilnya.

## 6. Pembagian kerja (detail di file masing-masing)

| File | Jobdesk | Fokus | CRUD miliknya |
| ---- | ------- | ----- | ------------- |
| `jobdesk-1.md` | 1 | Fondasi backend, config, model, respons, seed, Dockerfile backend | **Dosen** (API + halaman daftar) |
| `jobdesk-2.md` | 2 | Middleware auth, autentikasi, halaman auth | **Booking** (API + halaman daftar + modal pesan + catatan) |
| `jobdesk-3.md` | 3 | CRUD Slot, kerangka frontend, nav, home, dashboard, vercel, README, cek akhir | **Slot** (API + halaman daftar + form) |

Aturan: tiap jobdesk memegang minimal 1 fitur CRUD end-to-end (backend API + halaman frontend). Deployment dan integrasi dibagi bersama setelah jobdesk di atas selesai.

Urutan kerjakan: **jobdesk-1 dulu** (fondasi), lalu `jobdesk-2` dan `jobdesk-3` paralel dari `main` terbaru. Tiap file berisi langkah berurutan, path file, kode lengkap, dan saran commit/push.
