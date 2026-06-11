create extension if not exists pgcrypto;

create table if not exists parents (
  id uuid primary key default gen_random_uuid(),
  full_name varchar(120) not null,
  email varchar(160) unique not null,
  password_hash text not null,
  created_at timestamptz not null default now()
);

create table if not exists children (
  id uuid primary key default gen_random_uuid(),
  parent_id uuid not null references parents(id) on delete cascade,
  full_name varchar(120) not null,
  birth_date date not null,
  avatar_url text,
  learning_level smallint not null default 1,
  created_at timestamptz not null default now()
);

create table if not exists learning_tracks (
  id uuid primary key default gen_random_uuid(),
  slug varchar(50) unique not null,
  title varchar(120) not null,
  category varchar(50) not null,
  is_active boolean not null default true
);

create table if not exists exercises (
  id uuid primary key default gen_random_uuid(),
  track_id uuid not null references learning_tracks(id) on delete cascade,
  title varchar(120) not null,
  difficulty smallint not null default 1,
  config jsonb not null,
  created_at timestamptz not null default now()
);

create table if not exists exercise_attempts (
  id uuid primary key default gen_random_uuid(),
  child_id uuid not null references children(id) on delete cascade,
  exercise_id uuid not null references exercises(id) on delete cascade,
  score numeric(5,2),
  duration_seconds integer not null default 0,
  stars_earned integer not null default 0,
  started_at timestamptz not null default now(),
  completed_at timestamptz
);

create table if not exists media_assets (
  id uuid primary key default gen_random_uuid(),
  child_id uuid references children(id) on delete set null,
  exercise_attempt_id uuid references exercise_attempts(id) on delete set null,
  asset_type varchar(30) not null,
  storage_key text not null,
  public_url text not null,
  mime_type varchar(100) not null,
  created_at timestamptz not null default now()
);

create table if not exists achievements (
  id uuid primary key default gen_random_uuid(),
  code varchar(60) unique not null,
  title varchar(120) not null,
  description text not null,
  badge_url text
);

create table if not exists child_achievements (
  id uuid primary key default gen_random_uuid(),
  child_id uuid not null references children(id) on delete cascade,
  achievement_id uuid not null references achievements(id) on delete cascade,
  awarded_at timestamptz not null default now(),
  unique (child_id, achievement_id)
);

create table if not exists parent_sessions (
  id uuid primary key default gen_random_uuid(),
  parent_id uuid not null references parents(id) on delete cascade,
  refresh_token_hash text not null,
  expires_at timestamptz not null,
  created_at timestamptz not null default now()
);

create index if not exists idx_children_parent_id on children(parent_id);
create index if not exists idx_exercises_track_id on exercises(track_id);
create index if not exists idx_attempts_child_id on exercise_attempts(child_id);
create index if not exists idx_attempts_exercise_id on exercise_attempts(exercise_id);
create index if not exists idx_media_attempt_id on media_assets(exercise_attempt_id);
