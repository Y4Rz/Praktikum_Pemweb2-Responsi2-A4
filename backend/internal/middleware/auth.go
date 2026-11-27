package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"siapkonsul-backend/internal/util"
)

// Auth wajib: cek header Authorization: Bearer <token>
func Auth(secret string) fiber.Handler {
	return func(c fiber.Ctx) error {
		h := c.Get("Authorization")
		if h == "" || !strings.HasPrefix(h, "Bearer ") {
			return util.Fail(c, "Unauthorized: token tidak ditemukan", fiber.StatusUnauthorized)
		}
		tokenStr := strings.TrimPrefix(h, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "metode token tidak valid")
			}
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			return util.Fail(c, "Unauthorized: token tidak valid atau kedaluwarsa", fiber.StatusUnauthorized)
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return util.Fail(c, "Unauthorized: klaim token rusak", fiber.StatusUnauthorized)
		}
		uid, _ := claims["user_id"].(float64)
		role, _ := claims["role"].(string)
		c.Locals("user_id", uint(uid))
		c.Locals("role", role)
		return c.Next()
	}
}

// HanyaPeran: WAJIB diletakkan SEBELUM handler (Fiber v3 urut).
func HanyaPeran(roles ...string) fiber.Handler {
	allowed := map[string]bool{}
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c fiber.Ctx) error {
		role, _ := c.Locals("role").(string)
		if !allowed[role] {
			return util.Fail(c, "Forbidden: role tidak diizinkan", fiber.StatusForbidden)
		}
		return c.Next()
	}
}

func CurrentUser(c fiber.Ctx) (uint, string) {
	uid, _ := c.Locals("user_id").(uint)
	role, _ := c.Locals("role").(string)
	return uid, role
}
