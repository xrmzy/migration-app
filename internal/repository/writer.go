package repository

import (
	"context"
	"fmt"
	"migration-data/internal/entity"
	"time"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) InsertBatchBulk(ctx context.Context, data []entity.SIMRSPasien) error {
	rows := [][]interface{}{}
	for _, p := range data {
		rows = append(rows, []interface{}{
			p.ID, p.NamaLengkap, p.TanggalLahir, p.Gender, p.Email,
			p.Telepon, p.AlamatLengkap, p.Kota, p.Provinsi, p.KodePos,
			p.GolonganDarah, p.NamaKontakDarurat, p.TeleponKontakDarurat, p.TanggalReg,
		})
	}

	count, err := r.DB.CopyFrom(
		ctx,
		pgx.Identifier{"simrs", "pasien"},
		[]string{
			"pasien_uuid", "nama_lengkap", "tanggal_lahir", "gender", "email",
			"telepon", "alamat_lengkap", "kota", "provinsi", "kode_pos",
			"golongan_darah", "nama_kontak_darurat", "telepon_kontak_darurat", "tanggal_registrasi",
		},
		pgx.CopyFromRows(rows),
	)

	if err != nil {
		return err
	}

	if int(count) != len(data) {
		return fmt.Errorf("mismatch: sent %d stored %d", len(data), count)
	}

	return nil
}

func (r *Repository) InsertSingle(ctx context.Context, p entity.SIMRSPasien) error {
	query := `
		INSERT INTO simrs.pasien (
			pasien_uuid, nama_lengkap, tanggal_lahir, gender, email,
			telepon, alamat_lengkap, kota, provinsi, kode_pos,
			golongan_darah, nama_kontak_darurat, telepon_kontak_darurat, tanggal_registrasi
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
		)
		ON CONFLICT (pasien_uuid) DO NOTHING
	`

	_, err := r.DB.Exec(ctx, query,
		p.ID, p.NamaLengkap, p.TanggalLahir, p.Gender, p.Email,
		p.Telepon, p.AlamatLengkap, p.Kota, p.Provinsi, p.KodePos,
		p.GolonganDarah, p.NamaKontakDarurat, p.TeleponKontakDarurat, p.TanggalReg,
	)

	return err
}

func (r *Repository) LogFailure(ctx context.Context, batchID string, data entity.SIMRSPasien, errMsg string) error {
	query := `
		INSERT INTO logs.migration_logs (batch_id, row_data, error_message, status, created_at)
		VALUES ($1, $2, $3, 'FAILED', $4)
	`

	rowSummary := fmt.Sprintf("[ID: %s] Name: %s | Email: %s", data.ID, data.NamaLengkap, data.Email)

	_, err := r.DB.Exec(ctx, query, batchID, rowSummary, errMsg, time.Now())
	return err
}
