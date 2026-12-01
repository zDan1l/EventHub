package main

import (
	"log"

	"eventhub/app/model"
	"eventhub/app/repository"
	"eventhub/app/service"
	"eventhub/config"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
)

// newWorkerMux membangun router handler Asynq untuk seluruh jenis job.
func newWorkerMux(db *pgxpool.Pool) *asynq.ServeMux {
	notificationRepository := repository.NewNotificationRepository(db)
	notificationWorker := service.NewNotificationWorker(notificationRepository)

	mux := asynq.NewServeMux()
	mux.HandleFunc(model.TaskNotificationSend, notificationWorker.HandleSend)
	return mux
}

// runWorker menjalankan server worker Asynq (blocking) sampai proses dihentikan.
func runWorker(cfg *config.Config, db *pgxpool.Pool) error {
	srv := config.NewWorkerServer(cfg)
	log.Println("worker: mulai mengonsumsi antrean notifikasi")
	return srv.Run(newWorkerMux(db))
}
