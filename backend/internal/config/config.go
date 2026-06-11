package config

import (
	"log"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                string
	DatabaseURL         string
	SupabaseURL         string
	SupabaseAnonKey     string
	SupabaseServiceKey  string
	JWTSecret           string
	R2AccountID         string
	R2AccessKeyID       string
	R2SecretAccessKey   string
	R2Bucket            string
	FrontendURL         string
}

func Load() (Config, error) {
	// Coba load .env dari root project (../), lalu dari current dir (./)
	rootEnv := filepath.Join("..", ".env")
	if err := godotenv.Load(rootEnv); err != nil {
		// Fallback: coba load dari current directory
		if err := godotenv.Load(".env"); err != nil {
			log.Println("[config] Tidak ada file .env ditemukan, menggunakan environment variables sistem")
		}
	}

	cfg := Config{
		Port:                getEnv("PORT", "8080"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		SupabaseURL:         os.Getenv("SUPABASE_URL"),
		SupabaseAnonKey:     os.Getenv("SUPABASE_ANON_KEY"),
		SupabaseServiceKey:  os.Getenv("SUPABASE_SERVICE_ROLE_KEY"),
		JWTSecret:           os.Getenv("JWT_SECRET"),
		R2AccountID:         os.Getenv("R2_ACCOUNT_ID"),
		R2AccessKeyID:       os.Getenv("R2_ACCESS_KEY_ID"),
		R2SecretAccessKey:   os.Getenv("R2_SECRET_ACCESS_KEY"),
		R2Bucket:            getEnv("R2_BUCKET", "playlab-assets"),
		FrontendURL:         getEnv("FRONTEND_URL", "http://localhost:3000"),
	}

	return cfg, nil
}

func getEnv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
