package models

import "time"

type Parent struct {
	ID       string `json:"id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
}

type ParentProfileUpdateInput struct {
	FullName *string `json:"full_name"`
	Email    *string `json:"email"`
}

type ParentCredential struct {
	Parent
	PasswordHash string
}

type AuthTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

type Child struct {
	ID            string `json:"id"`
	ParentID      string `json:"parent_id"`
	FullName      string `json:"full_name"`
	BirthDate     string `json:"birth_date"`
	LearningLevel int    `json:"learning_level"`
	AvatarURL     string `json:"avatar_url,omitempty"`
}

type LearningTrack struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Description string `json:"description"`
	IsActive    bool   `json:"is_active"`
}

type Exercise struct {
	ID         string `json:"id"`
	TrackID    string `json:"track_id,omitempty"`
	TrackSlug  string `json:"track_slug"`
	Title      string `json:"title"`
	Difficulty int    `json:"difficulty"`
	Kind       string `json:"kind"`
}

type ExerciseAttempt struct {
	ID              string  `json:"id"`
	ChildID         string  `json:"child_id"`
	ExerciseID      string  `json:"exercise_id"`
	Score           float64 `json:"score"`
	StarsEarned     int     `json:"stars_earned"`
	DurationSeconds int     `json:"duration_seconds"`
	Status          string  `json:"status"`
}

type Achievement struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Title       string `json:"title"`
	Description string `json:"description"`
	BadgeURL    string `json:"badge_url,omitempty"`
}

type ChildAchievement struct {
	ID            string      `json:"id"`
	ChildID       string      `json:"child_id"`
	AchievementID string      `json:"achievement_id"`
	AwardedAt     string      `json:"awarded_at"`
	Achievement   Achievement `json:"achievement"`
}

type MediaAsset struct {
	ID                string `json:"id"`
	AssetType         string `json:"asset_type"`
	PublicURL         string `json:"public_url"`
	MimeType          string `json:"mime_type"`
	StorageKey        string `json:"storage_key,omitempty"`
	ChildID           string `json:"child_id,omitempty"`
	ExerciseAttemptID string `json:"exercise_attempt_id,omitempty"`
}

type DashboardSummary struct {
	ChildID          string `json:"child_id"`
	StarsToday       int    `json:"stars_today"`
	DurationMinutes  int    `json:"duration_minutes"`
	CompletedLessons int    `json:"completed_lessons"`
	CurrentLevel     int    `json:"current_level"`
}

type CreateChildInput struct {
	ParentID      string `json:"parent_id"`
	FullName      string `json:"full_name"`
	BirthDate     string `json:"birth_date"`
	LearningLevel int    `json:"learning_level"`
	AvatarURL     string `json:"avatar_url"`
}

type UpdateChildInput struct {
	FullName      string  `json:"full_name"`
	BirthDate     string  `json:"birth_date"`
	LearningLevel *int    `json:"learning_level"`
	AvatarURL     *string `json:"avatar_url"`
}

type CreateTrackInput struct {
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Description string `json:"description"`
	IsActive    *bool  `json:"is_active"`
}

type UpdateTrackInput struct {
	Slug        *string `json:"slug"`
	Title       *string `json:"title"`
	Category    *string `json:"category"`
	Description *string `json:"description"`
	IsActive    *bool   `json:"is_active"`
}

type CreateExerciseInput struct {
	TrackID    string `json:"track_id"`
	TrackSlug  string `json:"track_slug"`
	Title      string `json:"title"`
	Difficulty int    `json:"difficulty"`
	Kind       string `json:"kind"`
}

type UpdateExerciseInput struct {
	TrackID    *string `json:"track_id"`
	TrackSlug  *string `json:"track_slug"`
	Title      *string `json:"title"`
	Difficulty *int    `json:"difficulty"`
	Kind       *string `json:"kind"`
}

type CreateAttemptInput struct {
	ChildID         string  `json:"child_id"`
	ExerciseID      string  `json:"exercise_id"`
	Score           float64 `json:"score"`
	StarsEarned     int     `json:"stars_earned"`
	DurationSeconds int     `json:"duration_seconds"`
	Completed       bool    `json:"completed"`
}

type CompleteAttemptInput struct {
	Score           *float64 `json:"score"`
	StarsEarned     *int     `json:"stars_earned"`
	DurationSeconds *int     `json:"duration_seconds"`
	CompletedAt     string   `json:"completed_at"`
}

type UpdateAttemptInput struct {
	ExerciseID      *string  `json:"exercise_id"`
	Score           *float64 `json:"score"`
	StarsEarned     *int     `json:"stars_earned"`
	DurationSeconds *int     `json:"duration_seconds"`
	Status          *string  `json:"status"`
}

type CreateMediaAssetInput struct {
	ChildID           string `json:"child_id"`
	ExerciseAttemptID string `json:"exercise_attempt_id"`
	AssetType         string `json:"asset_type"`
	StorageKey        string `json:"storage_key"`
	PublicURL         string `json:"public_url"`
	MimeType          string `json:"mime_type"`
}

type UpdateMediaAssetInput struct {
	ChildID           *string `json:"child_id"`
	ExerciseAttemptID *string `json:"exercise_attempt_id"`
	AssetType         *string `json:"asset_type"`
	StorageKey        *string `json:"storage_key"`
	PublicURL         *string `json:"public_url"`
	MimeType          *string `json:"mime_type"`
}

type CreateAchievementInput struct {
	Code        string `json:"code"`
	Title       string `json:"title"`
	Description string `json:"description"`
	BadgeURL    string `json:"badge_url"`
}

type UpdateAchievementInput struct {
	Code        *string `json:"code"`
	Title       *string `json:"title"`
	Description *string `json:"description"`
	BadgeURL    *string `json:"badge_url"`
}

type GrantAchievementInput struct {
	AchievementID string `json:"achievement_id"`
}

type RegisterParentInput struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginParentInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RefreshTokenInput struct {
	RefreshToken string `json:"refresh_token"`
}

type LogoutInput struct {
	RefreshToken string `json:"refresh_token"`
}

type ParentSession struct {
	ID               string
	ParentID         string
	RefreshTokenHash string
	ExpiresAt        time.Time
}

type AccessTokenClaims struct {
	ParentID string `json:"parent_id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Expires  int64  `json:"exp"`
	IssuedAt int64  `json:"iat"`
}
