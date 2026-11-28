package handler

import (
	"siapkonsul-backend/internal/middleware"
	"siapkonsul-backend/internal/model"
	"siapkonsul-backend/internal/util"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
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
			// dosen tanpa profil: kembalikan kosong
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
	return util.Success(c, "Booking dibuat, nomor antrean #"+itoa(b.NoAntrean), b, fiber.StatusCreated)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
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
			// fallback: izinkan dosen mana pun? Ketat: tolak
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
	// kembalikan kuota jika dibatalkan/ditolak dari status aktif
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
