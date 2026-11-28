package storage

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// S3 stores objects in any S3-compatible service through minio-go, which
// covers AWS S3, Aliyun OSS, Tencent COS, Cloudflare R2 and self-hosted
// MinIO with one client — cloud SDKs all speak the same S3 protocol.
type S3 struct {
	client   *minio.Client
	bucket   string
	publicBase string // "" → derive https://<bucket>.<host>/<key>
}

// NewS3 validates config and opens the S3 client.
func NewS3(cfg Config) (*S3, error) {
	if cfg.S3Endpoint == "" || cfg.S3Bucket == "" || cfg.S3AccessKey == "" || cfg.S3SecretKey == "" {
		return nil, fmt.Errorf("storage: s3 driver needs S3_ENDPOINT, S3_BUCKET, S3_ACCESS_KEY, S3_SECRET_KEY")
	}
	client, err := minio.New(cfg.S3Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.S3AccessKey, cfg.S3SecretKey, ""),
		Secure: strings.HasPrefix(cfg.S3Endpoint, "https"),
		Region: cfg.S3Region,
	})
	if err != nil {
		return nil, fmt.Errorf("storage: s3 client: %w", err)
	}
	return &S3{client: client, bucket: cfg.S3Bucket, publicBase: cfg.S3PublicBase}, nil
}

// Put uploads the object and returns its public URL.
func (s *S3) Put(ctx context.Context, key, contentType string, data []byte) (string, error) {
	_, err := s.client.PutObject(ctx, s.bucket, key, strings.NewReader(string(data)),
		int64(len(data)), minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		return "", fmt.Errorf("storage: s3 put: %w", err)
	}
	if s.publicBase != "" {
		return strings.TrimRight(s.publicBase, "/") + "/" + key, nil
	}
	// virtual-host style: https://<bucket>.<host>/<key>
	u, err := url.Parse(s.client.EndpointURL().String())
	if err != nil {
		return "", err
	}
	return "https://" + s.bucket + "." + u.Host + "/" + key, nil
}
