package config

import (
	"log"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	DBUrl         string `env:"DB_DSN,required"`
	WorkerCount   int    `env:"WORKER_COUNT" envDefault:"20"`
	BatchSize     int    `env:"BATCH_SIZE" envDefault:"1000"`
	IsDevelopment bool   `env:"IS_DEVELOPMENT"`
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("CRITICAL: failed load the file .env |  Error: ", err)
	}

	cfg := &Config{}

	if err := env.Parse(cfg); err != nil {
		log.Fatalf("CRITICAL: failed parsing config env Please check variable required | Error: %v", err)
	}

	return cfg
}
