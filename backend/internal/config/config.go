// Package config loads application configuration from environment
// variables with sensible development defaults (12-factor style).
package config

import (
	"os"
	"strconv"

	"github.com/dulizhan/gocart/internal/storage"
)

// Config holds all runtime configuration.
type Config struct {
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	DBDriver   string // mysql | postgres
	DBSSLMode  string // postgres sslmode (require recommended for Supabase)
	ServerPort int
	JWTSecret  string
	UploadDir  string
	Mode       string

	// Supabase Storage (optional). When set, admin image uploads go to
	// Supabase Storage instead of the local uploads/ directory.
	SupabaseURL        string
	SupabaseServiceKey string
	SupabaseBucket     string

	// Object storage selection: STORAGE_DRIVER=local|s3|supabase.
	// Unset → supabase if SUPABASE_URL is configured, else local disk.
	StorageDriver string
	S3Endpoint    string // any S3-compatible host (AWS/OSS/COS/R2/MinIO)
	S3Region      string
	S3Bucket      string
	S3AccessKey   string
	S3SecretKey   string
	S3PublicBase  string // optional CDN/custom base for public object URLs
	S3PathStyle   bool   // true for MinIO / path-style addressing

	// Communication layer (all optional):
	// SMTP sends new-lead alerts and AI replies; LLM powers the
	// auto-responder; unset = features quietly off, storefront unaffected.
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPass     string
	SMTPFrom     string
	LeadNotifyTo string // inbox that receives new-lead alerts

	LLMBaseURL string // OpenAI-compatible, e.g. https://api.deepseek.com/v1
	LLMAPIKey  string
	LLMModel   string
}

func env(key string, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

// Load reads configuration; every field has a working default so
// `go run ./cmd/server` works out of the box against local MySQL.
func Load() Config {
	return Config{
		DBHost:     env("DB_HOST", "127.0.0.1"),
		DBPort:     envInt("DB_PORT", 3306),
		DBUser:     env("DB_USER", "root"),
		DBPassword: env("DB_PASSWORD", ""),
		DBName:     env("DB_NAME", "gocart"),
		DBDriver:   env("DB_DRIVER", "mysql"),
		DBSSLMode:  env("DB_SSLMODE", "require"),
		ServerPort: envInt("SERVER_PORT", 8080),
		JWTSecret:  env("JWT_SECRET", "gocart-dev-secret-change-me"),
		UploadDir:  env("UPLOAD_DIR", "./uploads"),
		Mode:       env("GIN_MODE", "debug"),

		SupabaseURL:        env("SUPABASE_URL", ""),
		SupabaseServiceKey: env("SUPABASE_SERVICE_KEY", ""),
		SupabaseBucket:     env("SUPABASE_BUCKET", "gocart"),

		StorageDriver: env("STORAGE_DRIVER", ""),
		S3Endpoint:    env("S3_ENDPOINT", ""),
		S3Region:      env("S3_REGION", ""),
		S3Bucket:      env("S3_BUCKET", ""),
		S3AccessKey:   env("S3_ACCESS_KEY", ""),
		S3SecretKey:   env("S3_SECRET_KEY", ""),
		S3PublicBase:  env("S3_PUBLIC_BASE", ""),
		S3PathStyle:   env("S3_PATH_STYLE", "") == "1" || env("S3_PATH_STYLE", "") == "true",

		SMTPHost:     env("SMTP_HOST", ""),
		SMTPPort:     envInt("SMTP_PORT", 587),
		SMTPUser:     env("SMTP_USER", ""),
		SMTPPass:     env("SMTP_PASS", ""),
		SMTPFrom:     env("SMTP_FROM", ""),
		LeadNotifyTo: env("LEAD_NOTIFY_TO", ""),

		LLMBaseURL: env("LLM_BASE_URL", ""),
		LLMAPIKey:  env("LLM_API_KEY", ""),
		LLMModel:   env("LLM_MODEL", ""),
	}
}

// Storage maps app config onto the storage package config. Kept as a
// method so wiring code builds a Store from cfg in one call.
func (c Config) Storage() storage.Config {
	return storage.Config{
		Driver:         c.StorageDriver,
		UploadDir:      c.UploadDir,
		S3Endpoint:     c.S3Endpoint,
		S3Region:       c.S3Region,
		S3Bucket:       c.S3Bucket,
		S3AccessKey:    c.S3AccessKey,
		S3SecretKey:    c.S3SecretKey,
		S3UsePathStyle: c.S3PathStyle,
		S3PublicBase:   c.S3PublicBase,
		SupabaseURL:    c.SupabaseURL,
		SupabaseKey:    c.SupabaseServiceKey,
		SupabaseBucket: c.SupabaseBucket,
	}
}
