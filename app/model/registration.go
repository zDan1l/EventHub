package model

import "time"

const (
	StatusPending   = "pending"
	StatusApproved  = "approved"
	StatusRejected  = "rejected"
	StatusCancelled = "cancelled"
)

type Registration struct {
	ID         int       `json:"id"`
	UserID     int       `json:"user_id"`
	EventID    int       `json:"event_id"`
	TicketCode string    `json:"ticket_code"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type RegistrationResponse struct {
	ID         int       `json:"id"`
	UserID     int       `json:"user_id"`
	EventID    int       `json:"event_id"`
	TicketCode string    `json:"ticket_code"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type MyRegistrationResponse struct {
	ID            int       `json:"id"`
	EventID       int       `json:"event_id"`
	EventTitle    string    `json:"event_title"`
	EventLocation string    `json:"event_location"`
	EventStart    time.Time `json:"event_start_time"`
	EventEnd      time.Time `json:"event_end_time"`
	TicketCode    string    `json:"ticket_code"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type EventParticipantResponse struct {
	ID         int       `json:"id"`
	UserID     int       `json:"user_id"`
	UserName   string    `json:"user_name"`
	UserEmail  string    `json:"user_email"`
	TicketCode string    `json:"ticket_code"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (r *Registration) ToResponse() *RegistrationResponse {
	return &RegistrationResponse{
		ID:         r.ID,
		UserID:     r.UserID,
		EventID:    r.EventID,
		TicketCode: r.TicketCode,
		Status:     r.Status,
		CreatedAt:  r.CreatedAt,
		UpdatedAt:  r.UpdatedAt,
	}
}
