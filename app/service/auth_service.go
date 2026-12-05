package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"eventhub/app/model"
	"eventhub/app/repository"
	"eventhub/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	users    repository.UserRepository
	tokens   repository.TokenRepository
	jwt      *helper.JWTManager
	activity ActivityRecorder
}

func NewAuthService(
	users repository.UserRepository,
	tokens repository.TokenRepository,
	jwt *helper.JWTManager,
	activity ActivityRecorder,
) *AuthService {
	return &AuthService{users: users, tokens: tokens, jwt: jwt, activity: activity}
}

func (s *AuthService) Register(c *fiber.Ctx) error {
	var req model.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body request tidak valid")
	}
	if fields := helper.ValidateStruct(req); len(fields) > 0 {
		return helper.Validation(fields)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return helper.Internal(err)
	}

	user := &model.User{
		Name:         strings.TrimSpace(req.Name),
		Email:        normalizeEmail(req.Email),
		PasswordHash: string(hash),
		Role:         helper.RolePeserta,
	}
	if err := s.users.Create(c.UserContext(), user); err != nil {
		return mapUserRepoError(err)
	}

	location := fmt.Sprintf("/api/v1/users/%d", user.ID)
	return helper.Created(c, "registrasi berhasil", user.ToResponse(), location)
}

func (s *AuthService) Login(c *fiber.Ctx) error {
	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body request tidak valid")
	}
	if fields := helper.ValidateStruct(req); len(fields) > 0 {
		return helper.Validation(fields)
	}

	user, err := s.users.GetByEmail(c.UserContext(), normalizeEmail(req.Email))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.Unauthorized("email atau password salah")
		}
		return helper.Internal(err)
	}

	if !user.IsActive {
		return helper.Forbidden("akun tidak aktif")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return helper.Unauthorized("email atau password salah")
	}

	resp, err := s.issueTokens(c.UserContext(), user)
	if err != nil {
		return helper.Internal(err)
	}

	recordActivity(s.activity, c, model.ActivityEntry{
		ActorID:    user.ID,
		ActorRole:  user.Role,
		Action:     model.ActionAuthLogin,
		EntityType: model.EntityUser,
		EntityID:   user.ID,
		After: map[string]any{
			"email": user.Email,
		},
	})

	return helper.Success(c, fiber.StatusOK, "login berhasil", resp)
}

// issueTokens menerbitkan pasangan token baru dan menyimpan refresh token ke Redis.
func (s *AuthService) issueTokens(ctx context.Context, user *model.User) (*model.AuthResponse, error) {
	pair, err := s.jwt.GenerateTokenPair(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	if err := s.tokens.StoreRefreshToken(ctx, user.ID, pair.RefreshJTI, s.jwt.RefreshTTL()); err != nil {
		return nil, err
	}
	return &model.AuthResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(s.jwt.AccessTTL().Seconds()),
		User:         user.ToResponse(),
	}, nil
}

func (s *AuthService) Refresh(c *fiber.Ctx) error {
	var req model.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body request tidak valid")
	}
	if fields := helper.ValidateStruct(req); len(fields) > 0 {
		return helper.Validation(fields)
	}

	claims, err := s.jwt.ParseRefreshToken(req.RefreshToken)
	if err != nil {
		return helper.Unauthorized("refresh token tidak valid")
	}

	ctx := c.UserContext()

	valid, err := s.tokens.IsRefreshTokenValid(ctx, claims.UserID, claims.ID)
	if err != nil {
		return helper.Internal(err)
	}
	if !valid {
		return helper.Unauthorized("refresh token tidak berlaku")
	}

	// Rotation: refresh token lama langsung dibuang agar tidak bisa dipakai lagi.
	if err := s.tokens.DeleteRefreshToken(ctx, claims.UserID, claims.ID); err != nil {
		return helper.Internal(err)
	}

	user, err := s.users.GetByID(ctx, claims.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.Unauthorized("user tidak ditemukan")
		}
		return helper.Internal(err)
	}
	if !user.IsActive {
		return helper.Forbidden("akun tidak aktif")
	}

	resp, err := s.issueTokens(ctx, user)
	if err != nil {
		return helper.Internal(err)
	}

	return helper.Success(c, fiber.StatusOK, "token diperbarui", resp)
}

func (s *AuthService) Logout(c *fiber.Ctx) error {
	claims, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("tidak terautentikasi")
	}

	ctx := c.UserContext()

	// Blacklist access token yang sedang dipakai selama sisa masa berlakunya.
	var ttl time.Duration
	if claims.ExpiresAt != nil {
		ttl = time.Until(claims.ExpiresAt.Time)
	}
	if err := s.tokens.BlacklistAccessToken(ctx, claims.ID, ttl); err != nil {
		return helper.Internal(err)
	}

	// Jika klien menyertakan refresh token, cabut juga agar sesi benar-benar berakhir.
	var req model.RefreshRequest
	if err := c.BodyParser(&req); err == nil && req.RefreshToken != "" {
		if rc, err := s.jwt.ParseRefreshToken(req.RefreshToken); err == nil && rc.UserID == claims.UserID {
			_ = s.tokens.DeleteRefreshToken(ctx, rc.UserID, rc.ID)
		}
	}

	return helper.Success(c, fiber.StatusOK, "logout berhasil", nil)
}

func (s *AuthService) Me(c *fiber.Ctx) error {
	claims, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("tidak terautentikasi")
	}

	user, err := s.users.GetByID(c.UserContext(), claims.UserID)
	if err != nil {
		return mapUserRepoError(err)
	}

	return helper.Success(c, fiber.StatusOK, "profil pengguna", user.ToResponse())
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func mapUserRepoError(err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return helper.NotFound("user tidak ditemukan")
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return helper.Conflict("email sudah terdaftar")
	}

	return helper.Internal(err)
}
