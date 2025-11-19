# MyAgent - Local AI Coding Agent

MyAgent is a local AI-powered coding assistant that helps with repository analysis, code generation, and file operations.

## Features

- **Multi-Model Support**: Switch between different AI models (DeepSeek, Gemini, Ollama-based models).
- **Agent Switching**: Easily switch models during runtime using commands.
- **Claude-like Responses**: Structured, helpful response formatting.
- **Repository Indexing**: Analyzes your codebase for context-aware assistance.
- **File Operations**: Read, write, and search files directly.
- **Git Integration**: Check repository status.

## Usage

### Basic Commands

- `myagent`: Auto mode - detects repo and prompts for input.
- `myagent chat [flags]`: Chat with repo indexing (type `/switch <model>` to switch agents).
- `myagent switch <model>`: Switch to a different model (e.g., gemini, deepseek-api).
- `myagent read --path=<file>`: Read a file.
- `myagent write --path=<file> --content-file=<file>`: Write content to a file.
- `myagent search --repo=<path> --keyword=<term>`: Search for keywords in repo.
- `myagent gitstatus --repo=<path>`: Get git status.

### Flags

- `--model=<deepseek|deepseek-api|gemini|local-chat>`: Specify model (default: deepseek).
- `--repo=<path>`: Path to repository (default: current directory).
- `--prompt="..."`: Prompt to send (interactive if not provided).

### Switching Agents

You can switch models at any time:

- Via command: `myagent switch gemini`
- In chat mode: Type `/switch gemini` in your prompt.

## Installation

1. Ensure Go is installed.
2. Clone the repository.
3. Run `go build -o myagent cmd/main.go`.
4. (Optional) Set environment variables for API keys (e.g., `DEEPSEEK_API_KEY`, `GEMINI_API_KEY`).

## Docker

A Dockerfile is provided in `cmd/Dockerfile` for containerized deployment.

## Contributing

Contributions are welcome! Please ensure code follows Go best practices.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
