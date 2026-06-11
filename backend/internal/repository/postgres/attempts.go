package postgres

import (
	"context"
	"time"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AttemptsRepository struct {
	db *pgxpool.Pool
}

func NewAttemptsRepository(db *pgxpool.Pool) *AttemptsRepository {
	return &AttemptsRepository{db: db}
}

func (r *AttemptsRepository) ListByChild(ctx context.Context, childID string) ([]models.ExerciseAttempt, error) {
	rows, err := r.db.Query(ctx, `
		select
			id::text,
			child_id::text,
			exercise_id::text,
			coalesce(score, 0),
			stars_earned,
			duration_seconds,
			case
				when completed_at is null then 'in_progress'
				else 'completed'
			end as status
		from exercise_attempts
		where child_id::text = $1
		order by started_at desc
	`, childID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	attempts := make([]models.ExerciseAttempt, 0)
	for rows.Next() {
		var attempt models.ExerciseAttempt
		if err := rows.Scan(
			&attempt.ID,
			&attempt.ChildID,
			&attempt.ExerciseID,
			&attempt.Score,
			&attempt.StarsEarned,
			&attempt.DurationSeconds,
			&attempt.Status,
		); err != nil {
			return nil, err
		}
		attempts = append(attempts, attempt)
	}

	return attempts, rows.Err()
}

func (r *AttemptsRepository) Create(ctx context.Context, input models.CreateAttemptInput) (models.ExerciseAttempt, error) {
	var attempt models.ExerciseAttempt
	err := r.db.QueryRow(ctx, `
		insert into exercise_attempts (child_id, exercise_id, score, duration_seconds, stars_earned, completed_at)
		values (
			$1,
			$2,
			$3,
			$4,
			$5,
			case when $6 then now() else null end
		)
		returning
			id::text,
			child_id::text,
			exercise_id::text,
			coalesce(score, 0),
			stars_earned,
			duration_seconds,
			case when completed_at is null then 'in_progress' else 'completed' end
	`,
		input.ChildID,
		input.ExerciseID,
		input.Score,
		input.DurationSeconds,
		input.StarsEarned,
		input.Completed,
	).Scan(
		&attempt.ID,
		&attempt.ChildID,
		&attempt.ExerciseID,
		&attempt.Score,
		&attempt.StarsEarned,
		&attempt.DurationSeconds,
		&attempt.Status,
	)

	return attempt, err
}

func (r *AttemptsRepository) Complete(ctx context.Context, attemptID string, input models.CompleteAttemptInput) (models.ExerciseAttempt, error) {
	var attempt models.ExerciseAttempt
	err := r.db.QueryRow(ctx, `
		update exercise_attempts
		set
			score = coalesce($2, score),
			duration_seconds = coalesce($3, duration_seconds),
			stars_earned = coalesce($4, stars_earned),
			completed_at = coalesce($5, now())
		where id::text = $1
		returning
			id::text,
			child_id::text,
			exercise_id::text,
			coalesce(score, 0),
			stars_earned,
			duration_seconds,
			case when completed_at is null then 'in_progress' else 'completed' end
	`,
		attemptID,
		input.Score,
		input.DurationSeconds,
		input.StarsEarned,
		completeTimestamp(input.CompletedAt),
	).Scan(
		&attempt.ID,
		&attempt.ChildID,
		&attempt.ExerciseID,
		&attempt.Score,
		&attempt.StarsEarned,
		&attempt.DurationSeconds,
		&attempt.Status,
	)

	return attempt, err
}

func completeTimestamp(completedAt string) *time.Time {
	if completedAt == "" {
		return nil
	}

	parsed, err := time.Parse(time.RFC3339, completedAt)
	if err != nil {
		return nil
	}

	return &parsed
}
