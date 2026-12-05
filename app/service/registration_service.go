package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"eventhub/app/model"
	"eventhub/app/repository"
	"eventhub/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

var (
	errEventQuotaFull          = errors.New("kuota event sudah penuh")
	errInvalidStatusTransition = errors.New("perubahan status pendaftaran tidak valid")
)

type RegistrationService struct {
	registrations repository.RegistrationRepository
	events        repository.EventRepository
	tx            *repository.TxManager
	redis         *redis.Client
	notifier      NotificationPublisher
	activity      ActivityRecorder
}

func NewRegistrationService(
	registrations repository.RegistrationRepository,
	events repository.EventRepository,
	tx *repository.TxManager,
	redis *redis.Client,
	notifier NotificationPublisher,
	activity ActivityRecorder,
) *RegistrationService {
	return &RegistrationService{
		registrations: registrations,
		events:        events,
		tx:            tx,
		redis:         redis,
		notifier:      notifier,
		activity:      activity,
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

	recordActivity(s.activity, c, model.ActivityEntry{
		Action:     model.ActionRegistrationCreated,
		EntityType: model.EntityRegistration,
		EntityID:   reg.ID,
		After:      registrationActivitySnapshot(reg),
	})

	location := fmt.Sprintf("/api/v1/registrations/%d", reg.ID)
	return helper.Created(c, "pendaftaran berhasil dibuat", reg.ToResponse(), location)
}

func (s *RegistrationService) Approve(c *fiber.Ctx) error {
	regID, err := parsePositiveID(c.Params("id"), "id pendaftaran tidak valid")
	if err != nil {
		return err
	}

	ctx := c.UserContext()

	reg, err := s.registrations.GetByID(ctx, regID)
	if err != nil {
		return mapRegistrationRepoError(err)
	}
	if !canTransitionByPanitia(reg.Status, model.StatusApproved) {
		return helper.Conflict("pendaftaran hanya dapat disetujui dari status pending")
	}

	// Lapis 1: Redis lock per event untuk mencegah proses approve bersamaan.
	if s.redis != nil {
		lockKey := fmt.Sprintf("lock:event:%d:register", reg.EventID)
		lockVal := uuid.NewString()

		acquired, lockErr := s.redis.SetNX(ctx, lockKey, lockVal, 5*time.Second).Result()
		if lockErr != nil {
			log.Printf("registration: gagal mengambil redis lock (%s): %v", lockKey, lockErr)
		} else {
			if !acquired {
				return helper.Conflict("sedang ada proses lain, coba lagi")
			}
			defer releaseRedisLock(s.redis, lockKey, lockVal)
		}
	}

	var updated *model.Registration
	var event *model.Event

	// Lapis 2: Cek ulang kuota & update status di dalam transaksi PostgreSQL.
	err = s.tx.WithTx(ctx, func(tx repository.DBTX) error {
		txRepo := s.registrations.WithTx(tx)

		current, err := txRepo.GetByID(ctx, regID)
		if err != nil {
			return err
		}
		if !canTransitionByPanitia(current.Status, model.StatusApproved) {
			return errInvalidStatusTransition
		}

		event, err = s.events.GetByID(ctx, current.EventID)
		if err != nil {
			return err
		}

		approvedCount, err := txRepo.CountApprovedByEvent(ctx, current.EventID)
		if err != nil {
			return err
		}
		if !hasAvailableQuota(approvedCount, event.Quota) {
			return errEventQuotaFull
		}

		updated, err = txRepo.UpdateStatus(ctx, regID, model.StatusApproved)
		return err
	})
	if err != nil {
		return mapRegistrationRepoError(err)
	}

	recordActivity(s.activity, c, model.ActivityEntry{
		Action:     model.ActionRegistrationApproved,
		EntityType: model.EntityRegistration,
		EntityID:   updated.ID,
		Before:     registrationActivitySnapshot(reg),
		After:      registrationActivitySnapshot(updated),
	})

	s.publishNotification(ctx, model.NotificationJob{
		UserID: updated.UserID,
		Type:   model.NotifRegistrationApproved,
		Title:  "Pendaftaran Disetujui",
		Body:   fmt.Sprintf("Pendaftaran Anda untuk event %q telah disetujui. Kode tiket: %s", event.Title, updated.TicketCode),
	})

	return helper.Success(c, fiber.StatusOK, "pendaftaran disetujui", updated.ToResponse())
}

func (s *RegistrationService) Reject(c *fiber.Ctx) error {
	regID, err := parsePositiveID(c.Params("id"), "id pendaftaran tidak valid")
	if err != nil {
		return err
	}

	ctx := c.UserContext()

	var updated *model.Registration
	var beforeStatus string
	err = s.tx.WithTx(ctx, func(tx repository.DBTX) error {
		txRepo := s.registrations.WithTx(tx)

		current, err := txRepo.GetByID(ctx, regID)
		if err != nil {
			return err
		}
		if !canTransitionByPanitia(current.Status, model.StatusRejected) {
			return errInvalidStatusTransition
		}
		beforeStatus = current.Status

		updated, err = txRepo.UpdateStatus(ctx, regID, model.StatusRejected)
		return err
	})
	if err != nil {
		return mapRegistrationRepoError(err)
	}

	recordActivity(s.activity, c, model.ActivityEntry{
		Action:     model.ActionRegistrationRejected,
		EntityType: model.EntityRegistration,
		EntityID:   updated.ID,
		Before:     map[string]any{"status": beforeStatus},
		After:      registrationActivitySnapshot(updated),
	})

	eventTitle := "event"
	if event, err := s.events.GetByID(ctx, updated.EventID); err == nil {
		eventTitle = event.Title
	}

	s.publishNotification(ctx, model.NotificationJob{
		UserID: updated.UserID,
		Type:   model.NotifRegistrationRejected,
		Title:  "Pendaftaran Ditolak",
		Body:   fmt.Sprintf("Maaf, pendaftaran Anda untuk event %q ditolak.", eventTitle),
	})

	return helper.Success(c, fiber.StatusOK, "pendaftaran ditolak", updated.ToResponse())
}

func (s *RegistrationService) Cancel(c *fiber.Ctx) error {
	claims, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("tidak terautentikasi")
	}

	regID, err := parsePositiveID(c.Params("id"), "id pendaftaran tidak valid")
	if err != nil {
		return err
	}

	ctx := c.UserContext()

	reg, err := s.registrations.GetByID(ctx, regID)
	if err != nil {
		return mapRegistrationRepoError(err)
	}

	if reg.UserID != claims.UserID {
		return helper.Forbidden("tidak memiliki akses untuk membatalkan pendaftaran ini")
	}

	event, err := s.events.GetByID(ctx, reg.EventID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.NotFound("event tidak ditemukan")
		}
		return helper.Internal(err)
	}

	if err := validateCancelByParticipant(reg.Status, event.StartTime, time.Now()); err != nil {
		return err
	}

	updated, err := s.registrations.UpdateStatus(ctx, regID, model.StatusCancelled)
	if err != nil {
		return mapRegistrationRepoError(err)
	}

	recordActivity(s.activity, c, model.ActivityEntry{
		Action:     model.ActionRegistrationCancelled,
		EntityType: model.EntityRegistration,
		EntityID:   updated.ID,
		Before:     registrationActivitySnapshot(reg),
		After:      registrationActivitySnapshot(updated),
	})

	return helper.Success(c, fiber.StatusOK, "pendaftaran berhasil dibatalkan", updated.ToResponse())
}

func (s *RegistrationService) MyRegistrations(c *fiber.Ctx) error {
	claims, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("tidak terautentikasi")
	}

	items, err := s.registrations.ListByUser(c.UserContext(), claims.UserID)
	if err != nil {
		return helper.Internal(err)
	}

	return helper.Success(c, fiber.StatusOK, "riwayat pendaftaran", items)
}

func (s *RegistrationService) ListParticipants(c *fiber.Ctx) error {
	eventID, err := parsePositiveID(c.Params("id"), "id event tidak valid")
	if err != nil {
		return err
	}

	ctx := c.UserContext()

	if _, err := s.events.GetByID(ctx, eventID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.NotFound("event tidak ditemukan")
		}
		return helper.Internal(err)
	}

	items, err := s.registrations.ListByEvent(ctx, eventID)
	if err != nil {
		return helper.Internal(err)
	}

	return helper.Success(c, fiber.StatusOK, "daftar peserta event", items)
}

func (s *RegistrationService) publishNotification(ctx context.Context, job model.NotificationJob) {
	if s.notifier == nil {
		return
	}
	if err := s.notifier.Publish(ctx, job); err != nil {
		log.Printf("registration: gagal mengirim notifikasi (%s) ke user %d: %v", job.Type, job.UserID, err)
	}
}

func registrationActivitySnapshot(reg *model.Registration) map[string]any {
	return map[string]any{
		"user_id":     reg.UserID,
		"event_id":    reg.EventID,
		"ticket_code": reg.TicketCode,
		"status":      reg.Status,
	}
}

func releaseRedisLock(client *redis.Client, key, val string) {
	const script = `if redis.call("get", KEYS[1]) == ARGV[1] then return redis.call("del", KEYS[1]) else return 0 end`
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Eval(ctx, script, []string{key}, val).Err(); err != nil {
		log.Printf("registration: gagal melepas redis lock (%s): %v", key, err)
	}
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
	case errors.Is(err, errEventQuotaFull):
		return helper.Conflict("kuota event sudah penuh")
	case errors.Is(err, errInvalidStatusTransition):
		return helper.Conflict("perubahan status pendaftaran tidak valid")
	default:
		return helper.Internal(err)
	}
}
