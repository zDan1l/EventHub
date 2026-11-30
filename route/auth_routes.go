package route

import (
	"eventhub/middleware"

	"github.com/gofiber/fiber/v2"
)

func registerAuthRoutes(router fiber.Router, deps Dependencies) {
	auth := router.Group("/auth")

	auth.Post("/register", deps.AuthService.Register)
	auth.Post("/login", deps.LoginRateLimit, deps.AuthService.Login)
	auth.Post("/refresh", deps.AuthService.Refresh)

	authed := middleware.RequireAuth(deps.JWT, deps.TokenRepository)
	auth.Post("/logout", authed, deps.AuthService.Logout)
	auth.Get("/me", authed, deps.AuthService.Me)
}
