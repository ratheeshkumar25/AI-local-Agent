package agent

import (
	"context"
	"fmt"
	"my-agent/ratheeshkumar25/models"
	"my-agent/ratheeshkumar25/tools"
	"strings"
	"time"
)

// formatClaudeStyle formats the response to be more like Claude: structured, helpful, with sections if applicable.
func formatClaudeStyle(response string) string {
	// If response already has structure (e.g., code blocks, lists), keep it
	if strings.Contains(response, "```") || strings.Contains(response, "- ") {
		return response
	}

	// Simple formatting: Add a header and ensure helpful tone
	formatted := "Here's my response:\n\n" + response

	// If it's a code-related response, suggest next steps
	if strings.Contains(strings.ToLower(response), "code") || strings.Contains(strings.ToLower(response), "file") {
		formatted += "\n\nIf you need me to apply this change or modify it, let me know!"
	}

	return formatted
}

// Agent wires model + tools to provide higher-level behaviors.
type Agent struct {
	Model models.Model
	Tools *tools.Toolset
}

func NewAgent(m models.Model, t *tools.Toolset) *Agent {
	return &Agent{
		Model: m,
		Tools: t,
	}
}

// ChatWithRepo builds a concise index from the repo and sends a prompt to the model
// Returns model output as string.
func (a *Agent) ChatWithRepo(repoPath string, prompt string) (string, error) {
	// Build a limited index to stay within token limits.
	index, err := a.Tools.RepoIndexer.Execute(repoPath)
	if err != nil {
		return "", err
	}

	// Trim index to a reasonable size (e.g., last N bytes)
	maxBytes := 200_000 // ~200KB, tune as needed
	if len(index) > maxBytes {
		index = index[len(index)-maxBytes:]
	}

	// Construct system prompt that tells the model how to behave and details about tools.
	system := strings.TrimSpace(fmt.Sprintf(`
You are a code assistant. Respond concisely and helpfully, similar to Claude AI.
First, provide a brief plan of what you intend to do to address the user's request.
Then, if you need to provide a code patch, put it in a code block with the file path as the first line (e.g., `+"```go:handler.go\n...```"+`).
The following is a short index of the repository (truncated to fit).

Repository index:
%s

User prompt:
%s
`, index, prompt))

	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second) // Increased timeout for Ollama
	defer cancel()

	out, err := a.Model.Generate(ctx, system)
	if err != nil {
		return "", err
	}

	// Format response in Claude-like style: Add structure if not present
	formatted := formatClaudeStyle(out)
	return formatted, nil
}
