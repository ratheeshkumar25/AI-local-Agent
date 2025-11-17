package tools

import (
	"fmt"
	"io/fs"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// FileReader reads files
type FileReaderTool struct{}

func (f *FileReaderTool) Execute(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// FileWriter writes files (creates dirs if needed)
type FileWriterTool struct{}

func (f *FileWriterTool) ExecuteToPath(path string, content string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}

// DirectoryLister lists directory entries (non-recursive)
type DirectoryListerTool struct{}

func (d *DirectoryListerTool) Execute(path string) (string, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return "", err
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return strings.Join(out, "\n"), nil
}

// FileSearch searches files containing keyword (recursively)
type FileSearchTool struct{}

func (f *FileSearchTool) Execute(root string, keyword string) (string, error) {
	var matches []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		// skip large files by extension
		if strings.HasSuffix(path, ".png") || strings.HasSuffix(path, ".jpg") || strings.HasSuffix(path, ".zip") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil // ignore unreadable
		}
		if strings.Contains(string(b), keyword) {
			matches = append(matches, path)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return strings.Join(matches, "\n"), nil
}

// RepoIndexer collects a lightweight textual summary of source files for the repo.
// It reads source files and returns a concatenated string of 'path + content'.
// You may want to extend this to build embeddings or use a smarter summarizer.
type RepoIndexerTool struct {
	// fileExtensions to include; default common code extensions
	FileExtensions []string
}

func (r *RepoIndexerTool) Execute(root string) (string, error) {
	if r.FileExtensions == nil {
		r.FileExtensions = []string{".go", ".py", ".js", ".ts", ".java", ".rs", ".cpp", ".c", ".html", ".css"}
	}
	var out []string
	err := filepath.Walk(root, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		for _, ext := range r.FileExtensions {
			if strings.HasSuffix(path, ext) {
				// read file (but limit size)
				b, err := ioutil.ReadFile(path)
				if err != nil {
					return nil
				}
				content := string(b)
				if len(content) > 50_000 {
					content = content[:50_000] // truncate large files
				}
				out = append(out, fmt.Sprintf("FILE: %s\n----\n%s\n", path, content))
				break
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return strings.Join(out, "\n"), nil
}

// GitStatus runs `git status --porcelain`
type GitStatusTool struct{}

func (g *GitStatusTool) Execute(repoPath string) (string, error) {
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = repoPath
	b, err := cmd.CombinedOutput()
	if err != nil {
		// still return output if present
		return string(b), fmt.Errorf("git status error: %v - output: %s", err, string(b))
	}
	return string(b), nil
}

// Toolset bundles tools for easy consumption
type Toolset struct {
	FileReader    *FileReaderTool
	FileWriter    *FileWriterTool
	DirectoryList *DirectoryListerTool
	FileSearch    *FileSearchTool
	RepoIndexer   *RepoIndexerTool
	GitStatus     *GitStatusTool
}

func NewToolset() *Toolset {
	return &Toolset{
		FileReader:    &FileReaderTool{},
		FileWriter:    &FileWriterTool{},
		DirectoryList: &DirectoryListerTool{},
		FileSearch:    &FileSearchTool{},
		RepoIndexer:   &RepoIndexerTool{},
		GitStatus:     &GitStatusTool{},
	}
}
