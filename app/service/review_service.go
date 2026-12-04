package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"eventhub/app/model"
	"eventhub/app/repository"
	"eventhub/helper"

	"github.com/gofiber/fiber/v2"
)

type ReviewService struct {
	reviews     repository.ReviewRepository
	events      repository.EventRepository
	attendances repository.AttendanceRepository
	users       repository.UserRepository
}

func NewReviewService(
	reviews repository.ReviewRepository,
	events repository.EventRepository,
	attendances repository.AttendanceRepository,
	users repository.UserRepository,
) *ReviewService {
	return &ReviewService{
		reviews:     reviews,
		events:      events,
		attendances: attendances,
		users:       users,
	}
}

func (s *ReviewService) Create(c *fiber.Ctx) error {
	claims, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("tidak terautentikasi")
	}

	eventID, err := eventID(c)
	if err != nil {
		return err
	}

	var req model.CreateReviewRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body request tidak valid")
	}
	if err := validateReviewInput(&req); err != nil {
		return err
	}

	ctx := c.UserContext()

	event, err := s.events.GetByID(ctx, eventID)
	if err != nil {
		return mapReviewEventError(err)
	}

	if !event.EndTime.Before(time.Now()) {
		return helper.Conflict("event belum selesai")
	}

	attended, err := s.attendances.HasAttended(ctx, eventID, claims.UserID)
	if err != nil {
		return helper.Internal(err)
	}
	if !attended {
		return helper.Forbidden("hanya peserta yang hadir yang dapat memberi ulasan")
	}

	exists, err := s.reviews.ExistsByEventAndUser(ctx, eventID, claims.UserID)
	if err != nil {
		return helper.Internal(err)
	}
	if exists {
		return helper.Conflict("kamu sudah memberi ulasan untuk event ini")
	}

	user, err := s.users.GetByID(ctx, claims.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.Unauthorized("user tidak ditemukan")
		}
		return helper.Internal(err)
	}

	now := time.Now().UTC()
	review := &model.Review{
		EventID:   eventID,
		UserID:    claims.UserID,
		UserName:  user.Name,
		Rating:    req.Rating,
		Comment:   strings.TrimSpace(req.Comment),
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.reviews.Create(ctx, review); err != nil {
		if errors.Is(err, repository.ErrReviewDuplicate) {
			return helper.Conflict("kamu sudah memberi ulasan untuk event ini")
		}
		return helper.Internal(err)
	}

	location := fmt.Sprintf("/api/v1/events/%d/reviews", eventID)

	return helper.Created(c, "ulasan berhasil dibuat", review, location)
}

func (s *ReviewService) List(c *fiber.Ctx) error {
	eventID, err := eventID(c)
	if err != nil {
		return err
	}

	page, limit := helper.ParsePagination(c)
	ctx := c.UserContext()

	if _, err := s.events.GetByID(ctx, eventID); err != nil {
		return mapReviewEventError(err)
	}

	reviews, total, err := s.reviews.ListByEvent(ctx, eventID, page, limit)
	if err != nil {
		return helper.Internal(err)
	}

	averageRating, err := s.reviews.AverageRating(ctx, eventID)
	if err != nil {
		return helper.Internal(err)
	}

	if reviews == nil {
		reviews = make([]model.Review, 0)
	}

	return helper.SuccessList(c, "daftar ulasan", reviews, helper.BuildMeta(page, limit, total), averageRating)
}

func validateReviewInput(req *model.CreateReviewRequest) error {
	fields := map[string]string{}

	if req.Rating < 1 || req.Rating > 5 {
		fields["rating"] = "rating harus bernilai antara 1 sampai 5"
	}

	if len(fields) > 0 {
		return helper.Validation(fields)
	}

	return nil
}

func mapReviewEventError(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return helper.NotFound("event tidak ditemukan")
	}
	return helper.Internal(err)
}
