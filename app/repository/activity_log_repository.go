package repository

import (
	"context"
	"time"

	"eventhub/app/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const activityLogCollectionName = "activity_logs"

type ActivityLogRepository interface {
	Create(ctx context.Context, activity *model.ActivityLog) error
	List(ctx context.Context, filter model.ActivityLogFilter) ([]model.ActivityLog, int, error)
	EnsureIndexes(ctx context.Context) error
}

type activityLogRepository struct {
	collection *mongo.Collection
}

func NewActivityLogRepository(db *mongo.Database) ActivityLogRepository {
	return &activityLogRepository{collection: db.Collection(activityLogCollectionName)}
}

func (r *activityLogRepository) Create(ctx context.Context, activity *model.ActivityLog) error {
	if activity.ID.IsZero() {
		activity.ID = bson.NewObjectID()
	}
	if activity.CreatedAt.IsZero() {
		activity.CreatedAt = time.Now().UTC()
	}

	_, err := r.collection.InsertOne(ctx, activity)
	return err
}

func (r *activityLogRepository) List(ctx context.Context, filter model.ActivityLogFilter) ([]model.ActivityLog, int, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 10
	}

	query := buildActivityLogFilter(filter)

	total, err := r.collection.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	findOptions := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}).
		SetSkip(int64((filter.Page - 1) * filter.Limit)).
		SetLimit(int64(filter.Limit))

	cursor, err := r.collection.Find(ctx, query, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()

	activities := make([]model.ActivityLog, 0)
	if err := cursor.All(ctx, &activities); err != nil {
		return nil, 0, err
	}

	return activities, int(total), nil
}

func (r *activityLogRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "created_at", Value: -1}},
			Options: options.Index().SetName("idx_activity_logs_created_at"),
		},
		{
			Keys: bson.D{
				{Key: "actor_id", Value: 1},
				{Key: "created_at", Value: -1},
			},
			Options: options.Index().SetName("idx_activity_logs_actor_created_at"),
		},
	})

	return err
}

func buildActivityLogFilter(filter model.ActivityLogFilter) bson.M {
	query := bson.M{}

	if filter.ActorID != nil {
		query["actor_id"] = *filter.ActorID
	}
	if filter.Action != "" {
		query["action"] = filter.Action
	}
	if filter.From != nil || filter.To != nil {
		dateRange := bson.M{}
		if filter.From != nil {
			dateRange["$gte"] = *filter.From
		}
		if filter.To != nil {
			dateRange["$lte"] = *filter.To
		}
		query["created_at"] = dateRange
	}

	return query
}
