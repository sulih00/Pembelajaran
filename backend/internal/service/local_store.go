package service

import (
	"fmt"
	"sync"
	"time"

	"github.com/example/playlab-paud/backend/internal/models"
)

const (
	localParentID       = "11111111-1111-1111-1111-111111111111"
	localChild1ID       = "22222222-2222-2222-2222-222222222222"
	localChild2ID       = "33333333-3333-3333-3333-333333333333"
	foreignParentID     = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	foreignChildID      = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	foreignAttemptID    = "cccccccc-cccc-cccc-cccc-cccccccccccc"
	foreignMediaAssetID = "dddddddd-dddd-dddd-dddd-dddddddddddd"
)

type LocalStore struct {
	mu                sync.RWMutex
	parent            models.Parent
	children          []models.Child
	tracks            []models.LearningTrack
	exercises         []models.Exercise
	attempts          []models.ExerciseAttempt
	mediaAssets       []models.MediaAsset
	achievements      []models.Achievement
	childAchievements []models.ChildAchievement
	recommendations   map[string][]string
}

func NewLocalStore() *LocalStore {
	return &LocalStore{
		parent: models.Parent{
			ID:       localParentID,
			FullName: "Bunda Naya",
			Email:    "bunda@example.com",
		},
		children: []models.Child{
			{ID: localChild1ID, ParentID: localParentID, FullName: "Naya", BirthDate: "2021-03-17", LearningLevel: 2, AvatarURL: "/avatars/naya.png"},
			{ID: localChild2ID, ParentID: localParentID, FullName: "Raka", BirthDate: "2020-08-02", LearningLevel: 3, AvatarURL: "/avatars/raka.png"},
			{ID: foreignChildID, ParentID: foreignParentID, FullName: "Mila", BirthDate: "2021-11-09", LearningLevel: 2, AvatarURL: "/avatars/mila.png"},
		},
		tracks: []models.LearningTrack{
			{ID: "track-warna", Slug: "mewarnai", Title: "Mewarnai Interaktif", Category: "art", Description: "Belajar warna melalui gambar hewan, buah, kendaraan, dan huruf.", IsActive: true},
			{ID: "track-menulis", Slug: "menulis", Title: "Belajar Menulis", Category: "writing", Description: "Tracing huruf, angka, dan kata sederhana untuk melatih motorik halus.", IsActive: true},
			{ID: "track-hitung", Slug: "berhitung", Title: "Belajar Berhitung", Category: "math", Description: "Mengenal angka, menghitung benda, penjumlahan, dan pengurangan sederhana.", IsActive: true},
			{ID: "track-baca", Slug: "membaca", Title: "Belajar Membaca", Category: "literacy", Description: "Huruf vokal, konsonan, suku kata, dan kata sederhana dengan audio pelafalan.", IsActive: true},
			{ID: "track-tebak", Slug: "tebak-gambar", Title: "Tebak Gambar", Category: "quiz", Description: "Permainan tebak hewan, buah, warna, dan bentuk.", IsActive: true},
			{ID: "track-puzzle", Slug: "puzzle", Title: "Puzzle Edukasi", Category: "puzzle", Description: "Puzzle huruf, angka, dan gambar hewan untuk mengasah logika dasar.", IsActive: true},
		},
		exercises: []models.Exercise{
			{ID: "ex-color-animal", TrackID: "track-warna", TrackSlug: "mewarnai", Title: "Warnai Singa", Difficulty: 1, Kind: "coloring"},
			{ID: "ex-color-fruit", TrackID: "track-warna", TrackSlug: "mewarnai", Title: "Warnai Buah", Difficulty: 1, Kind: "coloring"},
			{ID: "ex-trace-a", TrackID: "track-menulis", TrackSlug: "menulis", Title: "Trace Huruf A", Difficulty: 1, Kind: "tracing"},
			{ID: "ex-trace-1", TrackID: "track-menulis", TrackSlug: "menulis", Title: "Trace Angka 1", Difficulty: 1, Kind: "tracing"},
			{ID: "ex-count-apples", TrackID: "track-hitung", TrackSlug: "berhitung", Title: "Hitung Apel", Difficulty: 1, Kind: "counting"},
			{ID: "ex-read-ba", TrackID: "track-baca", TrackSlug: "membaca", Title: "Baca Suku Kata BA", Difficulty: 1, Kind: "reading"},
			{ID: "ex-guess-animal", TrackID: "track-tebak", TrackSlug: "tebak-gambar", Title: "Tebak Hewan", Difficulty: 1, Kind: "quiz"},
			{ID: "ex-puzzle-letter", TrackID: "track-puzzle", TrackSlug: "puzzle", Title: "Puzzle Huruf", Difficulty: 1, Kind: "puzzle"},
		},
		attempts: []models.ExerciseAttempt{
			{ID: "44444444-4444-4444-4444-444444444444", ChildID: localChild1ID, ExerciseID: "ex-trace-a", Score: 88, StarsEarned: 3, DurationSeconds: 180, Status: "completed"},
			{ID: "55555555-5555-5555-5555-555555555555", ChildID: localChild1ID, ExerciseID: "ex-count-apples", Score: 92, StarsEarned: 4, DurationSeconds: 150, Status: "completed"},
			{ID: "66666666-6666-6666-6666-666666666666", ChildID: localChild2ID, ExerciseID: "ex-read-ba", Score: 90, StarsEarned: 4, DurationSeconds: 210, Status: "completed"},
			{ID: foreignAttemptID, ChildID: foreignChildID, ExerciseID: "ex-foreign-trace", Score: 95, StarsEarned: 5, DurationSeconds: 160, Status: "completed"},
		},
		mediaAssets: []models.MediaAsset{
			{ID: "77777777-7777-7777-7777-777777777777", AssetType: "coloring-result", PublicURL: "/uploads/example-coloring.png", MimeType: "image/png", StorageKey: "tmp_uploads/example-coloring.png", ChildID: localChild1ID, ExerciseAttemptID: "44444444-4444-4444-4444-444444444444"},
			{ID: "88888888-8888-8888-8888-888888888888", AssetType: "tracing-result", PublicURL: "/uploads/example-tracing.png", MimeType: "image/png", StorageKey: "tmp_uploads/example-tracing.png", ChildID: localChild1ID, ExerciseAttemptID: "55555555-5555-5555-5555-555555555555"},
			{ID: "99999999-9999-9999-9999-999999999999", AssetType: "reading-progress", PublicURL: "/uploads/example-reading.png", MimeType: "image/png", StorageKey: "tmp_uploads/example-reading.png", ChildID: localChild2ID, ExerciseAttemptID: "66666666-6666-6666-6666-666666666666"},
			{ID: foreignMediaAssetID, AssetType: "foreign-artifact", PublicURL: "/uploads/example-foreign.png", MimeType: "image/png", StorageKey: "tmp_uploads/example-foreign.png", ChildID: foreignChildID, ExerciseAttemptID: foreignAttemptID},
		},
		achievements: []models.Achievement{
			{ID: "achievement-1", Code: "FIRST_COLORING", Title: "Seniman Kecil", Description: "Menyelesaikan gambar mewarnai pertama."},
			{ID: "achievement-2", Code: "TRACE_STARTER", Title: "Jari Lincah", Description: "Berhasil menyelesaikan tracing huruf pertama."},
		},
		childAchievements: []models.ChildAchievement{
			{
				ID:            "child-achievement-1",
				ChildID:       localChild1ID,
				AchievementID: "achievement-1",
				AwardedAt:     time.Now().UTC().Format(time.RFC3339),
				Achievement:   models.Achievement{ID: "achievement-1", Code: "FIRST_COLORING", Title: "Seniman Kecil", Description: "Menyelesaikan gambar mewarnai pertama."},
			},
		},
		recommendations: map[string][]string{
			localChild1ID: {"Lanjutkan tracing huruf B dan C", "Coba sesi berhitung dengan buah", "Putar audio vokal untuk penguatan membaca"},
			localChild2ID: {"Naikkan puzzle ke level tiga potongan", "Lanjut ke suku kata BI dan BU", "Ulangi hitung benda sebelum tambah-kurang"},
		},
	}
}

func (s *LocalStore) ParentProfile() models.Parent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.parent
}

func (s *LocalStore) UpdateParentProfile(input models.ParentProfileUpdateInput) models.Parent {
	s.mu.Lock()
	defer s.mu.Unlock()

	if input.FullName != nil && *input.FullName != "" {
		s.parent.FullName = *input.FullName
	}
	if input.Email != nil && *input.Email != "" {
		s.parent.Email = *input.Email
	}
	return s.parent
}

func (s *LocalStore) Children() []models.Child {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]models.Child(nil), s.children...)
}

func (s *LocalStore) FindChild(childID string) (models.Child, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, child := range s.children {
		if child.ID == childID {
			return child, true
		}
	}
	return models.Child{}, false
}

func (s *LocalStore) CreateChild(input models.CreateChildInput) models.Child {
	s.mu.Lock()
	defer s.mu.Unlock()

	child := models.Child{
		ID:            newLocalUUID("child", len(s.children)+1),
		ParentID:      input.ParentID,
		FullName:      input.FullName,
		BirthDate:     input.BirthDate,
		LearningLevel: input.LearningLevel,
		AvatarURL:     input.AvatarURL,
	}
	s.children = append([]models.Child{child}, s.children...)
	return child
}

func (s *LocalStore) UpdateChild(childID string, input models.UpdateChildInput) (models.Child, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, child := range s.children {
		if child.ID != childID {
			continue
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
		s.children[i] = child
		return child, true
	}

	return models.Child{}, false
}

func (s *LocalStore) DeleteChild(childID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, child := range s.children {
		if child.ID != childID {
			continue
		}
		s.children = append(s.children[:i], s.children[i+1:]...)
		return true
	}
	return false
}

func (s *LocalStore) DashboardSummary(childID string) models.DashboardSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	summary := models.DashboardSummary{ChildID: childID}
	for _, child := range s.children {
		if child.ID == childID {
			summary.CurrentLevel = child.LearningLevel
			break
		}
	}
	for _, attempt := range s.attempts {
		if attempt.ChildID != childID || attempt.Status != "completed" {
			continue
		}
		summary.StarsToday += attempt.StarsEarned
		summary.DurationMinutes += attempt.DurationSeconds / 60
		summary.CompletedLessons++
	}
	return summary
}

func (s *LocalStore) Recommendations(childID string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items, ok := s.recommendations[childID]
	if !ok {
		items = s.recommendations[localChild1ID]
	}
	return append([]string(nil), items...)
}

func (s *LocalStore) Tracks() []models.LearningTrack {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]models.LearningTrack(nil), s.tracks...)
}

func (s *LocalStore) FindTrackBySlug(slug string) (models.LearningTrack, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, track := range s.tracks {
		if track.Slug == slug {
			return track, true
		}
	}
	return models.LearningTrack{}, false
}

func (s *LocalStore) CreateTrack(input models.CreateTrackInput) models.LearningTrack {
	s.mu.Lock()
	defer s.mu.Unlock()

	track := models.LearningTrack{
		ID:          newLocalUUID("track", len(s.tracks)+1),
		Slug:        input.Slug,
		Title:       input.Title,
		Category:    input.Category,
		Description: input.Description,
		IsActive:    input.IsActive == nil || *input.IsActive,
	}
	s.tracks = append([]models.LearningTrack{track}, s.tracks...)
	return track
}

func (s *LocalStore) UpdateTrack(slug string, input models.UpdateTrackInput) (models.LearningTrack, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, track := range s.tracks {
		if track.Slug != slug {
			continue
		}
		oldSlug := track.Slug
		if input.Slug != nil && *input.Slug != "" {
			track.Slug = *input.Slug
		}
		if input.Title != nil && *input.Title != "" {
			track.Title = *input.Title
		}
		if input.Category != nil && *input.Category != "" {
			track.Category = *input.Category
		}
		if input.Description != nil {
			track.Description = *input.Description
		}
		if input.IsActive != nil {
			track.IsActive = *input.IsActive
		}
		s.tracks[i] = track
		for j, exercise := range s.exercises {
			if exercise.TrackSlug == oldSlug {
				exercise.TrackSlug = track.Slug
				exercise.TrackID = track.ID
				s.exercises[j] = exercise
			}
		}
		return track, true
	}

	return models.LearningTrack{}, false
}

func (s *LocalStore) DeleteTrack(slug string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, track := range s.tracks {
		if track.Slug != slug {
			continue
		}
		s.tracks = append(s.tracks[:i], s.tracks[i+1:]...)
		filtered := s.exercises[:0]
		for _, exercise := range s.exercises {
			if exercise.TrackSlug != slug {
				filtered = append(filtered, exercise)
			}
		}
		s.exercises = append([]models.Exercise(nil), filtered...)
		return true
	}
	return false
}

func (s *LocalStore) ExercisesByTrack(slug string) []models.Exercise {
	s.mu.RLock()
	defer s.mu.RUnlock()
	exercises := make([]models.Exercise, 0)
	for _, exercise := range s.exercises {
		if slug == "" || exercise.TrackSlug == slug {
			exercises = append(exercises, exercise)
		}
	}
	return exercises
}

func (s *LocalStore) FindExercise(exerciseID string) (models.Exercise, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, exercise := range s.exercises {
		if exercise.ID == exerciseID {
			return exercise, true
		}
	}
	return models.Exercise{}, false
}

func (s *LocalStore) CreateExercise(input models.CreateExerciseInput) models.Exercise {
	s.mu.Lock()
	defer s.mu.Unlock()
	trackID, trackSlug := s.resolveTrackReferenceLocked(input.TrackID, input.TrackSlug)
	exercise := models.Exercise{
		ID:         newLocalUUID("exercise", len(s.exercises)+1),
		TrackID:    trackID,
		TrackSlug:  trackSlug,
		Title:      input.Title,
		Difficulty: input.Difficulty,
		Kind:       input.Kind,
	}
	s.exercises = append([]models.Exercise{exercise}, s.exercises...)
	return exercise
}

func (s *LocalStore) UpdateExercise(exerciseID string, input models.UpdateExerciseInput) (models.Exercise, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, exercise := range s.exercises {
		if exercise.ID != exerciseID {
			continue
		}
		if input.TrackID != nil || input.TrackSlug != nil {
			trackID, trackSlug := s.resolveTrackReferenceLocked(stringPtrValue(input.TrackID), stringPtrValue(input.TrackSlug))
			if trackID != "" {
				exercise.TrackID = trackID
			}
			if trackSlug != "" {
				exercise.TrackSlug = trackSlug
			}
		}
		if input.Title != nil && *input.Title != "" {
			exercise.Title = *input.Title
		}
		if input.Difficulty != nil {
			exercise.Difficulty = *input.Difficulty
		}
		if input.Kind != nil && *input.Kind != "" {
			exercise.Kind = *input.Kind
		}
		s.exercises[i] = exercise
		return exercise, true
	}
	return models.Exercise{}, false
}

func (s *LocalStore) DeleteExercise(exerciseID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, exercise := range s.exercises {
		if exercise.ID != exerciseID {
			continue
		}
		s.exercises = append(s.exercises[:i], s.exercises[i+1:]...)
		return true
	}
	return false
}

func (s *LocalStore) AttemptsByChild(childID string) []models.ExerciseAttempt {
	s.mu.RLock()
	defer s.mu.RUnlock()
	attempts := make([]models.ExerciseAttempt, 0)
	for _, attempt := range s.attempts {
		if childID == "" || attempt.ChildID == childID {
			attempts = append(attempts, attempt)
		}
	}
	return attempts
}

func (s *LocalStore) FindAttempt(attemptID string) (models.ExerciseAttempt, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, attempt := range s.attempts {
		if attempt.ID == attemptID {
			return attempt, true
		}
	}
	return models.ExerciseAttempt{}, false
}

func (s *LocalStore) CreateAttempt(input models.CreateAttemptInput) models.ExerciseAttempt {
	s.mu.Lock()
	defer s.mu.Unlock()
	attempt := models.ExerciseAttempt{
		ID:              newLocalUUID("attempt", len(s.attempts)+1),
		ChildID:         input.ChildID,
		ExerciseID:      input.ExerciseID,
		Score:           input.Score,
		StarsEarned:     input.StarsEarned,
		DurationSeconds: input.DurationSeconds,
		Status:          statusFromCompleted(input.Completed),
	}
	s.attempts = append([]models.ExerciseAttempt{attempt}, s.attempts...)
	return attempt
}

func (s *LocalStore) UpdateAttempt(attemptID string, input models.UpdateAttemptInput) (models.ExerciseAttempt, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, attempt := range s.attempts {
		if attempt.ID != attemptID {
			continue
		}
		if input.ExerciseID != nil && *input.ExerciseID != "" {
			attempt.ExerciseID = *input.ExerciseID
		}
		if input.Score != nil {
			attempt.Score = *input.Score
		}
		if input.StarsEarned != nil {
			attempt.StarsEarned = *input.StarsEarned
		}
		if input.DurationSeconds != nil {
			attempt.DurationSeconds = *input.DurationSeconds
		}
		if input.Status != nil && *input.Status != "" {
			attempt.Status = *input.Status
		}
		s.attempts[i] = attempt
		return attempt, true
	}
	return models.ExerciseAttempt{}, false
}

func (s *LocalStore) CompleteAttempt(attemptID string, input models.CompleteAttemptInput) models.ExerciseAttempt {
	updated, ok := s.UpdateAttempt(attemptID, models.UpdateAttemptInput{
		Score:           input.Score,
		StarsEarned:     input.StarsEarned,
		DurationSeconds: input.DurationSeconds,
		Status:          stringPtr("completed"),
	})
	if ok {
		return updated
	}
	return models.ExerciseAttempt{
		ID:              attemptID,
		ChildID:         localChild1ID,
		ExerciseID:      "ex-trace-a",
		Score:           valueOrZero(input.Score),
		StarsEarned:     valueOrIntZero(input.StarsEarned),
		DurationSeconds: valueOrIntZero(input.DurationSeconds),
		Status:          "completed",
	}
}

func (s *LocalStore) DeleteAttempt(attemptID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, attempt := range s.attempts {
		if attempt.ID != attemptID {
			continue
		}
		s.attempts = append(s.attempts[:i], s.attempts[i+1:]...)
		return true
	}
	return false
}

func (s *LocalStore) MediaByChild(childID string) []models.MediaAsset {
	s.mu.RLock()
	defer s.mu.RUnlock()
	assets := make([]models.MediaAsset, 0)
	for _, asset := range s.mediaAssets {
		if childID == "" || asset.ChildID == childID {
			assets = append(assets, asset)
		}
	}
	return assets
}

func (s *LocalStore) FindMedia(mediaID string) (models.MediaAsset, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, asset := range s.mediaAssets {
		if asset.ID == mediaID {
			return asset, true
		}
	}
	return models.MediaAsset{}, false
}

func (s *LocalStore) SaveMedia(asset models.MediaAsset) models.MediaAsset {
	s.mu.Lock()
	defer s.mu.Unlock()
	if asset.ID == "" {
		asset.ID = newLocalUUID("media", len(s.mediaAssets)+1)
	}
	s.mediaAssets = append([]models.MediaAsset{asset}, s.mediaAssets...)
	return asset
}

func (s *LocalStore) UpdateMedia(mediaID string, input models.UpdateMediaAssetInput) (models.MediaAsset, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, asset := range s.mediaAssets {
		if asset.ID != mediaID {
			continue
		}
		if input.ChildID != nil {
			asset.ChildID = *input.ChildID
		}
		if input.ExerciseAttemptID != nil {
			asset.ExerciseAttemptID = *input.ExerciseAttemptID
		}
		if input.AssetType != nil && *input.AssetType != "" {
			asset.AssetType = *input.AssetType
		}
		if input.StorageKey != nil && *input.StorageKey != "" {
			asset.StorageKey = *input.StorageKey
		}
		if input.PublicURL != nil && *input.PublicURL != "" {
			asset.PublicURL = *input.PublicURL
		}
		if input.MimeType != nil && *input.MimeType != "" {
			asset.MimeType = *input.MimeType
		}
		s.mediaAssets[i] = asset
		return asset, true
	}
	return models.MediaAsset{}, false
}

func (s *LocalStore) DeleteMedia(mediaID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, asset := range s.mediaAssets {
		if asset.ID != mediaID {
			continue
		}
		s.mediaAssets = append(s.mediaAssets[:i], s.mediaAssets[i+1:]...)
		return true
	}
	return false
}

func (s *LocalStore) Achievements() []models.Achievement {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]models.Achievement(nil), s.achievements...)
}

func (s *LocalStore) FindAchievement(achievementID string) (models.Achievement, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, achievement := range s.achievements {
		if achievement.ID == achievementID {
			return achievement, true
		}
	}
	return models.Achievement{}, false
}

func (s *LocalStore) CreateAchievement(input models.CreateAchievementInput) models.Achievement {
	s.mu.Lock()
	defer s.mu.Unlock()
	achievement := models.Achievement{
		ID:          newLocalUUID("achievement", len(s.achievements)+1),
		Code:        input.Code,
		Title:       input.Title,
		Description: input.Description,
		BadgeURL:    input.BadgeURL,
	}
	s.achievements = append([]models.Achievement{achievement}, s.achievements...)
	return achievement
}

func (s *LocalStore) UpdateAchievement(achievementID string, input models.UpdateAchievementInput) (models.Achievement, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, achievement := range s.achievements {
		if achievement.ID != achievementID {
			continue
		}
		if input.Code != nil && *input.Code != "" {
			achievement.Code = *input.Code
		}
		if input.Title != nil && *input.Title != "" {
			achievement.Title = *input.Title
		}
		if input.Description != nil {
			achievement.Description = *input.Description
		}
		if input.BadgeURL != nil {
			achievement.BadgeURL = *input.BadgeURL
		}
		s.achievements[i] = achievement
		for j, childAchievement := range s.childAchievements {
			if childAchievement.AchievementID == achievement.ID {
				childAchievement.Achievement = achievement
				s.childAchievements[j] = childAchievement
			}
		}
		return achievement, true
	}
	return models.Achievement{}, false
}

func (s *LocalStore) DeleteAchievement(achievementID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, achievement := range s.achievements {
		if achievement.ID != achievementID {
			continue
		}
		s.achievements = append(s.achievements[:i], s.achievements[i+1:]...)
		filtered := s.childAchievements[:0]
		for _, childAchievement := range s.childAchievements {
			if childAchievement.AchievementID != achievementID {
				filtered = append(filtered, childAchievement)
			}
		}
		s.childAchievements = append([]models.ChildAchievement(nil), filtered...)
		return true
	}
	return false
}

func (s *LocalStore) ChildAchievements(childID string) []models.ChildAchievement {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]models.ChildAchievement, 0)
	for _, item := range s.childAchievements {
		if childID == "" || item.ChildID == childID {
			items = append(items, item)
		}
	}
	return items
}

func (s *LocalStore) GrantAchievement(childID string, achievement models.Achievement) models.ChildAchievement {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range s.childAchievements {
		if item.ChildID == childID && item.AchievementID == achievement.ID {
			return item
		}
	}
	item := models.ChildAchievement{
		ID:            newLocalUUID("child-achievement", len(s.childAchievements)+1),
		ChildID:       childID,
		AchievementID: achievement.ID,
		AwardedAt:     time.Now().UTC().Format(time.RFC3339),
		Achievement:   achievement,
	}
	s.childAchievements = append([]models.ChildAchievement{item}, s.childAchievements...)
	return item
}

func (s *LocalStore) RevokeAchievement(childID string, achievementID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, item := range s.childAchievements {
		if item.ChildID == childID && item.AchievementID == achievementID {
			s.childAchievements = append(s.childAchievements[:i], s.childAchievements[i+1:]...)
			return true
		}
	}
	return false
}

func (s *LocalStore) resolveTrackReferenceLocked(trackID string, trackSlug string) (string, string) {
	for _, track := range s.tracks {
		if trackID != "" && track.ID == trackID {
			return track.ID, track.Slug
		}
		if trackSlug != "" && track.Slug == trackSlug {
			return track.ID, track.Slug
		}
	}
	return trackID, trackSlug
}

func stringPtr(value string) *string {
	return &value
}

func stringPtrValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func newLocalUUID(prefix string, serial int) string {
	seed := time.Now().UnixNano() + int64(serial)
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", seed&0xffffffff, seed&0xffff, len(prefix), serial, seed&0xffffffffffff)
}
