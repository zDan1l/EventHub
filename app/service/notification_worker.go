package service

import (
	"context"
	"encoding/json"
	"fmt"

	"eventhub/app/model"
	"eventhub/app/repository"

	"github.com/hibiken/asynq"
)

// NotificationWorker memproses job dari antrean dan menyimpan notifikasi ke PostgreSQL.
type NotificationWorker struct {
	notifications repository.NotificationRepository
}

func NewNotificationWorker(notifications repository.NotificationRepository) *NotificationWorker {
	return &NotificationWorker{notifications: notifications}
}

// HandleSend adalah handler Asynq untuk task model.TaskNotificationSend.
func (w *NotificationWorker) HandleSend(ctx context.Context, t *asynq.Task) error {
	var job model.NotificationJob
	if err := json.Unmarshal(t.Payload(), &job); err != nil {
		// payload rusak: percuma di-retry
		return fmt.Errorf("payload notifikasi tidak valid: %v: %w", err, asynq.SkipRetry)
	}

	notification := &model.Notification{
		UserID: job.UserID,
		Type:   job.Type,
		Title:  job.Title,
		Body:   job.Body,
	}
	if err := w.notifications.Create(ctx, notification); err != nil {
		// kembalikan error agar Asynq menjadwalkan ulang
		return fmt.Errorf("simpan notifikasi: %w", err)
	}

	return nil
}
