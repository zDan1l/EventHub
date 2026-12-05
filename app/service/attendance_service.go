package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"eventhub/app/model"
	"eventhub/app/repository"
	"eventhub/helper"

	"github.com/gofiber/fiber/v2"
)

type AttendanceService struct {
	attendances   repository.AttendanceRepository
	registrations repository.RegistrationRepository
	events        repository.EventRepository
	notifier      NotificationPublisher
	activity      ActivityRecorder
}

func NewAttendanceService(
	attendances repository.AttendanceRepository,
	registrations repository.RegistrationRepository,
	events repository.EventRepository,
	notifier NotificationPublisher,
	activity ActivityRecorder,
) *AttendanceService {
	return &AttendanceService{
		attendances:   attendances,
		registrations: registrations,
		events:        events,
		notifier:      notifier,
		activity:      activity,
	}
}

func (s *AttendanceService) CheckIn(c *fiber.Ctx) error {
	claims, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("tidak terautentikasi")
	}

	eventID, err := eventID(c)
	if err != nil {
		return err
	}

	var req model.CreateAttendanceRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body request tidak valid")
	}

	ticketCode := strings.ToUpper(strings.TrimSpace(req.TicketCode))
	if ticketCode == "" {
		return helper.Validation(map[string]string{
			"ticket_code": "kode tiket wajib diisi",
		})
	}

	ctx := c.UserContext()

	event, err := s.events.GetByID(ctx, eventID)
	if err != nil {
		return mapAttendanceEventError(err)
	}

	reg, err := s.registrations.GetByTicketCode(ctx, ticketCode)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.NotFound("tiket tidak ditemukan pada event ini")
		}
		return helper.Internal(err)
	}

	if reg.EventID != eventID {
		return helper.BadRequest("kode tiket milik event lain")
	}

	if reg.Status != model.StatusApproved {
		return helper.Conflict("check-in hanya untuk pendaftaran yang disetujui")
	}

	exists, err := s.attendances.ExistsByRegistrationID(ctx, reg.ID)
	if err != nil {
		return helper.Internal(err)
	}
	if exists {
		return helper.Conflict("peserta sudah check-in")
	}

	attendance := &model.Attendance{
		RegistrationID: reg.ID,
		CheckedInBy:    claims.UserID,
	}

	if err := s.attendances.Create(ctx, attendance); err != nil {
		if errors.Is(err, repository.ErrAttendanceDuplicate) {
			return helper.Conflict("peserta sudah check-in")
		}
		return helper.Internal(err)
	}

	recordActivity(s.activity, c, model.ActivityEntry{
		Action:     model.ActionAttendanceCheckedIn,
		EntityType: model.EntityAttendance,
		EntityID:   attendance.ID,
		After: map[string]any{
			"event_id":        eventID,
			"registration_id": attendance.RegistrationID,
			"user_id":         reg.UserID,
			"checked_in_by":   attendance.CheckedInBy,
			"checked_in_at":   attendance.CheckedInAt,
		},
	})

	s.publishNotification(ctx, model.NotificationJob{
		UserID: reg.UserID,
		Type:   model.NotifCheckedIn,
		Title:  "Check-in Berhasil",
		Body:   fmt.Sprintf("Kehadiran Anda pada event %q telah dicatat.", event.Title),
	})

	var response any = attendance
	if item, err := s.attendances.GetByID(ctx, attendance.ID); err == nil {
		response = item
	} else {
		log.Printf("attendance: gagal mengambil detail check-in %d: %v", attendance.ID, err)
	}

	location := fmt.Sprintf("/api/v1/events/%d/attendances", eventID)

	return helper.Created(c, "check-in berhasil", response, location)
}

func (s *AttendanceService) List(c *fiber.Ctx) error {
	eventID, err := eventID(c)
	if err != nil {
		return err
	}

	ctx := c.UserContext()

	if _, err := s.events.GetByID(ctx, eventID); err != nil {
		return mapAttendanceEventError(err)
	}

	approvedCount, err := s.registrations.CountApprovedByEvent(ctx, eventID)
	if err != nil {
		return helper.Internal(err)
	}

	items, err := s.attendances.ListByEvent(ctx, eventID)
	if err != nil {
		return helper.Internal(err)
	}

	if items == nil {
		items = make([]model.AttendanceResponse, 0)
	}

	recap := model.AttendanceRecapResponse{
		EventID:        eventID,
		ApprovedCount:  approvedCount,
		CheckedInCount: len(items),
		Attendances:    items,
	}

	return helper.Success(c, fiber.StatusOK, "rekap kehadiran event", recap)
}

func (s *AttendanceService) publishNotification(ctx context.Context, job model.NotificationJob) {
	if s.notifier == nil {
		return
	}
	if err := s.notifier.Publish(ctx, job); err != nil {
		log.Printf("attendance: gagal mengirim notifikasi (%s) ke user %d: %v", job.Type, job.UserID, err)
	}
}

func mapAttendanceEventError(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return helper.NotFound("event tidak ditemukan")
	}
	return helper.Internal(err)
}
