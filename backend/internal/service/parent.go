package service

import (
	"context"
	"errors"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type ChildrenRepository interface {
	ListByParent(ctx context.Context, parentID string) ([]models.Child, error)
	GetByIDForParent(ctx context.Context, parentID string, childID string) (models.Child, error)
	Create(ctx context.Context, input models.CreateChildInput) (models.Child, error)
	UpdateForParent(ctx context.Context, parentID string, childID string, input models.UpdateChildInput) (models.Child, error)
	DeleteForParent(ctx context.Context, parentID string, childID string) error
}

type ParentProfileRepository interface {
	GetByID(ctx context.Context, parentID string) (models.Parent, error)
	Update(ctx context.Context, parentID string, input models.ParentProfileUpdateInput) (models.Parent, error)
}

type DashboardRepository interface {
	SummaryByChild(ctx context.Context, parentID string, childID string) (models.DashboardSummary, error)
}

type ParentService struct {
	parentRepo    ParentProfileRepository
	childrenRepo  ChildrenRepository
	dashboardRepo DashboardRepository
	localStore    *LocalStore
}

func NewParentService(parentRepo ParentProfileRepository, childrenRepo ChildrenRepository, dashboardRepo DashboardRepository, localStore *LocalStore) *ParentService {
	return &ParentService{
		parentRepo:    parentRepo,
		childrenRepo:  childrenRepo,
		dashboardRepo: dashboardRepo,
		localStore:    localStore,
	}
}

func (s *ParentService) Profile(ctx context.Context, parentID string) (models.Parent, error) {
	if s.parentRepo == nil {
		return s.localStore.ParentProfile(), nil
	}

	parent, err := s.parentRepo.GetByID(ctx, parentID)
	if shouldUseFallback(err) {
		return s.localStore.ParentProfile(), nil
	}

	return parent, err
}

func (s *ParentService) UpdateProfile(ctx context.Context, parentID string, input models.ParentProfileUpdateInput) (models.Parent, error) {
	if s.parentRepo == nil {
		return s.localStore.UpdateParentProfile(input), nil
	}

	parent, err := s.parentRepo.Update(ctx, parentID, input)
	if shouldUseFallback(err) {
		return s.localStore.UpdateParentProfile(input), nil
	}

	return parent, err
}

func (s *ParentService) Children(ctx context.Context, parentID string) ([]models.Child, error) {
	if s.childrenRepo == nil {
		return s.fallbackChildren(parentID), nil
	}

	children, err := s.childrenRepo.ListByParent(ctx, parentID)
	if shouldUseFallback(err) {
		return s.fallbackChildren(parentID), nil
	}

	return children, err
}

func (s *ParentService) ChildByID(ctx context.Context, parentID string, childID string) (models.Child, error) {
	if s.childrenRepo == nil {
		return s.findFallbackChild(parentID, childID)
	}

	child, err := s.childrenRepo.GetByIDForParent(ctx, parentID, childID)
	if shouldUseFallback(err) {
		return s.findFallbackChild(parentID, childID)
	}

	return child, err
}

func (s *ParentService) CreateChild(ctx context.Context, input models.CreateChildInput) (models.Child, error) {
	if s.childrenRepo == nil {
		return s.localStore.CreateChild(input), nil
	}

	child, err := s.childrenRepo.Create(ctx, input)
	if shouldUseFallback(err) {
		return s.localStore.CreateChild(input), nil
	}

	return child, err
}

func (s *ParentService) UpdateChild(ctx context.Context, parentID string, childID string, input models.UpdateChildInput) (models.Child, error) {
	if s.childrenRepo == nil {
		return s.applyFallbackChildUpdate(parentID, childID, input)
	}

	child, err := s.childrenRepo.UpdateForParent(ctx, parentID, childID, input)
	if shouldUseFallback(err) {
		return s.applyFallbackChildUpdate(parentID, childID, input)
	}

	return child, err
}

func (s *ParentService) DeleteChild(ctx context.Context, parentID string, childID string) error {
	if s.childrenRepo == nil {
		if s.applyFallbackChildDelete(parentID, childID) {
			return nil
		}
		return pgx.ErrNoRows
	}

	err := s.childrenRepo.DeleteForParent(ctx, parentID, childID)
	if shouldUseFallback(err) {
		if s.applyFallbackChildDelete(parentID, childID) {
			return nil
		}
		return pgx.ErrNoRows
	}

	return err
}

func (s *ParentService) DashboardSummary(ctx context.Context, parentID string, childID string) (models.DashboardSummary, error) {
	if s.dashboardRepo == nil {
		return s.fallbackDashboardSummary(parentID, childID), nil
	}

	summary, err := s.dashboardRepo.SummaryByChild(ctx, parentID, childID)
	if shouldUseFallback(err) {
		return s.fallbackDashboardSummary(parentID, childID), nil
	}

	return summary, err
}

func (s *ParentService) DefaultChildID(parentID string) string {
	children := s.localStore.Children()
	if len(children) == 0 {
		return ""
	}

	for _, child := range children {
		if child.ParentID == parentID {
			return child.ID
		}
	}

	return ""
}

func (s *ParentService) fallbackChildren(parentID string) []models.Child {
	children := s.localStore.Children()
	filtered := make([]models.Child, 0, len(children))
	for _, child := range children {
		if child.ParentID == parentID {
			filtered = append(filtered, child)
		}
	}

	return filtered
}

func (s *ParentService) findFallbackChild(parentID string, childID string) (models.Child, error) {
	if child, ok := s.localStore.FindChild(childID); ok {
		if child.ParentID != parentID {
			return models.Child{}, pgx.ErrNoRows
		}
		return child, nil
	}

	return models.Child{}, pgx.ErrNoRows
}

func (s *ParentService) fallbackDashboardSummary(parentID string, childID string) models.DashboardSummary {
	child, err := s.findFallbackChild(parentID, childID)
	if err != nil {
		return models.DashboardSummary{}
	}

	return s.localStore.DashboardSummary(child.ID)
}

func (s *ParentService) applyFallbackChildUpdate(parentID string, childID string, input models.UpdateChildInput) (models.Child, error) {
	child, err := s.findFallbackChild(parentID, childID)
	if err != nil {
		return models.Child{}, err
	}

	updated, ok := s.localStore.UpdateChild(child.ID, input)
	if !ok {
		return models.Child{}, pgx.ErrNoRows
	}
	return updated, nil
}

func (s *ParentService) applyFallbackChildDelete(parentID string, childID string) bool {
	child, err := s.findFallbackChild(parentID, childID)
	if err != nil {
		return false
	}

	return s.localStore.DeleteChild(child.ID)
}

func (s *ParentService) Recommendations(parentID string, childID string) []string {
	if _, err := s.findFallbackChild(parentID, childID); err != nil && s.childrenRepo == nil {
		return nil
	}
	return s.localStore.Recommendations(childID)
}

func shouldUseFallback(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return false
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "42P01"
	}

	return false
}
