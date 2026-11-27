# jobdesk-2 - Autentikasi & CRUD Booking

**CRUD milikmu (backend + halaman): Booking**

**Branch:** `jobdesk-2` (buat setelah `jobdesk-1` merge: `git checkout main && git pull && git checkout -b jobdesk-2`; merge via PR setelah checklist hijau).

Kamu membangun autentikasi (admin, dosen, mahasiswa) dan CRUD Booking end-to-end. Branch dari `main` terbaru yang sudah berisi `jobdesk-1`. Baca `inisialisasi.md` dulu, terutama kontrak di bagian 3.

## Langkah 1 - Middleware autentikasi + role

Memeriksa `Authorization: Bearer <token>`, menyimpan `user_id` dan `role` di `c.Locals`, dan membatasi role. Perhatian: middleware role harus ditulis SEBELUM handler di route, karena Fiber v3 menjalankan handler sesuai urutan penulisan. Jangan ubah signature-nya (kontrak di `inisialisasi.md` bagian 3.4). **Commit:** `feat: middleware autentikasi + role` → push boleh.

**Path:** `backend/internal/middleware/auth.go`

```go
package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"siapkonsul-backend/internal/util"
)

// Auth wajib: cek header Authorization: Bearer <token>
func Auth(secret string) fiber.Handler {
	return func(c fiber.Ctx) error {
		h := c.Get("Authorization")
		if h == "" || !strings.HasPrefix(h, "Bearer ") {
			return util.Fail(c, "Unauthorized: token tidak ditemukan", fiber.StatusUnauthorized)
		}
		tokenStr := strings.TrimPrefix(h, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "metode token tidak valid")
			}
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			return util.Fail(c, "Unauthorized: token tidak valid atau kedaluwarsa", fiber.StatusUnauthorized)
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return util.Fail(c, "Unauthorized: klaim token rusak", fiber.StatusUnauthorized)
		}
		uid, _ := claims["user_id"].(float64)
		role, _ := claims["role"].(string)
		c.Locals("user_id", uint(uid))
		c.Locals("role", role)
		return c.Next()
	}
}

// HanyaPeran: WAJIB diletakkan SEBELUM handler (Fiber v3 urut).
func HanyaPeran(roles ...string) fiber.Handler {
	allowed := map[string]bool{}
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c fiber.Ctx) error {
		role, _ := c.Locals("role").(string)
		if !allowed[role] {
			return util.Fail(c, "Forbidden: role tidak diizinkan", fiber.StatusForbidden)
		}
		return c.Next()
	}
}

func CurrentUser(c fiber.Ctx) (uint, string) {
	uid, _ := c.Locals("user_id").(uint)
	role, _ := c.Locals("role").(string)
	return uid, role
}
```

## Langkah 2 - Handler autentikasi

Registrasi (role selalu mahasiswa, registrasi publik tidak boleh memilih admin), login (JWT + masa kedaluwarsa), profil (token basi dijawab 401 supaya frontend otomatis lempar ke login), logout (token dihapus di frontend). Kata sandi disimpan sebagai hash bcrypt dan tidak pernah muncul di respons. **Commit:** `feat: autentikasi (register, login, profil, logout)` → push boleh.

**Path:** `backend/internal/handler/auth.go`

```go
package handler

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"siapkonsul-backend/internal/model"
	"siapkonsul-backend/internal/util"
	"siapkonsul-backend/internal/middleware"
)

type AuthHandler struct {
	DB        *gorm.DB
	JWTSecret string
	ExpHours  int
}

func (h *AuthHandler) Register(c fiber.Ctx) error {
	var req model.RegisterRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}
	var count int64
	h.DB.Model(&model.User{}).Where("email = ?", req.Email).Count(&count)
	if count > 0 {
		return util.Fail(c, "Email sudah terdaftar", fiber.StatusBadRequest)
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	u := model.User{Nama: req.Nama, Email: req.Email, Password: string(hash), Role: "mahasiswa", NIM: req.NIM}
	if err := h.DB.Create(&u).Error; err != nil {
		return util.Fail(c, "Gagal registrasi", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Registrasi berhasil", fiber.Map{"id": u.ID, "nama": u.Nama, "email": u.Email, "role": u.Role}, fiber.StatusCreated)
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req model.LoginRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}
	var u model.User
	if err := h.DB.Where("email = ?", req.Email).First(&u).Error; err != nil {
		return util.Fail(c, "Email atau password salah", fiber.StatusUnauthorized)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
		return util.Fail(c, "Email atau password salah", fiber.StatusUnauthorized)
	}
	exp := time.Now().Add(time.Duration(h.ExpHours) * time.Hour)
	claims := jwt.MapClaims{"user_id": u.ID, "role": u.Role, "exp": exp.Unix()}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(h.JWTSecret))
	if err != nil {
		return util.Fail(c, "Gagal membuat token", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Login berhasil", fiber.Map{
		"token": signed, "expired_at": exp,
		"user": fiber.Map{"id": u.ID, "nama": u.Nama, "email": u.Email, "role": u.Role},
	})
}

func (h *AuthHandler) Profil(c fiber.Ctx) error {
	uid, _ := middleware.CurrentUser(c)
	var u model.User
	if err := h.DB.First(&u, uid).Error; err != nil {
		return util.Fail(c, "Sesi tidak valid, silakan masuk ulang", fiber.StatusUnauthorized)
	}
	return util.Success(c, "Profil pengguna", fiber.Map{"id": u.ID, "nama": u.Nama, "email": u.Email, "role": u.Role, "nim": u.NIM})
}

func (h *AuthHandler) Logout(c fiber.Ctx) error {
	return util.Success(c, "Logout berhasil, hapus token di frontend", nil)
}
```

Catatan: `Profil` sengaja menjawab 401 (bukan 404) kalau user tidak ketemu, misalnya token lama menunjuk user yang sudah dihapus. Frontend memang dirancang untuk 401: sesi dihapus dan pengguna dilempar ke halaman login.

## Langkah 3 - CRUD Booking

Daftar dibatasi per role (mahasiswa: miliknya, dosen: slot miliknya, admin: semua) + Preload slot, dosen, mahasiswa. Buat booking memberi nomor antrean dan mengurangi kuota. Ubah status dan tulis catatan hanya dosen/admin. Batalkan mengembalikan kuota sekali. **Commit:** `feat: CRUD Booking + antrean + catatan` → push boleh.

**Path:** `backend/internal/handler/booking.go`

```go
package handler

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"siapkonsul-backend/internal/middleware"
	"siapkonsul-backend/internal/model"
	"siapkonsul-backend/internal/util"
)

type BookingHandler struct{ DB *gorm.DB }

func (h *BookingHandler) List(c fiber.Ctx) error {
	page, limit, offset := util.Pagination(c)
	status := c.Query("status")
	uid, role := middleware.CurrentUser(c)
	var data []model.Booking
	var total int64
	q := h.DB.Model(&model.Booking{}).Preload("Slot.Dosen").Preload("Mahasiswa")
	if status != "" {
		q = q.Where("bookings.status = ?", status)
	}
	if role == "mahasiswa" {
		q = q.Where("mahasiswa_id = ?", uid)
	} else if role == "dosen" {
		var d model.Dosen
		if err := h.DB.Where("user_id = ?", uid).First(&d).Error; err == nil {
			q = q.Joins("JOIN slots ON slots.id = bookings.slot_id").Where("slots.dosen_id = ?", d.ID)
		} else {
			return util.Success(c, "Daftar booking", fiber.Map{"items": []model.Booking{}, "total": 0, "page": page, "limit": limit})
		}
	}
	q.Count(&total)
	if err := q.Order("bookings.id DESC").Limit(limit).Offset(offset).Find(&data).Error; err != nil {
		return util.Fail(c, "Gagal mengambil booking", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Daftar booking", fiber.Map{"items": data, "total": total, "page": page, "limit": limit})
}

func (h *BookingHandler) Detail(c fiber.Ctx) error {
	var b model.Booking
	if err := h.DB.Preload("Slot.Dosen").Preload("Mahasiswa").First(&b, c.Params("id")).Error; err != nil {
		return util.Fail(c, "Booking tidak ditemukan", fiber.StatusNotFound)
	}
	uid, role := middleware.CurrentUser(c)
	if role == "mahasiswa" && b.MahasiswaID != uid {
		return util.Fail(c, "Forbidden: bukan booking Anda", fiber.StatusForbidden)
	}
	return util.Success(c, "Detail booking", b)
}

func (h *BookingHandler) Create(c fiber.Ctx) error {
	uid, _ := middleware.CurrentUser(c)
	var req model.BookingRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}
	var s model.Slot
	if err := h.DB.First(&s, req.SlotID).Error; err != nil {
		return util.Fail(c, "Slot tidak ditemukan", fiber.StatusNotFound)
	}
	if s.Status != "buka" || s.Tersisa <= 0 {
		return util.Fail(c, "Slot penuh atau tutup", fiber.StatusBadRequest)
	}
	var exist int64
	h.DB.Model(&model.Booking{}).Where("slot_id = ? AND mahasiswa_id = ? AND status IN ?", req.SlotID, uid, []string{"menunggu", "disetujui"}).Count(&exist)
	if exist > 0 {
		return util.Fail(c, "Anda sudah booking slot ini", fiber.StatusBadRequest)
	}
	var count int64
	h.DB.Model(&model.Booking{}).Where("slot_id = ?", req.SlotID).Count(&count)
	b := model.Booking{SlotID: req.SlotID, MahasiswaID: uid, Topik: req.Topik, Deskripsi: req.Deskripsi, Status: "menunggu", NoAntrean: int(count) + 1}
	if err := h.DB.Create(&b).Error; err != nil {
		return util.Fail(c, "Gagal membuat booking", fiber.StatusInternalServerError)
	}
	h.DB.Model(&s).Update("tersisa", s.Tersisa-1)
	h.DB.Preload("Slot.Dosen").Preload("Mahasiswa").First(&b, b.ID)
	return util.Success(c, "Booking dibuat", b, fiber.StatusCreated)
}

func (h *BookingHandler) UpdateStatus(c fiber.Ctx) error {
	var b model.Booking
	if err := h.DB.Preload("Slot").First(&b, c.Params("id")).Error; err != nil {
		return util.Fail(c, "Booking tidak ditemukan", fiber.StatusNotFound)
	}
	uid, role := middleware.CurrentUser(c)
	if role == "dosen" {
		var d model.Dosen
		if err := h.DB.Where("user_id = ?", uid).First(&d).Error; err != nil || d.ID != b.Slot.DosenID {
			return util.Fail(c, "Forbidden: bukan slot Anda", fiber.StatusForbidden)
		}
	}
	var req model.StatusRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}
	old := b.Status
	b.Status = req.Status
	h.DB.Save(&b)
	if (req.Status == "dibatalkan" || req.Status == "ditolak") && (old == "menunggu" || old == "disetujui") {
		h.DB.Model(&model.Slot{}).Where("id = ?", b.SlotID).Update("tersisa", gorm.Expr("tersisa + 1"))
	}
	return util.Success(c, "Status booking diperbarui", b)
}

func (h *BookingHandler) Catatan(c fiber.Ctx) error {
	var b model.Booking
	if err := h.DB.Preload("Slot").First(&b, c.Params("id")).Error; err != nil {
		return util.Fail(c, "Booking tidak ditemukan", fiber.StatusNotFound)
	}
	var req model.CatatanRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}
	b.CatatanDosen = req.CatatanDosen
	if b.Status == "disetujui" || b.Status == "menunggu" {
		b.Status = "selesai"
	}
	h.DB.Save(&b)
	return util.Success(c, "Catatan bimbingan disimpan", b)
}

func (h *BookingHandler) Delete(c fiber.Ctx) error {
	var b model.Booking
	if err := h.DB.First(&b, c.Params("id")).Error; err != nil {
		return util.Fail(c, "Booking tidak ditemukan", fiber.StatusNotFound)
	}
	uid, role := middleware.CurrentUser(c)
	if role == "mahasiswa" && b.MahasiswaID != uid {
		return util.Fail(c, "Forbidden: bukan booking Anda", fiber.StatusForbidden)
	}
	if b.Status == "menunggu" || b.Status == "disetujui" {
		h.DB.Model(&model.Slot{}).Where("id = ?", b.SlotID).Update("tersisa", gorm.Expr("tersisa + 1"))
	}
	h.DB.Delete(&b)
	return util.Success(c, "Booking dihapus/dibatalkan", nil)
}
```

## Langkah 4 - Router: route auth + booking + pasang middleware

Ganti `backend/internal/router/router.go` versi jobdesk-1 dengan versi final di bawah (tanpa bagian slot; jobdesk-3 menyisipkan grup `/api/slots` setelah grup dosen). Perhatikan `HanyaPeran` selalu SEBELUM handler. **Commit:** `feat: route auth + booking + middleware` → push boleh.

**Path:** `backend/internal/router/router.go` (versi kamu, sebelum slot masuk)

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
	"siapkonsul-backend/internal/middleware"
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

	authH := &handler.AuthHandler{DB: db, JWTSecret: cfg.JWTSecret, ExpHours: cfg.JWTExpiredHrs}
	dosenH := &handler.DosenHandler{DB: db}
	bookingH := &handler.BookingHandler{DB: db}

	app.Get("/api/status", func(c fiber.Ctx) error {
		return util.Success(c, "SiapKonsul API aktif", fiber.Map{"service": "siapkonsul", "version": "1.0.0"})
	})

	api := app.Group("/api")
	api.Post("/auth/register", authH.Register)
	api.Post("/auth/login", authH.Login)
	api.Get("/auth/profil", middleware.Auth(cfg.JWTSecret), authH.Profil)
	api.Post("/auth/logout", middleware.Auth(cfg.JWTSecret), authH.Logout)

	dosen := api.Group("/dosen", middleware.Auth(cfg.JWTSecret))
	dosen.Get("/", dosenH.List)
	dosen.Get("/:id", dosenH.Detail)
	dosen.Post("/", middleware.HanyaPeran("admin"), dosenH.Create)
	dosen.Put("/:id", middleware.HanyaPeran("admin"), dosenH.Update)
	dosen.Delete("/:id", middleware.HanyaPeran("admin"), dosenH.Delete)

	// TITIK SISIP jobdesk-3: grup /api/slots di sini.

	booking := api.Group("/bookings", middleware.Auth(cfg.JWTSecret))
	booking.Get("/", bookingH.List)
	booking.Get("/:id", bookingH.Detail)
	booking.Post("/", middleware.HanyaPeran("mahasiswa", "admin"), bookingH.Create)
	booking.Put("/:id/status", middleware.HanyaPeran("dosen", "admin"), bookingH.UpdateStatus)
	booking.Put("/:id/catatan", middleware.HanyaPeran("dosen", "admin"), bookingH.Catatan)
	booking.Delete("/:id", bookingH.Delete)

	app.Use(func(c fiber.Ctx) error {
		return util.Fail(c, "Endpoint tidak ditemukan", fiber.StatusNotFound)
	})
}
```

Tutup grup booking dan 404 handler seperti versi jobdesk-1.

## Langkah 5 - Verifikasi backend

```bash
cd backend
go build ./...
go vet ./...
go run ./cmd/api
```

Cek dengan curl (ganti TOKEN_* dengan token dari login):

```bash
# Registrasi (role di body diabaikan, akun baru selalu mahasiswa)
curl -s -X POST http://localhost:3000/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"nama":"Uji Coba","nim":"H1H024099","email":"uji@siapkonsul.id","password":"uji12345"}'
# {"sukses":true,"pesan":"Registrasi berhasil",...,"role":"mahasiswa"}

# Login 3 role demo
curl -s -X POST http://localhost:3000/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@siapkonsul.id","password":"admin123"}'
curl -s -X POST http://localhost:3000/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"dosen@siapkonsul.id","password":"dosen123"}'
curl -s -X POST http://localhost:3000/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"mhs@siapkonsul.id","password":"mhs12345"}'

# Tanpa token dijawab 401
curl -s http://localhost:3000/api/dosen
# {"sukses":false,"pesan":"Unauthorized: token tidak ditemukan"}

# Mahasiswa buat dosen dijawab 403 (bukti middleware role sebelum handler)
curl -s -X POST http://localhost:3000/api/dosen \
  -H "Authorization: Bearer TOKEN_MHS" -H "Content-Type: application/json" \
  -d '{"nip":"009","nama":"Uji","jurusan":"TI"}'
# {"sukses":false,"pesan":"Forbidden: role tidak diizinkan"}

# Validasi dijawab 422
curl -s -X POST http://localhost:3000/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"nama":"a","email":"salah","password":"1"}'
# {"sukses":false,"pesan":"Validasi gagal","errors":{...}}

# Booking: mahasiswa pesan slot 1 (dapat no_antrean, tersisa berkurang)
curl -s -X POST http://localhost:3000/api/bookings \
  -H "Authorization: Bearer TOKEN_MHS" -H "Content-Type: application/json" \
  -d '{"slot_id":1,"topik":"Revisi BAB 3 Skripsi","deskripsi":"Minta review"}'
# {"sukses":true,"pesan":"Booking dibuat",...}
```

## Langkah 6 - Halaman auth + Booking

Halaman memakai kontrak `api()`, `store`, modal, dan toast dari kerangka jobdesk-3. Tulis mengikuti kontrak itu. Tambahkan fungsi berikut di `frontend/app.js` (milikmu: auth + booking), dan pastikan `/login`, `/register`, `/bookings` ada di peta `routes` milik jobdesk-3. **Commit:** `feat: halaman auth + Booking` → push boleh, lalu `node --check app.js`.

Fungsi view auth (tambah di `app.js`):

```js
function vLogin() {
  app.innerHTML = `<div class="gj-page"><div class="card" style="max-width:480px;margin:40px auto;">
  <h1>Masuk</h1><p class="muted">Gunakan akun demo atau akun yang sudah terdaftar.</p>
  <label class="f" for="email">Email</label><input id="email" type="email" autocomplete="email" placeholder="nama@kampus.ac.id" />
  <label class="f" for="pass">Password</label><input id="pass" type="password" autocomplete="current-password" placeholder="Password" />
  <button type="button" class="pri" style="width:100%" onclick="doLogin()">Masuk ke dashboard</button>
  <p class="small muted">Demo: admin@siapkonsul.id/admin123, dosen@siapkonsul.id/dosen123, mhs@siapkonsul.id/mhs12345</p>
  <p class="small">Belum punya akun? <a href="#/register">Daftar sebagai mahasiswa</a></p></div></div>`;
}
window.doLogin = async () => {
  const email = $("#email").value, password = $("#pass").value;
  const d = await api("/api/auth/login", { method: "POST", body: { email, password } });
  store.set(d.token, d.user); toast("Masuk berhasil sebagai " + d.user.role); location.hash = "#/dashboard";
};
function vRegister() {
  app.innerHTML = `<div class="gj-page"><div class="card" style="max-width:480px;margin:40px auto;">
  <h1>Daftar mahasiswa</h1><p class="muted">Pendaftaran publik selalu menjadi peran mahasiswa.</p>
  <label class="f" for="nama">Nama lengkap</label><input id="nama" autocomplete="name" placeholder="Nama lengkap" />
  <label class="f" for="nim">NIM</label><input id="nim" placeholder="NIM" />
  <label class="f" for="email">Email</label><input id="email" type="email" autocomplete="email" placeholder="nama@kampus.ac.id" />
  <label class="f" for="pass">Password</label><input id="pass" type="password" autocomplete="new-password" placeholder="Minimal 8 karakter" />
  <button type="button" class="pri" style="width:100%" onclick="doReg()">Buat akun mahasiswa</button><p class="small"><a href="#/login">Sudah punya akun? Masuk</a></p></div></div>`;
}
window.doReg = async () => {
  await api("/api/auth/register", { method: "POST", body: { nama: $("#nama").value, nim: $("#nim").value, email: $("#email").value, password: $("#pass").value } });
  toast("Pendaftaran berhasil, silakan masuk"); location.hash = "#/login";
};
async function vProfil() {
  const d = await api("/api/auth/profil");
  app.innerHTML = `<div class="gj-page"><div class="card"><h1>Profil</h1><p><b>${d.nama}</b> ${badge(d.role)}</p><p class="muted">${d.email} • NIM: ${d.nim || "-"}</p></div></div>`;
}
```

Fungsi view Booking (tambah di `app.js`, setelah view auth):

```js
async function vBookings() {
  const q = new URLSearchParams((location.hash.split("?")[1] || ""));
  const status = q.get("status") || "";
  const d = await api(`/api/bookings?status=${status}&limit=20`);
  const u = store.user;
  const rows = (d.items || []).map(x => `<tr><td><span class="no-antrean">#${x.no_antrean}</span></td><td>${x.slot?.tanggal} ${x.slot?.jam_mulai}<br><span class="small muted">${x.slot?.dosen?.nama || ""}</span></td>
  <td>${x.mahasiswa?.nama || "-"}<br><span class="small muted">${x.mahasiswa?.email || ""}</span></td>
  <td><b>${x.topik}</b><br><span class="small muted">${(x.deskripsi || "").slice(0, 60)}</span>${x.catatan_dosen ? `<br><span class="small">Catatan: ${x.catatan_dosen}</span>` : ""}</td>
  <td>${badge(x.status)}</td><td>
  ${(u.role !== "mahasiswa") ? `<button type="button" class="ghost" onclick="setStatus(${x.id},'disetujui')">Setujui</button> <button type="button" class="ghost" onclick="setStatus(${x.id},'ditolak')">Tolak</button> <button type="button" class="ghost" onclick="formCatatan(${x.id})">Tulis catatan</button>` : ""}
  <button type="button" class="danger" onclick="delBooking(${x.id})">Batalkan</button></td></tr>`).join("");
  app.innerHTML = `<div class="gj-page"><div class="card"><h1>Booking dan antrean (${d.total})</h1>
  <div class="toolbar"><label class="small muted" for="b-st">Status</label><select id="b-st"><option value="">Semua</option>${["menunggu", "disetujui", "ditolak", "selesai", "dibatalkan"].map(s => `<option ${status === s ? "selected" : ""}>${s}</option>`).join("")}</select>
  <button type="button" class="pri" onclick="location.hash='#/bookings?status='+document.querySelector('#b-st').value">Filter booking</button></div>
  ${rows ? `<table><thead><tr><th>Antrean</th><th>Slot</th><th>Mahasiswa</th><th>Topik</th><th>Status</th><th>Aksi</th></tr></thead><tbody>${rows}</tbody></table>` : `<div class="empty"><b>Belum ada booking.</b><p class="small">Mahasiswa memesan dari halaman Slot. Dosen menyetujui dari halaman ini.</p></div>`}</div></div>`;
}
window.setStatus = async (id, s) => { await api(`/api/bookings/${id}/status`, { method: "PUT", body: { status: s } }); toast("Status menjadi " + s); render(); };
window.formCatatan = (id) => { openModal(`<h2 style="font-size:22px;margin-top:0">Catatan hasil bimbingan</h2><label class="f" for="c-note">Hasil dan tindak lanjut</label><textarea id="c-note" rows="4" placeholder="Tulis hasil dan tindak lanjut"></textarea><br><button type="button" class="pri" onclick="saveCatatan(${id})">Simpan dan selesaikan</button> <button type="button" class="ghost" onclick="closeModal()">Batal</button>`); };
window.saveCatatan = async (id) => { await api(`/api/bookings/${id}/catatan`, { method: "PUT", body: { catatan_dosen: $("#c-note").value } }); closeModal(); toast("Catatan disimpan"); render(); };
window.delBooking = async (id) => { if (!confirm("Batalkan atau hapus booking ini?")) return; await api("/api/bookings/" + id, { method: "DELETE" }); toast("Booking dibatalkan"); render(); };
window.bookingSlot = (id) => {
  openModal(`<h2 style="font-size:22px;margin-top:0">Pesan slot ini</h2><p class="small muted">Nomor antrean diberikan otomatis setelah booking tersimpan.</p>
  <label class="f" for="b-topik">Topik bimbingan</label><input id="b-topik" placeholder="Contoh: Revisi BAB 3 Skripsi" />
  <label class="f" for="b-desk">Deskripsi singkat (opsional)</label><textarea id="b-desk" rows="3" placeholder="Ceritakan kebutuhan bimbinganmu"></textarea>
  <button type="button" class="pri" onclick="saveBooking(${id})">Kirim booking</button> <button type="button" class="ghost" onclick="closeModal()">Batal</button>`);
};
window.saveBooking = async (id) => {
  const topik = $("#b-topik").value.trim();
  if (topik.length < 5) { toast("Topik minimal 5 karakter", "err"); $("#b-topik").focus(); return; }
  const deskripsi = $("#b-desk").value.trim();
  await api("/api/bookings", { method: "POST", body: { slot_id: id, topik, deskripsi } });
  closeModal(); toast("Booking berhasil. Cek menu Booking."); location.hash = "#/bookings";
};
```

Catatan: `bookingSlot` dipakai tombol di halaman Slot milik jobdesk-3, tapi fungsinya milikmu. Pastikan namanya sama persis.

## Checklist serah terima

- [ ] `go build ./...` dan `go vet ./...` hijau di folder `backend/`
- [ ] Registrasi dengan email baru selalu membuat akun mahasiswa
- [ ] Login 3 akun demo mengembalikan JWT + `user.role` yang benar
- [ ] `GET /api/auth/profil` dengan token menjawab 200; token basi dijawab 401
- [ ] Tanpa token dijawab 401; mahasiswa `POST /api/dosen` dijawab 403
- [ ] `GET /api/bookings` menjawab `{items, total, page, limit}` dengan Preload slot, dosen, mahasiswa
- [ ] Alur booking (pesan, setujui, catatan, selesai, batal) lolos curl
- [ ] Halaman login, register, profil, booking mengikuti kontrak `api()`, `store`, modal, dan toast
- [ ] Merge ke `main` via PR, 1 approve teman
