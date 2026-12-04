package route

import (
	"eventhub/helper"
	"eventhub/middleware"

	"github.com/gofiber/fiber/v2"
)

func registerReviewRoutes(router fiber.Router, deps Dependencies) {
	reviews := router.Group("/events/:id/reviews")

	reviews.Get("/", deps.ReviewService.List)

	authed := middleware.RequireAuth(deps.JWT, deps.TokenRepository)
	reviews.Post("/", authed, middleware.RequireRole(helper.RolePeserta), deps.ReviewService.Create)
}
