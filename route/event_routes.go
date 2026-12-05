package route

import (
	"eventhub/helper"
	"eventhub/middleware"

	"github.com/gofiber/fiber/v2"
)

func registerEventRoutes(router fiber.Router, deps Dependencies) {
	authed := middleware.RequireAuth(deps.JWT, deps.TokenRepository)
	admin := middleware.RequireRole(helper.RoleAdmin)

	events := router.Group("/events")
	events.Get("/", deps.EventService.GetAllEvents)
	events.Get("/:id", deps.EventService.GetEventByID)
	events.Post("/", authed, admin, deps.EventService.CreateEvent)
	events.Put("/:id", authed, admin, deps.EventService.UpdateEvent)
	events.Delete("/:id", authed, admin, deps.EventService.DeleteEvent)
}
