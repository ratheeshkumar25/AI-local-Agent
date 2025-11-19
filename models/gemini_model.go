package models

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// GeminiModel makes a POST to a configured Gemini-like endpoint (you can run a proxy).
// This implementation is generic: set GEMINI_API_URL to your endpoint that accepts
// POST {"prompt":"..."} and returns JSON {"response":"..."} or plain text.
//
// This design avoids a hard dependency on specific SDKs, making it easier to
// integrate with your environment (proxy, local adapter, or direct SDK wrapper).
type GeminiModel struct {
	URL    string
	Client *http.Client
}

func NewGeminiModel() (*GeminiModel, error) {
	url := os.Getenv("GEMINI_API_URL")
	if url == "" {
		return nil, errors.New("GEMINI_API_URL not configured. Set it to a proxy or SDK HTTP wrapper for Gemini.")
	}
	return &GeminiModel{
		URL:    url,
		Client: &http.Client{Timeout: 60 * time.Second},
	}, nil
}

// Generate sends the prompt to the Gemini-like endpoint and returns the response.
func (g *GeminiModel) Generate(ctx context.Context, prompt string) (string, error) {
	payload := map[string]string{"prompt": prompt}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", g.URL, bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	// If your proxy requires an API key, it can read GOOGLE_API_KEY or similar.

	resp, err := g.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("gemini proxy error: %s", string(bodyBytes))
	}

	// decode JSON if possible {"response":"..."}
	var raw map[string]interface{}
	dec := json.NewDecoder(resp.Body)
	if err := dec.Decode(&raw); err == nil {
		if r, ok := raw["response"].(string); ok {
			return r, nil
		}
	}

	// else return text
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if len(data) == 0 {
		return "", errors.New("empty response from gemini proxy")
	}
	return string(data), nil
}
