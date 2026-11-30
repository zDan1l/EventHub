package service

import (
	"errors"
	"fmt"
	"strings"

	"eventhub/app/model"
	"eventhub/app/repository"
	"eventhub/helper"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	users  repository.UserRepository
	tokens repository.TokenRepository
	jwt    *helper.JWTManager
}

func NewAuthService(users repository.UserRepository, tokens repository.TokenRepository, jwt *helper.JWTManager) *AuthService {
	return &AuthService{users: users, tokens: tokens, jwt: jwt}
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
