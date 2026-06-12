insert into parents (full_name, email, password_hash)
values ('Bunda Naya', 'bunda@example.com', '$2a$10$qKQapofxc96IzLbM4REZ/OEDzaUxRcKDRMdBhkP5xF876a/laVZJG')
on conflict (email) do nothing;

insert into children (parent_id, full_name, birth_date, avatar_url, learning_level)
select p.id, 'Naya', date '2021-03-17', '/avatars/naya.png', 2
from parents p
where p.email = 'bunda@example.com'
and not exists (
  select 1 from children c
  where c.parent_id = p.id and c.full_name = 'Naya'
);

insert into learning_tracks (slug, title, category, is_active)
values
  ('mewarnai', 'Mewarnai Interaktif', 'art', true),
  ('menulis', 'Belajar Menulis', 'writing', true),
  ('berhitung', 'Belajar Berhitung', 'math', true),
  ('membaca', 'Belajar Membaca', 'literacy', true),
  ('tebak-gambar', 'Tebak Gambar', 'quiz', true),
  ('puzzle', 'Puzzle Edukasi', 'puzzle', true)
on conflict (slug) do update set
  title = excluded.title,
  category = excluded.category,
  is_active = excluded.is_active;

insert into exercises (track_id, title, difficulty, config)
select lt.id, seed.title, seed.difficulty, seed.config::jsonb
from learning_tracks lt
join (
  values
    ('mewarnai', 'Warnai Singa', 1, '{"kind":"coloring","template":"lion"}'),
    ('mewarnai', 'Warnai Buah', 1, '{"kind":"coloring","template":"fruit"}'),
    ('menulis', 'Trace Huruf A', 1, '{"kind":"tracing","glyph":"A"}'),
    ('menulis', 'Trace Angka 1', 1, '{"kind":"tracing","glyph":"1"}'),
    ('berhitung', 'Hitung Apel', 1, '{"kind":"counting","target":5}'),
    ('membaca', 'Baca Suku Kata BA', 1, '{"kind":"reading","syllable":"ba"}'),
    ('tebak-gambar', 'Tebak Hewan', 1, '{"kind":"quiz","topic":"animal"}'),
    ('puzzle', 'Puzzle Huruf', 1, '{"kind":"puzzle","topic":"letters"}')
) as seed(slug, title, difficulty, config)
  on lt.slug = seed.slug
where not exists (
  select 1 from exercises e
  where e.track_id = lt.id and e.title = seed.title
);

insert into achievements (code, title, description, badge_url)
values
  ('FIRST_COLORING', 'Seniman Kecil', 'Menyelesaikan gambar mewarnai pertama.', '/badges/first-coloring.png'),
  ('TRACE_STARTER', 'Jari Lincah', 'Berhasil menyelesaikan tracing huruf pertama.', '/badges/trace-starter.png'),
  ('COUNTING_BUDDY', 'Sahabat Angka', 'Menuntaskan latihan berhitung pertama.', '/badges/counting-buddy.png')
on conflict (code) do update set
  title = excluded.title,
  description = excluded.description,
  badge_url = excluded.badge_url;

insert into exercise_attempts (child_id, exercise_id, score, duration_seconds, stars_earned, completed_at)
select c.id, e.id, seed.score, seed.duration_seconds, seed.stars_earned, now()
from children c
join parents p on p.id = c.parent_id
join (
  values
    ('Trace Huruf A', 88, 180, 3),
    ('Hitung Apel', 92, 150, 4)
) as seed(title, score, duration_seconds, stars_earned)
  on true
join exercises e on e.title = seed.title
where p.email = 'bunda@example.com'
and c.full_name = 'Naya'
and not exists (
  select 1 from exercise_attempts ea
  where ea.child_id = c.id and ea.exercise_id = e.id
);

insert into child_achievements (child_id, achievement_id)
select c.id, a.id
from children c
join parents p on p.id = c.parent_id
join achievements a on a.code in ('FIRST_COLORING', 'TRACE_STARTER')
where p.email = 'bunda@example.com'
and c.full_name = 'Naya'
on conflict (child_id, achievement_id) do nothing;
