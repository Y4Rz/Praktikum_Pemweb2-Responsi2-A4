package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	recoverMw "github.com/gofiber/fiber/v3/middleware/recover"
	"gorm.io/gorm"
	"siapkonsul-backend/internal/config"
	"siapkonsul-backend/internal/handler"
	"siapkonsul-backend/internal/middleware"
	"siapkonsul-backend/internal/util"
)

func Setup(app *fiber.App, db *gorm.DB, cfg *config.Config) {
	app.Use(recoverMw.New())
	app.Use(logger.New())

	allowed := cfg.FrontendURL
	if allowed == "" {
		allowed = "*"
	}
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{allowed},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	}))

	app.Use(func(c fiber.Ctx) error {
		defer func() {
			if r := recover(); r != nil {
				_ = util.Fail(c, "Terjadi kesalahan server", fiber.StatusInternalServerError)
			}
		}()
		return c.Next()
	})

	authH := &handler.AuthHandler{DB: db, JWTSecret: cfg.JWTSecret, ExpHours: cfg.JWTExpiredHrs}
	dosenH := &handler.DosenHandler{DB: db}
	slotH := &handler.SlotHandler{DB: db}
	bookingH := &handler.BookingHandler{DB: db}

	app.Get("/api/status", func(c fiber.Ctx) error {
		return util.Success(c, "SiapKonsul API aktif", fiber.Map{"service": "siapkonsul", "version": "1.0.0"})
	})

	api := app.Group("/api")
	// Auth publik
	api.Post("/auth/register", authH.Register)
	api.Post("/auth/login", authH.Login)
	// Auth perlu login
	api.Get("/auth/profil", middleware.Auth(cfg.JWTSecret), authH.Profil)
	api.Post("/auth/logout", middleware.Auth(cfg.JWTSecret), authH.Logout)

	// Dosen: lihat perlu login, ubah perlu admin
	dosen := api.Group("/dosen", middleware.Auth(cfg.JWTSecret))
	dosen.Get("/", dosenH.List)
	dosen.Get("/:id", dosenH.Detail)
	// PENTING: HanyaPeran SEBELUM handler
	dosen.Post("/", middleware.HanyaPeran("admin"), dosenH.Create)
	dosen.Put("/:id", middleware.HanyaPeran("admin"), dosenH.Update)
	dosen.Delete("/:id", middleware.HanyaPeran("admin"), dosenH.Delete)

	// Slot: lihat perlu login, ubah dosen+admin
	slot := api.Group("/slots", middleware.Auth(cfg.JWTSecret))
	slot.Get("/", slotH.List)
	slot.Get("/:id", slotH.Detail)
	slot.Post("/", middleware.HanyaPeran("dosen", "admin"), slotH.Create)
	slot.Put("/:id", middleware.HanyaPeran("dosen", "admin"), slotH.Update)
	slot.Delete("/:id", middleware.HanyaPeran("dosen", "admin"), slotH.Delete)

	// Booking
	booking := api.Group("/bookings", middleware.Auth(cfg.JWTSecret))
	booking.Get("/", bookingH.List)
	booking.Get("/:id", bookingH.Detail)
	booking.Post("/", middleware.HanyaPeran("mahasiswa", "admin"), bookingH.Create)
	booking.Put("/:id/status", middleware.HanyaPeran("dosen", "admin"), bookingH.UpdateStatus)
	booking.Put("/:id/catatan", middleware.HanyaPeran("dosen", "admin"), bookingH.Catatan)
	booking.Delete("/:id", bookingH.Delete)

	app.Use(func(c fiber.Ctx) error {
		return util.Fail(c, "Endpoint tidak ditemukan", fiber.StatusNotFound)
	})
}
