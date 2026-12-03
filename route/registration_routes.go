package route

import (
	"eventhub/helper"
	"eventhub/middleware"

	"github.com/gofiber/fiber/v2"
)

func registerRegistrationRoutes(router fiber.Router, deps Dependencies) {
	authed := middleware.RequireAuth(deps.JWT, deps.TokenRepository)
	peserta := middleware.RequireRole(helper.RolePeserta)
	panitia := middleware.RequireRole(helper.RolePanitia)

	events := router.Group("/events", authed)
	events.Post("/:id/registrations", peserta, deps.RegistrationService.Register)
	events.Get("/:id/registrations", panitia, deps.RegistrationService.ListParticipants)

	registrations := router.Group("/registrations", authed)
	registrations.Get("/me", peserta, deps.RegistrationService.MyRegistrations)
	registrations.Patch("/:id/approve", panitia, deps.RegistrationService.Approve)
	registrations.Patch("/:id/reject", panitia, deps.RegistrationService.Reject)
	registrations.Patch("/:id/cancel", peserta, deps.RegistrationService.Cancel)
}
