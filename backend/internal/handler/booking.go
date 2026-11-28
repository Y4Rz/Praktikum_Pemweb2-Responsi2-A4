package handler

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"siapkonsul-backend/internal/middleware"
	"siapkonsul-backend/internal/model"
	"siapkonsul-backend/internal/util"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BookingHandler struct{ DB *gorm.DB }

// transisiStatusValid mendefinisikan alur perubahan status booking yang diizinkan.
var transisiStatusValid = map[string]map[string]bool{
	"menunggu":  {"disetujui": true, "ditolak": true, "dibatalkan": true},
	"disetujui": {"selesai": true, "dibatalkan": true},
}

func (h *BookingHandler) dosenIDOf(tx *gorm.DB, uid uint) (uint, bool) {
	var d model.Dosen
	if err := tx.Where("user_id = ?", uid).First(&d).Error; err != nil {
		return 0, false
	}
	return d.ID, true
}

func (h *BookingHandler) bolehLihat(uid uint, role string, b model.Booking) bool {
	if role == "admin" {
		return true
	}
	if role == "mahasiswa" {
		return b.MahasiswaID == uid
	}
	if role == "dosen" {
		dID, ok := h.dosenIDOf(h.DB, uid)
		return ok && dID == b.Slot.DosenID
	}
	return false
}

func (h *BookingHandler) List(c fiber.Ctx) error {
	page, limit, offset := util.Pagination(c)
	status := strings.TrimSpace(c.Query("status"))
	uid, role := middleware.CurrentUser(c)
	var data []model.Booking
	var total int64
	q := h.DB.Model(&model.Booking{}).Preload("Slot.Dosen").Preload("Mahasiswa")
	if status != "" {
		q = q.Where("bookings.status = ?", status)
	}
	if role == "mahasiswa" {
		q = q.Where("bookings.mahasiswa_id = ?", uid)
	} else if role == "dosen" {
		dID, ok := h.dosenIDOf(h.DB, uid)
		if !ok {
			return util.Success(c, "Daftar booking", fiber.Map{"items": []model.Booking{}, "total": 0, "page": page, "limit": limit})
		}
		q = q.Joins("JOIN slots ON slots.id = bookings.slot_id").Where("slots.dosen_id = ?", dID)
	}
	if err := q.Count(&total).Error; err != nil {
		return util.Fail(c, "Gagal menghitung booking", fiber.StatusInternalServerError)
	}
	if err := q.Order("bookings.id DESC").Limit(limit).Offset(offset).Find(&data).Error; err != nil {
		return util.Fail(c, "Gagal mengambil booking", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Daftar booking", fiber.Map{"items": data, "total": total, "page": page, "limit": limit})
}

func (h *BookingHandler) Detail(c fiber.Ctx) error {
	var b model.Booking
	if err := h.DB.Preload("Slot.Dosen").Preload("Mahasiswa").First(&b, c.Params("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return util.Fail(c, "Booking tidak ditemukan", fiber.StatusNotFound)
		}
		return util.Fail(c, "Gagal mengambil detail booking", fiber.StatusInternalServerError)
	}
	uid, role := middleware.CurrentUser(c)
	if !h.bolehLihat(uid, role, b) {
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
	req.Topik = strings.TrimSpace(req.Topik)
	req.Deskripsi = strings.TrimSpace(req.Deskripsi)
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}

	var b model.Booking
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		// Kunci baris slot selama transaksi agar pengurangan kuota dan nomor antrean aman dari race condition.
		var s model.Slot
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&s, req.SlotID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fiber.NewError(fiber.StatusNotFound, "Slot tidak ditemukan")
			}
			return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil slot")
		}

		now := time.Now()
		today := now.Format("2006-01-02")
		nowTime := now.Format("15:04")
		if s.Tanggal < today || (s.Tanggal == today && s.JamSelesai <= nowTime) {
			return fiber.NewError(422, "Slot bimbingan sudah lewat")
		}
		if s.Status != "buka" {
			return fiber.NewError(422, "Slot sedang tutup")
		}
		if s.Tersisa <= 0 {
			return fiber.NewError(422, "Kuota slot sudah penuh")
		}

		// Tolak duplikat booking aktif oleh mahasiswa yang sama pada slot yang sama.
		var exist int64
		if err := tx.Model(&model.Booking{}).
			Where("slot_id = ? AND mahasiswa_id = ? AND status IN ?", req.SlotID, uid, []string{"menunggu", "disetujui"}).
			Count(&exist).Error; err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Gagal memeriksa booking sebelumnya")
		}
		if exist > 0 {
			return fiber.NewError(fiber.StatusConflict, "Anda sudah memiliki booking aktif pada slot ini")
		}

		// Nomor antrean menggunakan MAX(no_antrean) + 1 per slot agar tidak pernah bentrok.
		var maxAntrean int
		if err := tx.Model(&model.Booking{}).
			Where("slot_id = ?", req.SlotID).
			Select("COALESCE(MAX(no_antrean), 0)").
			Scan(&maxAntrean).Error; err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Gagal menghitung nomor antrean")
		}

		res := tx.Model(&model.Slot{}).
			Where("id = ? AND tersisa > 0", s.ID).
			Update("tersisa", gorm.Expr("tersisa - 1"))
		if res.Error != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Gagal memperbarui kuota slot")
		}
		if res.RowsAffected == 0 {
			return fiber.NewError(422, "Kuota slot sudah penuh")
		}

		b = model.Booking{
			SlotID:      req.SlotID,
			MahasiswaID: uid,
			Topik:       req.Topik,
			Deskripsi:   req.Deskripsi,
			Status:      "menunggu",
			NoAntrean:   maxAntrean + 1,
		}
		if err := tx.Create(&b).Error; err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Gagal membuat booking")
		}
		return nil
	})
	if err != nil {
		var fe *fiber.Error
		if errors.As(err, &fe) {
			return util.Fail(c, fe.Message, fe.Code)
		}
		return util.Fail(c, "Gagal membuat booking", fiber.StatusInternalServerError)
	}

	_ = h.DB.Preload("Slot.Dosen").Preload("Mahasiswa").First(&b, b.ID)
	return util.Success(c, fmt.Sprintf("Booking dibuat, nomor antrean #%d", b.NoAntrean), b, fiber.StatusCreated)
}

func (h *BookingHandler) Update(c fiber.Ctx) error {
	var b model.Booking
	if err := h.DB.Preload("Slot").First(&b, c.Params("id")).Error; err != nil {
		return util.Fail(c, "Booking tidak ditemukan", fiber.StatusNotFound)
	}
	uid, role := middleware.CurrentUser(c)
	if role != "admin" && b.MahasiswaID != uid {
		return util.Fail(c, "Forbidden: bukan booking Anda", fiber.StatusForbidden)
	}
	if b.Status != "menunggu" {
		return util.Fail(c, "Booking hanya dapat diubah saat status menunggu", 422)
	}

	var req model.BookingUpdateRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	req.Topik = strings.TrimSpace(req.Topik)
	req.Deskripsi = strings.TrimSpace(req.Deskripsi)
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}

	b.Topik = req.Topik
	b.Deskripsi = req.Deskripsi
	res := h.DB.Save(&b)
	if res.Error != nil {
		return util.Fail(c, "Gagal memperbarui booking", fiber.StatusInternalServerError)
	}
	if res.RowsAffected == 0 {
		return util.Fail(c, "Booking tidak ditemukan", fiber.StatusNotFound)
	}
	_ = h.DB.Preload("Slot.Dosen").Preload("Mahasiswa").First(&b, b.ID)
	return util.Success(c, "Booking diperbarui", b)
}

func (h *BookingHandler) UpdateStatus(c fiber.Ctx) error {
	var req model.StatusRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}

	uid, role := middleware.CurrentUser(c)
	var b model.Booking
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Slot").First(&b, c.Params("id")).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fiber.NewError(fiber.StatusNotFound, "Booking tidak ditemukan")
			}
			return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil booking")
		}
		if role == "dosen" {
			dID, ok := h.dosenIDOf(tx, uid)
			if !ok || dID != b.Slot.DosenID {
				return fiber.NewError(fiber.StatusForbidden, "Forbidden: bukan slot Anda")
			}
		}

		nextMap, isActive := transisiStatusValid[b.Status]
		if !isActive {
			return fiber.NewError(422, "Status akhir tidak dapat diubah lagi")
		}
		if !nextMap[req.Status] {
			return fiber.NewError(422, fmt.Sprintf("Transisi status dari '%s' ke '%s' tidak diizinkan", b.Status, req.Status))
		}

		old := b.Status
		b.Status = req.Status
		res := tx.Save(&b)
		if res.Error != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Gagal memperbarui status booking")
		}
		if res.RowsAffected == 0 {
			return fiber.NewError(fiber.StatusNotFound, "Booking tidak ditemukan")
		}

		// Kembalikan kuota tepat sekali saat ditolak/dibatalkan dari status aktif.
		if (req.Status == "dibatalkan" || req.Status == "ditolak") && (old == "menunggu" || old == "disetujui") {
			if err := tx.Model(&model.Slot{}).Where("id = ?", b.SlotID).Update("tersisa", gorm.Expr("tersisa + 1")).Error; err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengembalikan kuota slot")
			}
		}
		return nil
	})
	if err != nil {
		var fe *fiber.Error
		if errors.As(err, &fe) {
			return util.Fail(c, fe.Message, fe.Code)
		}
		return util.Fail(c, "Gagal memperbarui status", fiber.StatusInternalServerError)
	}
	_ = h.DB.Preload("Slot.Dosen").Preload("Mahasiswa").First(&b, b.ID)
	return util.Success(c, "Status booking diperbarui", b)
}

func (h *BookingHandler) Catatan(c fiber.Ctx) error {
	var req model.CatatanRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	req.CatatanDosen = strings.TrimSpace(req.CatatanDosen)
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}

	uid, role := middleware.CurrentUser(c)
	var b model.Booking
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Slot").First(&b, c.Params("id")).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fiber.NewError(fiber.StatusNotFound, "Booking tidak ditemukan")
			}
			return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil booking")
		}
		if role == "dosen" {
			dID, ok := h.dosenIDOf(tx, uid)
			if !ok || dID != b.Slot.DosenID {
				return fiber.NewError(fiber.StatusForbidden, "Forbidden: bukan slot Anda")
			}
		}
		if b.Status != "disetujui" {
			return fiber.NewError(422, "Catatan hanya boleh ditulis saat status booking disetujui")
		}
		b.CatatanDosen = req.CatatanDosen
		b.Status = "selesai"
		res := tx.Save(&b)
		if res.Error != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Gagal menyimpan catatan")
		}
		if res.RowsAffected == 0 {
			return fiber.NewError(fiber.StatusNotFound, "Booking tidak ditemukan")
		}
		return nil
	})
	if err != nil {
		var fe *fiber.Error
		if errors.As(err, &fe) {
			return util.Fail(c, fe.Message, fe.Code)
		}
		return util.Fail(c, "Gagal menyimpan catatan", fiber.StatusInternalServerError)
	}
	_ = h.DB.Preload("Slot.Dosen").Preload("Mahasiswa").First(&b, b.ID)
	return util.Success(c, "Catatan bimbingan disimpan", b)
}

func (h *BookingHandler) Delete(c fiber.Ctx) error {
	uid, role := middleware.CurrentUser(c)
	var b model.Booking
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Slot").First(&b, c.Params("id")).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fiber.NewError(fiber.StatusNotFound, "Booking tidak ditemukan")
			}
			return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengambil booking")
		}
		if role == "mahasiswa" && b.MahasiswaID != uid {
			return fiber.NewError(fiber.StatusForbidden, "Forbidden: bukan booking Anda")
		}
		if role == "dosen" {
			dID, ok := h.dosenIDOf(tx, uid)
			if !ok || dID != b.Slot.DosenID {
				return fiber.NewError(fiber.StatusForbidden, "Forbidden: bukan slot Anda")
			}
		}

		isActive := b.Status == "menunggu" || b.Status == "disetujui"
		if role == "mahasiswa" || role == "dosen" {
			if !isActive {
				return fiber.NewError(422, "Booking yang sudah berakhir tidak dapat dibatalkan")
			}
			// Mahasiswa/dosen membatalkan = ubah status dibatalkan (bukan hapus fisik).
			b.Status = "dibatalkan"
			res := tx.Save(&b)
			if res.Error != nil {
				return fiber.NewError(fiber.StatusInternalServerError, "Gagal membatalkan booking")
			}
			if res.RowsAffected == 0 {
				return fiber.NewError(fiber.StatusNotFound, "Booking tidak ditemukan")
			}
			if err := tx.Model(&model.Slot{}).Where("id = ?", b.SlotID).Update("tersisa", gorm.Expr("tersisa + 1")).Error; err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengembalikan kuota slot")
			}
			return nil
		}

		// Admin dapat menghapus fisik; jika sebelumnya aktif, kembalikan kuota sekali.
		if isActive {
			if err := tx.Model(&model.Slot{}).Where("id = ?", b.SlotID).Update("tersisa", gorm.Expr("tersisa + 1")).Error; err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, "Gagal mengembalikan kuota slot")
			}
		}
		res := tx.Delete(&b)
		if res.Error != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Gagal menghapus booking")
		}
		if res.RowsAffected == 0 {
			return fiber.NewError(fiber.StatusNotFound, "Booking tidak ditemukan")
		}
		return nil
	})
	if err != nil {
		var fe *fiber.Error
		if errors.As(err, &fe) {
			return util.Fail(c, fe.Message, fe.Code)
		}
		return util.Fail(c, "Gagal membatalkan booking", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Booking dibatalkan", b)
}
