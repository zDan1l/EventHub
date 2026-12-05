package route

import (
	"eventhub/helper"
	"eventhub/middleware"

	"github.com/gofiber/fiber/v2"
)

func registerCategoryRoutes(router fiber.Router, deps Dependencies) {
	authed := middleware.RequireAuth(deps.JWT, deps.TokenRepository)
	admin := middleware.RequireRole(helper.RoleAdmin)

	categories := router.Group("/categories")
	categories.Get("/", deps.CategoryService.GetAllCategories)
	categories.Get("/:id", deps.CategoryService.GetCategoryByID)
	categories.Post("/", authed, admin, deps.CategoryService.CreateCategory)
	categories.Put("/:id", authed, admin, deps.CategoryService.ReplaceCategory)
	categories.Patch("/:id", authed, admin, deps.CategoryService.PatchCategory)
	categories.Delete("/:id", authed, admin, deps.CategoryService.DeleteCategory)
}
