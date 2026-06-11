package service

import (
	"context"

	"github.com/example/playlab-paud/backend/internal/models"
)

type AttemptsRepository interface {
	ListByChild(ctx context.Context, childID string) ([]models.ExerciseAttempt, error)
	Create(ctx context.Context, input models.CreateAttemptInput) (models.ExerciseAttempt, error)
	Complete(ctx context.Context, attemptID string, input models.CompleteAttemptInput) (models.ExerciseAttempt, error)
}

type AttemptService struct {
	repo AttemptsRepository
}

func NewAttemptService(repo AttemptsRepository) *AttemptService {
	return &AttemptService{repo: repo}
}

func (s *AttemptService) Attempts(ctx context.Context, childID string) ([]models.ExerciseAttempt, error) {
	if s.repo == nil {
		return s.fallbackAttempts(childID), nil
	}

	attempts, err := s.repo.ListByChild(ctx, childID)
	if shouldUseFallback(err) {
		return s.fallbackAttempts(childID), nil
	}

	return attempts, err
}

func (s *AttemptService) Create(ctx context.Context, input models.CreateAttemptInput) (models.ExerciseAttempt, error) {
	if s.repo == nil {
		return models.ExerciseAttempt{
			ID:              "attempt-new",
			ChildID:         input.ChildID,
			ExerciseID:      input.ExerciseID,
			Score:           input.Score,
			StarsEarned:     input.StarsEarned,
			DurationSeconds: input.DurationSeconds,
			Status:          statusFromCompleted(input.Completed),
		}, nil
	}

	attempt, err := s.repo.Create(ctx, input)
	if shouldUseFallback(err) {
		return models.ExerciseAttempt{
			ID:              "attempt-new",
			ChildID:         input.ChildID,
			ExerciseID:      input.ExerciseID,
			Score:           input.Score,
			StarsEarned:     input.StarsEarned,
			DurationSeconds: input.DurationSeconds,
			Status:          statusFromCompleted(input.Completed),
		}, nil
	}

	return attempt, err
}

func (s *AttemptService) Complete(ctx context.Context, attemptID string, input models.CompleteAttemptInput) (models.ExerciseAttempt, error) {
	if s.repo == nil {
		return models.ExerciseAttempt{
			ID:              attemptID,
			ChildID:         "child-1",
			ExerciseID:      "ex-trace-a",
			Score:           valueOrZero(input.Score),
			StarsEarned:     valueOrIntZero(input.StarsEarned),
			DurationSeconds: valueOrIntZero(input.DurationSeconds),
			Status:          "completed",
		}, nil
	}

	attempt, err := s.repo.Complete(ctx, attemptID, input)
	if shouldUseFallback(err) {
		return models.ExerciseAttempt{
			ID:              attemptID,
			ChildID:         "child-1",
			ExerciseID:      "ex-trace-a",
			Score:           valueOrZero(input.Score),
			StarsEarned:     valueOrIntZero(input.StarsEarned),
			DurationSeconds: valueOrIntZero(input.DurationSeconds),
			Status:          "completed",
		}, nil
	}

	return attempt, err
}

func (s *AttemptService) LatestMedia() []models.MediaAsset {
	return []models.MediaAsset{
		{
			ID:        "media-1",
			AssetType: "coloring-result",
			PublicURL: "https://cdn.example.com/playlab/coloring/result-1.png",
			MimeType:  "image/png",
		},
		{
			ID:        "media-2",
			AssetType: "tracing-result",
			PublicURL: "https://cdn.example.com/playlab/tracing/result-2.png",
			MimeType:  "image/png",
		},
	}
}

func (s *AttemptService) fallbackAttempts(childID string) []models.ExerciseAttempt {
	return []models.ExerciseAttempt{
		{
			ID:              "attempt-1",
			ChildID:         childID,
			ExerciseID:      "ex-trace-a",
			Score:           88,
			StarsEarned:     3,
			DurationSeconds: 180,
			Status:          "completed",
		},
		{
			ID:              "attempt-2",
			ChildID:         childID,
			ExerciseID:      "ex-count-apples",
			Score:           92,
			StarsEarned:     4,
			DurationSeconds: 150,
			Status:          "completed",
		},
	}
}

func statusFromCompleted(completed bool) string {
	if completed {
		return "completed"
	}

	return "in_progress"
}

func valueOrZero(value *float64) float64 {
	if value == nil {
		return 0
	}

	return *value
}

func valueOrIntZero(value *int) int {
	if value == nil {
		return 0
	}

	return *value
}
