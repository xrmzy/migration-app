package entity

import (
	"time"
)

type EMRPasien struct {
	ID              int       `db:"id_pasien"`
	NamaDepan       string    `db:"nama_depan"`
	NamaBelakang    string    `db:"nama_belakang"`
	TanggalLahir    time.Time `db:"tanggal_lahir"`
	JenisKelamin    string    `db:"jenis_kelamin"`
	Email           string    `db:"email"`
	NoTelepon       string    `db:"no_telepon"`
	Alamat          string    `db:"alamat"`
	Kota            string    `db:"kota"`
	Provinsi        string    `db:"provinsi"`
	KodePos         string    `db:"kode_pos"`
	GolonganDarah   string    `db:"golongan_darah"`
	KontakDarurat   string    `db:"kontak_darurat"`
	NoKontakDarurat string    `db:"no_kontak_darurat"`
	TanggalReg      time.Time `db:"tanggal_registrasi"`
}

type SIMRSPasien struct {
	ID                   string    `db:"pasien_uuid"`
	NamaLengkap          string    `db:"nama_lengkap"`
	TanggalLahir         time.Time `db:"tanggal_lahir"`
	Gender               string    `db:"gender"`
	Email                string    `db:"email"`
	Telepon              string    `db:"telepon"`
	AlamatLengkap        string    `db:"alamat_lengkap"`
	Kota                 string    `db:"kota"`
	Provinsi             string    `db:"provinsi"`
	KodePos              string    `db:"kode_pos"`
	GolonganDarah        string    `db:"golongan_darah"`
	NamaKontakDarurat    string    `db:"nama_kontak_darurat"`
	TeleponKontakDarurat string    `db:"telepon_kontak_darurat"`
	TanggalReg           time.Time `db:"tanggal_registrasi"`
}
