package worker

import (
	"context"
	"fmt"
	"migration-data/internal/entity"
	"migration-data/internal/repository"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"github.com/schollz/progressbar/v3"
)

type WorkerPool struct {
	WorkerCount int
	Migrator    *Migrator
	Repo        *repository.Repository
	TotalRows   int
	ProgressBar *progressbar.ProgressBar
}

func NewWorkerPool(workerCount int, repo *repository.Repository, totalRows int) *WorkerPool {
	batchID := uuid.New().String()

	// config progress bar
	bar := progressbar.NewOptions(totalRows,
		progressbar.OptionEnableColorCodes(true),
		progressbar.OptionShowBytes(false),
		progressbar.OptionSetDescription("[green]migration patient...[reset]"),
		progressbar.OptionSetTheme(progressbar.Theme{
			Saucer:        "[green]=[reset]",
			SaucerPadding: " ",
			BarStart:      "[",
			BarEnd:        "]",
		}),
		progressbar.OptionThrottle(100*time.Millisecond),
		progressbar.OptionFullWidth(),
	)

	return &WorkerPool{
		WorkerCount: workerCount,
		Repo:        repo,
		TotalRows:   totalRows,
		Migrator:    NewMigrator(repo, batchID),
		ProgressBar: bar,
	}
}

// runner
func (wp *WorkerPool) Run(ctx context.Context, batchSize int) {
	startTime := time.Now()

	jobs := make(chan []entity.EMRPasien, wp.WorkerCount*2)
	var wg sync.WaitGroup

	for i := 0; i < wp.WorkerCount; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for batch := range jobs {
				wp.Migrator.ProcessBatch(ctx, batch)
				wp.ProgressBar.Add(len(batch))
			}
		}(i)
	}

	go func() {
		defer close(jobs)
		lastID := 0

		for {
			data, err := wp.Repo.GetSourceDataBatch(ctx, lastID, batchSize)
			if err != nil {
				log.Error().Err(err).Msg("failed fetch data source, stopping generator")
				break
			}

			if len(data) == 0 {
				break
			}

			lastID = data[len(data)-1].ID

			jobs <- data
		}
	}()

	wg.Wait()

	duration := time.Since(startTime)

	// final reporting
	wp.ProgressBar.Finish()

	fmt.Printf("\n=======================================================\n")
	fmt.Printf("	 Migration Finished \n")
	fmt.Printf("   Total Time: %s\n", duration.Round(time.Second))
	fmt.Printf("   Avg. Speed: %.2f row/detik\n", float64(wp.Migrator.SuccessCount)/duration.Seconds())
	fmt.Printf("   Data Success: %d\n", wp.Migrator.SuccessCount)
	fmt.Printf("   Data Failed: %d\n", wp.Migrator.FailureCount)
	fmt.Printf("   ID Process (Batch ID): %s\n", wp.Migrator.BatchID)
	fmt.Printf("=======================================================\n")
}
