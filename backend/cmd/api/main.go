package main

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"siapkonsul-backend/internal/config"
	"siapkonsul-backend/internal/model"
	"siapkonsul-backend/internal/router"
)

func main() {
	cfg := config.Load()
	db, err := config.Connect(cfg)
	if err != nil {
		log.Fatal("gagal konek DB: ", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Dosen{}, &model.Slot{}, &model.Booking{}); err != nil {
		log.Fatal("migrasi gagal: ", err)
	}
	seedAccounts(db)

	app := fiber.New(fiber.Config{
		ErrorHandler: GlobalErrorHandler,
	})
	router.Setup(app, db, cfg)
	log.Println("SiapKonsul jalan di port " + cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}

// GlobalErrorHandler meneruskan kode & pesan aman untuk fiber.Error, serta menyembunyikan detail error 500.
func GlobalErrorHandler(c fiber.Ctx, err error) error {
	var fe *fiber.Error
	if errors.As(err, &fe) {
		pesan := pesanAmanFiberError(fe)
		return c.Status(fe.Code).JSON(fiber.Map{
			"sukses": false,
			"pesan":  pesan,
		})
	}
	log.Printf("error internal [%s %s]: %v", c.Method(), c.Path(), err)
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		"sukses": false,
		"pesan":  "Terjadi kesalahan pada server",
	})
}

func pesanAmanFiberError(fe *fiber.Error) string {
	switch fe.Code {
	case fiber.StatusNotFound:
		return "Endpoint tidak ditemukan"
	case fiber.StatusMethodNotAllowed:
		return "Metode HTTP tidak diizinkan"
	case fiber.StatusBadRequest:
		return "Permintaan tidak valid"
	case fiber.StatusUnauthorized:
		return "Unauthorized"
	case fiber.StatusForbidden:
		return "Forbidden"
	default:
		if fe.Code >= 500 {
			return "Terjadi kesalahan pada server"
		}
		if fe.Message != "" {
			return fe.Message
		}
		return "Permintaan gagal"
	}
}

func seedAccounts(db *gorm.DB) {
	mk := func(nama, email, pass, role, nim string) model.User {
		var u model.User
		if err := db.Where("email = ?", email).First(&u).Error; err == nil {
			return u
		}
		hash, _ := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
		u = model.User{Nama: nama, Email: email, Password: string(hash), Role: role, NIM: nim}
		db.Create(&u)
		return u
	}
	admin := mk("Admin SiapKonsul", "admin@siapkonsul.id", "admin123", "admin", "-")
	dosenUser := mk("Dr. Budi Santoso", "dosen@siapkonsul.id", "dosen123", "dosen", "198001012000")
	mk("Mahasiswa Demo", "mhs@siapkonsul.id", "mhs12345", "mahasiswa", "H1H024001")

	// profil dosen default
	var cnt int64
	db.Model(&model.Dosen{}).Count(&cnt)
	if cnt == 0 {
		db.Create(&model.Dosen{UserID: &dosenUser.ID, NIP: "198001012000", Nama: "Dr. Budi Santoso", Jurusan: "Teknik Komputer", Ruangan: "R-204", Minat: "Skripsi, IoT, Web"})
		db.Create(&model.Dosen{NIP: "198205102005", Nama: "Dr. Siti Aminah", Jurusan: "Informatika", Ruangan: "R-101", Minat: "AI, Data Mining"})
	}
	_ = admin

	// slot contoh jika kosong
	db.Model(&model.Slot{}).Count(&cnt)
	if cnt == 0 {
		var d model.Dosen
		if err := db.First(&d).Error; err == nil {
			db.Create(&model.Slot{DosenID: d.ID, Tanggal: "2026-11-30", JamMulai: "10:00", JamSelesai: "12:00", Kuota: 5, Tersisa: 5, Lokasi: "Ruang R-204", Status: "buka"})
			db.Create(&model.Slot{DosenID: d.ID, Tanggal: "2026-12-01", JamMulai: "13:00", JamSelesai: "15:00", Kuota: 5, Tersisa: 5, Lokasi: "Ruang R-204", Status: "buka"})
		}
	}
}
