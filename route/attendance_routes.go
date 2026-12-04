package route

import (
	"eventhub/helper"
	"eventhub/middleware"

	"github.com/gofiber/fiber/v2"
)

func registerAttendanceRoutes(router fiber.Router, deps Dependencies) {
	authed := middleware.RequireAuth(deps.JWT, deps.TokenRepository)
	panitia := middleware.RequireRole(helper.RolePanitia)

	router.Post("/events/:id/attendances", authed, panitia, deps.AttendanceService.CheckIn)
	router.Get("/events/:id/attendances", authed, panitia, deps.AttendanceService.List)
}
