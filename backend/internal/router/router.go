package router

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/limiter"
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

	origins := []string{"*"}
	if strings.TrimSpace(cfg.FrontendURL) != "" {
		parts := strings.Split(cfg.FrontendURL, ",")
		parsed := make([]string, 0, len(parts))
		for _, p := range parts {
			if s := strings.TrimSpace(p); s != "" {
				parsed = append(parsed, s)
			}
		}
		if len(parsed) > 0 {
			origins = parsed
		}
	}

	app.Use(cors.New(cors.Config{
		AllowOrigins: origins,
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"OPTIONS",
		},
	}))

	authH := &handler.AuthHandler{
		DB:        db,
		JWTSecret: cfg.JWTSecret,
		ExpHours:  cfg.JWTExpiredHrs,
	}
	dosenH := &handler.DosenHandler{DB: db}
	slotH := &handler.SlotHandler{DB: db}
	bookingH := &handler.BookingHandler{DB: db}

	app.Get("/api/status", func(c fiber.Ctx) error {
		return util.Success(
			c,
			"SiapKonsul API aktif",
			fiber.Map{
				"service": "siapkonsul",
				"version": "1.0.0",
			},
		)
	})

	// Rate limit login untuk mencegah brute-force password.
	loginLimiter := limiter.New(limiter.Config{
		Max:        60,
		Expiration: 1 * time.Minute,
		LimitReached: func(c fiber.Ctx) error {
			return util.Fail(c, "Terlalu banyak percobaan login, coba lagi sebentar", fiber.StatusTooManyRequests)
		},
	})

	api := app.Group("/api")
	auth := api.Group("/auth")
	auth.Post("/register", authH.Register)
	auth.Post("/login", loginLimiter, authH.Login)

	authProtected := auth.Group("", middleware.Auth(cfg.JWTSecret))
	authProtected.Get("/profil", authH.Profil)
	authProtected.Post("/logout", authH.Logout)

	dosen := api.Group("/dosen", middleware.Auth(cfg.JWTSecret))
	dosen.Get("/", dosenH.List)
	dosen.Get("/:id", dosenH.Detail)
	dosen.Post("/", middleware.HanyaPeran("admin"), dosenH.Create)
	dosen.Put("/:id", middleware.HanyaPeran("admin"), dosenH.Update)
	dosen.Delete("/:id", middleware.HanyaPeran("admin"), dosenH.Delete)

	slots := api.Group("/slots", middleware.Auth(cfg.JWTSecret))
	slots.Get("/", slotH.List)
	slots.Get("/:id", slotH.Detail)
	slotManage := slots.Group("", middleware.HanyaPeran("dosen", "admin"))
	slotManage.Post("/", slotH.Create)
	slotManage.Put("/:id", slotH.Update)
	slotManage.Delete("/:id", slotH.Delete)

	bookings := api.Group("/bookings", middleware.Auth(cfg.JWTSecret))
	bookings.Get("/", bookingH.List)
	bookings.Get("/:id", bookingH.Detail)
	bookings.Post("/", middleware.HanyaPeran("mahasiswa", "admin"), bookingH.Create)
	bookings.Put("/:id", middleware.HanyaPeran("mahasiswa", "admin"), bookingH.Update)
	bookings.Put("/:id/status", middleware.HanyaPeran("dosen", "admin"), bookingH.UpdateStatus)
	bookings.Put("/:id/catatan", middleware.HanyaPeran("dosen", "admin"), bookingH.Catatan)
	bookings.Delete("/:id", bookingH.Delete)

	app.Use(func(c fiber.Ctx) error {
		return util.Fail(
			c,
			"Endpoint tidak ditemukan",
			fiber.StatusNotFound,
		)
	})
}
