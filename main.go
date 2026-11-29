package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"time"

	"eventhub/app/repository"
	"eventhub/app/service"
	"eventhub/config"
	"eventhub/database"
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
		log.Fatalf("gagal terhubung ke MongoDB", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = mongoClient.Disconnect(ctx)
	}()
	// buat kategori nanti
	// mongoDB := mongoClient.Database(config.Load().MongoDatabase)

	eventRepository := repository.NewEventRepository(db)
	deps := route.Dependencies{
		DB: db,
		Mongo: mongoClient,
		EventService: service.NewEventService(eventRepository),
	}

	app := config.NewApp(deps)

	if err := app.Listen(cfg.ServerAddr()); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
}
