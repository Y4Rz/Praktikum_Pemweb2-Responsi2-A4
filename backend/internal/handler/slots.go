package handler

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"siapkonsul-backend/internal/middleware"
	"siapkonsul-backend/internal/model"
	"siapkonsul-backend/internal/util"
)

type AvailabilitySlotHandler struct{ DB *gorm.DB }

type availabilitySlotRequest struct {
	LecturerID uint   `json:"lecturer_id"`
	Date       string `json:"date" validate:"omitempty"`
	StartTime  string `json:"start_time" validate:"omitempty"`
	EndTime    string `json:"end_time" validate:"omitempty"`
	Quota      int    `json:"quota" validate:"omitempty,min=1"`
	Mode       string `json:"mode" validate:"omitempty,max=20"`
	Location   string `json:"location" validate:"omitempty,max=255"`
	IsOpen     *bool  `json:"is_open"`
}

func (h *AvailabilitySlotHandler) GetAllSlots(c fiber.Ctx) error {
	page, limit, offset := util.Pagination(c)
	lecturerID, _ := strconv.Atoi(c.Query("lecturer_id", "0"))
	date := c.Query("date")
	mode := c.Query("mode")
	search := c.Query("search")
	_, role := middleware.CurrentUser(c)

	var data []model.AvailabilitySlot
	var total int64
	q := h.DB.Model(&model.AvailabilitySlot{})
	if role == "mahasiswa" {
		q = q.Where("availability_slots.is_open = ?", true)
	}
	if lecturerID > 0 {
		q = q.Where("availability_slots.lecturer_id = ?", lecturerID)
	}
	if date != "" {
		q = q.Where("availability_slots.date = ?", date)
	}
	if mode != "" {
		q = q.Where("availability_slots.mode = ?", mode)
	}
	if isOpen, err := strconv.ParseBool(c.Query("is_open", "")); err == nil {
		q = q.Where("availability_slots.is_open = ?", isOpen)
	}
	if search != "" {
		q = q.Joins("JOIN dosens ON dosens.id = availability_slots.lecturer_id").Where("dosens.nama LIKE ?", "%"+search+"%")
	}
	q.Count(&total)
	if err := q.Order("date ASC, start_time ASC").Limit(limit).Offset(offset).Find(&data).Error; err != nil {
		return util.Fail(c, "Gagal mengambil jadwal", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Daftar jadwal", fiber.Map{"items": data, "total": total, "page": page, "limit": limit})
}

func (h *AvailabilitySlotHandler) GetSlotByID(c fiber.Ctx) error {
	var slot model.AvailabilitySlot
	if err := h.DB.First(&slot, c.Params("id")).Error; err != nil {
		return util.Fail(c, "Jadwal tidak ditemukan", fiber.StatusNotFound)
	}
	_, role := middleware.CurrentUser(c)
	if role == "mahasiswa" && !slot.IsOpen {
		return util.Fail(c, "Jadwal tidak ditemukan", fiber.StatusNotFound)
	}
	return util.Success(c, "Detail jadwal", slot)
}

func (h *AvailabilitySlotHandler) lecturerOf(c fiber.Ctx, requested uint) (uint, error) {
	uid, role := middleware.CurrentUser(c)
	if role == "dosen" {
		var d model.Dosen
		if err := h.DB.Where("user_id = ?", uid).First(&d).Error; err != nil {
			return 0, errors.New("profil dosen tidak ditemukan")
		}
		return d.ID, nil
	}
	if requested == 0 {
		return 0, errors.New("lecturer_id wajib diisi")
	}
	var d model.Dosen
	if err := h.DB.First(&d, requested).Error; err != nil {
		return 0, errors.New("dosen tidak ditemukan")
	}
	return requested, nil
}

func (h *AvailabilitySlotHandler) owns(c fiber.Ctx, slot model.AvailabilitySlot) bool {
	uid, role := middleware.CurrentUser(c)
	if role != "dosen" {
		return true
	}
	var d model.Dosen
	if err := h.DB.Where("user_id = ?", uid).First(&d).Error; err != nil {
		return false
	}
	return d.ID == slot.LecturerID
}

func (h *AvailabilitySlotHandler) bentrok(lecturerID uint, date, start, end string, excludeID uint) (bool, error) {
	q := h.DB.Model(&model.AvailabilitySlot{}).
		Where("lecturer_id = ? AND date = ? AND start_time < ? AND end_time > ?", lecturerID, date, end, start)
	if excludeID != 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (h *AvailabilitySlotHandler) CreateSlot(c fiber.Ctx) error {
	var req availabilitySlotRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}
	if req.Date == "" || req.StartTime == "" || req.EndTime == "" || req.Quota == 0 {
		return util.Fail(c, "Validasi gagal", 422, "date, start_time, end_time, dan quota wajib diisi")
	}
	if err := util.ValidateDate(req.Date); err != nil {
		return util.Fail(c, err.Error(), 422)
	}
	if err := util.ValidateTime(req.StartTime, req.EndTime); err != nil {
		return util.Fail(c, err.Error(), 422)
	}
	lecturerID, err := h.lecturerOf(c, req.LecturerID)
	if err != nil {
		return util.Fail(c, err.Error(), fiber.StatusBadRequest)
	}
	overlap, err := h.bentrok(lecturerID, req.Date, req.StartTime, req.EndTime, 0)
	if err != nil {
		return util.Fail(c, "Gagal memeriksa jadwal", fiber.StatusInternalServerError)
	}
	if overlap {
		return util.Fail(c, "jadwal konsultasi bertabrakan", fiber.StatusConflict)
	}
	isOpen := true
	if req.IsOpen != nil {
		isOpen = *req.IsOpen
	}
	slot := model.AvailabilitySlot{
		LecturerID: lecturerID,
		Date:       req.Date,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		Quota:      req.Quota,
		Mode:       req.Mode,
		Location:   req.Location,
		IsOpen:     isOpen,
	}
	if err := h.DB.Create(&slot).Error; err != nil {
		return util.Fail(c, "Gagal membuat jadwal", fiber.StatusInternalServerError)
	}
	if !isOpen {
		if err := h.DB.Model(&slot).Update("is_open", false).Error; err != nil {
			return util.Fail(c, "Gagal membuat jadwal", fiber.StatusInternalServerError)
		}
		slot.IsOpen = false
	}
	return util.Success(c, "Jadwal dibuat", slot, fiber.StatusCreated)
}

func (h *AvailabilitySlotHandler) UpdateSlot(c fiber.Ctx) error {
	var slot model.AvailabilitySlot
	if err := h.DB.First(&slot, c.Params("id")).Error; err != nil {
		return util.Fail(c, "Jadwal tidak ditemukan", fiber.StatusNotFound)
	}
	if !h.owns(c, slot) {
		return util.Fail(c, "Forbidden: bukan jadwal Anda", fiber.StatusForbidden)
	}
	var req availabilitySlotRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}
	if req.Date != "" {
		if err := util.ValidateDate(req.Date); err != nil {
			return util.Fail(c, err.Error(), 422)
		}
		slot.Date = req.Date
	}
	if req.StartTime != "" || req.EndTime != "" {
		start, end := req.StartTime, req.EndTime
		if start == "" {
			start = slot.StartTime
		}
		if end == "" {
			end = slot.EndTime
		}
		if err := util.ValidateTime(start, end); err != nil {
			return util.Fail(c, err.Error(), 422)
		}
		slot.StartTime, slot.EndTime = start, end
	}
	if req.Quota > 0 {
		slot.Quota = req.Quota
	}
	if req.Mode != "" {
		slot.Mode = req.Mode
	}
	if req.Location != "" {
		slot.Location = req.Location
	}
	if req.IsOpen != nil {
		slot.IsOpen = *req.IsOpen
	}
	if req.LecturerID > 0 && req.LecturerID != slot.LecturerID {
		if _, role := middleware.CurrentUser(c); role != "admin" {
			return util.Fail(c, "Forbidden: hanya admin yang dapat memindahkan jadwal", fiber.StatusForbidden)
		}
		if _, err := h.lecturerOf(c, req.LecturerID); err != nil {
			return util.Fail(c, err.Error(), fiber.StatusBadRequest)
		}
		slot.LecturerID = req.LecturerID
	}
	overlap, err := h.bentrok(slot.LecturerID, slot.Date, slot.StartTime, slot.EndTime, slot.ID)
	if err != nil {
		return util.Fail(c, "Gagal memeriksa jadwal", fiber.StatusInternalServerError)
	}
	if overlap {
		return util.Fail(c, "jadwal konsultasi bertabrakan", fiber.StatusConflict)
	}
	if err := h.DB.Save(&slot).Error; err != nil {
		return util.Fail(c, "Gagal memperbarui jadwal", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Jadwal diperbarui", slot)
}

func (h *AvailabilitySlotHandler) DeleteSlot(c fiber.Ctx) error {
	var slot model.AvailabilitySlot
	if err := h.DB.First(&slot, c.Params("id")).Error; err != nil {
		return util.Fail(c, "Jadwal tidak ditemukan", fiber.StatusNotFound)
	}
	if !h.owns(c, slot) {
		return util.Fail(c, "Forbidden: bukan jadwal Anda", fiber.StatusForbidden)
	}
	force, _ := strconv.ParseBool(c.Query("force", "false"))
	_, role := middleware.CurrentUser(c)
	if force && role == "admin" {
		if err := h.DB.Delete(&slot).Error; err != nil {
			return util.Fail(c, "Gagal menghapus jadwal", fiber.StatusInternalServerError)
		}
		return util.Success(c, "Jadwal dihapus", nil)
	}
	slot.IsOpen = false
	if err := h.DB.Save(&slot).Error; err != nil {
		return util.Fail(c, "Gagal menutup jadwal", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Jadwal ditutup", nil)
}
