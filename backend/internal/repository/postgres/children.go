package postgres

import (
	"context"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ChildrenRepository struct {
	db *pgxpool.Pool
}

func NewChildrenRepository(db *pgxpool.Pool) *ChildrenRepository {
	return &ChildrenRepository{db: db}
}

func (r *ChildrenRepository) ListByParent(ctx context.Context, parentID string) ([]models.Child, error) {
	rows, err := r.db.Query(ctx, `
		select
			id::text,
			parent_id::text,
			full_name,
			birth_date::text,
			coalesce(avatar_url, ''),
			learning_level
		from children
		where parent_id::text = $1
		order by created_at desc
	`, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	children := make([]models.Child, 0)
	for rows.Next() {
		var child models.Child
		if err := rows.Scan(
			&child.ID,
			&child.ParentID,
			&child.FullName,
			&child.BirthDate,
			&child.AvatarURL,
			&child.LearningLevel,
		); err != nil {
			return nil, err
		}
		children = append(children, child)
	}

	return children, rows.Err()
}

func (r *ChildrenRepository) GetByIDForParent(ctx context.Context, parentID string, childID string) (models.Child, error) {
	var child models.Child
	err := r.db.QueryRow(ctx, `
		select
			id::text,
			parent_id::text,
			full_name,
			birth_date::text,
			coalesce(avatar_url, ''),
			learning_level
		from children
		where id::text = $1
		  and parent_id::text = $2
	`, childID, parentID).Scan(
		&child.ID,
		&child.ParentID,
		&child.FullName,
		&child.BirthDate,
		&child.AvatarURL,
		&child.LearningLevel,
	)

	return child, err
}

func (r *ChildrenRepository) Create(ctx context.Context, input models.CreateChildInput) (models.Child, error) {
	var child models.Child
	err := r.db.QueryRow(ctx, `
		insert into children (parent_id, full_name, birth_date, avatar_url, learning_level)
		values ($1, $2, $3, nullif($4, ''), $5)
		returning
			id::text,
			parent_id::text,
			full_name,
			birth_date::text,
			coalesce(avatar_url, ''),
			learning_level
	`,
		input.ParentID,
		input.FullName,
		input.BirthDate,
		input.AvatarURL,
		input.LearningLevel,
	).Scan(
		&child.ID,
		&child.ParentID,
		&child.FullName,
		&child.BirthDate,
		&child.AvatarURL,
		&child.LearningLevel,
	)

	return child, err
}

func (r *ChildrenRepository) UpdateForParent(ctx context.Context, parentID string, childID string, input models.UpdateChildInput) (models.Child, error) {
	var child models.Child
	err := r.db.QueryRow(ctx, `
		update children
		set
			full_name = coalesce(nullif($2, ''), full_name),
			birth_date = coalesce(nullif($3, '')::date, birth_date),
			avatar_url = coalesce($4, avatar_url),
			learning_level = coalesce($5, learning_level)
		where id::text = $1
		  and parent_id::text = $6
		returning
			id::text,
			parent_id::text,
			full_name,
			birth_date::text,
			coalesce(avatar_url, ''),
			learning_level
	`,
		childID,
		input.FullName,
		input.BirthDate,
		input.AvatarURL,
		input.LearningLevel,
		parentID,
	).Scan(
		&child.ID,
		&child.ParentID,
		&child.FullName,
		&child.BirthDate,
		&child.AvatarURL,
		&child.LearningLevel,
	)

	return child, err
}

func (r *ChildrenRepository) DeleteForParent(ctx context.Context, parentID string, childID string) error {
	commandTag, err := r.db.Exec(ctx, `
		delete from children
		where id::text = $1
		  and parent_id::text = $2
	`, childID, parentID)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
