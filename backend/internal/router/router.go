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

	dosenH := &handler.DosenHandler{
		DB: db,
	}

	slotH := &handler.SlotHandler{
		DB: db,
	}

	bookingH := &handler.BookingHandler{
		DB: db,
	}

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

	api := app.Group("/api")
	auth := api.Group("/auth")

	auth.Post("/register", authH.Register)
	auth.Post("/login", authH.Login)

	authProtected := auth.Group(
		"",
		middleware.Auth(cfg.JWTSecret),
	)

	authProtected.Get("/profil", authH.Profil)
	authProtected.Post("/logout", authH.Logout)

	dosen := api.Group("/dosen")

	dosen.Get("/", dosenH.List)
	dosen.Get("/:id", dosenH.Detail)
	dosen.Post("/", dosenH.Create)
	dosen.Put("/:id", dosenH.Update)
	dosen.Delete("/:id", dosenH.Delete)

	slots := api.Group(
		"/slots",
		middleware.Auth(cfg.JWTSecret),
	)

	slots.Get("/", slotH.List)
	slots.Get("/:id", slotH.Detail)

	slotManage := slots.Group(
		"",
		middleware.HanyaPeran("dosen", "admin"),
	)

	slotManage.Post("/", slotH.Create)
	slotManage.Put("/:id", slotH.Update)
	slotManage.Delete("/:id", slotH.Delete)

	bookings := api.Group(
		"/bookings",
		middleware.Auth(cfg.JWTSecret),
	)

	bookings.Get("/", bookingH.List)
	bookings.Get("/:id", bookingH.Detail)
	bookings.Post("/", bookingH.Create)
	bookings.Put("/:id/status", bookingH.UpdateStatus)
	bookings.Put("/:id/catatan", bookingH.Catatan)
	bookings.Delete("/:id", bookingH.Delete)

	app.Use(func(c fiber.Ctx) error {
		return util.Fail(
			c,
			"Endpoint tidak ditemukan",
			fiber.StatusNotFound,
		)
	})
}
