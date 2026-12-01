package service

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"eventhub/app/model"
	"eventhub/app/repository"
	"eventhub/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"
)

// NotificationPublisher dititipkan ke service lain (registrasi, kehadiran) untuk
// mengirim notifikasi secara asinkron tanpa memblokir permintaan utama.
type NotificationPublisher interface {
	Publish(ctx context.Context, job model.NotificationJob) error
}

type asynqPublisher struct {
	client *asynq.Client
}

func NewNotificationPublisher(client *asynq.Client) NotificationPublisher {
	return &asynqPublisher{client: client}
}

func (p *asynqPublisher) Publish(ctx context.Context, job model.NotificationJob) error {
	payload, err := json.Marshal(job)
	if err != nil {
		return err
	}
	task := asynq.NewTask(model.TaskNotificationSend, payload)
	_, err = p.client.EnqueueContext(ctx, task, asynq.MaxRetry(5))
	return err
}

// NotificationService menyediakan endpoint HTTP notifikasi milik user.
type NotificationService struct {
	notifications repository.NotificationRepository
}

func NewNotificationService(notifications repository.NotificationRepository) *NotificationService {
	return &NotificationService{notifications: notifications}
}

func (s *NotificationService) List(c *fiber.Ctx) error {
	claims, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("tidak terautentikasi")
	}

	items, err := s.notifications.ListByUser(c.UserContext(), claims.UserID)
	if err != nil {
		return helper.Internal(err)
	}

	return helper.Success(c, fiber.StatusOK, "daftar notifikasi", items)
}

func (s *NotificationService) MarkRead(c *fiber.Ctx) error {
	claims, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("tidak terautentikasi")
	}

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return helper.BadRequest("id notifikasi tidak valid")
	}

	if err := s.notifications.MarkRead(c.UserContext(), claims.UserID, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.NotFound("notifikasi tidak ditemukan")
		}
		return helper.Internal(err)
	}

	return helper.Success(c, fiber.StatusOK, "notifikasi ditandai sudah dibaca", nil)
}
