package postgres

import (
	"context"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CatalogRepository struct {
	db *pgxpool.Pool
}

func NewCatalogRepository(db *pgxpool.Pool) *CatalogRepository {
	return &CatalogRepository{db: db}
}

func (r *CatalogRepository) ListTracks(ctx context.Context) ([]models.LearningTrack, error) {
	rows, err := r.db.Query(ctx, `
		select
			id::text,
			slug,
			title,
			category,
			coalesce(description, ''),
			is_active
		from learning_tracks
		order by title asc
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tracks := make([]models.LearningTrack, 0)
	for rows.Next() {
		var track models.LearningTrack
		if err := rows.Scan(&track.ID, &track.Slug, &track.Title, &track.Category, &track.Description, &track.IsActive); err != nil {
			return nil, err
		}
		tracks = append(tracks, track)
	}

	return tracks, rows.Err()
}

func (r *CatalogRepository) GetTrackBySlug(ctx context.Context, slug string) (models.LearningTrack, error) {
	var track models.LearningTrack
	err := r.db.QueryRow(ctx, `
		select
			id::text,
			slug,
			title,
			category,
			coalesce(description, ''),
			is_active
		from learning_tracks
		where slug = $1
	`, slug).Scan(&track.ID, &track.Slug, &track.Title, &track.Category, &track.Description, &track.IsActive)
	return track, err
}

func (r *CatalogRepository) CreateTrack(ctx context.Context, input models.CreateTrackInput) (models.LearningTrack, error) {
	var track models.LearningTrack
	err := r.db.QueryRow(ctx, `
		insert into learning_tracks (slug, title, category, description, is_active)
		values ($1, $2, $3, $4, coalesce($5, true))
		returning id::text, slug, title, category, coalesce(description, ''), is_active
	`, input.Slug, input.Title, input.Category, input.Description, input.IsActive).Scan(
		&track.ID,
		&track.Slug,
		&track.Title,
		&track.Category,
		&track.Description,
		&track.IsActive,
	)
	return track, err
}

func (r *CatalogRepository) UpdateTrack(ctx context.Context, slug string, input models.UpdateTrackInput) (models.LearningTrack, error) {
	var track models.LearningTrack
	err := r.db.QueryRow(ctx, `
		update learning_tracks
		set
			slug = coalesce(nullif($2, ''), slug),
			title = coalesce(nullif($3, ''), title),
			category = coalesce(nullif($4, ''), category),
			description = coalesce($5, description),
			is_active = coalesce($6, is_active)
		where slug = $1
		returning id::text, slug, title, category, coalesce(description, ''), is_active
	`, slug, nullableStringValue(input.Slug), nullableStringValue(input.Title), nullableStringValue(input.Category), input.Description, input.IsActive).Scan(
		&track.ID,
		&track.Slug,
		&track.Title,
		&track.Category,
		&track.Description,
		&track.IsActive,
	)
	return track, err
}

func (r *CatalogRepository) DeleteTrack(ctx context.Context, slug string) error {
	commandTag, err := r.db.Exec(ctx, `delete from learning_tracks where slug = $1`, slug)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *CatalogRepository) ListExercisesByTrack(ctx context.Context, slug string) ([]models.Exercise, error) {
	rows, err := r.db.Query(ctx, `
		select
			e.id::text,
			lt.id::text,
			lt.slug,
			e.title,
			e.difficulty,
			coalesce(e.config->>'kind', '')
		from exercises e
		join learning_tracks lt on lt.id = e.track_id
		where lt.slug = $1
		order by e.created_at asc, e.title asc
	`, slug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	exercises := make([]models.Exercise, 0)
	for rows.Next() {
		var exercise models.Exercise
		if err := rows.Scan(&exercise.ID, &exercise.TrackID, &exercise.TrackSlug, &exercise.Title, &exercise.Difficulty, &exercise.Kind); err != nil {
			return nil, err
		}
		exercises = append(exercises, exercise)
	}

	return exercises, rows.Err()
}

func (r *CatalogRepository) GetExerciseByID(ctx context.Context, exerciseID string) (models.Exercise, error) {
	var exercise models.Exercise
	err := r.db.QueryRow(ctx, `
		select
			e.id::text,
			lt.id::text,
			lt.slug,
			e.title,
			e.difficulty,
			coalesce(e.config->>'kind', '')
		from exercises e
		join learning_tracks lt on lt.id = e.track_id
		where e.id::text = $1
	`, exerciseID).Scan(&exercise.ID, &exercise.TrackID, &exercise.TrackSlug, &exercise.Title, &exercise.Difficulty, &exercise.Kind)
	return exercise, err
}

func (r *CatalogRepository) CreateExercise(ctx context.Context, input models.CreateExerciseInput) (models.Exercise, error) {
	var exercise models.Exercise
	err := r.db.QueryRow(ctx, `
		insert into exercises (track_id, title, difficulty, config)
		select
			lt.id,
			$3,
			$4,
			jsonb_build_object('kind', $5)
		from learning_tracks lt
		where lt.id::text = nullif($1, '')
		   or lt.slug = nullif($2, '')
		limit 1
		returning
			exercises.id::text,
			exercises.track_id::text,
			(select slug from learning_tracks where id = exercises.track_id),
			exercises.title,
			exercises.difficulty,
			coalesce(exercises.config->>'kind', '')
	`, input.TrackID, input.TrackSlug, input.Title, input.Difficulty, input.Kind).Scan(
		&exercise.ID,
		&exercise.TrackID,
		&exercise.TrackSlug,
		&exercise.Title,
		&exercise.Difficulty,
		&exercise.Kind,
	)
	return exercise, err
}

func (r *CatalogRepository) UpdateExercise(ctx context.Context, exerciseID string, input models.UpdateExerciseInput) (models.Exercise, error) {
	var exercise models.Exercise
	err := r.db.QueryRow(ctx, `
		update exercises e
		set
			track_id = coalesce(
				(select lt.id from learning_tracks lt where lt.id::text = nullif($2, '') or lt.slug = nullif($3, '') limit 1),
				e.track_id
			),
			title = coalesce(nullif($4, ''), e.title),
			difficulty = coalesce($5, e.difficulty),
			config = case
				when nullif($6, '') is null then e.config
				else jsonb_set(coalesce(e.config, '{}'::jsonb), '{kind}', to_jsonb($6::text), true)
			end
		where e.id::text = $1
		returning
			e.id::text,
			e.track_id::text,
			(select slug from learning_tracks where id = e.track_id),
			e.title,
			e.difficulty,
			coalesce(e.config->>'kind', '')
	`, exerciseID, nullableStringValue(input.TrackID), nullableStringValue(input.TrackSlug), nullableStringValue(input.Title), input.Difficulty, nullableStringValue(input.Kind)).Scan(
		&exercise.ID,
		&exercise.TrackID,
		&exercise.TrackSlug,
		&exercise.Title,
		&exercise.Difficulty,
		&exercise.Kind,
	)
	return exercise, err
}

func (r *CatalogRepository) DeleteExercise(ctx context.Context, exerciseID string) error {
	commandTag, err := r.db.Exec(ctx, `delete from exercises where id::text = $1`, exerciseID)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
