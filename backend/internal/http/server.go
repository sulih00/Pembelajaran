package http

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/example/playlab-paud/backend/internal/repository/postgres"
	"github.com/example/playlab-paud/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	router       *gin.Engine
	db           *pgxpool.Pool
	catalog      *service.CatalogService
	auth         *service.AuthService
	parents      *service.ParentService
	attempts     *service.AttemptService
	media        *service.MediaService
	achievements *service.AchievementService
	mediaMu      sync.RWMutex
	mediaAssets  map[string]MediaRecord
}

type MediaRecord struct {
	ID              string
	AssetType       string
	PublicURL       string
	MimeType        string
	StorageKey      string
	ChildID         string
	ExerciseAttempt string
}

func NewServer(db *pgxpool.Pool, jwtSecret string, allowedOrigins ...string) *Server {
	router := gin.Default()
	localStore := service.NewLocalStore()
	var childrenRepo service.ChildrenRepository
	var attemptsRepo service.AttemptsRepository
	var catalogRepo service.CatalogRepository
	var dashboardRepo service.DashboardRepository
	var mediaRepo service.MediaRepository
	var authRepo service.AuthRepository
	var parentRepo service.ParentProfileRepository
	var achievementRepo service.AchievementRepository
	if db != nil {
		childrenRepo = postgres.NewChildrenRepository(db)
		attemptsRepo = postgres.NewAttemptsRepository(db)
		catalogRepo = postgres.NewCatalogRepository(db)
		dashboardRepo = postgres.NewDashboardRepository(db)
		mediaRepo = postgres.NewMediaRepository(db)
		authRepository := postgres.NewAuthRepository(db)
		authRepo = authRepository
		parentRepo = authRepository
		achievementRepo = postgres.NewAchievementRepository(db)
	}
	server := &Server{
		router:       router,
		db:           db,
		catalog:      service.NewCatalogService(catalogRepo, localStore),
		auth:         service.NewAuthService(authRepo, localStore, jwtSecret),
		parents:      service.NewParentService(parentRepo, childrenRepo, dashboardRepo, localStore),
		attempts:     service.NewAttemptService(attemptsRepo, localStore),
		media:        service.NewMediaService(mediaRepo, localStore),
		achievements: service.NewAchievementService(achievementRepo, localStore),
		mediaAssets:  map[string]MediaRecord{},
	}

	server.registerMiddleware(allowedOrigins)
	server.registerStatic()
	server.registerRoutes()

	return server
}

func (s *Server) registerMiddleware(allowedOrigins []string) {
	normalized := normalizeAllowedOrigins(allowedOrigins)

	s.router.Use(func(c *gin.Context) {
		origin := strings.TrimSpace(c.GetHeader("Origin"))
		if origin != "" && isOriginAllowed(origin, normalized) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, Origin")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			c.Header("Vary", "Origin")
		}

		if c.Request.Method == http.MethodOptions {
			c.Status(http.StatusNoContent)
			c.Abort()
			return
		}

		c.Next()
	})
}

func (s *Server) registerStatic() {
	uploadsDir := filepath.Join(".", "tmp_uploads")
	if err := os.MkdirAll(uploadsDir, 0o755); err != nil {
		log.Printf("cannot create uploads dir: %v", err)
	}

	s.router.Static("/uploads", uploadsDir)
}

func (s *Server) Run(addr string) error {
	return s.router.Run(addr)
}

func (s *Server) healthHandler(c *gin.Context) {
	response := gin.H{
		"status":  "ok",
		"service": "playlab-backend",
	}

	if s.db == nil {
		response["database"] = "not_configured"
		c.JSON(http.StatusOK, response)
		return
	}

	if err := pingDB(c.Request.Context(), s.db); err != nil {
		response["database"] = "down"
		response["database_error"] = err.Error()
		c.JSON(http.StatusServiceUnavailable, response)
		return
	}

	response["database"] = "up"
	c.JSON(http.StatusOK, response)
}

func (s *Server) healthDBHandler(c *gin.Context) {
	if s.db == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "error",
			"error":  "database pool is not configured",
		})
		return
	}

	if err := pingDB(c.Request.Context(), s.db); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}

	var currentTime time.Time
	if err := s.db.QueryRow(c.Request.Context(), "select now()").Scan(&currentTime); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "ok",
		"database": "up",
		"time":     currentTime.UTC().Format(time.RFC3339),
	})
}

func pingDB(parent context.Context, db *pgxpool.Pool) error {
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()

	return db.Ping(ctx)
}

func LogDatabaseWarning(err error) {
	log.Printf("database disabled: %v", err)
}

func (s *Server) saveMediaRecord(record MediaRecord) {
	s.mediaMu.Lock()
	defer s.mediaMu.Unlock()

	s.mediaAssets[record.ID] = record
}

func (s *Server) findMediaRecord(id string) (MediaRecord, bool) {
	s.mediaMu.RLock()
	defer s.mediaMu.RUnlock()

	record, ok := s.mediaAssets[id]
	return record, ok
}

func (m MediaRecord) toAsset() map[string]string {
	return map[string]string{
		"id":                  m.ID,
		"asset_type":          m.AssetType,
		"public_url":          m.PublicURL,
		"mime_type":           m.MimeType,
		"storage_key":         m.StorageKey,
		"child_id":            m.ChildID,
		"exercise_attempt_id": m.ExerciseAttempt,
	}
}

func normalizeAllowedOrigins(origins []string) []string {
	fallbacks := []string{
		"http://localhost:3000",
		"http://127.0.0.1:3000",
		"http://localhost:3001",
		"http://127.0.0.1:3001",
		"http://localhost:8080",
		"http://127.0.0.1:8080",
	}

	seen := map[string]struct{}{}
	normalized := make([]string, 0, len(origins)+len(fallbacks))

	for _, candidate := range append(origins, fallbacks...) {
		for _, part := range strings.Split(candidate, ",") {
			origin := strings.TrimSpace(part)
			if origin == "" {
				continue
			}
			if _, ok := seen[origin]; ok {
				continue
			}

			seen[origin] = struct{}{}
			normalized = append(normalized, origin)
		}
	}

	return normalized
}

func isOriginAllowed(origin string, allowed []string) bool {
	for _, candidate := range allowed {
		if candidate == origin {
			return true
		}
	}

	return false
}
