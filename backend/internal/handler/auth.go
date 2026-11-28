package handler

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"siapkonsul-backend/internal/middleware"
	"siapkonsul-backend/internal/model"
	"siapkonsul-backend/internal/util"
)

type AuthHandler struct {
	DB        *gorm.DB
	JWTSecret string
	ExpHours  int
}

func (h *AuthHandler) Register(c fiber.Ctx) error {
	var req model.RegisterRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	req.Nama = strings.TrimSpace(req.Nama)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.NIM = strings.TrimSpace(req.NIM)

	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}
	var count int64
	if err := h.DB.Model(&model.User{}).Where("LOWER(email) = LOWER(?)", req.Email).Count(&count).Error; err != nil {
		return util.Fail(c, "Gagal memeriksa email", fiber.StatusInternalServerError)
	}
	if count > 0 {
		return util.Fail(c, "Email sudah terdaftar", fiber.StatusConflict, map[string]string{
			"email": "email sudah terdaftar",
		})
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return util.Fail(c, "Gagal memproses password", fiber.StatusInternalServerError)
	}
	// Registrasi publik selalu menetapkan role mahasiswa.
	u := model.User{Nama: req.Nama, Email: req.Email, Password: string(hash), Role: "mahasiswa", NIM: req.NIM}
	if err := h.DB.Create(&u).Error; err != nil {
		return util.Fail(c, "Gagal registrasi", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Registrasi berhasil", fiber.Map{"id": u.ID, "nama": u.Nama, "email": u.Email, "role": u.Role}, fiber.StatusCreated)
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req model.LoginRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.Fail(c, "Input tidak valid", fiber.StatusBadRequest)
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if ve := util.Validate(&req); ve != nil {
		return util.Fail(c, "Validasi gagal", 422, ve)
	}
	var u model.User
	if err := h.DB.Where("LOWER(email) = LOWER(?)", req.Email).First(&u).Error; err != nil {
		return util.Fail(c, "Email atau password salah", fiber.StatusUnauthorized)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
		return util.Fail(c, "Email atau password salah", fiber.StatusUnauthorized)
	}
	exp := time.Now().Add(time.Duration(h.ExpHours) * time.Hour)
	claims := jwt.MapClaims{"user_id": u.ID, "role": u.Role, "exp": exp.Unix()}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(h.JWTSecret))
	if err != nil {
		return util.Fail(c, "Gagal membuat token", fiber.StatusInternalServerError)
	}
	return util.Success(c, "Login berhasil", fiber.Map{
		"token": signed, "expired_at": exp,
		"user": fiber.Map{"id": u.ID, "nama": u.Nama, "email": u.Email, "role": u.Role},
	})
}

func (h *AuthHandler) Profil(c fiber.Ctx) error {
	uid, _ := middleware.CurrentUser(c)
	var u model.User
	if err := h.DB.First(&u, uid).Error; err != nil {
		return util.Fail(c, "Sesi tidak valid, silakan masuk ulang", fiber.StatusUnauthorized)
	}
	return util.Success(c, "Profil pengguna", fiber.Map{"id": u.ID, "nama": u.Nama, "email": u.Email, "role": u.Role, "nim": u.NIM})
}

func (h *AuthHandler) Logout(c fiber.Ctx) error {
	// Stateless JWT: token dihapus di frontend. Endpoint ini untuk konsistensi.
	return util.Success(c, "Logout berhasil, hapus token di frontend", nil)
}
