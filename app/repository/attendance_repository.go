package repository

import (
	"context"
	"errors"

	"eventhub/app/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrAttendanceDuplicate menandai pendaftaran yang sudah pernah check-in.
var ErrAttendanceDuplicate = errors.New("peserta sudah check-in")

type AttendanceRepository interface {
	HasAttended(ctx context.Context, eventID, userID int) (bool, error)
	Create(ctx context.Context, attendance *model.Attendance) error
	ExistsByRegistrationID(ctx context.Context, registrationID int) (bool, error)
	GetByID(ctx context.Context, id int) (*model.AttendanceResponse, error)
	ListByEvent(ctx context.Context, eventID int) ([]model.AttendanceResponse, error)
}

type attendanceRepository struct {
	db *pgxpool.Pool
}

func NewAttendanceRepository(db *pgxpool.Pool) AttendanceRepository {
	return &attendanceRepository{db: db}
}

func (r *attendanceRepository) HasAttended(ctx context.Context, eventID, userID int) (bool, error) {
	var tablesReady bool
	err := r.db.QueryRow(ctx, `
		SELECT to_regclass('attendances') IS NOT NULL
		   AND to_regclass('registrations') IS NOT NULL
	`).Scan(&tablesReady)
	if err != nil {
		return false, err
	}
	if !tablesReady {
		return false, nil
	}

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM attendances a
			JOIN registrations r ON r.id = a.registration_id
			WHERE r.event_id = $1
			  AND r.user_id = $2
		)
	`

	var attended bool
	if err := r.db.QueryRow(ctx, query, eventID, userID).Scan(&attended); err != nil {
		return false, err
	}

	return attended, nil
}

func (r *attendanceRepository) Create(ctx context.Context, attendance *model.Attendance) error {
	query := `
		INSERT INTO attendances (registration_id, checked_in_by, checked_in_at)
		VALUES ($1, $2, NOW())
		RETURNING id, checked_in_at
	`

	err := r.db.QueryRow(ctx, query, attendance.RegistrationID, attendance.CheckedInBy).
		Scan(&attendance.ID, &attendance.CheckedInAt)
	if err != nil {
		if pgErrorCode(err) == codeUniqueViolation {
			return ErrAttendanceDuplicate
		}
		return err
	}

	return nil
}

func (r *attendanceRepository) ExistsByRegistrationID(ctx context.Context, registrationID int) (bool, error) {
	query := `SELECT EXISTS (SELECT 1 FROM attendances WHERE registration_id = $1)`

	var exists bool
	if err := r.db.QueryRow(ctx, query, registrationID).Scan(&exists); err != nil {
		return false, err
	}

	return exists, nil
}

func (r *attendanceRepository) GetByID(ctx context.Context, id int) (*model.AttendanceResponse, error) {
	query := attendanceSelectQuery + ` WHERE a.id = $1`

	item, err := scanAttendance(r.db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return item, nil
}

func (r *attendanceRepository) ListByEvent(ctx context.Context, eventID int) ([]model.AttendanceResponse, error) {
	query := attendanceSelectQuery + `
		WHERE r.event_id = $1
		ORDER BY a.checked_in_at DESC, a.id DESC
	`

	rows, err := r.db.Query(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.AttendanceResponse, 0)
	for rows.Next() {
		item, err := scanAttendance(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}

	return items, rows.Err()
}

const attendanceSelectQuery = `
	SELECT
		a.id,
		r.event_id,
		a.registration_id,
		r.user_id,
		u.name,
		u.email,
		r.ticket_code,
		COALESCE(a.checked_in_by, 0),
		COALESCE(cb.name, ''),
		a.checked_in_at
	FROM attendances a
	JOIN registrations r ON r.id = a.registration_id
	JOIN users u ON u.id = r.user_id
	LEFT JOIN users cb ON cb.id = a.checked_in_by
`

func scanAttendance(row rowScanner) (*model.AttendanceResponse, error) {
	var item model.AttendanceResponse

	err := row.Scan(
		&item.ID,
		&item.EventID,
		&item.RegistrationID,
		&item.UserID,
		&item.UserName,
		&item.UserEmail,
		&item.TicketCode,
		&item.CheckedInBy,
		&item.CheckedInByName,
		&item.CheckedInAt,
	)
	if err != nil {
		return nil, err
	}

	return &item, nil
}
