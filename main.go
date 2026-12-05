package main

import (
	"context"
	"flag"
	"log"
	"time"

	"eventhub/app/repository"
	"eventhub/app/service"
	"eventhub/config"
	"eventhub/database"
	"eventhub/helper"
	"eventhub/middleware"
	"eventhub/route"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	role := flag.String("role", "all", "peran proses: api | worker | all")
	flag.Parse()

	cfg := config.Load()

	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("gagal koneksi database: %v", err)
	}
	defer db.Close()

	switch *role {
	case "api":
		runAPI(cfg, db)
	case "worker":
		if err := runWorker(cfg, db); err != nil {
			log.Fatalf("worker berhenti: %v", err)
		}
	case "all":
		go func() {
			if err := runWorker(cfg, db); err != nil {
				log.Fatalf("worker berhenti: %v", err)
			}
		}()
		runAPI(cfg, db)
	default:
		log.Fatalf("role tidak dikenal: %q (pilih: api | worker | all)", *role)
	}
}

func runAPI(cfg *config.Config, db *pgxpool.Pool) {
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
		log.Printf("peringatan: Redis tidak tersedia, cache event dinonaktifkan sementara: %v", err)
	}
	if redisClient != nil {
		defer redisClient.Close()
	}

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
	eventCacheRepository := repository.NewEventCacheRepository(redisClient)
	categoryRepository := repository.NewCategoryRepository(db)
	notificationRepository := repository.NewNotificationRepository(db)
	registrationRepository := repository.NewRegistrationRepository(db)
	attendanceRepository := repository.NewAttendanceRepository(db)
	reviewRepository := repository.NewReviewRepository(mongoClient.Database(cfg.MongoDatabase))
	activityLogRepository := repository.NewActivityLogRepository(mongoClient.Database(cfg.MongoDatabase))
	activityLogService := service.NewActivityLogService(activityLogRepository)
	// Recorder dipakai service untuk mencatat aksi penting secara asinkron.
	activityRecorder := service.NewActivityRecorder(activityLogRepository)
	asynqClient := config.NewAsynqClient(cfg)
	defer asynqClient.Close()

	indexCtx, cancelIndex := context.WithTimeout(context.Background(), 10*time.Second)
	if err := reviewRepository.EnsureIndexes(indexCtx); err != nil {
		cancelIndex()
		log.Fatalf("gagal membuat indeks review: %v", err)
	}
	if err := activityLogRepository.EnsureIndexes(indexCtx); err != nil {
		cancelIndex()
		log.Fatalf("gagal membuat indeks activity log: %v", err)
	}
	cancelIndex()

	deps := route.Dependencies{
		DB:              db,
		Mongo:           mongoClient,
		JWT:             jwtManager,
		TokenRepository: tokenRepository,
		LoginRateLimit:  loginRateLimit,
		AuthService:     service.NewAuthService(userRepository, tokenRepository, jwtManager, activityRecorder),
		EventService:    service.NewEventService(eventRepository, activityRecorder, eventCacheRepository),
		CategoryService: service.NewCategoryService(categoryRepository, activityRecorder),
		RegistrationService: service.NewRegistrationService(
			registrationRepository,
			eventRepository,
			repository.NewTxManager(db),
			redisClient,
			service.NewNotificationPublisher(asynqClient),
			activityRecorder,
		),
		AttendanceService: service.NewAttendanceService(
			attendanceRepository,
			registrationRepository,
			eventRepository,
			service.NewNotificationPublisher(asynqClient),
			activityRecorder,
		),
		NotificationService: service.NewNotificationService(notificationRepository),
		ReviewService:       service.NewReviewService(reviewRepository, eventRepository, attendanceRepository, userRepository),
		ActivityLogService:  activityLogService,
	}

	app := config.NewApp(cfg, deps)

	if err := app.Listen(cfg.ServerAddr()); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
}
