package model

import "time"

// TaskNotificationSend adalah jenis task antrean untuk pengiriman notifikasi (Asynq).
const TaskNotificationSend = "notification:send"

// Tipe notifikasi yang dikenal sistem.
const (
	NotifRegistrationApproved = "registration_approved"
	NotifRegistrationRejected = "registration_rejected"
	NotifCheckedIn            = "checked_in"
)

// Notification adalah entitas notifikasi milik satu user.
type Notification struct {
	ID        int64     `json:"id"`
	UserID    int       `json:"user_id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

// NotificationJob adalah payload yang dititipkan ke antrean, lalu disimpan worker.
type NotificationJob struct {
	UserID int    `json:"user_id"`
	Type   string `json:"type"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}
