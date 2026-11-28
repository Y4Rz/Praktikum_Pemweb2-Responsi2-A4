package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	recoverMw "github.com/gofiber/fiber/v3/middleware/recover"
	"gorm.io/gorm"
	"siapkonsul-backend/internal/config"
	"siapkonsul-backend/internal/handler"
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

	authH := &handler.AuthHandler{}
	dosenH := &handler.DosenHandler{DB: db}

	app.Get("/api/status", func(c fiber.Ctx) error {
		return util.Success(c, "SiapKonsul API aktif", fiber.Map{"service": "siapkonsul", "version": "1.0.0"})
	})

	api := app.Group("/api")
	api.Post("/api/auth/register", authH.Register)
	api.Post("/api/auth/login", authH.Login)
	_ = authH

	dosen := api.Group("/dosen")
	dosen.Get("/", dosenH.List)
	dosen.Get("/:id", dosenH.Detail)
	dosen.Post("/", dosenH.Create)
	dosen.Put("/:id", dosenH.Update)
	dosen.Delete("/:id", dosenH.Delete)

	app.Use(func(c fiber.Ctx) error {
		return util.Fail(c, "Endpoint tidak ditemukan", fiber.StatusNotFound)
	})
}
