package postgres

import (
	"context"
	"time"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AttemptsRepository struct {
	db *pgxpool.Pool
}

func NewAttemptsRepository(db *pgxpool.Pool) *AttemptsRepository {
	return &AttemptsRepository{db: db}
}

func (r *AttemptsRepository) ListByChild(ctx context.Context, parentID string, childID string) ([]models.ExerciseAttempt, error) {
	rows, err := r.db.Query(ctx, `
		select
			ea.id::text,
			ea.child_id::text,
			ea.exercise_id::text,
			coalesce(ea.score, 0),
			ea.stars_earned,
			ea.duration_seconds,
			case when ea.completed_at is null then 'in_progress' else 'completed' end
		from exercise_attempts ea
		join children c on c.id = ea.child_id
		where ea.child_id::text = $1
		  and c.parent_id::text = $2
		order by ea.started_at desc
	`, childID, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	attempts := make([]models.ExerciseAttempt, 0)
	for rows.Next() {
		var attempt models.ExerciseAttempt
		if err := rows.Scan(&attempt.ID, &attempt.ChildID, &attempt.ExerciseID, &attempt.Score, &attempt.StarsEarned, &attempt.DurationSeconds, &attempt.Status); err != nil {
			return nil, err
		}
		attempts = append(attempts, attempt)
	}

	return attempts, rows.Err()
}

func (r *AttemptsRepository) GetByIDForParent(ctx context.Context, parentID string, attemptID string) (models.ExerciseAttempt, error) {
	var attempt models.ExerciseAttempt
	err := r.db.QueryRow(ctx, `
		select
			ea.id::text,
			ea.child_id::text,
			ea.exercise_id::text,
			coalesce(ea.score, 0),
			ea.stars_earned,
			ea.duration_seconds,
			case when ea.completed_at is null then 'in_progress' else 'completed' end
		from exercise_attempts ea
		join children c on c.id = ea.child_id
		where ea.id::text = $1
		  and c.parent_id::text = $2
	`, attemptID, parentID).Scan(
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

func (r *AttemptsRepository) CreateForParent(ctx context.Context, parentID string, input models.CreateAttemptInput) (models.ExerciseAttempt, error) {
	var attempt models.ExerciseAttempt
	err := r.db.QueryRow(ctx, `
		insert into exercise_attempts (child_id, exercise_id, score, duration_seconds, stars_earned, completed_at)
		select
			c.id,
			$2::uuid,
			$3,
			$4,
			$5,
			case when $6 then now() else null end
		from children c
		where c.id::text = $1
		  and c.parent_id::text = $7
		returning
			exercise_attempts.id::text,
			exercise_attempts.child_id::text,
			exercise_attempts.exercise_id::text,
			coalesce(exercise_attempts.score, 0),
			exercise_attempts.stars_earned,
			exercise_attempts.duration_seconds,
			case when exercise_attempts.completed_at is null then 'in_progress' else 'completed' end
	`, input.ChildID, input.ExerciseID, input.Score, input.DurationSeconds, input.StarsEarned, input.Completed, parentID).Scan(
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

func (r *AttemptsRepository) UpdateForParent(ctx context.Context, parentID string, attemptID string, input models.UpdateAttemptInput) (models.ExerciseAttempt, error) {
	var attempt models.ExerciseAttempt
	err := r.db.QueryRow(ctx, `
		update exercise_attempts
		set
			exercise_id = coalesce(nullif($2, '')::uuid, exercise_id),
			score = coalesce($3, score),
			duration_seconds = coalesce($4, duration_seconds),
			stars_earned = coalesce($5, stars_earned),
			completed_at = case
				when $6 = 'completed' and completed_at is null then now()
				when $6 = 'in_progress' then null
				else completed_at
			end
		from children c
		where exercise_attempts.id::text = $1
		  and c.id = exercise_attempts.child_id
		  and c.parent_id::text = $7
		returning
			exercise_attempts.id::text,
			exercise_attempts.child_id::text,
			exercise_attempts.exercise_id::text,
			coalesce(exercise_attempts.score, 0),
			exercise_attempts.stars_earned,
			exercise_attempts.duration_seconds,
			case when exercise_attempts.completed_at is null then 'in_progress' else 'completed' end
	`, attemptID, nullableStringValue(input.ExerciseID), input.Score, input.DurationSeconds, input.StarsEarned, nullableStringValue(input.Status), parentID).Scan(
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

func (r *AttemptsRepository) CompleteForParent(ctx context.Context, parentID string, attemptID string, input models.CompleteAttemptInput) (models.ExerciseAttempt, error) {
	var attempt models.ExerciseAttempt
	err := r.db.QueryRow(ctx, `
		update exercise_attempts
		set
			score = coalesce($2, score),
			duration_seconds = coalesce($3, duration_seconds),
			stars_earned = coalesce($4, stars_earned),
			completed_at = coalesce($5, now())
		from children c
		where exercise_attempts.id::text = $1
		  and c.id = exercise_attempts.child_id
		  and c.parent_id::text = $6
		returning
			exercise_attempts.id::text,
			exercise_attempts.child_id::text,
			exercise_attempts.exercise_id::text,
			coalesce(exercise_attempts.score, 0),
			exercise_attempts.stars_earned,
			exercise_attempts.duration_seconds,
			case when exercise_attempts.completed_at is null then 'in_progress' else 'completed' end
	`, attemptID, input.Score, input.DurationSeconds, input.StarsEarned, completeTimestamp(input.CompletedAt), parentID).Scan(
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

func (r *AttemptsRepository) DeleteForParent(ctx context.Context, parentID string, attemptID string) error {
	commandTag, err := r.db.Exec(ctx, `
		delete from exercise_attempts ea
		using children c
		where ea.id::text = $1
		  and c.id = ea.child_id
		  and c.parent_id::text = $2
	`, attemptID, parentID)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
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
