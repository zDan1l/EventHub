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
	GetByTicketCode(ctx context.Context, ticketCode string) (*model.Registration, error)
	CountApprovedByEvent(ctx context.Context, eventID int) (int, error)
	ListByEvent(ctx context.Context, eventID int) ([]model.EventParticipantResponse, error)
	ListByUser(ctx context.Context, userID int) ([]model.MyRegistrationResponse, error)
	UpdateStatus(ctx context.Context, id int, status string) (*model.Registration, error)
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

func (r *registrationRepository) GetByTicketCode(ctx context.Context, ticketCode string) (*model.Registration, error) {
	query := `
		SELECT id, user_id, event_id, ticket_code, status, created_at, updated_at
		FROM registrations
		WHERE ticket_code = $1
	`
	var reg model.Registration
	err := r.db.QueryRow(ctx, query, ticketCode).Scan(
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

func (r *registrationRepository) ListByEvent(ctx context.Context, eventID int) ([]model.EventParticipantResponse, error) {
	query := `
		SELECT r.id, r.user_id, u.name, u.email, r.ticket_code, r.status, r.created_at, r.updated_at
		FROM registrations r
		JOIN users u ON u.id = r.user_id
		WHERE r.event_id = $1
		ORDER BY r.created_at DESC
	`
	rows, err := r.db.Query(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.EventParticipantResponse, 0)
	for rows.Next() {
		var item model.EventParticipantResponse
		if err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.UserName,
			&item.UserEmail,
			&item.TicketCode,
			&item.Status,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *registrationRepository) ListByUser(ctx context.Context, userID int) ([]model.MyRegistrationResponse, error) {
	query := `
		SELECT r.id, r.event_id, e.title, e.location, e.start_time, e.end_time, r.ticket_code, r.status, r.created_at, r.updated_at
		FROM registrations r
		JOIN events e ON e.id = r.event_id
		WHERE r.user_id = $1
		ORDER BY r.created_at DESC
	`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.MyRegistrationResponse, 0)
	for rows.Next() {
		var item model.MyRegistrationResponse
		if err := rows.Scan(
			&item.ID,
			&item.EventID,
			&item.EventTitle,
			&item.EventLocation,
			&item.EventStart,
			&item.EventEnd,
			&item.TicketCode,
			&item.Status,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *registrationRepository) UpdateStatus(ctx context.Context, id int, status string) (*model.Registration, error) {
	query := `
		UPDATE registrations
		SET status = $1, updated_at = NOW()
		WHERE id = $2
		RETURNING id, user_id, event_id, ticket_code, status, created_at, updated_at
	`
	var reg model.Registration
	err := r.db.QueryRow(ctx, query, status, id).Scan(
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
