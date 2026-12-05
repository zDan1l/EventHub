package service

import (
	"errors"
	"fmt"
	"strconv"

	"eventhub/app/model"
	"eventhub/app/repository"
	"eventhub/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgconn"
)

type CategoryService struct {
	categoryRepository repository.CategoryRepository
	activity           ActivityRecorder
}

func NewCategoryService(
	categoryRepository repository.CategoryRepository,
	activity ActivityRecorder,
) *CategoryService {
	return &CategoryService{categoryRepository: categoryRepository, activity: activity}
}

func (s *CategoryService) CreateCategory(c *fiber.Ctx) error {
	var req model.CreateCategoryRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body request tidak valid")
	}
	if fields := helper.ValidateStruct(req); len(fields) > 0 {
		return helper.Validation(fields)
	}

	category := &model.Category{
		Name: req.Name,
		Slug: req.Slug,
	}
	if err := s.categoryRepository.Create(c.UserContext(), category); err != nil {
		return mapCategoryRepoError(err)
	}

	recordActivity(s.activity, c, model.ActivityEntry{
		Action:     model.ActionCategoryCreated,
		EntityType: model.EntityCategory,
		EntityID:   int(category.ID),
		After:      categoryActivitySnapshot(category),
	})

	location := fmt.Sprintf("/api/v1/categories/%d", category.ID)
	return helper.Created(c, "kategori berhasil dibuat", category, location)
}

func (s *CategoryService) GetAllCategories(c *fiber.Ctx) error {
	categories, err := s.categoryRepository.GetAll(c.UserContext())
	if err != nil {
		return mapCategoryRepoError(err)
	}

	return helper.Success(c, fiber.StatusOK, "daftar kategori", categories)
}

func (s *CategoryService) GetCategoryByID(c *fiber.Ctx) error {
	id, err := categoryID(c)
	if err != nil {
		return err
	}

	category, err := s.categoryRepository.GetByID(c.UserContext(), id)
	if err != nil {
		return mapCategoryRepoError(err)
	}

	return helper.Success(c, fiber.StatusOK, "detail kategori", category)
}

func (s *CategoryService) ReplaceCategory(c *fiber.Ctx) error {
	id, err := categoryID(c)
	if err != nil {
		return err
	}

	var req model.ReplaceCategoryRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body request tidak valid")
	}
	if fields := helper.ValidateStruct(req); len(fields) > 0 {
		return helper.Validation(fields)
	}

	category, err := s.categoryRepository.GetByID(c.UserContext(), id)
	if err != nil {
		return mapCategoryRepoError(err)
	}
	before := categoryActivitySnapshot(category)

	category.Name = req.Name
	category.Slug = req.Slug

	if err := s.categoryRepository.Update(c.UserContext(), category); err != nil {
		return mapCategoryRepoError(err)
	}

	recordActivity(s.activity, c, model.ActivityEntry{
		Action:     model.ActionCategoryUpdated,
		EntityType: model.EntityCategory,
		EntityID:   int(category.ID),
		Before:     before,
		After:      categoryActivitySnapshot(category),
	})

	return helper.Success(c, fiber.StatusOK, "kategori berhasil diperbarui", category)
}

func (s *CategoryService) PatchCategory(c *fiber.Ctx) error {
	id, err := categoryID(c)
	if err != nil {
		return err
	}

	var req model.PatchCategoryRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body request tidak valid")
	}
	if fields := helper.ValidateStruct(req); len(fields) > 0 {
		return helper.Validation(fields)
	}

	category, err := s.categoryRepository.GetByID(c.UserContext(), id)
	if err != nil {
		return mapCategoryRepoError(err)
	}
	before := categoryActivitySnapshot(category)

	if req.Name != nil {
		category.Name = *req.Name
	}
	if req.Slug != nil {
		category.Slug = *req.Slug
	}

	if err := s.categoryRepository.Update(c.UserContext(), category); err != nil {
		return mapCategoryRepoError(err)
	}

	recordActivity(s.activity, c, model.ActivityEntry{
		Action:     model.ActionCategoryUpdated,
		EntityType: model.EntityCategory,
		EntityID:   int(category.ID),
		Before:     before,
		After:      categoryActivitySnapshot(category),
	})

	return helper.Success(c, fiber.StatusOK, "kategori berhasil diperbarui", category)
}

func (s *CategoryService) DeleteCategory(c *fiber.Ctx) error {
	id, err := categoryID(c)
	if err != nil {
		return err
	}

	category, err := s.categoryRepository.GetByID(c.UserContext(), id)
	if err != nil {
		return mapCategoryRepoError(err)
	}

	if err := s.categoryRepository.Delete(c.UserContext(), id); err != nil {
		return mapCategoryRepoError(err)
	}

	recordActivity(s.activity, c, model.ActivityEntry{
		Action:     model.ActionCategoryDeleted,
		EntityType: model.EntityCategory,
		EntityID:   int(id),
		Before:     categoryActivitySnapshot(category),
	})

	return helper.NoContent(c)
}

func categoryActivitySnapshot(category *model.Category) map[string]any {
	return map[string]any{
		"name": category.Name,
		"slug": category.Slug,
	}
}

func categoryID(c *fiber.Ctx) (int64, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, helper.BadRequest("id kategori tidak valid")
	}
	return id, nil
}

func mapCategoryRepoError(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return helper.NotFound("kategori tidak ditemukan")
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return helper.Conflict("slug kategori sudah digunakan")
	}

	return helper.Internal(err)
}
