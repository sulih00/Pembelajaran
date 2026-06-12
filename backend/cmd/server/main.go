package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/example/playlab-paud/backend/internal/config"
	"github.com/example/playlab-paud/backend/internal/database"
	"github.com/example/playlab-paud/backend/internal/http"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	var dbPool = (*pgxpool.Pool)(nil)
	if cfg.HasDatabase() {
		dbCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		dbPool, err = database.NewPool(dbCtx, cfg.DatabaseURL)
		if err != nil {
			http.LogDatabaseWarning(err)
		} else if err := initializeDatabase(dbCtx, dbPool, cfg); err != nil {
			log.Printf("database initialization failed: %v", err)
			dbPool.Close()
			dbPool = nil
		}
	}
	if dbPool != nil {
		defer dbPool.Close()
	} else {
		log.Printf("PlayLab backend running with local fallback store; database is disabled")
	}

	server := http.NewServer(dbPool, cfg.JWTSecret, cfg.FrontendURL)

	log.Printf("PlayLab backend listening on :%s", cfg.Port)
	if err := server.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}

func initializeDatabase(ctx context.Context, dbPool *pgxpool.Pool, cfg config.Config) error {
	if !cfg.AutoMigrate {
		return nil
	}

	migrationsDir, err := resolveBackendPath("db", "migrations")
	if err != nil {
		return err
	}
	if err := database.ApplySQLDir(ctx, dbPool, migrationsDir); err != nil {
		return err
	}

	if !cfg.SeedDatabase {
		return nil
	}

	seedsDir, err := resolveBackendPath("db", "seeds")
	if err != nil {
		return err
	}
	return database.ApplySQLDir(ctx, dbPool, seedsDir)
}

func resolveBackendPath(parts ...string) (string, error) {
	candidates := []string{
		filepath.Join(parts...),
		filepath.Join("backend", filepath.Join(parts...)),
		filepath.Join("..", "..", filepath.Join(parts...)),
		filepath.Join("..", "..", "..", "backend", filepath.Join(parts...)),
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}

	return "", os.ErrNotExist
}
