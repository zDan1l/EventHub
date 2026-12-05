package service

import (
	"context"
	"log"
	"time"

	"eventhub/app/model"
	"eventhub/app/repository"
	"eventhub/helper"

	"github.com/gofiber/fiber/v2"
)

const activityLogWriteTimeout = 5 * time.Second

type ActivityRecorder interface {
	Record(c *fiber.Ctx, entry model.ActivityEntry)
}

type activityRecorder struct {
	activities repository.ActivityLogRepository
}

func NewActivityRecorder(activities repository.ActivityLogRepository) ActivityRecorder {
	return &activityRecorder{activities: activities}
}

func recordActivity(recorder ActivityRecorder, c *fiber.Ctx, entry model.ActivityEntry) {
	if recorder == nil {
		return
	}
	recorder.Record(c, entry)
}

func (r *activityRecorder) Record(c *fiber.Ctx, entry model.ActivityEntry) {
	if r == nil || r.activities == nil {
		return
	}
	if entry.Action == "" {
		log.Printf("activity log: action kosong, pencatatan dilewati")
		return
	}

	if c != nil {
		if claims, ok := helper.CurrentUser(c); ok {
			if entry.ActorID == 0 {
				entry.ActorID = claims.UserID
			}
			if entry.ActorRole == "" {
				entry.ActorRole = claims.Role
			}
		}
	}

	requestID := ""
	ip := ""
	if c != nil {
		requestID, _ = c.Locals("requestid").(string)
		ip = c.IP()
	}

	activity := &model.ActivityLog{
		ActorID:   entry.ActorID,
		ActorRole: entry.ActorRole,
		Action:    entry.Action,
		Entity: model.ActivityEntity{
			Type: entry.EntityType,
			ID:   entry.EntityID,
		},
		Before:    entry.Before,
		After:     entry.After,
		Note:      entry.Note,
		RequestID: requestID,
		IP:        ip,
		CreatedAt: time.Now().UTC(),
	}

	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("activity log: panic saat mencatat %s: %v", activity.Action, recovered)
			}
		}()

		ctx, cancel := context.WithTimeout(context.Background(), activityLogWriteTimeout)
		defer cancel()

		if err := r.activities.Create(ctx, activity); err != nil {
			log.Printf("activity log: gagal mencatat %s untuk actor %d: %v", activity.Action, activity.ActorID, err)
		}
	}()
}
