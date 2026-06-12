package postgres

import (
	"context"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DashboardRepository struct {
	db *pgxpool.Pool
}

func NewDashboardRepository(db *pgxpool.Pool) *DashboardRepository {
	return &DashboardRepository{db: db}
}

func (r *DashboardRepository) SummaryByChild(ctx context.Context, parentID string, childID string) (models.DashboardSummary, error) {
	var summary models.DashboardSummary
	err := r.db.QueryRow(ctx, `
		select
			c.id::text,
			coalesce(sum(case when ea.completed_at::date = current_date then ea.stars_earned else 0 end), 0) as stars_today,
			coalesce(sum(case when ea.completed_at::date = current_date then ea.duration_seconds else 0 end), 0) / 60 as duration_minutes,
			coalesce(count(*) filter (where ea.completed_at is not null), 0) as completed_lessons,
			c.learning_level
		from children c
		left join exercise_attempts ea on ea.child_id = c.id
		where c.id::text = $1
		  and c.parent_id::text = $2
		group by c.id, c.learning_level
	`, childID, parentID).Scan(
		&summary.ChildID,
		&summary.StarsToday,
		&summary.DurationMinutes,
		&summary.CompletedLessons,
		&summary.CurrentLevel,
	)

	return summary, err
}
