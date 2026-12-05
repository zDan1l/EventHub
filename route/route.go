package route

import (
	"context"
	"time"

	"eventhub/app/repository"
	"eventhub/app/service"
	"eventhub/helper"
	"eventhub/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Dependencies menampung seluruh service & komponen yang dibutuhkan route.
// Tiap fitur menambahkan field-nya sendiri di sini.
type Dependencies struct {
	DB    *pgxpool.Pool
	Mongo *mongo.Client

	JWT             *helper.JWTManager
	TokenRepository repository.TokenRepository
	LoginRateLimit  fiber.Handler

	AuthService         *service.AuthService
	EventService        *service.EventService
	CategoryService     *service.CategoryService
	RegistrationService *service.RegistrationService
	AttendanceService   *service.AttendanceService
	NotificationService *service.NotificationService
	ReviewService       *service.ReviewService
	ActivityLogService  *service.ActivityLogService

	// ActivityRecorder disiapkan sebagai stub untuk service lain yang nanti
	// akan memanggil Record(...) pada aksi masing-masing.
	ActivityRecorder service.ActivityRecorder
}

// Setup mendaftarkan seluruh endpoint di bawah /api/v1.
// Tiap fitur punya file register-nya sendiri (register<Fitur>Routes).
func Setup(app *fiber.App, deps Dependencies) {
	app.Get("/health", healthCheck(deps.DB, deps.Mongo))

	api := app.Group("/api")
	api.Use(middleware.RequireJSON)
	v1 := api.Group("/v1")

	registerAuthRoutes(v1, deps)
	registerEventRoutes(v1, deps)
	registerCategoryRoutes(v1, deps)
	registerRegistrationRoutes(v1, deps)
	registerAttendanceRoutes(v1, deps)
	registerNotificationRoutes(v1, deps)
	registerReviewRoutes(v1, deps)
	registerActivityLogRoutes(v1, deps)
}

func healthCheck(pool *pgxpool.Pool, mongoClient *mongo.Client) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			return helper.ServiceUnavailable("PostgreSQL can't connects")
		}
		if err := mongoClient.Ping(ctx, nil); err != nil {
			return helper.ServiceUnavailable("MongoDB can't connects")
		}
		return helper.Success(c, fiber.StatusOK, "server, PostgreSQL, and MongoDB is running", nil)
	}
}
