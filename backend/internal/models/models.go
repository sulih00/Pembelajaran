package models

type Parent struct {
	ID       string `json:"id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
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
}

type Exercise struct {
	ID         string `json:"id"`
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

type CreateMediaAssetInput struct {
	ChildID           string `json:"child_id"`
	ExerciseAttemptID string `json:"exercise_attempt_id"`
	AssetType         string `json:"asset_type"`
	StorageKey        string `json:"storage_key"`
	PublicURL         string `json:"public_url"`
	MimeType          string `json:"mime_type"`
}
