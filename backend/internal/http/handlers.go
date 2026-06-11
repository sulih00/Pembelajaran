package http

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/example/playlab-paud/backend/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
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

		v1.GET("/children", s.listChildren)
		v1.POST("/children", s.createChild)
		v1.GET("/children/:childId", s.getChild)
		v1.PATCH("/children/:childId", s.updateChild)

		v1.GET("/learning/tracks", s.listTracks)
		v1.GET("/learning/tracks/:slug/exercises", s.listTrackExercises)

		v1.POST("/exercise-attempts", s.createAttempt)
		v1.POST("/exercise-attempts/:attemptId/complete", s.completeAttempt)
		v1.GET("/children/:childId/exercise-attempts", s.listAttempts)

		v1.POST("/media/upload", s.uploadMedia)
		v1.GET("/media/:mediaId", s.getMedia)
		v1.GET("/children/:childId/media", s.listChildMedia)

		v1.GET("/children/:childId/achievements", s.listAchievements)
		v1.POST("/children/:childId/achievements/grant", s.grantAchievement)

		v1.GET("/parent-dashboard/summary", s.dashboardSummary)
		v1.GET("/parent-dashboard/activities", s.dashboardActivities)
		v1.GET("/parent-dashboard/recommendations", s.dashboardRecommendations)
	}
}

func (s *Server) registerParent(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{
		"message": "Kerangka registrasi orang tua siap dihubungkan ke Supabase dan JWT.",
	})
}

func (s *Server) loginParent(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"access_token":  "stub-access-token",
		"refresh_token": "stub-refresh-token",
		"parent":        s.parents.Profile(),
	})
}

func (s *Server) refreshToken(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"access_token": "stub-access-token-refreshed"})
}

func (s *Server) logout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Session logout skeleton ready"})
}

func (s *Server) listChildren(c *gin.Context) {
	children, err := s.parents.Children(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"children": children})
}

func (s *Server) createChild(c *gin.Context) {
	var input models.CreateChildInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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
	child, err := s.parents.ChildByID(c.Request.Context(), c.Param("childId"))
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
	var input models.UpdateChildInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	child, err := s.parents.UpdateChild(c.Request.Context(), c.Param("childId"), input)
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

func (s *Server) listTracks(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"tracks": s.catalog.Tracks()})
}

func (s *Server) listTrackExercises(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"exercises": s.catalog.ExercisesByTrack(c.Param("slug"))})
}

func (s *Server) createAttempt(c *gin.Context) {
	var input models.CreateAttemptInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	attempt, err := s.attempts.Create(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, attempt)
}

func (s *Server) completeAttempt(c *gin.Context) {
	var input models.CompleteAttemptInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	attempt, err := s.attempts.Complete(c.Request.Context(), c.Param("attemptId"), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, attempt)
}

func (s *Server) listAttempts(c *gin.Context) {
	attempts, err := s.attempts.Attempts(c.Request.Context(), c.Param("childId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"attempts": attempts})
}

func (s *Server) uploadMedia(c *gin.Context) {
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
		AssetType:       c.PostForm("asset_type"),
		PublicURL:       fmt.Sprintf("/uploads/%s", filename),
		MimeType:        fileHeader.Header.Get("Content-Type"),
		StorageKey:      storageKey,
		ChildID:         c.PostForm("child_id"),
		ExerciseAttempt: c.PostForm("exercise_attempt_id"),
	}
	s.saveMediaRecord(record)
	asset, persistErr := s.media.Create(c.Request.Context(), models.CreateMediaAssetInput{
		ChildID:           record.ChildID,
		ExerciseAttemptID: record.ExerciseAttempt,
		AssetType:         record.AssetType,
		StorageKey:        record.StorageKey,
		PublicURL:         record.PublicURL,
		MimeType:          record.MimeType,
	})
	if persistErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": persistErr.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Media uploaded and metadata persisted.",
		"asset":   asset,
	})
}

func (s *Server) getMedia(c *gin.Context) {
	if record, ok := s.findMediaRecord(c.Param("mediaId")); ok {
		c.JSON(http.StatusOK, record.toAsset())
		return
	}

	for _, asset := range s.attempts.LatestMedia() {
		if asset.ID == c.Param("mediaId") {
			c.JSON(http.StatusOK, asset)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "media not found"})
}

func (s *Server) listAchievements(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"achievements": s.parents.Achievements()})
}

func (s *Server) listChildMedia(c *gin.Context) {
	assets, err := s.media.AssetsByChild(c.Request.Context(), c.Param("childId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"assets": assets})
}

func (s *Server) grantAchievement(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"message": "Kerangka grant achievement siap untuk rule engine reward"})
}

func (s *Server) dashboardSummary(c *gin.Context) {
	childID := c.Query("child_id")
	if childID == "" {
		childID = "child-1"
	}

	summary, err := s.parents.DashboardSummary(c.Request.Context(), childID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, summary)
}

func (s *Server) dashboardActivities(c *gin.Context) {
	childID := c.Query("child_id")
	if childID == "" {
		childID = "child-1"
	}

	attempts, err := s.attempts.Attempts(c.Request.Context(), childID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"activities": attempts})
}

func (s *Server) dashboardRecommendations(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"recommendations": []string{
			"Lanjutkan tracing huruf B dan C",
			"Coba sesi berhitung dengan buah",
			"Putar audio vokal untuk penguatan membaca",
		},
	})
}

func newMediaID() string {
	var buffer [8]byte
	if _, err := rand.Read(buffer[:]); err != nil {
		return fmt.Sprintf("media-%d", time.Now().UnixNano())
	}

	return hex.EncodeToString(buffer[:])
}
