package helper

import "github.com/gofiber/fiber/v2"

// Role yang dikenal sistem.
const (
	RoleAdmin   = "admin"
	RolePanitia = "panitia"
	RolePeserta = "peserta"
)

// localsUserKey adalah kunci penyimpanan Claims pada fiber.Ctx.Locals.
const localsUserKey = "currentUser"

// SetCurrentUser dipakai middleware auth untuk menaruh claims user ke context request.
func SetCurrentUser(c *fiber.Ctx, claims *Claims) {
	c.Locals(localsUserKey, claims)
}

// CurrentUser mengambil user yang sedang login dari context request.
// Mengembalikan false bila request belum melewati middleware auth.
func CurrentUser(c *fiber.Ctx) (*Claims, bool) {
	claims, ok := c.Locals(localsUserKey).(*Claims)
	return claims, ok
}
