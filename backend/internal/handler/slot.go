package handler

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"siapkonsul-backend/internal/middleware"
	"siapkonsul-backend/internal/model"
	"siapkonsul-backend/internal/util"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type SlotHandler struct{ DB *gorm.DB }

func (h *SlotHandler) List(c fiber.Ctx) error {
	page, limit, offset := util.Pagination(c)
	tanggal := strings.TrimSpace(c.Query("tanggal"))
	status := strings.TrimSpace(c.Query("status"))
	dosenID, _ := strconv.Atoi(c.Query("dosen_id", "0"))
	search := strings.TrimSpace(c.Query("search"))

	var data []model.Slot
	var total int64
	q := h.DB.Model(&model.Slot{}).Preload("Dosen")
	if tanggal != "" {
		q = q.Where("slots.tanggal = ?", tanggal)
	}
	if status != "" {
		q = q.Where("slots.status = ?", status)
	}
	if dosenID > 0 {
		q = q.Where("slots.dosen_id = ?", dosenID)
	}
	if search != "" {
		like := "%" + search + "%"
		// Gunakan LOWER() agar pencarian case-insensitive aman di SQLite, MySQL, dan PostgreSQL.
		q = q.Joins("JOIN dosens ON dosens.id = slots.dosen_id").
			Where("LOWER(dosens.nama) LIKE LOWER(?) OR LOWER(slots.lokasi) LIKE LOWER(?)", like, like)
	}
	if err := q.Count(&total).Error; err != nil {
		return util.Fail(c, "Gagal menghitung slot", fiber.StatusInternalServerError)
	}
	if err := q.Order("slots.tanggal ASC, slots.jam_mulai ASC").Limit(limit).Offset(offset).Find(&data).Error; err != nil {
		return util.Fail(c, "Gagal mengambil slot", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Daftar slot", fiber.Map{"items": data, "total": total, "page": page, "limit": limit})
}

func (h *SlotHandler) Detail(c fiber.Ctx) error {
	var s model.Slot
	if err := h.DB.Preload("Dosen").First(&s, c.Params("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return util.Fail(c, "Slot tidak ditemukan", fiber.StatusNotFound)
		}
		return util.Fail(c, "Gagal mengambil detail slot", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Detail slot", s)
}

func resolveDosenID(h *SlotHandler, c fiber.Ctx, reqDosenID uint) (uint, error) {
	uid, role := middleware.CurrentUser(c)
	if role == "dosen" {
		var d model.Dosen
		if err := h.DB.Where("user_id = ?", uid).First(&d).Error; err != nil {
			return 0, fiber.NewError(fiber.StatusForbidden, "Akun dosen belum terhubung ke profil dosen")
		}
		return d.ID, nil
	}
	return reqDosenID, nil
}

// validateSlotSchedule memeriksa format tanggal YYYY-MM-DD, tidak lampau (bila cekLampau=true),
// format jam HH:MM (24 jam), dan jam_selesai > jam_mulai.
func validateSlotSchedule(tanggal, jamMulai, jamSelesai string, cekLampau bool) map[string]string {
	errs := map[string]string{}

	parsedDate, err := time.Parse("2006-01-02", tanggal)
	if err != nil || parsedDate.Format("2006-01-02") != tanggal {
		errs["tanggal"] = "tanggal harus berformat YYYY-MM-DD dan valid"
	} else if cekLampau && tanggal < time.Now().Format("2006-01-02") {
		errs["tanggal"] = "tanggal tidak boleh di masa lalu"
	}

	tMulai, errMulai := time.Parse("15:04", jamMulai)
	if errMulai != nil || tMulai.Format("15:04") != jamMulai {
		errs["jam_mulai"] = "jam_mulai harus berformat HH:MM (24 jam)"
	}

	tSelesai, errSelesai := time.Parse("15:04", jamSelesai)
	if errSelesai != nil || tSelesai.Format("15:04") != jamSelesai {
		errs["jam_selesai"] = "jam_selesai harus berformat HH:MM (24 jam)"
	}

	if errMulai == nil && errSelesai == nil && tMulai.Format("15:04") == jamMulai && tSelesai.Format("15:04") == jamSelesai {
		if !tSelesai.After(tMulai) {
			errs["jam_selesai"] = "jam_selesai harus lebih besar dari jam_mulai"
		}
	}

	if len(errs) == 0 {
		return nil
	}
	return errs
}

func mergeErrors(a, b map[string]string) map[string]string {
	if len(a) == 0 && len(b) == 0 {
		return nil
	}
	out := map[string]string{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		if _, exists := out[k]; !exists {
			out[k] = v
		}
	}
	return out
}

func (h *SlotHandler) Create(c fiber.Ctx) error {
	var req model.SlotRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	req.Tanggal = strings.TrimSpace(req.Tanggal)
	req.JamMulai = strings.TrimSpace(req.JamMulai)
	req.JamSelesai = strings.TrimSpace(req.JamSelesai)
	req.Lokasi = strings.TrimSpace(req.Lokasi)
	req.Status = strings.TrimSpace(req.Status)

	dosenID, err := resolveDosenID(h, c, req.DosenID)
	if err != nil {
		var fe *fiber.Error
		if errors.As(err, &fe) {
			return util.Fail(c, fe.Message, fe.Code)
		}
		return util.Fail(c, "Gagal menentukan dosen", fiber.StatusBadRequest)
	}
	req.DosenID = dosenID

	ve := util.Validate(&req)
	se := validateSlotSchedule(req.Tanggal, req.JamMulai, req.JamSelesai, true)
	combined := mergeErrors(ve, se)
	if dosenID == 0 {
		combined = mergeErrors(combined, map[string]string{"dosen_id": "dosen_id wajib diisi"})
	}
	if combined != nil {
		return util.Fail(c, "Validasi gagal", 422, combined)
	}

	var d model.Dosen
	if err := h.DB.First(&d, dosenID).Error; err != nil {
		return util.Fail(c, "Dosen tidak ditemukan", fiber.StatusNotFound)
	}
	status := req.Status
	if status == "" {
		status = "buka"
	}
	s := model.Slot{
		DosenID:    dosenID,
		Tanggal:    req.Tanggal,
		JamMulai:   req.JamMulai,
		JamSelesai: req.JamSelesai,
		Kuota:      req.Kuota,
		Tersisa:    req.Kuota,
		Lokasi:     req.Lokasi,
		Status:     status,
	}
	if err := h.DB.Create(&s).Error; err != nil {
		return util.Fail(c, "Gagal membuat slot", fiber.StatusInternalServerError)
	}
	_ = h.DB.Preload("Dosen").First(&s, s.ID)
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
	var req model.SlotUpdateRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	req.Tanggal = strings.TrimSpace(req.Tanggal)
	req.JamMulai = strings.TrimSpace(req.JamMulai)
	req.JamSelesai = strings.TrimSpace(req.JamSelesai)
	req.Status = strings.TrimSpace(req.Status)

	ve := util.Validate(&req)
	tanggal := s.Tanggal
	cekLampau := false
	if req.Tanggal != "" {
		tanggal = req.Tanggal
		cekLampau = true
	}
	jamMulai := s.JamMulai
	if req.JamMulai != "" {
		jamMulai = req.JamMulai
	}
	jamSelesai := s.JamSelesai
	if req.JamSelesai != "" {
		jamSelesai = req.JamSelesai
	}
	se := validateSlotSchedule(tanggal, jamMulai, jamSelesai, cekLampau)
	if combined := mergeErrors(ve, se); combined != nil {
		return util.Fail(c, "Validasi gagal", 422, combined)
	}

	if role == "admin" && req.DosenID != nil && *req.DosenID > 0 && *req.DosenID != s.DosenID {
		var d model.Dosen
		if err := h.DB.First(&d, *req.DosenID).Error; err != nil {
			return util.Fail(c, "Dosen tidak ditemukan", fiber.StatusNotFound)
		}
		s.DosenID = *req.DosenID
	}
	s.Tanggal = tanggal
	s.JamMulai = jamMulai
	s.JamSelesai = jamSelesai
	if req.Lokasi != nil {
		s.Lokasi = strings.TrimSpace(*req.Lokasi)
	}
	if req.Status != "" {
		s.Status = req.Status
	}
	if req.Kuota != nil {
		selisih := *req.Kuota - s.Kuota
		s.Kuota = *req.Kuota
		s.Tersisa += selisih
		if s.Tersisa < 0 {
			s.Tersisa = 0
		}
		if s.Tersisa > s.Kuota {
			s.Tersisa = s.Kuota
		}
	}

	res := h.DB.Save(&s)
	if res.Error != nil {
		return util.Fail(c, "Gagal memperbarui slot", fiber.StatusInternalServerError)
	}
	if res.RowsAffected == 0 {
		return util.Fail(c, "Slot tidak ditemukan", fiber.StatusNotFound)
	}
	_ = h.DB.Preload("Dosen").First(&s, s.ID)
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
	// Tolak penghapusan jika slot masih memiliki booking aktif (menunggu/disetujui).
	var activeCount int64
	if err := h.DB.Model(&model.Booking{}).
		Where("slot_id = ? AND status IN ?", s.ID, []string{"menunggu", "disetujui"}).
		Count(&activeCount).Error; err != nil {
		return util.Fail(c, "Gagal memeriksa booking slot", fiber.StatusInternalServerError)
	}
	if activeCount > 0 {
		return util.Fail(c, "Slot tidak dapat dihapus karena masih memiliki booking aktif", fiber.StatusConflict)
	}
	res := h.DB.Delete(&s)
	if res.Error != nil {
		return util.Fail(c, "Slot tidak dapat dihapus karena masih terkait data booking", fiber.StatusConflict)
	}
	if res.RowsAffected == 0 {
		return util.Fail(c, "Slot tidak ditemukan", fiber.StatusNotFound)
	}
	return util.Success(c, "Slot dihapus", nil)
}
