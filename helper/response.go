package helper

import (
	"github.com/gofiber/fiber/v2"
)

func Success(c *fiber.Ctx, status int, message string, data any) error {
	return c.Status(status).JSON(WebResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func SuccessList(c *fiber.Ctx, message string, data any, meta *Meta, averageRatings ...float64) error {
	resp := WebResponse{
		Success: true, Message: message, Data: data, Meta: meta,
	}
	if len(averageRatings) > 0 {
		value := averageRatings[0]
		resp.AverageRating = &value
	}

	return c.Status(fiber.StatusOK).JSON(resp)
}

func Created(c *fiber.Ctx, message string, data any, location string) error {
	c.Set("Location", location)
	return c.Status(fiber.StatusCreated).JSON(WebResponse{
		Success: true, Message: message, Data: data,
	})
}

func NoContent(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}
func Fail(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(WebResponse{
		Success: false, Message: message,
	})
}
func FailValidation(c *fiber.Ctx, errs map[string]string) error {
	return c.Status(fiber.StatusUnprocessableEntity).JSON(WebResponse{
		Success: false, Message: "Failed validation", Errors: errs,
	})
}

type WebResponse struct {
	Success       bool     `json:"success"`
	Message       string   `json:"message"`
	Data          any      `json:"data,omitempty"`
	Meta          *Meta    `json:"meta,omitempty"`
	AverageRating *float64 `json:"average_rating,omitempty"`
	Errors        any      `json:"errors,omitempty"`
}

type Meta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}
