package service

import (
	"context"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/jackc/pgx/v5"
)

type AchievementRepository interface {
	List(ctx context.Context) ([]models.Achievement, error)
	GetByID(ctx context.Context, achievementID string) (models.Achievement, error)
	Create(ctx context.Context, input models.CreateAchievementInput) (models.Achievement, error)
	Update(ctx context.Context, achievementID string, input models.UpdateAchievementInput) (models.Achievement, error)
	Delete(ctx context.Context, achievementID string) error
	ListByChild(ctx context.Context, parentID string, childID string) ([]models.ChildAchievement, error)
	GrantToChild(ctx context.Context, parentID string, childID string, achievementID string) (models.ChildAchievement, error)
	RevokeFromChild(ctx context.Context, parentID string, childID string, achievementID string) error
}

type AchievementService struct {
	repo       AchievementRepository
	localStore *LocalStore
}

func NewAchievementService(repo AchievementRepository, localStore *LocalStore) *AchievementService {
	return &AchievementService{repo: repo, localStore: localStore}
}

func (s *AchievementService) Achievements(ctx context.Context) ([]models.Achievement, error) {
	if s.repo == nil {
		return s.localStore.Achievements(), nil
	}
	items, err := s.repo.List(ctx)
	if shouldUseFallback(err) {
		return s.localStore.Achievements(), nil
	}
	return items, err
}

func (s *AchievementService) AchievementByID(ctx context.Context, achievementID string) (models.Achievement, error) {
	if s.repo == nil {
		return s.findFallbackAchievement(achievementID)
	}
	item, err := s.repo.GetByID(ctx, achievementID)
	if shouldUseFallback(err) {
		return s.findFallbackAchievement(achievementID)
	}
	return item, err
}

func (s *AchievementService) Create(ctx context.Context, input models.CreateAchievementInput) (models.Achievement, error) {
	if s.repo == nil {
		return s.localStore.CreateAchievement(input), nil
	}
	item, err := s.repo.Create(ctx, input)
	if shouldUseFallback(err) {
		return s.localStore.CreateAchievement(input), nil
	}
	return item, err
}

func (s *AchievementService) Update(ctx context.Context, achievementID string, input models.UpdateAchievementInput) (models.Achievement, error) {
	if s.repo == nil {
		item, ok := s.localStore.UpdateAchievement(achievementID, input)
		if !ok {
			return models.Achievement{}, pgx.ErrNoRows
		}
		return item, nil
	}
	item, err := s.repo.Update(ctx, achievementID, input)
	if shouldUseFallback(err) {
		item, ok := s.localStore.UpdateAchievement(achievementID, input)
		if !ok {
			return models.Achievement{}, pgx.ErrNoRows
		}
		return item, nil
	}
	return item, err
}

func (s *AchievementService) Delete(ctx context.Context, achievementID string) error {
	if s.repo == nil {
		if s.localStore.DeleteAchievement(achievementID) {
			return nil
		}
		return pgx.ErrNoRows
	}
	err := s.repo.Delete(ctx, achievementID)
	if shouldUseFallback(err) {
		if s.localStore.DeleteAchievement(achievementID) {
			return nil
		}
		return pgx.ErrNoRows
	}
	return err
}

func (s *AchievementService) ChildAchievements(ctx context.Context, parentID string, childID string) ([]models.ChildAchievement, error) {
	if s.repo == nil {
		return s.fallbackChildAchievements(parentID, childID)
	}
	items, err := s.repo.ListByChild(ctx, parentID, childID)
	if shouldUseFallback(err) {
		return s.fallbackChildAchievements(parentID, childID)
	}
	return items, err
}

func (s *AchievementService) Grant(ctx context.Context, parentID string, childID string, achievementID string) (models.ChildAchievement, error) {
	if s.repo == nil {
		return s.grantFallback(parentID, childID, achievementID)
	}
	item, err := s.repo.GrantToChild(ctx, parentID, childID, achievementID)
	if shouldUseFallback(err) {
		return s.grantFallback(parentID, childID, achievementID)
	}
	return item, err
}

func (s *AchievementService) Revoke(ctx context.Context, parentID string, childID string, achievementID string) error {
	if s.repo == nil {
		if s.revokeFallback(parentID, childID, achievementID) {
			return nil
		}
		return pgx.ErrNoRows
	}
	err := s.repo.RevokeFromChild(ctx, parentID, childID, achievementID)
	if shouldUseFallback(err) {
		if s.revokeFallback(parentID, childID, achievementID) {
			return nil
		}
		return pgx.ErrNoRows
	}
	return err
}

func (s *AchievementService) findFallbackAchievement(achievementID string) (models.Achievement, error) {
	item, ok := s.localStore.FindAchievement(achievementID)
	if !ok {
		return models.Achievement{}, pgx.ErrNoRows
	}
	return item, nil
}

func (s *AchievementService) fallbackChildAchievements(parentID string, childID string) ([]models.ChildAchievement, error) {
	child, ok := s.localStore.FindChild(childID)
	if !ok || child.ParentID != parentID {
		return nil, pgx.ErrNoRows
	}
	return s.localStore.ChildAchievements(childID), nil
}

func (s *AchievementService) grantFallback(parentID string, childID string, achievementID string) (models.ChildAchievement, error) {
	child, ok := s.localStore.FindChild(childID)
	if !ok || child.ParentID != parentID {
		return models.ChildAchievement{}, pgx.ErrNoRows
	}
	achievement, ok := s.localStore.FindAchievement(achievementID)
	if !ok {
		return models.ChildAchievement{}, pgx.ErrNoRows
	}
	return s.localStore.GrantAchievement(childID, achievement), nil
}

func (s *AchievementService) revokeFallback(parentID string, childID string, achievementID string) bool {
	child, ok := s.localStore.FindChild(childID)
	if !ok || child.ParentID != parentID {
		return false
	}
	return s.localStore.RevokeAchievement(childID, achievementID)
}
