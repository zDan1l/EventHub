package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"eventhub/app/model"

	"github.com/redis/go-redis/v9"
)

const (
	eventListKeyPrefix   = "event:list:"
	eventDetailKeyPrefix = "event:detail:"

	eventCacheReadTimeout       = 500 * time.Millisecond
	eventCacheWriteTimeout      = 500 * time.Millisecond
	eventCacheInvalidateTimeout = 3 * time.Second
)

// EventListCache adalah payload yang disimpan di Redis untuk daftar event.
// Total ikut disimpan agar metadata pagination tetap benar saat cache hit.
type EventListCache struct {
	Items []model.EventResponse `json:"items"`
	Total int                   `json:"total"`
}

type EventCacheRepository interface {
	GetList(ctx context.Context, filter model.EventListFilter) (*EventListCache, error)
	SetList(ctx context.Context, filter model.EventListFilter, data *EventListCache, ttl time.Duration) error
	GetDetail(ctx context.Context, id int) (*model.EventResponse, error)
	SetDetail(ctx context.Context, id int, data *model.EventResponse, ttl time.Duration) error
	Invalidate(ctx context.Context, id int) error
}

type eventCacheRepository struct {
	client *redis.Client
}

func NewEventCacheRepository(client *redis.Client) EventCacheRepository {
	return &eventCacheRepository{client: client}
}

func EventListCacheKey(filter model.EventListFilter) string {
	values := url.Values{}
	values.Set("q", filter.Q)
	values.Set("category", filter.Category)

	if filter.From != nil {
		values.Set("from", filter.From.UTC().Format(time.RFC3339Nano))
	}
	if filter.To != nil {
		values.Set("to", filter.To.UTC().Format(time.RFC3339Nano))
	}

	page, limit := filter.Page, filter.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	values.Set("page", strconv.Itoa(page))
	values.Set("limit", strconv.Itoa(limit))

	sum := sha256.Sum256([]byte(values.Encode()))
	return eventListKeyPrefix + hex.EncodeToString(sum[:])
}

func EventDetailCacheKey(id int) string {
	return fmt.Sprintf("%s%d", eventDetailKeyPrefix, id)
}

func (r *eventCacheRepository) GetList(ctx context.Context, filter model.EventListFilter) (*EventListCache, error) {
	if r == nil || r.client == nil {
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(ctx, eventCacheReadTimeout)
	defer cancel()

	raw, err := r.client.Get(ctx, EventListCacheKey(filter)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var data EventListCache
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	if data.Items == nil {
		data.Items = make([]model.EventResponse, 0)
	}

	return &data, nil
}

func (r *eventCacheRepository) SetList(ctx context.Context, filter model.EventListFilter, data *EventListCache, ttl time.Duration) error {
	if r == nil || r.client == nil || data == nil {
		return nil
	}
	if ttl <= 0 {
		return nil
	}

	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, eventCacheWriteTimeout)
	defer cancel()

	return r.client.Set(ctx, EventListCacheKey(filter), payload, ttl).Err()
}

func (r *eventCacheRepository) GetDetail(ctx context.Context, id int) (*model.EventResponse, error) {
	if r == nil || r.client == nil {
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(ctx, eventCacheReadTimeout)
	defer cancel()

	raw, err := r.client.Get(ctx, EventDetailCacheKey(id)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var data model.EventResponse
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}

	return &data, nil
}

func (r *eventCacheRepository) SetDetail(ctx context.Context, id int, data *model.EventResponse, ttl time.Duration) error {
	if r == nil || r.client == nil || data == nil {
		return nil
	}
	if ttl <= 0 {
		return nil
	}

	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, eventCacheWriteTimeout)
	defer cancel()

	return r.client.Set(ctx, EventDetailCacheKey(id), payload, ttl).Err()
}

func (r *eventCacheRepository) Invalidate(ctx context.Context, id int) error {
	if r == nil || r.client == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, eventCacheInvalidateTimeout)
	defer cancel()

	if err := r.client.Del(ctx, EventDetailCacheKey(id)).Err(); err != nil {
		return err
	}

	var cursor uint64
	for {
		keys, next, err := r.client.Scan(ctx, cursor, eventListKeyPrefix+"*", 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := r.client.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}

		cursor = next
		if cursor == 0 {
			return nil
		}
	}
}
