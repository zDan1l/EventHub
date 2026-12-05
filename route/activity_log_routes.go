package route

import (
	"eventhub/helper"
	"eventhub/middleware"

	"github.com/gofiber/fiber/v2"
)

func registerActivityLogRoutes(router fiber.Router, deps Dependencies) {
	authed := middleware.RequireAuth(deps.JWT, deps.TokenRepository)
	admin := middleware.RequireRole(helper.RoleAdmin)

	router.Get("/activity-logs", authed, admin, deps.ActivityLogService.List)
}
