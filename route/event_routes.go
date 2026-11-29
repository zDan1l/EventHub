package route

import "github.com/gofiber/fiber/v2"

func registerEventRoutes(router fiber.Router, deps Dependencies) {
	events := router.Group("/events")
	events.Get("/", deps.EventService.GetAllEvents)
	events.Post("/", deps.EventService.CreateEvent)
	events.Get("/:id", deps.EventService.GetEventByID)
	events.Put("/:id", deps.EventService.UpdateEvent)
	events.Delete("/:id", deps.EventService.DeleteEvent)
}
