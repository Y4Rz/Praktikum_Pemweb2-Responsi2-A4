package handler

import (
	"strconv"

	"siapkonsul-backend/internal/middleware"
	"siapkonsul-backend/internal/model"
	"siapkonsul-backend/internal/util"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type SlotHandler struct{ DB *gorm.DB }

func (h *SlotHandler) List(c fiber.Ctx) error {
	page, limit, offset := util.Pagination(c)
	tanggal := c.Query("tanggal")
	status := c.Query("status")
	dosenID, _ := strconv.Atoi(c.Query("dosen_id", "0"))
	search := c.Query("search")
	var data []model.Slot
	var total int64
	q := h.DB.Model(&model.Slot{}).Preload("Dosen")
	if tanggal != "" {
		q = q.Where("tanggal = ?", tanggal)
	}
	if status != "" {
		q = q.Where("slots.status = ?", status)
	}
	if dosenID > 0 {
		q = q.Where("dosen_id = ?", dosenID)
	}
	if search != "" {
		q = q.Joins("JOIN dosens ON dosens.id = slots.dosen_id").Where("dosens.nama LIKE ? OR slots.lokasi LIKE ?", "%"+search+"%", "%"+search+"%")
	}
	q.Count(&total)
	if err := q.Order("tanggal ASC, jam_mulai ASC").Limit(limit).Offset(offset).Find(&data).Error; err != nil {
		return util.Fail(c, "Gagal mengambil slot", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Daftar slot", fiber.Map{"items": data, "total": total, "page": page, "limit": limit})
}

func (h *SlotHandler) Detail(c fiber.Ctx) error {
	var s model.Slot
	if err := h.DB.Preload("Dosen").First(&s, c.Params("id")).Error; err != nil {
		return util.Fail(c, "Slot tidak ditemukan", fiber.StatusNotFound)
	}
	return util.Success(c, "Detail slot", s)
}

func resolveDosenID(h *SlotHandler, c fiber.Ctx, reqDosenID uint) uint {
	uid, role := middleware.CurrentUser(c)
	if role == "dosen" {
		var d model.Dosen
		if err := h.DB.Where("user_id = ?", uid).First(&d).Error; err == nil {
			return d.ID
		}
	}
	return reqDosenID
}

func (h *SlotHandler) Create(c fiber.Ctx) error {
	var req model.SlotRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	dosenID := resolveDosenID(h, c, req.DosenID)
	if dosenID == 0 {
		return util.Fail(c, "dosen_id wajib diisi", fiber.StatusBadRequest)
	}
	req.DosenID = dosenID
	if ve := util.Validate(&struct {
		Tanggal    string `validate:"required"`
		JamMulai   string `validate:"required"`
		JamSelesai string `validate:"required"`
		Kuota      int    `validate:"required,min=1,max=50"`
	}{req.Tanggal, req.JamMulai, req.JamSelesai, req.Kuota}); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}
	var d model.Dosen
	if err := h.DB.First(&d, dosenID).Error; err != nil {
		return util.Fail(c, "Dosen tidak ditemukan", fiber.StatusBadRequest)
	}
	status := req.Status
	if status == "" {
		status = "buka"
	}
	s := model.Slot{DosenID: dosenID, Tanggal: req.Tanggal, JamMulai: req.JamMulai, JamSelesai: req.JamSelesai, Kuota: req.Kuota, Tersisa: req.Kuota, Lokasi: req.Lokasi, Status: status}
	if err := h.DB.Create(&s).Error; err != nil {
		return util.Fail(c, "Gagal membuat slot", fiber.StatusInternalServerError)
	}
	h.DB.Preload("Dosen").First(&s, s.ID)
	return util.Success(c, "Slot dibuat", s, fiber.StatusCreated)
}

func (h *SlotHandler) Update(c fiber.Ctx) error {
	var s model.Slot
	if err := h.DB.First(&s, c.Params("id")).Error; err != nil {
		return util.Fail(c, "Slot tidak ditemukan", fiber.StatusNotFound)
	}
	uid, role := middleware.CurrentUser(c)
	if role == "dosen" {
		var d model.Dosen
		if err := h.DB.Where("user_id = ?", uid).First(&d).Error; err != nil || d.ID != s.DosenID {
			return util.Fail(c, "Forbidden: bukan slot Anda", fiber.StatusForbidden)
		}
	}
	var req model.SlotRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	if req.Tanggal != "" {
		s.Tanggal = req.Tanggal
	}
	if req.JamMulai != "" {
		s.JamMulai = req.JamMulai
	}
	if req.JamSelesai != "" {
		s.JamSelesai = req.JamSelesai
	}
	if req.Lokasi != "" {
		s.Lokasi = req.Lokasi
	}
	if req.Status != "" {
		s.Status = req.Status
	}
	if req.Kuota > 0 {
		selisih := req.Kuota - s.Kuota
		s.Kuota = req.Kuota
		s.Tersisa += selisih
		if s.Tersisa < 0 {
			s.Tersisa = 0
		}
	}
	h.DB.Save(&s)
	return util.Success(c, "Slot diperbarui", s)
}

func (h *SlotHandler) Delete(c fiber.Ctx) error {
	var s model.Slot
	if err := h.DB.First(&s, c.Params("id")).Error; err != nil {
		return util.Fail(c, "Slot tidak ditemukan", fiber.StatusNotFound)
	}
	uid, role := middleware.CurrentUser(c)
	if role == "dosen" {
		var d model.Dosen
		if err := h.DB.Where("user_id = ?", uid).First(&d).Error; err != nil || d.ID != s.DosenID {
			return util.Fail(c, "Forbidden: bukan slot Anda", fiber.StatusForbidden)
		}
	}
	h.DB.Delete(&s)
	return util.Success(c, "Slot dihapus", nil)
}
