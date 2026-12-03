package repository

import (
	"context"
	"errors"

	"eventhub/app/model"

	"github.com/jackc/pgx/v5"
)

var ErrDuplicate = errors.New("sudah terdaftar pada event ini")

type RegistrationRepository interface {
	WithTx(tx DBTX) RegistrationRepository
	Create(ctx context.Context, reg *model.Registration) error
	GetByID(ctx context.Context, id int) (*model.Registration, error)
	CountApprovedByEvent(ctx context.Context, eventID int) (int, error)
}

type registrationRepository struct {
	db DBTX
}

func NewRegistrationRepository(db DBTX) RegistrationRepository {
	return &registrationRepository{db: db}
}

func (r *registrationRepository) WithTx(tx DBTX) RegistrationRepository {
	return &registrationRepository{db: tx}
}

func (r *registrationRepository) Create(ctx context.Context, reg *model.Registration) error {
	query := `
		INSERT INTO registrations (user_id, event_id, ticket_code, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		reg.UserID,
		reg.EventID,
		reg.TicketCode,
		reg.Status,
	).Scan(&reg.ID, &reg.CreatedAt, &reg.UpdatedAt)
	if err != nil {
		if pgErrorCode(err) == codeUniqueViolation {
			return ErrDuplicate
		}
		return err
	}
	return nil
}

func (r *registrationRepository) GetByID(ctx context.Context, id int) (*model.Registration, error) {
	query := `
		SELECT id, user_id, event_id, ticket_code, status, created_at, updated_at
		FROM registrations
		WHERE id = $1
	`
	var reg model.Registration
	err := r.db.QueryRow(ctx, query, id).Scan(
		&reg.ID,
		&reg.UserID,
		&reg.EventID,
		&reg.TicketCode,
		&reg.Status,
		&reg.CreatedAt,
		&reg.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &reg, nil
}

func (r *registrationRepository) CountApprovedByEvent(ctx context.Context, eventID int) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM registrations
		WHERE event_id = $1 AND status = $2
	`
	var count int
	if err := r.db.QueryRow(ctx, query, eventID, model.StatusApproved).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}
