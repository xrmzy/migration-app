package worker

import (
	"context"
	"fmt"
	"migration-data/internal/entity"
	"migration-data/internal/repository"
	"migration-data/pkg/xlogger"
	"sync/atomic"
)

type Migrator struct {
	Repo         *repository.Repository
	SuccessCount uint64
	FailureCount uint64
	BatchID      string
}

func NewMigrator(repo *repository.Repository, batchID string) *Migrator {
	return &Migrator{
		Repo:    repo,
		BatchID: batchID,
	}
}

// log descriptive
func createDescriptiveLog(p entity.SIMRSPasien, status string) string {
	return fmt.Sprintf("Data pasien %s (%s) dari kota %s di %s. Status: %s.",
		p.NamaLengkap,
		p.Gender,
		p.Kota,
		p.Provinsi,
		status)
}

func (m *Migrator) ProcessBatch(ctx context.Context, batchData []entity.EMRPasien) {
	if len(batchData) == 0 {
		return
	}

	var targets []entity.SIMRSPasien
	for _, src := range batchData {
		targets = append(targets, Transform(src))
	}

	err := m.Repo.InsertBatchBulk(ctx, targets)
	if err == nil {
		xlogger.Logger.Debug().
			Int("count", len(targets)).
			Msg("Batch insert completed successfully.")
		atomic.AddUint64(&m.SuccessCount, uint64(len(targets)))
		return
	}

	xlogger.Logger.Warn().
		Err(err).
		Int("batch_size", len(targets)).
		Msg("failed bulk insert, change to mode row-by-row fallback")

	for _, t := range targets {
		errSingle := m.Repo.InsertSingle(ctx, t)
		if errSingle != nil {
			// use log descriptive
			logMsg := createDescriptiveLog(t, "FAILED")

			// log to migration_logs table
			logErr := m.Repo.LogFailure(ctx, m.BatchID, t, errSingle.Error())
			if logErr != nil {
				xlogger.Logger.Error().Err(logErr).Msg("failed write log to DB!")
			}

			// log terminal
			xlogger.Logger.Error().
				Str("pasien_uuid", t.ID).
				Err(errSingle).
				Msgf("%s Detail Error: %s", logMsg, errSingle.Error())

			atomic.AddUint64(&m.FailureCount, 1) // counter failed
		} else {
			// use log descriptive
			logMsg := createDescriptiveLog(t, "SUCCESS")

			xlogger.Logger.Debug().
				Str("pasien_uuid", t.ID).
				Msg(logMsg)
			atomic.AddUint64(&m.SuccessCount, 1) // counter success
		}
	}
}
