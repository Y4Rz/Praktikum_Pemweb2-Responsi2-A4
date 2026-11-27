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
	if err := h.DB.Delete(&model.Dosen{}, id).Error; err != nil {
		return util.Fail(c, "Gagal menghapus", fiber.StatusInternalServerError)
	}
	// RowsAffected check
	var count int64
	h.DB.Model(&model.Dosen{}).Where("id = ?", id).Count(&count)
	if count > 0 {
		// delete mungkin 0 rows
	}
	return util.Success(c, "Dosen dihapus", nil)
}
