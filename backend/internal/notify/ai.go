package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// AI holds one OpenAI-compatible chat completion endpoint. Any provider
// works (OpenAI, DeepSeek, GLM, Ark, local vLLM...) as long as it speaks
// POST {base}/chat/completions.
type AI struct {
	BaseURL string // e.g. https://api.openai.com/v1 (no trailing slash)
	Key     string
	Model   string
	Timeout time.Duration
}

// Available reports whether an AI reply can be attempted.
func (c AI) Available() bool {
	return c.BaseURL != "" && c.Key != "" && c.Model != ""
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Chat sends a single-turn completion and returns the assistant text.
func (c AI) Chat(ctx context.Context, system, user string) (string, error) {
	if !c.Available() {
		return "", fmt.Errorf("notify: ai not configured")
	}
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 45 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	payload, err := json.Marshal(map[string]any{
		"model": c.Model,
		"messages": []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
		"temperature": 0.4,
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(c.BaseURL, "/")+"/chat/completions",
		bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("ai request: %w", err)
	}
	defer resp.Body.Close()
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("ai decode %d: %w", resp.StatusCode, err)
	}
	if resp.StatusCode >= 300 {
		msg := "unknown error"
		if out.Error != nil {
			msg = out.Error.Message
		}
		return "", fmt.Errorf("ai %d: %s", resp.StatusCode, msg)
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("ai: empty choices")
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), nil
}
