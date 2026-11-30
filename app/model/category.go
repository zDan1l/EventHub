package model

import "time"

type Category struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateCategoryRequest struct {
	Name string `json:"name" validate:"required,max=100"`
	Slug string `json:"slug" validate:"required,max=120"`
}

type ReplaceCategoryRequest struct {
	Name string `json:"name" validate:"required,max=100"`
	Slug string `json:"slug" validate:"required,max=120"`
}

type PatchCategoryRequest struct {
	Name *string `json:"name,omitempty" validate:"omitnil,max=100"`
	Slug *string `json:"slug,omitempty" validate:"omitnil,max=120"`
}
