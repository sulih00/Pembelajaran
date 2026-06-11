package http

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/example/playlab-paud/backend/internal/repository/postgres"
	"github.com/example/playlab-paud/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	router      *gin.Engine
	db          *pgxpool.Pool
	catalog     *service.CatalogService
	parents     *service.ParentService
	attempts    *service.AttemptService
	media       *service.MediaService
	mediaMu     sync.RWMutex
	mediaAssets map[string]MediaRecord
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

func NewServer(db *pgxpool.Pool) *Server {
	router := gin.Default()
	var childrenRepo *postgres.ChildrenRepository
	var attemptsRepo *postgres.AttemptsRepository
	var dashboardRepo *postgres.DashboardRepository
	var mediaRepo *postgres.MediaRepository
	if db != nil {
		childrenRepo = postgres.NewChildrenRepository(db)
		attemptsRepo = postgres.NewAttemptsRepository(db)
		dashboardRepo = postgres.NewDashboardRepository(db)
		mediaRepo = postgres.NewMediaRepository(db)
	}
	server := &Server{
		router:      router,
		db:          db,
		catalog:     service.NewCatalogService(),
		parents:     service.NewParentService(childrenRepo, dashboardRepo),
		attempts:    service.NewAttemptService(attemptsRepo),
		media:       service.NewMediaService(mediaRepo),
		mediaAssets: map[string]MediaRecord{},
	}

	server.registerStatic()
	server.registerRoutes()

	return server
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
