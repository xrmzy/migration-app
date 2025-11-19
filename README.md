# EMR to SIMRS Migration CLI Tool (GoLang)

Aplikasi ini adalah tool migrasi data high-performance berbasis Command Line Interface (CLI).  
Dibuat menggunakan Golang dan pgx untuk memindahkan 2 juta record pasien dari schema EMR (`emr.pasien`) ke schema SIMRS (`simrs.pasien`) di PostgreSQL secara paralel dan aman.

## Konsep Inti & Fitur Utama

### Worker Pool
- Menggunakan banyak thread (Goroutine) yang bekerja secara paralel.
- Konfigurasi default: `WORKER_COUNT=50`.
- Meningkatkan kecepatan pemrosesan dan mengurangi latensi I/O CPU.

### Bulk Insert
- Menggunakan PostgreSQL `COPY FROM` (`pgx.CopyFrom`).
- Memasukkan data 1000 baris sekaligus.
- Hingga 100x lebih cepat daripada INSERT satu per satu.

### Safety Lock (CLI)
- Migrasi tidak berjalan otomatis.
- Membutuhkan command `migrate` dari user.
- Mencegah migrasi yang tidak disengaja saat aplikasi restart.

### Audit Trail
- Jika ada row gagal, detail penyebab disimpan di tabel `logs.migration_logs`.
- Semua data gagal tercatat (100% tracked).

### Fallback Logic
- Jika bulk insert gagal, worker otomatis beralih ke insert single (satuan).
- Memastikan proses tetap berjalan: 1 row gagal tidak menghentikan 999 row lainnya.

---

## Struktur Folder & Modul

Struktur folder adalah Single Responsibility Principle (SRP).
```
migration-data/
├── cmd/
│   └── app/
│       └── main.go       # Orchestrator: Pintu masuk utama & pemicu WorkerPool
├── config/
│   └── config.go         # Konfigurasi: Load .env dengan strictness check
├── internal/
│   ├── entity/           # Data Model: Struct EMRPasien & SIMRSPasien
│   ├── infrastructure/   # Fondasi: Setup Logger, DB Pool, dan globals
│   ├── repository/       # Data Access: Logic SQL, Bulk Insert, Audit Log DB
│   └── worker/           # Logic: WorkerPool, Transformer, Fallback Logic
├── pkg/
│   ├── database/         # Utilitas DB: Connect, init.sql execution
│   └── xlogger/          # Utilitas Logger: Konfigurasi Zerolog
└── .env                  # Environment Variable
```

---

## Panduan Penggunaan (Getting Started)

### 1. Prerequisites

- Go v1.25 atau terbaru
- Docker & Docker Compose (untuk PostgreSQL)

---

### 2. Setup Database Awal

Aplikasi akan membuat schema dan mengisi 2 juta record source secara otomatis  
(hanya jika tabel belum ada).  
Proses ini memakan waktu 2–15 menit tergantung dari CPU yang digunakan.

Jalankan:

```bash
go run cmd/app/main.go
```

Setelah setup selesai, aplikasi akan menampilkan prompt.

---

### 3. Menjalankan Migrasi

Migrasi hanya berjalan setelah user menjalankan perintah berikut:

```bash
migrate
```

---

## Real-time Monitoring (CLI)

CLI menampilkan beberapa jenis output:

### Progress Bar
- Menampilkan kemajuan real-time
- Menampilkan kecepatan (RPS — Rows Per Second)

### Log Success / Debug
- Menampilkan ringkasan batch yang berhasil

### Log Error (Audit)
- Menampilkan detail row yang gagal
- Termasuk ID pasien dan penyebab error

---

## Konfigurasi Kunci (.env)

File `.env` digunakan untuk pengaturan performa dan koneksi database.

```
DB_DSN=postgres://username:password@localhost:5432/database
WORKER_COUNT=50
BATCH_SIZE=1000
IS_DEVELOPMENT=true
```

Penjelasan:
- `WORKER_COUNT`: jumlah Goroutine
- `BATCH_SIZE`: jumlah baris per operasi bulk insert
- `IS_DEVELOPMENT`: jika value true mengaktifkan log debug dan output berwarna diterminal, jika false beralih ke folder logs dimana logs nya berbentuk json

