package handler

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"siapkonsul-backend/internal/model"
)

func availabilitySlotTestDB(t *testing.T) (*gorm.DB, uint, uint) {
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
	if err := db.AutoMigrate(&model.User{}, &model.Dosen{}, &model.AvailabilitySlot{}); err != nil {
		t.Fatal(err)
	}
	user := model.User{Nama: "Dosen Budi", Email: "dosen@test.id", Password: "x", Role: "dosen"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	dosen := model.Dosen{UserID: &user.ID, NIP: "1", Nama: "Dr. Budi", Jurusan: "Informatika"}
	if err := db.Create(&dosen).Error; err != nil {
		t.Fatal(err)
	}
	return db, user.ID, dosen.ID
}

func availabilitySlotTestApp(db *gorm.DB, userID uint, role string) *fiber.App {
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals("user_id", userID)
		c.Locals("role", role)
		return c.Next()
	})
	h := &AvailabilitySlotHandler{DB: db}
	app.Get("/api/availability-slots", h.GetAllSlots)
	app.Get("/api/availability-slots/:id", h.GetSlotByID)
	app.Post("/api/availability-slots", h.CreateSlot)
	app.Put("/api/availability-slots/:id", h.UpdateSlot)
	app.Delete("/api/availability-slots/:id", h.DeleteSlot)
	return app
}

func requestAvailabilitySlot(t *testing.T, app *fiber.App, method, path, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, payload
}

func createSlotForTest(t *testing.T, app *fiber.App, body string) map[string]any {
	t.Helper()
	code, payload := requestAvailabilitySlot(t, app, "POST", "/api/availability-slots", body)
	if code != 201 {
		t.Fatalf("Create: status %d, body %v", code, payload)
	}
	return payload["data"].(map[string]any)
}

func futureDate(days int) string {
	return time.Now().AddDate(0, 0, days).Format("2006-01-02")
}

func TestAvailabilitySlotHandlerCRUD(t *testing.T) {
	db, uid, dosenID := availabilitySlotTestDB(t)
	app := availabilitySlotTestApp(db, uid, "dosen")
	base := "/api/availability-slots"
	tanggal := futureDate(2)

	body := fmt.Sprintf(`{"date":%q,"start_time":"08:00","end_time":"09:30","quota":3,"mode":"online","location":"R-204"}`, tanggal)
	created := createSlotForTest(t, app, body)
	if created["lecturer_id"].(float64) != float64(dosenID) {
		t.Fatalf("lecturer_id = %v, ingin %d", created["lecturer_id"], dosenID)
	}
	id := created["id"].(float64)

	code, payload := requestAvailabilitySlot(t, app, "GET", base, "")
	if code != 200 {
		t.Fatalf("List: status %d, body %v", code, payload)
	}
	listData := payload["data"].(map[string]any)
	if listData["total"].(float64) != 1 {
		t.Fatalf("List: data %v", listData)
	}

	code, payload = requestAvailabilitySlot(t, app, "GET", fmt.Sprintf("%s/%v", base, id), "")
	if code != 200 {
		t.Fatalf("Detail: status %d, body %v", code, payload)
	}

	code, payload = requestAvailabilitySlot(t, app, "PUT", fmt.Sprintf("%s/%v", base, id), `{"quota":5,"end_time":"10:00","is_open":false}`)
	if code != 200 {
		t.Fatalf("Update: status %d, body %v", code, payload)
	}
	updated := payload["data"].(map[string]any)
	if updated["quota"].(float64) != 5 || updated["end_time"] != "10:00" || updated["is_open"] != false {
		t.Fatalf("Update: data %v", updated)
	}

	code, payload = requestAvailabilitySlot(t, app, "DELETE", fmt.Sprintf("%s/%v", base, id), "")
	if code != 200 {
		t.Fatalf("Delete: status %d, body %v", code, payload)
	}
	code, payload = requestAvailabilitySlot(t, app, "GET", fmt.Sprintf("%s/%v", base, id), "")
	if code != 200 || payload["data"].(map[string]any)["is_open"] != false {
		t.Fatalf("Detail setelah delete: status %d, body %v", code, payload)
	}
}

func TestAvailabilitySlotOverlap(t *testing.T) {
	db, uid, _ := availabilitySlotTestDB(t)
	app := availabilitySlotTestApp(db, uid, "dosen")
	base := "/api/availability-slots"
	tanggal := futureDate(3)

	first := createSlotForTest(t, app, fmt.Sprintf(`{"date":%q,"start_time":"08:00","end_time":"09:00","quota":5}`, tanggal))
	second := createSlotForTest(t, app, fmt.Sprintf(`{"date":%q,"start_time":"10:00","end_time":"11:00","quota":5}`, tanggal))

	code, payload := requestAvailabilitySlot(t, app, "POST", base, fmt.Sprintf(`{"date":%q,"start_time":"08:30","end_time":"09:30","quota":5}`, tanggal))
	if code != 409 {
		t.Fatalf("Create overlap: status %d, body %v", code, payload)
	}
	code, payload = requestAvailabilitySlot(t, app, "POST", base, fmt.Sprintf(`{"date":%q,"start_time":"09:00","end_time":"10:00","quota":5}`, tanggal))
	if code != 201 {
		t.Fatalf("Create jadwal bersentuhan: status %d, body %v", code, payload)
	}
	code, payload = requestAvailabilitySlot(t, app, "PUT", fmt.Sprintf("%s/%v", base, second["id"].(float64)), `{"start_time":"08:30","end_time":"09:30"}`)
	if code != 409 {
		t.Fatalf("Update overlap: status %d, body %v", code, payload)
	}
	code, payload = requestAvailabilitySlot(t, app, "PUT", fmt.Sprintf("%s/%v", base, first["id"].(float64)), `{"end_time":"08:45"}`)
	if code != 200 {
		t.Fatalf("Update diri sendiri: status %d, body %v", code, payload)
	}
	code, payload = requestAvailabilitySlot(t, app, "POST", base, fmt.Sprintf(`{"date":%q,"start_time":"08:00","end_time":"09:00","quota":5}`, futureDate(4)))
	if code != 201 {
		t.Fatalf("Create tanggal lain: status %d, body %v", code, payload)
	}
}

func TestAvailabilitySlotAksesDanFilter(t *testing.T) {
	db, uid, _ := availabilitySlotTestDB(t)
	dosenApp := availabilitySlotTestApp(db, uid, "dosen")
	mahasiswaApp := availabilitySlotTestApp(db, uid, "mahasiswa")
	base := "/api/availability-slots"
	tanggal := futureDate(2)

	open := createSlotForTest(t, dosenApp, fmt.Sprintf(`{"date":%q,"start_time":"08:00","end_time":"09:00","quota":5}`, tanggal))
	closed := createSlotForTest(t, dosenApp, fmt.Sprintf(`{"date":%q,"start_time":"10:00","end_time":"11:00","quota":5,"is_open":false}`, tanggal))

	code, payload := requestAvailabilitySlot(t, mahasiswaApp, "GET", base, "")
	if code != 200 || payload["data"].(map[string]any)["total"].(float64) != 1 {
		t.Fatalf("Daftar mahasiswa: status %d, body %v", code, payload)
	}
	code, _ = requestAvailabilitySlot(t, mahasiswaApp, "GET", fmt.Sprintf("%s/%v", base, closed["id"].(float64)), "")
	if code != 404 {
		t.Fatalf("Detail jadwal tutup untuk mahasiswa: status %d", code)
	}
	code, payload = requestAvailabilitySlot(t, mahasiswaApp, "GET", base+"?search=Budi&mode=&date="+tanggal, "")
	if code != 200 || payload["data"].(map[string]any)["total"].(float64) != 1 {
		t.Fatalf("Filter search: status %d, body %v", code, payload)
	}
	code, payload = requestAvailabilitySlot(t, mahasiswaApp, "GET", base+"?search=TidakAda", "")
	if code != 200 || payload["data"].(map[string]any)["total"].(float64) != 0 {
		t.Fatalf("Filter search kosong: status %d, body %v", code, payload)
	}
	code, payload = requestAvailabilitySlot(t, dosenApp, "GET", base+"?page=2&limit=1", "")
	if code != 200 || len(payload["data"].(map[string]any)["items"].([]any)) != 1 {
		t.Fatalf("Pagination: status %d, body %v", code, payload)
	}
	if open["is_open"] != true {
		t.Fatalf("Jadwal pertama harus terbuka: %v", open)
	}
}

func TestAvailabilitySlotHandlerValidasi(t *testing.T) {
	db, uid, _ := availabilitySlotTestDB(t)
	app := availabilitySlotTestApp(db, uid, "dosen")
	base := "/api/availability-slots"
	cases := []string{
		`{"date":"2026-02-30","start_time":"08:00","end_time":"09:00","quota":2}`,
		`{"date":"2020-01-01","start_time":"08:00","end_time":"09:00","quota":2}`,
		`{"start_time":"08:00","end_time":"09:00","quota":2}`,
		fmt.Sprintf(`{"date":%q,"start_time":"10:00","end_time":"09:00","quota":2}`, futureDate(2)),
		fmt.Sprintf(`{"date":%q,"start_time":"08:00","end_time":"08:00","quota":2}`, futureDate(2)),
	}
	for _, body := range cases {
		code, payload := requestAvailabilitySlot(t, app, "POST", base, body)
		if code != 422 {
			t.Fatalf("validasi harus gagal untuk %s: status %d, body %v", body, code, payload)
		}
	}
}
