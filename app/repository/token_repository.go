package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// TokenRepository mengelola status token sesi di Redis:
// refresh token yang aktif dan blacklist access token setelah logout.
type TokenRepository interface {
	StoreRefreshToken(ctx context.Context, userID int, jti string, ttl time.Duration) error
	IsRefreshTokenValid(ctx context.Context, userID int, jti string) (bool, error)
	DeleteRefreshToken(ctx context.Context, userID int, jti string) error
	BlacklistAccessToken(ctx context.Context, jti string, ttl time.Duration) error
	IsAccessTokenBlacklisted(ctx context.Context, jti string) (bool, error)
}

type tokenRepository struct {
	rdb *redis.Client
}

func NewTokenRepository(rdb *redis.Client) TokenRepository {
	return &tokenRepository{rdb: rdb}
}

func refreshKey(userID int, jti string) string {
	return fmt.Sprintf("refresh:%d:%s", userID, jti)
}

func blacklistKey(jti string) string {
	return "blacklist:" + jti
}

func (r *tokenRepository) StoreRefreshToken(ctx context.Context, userID int, jti string, ttl time.Duration) error {
	return r.rdb.Set(ctx, refreshKey(userID, jti), "1", ttl).Err()
}

func (r *tokenRepository) IsRefreshTokenValid(ctx context.Context, userID int, jti string) (bool, error) {
	n, err := r.rdb.Exists(ctx, refreshKey(userID, jti)).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *tokenRepository) DeleteRefreshToken(ctx context.Context, userID int, jti string) error {
	return r.rdb.Del(ctx, refreshKey(userID, jti)).Err()
}

func (r *tokenRepository) BlacklistAccessToken(ctx context.Context, jti string, ttl time.Duration) error {
	if ttl <= 0 {
		// access token sudah kedaluwarsa, tidak perlu di-blacklist
		return nil
	}
	return r.rdb.Set(ctx, blacklistKey(jti), "1", ttl).Err()
}

func (r *tokenRepository) IsAccessTokenBlacklisted(ctx context.Context, jti string) (bool, error) {
	n, err := r.rdb.Exists(ctx, blacklistKey(jti)).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}
