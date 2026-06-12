package postgres

import (
	"context"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MediaRepository struct {
	db *pgxpool.Pool
}

func NewMediaRepository(db *pgxpool.Pool) *MediaRepository {
	return &MediaRepository{db: db}
}

func (r *MediaRepository) CreateForParent(ctx context.Context, parentID string, input models.CreateMediaAssetInput) (models.MediaAsset, error) {
	var asset models.MediaAsset
	err := r.db.QueryRow(ctx, `
		insert into media_assets (child_id, exercise_attempt_id, asset_type, storage_key, public_url, mime_type)
		select
			c.id,
			nullif($2, '')::uuid,
			$3,
			$4,
			$5,
			$6
		from children c
		where c.id::text = $1
		  and c.parent_id::text = $7
		  and (
			nullif($2, '') is null
			or exists (
				select 1
				from exercise_attempts ea
				where ea.id = nullif($2, '')::uuid
				  and ea.child_id = c.id
			)
		  )
		returning
			id::text,
			asset_type,
			public_url,
			mime_type,
			storage_key,
			coalesce(child_id::text, ''),
			coalesce(exercise_attempt_id::text, '')
	`, input.ChildID, input.ExerciseAttemptID, input.AssetType, input.StorageKey, input.PublicURL, input.MimeType, parentID).Scan(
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

func (r *MediaRepository) ListByChild(ctx context.Context, parentID string, childID string) ([]models.MediaAsset, error) {
	rows, err := r.db.Query(ctx, `
		select
			ma.id::text,
			ma.asset_type,
			ma.public_url,
			ma.mime_type,
			ma.storage_key,
			coalesce(ma.child_id::text, ''),
			coalesce(ma.exercise_attempt_id::text, '')
		from media_assets ma
		join children c on c.id = ma.child_id
		where ma.child_id::text = $1
		  and c.parent_id::text = $2
		order by ma.created_at desc
	`, childID, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	assets := make([]models.MediaAsset, 0)
	for rows.Next() {
		var asset models.MediaAsset
		if err := rows.Scan(&asset.ID, &asset.AssetType, &asset.PublicURL, &asset.MimeType, &asset.StorageKey, &asset.ChildID, &asset.ExerciseAttemptID); err != nil {
			return nil, err
		}
		assets = append(assets, asset)
	}

	return assets, rows.Err()
}

func (r *MediaRepository) GetByIDForParent(ctx context.Context, parentID string, mediaID string) (models.MediaAsset, error) {
	var asset models.MediaAsset
	err := r.db.QueryRow(ctx, `
		select
			ma.id::text,
			ma.asset_type,
			ma.public_url,
			ma.mime_type,
			ma.storage_key,
			coalesce(ma.child_id::text, ''),
			coalesce(ma.exercise_attempt_id::text, '')
		from media_assets ma
		join children c on c.id = ma.child_id
		where ma.id::text = $1
		  and c.parent_id::text = $2
	`, mediaID, parentID).Scan(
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

func (r *MediaRepository) UpdateForParent(ctx context.Context, parentID string, mediaID string, input models.UpdateMediaAssetInput) (models.MediaAsset, error) {
	var asset models.MediaAsset
	err := r.db.QueryRow(ctx, `
		update media_assets ma
		set
			child_id = coalesce(
				(
					select c.id
					from children c
					where c.id::text = nullif($2, '')
					  and c.parent_id::text = $8
					limit 1
				),
				ma.child_id
			),
			exercise_attempt_id = coalesce(nullif($3, '')::uuid, ma.exercise_attempt_id),
			asset_type = coalesce(nullif($4, ''), ma.asset_type),
			storage_key = coalesce(nullif($5, ''), ma.storage_key),
			public_url = coalesce(nullif($6, ''), ma.public_url),
			mime_type = coalesce(nullif($7, ''), ma.mime_type)
		from children c
		where ma.id::text = $1
		  and c.id = ma.child_id
		  and c.parent_id::text = $8
		returning
			ma.id::text,
			ma.asset_type,
			ma.public_url,
			ma.mime_type,
			ma.storage_key,
			coalesce(ma.child_id::text, ''),
			coalesce(ma.exercise_attempt_id::text, '')
	`, mediaID, nullableStringValue(input.ChildID), nullableStringValue(input.ExerciseAttemptID), nullableStringValue(input.AssetType), nullableStringValue(input.StorageKey), nullableStringValue(input.PublicURL), nullableStringValue(input.MimeType), parentID).Scan(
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

func (r *MediaRepository) DeleteForParent(ctx context.Context, parentID string, mediaID string) error {
	commandTag, err := r.db.Exec(ctx, `
		delete from media_assets ma
		using children c
		where ma.id::text = $1
		  and c.id = ma.child_id
		  and c.parent_id::text = $2
	`, mediaID, parentID)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
