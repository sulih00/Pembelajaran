package main

import (
	"context"
	"log"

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
	if cfg.DatabaseURL != "" {
		dbPool, err = database.NewPool(context.Background(), cfg.DatabaseURL)
		if err != nil {
			http.LogDatabaseWarning(err)
		}
	}
	if dbPool != nil {
		defer dbPool.Close()
	}

	server := http.NewServer(dbPool)

	log.Printf("PlayLab backend listening on :%s", cfg.Port)
	if err := server.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
