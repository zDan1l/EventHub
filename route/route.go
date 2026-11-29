package route

import (
	"eventhub/app/service"
	"eventhub/helper"
	"eventhub/middleware"

	"github.com/gofiber/fiber/v2"
)

// Dependencies menampung seluruh service & komponen yang dibutuhkan route.
// Tiap fitur menambahkan field-nya sendiri di sini.
type Dependencies struct {
	EventService *service.EventService
}

// Setup mendaftarkan seluruh endpoint di bawah /api/v1.
// Tiap fitur punya file register-nya sendiri (register<Fitur>Routes).
func Setup(app *fiber.App, deps Dependencies) {
	app.Get("/health", healthCheck)

	api := app.Group("/api")
	api.Use(middleware.RequireJSON)
	v1 := api.Group("/v1")

	registerEventRoutes(v1, deps)
}

func healthCheck(c *fiber.Ctx) error {
	return helper.Success(c, fiber.StatusOK, "service berjalan", fiber.Map{
		"service": "EventHub",
		"version": "v1",
	})
}
