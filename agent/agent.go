package agent

import (
	"context"
	"fmt"
	"my-agent/ratheeshkumar25/models"
	"my-agent/ratheeshkumar25/tools"
	"strings"
	"time"
)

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
You are a code assistant. The following is a short index of the repository (truncated to fit).
If asked to modify files, provide a clear patch in the response or return the new file content and the target path.

Repository index:
%s

User prompt:
%s
`, index, prompt))

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	out, err := a.Model.Generate(ctx, system)
	if err != nil {
		return "", err
	}

	return out, nil
}
