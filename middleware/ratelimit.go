package middleware

import (
	"errors"
	"strings"
	"time"

	"eventhub/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

// LoginRateLimit membatasi percobaan login yang gagal per email.
// Penghitung disimpan di Redis (ratelimit:login:<email>), di-reset saat login berhasil.
func LoginRateLimit(rdb *redis.Client, maxAttempts int, block time.Duration) fiber.Handler {
	return func(c *fiber.Ctx) error {
		email := loginEmail(c)
		if email == "" {
			// tidak bisa menentukan kunci; serahkan ke handler untuk memvalidasi
			return c.Next()
		}

		key := "ratelimit:login:" + email
		ctx := c.UserContext()

		attempts, err := rdb.Get(ctx, key).Int()
		if err != nil && !errors.Is(err, redis.Nil) {
			return helper.Internal(err)
		}
		if attempts >= maxAttempts {
			return helper.TooManyRequests("terlalu banyak percobaan login, coba lagi beberapa saat")
		}

		nextErr := c.Next()

		var appErr *helper.AppError
		switch {
		case nextErr == nil:
			// login berhasil: hapus penghitung
			rdb.Del(ctx, key)
		case errors.As(nextErr, &appErr) && appErr.Status == fiber.StatusUnauthorized:
			// kredensial salah: tambah penghitung & perbarui masa blokir
			pipe := rdb.TxPipeline()
			pipe.Incr(ctx, key)
			pipe.Expire(ctx, key, block)
			_, _ = pipe.Exec(ctx)
		}

		return nextErr
	}
}

func loginEmail(c *fiber.Ctx) string {
	var body struct {
		Email string `json:"email"`
	}
	if err := c.BodyParser(&body); err != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(body.Email))
}
