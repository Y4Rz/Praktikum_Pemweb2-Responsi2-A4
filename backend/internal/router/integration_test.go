package router_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"siapkonsul-backend/internal/config"
	"siapkonsul-backend/internal/model"
	"siapkonsul-backend/internal/router"
)

func setupTestEnv(t *testing.T) (*fiber.App, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	if err := db.AutoMigrate(&model.User{}, &model.Dosen{}, &model.Slot{}, &model.Booking{}); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{
		Port:          "3000",
		JWTSecret:     "test-secret-key-minimal-32-karakter-aman-999",
		JWTExpiredHrs: 24,
		DBDriver:      "sqlite",
		FrontendURL:   "https://siapkonsul.example.com",
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			var fe *fiber.Error
			if errors.As(err, &fe) {
				msg := fe.Message
				if fe.Code >= 500 {
					msg = "Terjadi kesalahan pada server"
				}
				return c.Status(fe.Code).JSON(fiber.Map{"sukses": false, "pesan": msg})
			}
			return c.Status(500).JSON(fiber.Map{"sukses": false, "pesan": "Terjadi kesalahan pada server"})
		},
	})
	router.Setup(app, db, cfg)
	return app, db
}

func seedUser(t *testing.T, db *gorm.DB, nama, email, pass, role, nim string) model.User {
	t.Helper()
	hash, _ := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.MinCost)
	u := model.User{Nama: nama, Email: email, Password: string(hash), Role: role, NIM: nim}
	if err := db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	return u
}

func doReq(t *testing.T, app *fiber.App, method, path, token string, body any) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if s, ok := body.(string); ok {
			buf.WriteString(s)
		} else if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("gagal decode JSON status %d: %v", resp.StatusCode, err)
	}
	return resp.StatusCode, out
}

func loginToken(t *testing.T, app *fiber.App, email, password string) string {
	t.Helper()
	code, resp := doReq(t, app, "POST", "/api/auth/login", "", map[string]string{
		"email": email, "password": password,
	})
	if code != 200 {
		t.Fatalf("login %s gagal (%d): %v", email, code, resp)
	}
	return resp["data"].(map[string]any)["token"].(string)
}

func futureDay(days int) string {
	return time.Now().AddDate(0, 0, days).Format("2006-01-02")
}

func TestConfigJWTSecretValidation(t *testing.T) {
	bad := []string{
		"",
		"pendek",
		"ganti-secret-acak-panjang-di-production",
		"ganti-dengan-string-acak-minimal-32-karakter-abcdef123456",
		"GANTI_DENGAN_SECRET_ACAK_MINIMAL_32_KARAKTER",
	}
	for _, s := range bad {
		if err := config.ValidateJWTSecret(s); err == nil {
			t.Fatalf("secret %q seharusnya ditolak", s)
		}
	}
	if err := config.ValidateJWTSecret("a9f2d8c4e1b706395a2c4e6f801234567890abcd"); err != nil {
		t.Fatalf("secret valid ditolak: %v", err)
	}
}

func TestAuth401403422DanRegistrasi(t *testing.T) {
	app, db := setupTestEnv(t)
	seedUser(t, db, "Admin", "admin@test.id", "admin123", "admin", "-")

	// 401 tanpa token
	for _, ep := range []string{"/api/auth/profil", "/api/dosen", "/api/slots", "/api/bookings"} {
		code, _ := doReq(t, app, "GET", ep, "", nil)
		if code != 401 {
			t.Fatalf("GET %s tanpa token harus 401, dapat %d", ep, code)
		}
	}

	// Register valid: role selalu mahasiswa walau body mencoba isi role admin
	code, resp := doReq(t, app, "POST", "/api/auth/register", "", map[string]any{
		"nama": "Budi Mahasiswa", "email": "budi@mhs.id", "password": "password123", "nim": "H1H024001", "role": "admin",
	})
	if code != 201 {
		t.Fatalf("register harus 201, dapat %d: %v", code, resp)
	}
	if resp["data"].(map[string]any)["role"] != "mahasiswa" {
		t.Fatalf("register harus memaksa role mahasiswa, dapat: %v", resp["data"])
	}

	// Register email duplikat -> 409
	code, _ = doReq(t, app, "POST", "/api/auth/register", "", map[string]any{
		"nama": "Budi Lagi", "email": "BUDI@mhs.id", "password": "password123",
	})
	if code != 409 {
		t.Fatalf("register duplikat harus 409, dapat %d", code)
	}

	// Validasi 422 dengan kunci nama JSON
	code, resp = doReq(t, app, "POST", "/api/auth/register", "", map[string]any{
		"nama": "a", "email": "bukan-email", "password": "123",
	})
	if code != 422 {
		t.Fatalf("validasi gagal harus 422, dapat %d", code)
	}
	errs := resp["errors"].(map[string]any)
	if errs["nama"] == nil || errs["email"] == nil || errs["password"] == nil {
		t.Fatalf("errors harus memakai kunci JSON (nama, email, password), dapat: %v", errs)
	}

	// Login password salah -> 401
	code, _ = doReq(t, app, "POST", "/api/auth/login", "", map[string]string{
		"email": "budi@mhs.id", "password": "salah",
	})
	if code != 401 {
		t.Fatalf("login password salah harus 401, dapat %d", code)
	}

	mhsToken := loginToken(t, app, "budi@mhs.id", "password123")
	adminToken := loginToken(t, app, "admin@test.id", "admin123")

	// Mahasiswa ditolak buat dosen & buat slot (403)
	code, _ = doReq(t, app, "POST", "/api/dosen", mhsToken, map[string]string{"nip": "111", "nama": "Dr. X"})
	if code != 403 {
		t.Fatalf("mahasiswa buat dosen harus 403, dapat %d", code)
	}
	code, _ = doReq(t, app, "POST", "/api/slots", mhsToken, map[string]any{"tanggal": futureDay(1), "jam_mulai": "10:00", "jam_selesai": "11:00", "kuota": 2})
	if code != 403 {
		t.Fatalf("mahasiswa buat slot harus 403, dapat %d", code)
	}

	// Admin bisa buat dosen + akun login dosen sekaligus
	code, resp = doReq(t, app, "POST", "/api/dosen", adminToken, map[string]any{
		"nip": "19800101", "nama": "Dr. Budi Santoso", "jurusan": "Informatika",
		"email": "dr.budi@kampus.id", "password": "password123",
	})
	if code != 201 {
		t.Fatalf("admin buat dosen+akun harus 201, dapat %d: %v", code, resp)
	}
	// Password tidak boleh muncul
	if userObj, ok := resp["data"].(map[string]any)["user"].(map[string]any); ok {
		if _, hasPass := userObj["password"]; hasPass {
			t.Fatal("password tidak boleh muncul di respons dosen")
		}
	}
	// Dosen baru bisa login
	_ = loginToken(t, app, "dr.budi@kampus.id", "password123")
}

func TestSearchPaginationDanHapusTerproteksi(t *testing.T) {
	app, db := setupTestEnv(t)
	seedUser(t, db, "Admin", "admin@test.id", "admin123", "admin", "-")
	adminToken := loginToken(t, app, "admin@test.id", "admin123")

	_, d1Resp := doReq(t, app, "POST", "/api/dosen", adminToken, map[string]string{
		"nip": "1001", "nama": "Dr. Alpha Budi", "jurusan": "Informatika",
		"email": "alpha@kampus.id", "password": "password123",
	})
	d1ID := uint(d1Resp["data"].(map[string]any)["id"].(float64))
	_, d2Resp := doReq(t, app, "POST", "/api/dosen", adminToken, map[string]string{
		"nip": "1002", "nama": "Dr. Beta Citra", "jurusan": "Sistem Informasi",
	})
	d2ID := uint(d2Resp["data"].(map[string]any)["id"].(float64))

	// Case-insensitive search
	code, resp := doReq(t, app, "GET", "/api/dosen?search=ALPHA", adminToken, nil)
	if code != 200 || resp["data"].(map[string]any)["total"].(float64) != 1 {
		t.Fatalf("search case-insensitive gagal: %d %v", code, resp)
	}

	// Pagination
	code, resp = doReq(t, app, "GET", "/api/dosen?page=2&limit=1", adminToken, nil)
	if code != 200 || len(resp["data"].(map[string]any)["items"].([]any)) != 1 {
		t.Fatalf("pagination dosen gagal: %d %v", code, resp)
	}

	// Buat slot pada d1
	_, sResp := doReq(t, app, "POST", "/api/slots", adminToken, map[string]any{
		"dosen_id": d1ID, "tanggal": futureDay(2), "jam_mulai": "09:00", "jam_selesai": "11:00", "kuota": 3, "lokasi": "Ruang R-204",
	})
	sID := uint(sResp["data"].(map[string]any)["id"].(float64))

	// Search slot case-insensitive
	code, resp = doReq(t, app, "GET", "/api/slots?search=r-204", adminToken, nil)
	if code != 200 || resp["data"].(map[string]any)["total"].(float64) != 1 {
		t.Fatalf("search slot case-insensitive gagal: %d %v", code, resp)
	}

	// Hapus dosen yang masih punya slot -> 409
	code, _ = doReq(t, app, "DELETE", fmt.Sprintf("/api/dosen/%d", d1ID), adminToken, nil)
	if code != 409 {
		t.Fatalf("hapus dosen yang masih punya slot harus 409, dapat %d", code)
	}

	// Hapus dosen tanpa slot -> 200, lalu cek 404
	code, _ = doReq(t, app, "DELETE", fmt.Sprintf("/api/dosen/%d", d2ID), adminToken, nil)
	if code != 200 {
		t.Fatalf("hapus dosen kosong harus 200, dapat %d", code)
	}
	code, _ = doReq(t, app, "GET", fmt.Sprintf("/api/dosen/%d", d2ID), adminToken, nil)
	if code != 404 {
		t.Fatalf("detail dosen terhapus harus 404, dapat %d", code)
	}

	// Validasi slot Create & Update (422 + kunci JSON)
	for _, badBody := range []map[string]any{
		{"dosen_id": d1ID, "tanggal": "2020-01-01", "jam_mulai": "09:00", "jam_selesai": "10:00", "kuota": 2},
		{"dosen_id": d1ID, "tanggal": futureDay(2), "jam_mulai": "10:00", "jam_selesai": "09:00", "kuota": 2},
		{"dosen_id": d1ID, "tanggal": futureDay(2), "jam_mulai": "9:00", "jam_selesai": "10:00", "kuota": 2},
		{"dosen_id": d1ID, "tanggal": futureDay(2), "jam_mulai": "09:00", "jam_selesai": "10:00", "kuota": 60},
		{"dosen_id": d1ID, "tanggal": futureDay(2), "jam_mulai": "09:00", "jam_selesai": "10:00", "kuota": 2, "status": "ngasal"},
	} {
		c, r := doReq(t, app, "POST", "/api/slots", adminToken, badBody)
		if c != 422 {
			t.Fatalf("create slot invalid %v harus 422, dapat %d %v", badBody, c, r)
		}
	}
	code, _ = doReq(t, app, "PUT", fmt.Sprintf("/api/slots/%d", sID), adminToken, map[string]any{
		"jam_mulai": "14:00", "jam_selesai": "13:00",
	})
	if code != 422 {
		t.Fatalf("update slot jam invalid harus 422, dapat %d", code)
	}
}

func TestAlurBookingTransaksiKuotaDanOtorisasi(t *testing.T) {
	app, db := setupTestEnv(t)
	seedUser(t, db, "Admin", "admin@test.id", "admin123", "admin", "-")
	d1User := seedUser(t, db, "Dosen 1", "d1@test.id", "dosen123", "dosen", "111")
	d2User := seedUser(t, db, "Dosen 2", "d2@test.id", "dosen123", "dosen", "222")
	seedUser(t, db, "Mhs 1", "m1@test.id", "mhs12345", "mahasiswa", "H1")
	seedUser(t, db, "Mhs 2", "m2@test.id", "mhs12345", "mahasiswa", "H2")
	seedUser(t, db, "Mhs 3", "m3@test.id", "mhs12345", "mahasiswa", "H3")

	d1 := model.Dosen{UserID: &d1User.ID, NIP: "111", Nama: "Dr. Satu"}
	d2 := model.Dosen{UserID: &d2User.ID, NIP: "222", Nama: "Dr. Dua"}
	db.Create(&d1)
	db.Create(&d2)

	// Slot aktif kuota 2 dan slot lampau
	slotAktif := model.Slot{DosenID: d1.ID, Tanggal: futureDay(2), JamMulai: "09:00", JamSelesai: "11:00", Kuota: 2, Tersisa: 2, Lokasi: "R1", Status: "buka"}
	slotLampau := model.Slot{DosenID: d1.ID, Tanggal: futureDay(-1), JamMulai: "09:00", JamSelesai: "11:00", Kuota: 2, Tersisa: 2, Lokasi: "R1", Status: "buka"}
	db.Create(&slotAktif)
	db.Create(&slotLampau)

	d1Token := loginToken(t, app, "d1@test.id", "dosen123")
	d2Token := loginToken(t, app, "d2@test.id", "dosen123")
	m1Token := loginToken(t, app, "m1@test.id", "mhs12345")
	m2Token := loginToken(t, app, "m2@test.id", "mhs12345")
	m3Token := loginToken(t, app, "m3@test.id", "mhs12345")

	// Slot lampau ditolak (422)
	code, _ := doReq(t, app, "POST", "/api/bookings", m1Token, map[string]any{
		"slot_id": slotLampau.ID, "topik": "Bimbingan lampau",
	})
	if code != 422 {
		t.Fatalf("booking slot lampau harus 422, dapat %d", code)
	}

	// Mhs 1 booking -> antrean #1, tersisa = 1
	code, resp := doReq(t, app, "POST", "/api/bookings", m1Token, map[string]any{
		"slot_id": slotAktif.ID, "topik": "Revisi BAB 1", "deskripsi": "Awal",
	})
	if code != 201 {
		t.Fatalf("booking 1 harus 201, dapat %d: %v", code, resp)
	}
	b1 := resp["data"].(map[string]any)
	b1ID := uint(b1["id"].(float64))
	if b1["no_antrean"].(float64) != 1 {
		t.Fatalf("antrean pertama harus 1, dapat %v", b1["no_antrean"])
	}

	// Duplikat booking aktif oleh Mhs 1 -> 409
	code, _ = doReq(t, app, "POST", "/api/bookings", m1Token, map[string]any{
		"slot_id": slotAktif.ID, "topik": "Duplikat booking",
	})
	if code != 409 {
		t.Fatalf("duplikat booking harus 409, dapat %d", code)
	}

	// Mhs 1 ubah booking saat menunggu -> 200; Mhs 2 ubah booking Mhs 1 -> 403
	code, _ = doReq(t, app, "PUT", fmt.Sprintf("/api/bookings/%d", b1ID), m2Token, map[string]any{
		"topik": "Coba bajak topik",
	})
	if code != 403 {
		t.Fatalf("non-pemilik ubah booking harus 403, dapat %d", code)
	}
	code, resp = doReq(t, app, "PUT", fmt.Sprintf("/api/bookings/%d", b1ID), m1Token, map[string]any{
		"topik": "Revisi BAB 1 Final", "deskripsi": "Diperbarui",
	})
	if code != 200 || resp["data"].(map[string]any)["topik"] != "Revisi BAB 1 Final" {
		t.Fatalf("pemilik ubah booking menunggu gagal: %d %v", code, resp)
	}

	// Mhs 2 booking -> antrean #2, tersisa = 0
	code, resp = doReq(t, app, "POST", "/api/bookings", m2Token, map[string]any{
		"slot_id": slotAktif.ID, "topik": "Revisi BAB 2",
	})
	if code != 201 {
		t.Fatalf("booking 2 harus 201, dapat %d", code)
	}
	b2ID := uint(resp["data"].(map[string]any)["id"].(float64))

	// Mhs 3 booking saat kuota habis -> 422
	code, _ = doReq(t, app, "POST", "/api/bookings", m3Token, map[string]any{
		"slot_id": slotAktif.ID, "topik": "Kuota habis",
	})
	if code != 422 {
		t.Fatalf("kuota habis harus 422, dapat %d", code)
	}

	// Hapus slot saat masih punya booking aktif -> 409
	code, _ = doReq(t, app, "DELETE", fmt.Sprintf("/api/slots/%d", slotAktif.ID), d1Token, nil)
	if code != 409 {
		t.Fatalf("hapus slot punya booking aktif harus 409, dapat %d", code)
	}

	// Dosen 2 (bukan pemilik slot) tidak boleh detail, approve, catatan, atau delete booking -> 403
	for _, tc := range []struct{ method, url string; body any }{
		{"GET", fmt.Sprintf("/api/bookings/%d", b1ID), nil},
		{"PUT", fmt.Sprintf("/api/bookings/%d/status", b1ID), map[string]string{"status": "disetujui"}},
		{"PUT", fmt.Sprintf("/api/bookings/%d/catatan", b1ID), map[string]string{"catatan_dosen": "Oke"}},
		{"DELETE", fmt.Sprintf("/api/bookings/%d", b1ID), nil},
	} {
		c, _ := doReq(t, app, tc.method, tc.url, d2Token, tc.body)
		if c != 403 {
			t.Fatalf("dosen bukan pemilik %s %s harus 403, dapat %d", tc.method, tc.url, c)
		}
	}

	// Catatan sebelum disetujui -> 422
	code, _ = doReq(t, app, "PUT", fmt.Sprintf("/api/bookings/%d/catatan", b1ID), d1Token, map[string]string{"catatan_dosen": "Belum disetujui"})
	if code != 422 {
		t.Fatalf("catatan saat menunggu harus 422, dapat %d", code)
	}

	// Dosen 1 setujui b1 -> lalu tulis catatan -> otomatis selesai
	code, _ = doReq(t, app, "PUT", fmt.Sprintf("/api/bookings/%d/status", b1ID), d1Token, map[string]string{"status": "disetujui"})
	if code != 200 {
		t.Fatalf("setujui b1 harus 200, dapat %d", code)
	}
	// Ubah topik setelah disetujui harus ditolak (422)
	code, _ = doReq(t, app, "PUT", fmt.Sprintf("/api/bookings/%d", b1ID), m1Token, map[string]any{"topik": "Sudah disetujui"})
	if code != 422 {
		t.Fatalf("ubah topik setelah disetujui harus 422, dapat %d", code)
	}
	code, resp = doReq(t, app, "PUT", fmt.Sprintf("/api/bookings/%d/catatan", b1ID), d1Token, map[string]string{"catatan_dosen": "Lanjut BAB 2"})
	if code != 200 || resp["data"].(map[string]any)["status"] != "selesai" {
		t.Fatalf("catatan harus jadikan status selesai: %d %v", code, resp)
	}

	// Transisi ilegal dari status akhir selesai -> 422
	code, _ = doReq(t, app, "PUT", fmt.Sprintf("/api/bookings/%d/status", b1ID), d1Token, map[string]string{"status": "dibatalkan"})
	if code != 422 {
		t.Fatalf("ubah status akhir selesai harus 422, dapat %d", code)
	}

	// Mahasiswa 2 membatalkan via DELETE -> status menjadi dibatalkan (bukan hapus fisik) & kuota kembali 1
	code, _ = doReq(t, app, "DELETE", fmt.Sprintf("/api/bookings/%d", b2ID), m2Token, nil)
	if code != 200 {
		t.Fatalf("mahasiswa batalkan b2 harus 200, dapat %d", code)
	}
	var b2Row model.Booking
	if err := db.First(&b2Row, b2ID).Error; err != nil || b2Row.Status != "dibatalkan" {
		t.Fatalf("b2 harus tetap ada dengan status dibatalkan, dapat: err=%v status=%s", err, b2Row.Status)
	}
	var slotAfter model.Slot
	db.First(&slotAfter, slotAktif.ID)
	if slotAfter.Tersisa != 1 {
		t.Fatalf("kuota tersisa harus kembali jadi 1, dapat %d", slotAfter.Tersisa)
	}

	// Batalkan ulang -> 422 dan kuota tidak bertambah dua kali
	code, _ = doReq(t, app, "DELETE", fmt.Sprintf("/api/bookings/%d", b2ID), m2Token, nil)
	if code != 422 {
		t.Fatalf("batalkan ulang harus 422, dapat %d", code)
	}
	db.First(&slotAfter, slotAktif.ID)
	if slotAfter.Tersisa != 1 {
		t.Fatalf("kuota tidak boleh bertambah dua kali, dapat %d", slotAfter.Tersisa)
	}

	// Mhs 3 sekarang bisa booking karena kuota kembali 1, dan no_antrean = MAX+1 = 3
	code, resp = doReq(t, app, "POST", "/api/bookings", m3Token, map[string]any{
		"slot_id": slotAktif.ID, "topik": "Ambil kuota kembali",
	})
	if code != 201 || resp["data"].(map[string]any)["no_antrean"].(float64) != 3 {
		t.Fatalf("booking 3 harus 201 dengan no_antrean=3, dapat %d %v", code, resp)
	}
}
