package middleware

import (
	"eventhub/helper"

	"github.com/gofiber/fiber/v2"
)

// RequireRole membatasi akses hanya untuk role tertentu.
// Wajib dipasang SETELAH RequireAuth karena membaca user dari context.
func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, ok := helper.CurrentUser(c)
		if !ok {
			return helper.Unauthorized("tidak terautentikasi")
		}

		for _, role := range roles {
			if claims.Role == role {
				return c.Next()
			}
		}

		return helper.Forbidden("akses ditolak untuk role ini")
	}
}
