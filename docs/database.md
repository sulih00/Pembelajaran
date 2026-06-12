# Struktur Database

## Catatan penting

Connection string database tidak boleh ditaruh di repository. Simpan di `.env` lokal project sebagai `DATABASE_URL`, dan gunakan `.env.example` hanya untuk placeholder.
Karena sekarang memakai Supabase, koneksi sebaiknya memakai connection pooling Supabase (`port 6543`) untuk aplikasi web/backend.

## Kritik atas perubahan database

Pindah dari Neon ke Supabase valid, tetapi jangan anggap keduanya drop-in tanpa konsekuensi.

- Jika yang dipakai hanya PostgreSQL managed, perubahan relatif kecil.
- Jika ingin memakai fitur Supabase lain seperti Auth, Storage, atau RLS, desain backend dan auth saat ini perlu ditinjau ulang.
- Nama database dan password saja belum cukup untuk setup koneksi. Kita tetap butuh `host`, `user`, `port`, dan string koneksi penuh dari dashboard Supabase.

## Tabel inti

```sql
create table parents (
  id uuid primary key default gen_random_uuid(),
  full_name varchar(120) not null,
  email varchar(160) unique not null,
  password_hash text not null,
  created_at timestamptz not null default now()
);

create table children (
  id uuid primary key default gen_random_uuid(),
  parent_id uuid not null references parents(id) on delete cascade,
  full_name varchar(120) not null,
  birth_date date not null,
  avatar_url text,
  learning_level smallint not null default 1,
  created_at timestamptz not null default now()
);

create table learning_tracks (
  id uuid primary key default gen_random_uuid(),
  slug varchar(50) unique not null,
  title varchar(120) not null,
  category varchar(50) not null,
  is_active boolean not null default true
);

create table exercises (
  id uuid primary key default gen_random_uuid(),
  track_id uuid not null references learning_tracks(id) on delete cascade,
  title varchar(120) not null,
  difficulty smallint not null default 1,
  config jsonb not null,
  created_at timestamptz not null default now()
);

create table exercise_attempts (
  id uuid primary key default gen_random_uuid(),
  child_id uuid not null references children(id) on delete cascade,
  exercise_id uuid not null references exercises(id) on delete cascade,
  score numeric(5,2),
  duration_seconds integer not null default 0,
  stars_earned integer not null default 0,
  started_at timestamptz not null default now(),
  completed_at timestamptz
);

create table media_assets (
  id uuid primary key default gen_random_uuid(),
  child_id uuid references children(id) on delete set null,
  exercise_attempt_id uuid references exercise_attempts(id) on delete set null,
  asset_type varchar(30) not null,
  storage_key text not null,
  public_url text not null,
  mime_type varchar(100) not null,
  created_at timestamptz not null default now()
);

create table achievements (
  id uuid primary key default gen_random_uuid(),
  code varchar(60) unique not null,
  title varchar(120) not null,
  description text not null,
  badge_url text
);

create table child_achievements (
  id uuid primary key default gen_random_uuid(),
  child_id uuid not null references children(id) on delete cascade,
  achievement_id uuid not null references achievements(id) on delete cascade,
  awarded_at timestamptz not null default now(),
  unique (child_id, achievement_id)
);

create table parent_sessions (
  id uuid primary key default gen_random_uuid(),
  parent_id uuid not null references parents(id) on delete cascade,
  refresh_token_hash text not null,
  expires_at timestamptz not null,
  created_at timestamptz not null default now()
);
```

## Indeks yang perlu

```sql
create index idx_children_parent_id on children(parent_id);
create index idx_exercises_track_id on exercises(track_id);
create index idx_attempts_child_id on exercise_attempts(child_id);
create index idx_attempts_exercise_id on exercise_attempts(exercise_id);
create index idx_media_attempt_id on media_assets(exercise_attempt_id);
```

## Format koneksi yang disarankan

```env
DATABASE_URL=postgresql://postgres.<project-ref>:<password>@aws-1-ap-southeast-1.pooler.supabase.com:6543/postgres?sslmode=require
```

Ganti `<project-ref>` dan `<password>` dari dashboard Supabase project kamu.
Jika kamu tidak ingin menyimpan URI penuh, backend juga menerima:

```env
DB_HOST=aws-1-ap-southeast-1.pooler.supabase.com
DB_PORT=6543
DB_USER=postgres.<project-ref>
DB_PASSWORD=<password>
DB_NAME=postgres
DB_SSLMODE=require
```

Pastikan nama database benar-benar ada. Untuk banyak project Supabase, database default-nya tetap `postgres`, jadi jangan mengganti nama DB secara asal.
