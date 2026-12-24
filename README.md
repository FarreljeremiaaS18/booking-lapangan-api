# Booking Lapangan REST API (Go + PostgreSQL)

REST API untuk pemesanan lapangan olahraga menggunakan Go (`net/http` + `pgx/v5`) dan PostgreSQL dengan pemisahan layer `handler`, `service`, dan `repository`.

## Fitur & Aturan Bisnis
- `GET /courts` — Melihat daftar lapangan
- `POST /bookings` — Membuat booking lapangan baru
- `GET /bookings/{id}` — Melihat detail booking berdasarkan ID
- **Aturan:** Satu lapangan pada tanggal dan jam yang sama hanya boleh dipesan satu kali (dijaga dengan transaksi + `SELECT ... FOR UPDATE` dan constraint `UNIQUE (court_id, booking_date, start_hour)`).

## Cara Menjalankan
1. Jalankan PostgreSQL dengan Docker Compose:
   
   docker compose up -d

2. Menjalankan server API

    go run ./cmd/api