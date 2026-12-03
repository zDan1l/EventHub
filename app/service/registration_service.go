package service

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"eventhub/app/model"
	"eventhub/app/repository"
	"eventhub/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

type RegistrationService struct {
	registrations repository.RegistrationRepository
	events        repository.EventRepository
	tx            *repository.TxManager
	redis         *redis.Client
	notifier      NotificationPublisher
}

func NewRegistrationService(
	registrations repository.RegistrationRepository,
	events repository.EventRepository,
	tx *repository.TxManager,
	redis *redis.Client,
	notifier NotificationPublisher,
) *RegistrationService {
	return &RegistrationService{
		registrations: registrations,
		events:        events,
		tx:            tx,
		redis:         redis,
		notifier:      notifier,
	}
}

func (s *RegistrationService) Register(c *fiber.Ctx) error {
	claims, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("tidak terautentikasi")
	}

	eventID, err := parsePositiveID(c.Params("id"), "id event tidak valid")
	if err != nil {
		return err
	}

	ctx := c.UserContext()

	event, err := s.events.GetByID(ctx, eventID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.NotFound("event tidak ditemukan")
		}
		return helper.Internal(err)
	}

	if err := canRegisterEvent(event, time.Now()); err != nil {
		return err
	}

	ticketCode, err := helper.GenerateTicketCode()
	if err != nil {
		return helper.Internal(err)
	}

	reg := &model.Registration{
		UserID:     claims.UserID,
		EventID:    eventID,
		TicketCode: ticketCode,
		Status:     model.StatusPending,
	}

	if err := s.registrations.Create(ctx, reg); err != nil {
		return mapRegistrationRepoError(err)
	}

	location := fmt.Sprintf("/api/v1/registrations/%d", reg.ID)
	return helper.Created(c, "pendaftaran berhasil dibuat", reg.ToResponse(), location)
}

func parsePositiveID(raw, errMsg string) (int, error) {
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		return 0, helper.BadRequest(errMsg)
	}
	return id, nil
}

func mapRegistrationRepoError(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return helper.NotFound("pendaftaran tidak ditemukan")
	case errors.Is(err, repository.ErrDuplicate):
		return helper.Conflict("sudah terdaftar pada event ini")
	default:
		return helper.Internal(err)
	}
}
