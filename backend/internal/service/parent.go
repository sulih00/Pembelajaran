package service

import (
	"context"
	"errors"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type ChildrenRepository interface {
	List(ctx context.Context) ([]models.Child, error)
	GetByID(ctx context.Context, childID string) (models.Child, error)
	Create(ctx context.Context, input models.CreateChildInput) (models.Child, error)
	Update(ctx context.Context, childID string, input models.UpdateChildInput) (models.Child, error)
}

type DashboardRepository interface {
	SummaryByChild(ctx context.Context, childID string) (models.DashboardSummary, error)
}

type ParentService struct {
	childrenRepo  ChildrenRepository
	dashboardRepo DashboardRepository
}

func NewParentService(childrenRepo ChildrenRepository, dashboardRepo DashboardRepository) *ParentService {
	return &ParentService{
		childrenRepo:  childrenRepo,
		dashboardRepo: dashboardRepo,
	}
}

func (s *ParentService) Profile() models.Parent {
	return models.Parent{
		ID:       "parent-1",
		FullName: "Bunda Naya",
		Email:    "bunda@example.com",
	}
}

func (s *ParentService) Children(ctx context.Context) ([]models.Child, error) {
	if s.childrenRepo == nil {
		return s.fallbackChildren(), nil
	}

	children, err := s.childrenRepo.List(ctx)
	if shouldUseFallback(err) {
		return s.fallbackChildren(), nil
	}

	return children, err
}

func (s *ParentService) ChildByID(ctx context.Context, childID string) (models.Child, error) {
	if s.childrenRepo == nil {
		return s.findFallbackChild(childID)
	}

	child, err := s.childrenRepo.GetByID(ctx, childID)
	if shouldUseFallback(err) {
		return s.findFallbackChild(childID)
	}

	return child, err
}

func (s *ParentService) CreateChild(ctx context.Context, input models.CreateChildInput) (models.Child, error) {
	if s.childrenRepo == nil {
		fallback := models.Child{
			ID:            "child-new",
			ParentID:      input.ParentID,
			FullName:      input.FullName,
			BirthDate:     input.BirthDate,
			LearningLevel: input.LearningLevel,
			AvatarURL:     input.AvatarURL,
		}
		return fallback, nil
	}

	child, err := s.childrenRepo.Create(ctx, input)
	if shouldUseFallback(err) {
		return models.Child{
			ID:            "child-new",
			ParentID:      input.ParentID,
			FullName:      input.FullName,
			BirthDate:     input.BirthDate,
			LearningLevel: input.LearningLevel,
			AvatarURL:     input.AvatarURL,
		}, nil
	}

	return child, err
}

func (s *ParentService) UpdateChild(ctx context.Context, childID string, input models.UpdateChildInput) (models.Child, error) {
	if s.childrenRepo == nil {
		return s.applyFallbackChildUpdate(childID, input)
	}

	child, err := s.childrenRepo.Update(ctx, childID, input)
	if shouldUseFallback(err) {
		return s.applyFallbackChildUpdate(childID, input)
	}

	return child, err
}

func (s *ParentService) DashboardSummary(ctx context.Context, childID string) (models.DashboardSummary, error) {
	if s.dashboardRepo == nil {
		return s.fallbackDashboardSummary(childID), nil
	}

	summary, err := s.dashboardRepo.SummaryByChild(ctx, childID)
	if shouldUseFallback(err) {
		return s.fallbackDashboardSummary(childID), nil
	}

	return summary, err
}

func (s *ParentService) Achievements() []models.Achievement {
	return []models.Achievement{
		{ID: "achievement-1", Code: "FIRST_COLORING", Title: "Seniman Kecil", Description: "Menyelesaikan gambar mewarnai pertama."},
		{ID: "achievement-2", Code: "TRACE_STARTER", Title: "Jari Lincah", Description: "Berhasil menyelesaikan tracing huruf pertama."},
	}
}

func (s *ParentService) fallbackChildren() []models.Child {
	return []models.Child{
		{
			ID:            "child-1",
			ParentID:      "parent-1",
			FullName:      "Naya",
			BirthDate:     "2021-03-17",
			LearningLevel: 2,
			AvatarURL:     "/avatars/naya.png",
		},
	}
}

func (s *ParentService) findFallbackChild(childID string) (models.Child, error) {
	for _, child := range s.fallbackChildren() {
		if child.ID == childID {
			return child, nil
		}
	}

	return models.Child{}, pgx.ErrNoRows
}

func (s *ParentService) fallbackDashboardSummary(childID string) models.DashboardSummary {
	return models.DashboardSummary{
		ChildID:          childID,
		StarsToday:       7,
		DurationMinutes:  22,
		CompletedLessons: 5,
		CurrentLevel:     2,
	}
}

func (s *ParentService) applyFallbackChildUpdate(childID string, input models.UpdateChildInput) (models.Child, error) {
	child, err := s.findFallbackChild(childID)
	if err != nil {
		return models.Child{}, err
	}
	if input.FullName != "" {
		child.FullName = input.FullName
	}
	if input.BirthDate != "" {
		child.BirthDate = input.BirthDate
	}
	if input.LearningLevel != nil {
		child.LearningLevel = *input.LearningLevel
	}
	if input.AvatarURL != nil {
		child.AvatarURL = *input.AvatarURL
	}
	return child, nil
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
