package config

import (
	"github.com/hibiken/asynq"
)

// QueueDefault adalah nama antrean utama untuk job latar belakang.
const QueueDefault = "default"

// RedisOpt membangun opsi koneksi Redis untuk Asynq dari konfigurasi aplikasi.
func (c *Config) RedisOpt() asynq.RedisClientOpt {
	return asynq.RedisClientOpt{
		Addr:     c.RedisAddr,
		Password: c.RedisPassword,
		DB:       c.RedisDB,
	}
}

// NewAsynqClient membuat client untuk menitipkan job ke antrean (sisi API).
func NewAsynqClient(c *Config) *asynq.Client {
	return asynq.NewClient(c.RedisOpt())
}

// NewWorkerServer membuat server worker Asynq yang mengonsumsi antrean (sisi worker).
func NewWorkerServer(c *Config) *asynq.Server {
	return asynq.NewServer(
		c.RedisOpt(),
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				QueueDefault: 1,
			},
		},
	)
}
