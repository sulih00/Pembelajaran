alter table if exists learning_tracks
  add column if not exists description text not null default '';
