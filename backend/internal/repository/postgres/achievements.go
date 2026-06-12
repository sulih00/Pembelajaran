package postgres

import (
	"context"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AchievementRepository struct {
	db *pgxpool.Pool
}

func NewAchievementRepository(db *pgxpool.Pool) *AchievementRepository {
	return &AchievementRepository{db: db}
}

func (r *AchievementRepository) List(ctx context.Context) ([]models.Achievement, error) {
	rows, err := r.db.Query(ctx, `
		select id::text, code, title, description, coalesce(badge_url, '')
		from achievements
		order by title asc
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.Achievement, 0)
	for rows.Next() {
		var item models.Achievement
		if err := rows.Scan(&item.ID, &item.Code, &item.Title, &item.Description, &item.BadgeURL); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *AchievementRepository) GetByID(ctx context.Context, achievementID string) (models.Achievement, error) {
	var item models.Achievement
	err := r.db.QueryRow(ctx, `
		select id::text, code, title, description, coalesce(badge_url, '')
		from achievements
		where id::text = $1
	`, achievementID).Scan(&item.ID, &item.Code, &item.Title, &item.Description, &item.BadgeURL)
	return item, err
}

func (r *AchievementRepository) Create(ctx context.Context, input models.CreateAchievementInput) (models.Achievement, error) {
	var item models.Achievement
	err := r.db.QueryRow(ctx, `
		insert into achievements (code, title, description, badge_url)
		values ($1, $2, $3, nullif($4, ''))
		returning id::text, code, title, description, coalesce(badge_url, '')
	`, input.Code, input.Title, input.Description, input.BadgeURL).Scan(&item.ID, &item.Code, &item.Title, &item.Description, &item.BadgeURL)
	return item, err
}

func (r *AchievementRepository) Update(ctx context.Context, achievementID string, input models.UpdateAchievementInput) (models.Achievement, error) {
	var item models.Achievement
	err := r.db.QueryRow(ctx, `
		update achievements
		set
			code = coalesce(nullif($2, ''), code),
			title = coalesce(nullif($3, ''), title),
			description = coalesce($4, description),
			badge_url = coalesce($5, badge_url)
		where id::text = $1
		returning id::text, code, title, description, coalesce(badge_url, '')
	`, achievementID, nullableStringValue(input.Code), nullableStringValue(input.Title), input.Description, input.BadgeURL).Scan(&item.ID, &item.Code, &item.Title, &item.Description, &item.BadgeURL)
	return item, err
}

func (r *AchievementRepository) Delete(ctx context.Context, achievementID string) error {
	commandTag, err := r.db.Exec(ctx, `delete from achievements where id::text = $1`, achievementID)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *AchievementRepository) ListByChild(ctx context.Context, parentID string, childID string) ([]models.ChildAchievement, error) {
	rows, err := r.db.Query(ctx, `
		select
			ca.id::text,
			ca.child_id::text,
			ca.achievement_id::text,
			ca.awarded_at at time zone 'UTC',
			a.id::text,
			a.code,
			a.title,
			a.description,
			coalesce(a.badge_url, '')
		from child_achievements ca
		join achievements a on a.id = ca.achievement_id
		join children c on c.id = ca.child_id
		where ca.child_id::text = $1
		  and c.parent_id::text = $2
		order by ca.awarded_at desc
	`, childID, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.ChildAchievement, 0)
	for rows.Next() {
		var item models.ChildAchievement
		var awardedAt string
		if err := rows.Scan(
			&item.ID,
			&item.ChildID,
			&item.AchievementID,
			&awardedAt,
			&item.Achievement.ID,
			&item.Achievement.Code,
			&item.Achievement.Title,
			&item.Achievement.Description,
			&item.Achievement.BadgeURL,
		); err != nil {
			return nil, err
		}
		item.AwardedAt = awardedAt
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *AchievementRepository) GrantToChild(ctx context.Context, parentID string, childID string, achievementID string) (models.ChildAchievement, error) {
	var item models.ChildAchievement
	err := r.db.QueryRow(ctx, `
		insert into child_achievements (child_id, achievement_id)
		select c.id, a.id
		from children c
		join achievements a on a.id::text = $2
		where c.id::text = $1
		  and c.parent_id::text = $3
		on conflict (child_id, achievement_id)
		do update set awarded_at = child_achievements.awarded_at
		returning
			child_achievements.id::text,
			child_achievements.child_id::text,
			child_achievements.achievement_id::text,
			child_achievements.awarded_at at time zone 'UTC'
	`, childID, achievementID, parentID).Scan(&item.ID, &item.ChildID, &item.AchievementID, &item.AwardedAt)
	if err != nil {
		return item, err
	}
	item.Achievement, err = r.GetByID(ctx, achievementID)
	return item, err
}

func (r *AchievementRepository) RevokeFromChild(ctx context.Context, parentID string, childID string, achievementID string) error {
	commandTag, err := r.db.Exec(ctx, `
		delete from child_achievements ca
		using children c
		where ca.child_id::text = $1
		  and ca.achievement_id::text = $2
		  and c.id = ca.child_id
		  and c.parent_id::text = $3
	`, childID, achievementID, parentID)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
