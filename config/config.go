package config

import (
	"errors"
	"log"
	"log/slog"
	"os"
	"strconv"

	"eventhub/helper"
	"eventhub/middleware"
	"eventhub/route"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

const AppName = "EventHub"

type Config struct {
	AppPort string
	AppEnv  string

	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	DatabaseURL string

	MongoURI      string
	MongoDatabase string
	MongoMaxpool  int

	RedisAddr     string
	RedisPassword string
	RedisDB       int

	JWTAccessSecret     string
	JWTAccessTTLMinutes int
	JWTRefreshSecret    string
	JWTRefreshTTLHours  int

	LoginMaxAttempts  int
	LoginBlockMinutes int

	CORSAllowedOrigins string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("config: file .env tidak ditemukan, memakai environment sistem")
	}

	return &Config{
		AppPort: getEnv("APP_PORT", "8080"),
		AppEnv:  getEnv("APP_ENV", "development"),

		DBHost:      getEnv("DB_HOST", "localhost"),
		DBPort:      getEnv("DB_PORT", "5432"),
		DBUser:      getEnv("DB_USER", "eventhub"),
		DBPassword:  getEnv("DB_PASSWORD", "eventhub"),
		DBName:      getEnv("DB_NAME", "eventhub"),
		DatabaseURL: getEnv("DATABASE_URL", ""),

		MongoURI:      getEnv("MONGO_URI", ""),
		MongoDatabase: getEnv("MONGO_DATABASE", "eventhub"),
		MongoMaxpool:  getEnvInt("MONGO_MAXPOOL", 20),

		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnvInt("REDIS_DB", 0),

		JWTAccessSecret:     getEnv("JWT_ACCESS_SECRET", ""),
		JWTAccessTTLMinutes: getEnvInt("JWT_ACCESS_TTL_MINUTES", 15),
		JWTRefreshSecret:    getEnv("JWT_REFRESH_SECRET", ""),
		JWTRefreshTTLHours:  getEnvInt("JWT_REFRESH_TTL_HOURS", 168),

		LoginMaxAttempts:  getEnvInt("LOGIN_MAX_ATTEMPTS", 5),
		LoginBlockMinutes: getEnvInt("LOGIN_BLOCK_MINUTES", 15),

		CORSAllowedOrigins: getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173"),
	}
}

func NewApp(cfg *Config, deps route.Dependencies) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      AppName,
		ErrorHandler: errorHandler,
	})

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	middleware.Register(app, logger, cfg.CORSAllowedOrigins)

	route.Setup(app, deps)

	app.Use(func(c *fiber.Ctx) error {
		return helper.NotFound("No endpoints found")
	})

	return app
}

func errorHandler(c *fiber.Ctx, err error) error {
	var appErr *helper.AppError
	if errors.As(err, &appErr) {
		resp := helper.WebResponse{Success: false, Message: appErr.Message}
		if appErr.Fields != nil {
			resp.Errors = appErr.Fields
		}
		return c.Status(appErr.Status).JSON(resp)
	}

	return c.Status(fiber.StatusInternalServerError).JSON(helper.WebResponse{
		Success: false,
		Message: "Internal server error",
	})
}

func (c *Config) ServerAddr() string {
	return ":" + c.AppPort
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		if n, err := strconv.Atoi(value); err == nil {
			return n
		}
		log.Printf("config: %s bukan angka valid (%q), memakai default %d", key, value, fallback)
	}
	return fallback
}
