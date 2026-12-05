package model

import "time"

// Attendance adalah catatan kehadiran satu pendaftaran pada sebuah event.
type Attendance struct {
	ID             int       `json:"id"`
	RegistrationID int       `json:"registration_id"`
	CheckedInBy    int       `json:"checked_in_by"`
	CheckedInAt    time.Time `json:"checked_in_at"`
}

// CreateAttendanceRequest adalah payload check-in peserta memakai kode tiket.
type CreateAttendanceRequest struct {
	TicketCode string `json:"ticket_code"`
}

// AttendanceResponse adalah data kehadiran lengkap untuk rekap panitia.
type AttendanceResponse struct {
	ID              int       `json:"id"`
	EventID         int       `json:"event_id"`
	RegistrationID  int       `json:"registration_id"`
	UserID          int       `json:"user_id"`
	UserName        string    `json:"user_name"`
	UserEmail       string    `json:"user_email"`
	TicketCode      string    `json:"ticket_code"`
	CheckedInBy     int       `json:"checked_in_by"`
	CheckedInByName string    `json:"checked_in_by_name,omitempty"`
	CheckedInAt     time.Time `json:"checked_in_at"`
}

// AttendanceRecapResponse adalah rekap kehadiran peserta pada satu event.
type AttendanceRecapResponse struct {
	EventID        int                  `json:"event_id"`
	ApprovedCount  int                  `json:"approved_count"`
	CheckedInCount int                  `json:"checked_in_count"`
	Attendances    []AttendanceResponse `json:"attendances"`
}
