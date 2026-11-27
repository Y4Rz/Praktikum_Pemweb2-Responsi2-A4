# jobdesk-1 - Fondasi Backend & CRUD Dosen

**CRUD milikmu (backend + halaman): Dosen**

**Branch:** `jobdesk-1` (buat: `git checkout main && git pull && git checkout -b jobdesk-1`; merge via PR setelah checklist hijau).

Kamu membangun fondasi backend (config, model, respons, seed, Dockerfile) dan CRUD Dosen end-to-end. Baca `inisialisasi.md` dulu, terutama kontrak di bagian 3.

## Langkah 1 - Fondasi backend: go.mod, config, database, env

Module Go, konfigurasi dari environment, dan koneksi GORM (SQLite lokal, Postgres/MySQL produksi). Port dibaca dari `PORT` dulu karena sebagian hosting memakai `PORT`, bukan `APP_PORT`. **Commit:** `chore: fondasi backend (config + database + env)` → push boleh.

**Path:** `backend/go.mod`

```go
module siapkonsul-backend

go 1.26.0

require (
	github.com/go-playground/validator/v10 v10.30.6
	github.com/gofiber/fiber/v3 v3.7.0
	github.com/golang-jwt/jwt/v5 v5.3.1
	github.com/joho/godotenv v1.5.1
	golang.org/x/crypto v0.58.0
	gorm.io/driver/mysql v1.6.0
	gorm.io/driver/postgres v1.6.3
	gorm.io/driver/sqlite v1.6.0
	gorm.io/gorm v1.31.2
)
```

Jalankan `go mod tidy` untuk membuat `backend/go.sum` (file lock dibuat otomatis, jangan ditulis manual).

**Path:** `backend/internal/config/config.go`

```go
package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	JWTSecret     string
	JWTExpiredHrs int
	DBDriver      string
	DatabaseURL   string
	MySQLDSN      string
	FrontendURL   string
}

func Load() *Config {
	_ = godotenv.Load()
	_ = godotenv.Load("../.env")
	_ = godotenv.Load("../../.env")

	port := os.Getenv("PORT")
	if port == "" {
		port = os.Getenv("APP_PORT")
	}
	if port == "" {
		port = "3000"
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "ganti-secret-acak-panjang-di-production"
	}

	expHrs := 24
	if v := os.Getenv("JWT_EXPIRED_HOURS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			expHrs = n
		}
	}

	driver := os.Getenv("DB_DRIVER")
	if driver == "" {
		if os.Getenv("DATABASE_URL") != "" {
			driver = "postgres"
		} else if os.Getenv("MYSQL_DSN") != "" {
			driver = "mysql"
		} else {
			driver = "sqlite"
		}
	}

	return &Config{
		Port:          port,
		JWTSecret:     secret,
		JWTExpiredHrs: expHrs,
		DBDriver:      driver,
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		MySQLDSN:      os.Getenv("MYSQL_DSN"),
		FrontendURL:   os.Getenv("FRONTEND_URL"),
	}
}
```

**Path:** `backend/internal/config/database.go`

```go
package config

import (
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(cfg *Config) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch cfg.DBDriver {
	case "postgres":
		dialector = postgres.Open(cfg.DatabaseURL)
	case "mysql":
		dialector = mysql.Open(cfg.MySQLDSN)
	default:
		dialector = sqlite.Open("siapkonsul.db")
	}
	return gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
}
```

**Path:** `backend/.env.example`

```
APP_PORT=3000
PORT=3000
JWT_SECRET=ganti-dengan-string-acak-minimal-32-karakter-abcdef123456
JWT_EXPIRED_HOURS=24
# Pilih salah satu:
DB_DRIVER=sqlite
# Untuk Postgres (Render/Neon):
# DB_DRIVER=postgres
# DATABASE_URL=postgres://user:pass@host:5432/dbname?sslmode=require
# Untuk MySQL:
# DB_DRIVER=mysql
# MYSQL_DSN=user:pass@tcp(127.0.0.1:3306)/siapkonsul?charset=utf8mb4&parseTime=True&loc=Local
FRONTEND_URL=*
```

Buat `.env` sendiri dari contoh (jangan di-commit):

```bash
cp backend/.env.example backend/.env
# JWT_SECRET: nilai acak yang panjang, contoh: openssl rand -hex 32
# DB_DRIVER=sqlite untuk lokal. Jangan ubah ke postgres/mysql di lokal.
```

## Langkah 2 - Helper respons + validasi

Helper dipakai semua handler, jadi jangan ubah signature-nya (kontrak di `inisialisasi.md` bagian 3.4). **Commit:** `feat: helper respons + validasi` → push boleh.

**Path:** `backend/internal/util/response.go`

```go
package util

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
)

func Success(c fiber.Ctx, message string, data any, code ...int) error {
	status := fiber.StatusOK
	if len(code) > 0 {
		status = code[0]
	}
	return c.Status(status).JSON(fiber.Map{
		"sukses": true,
		"pesan":  message,
		"data":   data,
	})
}

func Fail(c fiber.Ctx, message string, code int, errors ...any) error {
	resp := fiber.Map{
		"sukses": false,
		"pesan":  message,
	}
	if len(errors) > 0 && errors[0] != nil {
		resp["errors"] = errors[0]
	}
	return c.Status(code).JSON(resp)
}

func Pagination(c fiber.Ctx) (page, limit, offset int) {
	page, _ = strconv.Atoi(c.Query("page", "1"))
	limit, _ = strconv.Atoi(c.Query("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset = (page - 1) * limit
	return
}
```

**Path:** `backend/internal/util/validate.go`

```go
package util

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func Validate(s any) map[string]string {
	if err := validate.Struct(s); err == nil {
		return nil
	} else {
		out := map[string]string{}
		for _, e := range err.(validator.ValidationErrors) {
			out[e.Field()] = fmt.Sprintf("validasi gagal pada '%s' (%s)", e.Field(), e.Tag())
		}
		return out
	}
}
```

## Langkah 3 - Model lengkap (User, Dosen, Slot, Booking + DTO)

File `models.go` adalah file bersama tapi kamu menulisnya lengkap sejak awal, supaya jobdesk-2 dan jobdesk-3 tidak perlu menyentuh file ini. Jangan tulis model lain di luar daftar kontrak. **Commit:** `feat: model User Dosen Slot Booking` → push boleh.

> Wajib: `NIP` memakai `column:nip`. GORM memetakan field `NIP` menjadi kolom `n_ip`, sehingga `WHERE nip LIKE` gagal dengan `no such column` kalau tag ini dihapus.

**Path:** `backend/internal/model/models.go`

```go
package model

import "time"

type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Nama      string    `json:"nama" gorm:"size:100;not null"`
	Email     string    `json:"email" gorm:"size:100;uniqueIndex;not null"`
	Password  string    `json:"-" gorm:"size:255;not null"`
	Role      string    `json:"role" gorm:"size:20;not null;default:mahasiswa"`
	NIM       string    `json:"nim,omitempty" gorm:"size:30;column:nim"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Dosen struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    *uint     `json:"user_id,omitempty"`
	User      *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
	NIP       string    `json:"nip" gorm:"size:30;uniqueIndex;not null;column:nip"`
	Nama      string    `json:"nama" gorm:"size:100;not null"`
	Jurusan   string    `json:"jurusan" gorm:"size:100"`
	Ruangan   string    `json:"ruangan" gorm:"size:50"`
	Minat     string    `json:"minat" gorm:"size:255"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Slot struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	DosenID    uint      `json:"dosen_id"`
	Dosen      Dosen     `json:"dosen" gorm:"foreignKey:DosenID"`
	Tanggal    string    `json:"tanggal" gorm:"size:10;not null"`
	JamMulai   string    `json:"jam_mulai" gorm:"size:5;not null"`
	JamSelesai string    `json:"jam_selesai" gorm:"size:5;not null"`
	Kuota      int       `json:"kuota" gorm:"not null"`
	Tersisa    int       `json:"tersisa" gorm:"not null"`
	Lokasi     string    `json:"lokasi" gorm:"size:100"`
	Status     string    `json:"status" gorm:"size:20;default:buka"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Booking struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	SlotID       uint      `json:"slot_id"`
	Slot         Slot      `json:"slot" gorm:"foreignKey:SlotID"`
	MahasiswaID  uint      `json:"mahasiswa_id"`
	Mahasiswa    User      `json:"mahasiswa" gorm:"foreignKey:MahasiswaID"`
	Topik        string    `json:"topik" gorm:"size:150;not null"`
	Deskripsi    string    `json:"deskripsi" gorm:"type:text"`
	Status       string    `json:"status" gorm:"size:20;default:menunggu"`
	CatatanDosen string    `json:"catatan_dosen" gorm:"type:text"`
	NoAntrean    int       `json:"no_antrean"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type RegisterRequest struct {
	Nama     string `json:"nama" validate:"required,min=3,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=72"`
	NIM      string `json:"nim" validate:"omitempty,max=30"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=1"`
}

type DosenRequest struct {
	NIP     string `json:"nip" validate:"required,min=3,max=30"`
	Nama    string `json:"nama" validate:"required,min=3,max=100"`
	Jurusan string `json:"jurusan" validate:"omitempty,max=100"`
	Ruangan string `json:"ruangan" validate:"omitempty,max=50"`
	Minat   string `json:"minat" validate:"omitempty,max=255"`
	UserID  *uint  `json:"user_id" validate:"omitempty"`
}

type SlotRequest struct {
	DosenID    uint   `json:"dosen_id" validate:"omitempty"`
	Tanggal    string `json:"tanggal" validate:"required"`
	JamMulai   string `json:"jam_mulai" validate:"required"`
	JamSelesai string `json:"jam_selesai" validate:"required"`
	Kuota      int    `json:"kuota" validate:"required,min=1,max=50"`
	Lokasi     string `json:"lokasi" validate:"omitempty,max=100"`
	Status     string `json:"status" validate:"omitempty,oneof=buka tutup"`
}

type BookingRequest struct {
	SlotID    uint   `json:"slot_id" validate:"required"`
	Topik     string `json:"topik" validate:"required,min=5,max=150"`
	Deskripsi string `json:"deskripsi" validate:"omitempty,max=2000"`
}

type CatatanRequest struct {
	CatatanDosen string `json:"catatan_dosen" validate:"required,min=3"`
}

type StatusRequest struct {
	Status string `json:"status" validate:"required,oneof=menunggu disetujui ditolak selesai dibatalkan"`
}
```

## Langkah 4 - CRUD Dosen

Daftar dengan pagination + pencarian (`?search=` dicocokkan ke nama, NIP, jurusan, tanpa nama tabel karena query tanpa JOIN), detail dengan Preload user, tambah, ubah, hapus (nanti hanya admin setelah jobdesk-2 memasang middleware). **Commit:** `feat: CRUD Dosen + pagination + pencarian` → push boleh.

**Path:** `backend/internal/handler/dosen.go`

```go
package handler

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"siapkonsul-backend/internal/model"
	"siapkonsul-backend/internal/util"
)

type DosenHandler struct{ DB *gorm.DB }

func (h *DosenHandler) List(c fiber.Ctx) error {
	page, limit, offset := util.Pagination(c)
	search := c.Query("search")
	var data []model.Dosen
	var total int64
	q := h.DB.Model(&model.Dosen{}).Preload("User")
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("nama LIKE ? OR nip LIKE ? OR jurusan LIKE ?", like, like, like)
	}
	q.Count(&total)
	if err := q.Order("id DESC").Limit(limit).Offset(offset).Find(&data).Error; err != nil {
		return util.Fail(c, "Gagal mengambil data", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Daftar dosen", fiber.Map{"items": data, "total": total, "page": page, "limit": limit})
}

func (h *DosenHandler) Detail(c fiber.Ctx) error {
	id := c.Params("id")
	var d model.Dosen
	if err := h.DB.Preload("User").First(&d, id).Error; err != nil {
		return util.Fail(c, "Dosen tidak ditemukan", fiber.StatusNotFound)
	}
	return util.Success(c, "Detail dosen", d)
}

func (h *DosenHandler) Create(c fiber.Ctx) error {
	var req model.DosenRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}
	d := model.Dosen{NIP: req.NIP, Nama: req.Nama, Jurusan: req.Jurusan, Ruangan: req.Ruangan, Minat: req.Minat, UserID: req.UserID}
	if err := h.DB.Create(&d).Error; err != nil {
		return util.Fail(c, "Gagal membuat dosen (NIP mungkin duplikat)", fiber.StatusBadRequest)
	}
	return util.Success(c, "Dosen dibuat", d, fiber.StatusCreated)
}

func (h *DosenHandler) Update(c fiber.Ctx) error {
	id := c.Params("id")
	var d model.Dosen
	if err := h.DB.First(&d, id).Error; err != nil {
		return util.Fail(c, "Dosen tidak ditemukan", fiber.StatusNotFound)
	}
	var req model.DosenRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}
	d.NIP, d.Nama, d.Jurusan, d.Ruangan, d.Minat = req.NIP, req.Nama, req.Jurusan, req.Ruangan, req.Minat
	if req.UserID != nil {
		d.UserID = req.UserID
	}
	h.DB.Save(&d)
	return util.Success(c, "Dosen diperbarui", d)
}

func (h *DosenHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")
	var d model.Dosen
	if err := h.DB.First(&d, id).Error; err != nil {
		return util.Fail(c, "Dosen tidak ditemukan", fiber.StatusNotFound)
	}
	h.DB.Delete(&d)
	return util.Success(c, "Dosen dihapus", nil)
}
```

## Langkah 5 - Router + main + seed (kerangka)

Router kerangka: status + route dosen. Catatan: route di langkah ini belum dilindungi middleware autentikasi, karena middleware milik jobdesk-2. Endpoint bisa dipanggil tanpa token di tahap ini. Jobdesk-2 memasang middleware di router; setelah itu tanpa token dijawab 401 dan pelanggaran role dijawab 403. **Commit:** `feat: router + main + seed` → push boleh.

**Path:** `backend/internal/router/router.go` (versi jobdesk-1, tanpa middleware)

```go
package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	recoverMw "github.com/gofiber/fiber/v3/middleware/recover"
	"gorm.io/gorm"
	"siapkonsul-backend/internal/config"
	"siapkonsul-backend/internal/handler"
	"siapkonsul-backend/internal/util"
)

func Setup(app *fiber.App, db *gorm.DB, cfg *config.Config) {
	app.Use(recoverMw.New())
	app.Use(logger.New())
	allowed := cfg.FrontendURL
	if allowed == "" {
		allowed = "*"
	}
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{allowed},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	}))

	authH := &handler.AuthHandler{}
	dosenH := &handler.DosenHandler{DB: db}

	app.Get("/api/status", func(c fiber.Ctx) error {
		return util.Success(c, "SiapKonsul API aktif", fiber.Map{"service": "siapkonsul", "version": "1.0.0"})
	})

	api := app.Group("/api")
	api.Post("/api/auth/register", authH.Register)
	api.Post("/api/auth/login", authH.Login)
	_ = authH

	dosen := api.Group("/dosen")
	dosen.Get("/", dosenH.List)
	dosen.Get("/:id", dosenH.Detail)
	dosen.Post("/", dosenH.Create)
	dosen.Put("/:id", dosenH.Update)
	dosen.Delete("/:id", dosenH.Delete)

	app.Use(func(c fiber.Ctx) error {
		return util.Fail(c, "Endpoint tidak ditemukan", fiber.StatusNotFound)
	})
}
```

> Catatan: file di atas versi tahap jobdesk-1 (auth handler masih kosong, tanpa middleware). Jobdesk-2 mengganti file ini dengan versi final bermiddleware + route auth/booking, jobdesk-3 menambahkan route `/api/slots`. Versi final sama persis dengan yang ada di repo sekarang.

Titik sisip untuk jobdesk lain:

- Jobdesk-2: import middleware, constructor `AuthHandler{DB, secret}`, grup `/api/auth` + `/api/bookings`, bungkus grup dengan `middleware.Auth(...)`, tambah `middleware.HanyaPeran(...)` sebelum handler tulis.
- Jobdesk-3: grup `/api/slots` tepat setelah grup dosen.

**Path:** `backend/cmd/api/main.go` (final, tidak diubah jobdesk lain)

```go
package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"siapkonsul-backend/internal/config"
	"siapkonsul-backend/internal/model"
	"siapkonsul-backend/internal/router"
)

func main() {
	cfg := config.Load()
	db, err := config.Connect(cfg)
	if err != nil {
		log.Fatal("gagal konek DB: ", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Dosen{}, &model.Slot{}, &model.Booking{}); err != nil {
		log.Fatal("migrasi gagal: ", err)
	}
	seedAccounts(db)

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{"sukses": false, "pesan": "Terjadi kesalahan"})
		},
	})
	router.Setup(app, db, cfg)
	log.Println("SiapKonsul jalan di port " + cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}

func seedAccounts(db *gorm.DB) {
	mk := func(nama, email, pass, role, nim string) model.User {
		var u model.User
		if err := db.Where("email = ?", email).First(&u).Error; err == nil {
			return u
		}
		hash, _ := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
		u = model.User{Nama: nama, Email: email, Password: string(hash), Role: role, NIM: nim}
		db.Create(&u)
		return u
	}
	mk("Admin SiapKonsul", "admin@siapkonsul.id", "admin123", "admin", "-")
	dosenUser := mk("Dr. Budi Santoso", "dosen@siapkonsul.id", "dosen123", "dosen", "198001012000")
	mk("Mahasiswa Demo", "mhs@siapkonsul.id", "mhs12345", "mahasiswa", "H1H024001")

	var cnt int64
	db.Model(&model.Dosen{}).Count(&cnt)
	if cnt == 0 {
		db.Create(&model.Dosen{UserID: &dosenUser.ID, NIP: "198001012000", Nama: "Dr. Budi Santoso", Jurusan: "Teknik Komputer", Ruangan: "R-204", Minat: "Skripsi, IoT, Web"})
		db.Create(&model.Dosen{NIP: "198205102005", Nama: "Dr. Siti Aminah", Jurusan: "Informatika", Ruangan: "R-101", Minat: "AI, Data Mining"})
	}
	db.Model(&model.Slot{}).Count(&cnt)
	if cnt == 0 {
		var d model.Dosen
		if err := db.First(&d).Error; err == nil {
			db.Create(&model.Slot{DosenID: d.ID, Tanggal: "2026-11-30", JamMulai: "10:00", JamSelesai: "12:00", Kuota: 5, Tersisa: 5, Lokasi: "Ruang R-204", Status: "buka"})
			db.Create(&model.Slot{DosenID: d.ID, Tanggal: "2026-12-01", JamMulai: "13:00", JamSelesai: "15:00", Kuota: 5, Tersisa: 5, Lokasi: "Ruang R-204", Status: "buka"})
		}
	}
}
```

## Langkah 6 - Dockerfile backend

**Path:** `backend/Dockerfile`

```dockerfile
FROM golang:1.23-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 go build -o server ./cmd/api

FROM alpine:latest
WORKDIR /app
COPY --from=build /app/server .
EXPOSE 3000
CMD ["./server"]
```

**Commit:** `chore: Dockerfile backend` → push boleh.

## Langkah 7 - Verifikasi backend

```bash
cd backend
go build ./...
go vet ./...
go run ./cmd/api   # API jalan di http://localhost:3000
```

Cek dengan curl (di tahap ini tanpa token, karena middleware baru dipasang jobdesk-2):

```bash
curl -s http://localhost:3000/api/status
# {"sukses":true,"pesan":"SiapKonsul API aktif","data":{...}}

curl -s "http://localhost:3000/api/dosen?page=1&limit=10"
# {"sukses":true,"pesan":"Daftar dosen","data":{"items":[...],"total":2,"page":1,"limit":10}}

curl -s "http://localhost:3000/api/dosen?search=budi"
# total 1 (Dr. Budi Santoso). Kalau 500 "no such column: nip",
# berarti tag column:nip terhapus. Kembalikan tagnya.
```

## Langkah 8 - Halaman Daftar Dosen

Halaman memakai kontrak `api()` dan `store` dari kerangka jobdesk-3. Tulis mengikuti kontrak itu. Tambahkan fungsi berikut di `frontend/app.js` (milikmu: `vDosen`, `cariDosen`, `pageDosen`, `formDosen`, `saveDosen`, `delDosen`), dan daftarkan `/dosen` di peta `routes` milik jobdesk-3. **Commit:** `feat: halaman Daftar Dosen` → push boleh.

Fungsi view Dosen (tambah di `app.js`, setelah `vDashboard`):

```js
async function vDosen() {
  const q = new URLSearchParams((location.hash.split("?")[1] || ""));
  const search = q.get("search") || "", page = q.get("page") || 1;
  const d = await api(`/api/dosen?search=${encodeURIComponent(search)}&page=${page}&limit=10`);
  const u = store.user;
  const perPage = 10;
  const totalPages = Math.max(1, Math.ceil((d.total || 0) / perPage));
  const rows = (d.items || []).map(x => `<tr><td>${x.nip}</td><td>${x.nama}</td><td>${x.jurusan || "-"}</td><td>${x.ruangan || "-"}</td>
  <td>${u.role === "admin" ? `<button type="button" class="ghost" onclick='formDosen(${JSON.stringify(x.id)})'>Ubah</button> <button type="button" class="danger" onclick="delDosen(${x.id})">Hapus</button>` : `<span class="muted small">${x.minat || ""}</span>`}</td></tr>`).join("");
  app.innerHTML = `<div class="gj-page"><div class="card"><h1>Data dosen (${d.total})</h1>
  <div class="toolbar"><label class="small muted" for="s">Cari</label><input id="s" placeholder="Nama, NIP, atau jurusan" value="${search}"/><button type="button" class="pri" onclick="cariDosen()">Cari dosen</button>
  ${u.role === "admin" ? `<button type="button" class="ghost" onclick="formDosen()">Tambah dosen</button>` : ""}</div>
  ${rows ? `<table><thead><tr><th>NIP</th><th>Nama</th><th>Jurusan</th><th>Ruangan</th><th>Aksi</th></tr></thead><tbody>${rows}</tbody></table>` : `<div class="empty"><b>Belum ada dosen yang cocok.</b><p class="small">Ubah kata kunci atau tambah data baru jika kamu admin.</p></div>`}
  <div class="pager"><button type="button" class="ghost" ${d.page <= 1 ? "disabled" : ""} onclick="pageDosen(-1)">Halaman sebelum</button> <button type="button" class="ghost" ${Number(d.page) >= totalPages ? "disabled" : ""} onclick="pageDosen(1)">Halaman berikut</button></div></div></div>`;
  window._dosenPage = Number(page);
  window._dosenPages = totalPages;
}
window.cariDosen = () => { location.hash = "#/dosen?search=" + encodeURIComponent($("#s").value) + "&page=1"; };
window.pageDosen = (n) => { const max = window._dosenPages || 1; const p = Math.min(max, Math.max(1, (window._dosenPage || 1) + n)); const s = ($("#s")?.value || ""); location.hash = `#/dosen?search=${encodeURIComponent(s)}&page=${p}`; };
window.formDosen = async (id) => {
  let v = { nip: "", nama: "", jurusan: "", ruangan: "", minat: "" };
  if (id) { const d = await api("/api/dosen/" + id); v = d; }
  openModal(`<h2 style="font-size:22px;margin-top:0">${id ? "Ubah" : "Tambah"} dosen</h2>
  <label class="f" for="f-nip">NIP</label><input id="f-nip" value="${v.nip || ""}"/>
  <label class="f" for="f-nama">Nama</label><input id="f-nama" value="${v.nama || ""}"/>
  <label class="f" for="f-jur">Jurusan</label><input id="f-jur" value="${v.jurusan || ""}"/>
  <label class="f" for="f-ruang">Ruangan</label><input id="f-ruang" value="${v.ruangan || ""}"/>
  <label class="f" for="f-minat">Minat bimbingan</label><input id="f-minat" value="${v.minat || ""}"/>
  <button type="button" class="pri" onclick="saveDosen(${id || "null"})">Simpan dosen</button> <button type="button" class="ghost" onclick="closeModal()">Batal</button>`);
};
window.saveDosen = async (id) => {
  const body = { nip: $("#f-nip").value, nama: $("#f-nama").value, jurusan: $("#f-jur").value, ruangan: $("#f-ruang").value, minat: $("#f-minat").value };
  if (id) await api("/api/dosen/" + id, { method: "PUT", body }); else await api("/api/dosen", { method: "POST", body });
  closeModal(); toast("Dosen tersimpan"); render();
};
window.delDosen = async (id) => { if (!confirm("Hapus dosen ini?")) return; await api("/api/dosen/" + id, { method: "DELETE" }); toast("Dosen dihapus"); render(); };
```

Cek frontend: `node --check app.js`, buka halaman Dosen, coba cari `budi` (ketemu 1), coba halaman berikut (mati kalau total <= 10).

## Checklist serah terima

- [ ] `go build ./...` dan `go vet ./...` hijau di folder `backend/`
- [ ] `GET /api/status` menjawab 200
- [ ] `GET /api/dosen` menjawab bentuk pagination `{items, total, page, limit}`
- [ ] `GET /api/dosen?search=budi` total 1, bukan 500
- [ ] Halaman Dosen mengikuti kontrak `api()`, `store`, modal, dan toast di `inisialisasi.md`
- [ ] Merge ke `main` via PR, 1 approve teman
