package repository

import (
	"context"
	"fmt"
	"migration-data/internal/entity"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetTotalPatientCount(ctx context.Context) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM emr.pasien`

	err := r.DB.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed counting total data: %w", err)
	}
	return count, nil
}

func (r *Repository) GetSourceDataBatch(ctx context.Context, lastID int, limit int) ([]entity.EMRPasien, error) {

	query := `
		SELECT 
			id_pasien, nama_depan, nama_belakang, tanggal_lahir, jenis_kelamin,
			email, no_telepon, alamat, kota, provinsi, kode_pos,
			golongan_darah, kontak_darurat, no_kontak_darurat, tanggal_registrasi
		FROM emr.pasien 
		WHERE id_pasien > $1 
		ORDER BY id_pasien ASC 
		LIMIT $2
	`

	rows, err := r.DB.Query(ctx, query, lastID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed query source batch: %w", err)
	}
	defer rows.Close()

	results, err := pgx.CollectRows(rows, pgx.RowToStructByName[entity.EMRPasien])
	if err != nil {
		return nil, fmt.Errorf("failed mapping row to struct: %w", err)
	}

	return results, nil
}
