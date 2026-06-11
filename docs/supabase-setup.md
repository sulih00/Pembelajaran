# Supabase Setup

## Urutan yang disarankan

1. Jalankan schema dari `backend/db/migrations/001_init_schema.sql`
2. Jalankan seed awal dari `backend/db/seeds/001_seed_mvp.sql`
3. Isi `DATABASE_URL` di `.env`
4. Jalankan backend dan cek `GET /api/v1/health/db`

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
- 1 child demo: `Naya`
- 6 learning tracks utama
- 8 exercise awal
- 3 achievement
- 2 riwayat attempt awal

## Catatan keamanan

- `password_hash` di seed masih placeholder, bukan hash produksi.
- Jangan pakai akun demo ini untuk auth sungguhan sebelum flow login dan hashing selesai.
