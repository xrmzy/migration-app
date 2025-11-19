package main

import (
	"bufio"
	"context"
	"migration-data/internal/infrastructure"
	"migration-data/internal/worker"
	"migration-data/pkg/xlogger"
	"os"
	"strings"
	"time"
)

func main() {
	if infrastructure.Repo == nil {
		xlogger.Logger.Fatal().Msg("configuration repository is not initialized")
	}

	xlogger.Logger.Info().Msg("please run command for continue the migration process")

	scanner := bufio.NewScanner(os.Stdin)
	xlogger.Logger.Info().Msg("type 'migrate' to start the process (or Ctrl+C to exit): ")

	scanner.Scan()
	command := strings.ToLower(strings.TrimSpace(scanner.Text()))

	if command != "migrate" {
		xlogger.Logger.Warn().Msgf("Command '%s' received. Exiting safely without running migration.", command)
		infrastructure.DB.Close()
		return
	}

	totalRows, err := infrastructure.Repo.GetTotalPatientCount(context.Background())
	if err != nil {
		xlogger.Logger.Fatal().Err(err).Msg("failed counting total data from source")
	}

	pool := worker.NewWorkerPool(
		infrastructure.Cfg.WorkerCount,
		infrastructure.Repo,
		totalRows,
	)

	xlogger.Logger.Info().Int("total_data", totalRows).Msg("starting migration data...")

	pool.Run(context.Background(), infrastructure.Cfg.BatchSize)

	xlogger.Logger.Info().Msg("execution migration data completed.")

	infrastructure.DB.Close()

	time.Sleep(500 * time.Millisecond)
}
