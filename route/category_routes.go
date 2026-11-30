package route

import "github.com/gofiber/fiber/v2"

func registerCategoryRoutes(router fiber.Router, deps Dependencies) {
	categories := router.Group("/categories")
	categories.Get("/", deps.CategoryService.GetAllCategories)
	categories.Post("/", deps.CategoryService.CreateCategory)
	categories.Get("/:id", deps.CategoryService.GetCategoryByID)
	categories.Put("/:id", deps.CategoryService.ReplaceCategory)
	categories.Patch("/:id", deps.CategoryService.PatchCategory)
	categories.Delete("/:id", deps.CategoryService.DeleteCategory)
}
