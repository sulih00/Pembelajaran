# Localhost Setup

Kalau kamu ingin mulai dari localhost dulu, jangan tunggu Supabase. Repo ini sekarang punya jalur Postgres lokal via `docker compose`.

## 1. Jalankan database lokal

Dari root project:

```bash
docker compose up -d postgres
```

Database lokal yang dipakai:

- host: `127.0.0.1`
- port: `5432`
- user: `playlab`
- password: `playlab`
- database: `playlab_paud`

## 2. Siapkan `.env`

Copy `.env.example` menjadi `.env`.

Nilai default localhost yang sudah cocok:

```env
DATABASE_URL=postgres://playlab:playlab@127.0.0.1:5432/playlab_paud?sslmode=disable
AUTO_MIGRATE=true
SEED_DATABASE=true
JWT_SECRET=change-this-for-local-dev
FRONTEND_URL=http://localhost:3000
```

## 3. Jalankan backend

Masuk ke folder backend:

```bash
go run ./cmd/server
```

Saat backend start:

- koneksi ke Postgres akan dicoba
- migration dari `backend/db/migrations/001_init_schema.sql` akan dijalankan
- seed dari `backend/db/seeds/001_seed_mvp.sql` akan dijalankan

Kalau sukses, tabel akan dibuat otomatis.

## 4. Cek health database

```bash
curl http://localhost:8080/api/v1/health/db
```

Response sehat akan berisi:

```json
{
  "status": "ok",
  "database": "up"
}
```

## 5. Login demo lokal

Setelah seed jalan, akun demo yang bisa dipakai:

- email: `bunda@example.com`
- password: `password123`

## Kalau tabel tetap belum muncul

Hal yang paling sering salah:

1. Container Postgres belum benar-benar `healthy`.
2. `.env` masih mengarah ke Supabase atau database lain.
3. `AUTO_MIGRATE=false`.
4. Backend jalan, tapi log menunjukkan `database disabled`, artinya koneksi gagal lalu backend jatuh ke fallback lokal tanpa DB.

Kalau itu terjadi, cek:

```bash
docker compose ps
docker compose logs postgres
```
