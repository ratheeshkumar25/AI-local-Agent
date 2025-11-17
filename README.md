# myagent

Claude-like local CLI agent that can switch between Gemini (via configurable HTTP proxy) and DeepSeek (local via Ollama), open and index a repository, read/write files, search, check git status, and perform basic code edits using LLM prompts.

## Features
- Switchable model backend: `--model=gemini` or `--model=deepseek`
- Repo indexing (collects code files into a context window)
- File read / write / search / git status tools
- Chat mode: send prompt plus repo context to model and receive response
- Ollama (DeepSeek) support out-of-the-box via `http://localhost:11434/api/generate`
- Gemini support via `GEMINI_API_URL` environment variable (configure a proxy or SDK endpoint)

## Quick start

1. Ensure Go is installed (1.20+ recommended).
2. If using DeepSeek (local), install and run Ollama and a DeepSeek model:
   - `ollama pull deepseek-coder`
   - `ollama server` (or run according to your Ollama setup)
3. Set environment variables:
   - `export GOOGLE_API_KEY="..."` (if your Gemini proxy needs it)
   - `export GEMINI_API_URL="https://your-gemini-proxy.example.com/v1/generate"` (optional)
4. Build and run:
   ```bash
   go mod tidy
   go build -o myagent ./...
   ./myagent --help
   ./myagent chat --model=deepseek --repo=/path/to/repo --prompt="Explain main.go"
   ./myagent index --repo=/path/to/repo --out=index.txt
   ./myagent read --path=path/to/file.go
   ./myagent write --path=path/to/file.go --content-file=changes.patch
   ./myagent search --repo=/path/to/repo --keyword=auth
   ./myagent gitstatus --repo=/path/to/repo
   ```