package route

import (
	"context"
	"eventhub/app/service"
	"eventhub/helper"
	"eventhub/middleware"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Dependencies struct {
	DB *pgxpool.Pool
	Mongo *mongo.Client
	EventService *service.EventService
}

func Setup(app *fiber.App, deps Dependencies) {
	app.Get("/health", healthCheck(deps.DB, deps.Mongo))

	api := app.Group("/api")
	api.Use(middleware.RequireJSON)

	v1 := api.Group("/v1")

	events := v1.Group("/events")
	events.Get("/", deps.EventService.GetAllEvents)
	events.Post("/", deps.EventService.CreateEvent)
	events.Get("/:id", deps.EventService.GetEventByID)
	events.Put("/:id", deps.EventService.UpdateEvent)
	events.Delete("/:id", deps.EventService.DeleteEvent)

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
