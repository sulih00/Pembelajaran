# Supabase Setup

## Urutan yang disarankan

1. Jalankan schema dari `backend/db/migrations/001_init_schema.sql`
2. Jalankan seed awal dari `backend/db/seeds/001_seed_mvp.sql`
3. Copy `.env.example` menjadi `.env`, lalu isi secret asli hanya di `.env`
4. Jalankan backend dan cek `GET /api/v1/health/db`

Backend sekarang bisa membaca koneksi dari `DATABASE_URL` langsung atau menyusun DSN dari kombinasi `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, dan `DB_SSLMODE`.
Untuk Supabase app/backend, gunakan pooler port `6543`, bukan `5432`, agar pola koneksinya sesuai dengan docs Supabase untuk aplikasi.

## Kenapa seed tidak boleh berdiri sendiri

Seed tanpa schema yang cocok akan gagal diam-diam atau menghasilkan data setengah jadi. Karena itu file seed di repo ini diasumsikan berjalan setelah migration dasar selesai.

## Cara pakai di Supabase SQL Editor

- Buka project Supabase
- Masuk ke `SQL Editor`
- Paste isi `backend/db/migrations/001_init_schema.sql`
- Jalankan
- Lalu paste isi `backend/db/seeds/001_seed_mvp.sql`
- Jalankan

## Data awal yang dibuat

- 1 parent demo: `bunda@example.com`
- password demo: `password123`
- 1 child demo: `Naya`
- 6 learning tracks utama
- 8 exercise awal
- 3 achievement
- 2 riwayat attempt awal

## Catatan keamanan

- `password_hash` di seed masih placeholder, bukan hash produksi.
- Jangan pakai akun demo ini untuk auth sungguhan sebelum flow login dan hashing selesai.
- Jangan simpan `DATABASE_URL`, `SUPABASE_SERVICE_ROLE_KEY`, atau `JWT_SECRET` di file yang di-track git.
- Jika kredensial pernah masuk commit lama, rotate secret di Supabase/Postgres dan JWT sebelum melanjutkan development.
