package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"eventhub/app/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EventRepository interface {
	Create(ctx context.Context, event *model.Event) error
	GetAll(ctx context.Context, filter model.EventListFilter) ([]model.Event, int, error)
	GetByID(ctx context.Context, id int) (*model.Event, error)
	Update(ctx context.Context, event *model.Event) error
	Delete(ctx context.Context, id int) error
}

type eventRepository struct {
	db *pgxpool.Pool
}

func NewEventRepository(db *pgxpool.Pool) EventRepository {
	return &eventRepository{db: db}
}

func (r *eventRepository) Create(ctx context.Context, event *model.Event) error {
	query := `
		INSERT INTO events (category_id, title, description, location, start_time, end_time, quota, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`
	return r.db.QueryRow(ctx, query,
		event.CategoryID,
		event.Title,
		event.Description,
		event.Location,
		event.StartTime,
		event.EndTime,
		event.Quota,
		event.IsActive,
	).Scan(&event.ID, &event.CreatedAt)
}

func (r *eventRepository) GetAll(ctx context.Context, filter model.EventListFilter) ([]model.Event, int, error) {
	limit, offset := paginationValues(filter)
	where, args := buildEventFilter(filter)

	countQuery := `
		SELECT COUNT(*)
		FROM events e
		LEFT JOIN event_categories c ON c.id = e.category_id
	` + where

	var total int64
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	hasRegistrations, err := r.hasRegistrations(ctx)
	if err != nil {
		return nil, 0, err
	}

	query := `
		SELECT ` + eventSelectColumns(hasRegistrations) + `
		FROM events e
		LEFT JOIN event_categories c ON c.id = e.category_id
	` + where + fmt.Sprintf(`
		ORDER BY e.created_at DESC, e.id DESC
		LIMIT $%d OFFSET $%d
	`, len(args)+1, len(args)+2)

	queryArgs := append(append([]any{}, args...), limit, offset)
	rows, err := r.db.Query(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	events := make([]model.Event, 0)
	for rows.Next() {
		event, err := scanEvent(rows)
		if err != nil {
			return nil, 0, err
		}
		events = append(events, *event)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return events, int(total), nil
}

func (r *eventRepository) GetByID(ctx context.Context, id int) (*model.Event, error) {
	hasRegistrations, err := r.hasRegistrations(ctx)
	if err != nil {
		return nil, err
	}

	query := `
		SELECT ` + eventSelectColumns(hasRegistrations) + `
		FROM events e
		LEFT JOIN event_categories c ON c.id = e.category_id
		WHERE e.id = $1
	`

	event, err := scanEvent(r.db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return event, nil
}

func (r *eventRepository) Update(ctx context.Context, event *model.Event) error {
	query := `
		UPDATE events
		SET category_id = $1, title = $2, description = $3, location = $4,
			start_time = $5, end_time = $6, quota = $7, is_active = $8
		WHERE id = $9
	`
	result, err := r.db.Exec(ctx, query,
		event.CategoryID,
		event.Title,
		event.Description,
		event.Location,
		event.StartTime,
		event.EndTime,
		event.Quota,
		event.IsActive,
		event.ID,
	)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *eventRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM events WHERE id = $1`
	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func paginationValues(filter model.EventListFilter) (int, int) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}
	if offset == 0 && filter.Page > 1 {
		offset = (filter.Page - 1) * limit
	}

	return limit, offset
}

func buildEventFilter(filter model.EventListFilter) (string, []any) {
	clauses := make([]string, 0, 4)
	args := make([]any, 0, 4)

	if q := strings.TrimSpace(filter.Q); q != "" {
		args = append(args, q)
		clauses = append(clauses, fmt.Sprintf(
			"(e.title ILIKE '%%' || $%d || '%%' OR COALESCE(e.description, '') ILIKE '%%' || $%d || '%%')",
			len(args), len(args),
		))
	}

	if category := strings.TrimSpace(filter.Category); category != "" {
		args = append(args, category)
		clauses = append(clauses, fmt.Sprintf("c.slug = $%d", len(args)))
	}

	if filter.From != nil {
		args = append(args, *filter.From)
		clauses = append(clauses, fmt.Sprintf("e.start_time >= $%d", len(args)))
	}

	if filter.To != nil {
		args = append(args, *filter.To)
		clauses = append(clauses, fmt.Sprintf("e.start_time <= $%d", len(args)))
	}

	if len(clauses) == 0 {
		return "", args
	}

	return " WHERE " + strings.Join(clauses, " AND "), args
}

func eventSelectColumns(hasRegistrations bool) string {
	remainingQuota := "e.quota::int AS remaining_quota"
	if hasRegistrations {
		remainingQuota = `
			GREATEST(e.quota - COALESCE((
				SELECT COUNT(*)
				FROM registrations r
				WHERE r.event_id = e.id AND r.status = 'approved'
			), 0), 0)::int AS remaining_quota`
	}

	return `
		e.id,
		e.category_id,
		c.name,
		c.slug,
		c.created_at,
		e.title,
		e.description,
		e.location,
		e.start_time,
		e.end_time,
		e.quota,
		e.is_active,
		e.created_at,
		` + remainingQuota
}

// hasRegistrations menjaga endpoint event tetap bisa dipakai sebelum tabel
// registrations dari fitur pendaftaran tersedia di database.
func (r *eventRepository) hasRegistrations(ctx context.Context) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `SELECT to_regclass('public.registrations') IS NOT NULL`).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEvent(row rowScanner) (*model.Event, error) {
	var (
		event             model.Event
		categoryID        pgtype.Int8
		categoryName      pgtype.Text
		categorySlug      pgtype.Text
		categoryCreatedAt pgtype.Timestamptz
	)

	err := row.Scan(
		&event.ID,
		&categoryID,
		&categoryName,
		&categorySlug,
		&categoryCreatedAt,
		&event.Title,
		&event.Description,
		&event.Location,
		&event.StartTime,
		&event.EndTime,
		&event.Quota,
		&event.IsActive,
		&event.CreatedAt,
		&event.RemainingQuota,
	)
	if err != nil {
		return nil, err
	}

	if categoryID.Valid {
		id := categoryID.Int64
		event.CategoryID = &id

		if categoryName.Valid {
			event.Category = &model.Category{
				ID:        id,
				Name:      categoryName.String,
				Slug:      categorySlug.String,
				CreatedAt: categoryCreatedAt.Time,
			}
		}
	}

	return &event, nil
}
