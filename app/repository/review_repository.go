package repository

import (
	"context"
	"errors"

	"eventhub/app/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const reviewCollectionName = "event_reviews"

var ErrReviewDuplicate = errors.New("review untuk event ini sudah ada")

type ReviewRepository interface {
	Create(ctx context.Context, review *model.Review) error
	ExistsByEventAndUser(ctx context.Context, eventID, userID int) (bool, error)
	ListByEvent(ctx context.Context, eventID, page, limit int) ([]model.Review, int, error)
	AverageRating(ctx context.Context, eventID int) (float64, error)
	EnsureIndexes(ctx context.Context) error
}

type reviewRepository struct {
	collection *mongo.Collection
}

func NewReviewRepository(db *mongo.Database) ReviewRepository {
	return &reviewRepository{collection: db.Collection(reviewCollectionName)}
}

func (r *reviewRepository) Create(ctx context.Context, review *model.Review) error {
	if review.ID.IsZero() {
		review.ID = bson.NewObjectID()
	}

	result, err := r.collection.InsertOne(ctx, review)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return ErrReviewDuplicate
		}
		return err
	}

	if id, ok := result.InsertedID.(bson.ObjectID); ok {
		review.ID = id
	}

	return nil
}

func (r *reviewRepository) ExistsByEventAndUser(ctx context.Context, eventID, userID int) (bool, error) {
	filter := bson.M{"event_id": eventID, "user_id": userID}

	total, err := r.collection.CountDocuments(ctx, filter, options.Count().SetLimit(1))
	if err != nil {
		return false, err
	}

	return total > 0, nil
}

func (r *reviewRepository) ListByEvent(ctx context.Context, eventID, page, limit int) ([]model.Review, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	filter := bson.M{"event_id": eventID}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	findOptions := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}).
		SetSkip(int64((page - 1) * limit)).
		SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()

	reviews := make([]model.Review, 0)
	if err := cursor.All(ctx, &reviews); err != nil {
		return nil, 0, err
	}

	return reviews, int(total), nil
}

func (r *reviewRepository) AverageRating(ctx context.Context, eventID int) (float64, error) {
	pipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: bson.D{{Key: "event_id", Value: eventID}}}},
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: nil},
			{Key: "average_rating", Value: bson.D{{Key: "$avg", Value: "$rating"}}},
		}}},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()

	if cursor.Next(ctx) {
		var result struct {
			AverageRating float64 `bson:"average_rating"`
		}
		if err := cursor.Decode(&result); err != nil {
			return 0, err
		}
		return result.AverageRating, nil
	}

	if err := cursor.Err(); err != nil {
		return 0, err
	}

	return 0, nil
}

func (r *reviewRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "event_id", Value: 1},
			{Key: "user_id", Value: 1},
		},
		Options: options.Index().SetUnique(true).SetName("uniq_event_user_review"),
	})

	return err
}
