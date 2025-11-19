package models

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// DeepSeekAPIModel calls the DeepSeek cloud API (API key required).
type DeepSeekAPIModel struct {
	URL    string
	APIKey string
	Client *http.Client
}

// OllamaModel calls a locally running Ollama server for model inference.
type OllamaModel struct {
	Model  string
	URL    string
	Client *http.Client
}

// NewOllamaModel constructs an OllamaModel pointing to the configured URL
// or defaulting to http://localhost:11434/api/generate.
func NewOllamaModel(model string) (*OllamaModel, error) {
	url := os.Getenv("OLLAMA_API_URL")
	if url == "" {
		url = "http://localhost:11434/api/generate"
	}

	return &OllamaModel{
		Model:  model,
		URL:    url,
		Client: &http.Client{Timeout: 180 * time.Second}, // Increased timeout to handle slower responses
	}, nil
}

// NewDeepSeekAPIModel constructs a cloud DeepSeek model client using environment variables.
func NewDeepSeekAPIModel() (*DeepSeekAPIModel, error) {
	url := os.Getenv("DEEPSEEK_API_URL")
	if url == "" {
		url = "https://api.deepseek.com/v1/chat/completions"
	}

	key := os.Getenv("DEEPSEEK_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("DEEPSEEK_API_KEY not set in environment")
	}

	return &DeepSeekAPIModel{
		URL:    url,
		APIKey: key,
		Client: &http.Client{Timeout: 60 * time.Second},
	}, nil
}

// DeepSeekAPIModel.Generate sends a chat-style request to the cloud DeepSeek API.
func (m *DeepSeekAPIModel) Generate(ctx context.Context, prompt string) (string, error) {
	payload := map[string]interface{}{
		"model": "deepseek-chat",
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"temperature": 0.2,
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", m.URL, bytes.NewReader(b))
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+m.APIKey)

	resp, err := m.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("deepseek api request failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)

	// If HTTP error, surface server message
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("deepseek api error: status=%d body=%s", resp.StatusCode, string(bodyBytes))
	}

	// Try to parse standard choice/message shape
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(bodyBytes, &parsed); err == nil {
		if len(parsed.Choices) > 0 && parsed.Choices[0].Message.Content != "" {
			return parsed.Choices[0].Message.Content, nil
		}
	}

	// Fallback: try to parse { "response": "..." }
	var respObj map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &respObj); err == nil {
		if r, ok := respObj["response"].(string); ok && r != "" {
			return r, nil
		}
	}

	// Last resort: return raw body if non-empty
	if len(bodyBytes) > 0 {
		return string(bodyBytes), nil
	}

	return "", errors.New("empty response from deepseek api")
}

// Ollama request/response shapes (simple)
type ollamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	// additional possible fields omitted for brevity
}

type ollamaResponse struct {
	Response string `json:"response"`
}

func (m *OllamaModel) Generate(ctx context.Context, prompt string) (string, error) {
	body := map[string]interface{}{
		"model":  m.Model,
		"prompt": prompt,
		"stream": true,
	}

	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, "POST", m.URL, bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	reader := bufio.NewReader(resp.Body)
	var output strings.Builder

	for {
		raw, err := reader.ReadBytes('\n')
		if err != nil {
			break
		}

		var chunk struct {
			Response string `json:"response"`
			Done     bool   `json:"done"`
		}
		if json.Unmarshal(raw, &chunk) == nil {
			output.WriteString(chunk.Response)
			if chunk.Done {
				break
			}
		}
	}

	return strings.TrimSpace(output.String()), nil
}
