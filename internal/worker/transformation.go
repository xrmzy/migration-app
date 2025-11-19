package worker

import (
	"fmt"
	"migration-data/internal/entity"

	"github.com/google/uuid"
)

// transform data from EMR pasien to SIMRS pasien
func Transform(src entity.EMRPasien) entity.SIMRSPasien {
	newID := uuid.New().String()

	namaLengkap := fmt.Sprintf("%s %s", src.NamaDepan, src.NamaBelakang)

	// 3. Mapping Field
	return entity.SIMRSPasien{
		ID:                   newID,
		NamaLengkap:          namaLengkap,
		TanggalLahir:         src.TanggalLahir,
		Gender:               src.JenisKelamin,
		Email:                src.Email,
		Telepon:              src.NoTelepon,
		AlamatLengkap:        src.Alamat,
		Kota:                 src.Kota,
		Provinsi:             src.Provinsi,
		KodePos:              src.KodePos,
		GolonganDarah:        src.GolonganDarah,
		NamaKontakDarurat:    src.KontakDarurat,
		TeleponKontakDarurat: src.NoKontakDarurat,
		TanggalReg:           src.TanggalReg,
	}
}
