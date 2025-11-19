package infrastructure

import (
	"migration-data/config"
	"migration-data/internal/repository"
	"migration-data/pkg/database"
	"migration-data/pkg/xlogger"

	"github.com/caarlos0/env/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var (
	Cfg  config.Config
	DB   *pgxpool.Pool
	Repo *repository.Repository
)

func init() {
	err := godotenv.Load()
	if err != nil {
		panic("failed to load .env file: " + err.Error())
	}

	if err := env.Parse(&Cfg); err != nil {
		panic("failed to parse env config: " + err.Error())
	}

	xlogger.Setup(Cfg)

	connPool, err := database.ConnectDB(Cfg.DBUrl)
	if err != nil {
		xlogger.Logger.Fatal().Err(err).Msg("failed connecting to database...")
		panic(err)
	}

	DB = connPool

	// Execute the initialization script
	if err := database.ExecuteInitScript(DB); err != nil {
		xlogger.Logger.Fatal().Err(err).Msg("failed executing init.sql script...")
	}

	Repo = repository.NewRepository(DB)

	xlogger.Logger.Info().Msg("config loaded & Connected to database...")
}
