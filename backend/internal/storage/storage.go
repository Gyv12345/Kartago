// Package storage abstracts binary object persistence for admin image
// uploads. One interface, three backends:
//
//	Local    — the uploads/ directory, served by the Go process at /uploads
//	S3       — any S3-compatible service (AWS S3, Aliyun OSS, Tencent COS,
//	           Cloudflare R2, MinIO...) via minio-go
//	Supabase — Supabase Storage REST (legacy path, kept for existing deploys)
//
// Select with STORAGE_DRIVER=local|s3|supabase. When the variable is unset
// the factory keeps legacy behavior: Supabase if SUPABASE_URL is set,
// otherwise local disk.
package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// Store persists an object and returns the URL (or absolute path) the
// storefront uses to read it back. Keys are slash-separated relative
// paths such as "catalog/20260101120000-123.png".
type Store interface {
	Put(ctx context.Context, key, contentType string, data []byte) (string, error)
}

// Config carries backend selection and credentials.
type Config struct {
	Driver    string // local | s3 | supabase ("" = auto-detect)
	UploadDir string // local: base directory

	S3Endpoint     string // e.g. https://oss-cn-hangzhou.aliyuncs.com or http://127.0.0.1:9000
	S3Region       string
	S3Bucket       string
	S3AccessKey    string
	S3SecretKey    string
	S3UsePathStyle bool   // true for MinIO / path-style buckets
	S3PublicBase   string // optional public base (CDN/custom domain); empty = virtual-host URL

	SupabaseURL string
	SupabaseKey string
	SupabaseBucket string
}

// New builds the Store described by cfg, validating the combination.
func New(cfg Config) (Store, error) {
	driver := cfg.Driver
	if driver == "" {
		if cfg.SupabaseURL != "" && cfg.SupabaseKey != "" {
			driver = "supabase" // legacy deployments configured via SUPABASE_*
		} else {
			driver = "local"
		}
	}
	switch driver {
	case "local":
		return NewLocal(cfg.UploadDir)
	case "s3":
		return NewS3(cfg)
	case "supabase":
		return NewSupabase(cfg.SupabaseURL, cfg.SupabaseKey, cfg.SupabaseBucket)
	default:
		return nil, fmt.Errorf("storage: unknown driver %q (want local|s3|supabase)", driver)
	}
}

// Local keeps objects under baseDir; URL is the /uploads/<key> path the
// Go process serves (r.Static("/uploads", UploadDir)).
type Local struct {
	baseDir string
}

// NewLocal creates the local-disk store rooted at baseDir.
func NewLocal(baseDir string) (*Local, error) {
	if baseDir == "" {
		return nil, fmt.Errorf("storage: local driver needs UploadDir")
	}
	return &Local{baseDir: baseDir}, nil
}

// Put writes the object to baseDir/<key>.
func (l *Local) Put(_ context.Context, key, _ string, data []byte) (string, error) {
	dst := filepath.Join(l.baseDir, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return "", fmt.Errorf("storage: local mkdir: %w", err)
	}
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		return "", fmt.Errorf("storage: local write: %w", err)
	}
	return "/uploads/" + key, nil
}
