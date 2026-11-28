package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// Supabase keeps the legacy Supabase Storage path (REST upload to a
// public bucket) so existing deployments keep working unchanged.
type Supabase struct {
	base, key, bucket string
	client            *http.Client
}

// NewSupabase validates the base URL and builds the store.
func NewSupabase(base, key, bucket string) (*Supabase, error) {
	u, err := url.Parse(base)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, fmt.Errorf("storage: invalid supabase url: must be https")
	}
	return &Supabase{base: base, key: key, bucket: bucket, client: http.DefaultClient}, nil
}

// Put uploads bytes to the bucket and returns the public object URL.
// The base URL comes from server-side config (never user input).
func (s *Supabase) Put(_ context.Context, key, contentType string, data []byte) (string, error) {
	uploadURL := s.base + "/storage/v1/object/" + s.bucket + "/" + key

	req, err := http.NewRequest(http.MethodPut, uploadURL, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+s.key)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("x-upsert", "true")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("storage: supabase upload %d: %s", resp.StatusCode, string(body))
	}
	return s.base + "/storage/v1/object/public/" + s.bucket + "/" + key, nil
}
