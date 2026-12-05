package service

import (
	"strconv"
	"strings"

	"eventhub/app/model"
	"eventhub/app/repository"
	"eventhub/helper"

	"github.com/gofiber/fiber/v2"
)

type ActivityLogService struct {
	activities repository.ActivityLogRepository
}

func NewActivityLogService(activities repository.ActivityLogRepository) *ActivityLogService {
	return &ActivityLogService{activities: activities}
}

func (s *ActivityLogService) List(c *fiber.Ctx) error {
	filter, err := buildActivityLogListFilter(c)
	if err != nil {
		return err
	}

	activities, total, err := s.activities.List(c.UserContext(), filter)
	if err != nil {
		return helper.Internal(err)
	}

	if activities == nil {
		activities = make([]model.ActivityLog, 0)
	}

	return helper.SuccessList(
		c,
		"daftar activity log",
		activities,
		helper.BuildMeta(filter.Page, filter.Limit, total),
	)
}

func buildActivityLogListFilter(c *fiber.Ctx) (model.ActivityLogFilter, error) {
	page, limit := helper.ParsePagination(c)
	filter := model.ActivityLogFilter{
		Action: strings.TrimSpace(c.Query("action")),
		Page:   page,
		Limit:  limit,
	}

	if raw := strings.TrimSpace(c.Query("actor_id")); raw != "" {
		actorID, err := strconv.Atoi(raw)
		if err != nil || actorID <= 0 {
			return filter, helper.BadRequest("actor_id tidak valid")
		}
		filter.ActorID = &actorID
	}

	if raw := strings.TrimSpace(c.Query("from")); raw != "" {
		value, err := parseEventTime(raw, false)
		if err != nil {
			return filter, helper.BadRequest("format from tidak valid, gunakan RFC3339 atau YYYY-MM-DD")
		}
		filter.From = &value
	}

	if raw := strings.TrimSpace(c.Query("to")); raw != "" {
		value, err := parseEventTime(raw, true)
		if err != nil {
			return filter, helper.BadRequest("format to tidak valid, gunakan RFC3339 atau YYYY-MM-DD")
		}
		filter.To = &value
	}

	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		return filter, helper.BadRequest("rentang waktu tidak valid: from lebih besar dari to")
	}

	return filter, nil
}
