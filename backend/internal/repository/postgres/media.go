package postgres

import (
	"context"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MediaRepository struct {
	db *pgxpool.Pool
}

func NewMediaRepository(db *pgxpool.Pool) *MediaRepository {
	return &MediaRepository{db: db}
}

func (r *MediaRepository) Create(ctx context.Context, input models.CreateMediaAssetInput) (models.MediaAsset, error) {
	var asset models.MediaAsset
	err := r.db.QueryRow(ctx, `
		insert into media_assets (child_id, exercise_attempt_id, asset_type, storage_key, public_url, mime_type)
		values (
			nullif($1, '')::uuid,
			nullif($2, '')::uuid,
			$3,
			$4,
			$5,
			$6
		)
		returning
			id::text,
			asset_type,
			public_url,
			mime_type,
			storage_key,
			coalesce(child_id::text, ''),
			coalesce(exercise_attempt_id::text, '')
	`,
		input.ChildID,
		input.ExerciseAttemptID,
		input.AssetType,
		input.StorageKey,
		input.PublicURL,
		input.MimeType,
	).Scan(
		&asset.ID,
		&asset.AssetType,
		&asset.PublicURL,
		&asset.MimeType,
		&asset.StorageKey,
		&asset.ChildID,
		&asset.ExerciseAttemptID,
	)

	return asset, err
}

func (r *MediaRepository) ListByChild(ctx context.Context, childID string) ([]models.MediaAsset, error) {
	rows, err := r.db.Query(ctx, `
		select
			id::text,
			asset_type,
			public_url,
			mime_type,
			storage_key,
			coalesce(child_id::text, ''),
			coalesce(exercise_attempt_id::text, '')
		from media_assets
		where child_id::text = $1
		order by created_at desc
	`, childID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	assets := make([]models.MediaAsset, 0)
	for rows.Next() {
		var asset models.MediaAsset
		if err := rows.Scan(
			&asset.ID,
			&asset.AssetType,
			&asset.PublicURL,
			&asset.MimeType,
			&asset.StorageKey,
			&asset.ChildID,
			&asset.ExerciseAttemptID,
		); err != nil {
			return nil, err
		}
		assets = append(assets, asset)
	}

	return assets, rows.Err()
}
