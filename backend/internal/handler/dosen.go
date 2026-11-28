package handler

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"siapkonsul-backend/internal/model"
	"siapkonsul-backend/internal/util"
)

type DosenHandler struct{ DB *gorm.DB }

func (h *DosenHandler) List(c fiber.Ctx) error {
	page, limit, offset := util.Pagination(c)
	search := strings.TrimSpace(c.Query("search"))
	var data []model.Dosen
	var total int64
	q := h.DB.Model(&model.Dosen{}).Preload("User")
	if search != "" {
		like := "%" + search + "%"
		// Gunakan LOWER() agar pencarian case-insensitive aman di SQLite, MySQL, dan PostgreSQL.
		q = q.Where("LOWER(nama) LIKE LOWER(?) OR LOWER(nip) LIKE LOWER(?) OR LOWER(jurusan) LIKE LOWER(?)", like, like, like)
	}
	if err := q.Count(&total).Error; err != nil {
		return util.Fail(c, "Gagal menghitung data dosen", fiber.StatusInternalServerError)
	}
	if err := q.Order("id DESC").Limit(limit).Offset(offset).Find(&data).Error; err != nil {
		return util.Fail(c, "Gagal mengambil data", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Daftar dosen", fiber.Map{"items": data, "total": total, "page": page, "limit": limit})
}

func (h *DosenHandler) Detail(c fiber.Ctx) error {
	id := c.Params("id")
	var d model.Dosen
	if err := h.DB.Preload("User").First(&d, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return util.Fail(c, "Dosen tidak ditemukan", fiber.StatusNotFound)
		}
		return util.Fail(c, "Gagal mengambil detail dosen", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Detail dosen", d)
}

func (h *DosenHandler) Create(c fiber.Ctx) error {
	var req model.DosenRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	req.NIP = strings.TrimSpace(req.NIP)
	req.Nama = strings.TrimSpace(req.Nama)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}
	// Jika admin mengisi email atau password opsional untuk membuat akun dosen, keduanya harus lengkap.
	if (req.Email != "" && req.Password == "") || (req.Email == "" && req.Password != "") {
		errs := map[string]string{}
		if req.Email == "" {
			errs["email"] = "email wajib diisi jika password akun dosen diisi"
		}
		if req.Password == "" {
			errs["password"] = "password wajib diisi jika email akun dosen diisi"
		}
		return util.Fail(c, "Validasi gagal", 422, errs)
	}
	if req.Email != "" && req.UserID != nil {
		return util.Fail(c, "Validasi gagal", 422, map[string]string{
			"email": "pilih salah satu: isi user_id atau buat akun baru via email+password",
		})
	}

	var nipExist int64
	if err := h.DB.Model(&model.Dosen{}).Where("LOWER(nip) = LOWER(?)", req.NIP).Count(&nipExist).Error; err != nil {
		return util.Fail(c, "Gagal memeriksa NIP", fiber.StatusInternalServerError)
	}
	if nipExist > 0 {
		return util.Fail(c, "NIP sudah terdaftar", fiber.StatusConflict, map[string]string{"nip": "NIP sudah terdaftar"})
	}

	var created model.Dosen
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		userID := req.UserID
		if req.Email != "" {
			var emailExist int64
			if err := tx.Model(&model.User{}).Where("LOWER(email) = LOWER(?)", req.Email).Count(&emailExist).Error; err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, "Gagal memeriksa email")
			}
			if emailExist > 0 {
				return fiber.NewError(fiber.StatusConflict, "Email akun dosen sudah terdaftar")
			}
			hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
			if err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, "Gagal memproses password")
			}
			u := model.User{
				Nama:     req.Nama,
				Email:    req.Email,
				Password: string(hash),
				Role:     "dosen",
				NIM:      req.NIP,
			}
			if err := tx.Create(&u).Error; err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, "Gagal membuat akun dosen")
			}
			userID = &u.ID
		} else if userID != nil {
			var u model.User
			if err := tx.First(&u, *userID).Error; err != nil {
				return fiber.NewError(fiber.StatusNotFound, "User terkait tidak ditemukan")
			}
		}

		d := model.Dosen{
			NIP:     req.NIP,
			Nama:    req.Nama,
			Jurusan: strings.TrimSpace(req.Jurusan),
			Ruangan: strings.TrimSpace(req.Ruangan),
			Minat:   strings.TrimSpace(req.Minat),
			UserID:  userID,
		}
		if err := tx.Create(&d).Error; err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Gagal membuat dosen")
		}
		if err := tx.Preload("User").First(&created, d.ID).Error; err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Gagal memuat dosen")
		}
		return nil
	})
	if err != nil {
		var fe *fiber.Error
		if errors.As(err, &fe) {
			return util.Fail(c, fe.Message, fe.Code)
		}
		return util.Fail(c, "Gagal membuat dosen", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Dosen dibuat", created, fiber.StatusCreated)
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
	req.NIP = strings.TrimSpace(req.NIP)
	req.Nama = strings.TrimSpace(req.Nama)
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}
	var dup int64
	if err := h.DB.Model(&model.Dosen{}).Where("LOWER(nip) = LOWER(?) AND id <> ?", req.NIP, d.ID).Count(&dup).Error; err != nil {
		return util.Fail(c, "Gagal memeriksa NIP", fiber.StatusInternalServerError)
	}
	if dup > 0 {
		return util.Fail(c, "NIP sudah digunakan dosen lain", fiber.StatusConflict, map[string]string{"nip": "NIP sudah terdaftar"})
	}
	d.NIP = req.NIP
	d.Nama = req.Nama
	d.Jurusan = strings.TrimSpace(req.Jurusan)
	d.Ruangan = strings.TrimSpace(req.Ruangan)
	d.Minat = strings.TrimSpace(req.Minat)
	if req.UserID != nil {
		var u model.User
		if err := h.DB.First(&u, *req.UserID).Error; err != nil {
			return util.Fail(c, "User terkait tidak ditemukan", fiber.StatusNotFound)
		}
		d.UserID = req.UserID
	}
	res := h.DB.Save(&d)
	if res.Error != nil {
		return util.Fail(c, "Gagal memperbarui dosen", fiber.StatusInternalServerError)
	}
	if res.RowsAffected == 0 {
		return util.Fail(c, "Dosen tidak ditemukan", fiber.StatusNotFound)
	}
	_ = h.DB.Preload("User").First(&d, d.ID)
	return util.Success(c, "Dosen diperbarui", d)
}

func (h *DosenHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")
	var d model.Dosen
	if err := h.DB.First(&d, id).Error; err != nil {
		return util.Fail(c, "Dosen tidak ditemukan", fiber.StatusNotFound)
	}
	// Tolak penghapusan jika dosen masih memiliki slot bimbingan agar integritas data terjaga.
	var slotCount int64
	if err := h.DB.Model(&model.Slot{}).Where("dosen_id = ?", d.ID).Count(&slotCount).Error; err != nil {
		return util.Fail(c, "Gagal memeriksa slot dosen", fiber.StatusInternalServerError)
	}
	if slotCount > 0 {
		return util.Fail(c, "Dosen tidak dapat dihapus karena masih memiliki slot bimbingan", fiber.StatusConflict)
	}
	res := h.DB.Delete(&d)
	if res.Error != nil {
		return util.Fail(c, "Gagal menghapus dosen", fiber.StatusInternalServerError)
	}
	if res.RowsAffected == 0 {
		return util.Fail(c, "Dosen tidak ditemukan", fiber.StatusNotFound)
	}
	return util.Success(c, "Dosen dihapus", nil)
}
