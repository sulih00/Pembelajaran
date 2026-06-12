package http

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/example/playlab-paud/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Server) registerRoutes() {
	v1 := s.router.Group("/api/v1")
	{
		v1.GET("/health", s.healthHandler)
		v1.GET("/health/db", s.healthDBHandler)

		auth := v1.Group("/auth")
		{
			auth.POST("/register-parent", s.registerParent)
			auth.POST("/login-parent", s.loginParent)
			auth.POST("/refresh", s.refreshToken)
			auth.POST("/logout", s.logout)
		}

		v1.GET("/learning/tracks", s.listTracks)
		v1.GET("/learning/tracks/:slug", s.getTrack)
		v1.GET("/learning/tracks/:slug/exercises", s.listTrackExercises)
		v1.GET("/learning/exercises/:exerciseId", s.getExercise)

		parent := v1.Group("/")
		parent.Use(s.requireParentAuth)
		{
			parent.GET("/parent/profile", s.getParentProfile)
			parent.PATCH("/parent/profile", s.updateParentProfile)

			parent.GET("/children", s.listChildren)
			parent.POST("/children", s.createChild)
			parent.GET("/children/:childId", s.getChild)
			parent.PATCH("/children/:childId", s.updateChild)
			parent.DELETE("/children/:childId", s.deleteChild)

			parent.POST("/learning/tracks", s.createTrack)
			parent.PATCH("/learning/tracks/:slug", s.updateTrack)
			parent.DELETE("/learning/tracks/:slug", s.deleteTrack)
			parent.POST("/learning/exercises", s.createExercise)
			parent.PATCH("/learning/exercises/:exerciseId", s.updateExercise)
			parent.DELETE("/learning/exercises/:exerciseId", s.deleteExercise)

			parent.POST("/exercise-attempts", s.createAttempt)
			parent.GET("/exercise-attempts/:attemptId", s.getAttempt)
			parent.PATCH("/exercise-attempts/:attemptId", s.updateAttempt)
			parent.POST("/exercise-attempts/:attemptId/complete", s.completeAttempt)
			parent.DELETE("/exercise-attempts/:attemptId", s.deleteAttempt)
			parent.GET("/children/:childId/exercise-attempts", s.listAttempts)

			parent.POST("/media", s.createMedia)
			parent.POST("/media/upload", s.uploadMedia)
			parent.GET("/media/:mediaId", s.getMedia)
			parent.PATCH("/media/:mediaId", s.updateMedia)
			parent.DELETE("/media/:mediaId", s.deleteMedia)
			parent.GET("/children/:childId/media", s.listChildMedia)

			parent.GET("/achievements", s.listAchievementCatalog)
			parent.POST("/achievements", s.createAchievement)
			parent.GET("/achievements/:achievementId", s.getAchievement)
			parent.PATCH("/achievements/:achievementId", s.updateAchievement)
			parent.DELETE("/achievements/:achievementId", s.deleteAchievement)
			parent.GET("/children/:childId/achievements", s.listAchievements)
			parent.POST("/children/:childId/achievements/grant", s.grantAchievement)
			parent.DELETE("/children/:childId/achievements/:achievementId", s.revokeAchievement)

			parent.GET("/parent-dashboard/summary", s.dashboardSummary)
			parent.GET("/parent-dashboard/activities", s.dashboardActivities)
			parent.GET("/parent-dashboard/recommendations", s.dashboardRecommendations)
		}
	}
}

func (s *Server) registerParent(c *gin.Context) {
	var input models.RegisterParentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if input.FullName == "" || input.Email == "" || input.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "full_name, email, and password are required"})
		return
	}

	parent, err := s.auth.RegisterParent(c.Request.Context(), input)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Parent registered successfully.",
		"parent":  parent,
	})
}

func (s *Server) loginParent(c *gin.Context) {
	var input models.LoginParentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if input.Email == "" || input.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and password are required"})
		return
	}

	parent, tokens, err := s.auth.LoginParent(c.Request.Context(), input)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
		"token_type":    tokens.TokenType,
		"expires_in":    tokens.ExpiresIn,
		"parent":        parent,
	})
}

func (s *Server) refreshToken(c *gin.Context) {
	var input models.RefreshTokenInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if input.RefreshToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "refresh_token is required"})
		return
	}

	tokens, err := s.auth.RefreshToken(c.Request.Context(), input.RefreshToken)
	if err != nil {
		if errors.Is(err, service.ErrInvalidRefreshToken) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
		"token_type":    tokens.TokenType,
		"expires_in":    tokens.ExpiresIn,
	})
}

func (s *Server) logout(c *gin.Context) {
	var input models.LogoutInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if input.RefreshToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "refresh_token is required"})
		return
	}

	if err := s.auth.Logout(c.Request.Context(), input.RefreshToken); err != nil {
		if errors.Is(err, service.ErrInvalidRefreshToken) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Session revoked."})
}

func (s *Server) getParentProfile(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	profile, err := s.parents.Profile(c.Request.Context(), parent.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, profile)
}

func (s *Server) updateParentProfile(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	var input models.ParentProfileUpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	profile, err := s.parents.UpdateProfile(c.Request.Context(), parent.ID, input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, profile)
}

func (s *Server) listChildren(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	children, err := s.parents.Children(c.Request.Context(), parent.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"children": children})
}

func (s *Server) createChild(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	var input models.CreateChildInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	input.ParentID = parent.ID
	if input.FullName == "" || input.BirthDate == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "full_name and birth_date are required"})
		return
	}

	child, err := s.parents.CreateChild(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, child)
}

func (s *Server) getChild(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	child, err := s.parents.ChildByID(c.Request.Context(), parent.ID, c.Param("childId"))
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "child not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, child)
}

func (s *Server) updateChild(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	var input models.UpdateChildInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	child, err := s.parents.UpdateChild(c.Request.Context(), parent.ID, c.Param("childId"), input)
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "child not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, child)
}

func (s *Server) deleteChild(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	if err := s.parents.DeleteChild(c.Request.Context(), parent.ID, c.Param("childId")); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "child not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (s *Server) listTracks(c *gin.Context) {
	tracks, err := s.catalog.Tracks(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tracks": tracks})
}

func (s *Server) getTrack(c *gin.Context) {
	track, err := s.catalog.TrackBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "track not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, track)
}

func (s *Server) listTrackExercises(c *gin.Context) {
	exercises, err := s.catalog.ExercisesByTrack(c.Request.Context(), c.Param("slug"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"exercises": exercises})
}

func (s *Server) createTrack(c *gin.Context) {
	var input models.CreateTrackInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if input.Slug == "" || input.Title == "" || input.Category == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "slug, title, and category are required"})
		return
	}

	track, err := s.catalog.CreateTrack(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, track)
}

func (s *Server) updateTrack(c *gin.Context) {
	var input models.UpdateTrackInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	track, err := s.catalog.UpdateTrack(c.Request.Context(), c.Param("slug"), input)
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "track not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, track)
}

func (s *Server) deleteTrack(c *gin.Context) {
	if err := s.catalog.DeleteTrack(c.Request.Context(), c.Param("slug")); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "track not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) getExercise(c *gin.Context) {
	exercise, err := s.catalog.ExerciseByID(c.Request.Context(), c.Param("exerciseId"))
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "exercise not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, exercise)
}

func (s *Server) createExercise(c *gin.Context) {
	var input models.CreateExerciseInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if (input.TrackID == "" && input.TrackSlug == "") || input.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "track_id or track_slug, and title are required"})
		return
	}

	exercise, err := s.catalog.CreateExercise(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, exercise)
}

func (s *Server) updateExercise(c *gin.Context) {
	var input models.UpdateExerciseInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	exercise, err := s.catalog.UpdateExercise(c.Request.Context(), c.Param("exerciseId"), input)
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "exercise not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, exercise)
}

func (s *Server) deleteExercise(c *gin.Context) {
	if err := s.catalog.DeleteExercise(c.Request.Context(), c.Param("exerciseId")); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "exercise not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) createAttempt(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	var input models.CreateAttemptInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if input.ChildID == "" || input.ExerciseID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "child_id and exercise_id are required"})
		return
	}

	attempt, err := s.attempts.Create(c.Request.Context(), parent.ID, input)
	if err != nil {
		if errors.Is(err, service.ErrInvalidAccessToken) || errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "child not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, attempt)
}

func (s *Server) getAttempt(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	attempt, err := s.attempts.AttemptByID(c.Request.Context(), parent.ID, c.Param("attemptId"))
	if err != nil {
		if errors.Is(err, service.ErrInvalidAccessToken) || err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "attempt not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, attempt)
}

func (s *Server) updateAttempt(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	var input models.UpdateAttemptInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	attempt, err := s.attempts.Update(c.Request.Context(), parent.ID, c.Param("attemptId"), input)
	if err != nil {
		if errors.Is(err, service.ErrInvalidAccessToken) || err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "attempt not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, attempt)
}

func (s *Server) completeAttempt(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	var input models.CompleteAttemptInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	attempt, err := s.attempts.Complete(c.Request.Context(), parent.ID, c.Param("attemptId"), input)
	if err != nil {
		if errors.Is(err, service.ErrInvalidAccessToken) || errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "attempt not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, attempt)
}

func (s *Server) listAttempts(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	childID := c.Param("childId")
	if _, err := s.parents.ChildByID(c.Request.Context(), parent.ID, childID); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "child not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	attempts, err := s.attempts.Attempts(c.Request.Context(), parent.ID, childID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"attempts": attempts})
}

func (s *Server) deleteAttempt(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	if err := s.attempts.Delete(c.Request.Context(), parent.ID, c.Param("attemptId")); err != nil {
		if errors.Is(err, service.ErrInvalidAccessToken) || err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "attempt not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) createMedia(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	var input models.CreateMediaAssetInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if input.ChildID == "" || input.AssetType == "" || input.StorageKey == "" || input.PublicURL == "" || input.MimeType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "child_id, asset_type, storage_key, public_url, and mime_type are required"})
		return
	}

	asset, err := s.media.Create(c.Request.Context(), parent.ID, input)
	if err != nil {
		if errors.Is(err, service.ErrInvalidAccessToken) || err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "child or attempt not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, asset)
}

func (s *Server) uploadMedia(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	defer file.Close()

	mediaID := newMediaID()
	ext := filepath.Ext(fileHeader.Filename)
	if ext == "" {
		ext = ".png"
	}

	filename := fmt.Sprintf("%s%s", mediaID, ext)
	uploadsDir := filepath.Join(".", "tmp_uploads")
	if err := os.MkdirAll(uploadsDir, 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	storageKey := filepath.Join(uploadsDir, filename)
	dst, err := os.Create(storageKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	record := MediaRecord{
		ID:              mediaID,
		AssetType:       defaultString(c.PostForm("asset_type"), "learning-artifact"),
		PublicURL:       fmt.Sprintf("/uploads/%s", filename),
		MimeType:        defaultString(fileHeader.Header.Get("Content-Type"), "application/octet-stream"),
		StorageKey:      storageKey,
		ChildID:         c.PostForm("child_id"),
		ExerciseAttempt: c.PostForm("exercise_attempt_id"),
	}
	s.saveMediaRecord(record)
	asset, persistErr := s.media.Create(c.Request.Context(), parent.ID, models.CreateMediaAssetInput{
		ChildID:           record.ChildID,
		ExerciseAttemptID: record.ExerciseAttempt,
		AssetType:         record.AssetType,
		StorageKey:        record.StorageKey,
		PublicURL:         record.PublicURL,
		MimeType:          record.MimeType,
	})
	if persistErr != nil {
		if errors.Is(persistErr, service.ErrInvalidAccessToken) || errors.Is(persistErr, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "child or attempt not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": persistErr.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Media uploaded and metadata persisted.",
		"asset":   asset,
	})
}

func (s *Server) getMedia(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	if record, found := s.findMediaRecord(c.Param("mediaId")); found {
		if child, err := s.parents.ChildByID(c.Request.Context(), parent.ID, record.ChildID); err == nil && child.ID != "" {
			c.JSON(http.StatusOK, record.toAsset())
			return
		}
	}

	asset, err := s.media.AssetByID(c.Request.Context(), parent.ID, c.Param("mediaId"))
	if err == nil {
		c.JSON(http.StatusOK, asset)
		return
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "media not found"})
}

func (s *Server) updateMedia(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	var input models.UpdateMediaAssetInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	asset, err := s.media.Update(c.Request.Context(), parent.ID, c.Param("mediaId"), input)
	if err != nil {
		if errors.Is(err, service.ErrInvalidAccessToken) || err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "media not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, asset)
}

func (s *Server) deleteMedia(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	if err := s.media.Delete(c.Request.Context(), parent.ID, c.Param("mediaId")); err != nil {
		if errors.Is(err, service.ErrInvalidAccessToken) || err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "media not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) listAchievementCatalog(c *gin.Context) {
	items, err := s.achievements.Achievements(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"achievements": items})
}

func (s *Server) listChildMedia(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	childID := c.Param("childId")
	if _, err := s.parents.ChildByID(c.Request.Context(), parent.ID, childID); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "child not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	assets, err := s.media.AssetsByChild(c.Request.Context(), parent.ID, childID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"assets": assets})
}

func (s *Server) getAchievement(c *gin.Context) {
	item, err := s.achievements.AchievementByID(c.Request.Context(), c.Param("achievementId"))
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "achievement not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (s *Server) createAchievement(c *gin.Context) {
	var input models.CreateAchievementInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if input.Code == "" || input.Title == "" || input.Description == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "code, title, and description are required"})
		return
	}
	item, err := s.achievements.Create(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (s *Server) updateAchievement(c *gin.Context) {
	var input models.UpdateAchievementInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := s.achievements.Update(c.Request.Context(), c.Param("achievementId"), input)
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "achievement not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (s *Server) deleteAchievement(c *gin.Context) {
	if err := s.achievements.Delete(c.Request.Context(), c.Param("achievementId")); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "achievement not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) listAchievements(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	childID := c.Param("childId")
	items, err := s.achievements.ChildAchievements(c.Request.Context(), parent.ID, childID)
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "child not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"achievements": items})
}

func (s *Server) grantAchievement(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	var input models.GrantAchievementInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if input.AchievementID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "achievement_id is required"})
		return
	}

	item, err := s.achievements.Grant(c.Request.Context(), parent.ID, c.Param("childId"), input.AchievementID)
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "child or achievement not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (s *Server) revokeAchievement(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	if err := s.achievements.Revoke(c.Request.Context(), parent.ID, c.Param("childId"), c.Param("achievementId")); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "child achievement not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) dashboardSummary(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	childID := c.Query("child_id")
	if childID == "" {
		childID = s.parents.DefaultChildID(parent.ID)
	}
	if _, err := s.parents.ChildByID(c.Request.Context(), parent.ID, childID); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "child not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	summary, err := s.parents.DashboardSummary(c.Request.Context(), parent.ID, childID)
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "child not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, summary)
}

func (s *Server) dashboardActivities(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	childID := c.Query("child_id")
	if childID == "" {
		childID = s.parents.DefaultChildID(parent.ID)
	}
	if _, err := s.parents.ChildByID(c.Request.Context(), parent.ID, childID); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "child not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	attempts, err := s.attempts.Attempts(c.Request.Context(), parent.ID, childID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"activities": attempts})
}

func (s *Server) dashboardRecommendations(c *gin.Context) {
	parent, ok := authenticatedParent(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "parent session not found"})
		return
	}

	childID := c.Query("child_id")
	if childID == "" {
		childID = s.parents.DefaultChildID(parent.ID)
	}
	if _, err := s.parents.ChildByID(c.Request.Context(), parent.ID, childID); err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "child not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"recommendations": s.parents.Recommendations(parent.ID, childID),
	})
}

func newMediaID() string {
	var buffer [8]byte
	if _, err := rand.Read(buffer[:]); err != nil {
		return fmt.Sprintf("media-%d", time.Now().UnixNano())
	}

	return hex.EncodeToString(buffer[:])
}

func defaultString(value string, fallback string) string {
	if value == "" {
		return fallback
	}

	return value
}
