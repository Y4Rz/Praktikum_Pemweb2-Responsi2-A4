package util

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestPaginationDefaultsAndBounds(t *testing.T) {
	app := fiber.New()
	app.Get("/p", func(c fiber.Ctx) error {
		page, limit, offset := Pagination(c)
		return Success(c, "ok", fiber.Map{"page": page, "limit": limit, "offset": offset})
	})

	cases := []struct {
		query      string
		wantPage   float64
		wantLimit  float64
		wantOffset float64
	}{
		{"", 1, 10, 0},
		{"?page=-3&limit=500", 1, 10, 0},
		{"?page=3&limit=20", 3, 20, 40},
	}

	for _, tc := range cases {
		req := httptest.NewRequest("GET", "/p"+tc.query, nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		data := body["data"].(map[string]any)
		if data["page"] != tc.wantPage || data["limit"] != tc.wantLimit || data["offset"] != tc.wantOffset {
			t.Fatalf("query %q: dapat %v, ingin page=%v limit=%v offset=%v", tc.query, data, tc.wantPage, tc.wantLimit, tc.wantOffset)
		}
	}
}

func TestValidateUsesJSONFieldNames(t *testing.T) {
	type sample struct {
		Topik    string `json:"topik" validate:"required,min=5"`
		JamMulai string `json:"jam_mulai" validate:"required"`
	}
	errs := Validate(&sample{Topik: "ab", JamMulai: ""})
	if errs == nil {
		t.Fatal("seharusnya gagal validasi")
	}
	if _, ok := errs["topik"]; !ok {
		t.Fatalf("kunci error harus 'topik' (nama JSON), dapat: %v", errs)
	}
	if _, ok := errs["jam_mulai"]; !ok {
		t.Fatalf("kunci error harus 'jam_mulai' (nama JSON), dapat: %v", errs)
	}
}
