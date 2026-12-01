package main

import (
	"context"
	"log"
	"time"

	"eventhub/app/repository"
	"eventhub/app/service"
	"eventhub/config"
	"eventhub/database"
	"eventhub/helper"
	"eventhub/middleware"
	"eventhub/route"
)

func main() {
	cfg := config.Load()

	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("gagal koneksi database: %v", err)
	}
	defer db.Close()

	mongoClient, err := database.NewMongoClient(context.Background())
	if err != nil {
		log.Fatalf("gagal terhubung ke MongoDB: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = mongoClient.Disconnect(ctx)
	}()

	redisClient, err := database.NewRedis(cfg)
	if err != nil {
		log.Fatalf("gagal koneksi redis: %v", err)
	}
	defer redisClient.Close()

	jwtManager := helper.NewJWTManager(
		cfg.JWTAccessSecret,
		cfg.JWTRefreshSecret,
		cfg.JWTAccessTTLMinutes,
		cfg.JWTRefreshTTLHours,
	)
	loginRateLimit := middleware.LoginRateLimit(
		redisClient,
		cfg.LoginMaxAttempts,
		time.Duration(cfg.LoginBlockMinutes)*time.Minute,
	)

	userRepository := repository.NewUserRepository(db)
	tokenRepository := repository.NewTokenRepository(redisClient)
	eventRepository := repository.NewEventRepository(db)
	categoryRepository := repository.NewCategoryRepository(db)
	notificationRepository := repository.NewNotificationRepository(db)

	deps := route.Dependencies{
		DB:                  db,
		Mongo:               mongoClient,
		JWT:                 jwtManager,
		TokenRepository:     tokenRepository,
		LoginRateLimit:      loginRateLimit,
		AuthService:         service.NewAuthService(userRepository, tokenRepository, jwtManager),
		EventService:        service.NewEventService(eventRepository),
		CategoryService:     service.NewCategoryService(categoryRepository),
		NotificationService: service.NewNotificationService(notificationRepository),
	}

	app := config.NewApp(cfg, deps)

	if err := app.Listen(cfg.ServerAddr()); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
}
