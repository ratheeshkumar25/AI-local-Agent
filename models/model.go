package models

import (
	"context"
	"fmt"
	"strings"
)

// Model is the minimal interface the agent uses.
type Model interface {
	// Generate returns a text completion for the provided prompt.
	Generate(ctx context.Context, prompt string) (string, error)
}

// LoadModel returns a Model implementation for the given name.
func LoadModel(name string) (Model, error) {
	name = strings.ToLower(strings.TrimSpace(name))

	switch name {
	case "gemini":
		return NewGeminiModel()
	case "deepseek-api":
		return NewDeepSeekAPIModel()
	case "deepseek":
		// Local DeepSeek through Ollama
		return NewOllamaModel("deepseek-coder")
	case "local-chat":
		return NewOllamaModel("llama3.1")

	default:
		return nil, fmt.Errorf("unknown model: %s", name)
	}
}
