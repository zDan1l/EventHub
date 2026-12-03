package model

import "time"

type Event struct {
	ID             int       `json:"id"`
	CategoryID     *int64    `json:"category_id,omitempty"`
	Category       *Category `json:"category,omitempty"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	Location       string    `json:"location"`
	StartTime      time.Time `json:"start_time"`
	EndTime        time.Time `json:"end_time"`
	Quota          int       `json:"quota"`
	RemainingQuota int       `json:"remaining_quota"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
}

type EventResponse struct {
	ID             int       `json:"id"`
	Category       *Category `json:"category"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	Location       string    `json:"location"`
	StartTime      time.Time `json:"start_time"`
	EndTime        time.Time `json:"end_time"`
	Quota          int       `json:"quota"`
	RemainingQuota int       `json:"remaining_quota"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
}

type CreateEventRequest struct {
	CategoryID  *int64    `json:"category_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Quota       int       `json:"quota"`
	IsActive    bool      `json:"is_active"`
}

type UpdateEventRequest struct {
	CategoryID  *int64     `json:"category_id"`
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	Location    *string    `json:"location"`
	StartTime   *time.Time `json:"start_time"`
	EndTime     *time.Time `json:"end_time"`
	Quota       *int       `json:"quota"`
	IsActive    *bool      `json:"is_active"`
}

type EventListFilter struct {
	Q        string
	Category string
	From     *time.Time
	To       *time.Time
	Page     int
	Limit    int
	Offset   int
}
