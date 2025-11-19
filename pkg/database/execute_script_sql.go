package database

import (
	"context"
	"fmt"
	"migration-data/pkg/xlogger"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// spinner progress for execute script
func runSpinner(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	const spinner = `|/-\`
	i := 0
	for {
		select {
		case <-ctx.Done():
			fmt.Print("\r")
			return
		default:
			fmt.Printf("\r[WAITING] %s Initialization database... %c", time.Now().Format("15:04:05"), spinner[i%len(spinner)])
			i++
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func ExecuteInitScript(pool *pgxpool.Pool) error {
	log := xlogger.Logger

	filePath := filepath.Join("pkg", "database", "init.sql")

	script, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file init.sql: %w", err)
	}

	log.Info().Msg("starting execution of init.sql script to setup database...")

	// 20 minutes max time for insert data
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()

	// wait group for spinner
	var wg sync.WaitGroup
	wg.Add(1)
	go runSpinner(ctx, &wg)

	_, err = pool.Exec(ctx, string(script))
	if err != nil {
		return fmt.Errorf("failed execution script init.sql: %w", err)
	}

	log.Info().Msg("execution of init.sql script completed successfully.")
	return nil
}
