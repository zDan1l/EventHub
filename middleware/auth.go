package middleware

import (
	"strings"

	"eventhub/app/repository"
	"eventhub/helper"

	"github.com/gofiber/fiber/v2"
)

// RequireAuth memvalidasi access token (JWT) pada header Authorization,
// menolak token yang sudah di-blacklist, lalu menaruh user ke context request.
func RequireAuth(jwt *helper.JWTManager, tokens repository.TokenRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token, ok := bearerToken(c.Get(fiber.HeaderAuthorization))
		if !ok {
			return helper.Unauthorized("token akses tidak ditemukan")
		}

		claims, err := jwt.ParseAccessToken(token)
		if err != nil {
			return helper.Unauthorized("token akses tidak valid")
		}

		blacklisted, err := tokens.IsAccessTokenBlacklisted(c.UserContext(), claims.ID)
		if err != nil {
			return helper.Internal(err)
		}
		if blacklisted {
			return helper.Unauthorized("sesi sudah berakhir, silakan login kembali")
		}

		helper.SetCurrentUser(c, claims)
		return c.Next()
	}
}

func bearerToken(header string) (string, bool) {
	const prefix = "Bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", false
	}
	token := strings.TrimSpace(header[len(prefix):])
	if token == "" {
		return "", false
	}
	return token, true
}
