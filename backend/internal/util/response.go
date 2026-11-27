package util

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
)

func Success(c fiber.Ctx, message string, data any, code ...int) error {
	status := fiber.StatusOK
	if len(code) > 0 {
		status = code[0]
	}
	return c.Status(status).JSON(fiber.Map{
		"sukses": true,
		"pesan":  message,
		"data":   data,
	})
}

func Fail(c fiber.Ctx, message string, code int, errors ...any) error {
	resp := fiber.Map{
		"sukses": false,
		"pesan":  message,
	}
	if len(errors) > 0 && errors[0] != nil {
		resp["errors"] = errors[0]
	}
	return c.Status(code).JSON(resp)
}

func Pagination(c fiber.Ctx) (page, limit, offset int) {
	page, _ = strconv.Atoi(c.Query("page", "1"))
	limit, _ = strconv.Atoi(c.Query("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset = (page - 1) * limit
	return
}
