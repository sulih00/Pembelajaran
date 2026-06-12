package service

import (
	"context"

	"github.com/example/playlab-paud/backend/internal/models"
)

type MediaRepository interface {
	CreateForParent(ctx context.Context, parentID string, input models.CreateMediaAssetInput) (models.MediaAsset, error)
	ListByChild(ctx context.Context, parentID string, childID string) ([]models.MediaAsset, error)
	GetByIDForParent(ctx context.Context, parentID string, mediaID string) (models.MediaAsset, error)
	UpdateForParent(ctx context.Context, parentID string, mediaID string, input models.UpdateMediaAssetInput) (models.MediaAsset, error)
	DeleteForParent(ctx context.Context, parentID string, mediaID string) error
}

type MediaService struct {
	repo       MediaRepository
	localStore *LocalStore
}

func NewMediaService(repo MediaRepository, localStore *LocalStore) *MediaService {
	return &MediaService{repo: repo, localStore: localStore}
}

func (s *MediaService) Create(ctx context.Context, parentID string, input models.CreateMediaAssetInput) (models.MediaAsset, error) {
	if s.repo == nil {
		return s.saveFallbackMedia(parentID, input)
	}

	asset, err := s.repo.CreateForParent(ctx, parentID, input)
	if shouldUseFallback(err) {
		return s.saveFallbackMedia(parentID, input)
	}

	return asset, err
}

func (s *MediaService) AssetsByChild(ctx context.Context, parentID string, childID string) ([]models.MediaAsset, error) {
	if s.repo == nil {
		return s.fallbackAssetsByChild(parentID, childID)
	}

	assets, err := s.repo.ListByChild(ctx, parentID, childID)
	if shouldUseFallback(err) {
		return s.fallbackAssetsByChild(parentID, childID)
	}

	return assets, err
}

func (s *MediaService) AssetByID(ctx context.Context, parentID string, mediaID string) (models.MediaAsset, error) {
	if s.repo == nil {
		return s.fallbackAssetByID(parentID, mediaID)
	}

	asset, err := s.repo.GetByIDForParent(ctx, parentID, mediaID)
	if shouldUseFallback(err) {
		return s.fallbackAssetByID(parentID, mediaID)
	}

	return asset, err
}

func (s *MediaService) Update(ctx context.Context, parentID string, mediaID string, input models.UpdateMediaAssetInput) (models.MediaAsset, error) {
	if s.repo == nil {
		return s.updateFallbackMedia(parentID, mediaID, input)
	}

	asset, err := s.repo.UpdateForParent(ctx, parentID, mediaID, input)
	if shouldUseFallback(err) {
		return s.updateFallbackMedia(parentID, mediaID, input)
	}

	return asset, err
}

func (s *MediaService) Delete(ctx context.Context, parentID string, mediaID string) error {
	if s.repo == nil {
		if s.deleteFallbackMedia(parentID, mediaID) {
			return nil
		}
		return ErrInvalidAccessToken
	}

	err := s.repo.DeleteForParent(ctx, parentID, mediaID)
	if shouldUseFallback(err) {
		if s.deleteFallbackMedia(parentID, mediaID) {
			return nil
		}
		return ErrInvalidAccessToken
	}

	return err
}

func (s *MediaService) saveFallbackMedia(parentID string, input models.CreateMediaAssetInput) (models.MediaAsset, error) {
	child, ok := s.localStore.FindChild(input.ChildID)
	if !ok || child.ParentID != parentID {
		return models.MediaAsset{}, ErrInvalidAccessToken
	}

	return s.localStore.SaveMedia(models.MediaAsset{
		ID:                input.StorageKey,
		AssetType:         input.AssetType,
		PublicURL:         input.PublicURL,
		MimeType:          input.MimeType,
		StorageKey:        input.StorageKey,
		ChildID:           input.ChildID,
		ExerciseAttemptID: input.ExerciseAttemptID,
	}), nil
}

func (s *MediaService) fallbackAssetsByChild(parentID string, childID string) ([]models.MediaAsset, error) {
	child, ok := s.localStore.FindChild(childID)
	if !ok || child.ParentID != parentID {
		return []models.MediaAsset{}, nil
	}

	return s.localStore.MediaByChild(childID), nil
}

func (s *MediaService) fallbackAssetByID(parentID string, mediaID string) (models.MediaAsset, error) {
	asset, ok := s.localStore.FindMedia(mediaID)
	if !ok {
		return models.MediaAsset{}, ErrInvalidAccessToken
	}

	child, ok := s.localStore.FindChild(asset.ChildID)
	if !ok || child.ParentID != parentID {
		return models.MediaAsset{}, ErrInvalidAccessToken
	}

	return asset, nil
}

func (s *MediaService) updateFallbackMedia(parentID string, mediaID string, input models.UpdateMediaAssetInput) (models.MediaAsset, error) {
	asset, err := s.fallbackAssetByID(parentID, mediaID)
	if err != nil {
		return models.MediaAsset{}, err
	}

	if input.ChildID != nil && *input.ChildID != asset.ChildID {
		child, ok := s.localStore.FindChild(*input.ChildID)
		if !ok || child.ParentID != parentID {
			return models.MediaAsset{}, ErrInvalidAccessToken
		}
	}

	updated, ok := s.localStore.UpdateMedia(mediaID, input)
	if !ok {
		return models.MediaAsset{}, ErrInvalidAccessToken
	}

	return updated, nil
}

func (s *MediaService) deleteFallbackMedia(parentID string, mediaID string) bool {
	if _, err := s.fallbackAssetByID(parentID, mediaID); err != nil {
		return false
	}
	return s.localStore.DeleteMedia(mediaID)
}
