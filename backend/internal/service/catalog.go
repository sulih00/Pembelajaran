package service

import (
	"context"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/jackc/pgx/v5"
)

type CatalogRepository interface {
	ListTracks(ctx context.Context) ([]models.LearningTrack, error)
	GetTrackBySlug(ctx context.Context, slug string) (models.LearningTrack, error)
	CreateTrack(ctx context.Context, input models.CreateTrackInput) (models.LearningTrack, error)
	UpdateTrack(ctx context.Context, slug string, input models.UpdateTrackInput) (models.LearningTrack, error)
	DeleteTrack(ctx context.Context, slug string) error
	ListExercisesByTrack(ctx context.Context, slug string) ([]models.Exercise, error)
	GetExerciseByID(ctx context.Context, exerciseID string) (models.Exercise, error)
	CreateExercise(ctx context.Context, input models.CreateExerciseInput) (models.Exercise, error)
	UpdateExercise(ctx context.Context, exerciseID string, input models.UpdateExerciseInput) (models.Exercise, error)
	DeleteExercise(ctx context.Context, exerciseID string) error
}

type CatalogService struct {
	repo       CatalogRepository
	localStore *LocalStore
}

func NewCatalogService(repo CatalogRepository, localStore *LocalStore) *CatalogService {
	return &CatalogService{repo: repo, localStore: localStore}
}

func (s *CatalogService) Tracks(ctx context.Context) ([]models.LearningTrack, error) {
	if s.repo == nil {
		return s.localStore.Tracks(), nil
	}

	tracks, err := s.repo.ListTracks(ctx)
	if shouldUseFallback(err) {
		return s.localStore.Tracks(), nil
	}

	return tracks, err
}

func (s *CatalogService) TrackBySlug(ctx context.Context, slug string) (models.LearningTrack, error) {
	if s.repo == nil {
		return s.findFallbackTrack(slug)
	}

	track, err := s.repo.GetTrackBySlug(ctx, slug)
	if shouldUseFallback(err) {
		return s.findFallbackTrack(slug)
	}

	return track, err
}

func (s *CatalogService) CreateTrack(ctx context.Context, input models.CreateTrackInput) (models.LearningTrack, error) {
	if s.repo == nil {
		return s.localStore.CreateTrack(input), nil
	}

	track, err := s.repo.CreateTrack(ctx, input)
	if shouldUseFallback(err) {
		return s.localStore.CreateTrack(input), nil
	}

	return track, err
}

func (s *CatalogService) UpdateTrack(ctx context.Context, slug string, input models.UpdateTrackInput) (models.LearningTrack, error) {
	if s.repo == nil {
		track, ok := s.localStore.UpdateTrack(slug, input)
		if !ok {
			return models.LearningTrack{}, pgx.ErrNoRows
		}
		return track, nil
	}

	track, err := s.repo.UpdateTrack(ctx, slug, input)
	if shouldUseFallback(err) {
		track, ok := s.localStore.UpdateTrack(slug, input)
		if !ok {
			return models.LearningTrack{}, pgx.ErrNoRows
		}
		return track, nil
	}

	return track, err
}

func (s *CatalogService) DeleteTrack(ctx context.Context, slug string) error {
	if s.repo == nil {
		if s.localStore.DeleteTrack(slug) {
			return nil
		}
		return pgx.ErrNoRows
	}

	err := s.repo.DeleteTrack(ctx, slug)
	if shouldUseFallback(err) {
		if s.localStore.DeleteTrack(slug) {
			return nil
		}
		return pgx.ErrNoRows
	}

	return err
}

func (s *CatalogService) ExercisesByTrack(ctx context.Context, slug string) ([]models.Exercise, error) {
	if s.repo == nil {
		return s.localStore.ExercisesByTrack(slug), nil
	}

	exercises, err := s.repo.ListExercisesByTrack(ctx, slug)
	if shouldUseFallback(err) {
		return s.localStore.ExercisesByTrack(slug), nil
	}

	return exercises, err
}

func (s *CatalogService) ExerciseByID(ctx context.Context, exerciseID string) (models.Exercise, error) {
	if s.repo == nil {
		return s.findFallbackExercise(exerciseID)
	}

	exercise, err := s.repo.GetExerciseByID(ctx, exerciseID)
	if shouldUseFallback(err) {
		return s.findFallbackExercise(exerciseID)
	}

	return exercise, err
}

func (s *CatalogService) CreateExercise(ctx context.Context, input models.CreateExerciseInput) (models.Exercise, error) {
	if s.repo == nil {
		return s.localStore.CreateExercise(input), nil
	}

	exercise, err := s.repo.CreateExercise(ctx, input)
	if shouldUseFallback(err) {
		return s.localStore.CreateExercise(input), nil
	}

	return exercise, err
}

func (s *CatalogService) UpdateExercise(ctx context.Context, exerciseID string, input models.UpdateExerciseInput) (models.Exercise, error) {
	if s.repo == nil {
		exercise, ok := s.localStore.UpdateExercise(exerciseID, input)
		if !ok {
			return models.Exercise{}, pgx.ErrNoRows
		}
		return exercise, nil
	}

	exercise, err := s.repo.UpdateExercise(ctx, exerciseID, input)
	if shouldUseFallback(err) {
		exercise, ok := s.localStore.UpdateExercise(exerciseID, input)
		if !ok {
			return models.Exercise{}, pgx.ErrNoRows
		}
		return exercise, nil
	}

	return exercise, err
}

func (s *CatalogService) DeleteExercise(ctx context.Context, exerciseID string) error {
	if s.repo == nil {
		if s.localStore.DeleteExercise(exerciseID) {
			return nil
		}
		return pgx.ErrNoRows
	}

	err := s.repo.DeleteExercise(ctx, exerciseID)
	if shouldUseFallback(err) {
		if s.localStore.DeleteExercise(exerciseID) {
			return nil
		}
		return pgx.ErrNoRows
	}

	return err
}

func (s *CatalogService) findFallbackTrack(slug string) (models.LearningTrack, error) {
	track, ok := s.localStore.FindTrackBySlug(slug)
	if !ok {
		return models.LearningTrack{}, pgx.ErrNoRows
	}
	return track, nil
}

func (s *CatalogService) findFallbackExercise(exerciseID string) (models.Exercise, error) {
	exercise, ok := s.localStore.FindExercise(exerciseID)
	if !ok {
		return models.Exercise{}, pgx.ErrNoRows
	}
	return exercise, nil
}
