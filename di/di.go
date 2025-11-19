package di

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"my-agent/ratheeshkumar25/agent"
	"my-agent/ratheeshkumar25/models"
	"my-agent/ratheeshkumar25/tools"

	"github.com/fatih/color"
)

func usage() {
	fmt.Println(`myagent — local AI coding agent

Usage:
  myagent                        Auto mode: detects repo, asks for prompt
  myagent chat [flags]           Chat with repo indexing
  myagent read --path=<file>
  myagent write --path=<file> --content-file=<file>
  myagent search --repo=<path> --keyword=<term>
  myagent gitstatus --repo=<path>

Flags:
  --model=<deepseek|deepseek-api|gemini>   Default: deepseek
  --repo=<path>       Path to repo (default: current directory)
  --prompt="..."      Prompt to send (if missing → interactive input)
`)
	os.Exit(1)
}

func Init() {

	// AUTO MODE (user runs only: myagent)
	if len(os.Args) == 1 {
		runAutoChat()
		return
	}

	cmd := os.Args[1]

	// Flags
	fs := flag.NewFlagSet("myagent", flag.ExitOnError)

	modelFlag := fs.String("model", "deepseek", "Model to use: deepseek | deepseek-api | gemini")
	repoFlag := fs.String("repo", ".", "Path to repo")
	pathFlag := fs.String("path", "", "File path")
	promptFlag := fs.String("prompt", "", "Prompt to send")
	keywordFlag := fs.String("keyword", "", "Search keyword")
	contentFileFlag := fs.String("content-file", "", "File containing replacement content")

	if len(os.Args) > 2 {
		fs.Parse(os.Args[2:])
	}

	fmt.Println("🧠 Initializing myagent with model:", *modelFlag)

	mdl, err := models.LoadModel(*modelFlag)
	if err != nil {
		log.Fatalf("failed to load model: %v", err)
	}

	toolset := tools.NewToolset()
	ag := agent.NewAgent(mdl, toolset)

	switch strings.ToLower(cmd) {

	case "chat":
		runChat(ag, *repoFlag, *promptFlag, mdl)

	case "switch":
		if len(os.Args) < 3 {
			log.Fatalf("switch requires a model name, e.g., myagent switch gemini")
		}
		newModel := os.Args[2]
		fmt.Printf("🔄 Switching to model: %s\n", newModel)
		newMdl, err := models.LoadModel(newModel)
		if err != nil {
			log.Fatalf("failed to switch model: %v", err)
		}
		ag = agent.NewAgent(newMdl, toolset)
		fmt.Println("✔ Switched successfully. You can now use 'chat' or other commands with the new model.")

	case "read":
		if *pathFlag == "" {
			log.Fatalf("read requires --path")
		}
		out, err := toolset.FileReader.Execute(*pathFlag)
		if err != nil {
			log.Fatalf("read failed: %v", err)
		}
		fmt.Println(out)

	case "write":
		if *pathFlag == "" || *contentFileFlag == "" {
			log.Fatalf("write requires --path and --content-file")
		}
		content, _ := os.ReadFile(*contentFileFlag)
		if err := toolset.FileWriter.ExecuteToPath(*pathFlag, string(content)); err != nil {
			log.Fatalf("write failed: %v", err)
		}
		fmt.Println("✔ File written.")

	case "search":
		if *keywordFlag == "" {
			log.Fatalf("search requires --keyword")
		}
		out, err := toolset.FileSearch.Execute(*repoFlag, *keywordFlag)
		if err != nil {
			log.Fatalf("search failed: %v", err)
		}
		fmt.Println(out)

	case "gitstatus":
		out, err := toolset.GitStatus.Execute(*repoFlag)
		if err != nil {
			log.Fatalf("git status failed: %v", err)
		}
		fmt.Println(out)

	default:
		usage()
	}
}

// AUTO MODE
func runAutoChat() {
	cyan := color.New(color.FgCyan).SprintFunc()
	bold := color.New(color.Bold).SprintFunc()

	cwd, _ := os.Getwd()
	fmt.Printf("%s Using repo: %s\n", bold("📁 Repo:"), cyan(cwd))
	fmt.Println(bold("🤖 Enter prompt:"))

	prompt := readPromptInteractive()
	if prompt == "" {
		fmt.Println("No prompt given.")
		return
	}

	mdl, _ := models.LoadModel("deepseek")
	t := tools.NewToolset()
	ag := agent.NewAgent(mdl, t)

	resp, err := ag.ChatWithRepo(".", prompt)
	if err != nil {
		log.Fatalf("chat failed: %v", err)
	}

	fmt.Println(color.GreenString("\n🟢 AI Response:\n"))
	fmt.Println(resp)

	askPatchAutoApply(resp)
}

// CHAT MODE
func runChat(ag *agent.Agent, repo string, prompt string, mdl models.Model) {
	for {
		if prompt == "" {
			fmt.Println("🤖 Enter prompt (type /switch <model> to switch agents, /exit to quit):")
			prompt = readPromptInteractive()
		}

		if prompt == "/exit" {
			fmt.Println("Goodbye!")
			return
		}

		// Check for switch command
		if strings.HasPrefix(prompt, "/switch ") {
			newModel := strings.TrimSpace(strings.TrimPrefix(prompt, "/switch "))
			fmt.Printf("🔄 Switching to model: %s\n", newModel)
			newMdl, err := models.LoadModel(newModel)
			if err != nil {
				fmt.Printf("❌ Failed to switch model: %v\n", err)
				prompt = ""
				continue
			}
			ag = agent.NewAgent(newMdl, ag.Tools)
			fmt.Println("✔ Switched successfully. Continue chatting with the new model.")
			prompt = ""
			continue
		}

		resp, err := ag.ChatWithRepo(repo, prompt)
		if err != nil {
			log.Fatalf("chat failed: %v", err)
		}

		fmt.Println("===== AI Response =====")
		fmt.Println(resp)

		askPatchAutoApply(resp)
		prompt = "" // Reset for next iteration
	}
}

// CLAUDE-STYLE INPUT
// ENTER sends message
// SHIFT+ENTER gives newline
func readPromptInteractive() string {
	fmt.Println("(Press ENTER to send, Shift+ENTER for newline)")

	reader := bufio.NewReader(os.Stdin)
	var lines []string

	for {
		text, _ := reader.ReadString('\n')
		text = strings.ReplaceAll(text, "\r", "")

		trim := strings.TrimSpace(text)

		// ENTER on empty second line → stop
		if trim == "" && len(lines) > 0 {
			break
		}

		lines = append(lines, text)

		// Single-line prompt: ENTER submits
		if len(lines) == 1 && trim != "" {
			break
		}
	}

	return strings.TrimSpace(strings.Join(lines, ""))
}

// PATCH APPLY
func askPatchAutoApply(resp string) {
	if !strings.Contains(resp, "```") {
		return
	}

	y := color.New(color.FgYellow).SprintFunc()
	fmt.Print(y("\n💡 Detected code block. Apply patch? (y/n): "))

	reader := bufio.NewReader(os.Stdin)
	ans, _ := reader.ReadString('\n')

	if strings.TrimSpace(ans) != "y" {
		return
	}

	file := extractFilePath(resp)
	content := extractPatchContent(resp)

	if file == "" || content == "" {
		fmt.Println("❌ Could not extract file/patch.")
		return
	}

	os.WriteFile(file, []byte(content), 0644)
	fmt.Println("✔ Patch applied.")
	// Do not exit; allow continued interaction
}

func extractFilePath(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, ".go") {
			return strings.TrimSpace(strings.Split(line, " ")[0])
		}
	}
	return ""
}

func extractPatchContent(text string) string {
	start := strings.Index(text, "```")
	end := strings.LastIndex(text, "```")
	if start == -1 || end == -1 || end <= start {
		return ""
	}
	return text[start+3 : end]
}
