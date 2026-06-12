package config

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port               string
	DatabaseURL        string
	DatabaseHost       string
	DatabasePort       string
	DatabaseUser       string
	DatabasePassword   string
	DatabaseName       string
	DatabaseSSLMode    string
	AutoMigrate        bool
	SeedDatabase       bool
	SupabaseURL        string
	SupabaseAnonKey    string
	SupabaseServiceKey string
	JWTSecret          string
	R2AccountID        string
	R2AccessKeyID      string
	R2SecretAccessKey  string
	R2Bucket           string
	FrontendURL        string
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
		Port:               getEnv("PORT", "8080"),
		DatabaseURL:        stringsTrimSpace(os.Getenv("DATABASE_URL")),
		DatabaseHost:       getEnv("DB_HOST", getEnv("SUPABASE_DB_HOST", "")),
		DatabasePort:       getEnv("DB_PORT", "6543"),
		DatabaseUser:       getEnv("DB_USER", ""),
		DatabasePassword:   os.Getenv("DB_PASSWORD"),
		DatabaseName:       getEnv("DB_NAME", "postgres"),
		DatabaseSSLMode:    getEnv("DB_SSLMODE", "require"),
		AutoMigrate:        getEnvBool("AUTO_MIGRATE", true),
		SeedDatabase:       getEnvBool("SEED_DATABASE", true),
		SupabaseURL:        os.Getenv("SUPABASE_URL"),
		SupabaseAnonKey:    os.Getenv("SUPABASE_ANON_KEY"),
		SupabaseServiceKey: os.Getenv("SUPABASE_SERVICE_ROLE_KEY"),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		R2AccountID:        os.Getenv("R2_ACCOUNT_ID"),
		R2AccessKeyID:      os.Getenv("R2_ACCESS_KEY_ID"),
		R2SecretAccessKey:  os.Getenv("R2_SECRET_ACCESS_KEY"),
		R2Bucket:           getEnv("R2_BUCKET", "playlab-assets"),
		FrontendURL:        getEnv("FRONTEND_URL", "http://localhost:3000"),
	}

	if cfg.DatabaseURL == "" {
		cfg.DatabaseURL = buildDatabaseURL(cfg)
	}

	return cfg, nil
}

func (c Config) HasDatabase() bool {
	return c.DatabaseURL != ""
}

func buildDatabaseURL(cfg Config) string {
	host := stringsTrimSpace(cfg.DatabaseHost)
	password := cfg.DatabasePassword
	databaseName := stringsTrimSpace(cfg.DatabaseName)
	sslMode := stringsTrimSpace(cfg.DatabaseSSLMode)

	if host == "" || password == "" || databaseName == "" {
		return ""
	}

	user := stringsTrimSpace(cfg.DatabaseUser)
	if user == "" {
		user = inferSupabaseUser(cfg.SupabaseURL)
	}
	if user == "" {
		return ""
	}

	query := url.Values{}
	query.Set("sslmode", defaultIfEmpty(sslMode, "require"))

	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?%s",
		url.QueryEscape(user),
		url.QueryEscape(password),
		host,
		defaultIfEmpty(stringsTrimSpace(cfg.DatabasePort), "6543"),
		databaseName,
		query.Encode(),
	)
}

func inferSupabaseUser(supabaseURL string) string {
	parsed, err := url.Parse(stringsTrimSpace(supabaseURL))
	if err != nil {
		return ""
	}

	host := parsed.Hostname()
	if host == "" || !strings.HasSuffix(host, ".supabase.co") {
		return ""
	}

	projectRef := strings.TrimSuffix(host, ".supabase.co")
	if projectRef == "" {
		return ""
	}

	return "postgres." + projectRef
}

func getEnv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	switch value {
	case "1", "true", "TRUE", "yes", "YES", "on", "ON":
		return true
	case "0", "false", "FALSE", "no", "NO", "off", "OFF":
		return false
	default:
		return fallback
	}
}

func defaultIfEmpty(value string, fallback string) string {
	if value != "" {
		return value
	}

	return fallback
}

func stringsTrimSpace(value string) string {
	return strings.TrimSpace(value)
}
