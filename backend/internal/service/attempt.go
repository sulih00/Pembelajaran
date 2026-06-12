package service

import (
	"context"

	"github.com/example/playlab-paud/backend/internal/models"
)

type AttemptsRepository interface {
	ListByChild(ctx context.Context, parentID string, childID string) ([]models.ExerciseAttempt, error)
	GetByIDForParent(ctx context.Context, parentID string, attemptID string) (models.ExerciseAttempt, error)
	CreateForParent(ctx context.Context, parentID string, input models.CreateAttemptInput) (models.ExerciseAttempt, error)
	UpdateForParent(ctx context.Context, parentID string, attemptID string, input models.UpdateAttemptInput) (models.ExerciseAttempt, error)
	CompleteForParent(ctx context.Context, parentID string, attemptID string, input models.CompleteAttemptInput) (models.ExerciseAttempt, error)
	DeleteForParent(ctx context.Context, parentID string, attemptID string) error
}

type AttemptService struct {
	repo       AttemptsRepository
	localStore *LocalStore
}

func NewAttemptService(repo AttemptsRepository, localStore *LocalStore) *AttemptService {
	return &AttemptService{repo: repo, localStore: localStore}
}

func (s *AttemptService) Attempts(ctx context.Context, parentID string, childID string) ([]models.ExerciseAttempt, error) {
	if s.repo == nil {
		return s.fallbackAttempts(parentID, childID), nil
	}

	attempts, err := s.repo.ListByChild(ctx, parentID, childID)
	if shouldUseFallback(err) {
		return s.fallbackAttempts(parentID, childID), nil
	}

	return attempts, err
}

func (s *AttemptService) Create(ctx context.Context, parentID string, input models.CreateAttemptInput) (models.ExerciseAttempt, error) {
	if s.repo == nil {
		return s.createFallbackAttempt(parentID, input)
	}

	attempt, err := s.repo.CreateForParent(ctx, parentID, input)
	if shouldUseFallback(err) {
		return s.createFallbackAttempt(parentID, input)
	}

	return attempt, err
}

func (s *AttemptService) AttemptByID(ctx context.Context, parentID string, attemptID string) (models.ExerciseAttempt, error) {
	if s.repo == nil {
		return s.findFallbackAttempt(parentID, attemptID)
	}

	attempt, err := s.repo.GetByIDForParent(ctx, parentID, attemptID)
	if shouldUseFallback(err) {
		return s.findFallbackAttempt(parentID, attemptID)
	}

	return attempt, err
}

func (s *AttemptService) Update(ctx context.Context, parentID string, attemptID string, input models.UpdateAttemptInput) (models.ExerciseAttempt, error) {
	if s.repo == nil {
		return s.updateFallbackAttempt(parentID, attemptID, input)
	}

	attempt, err := s.repo.UpdateForParent(ctx, parentID, attemptID, input)
	if shouldUseFallback(err) {
		return s.updateFallbackAttempt(parentID, attemptID, input)
	}

	return attempt, err
}

func (s *AttemptService) Complete(ctx context.Context, parentID string, attemptID string, input models.CompleteAttemptInput) (models.ExerciseAttempt, error) {
	if s.repo == nil {
		return s.completeFallbackAttempt(parentID, attemptID, input)
	}

	attempt, err := s.repo.CompleteForParent(ctx, parentID, attemptID, input)
	if shouldUseFallback(err) {
		return s.completeFallbackAttempt(parentID, attemptID, input)
	}

	return attempt, err
}

func (s *AttemptService) Delete(ctx context.Context, parentID string, attemptID string) error {
	if s.repo == nil {
		if s.deleteFallbackAttempt(parentID, attemptID) {
			return nil
		}
		return ErrInvalidAccessToken
	}

	err := s.repo.DeleteForParent(ctx, parentID, attemptID)
	if shouldUseFallback(err) {
		if s.deleteFallbackAttempt(parentID, attemptID) {
			return nil
		}
		return ErrInvalidAccessToken
	}

	return err
}

func (s *AttemptService) LatestMedia() []models.MediaAsset {
	return s.localStore.MediaByChild("")
}

func (s *AttemptService) fallbackAttempts(parentID string, childID string) []models.ExerciseAttempt {
	if child, ok := s.localStore.FindChild(childID); !ok || child.ParentID != parentID {
		return []models.ExerciseAttempt{}
	}

	return s.localStore.AttemptsByChild(childID)
}

func (s *AttemptService) createFallbackAttempt(parentID string, input models.CreateAttemptInput) (models.ExerciseAttempt, error) {
	child, ok := s.localStore.FindChild(input.ChildID)
	if !ok || child.ParentID != parentID {
		return models.ExerciseAttempt{}, ErrInvalidAccessToken
	}

	return s.localStore.CreateAttempt(input), nil
}

func (s *AttemptService) findFallbackAttempt(parentID string, attemptID string) (models.ExerciseAttempt, error) {
	attempt, ok := s.localStore.FindAttempt(attemptID)
	if !ok {
		return models.ExerciseAttempt{}, ErrInvalidAccessToken
	}

	child, ok := s.localStore.FindChild(attempt.ChildID)
	if !ok || child.ParentID != parentID {
		return models.ExerciseAttempt{}, ErrInvalidAccessToken
	}

	return attempt, nil
}

func (s *AttemptService) updateFallbackAttempt(parentID string, attemptID string, input models.UpdateAttemptInput) (models.ExerciseAttempt, error) {
	if _, err := s.findFallbackAttempt(parentID, attemptID); err != nil {
		return models.ExerciseAttempt{}, err
	}

	attempt, ok := s.localStore.UpdateAttempt(attemptID, input)
	if !ok {
		return models.ExerciseAttempt{}, ErrInvalidAccessToken
	}

	return attempt, nil
}

func (s *AttemptService) completeFallbackAttempt(parentID string, attemptID string, input models.CompleteAttemptInput) (models.ExerciseAttempt, error) {
	if _, err := s.findFallbackAttempt(parentID, attemptID); err != nil {
		return models.ExerciseAttempt{}, err
	}

	return s.localStore.CompleteAttempt(attemptID, input), nil
}

func (s *AttemptService) deleteFallbackAttempt(parentID string, attemptID string) bool {
	if _, err := s.findFallbackAttempt(parentID, attemptID); err != nil {
		return false
	}

	return s.localStore.DeleteAttempt(attemptID)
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
