package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"eventhub/app/model"
	"eventhub/app/repository"
	"eventhub/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	eventListCacheTTL   = 60 * time.Second
	eventDetailCacheTTL = 5 * time.Minute
)

type EventService struct {
	eventRepository repository.EventRepository
	eventCache      repository.EventCacheRepository
	activity        ActivityRecorder
}

func NewEventService(
	eventRepository repository.EventRepository,
	activity ActivityRecorder,
	eventCaches ...repository.EventCacheRepository,
) *EventService {
	service := &EventService{eventRepository: eventRepository, activity: activity}
	if len(eventCaches) > 0 {
		service.eventCache = eventCaches[0]
	}
	return service
}

func (s *EventService) CreateEvent(c *fiber.Ctx) error {
	var req model.CreateEventRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body request tidak valid")
	}

	if err := validateEventInput(req.Title, req.Quota); err != nil {
		return err
	}

	event := &model.Event{
		CategoryID:  req.CategoryID,
		Title:       req.Title,
		Description: req.Description,
		Location:    req.Location,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		Quota:       req.Quota,
		IsActive:    req.IsActive,
	}

	ctx := c.UserContext()
	if err := s.eventRepository.Create(ctx, event); err != nil {
		return mapRepoError(err)
	}

	s.invalidateEventCache(ctx, event.ID)

	recordActivity(s.activity, c, model.ActivityEntry{
		Action:     model.ActionEventCreated,
		EntityType: model.EntityEvent,
		EntityID:   event.ID,
		After:      eventActivitySnapshot(event),
	})

	responseEvent := event
	if created, err := s.eventRepository.GetByID(ctx, event.ID); err == nil {
		responseEvent = created
	} else {
		responseEvent.RemainingQuota = responseEvent.Quota
	}

	location := fmt.Sprintf("/api/v1/events/%d", event.ID)

	return helper.Created(c, "event berhasil dibuat", toEventResponse(responseEvent), location)
}

func (s *EventService) GetAllEvents(c *fiber.Ctx) error {
	filter, err := buildEventListFilter(c)
	if err != nil {
		return err
	}

	ctx := c.UserContext()

	if s.eventCache != nil {
		cached, cacheErr := s.eventCache.GetList(ctx, filter)
		if cacheErr != nil {
			log.Printf("event cache: gagal membaca daftar event: %v", cacheErr)
		} else if cached != nil {
			return helper.SuccessList(c, "daftar event", cached.Items, helper.BuildMeta(filter.Page, filter.Limit, cached.Total))
		}
	}

	events, total, err := s.eventRepository.GetAll(ctx, filter)
	if err != nil {
		return mapRepoError(err)
	}

	responses := make([]model.EventResponse, 0, len(events))
	for i := range events {
		responses = append(responses, *toEventResponse(&events[i]))
	}

	if s.eventCache != nil {
		data := &repository.EventListCache{Items: responses, Total: total}
		if cacheErr := s.eventCache.SetList(ctx, filter, data, eventListCacheTTL); cacheErr != nil {
			log.Printf("event cache: gagal menulis daftar event: %v", cacheErr)
		}
	}

	return helper.SuccessList(c, "daftar event", responses, helper.BuildMeta(filter.Page, filter.Limit, total))
}

func (s *EventService) GetEventByID(c *fiber.Ctx) error {
	id, err := eventID(c)
	if err != nil {
		return err
	}

	ctx := c.UserContext()

	if s.eventCache != nil {
		cached, cacheErr := s.eventCache.GetDetail(ctx, id)
		if cacheErr != nil {
			log.Printf("event cache: gagal membaca detail event %d: %v", id, cacheErr)
		} else if cached != nil {
			return helper.Success(c, fiber.StatusOK, "detail event", cached)
		}
	}

	event, err := s.eventRepository.GetByID(ctx, id)
	if err != nil {
		return mapRepoError(err)
	}

	response := toEventResponse(event)

	if s.eventCache != nil {
		if cacheErr := s.eventCache.SetDetail(ctx, id, response, eventDetailCacheTTL); cacheErr != nil {
			log.Printf("event cache: gagal menulis detail event %d: %v", id, cacheErr)
		}
	}

	return helper.Success(c, fiber.StatusOK, "detail event", response)
}

func (s *EventService) UpdateEvent(c *fiber.Ctx) error {
	id, err := eventID(c)
	if err != nil {
		return err
	}

	var req model.UpdateEventRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body request tidak valid")
	}

	if err := validateEventUpdate(&req); err != nil {
		return err
	}

	ctx := c.UserContext()

	event, err := s.eventRepository.GetByID(ctx, id)
	if err != nil {
		return mapRepoError(err)
	}

	before := eventActivitySnapshot(event)

	if req.CategoryID != nil {
		event.CategoryID = req.CategoryID
	}
	if req.Title != nil {
		event.Title = *req.Title
	}
	if req.Description != nil {
		event.Description = *req.Description
	}
	if req.Location != nil {
		event.Location = *req.Location
	}
	if req.StartTime != nil {
		event.StartTime = *req.StartTime
	}
	if req.EndTime != nil {
		event.EndTime = *req.EndTime
	}
	if req.Quota != nil {
		event.Quota = *req.Quota
	}
	if req.IsActive != nil {
		event.IsActive = *req.IsActive
	}

	if err := s.eventRepository.Update(ctx, event); err != nil {
		return mapRepoError(err)
	}

	s.invalidateEventCache(ctx, id)

	recordActivity(s.activity, c, model.ActivityEntry{
		Action:     model.ActionEventUpdated,
		EntityType: model.EntityEvent,
		EntityID:   event.ID,
		Before:     before,
		After:      eventActivitySnapshot(event),
	})

	responseEvent := event
	if updated, err := s.eventRepository.GetByID(ctx, id); err == nil {
		responseEvent = updated
	}

	return helper.Success(c, fiber.StatusOK, "event berhasil diperbarui", toEventResponse(responseEvent))
}

func (s *EventService) DeleteEvent(c *fiber.Ctx) error {
	id, err := eventID(c)
	if err != nil {
		return err
	}

	ctx := c.UserContext()
	event, err := s.eventRepository.GetByID(ctx, id)
	if err != nil {
		return mapRepoError(err)
	}

	if err := s.eventRepository.Delete(ctx, id); err != nil {
		return mapRepoError(err)
	}

	s.invalidateEventCache(ctx, id)

	recordActivity(s.activity, c, model.ActivityEntry{
		Action:     model.ActionEventDeleted,
		EntityType: model.EntityEvent,
		EntityID:   id,
		Before:     eventActivitySnapshot(event),
	})

	return helper.NoContent(c)
}

func (s *EventService) invalidateEventCache(ctx context.Context, id int) {
	if s.eventCache == nil {
		return
	}

	if err := s.eventCache.Invalidate(ctx, id); err != nil {
		log.Printf("event cache: gagal invalidasi event %d: %v", id, err)
	}
}

func buildEventListFilter(c *fiber.Ctx) (model.EventListFilter, error) {
	page, limit := helper.ParsePagination(c)
	filter := model.EventListFilter{
		Q:        strings.TrimSpace(c.Query("q")),
		Category: strings.TrimSpace(c.Query("category")),
		Page:     page,
		Limit:    limit,
		Offset:   (page - 1) * limit,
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

func parseEventTime(raw string, endOfDay bool) (time.Time, error) {
	if value, err := time.Parse(time.RFC3339, raw); err == nil {
		return value, nil
	}

	if value, err := time.Parse("2006-01-02", raw); err == nil {
		if endOfDay {
			value = value.Add(24*time.Hour - time.Nanosecond)
		}
		return value, nil
	}

	return time.Time{}, fmt.Errorf("waktu tidak valid: %s", raw)
}

func eventID(c *fiber.Ctx) (int, error) {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return 0, helper.BadRequest("id event tidak valid")
	}
	return id, nil
}

func validateEventInput(title string, quota int) error {
	fields := map[string]string{}

	if strings.TrimSpace(title) == "" {
		fields["title"] = "judul event wajib diisi"
	}

	if quota <= 0 {
		fields["quota"] = "kuota event harus lebih dari 0"
	}

	if len(fields) > 0 {
		return helper.Validation(fields)
	}

	return nil
}

func validateEventUpdate(req *model.UpdateEventRequest) error {
	fields := map[string]string{}

	if req.Title != nil && strings.TrimSpace(*req.Title) == "" {
		fields["title"] = "judul event wajib diisi"
	}

	if req.Quota != nil && *req.Quota <= 0 {
		fields["quota"] = "kuota event harus lebih dari 0"
	}

	if len(fields) > 0 {
		return helper.Validation(fields)
	}

	return nil
}

func mapRepoError(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return helper.NotFound("event tidak ditemukan")
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return helper.BadRequest("kategori tidak ditemukan")
	}

	return helper.Internal(err)
}

func eventActivitySnapshot(event *model.Event) map[string]any {
	return map[string]any{
		"category_id": event.CategoryID,
		"title":       event.Title,
		"description": event.Description,
		"location":    event.Location,
		"start_time":  event.StartTime,
		"end_time":    event.EndTime,
		"quota":       event.Quota,
		"is_active":   event.IsActive,
	}
}

func toEventResponse(event *model.Event) *model.EventResponse {
	return &model.EventResponse{
		ID:             event.ID,
		Category:       event.Category,
		Title:          event.Title,
		Description:    event.Description,
		Location:       event.Location,
		StartTime:      event.StartTime,
		EndTime:        event.EndTime,
		Quota:          event.Quota,
		RemainingQuota: event.RemainingQuota,
		IsActive:       event.IsActive,
		CreatedAt:      event.CreatedAt,
	}
}
