package service

import (
	"context"
	"encoding/json"

	"eventhub/app/model"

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
