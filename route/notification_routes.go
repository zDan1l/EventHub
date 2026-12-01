package route

import (
	"eventhub/middleware"

	"github.com/gofiber/fiber/v2"
)

func registerNotificationRoutes(router fiber.Router, deps Dependencies) {
	authed := middleware.RequireAuth(deps.JWT, deps.TokenRepository)

	notifications := router.Group("/notifications", authed)
	notifications.Get("/", deps.NotificationService.List)
	notifications.Patch("/:id/read", deps.NotificationService.MarkRead)
}
