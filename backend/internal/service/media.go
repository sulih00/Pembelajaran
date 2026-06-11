package service

import (
	"context"

	"github.com/example/playlab-paud/backend/internal/models"
)

type MediaRepository interface {
	Create(ctx context.Context, input models.CreateMediaAssetInput) (models.MediaAsset, error)
	ListByChild(ctx context.Context, childID string) ([]models.MediaAsset, error)
}

type MediaService struct {
	repo MediaRepository
}

func NewMediaService(repo MediaRepository) *MediaService {
	return &MediaService{repo: repo}
}

func (s *MediaService) Create(ctx context.Context, input models.CreateMediaAssetInput) (models.MediaAsset, error) {
	if s.repo == nil {
		return models.MediaAsset{
			ID:                input.StorageKey,
			AssetType:         input.AssetType,
			PublicURL:         input.PublicURL,
			MimeType:          input.MimeType,
			StorageKey:        input.StorageKey,
			ChildID:           input.ChildID,
			ExerciseAttemptID: input.ExerciseAttemptID,
		}, nil
	}

	asset, err := s.repo.Create(ctx, input)
	if shouldUseFallback(err) {
		return models.MediaAsset{
			ID:                input.StorageKey,
			AssetType:         input.AssetType,
			PublicURL:         input.PublicURL,
			MimeType:          input.MimeType,
			StorageKey:        input.StorageKey,
			ChildID:           input.ChildID,
			ExerciseAttemptID: input.ExerciseAttemptID,
		}, nil
	}

	return asset, err
}

func (s *MediaService) AssetsByChild(ctx context.Context, childID string) ([]models.MediaAsset, error) {
	if s.repo == nil {
		return s.fallbackMedia(childID), nil
	}

	assets, err := s.repo.ListByChild(ctx, childID)
	if shouldUseFallback(err) {
		return s.fallbackMedia(childID), nil
	}

	return assets, err
}

func (s *MediaService) fallbackMedia(childID string) []models.MediaAsset {
	return []models.MediaAsset{
		{
			ID:                "media-1",
			AssetType:         "coloring-result",
			PublicURL:         "/uploads/example-coloring.png",
			MimeType:          "image/png",
			StorageKey:        "tmp_uploads/example-coloring.png",
			ChildID:           childID,
			ExerciseAttemptID: "attempt-1",
		},
		{
			ID:                "media-2",
			AssetType:         "tracing-result",
			PublicURL:         "/uploads/example-tracing.png",
			MimeType:          "image/png",
			StorageKey:        "tmp_uploads/example-tracing.png",
			ChildID:           childID,
			ExerciseAttemptID: "attempt-2",
		},
	}
}
