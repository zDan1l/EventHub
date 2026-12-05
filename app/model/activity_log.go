package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	ActionAuthLogin             = "auth.login"
	ActionEventCreated          = "event.created"
	ActionEventUpdated          = "event.updated"
	ActionEventDeleted          = "event.deleted"
	ActionRegistrationCreated   = "registration.created"
	ActionRegistrationApproved  = "registration.approved"
	ActionRegistrationRejected  = "registration.rejected"
	ActionRegistrationCancelled = "registration.cancelled"
	ActionAttendanceCheckedIn   = "attendance.checked_in"
	ActionCategoryCreated       = "category.created"
	ActionCategoryUpdated       = "category.updated"
	ActionCategoryDeleted       = "category.deleted"
)

const (
	EntityUser         = "user"
	EntityEvent        = "event"
	EntityRegistration = "registration"
	EntityAttendance   = "attendance"
	EntityCategory     = "category"
)

type ActivityEntity struct {
	Type string `bson:"type" json:"type"`
	ID   int    `bson:"id" json:"id"`
}

type ActivityLog struct {
	ID        bson.ObjectID  `bson:"_id,omitempty" json:"id"`
	ActorID   int            `bson:"actor_id" json:"actor_id"`
	ActorRole string         `bson:"actor_role" json:"actor_role"`
	Action    string         `bson:"action" json:"action"`
	Entity    ActivityEntity `bson:"entity" json:"entity"`
	Before    any            `bson:"before" json:"before"`
	After     any            `bson:"after" json:"after"`
	Note      *string        `bson:"note" json:"note"`
	RequestID string         `bson:"request_id" json:"request_id"`
	IP        string         `bson:"ip" json:"ip"`
	CreatedAt time.Time      `bson:"created_at" json:"created_at"`
}

type ActivityEntry struct {
	ActorID    int
	ActorRole  string
	Action     string
	EntityType string
	EntityID   int
	Before     any
	After      any
	Note       *string
}

type ActivityLogFilter struct {
	ActorID *int
	Action  string
	From    *time.Time
	To      *time.Time
	Page    int
	Limit   int
}
