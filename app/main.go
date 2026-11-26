package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/codecrafters-io/claude-code-starter-go/app/agent"
	"github.com/codecrafters-io/claude-code-starter-go/app/lsp"
	"github.com/codecrafters-io/claude-code-starter-go/app/skills"
	"github.com/codecrafters-io/claude-code-starter-go/app/tools"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func main() {
	var prompt string
	flag.StringVar(&prompt, "p", "", "Prompt to send to LLM")
	flag.Parse()

	if prompt == "" {
		panic("Prompt must not be empty")
	}

	apiKey := os.Getenv("OPENROUTER_API_KEY")
	baseUrl := os.Getenv("OPENROUTER_BASE_URL")
	model := os.Getenv("OPENROUTER_MODEL")
	if baseUrl == "" {
		baseUrl = "https://openrouter.ai/api/v1"
	}
	if model == "" {
		model = "anthropic/claude-haiku-4.5"
	}

	if apiKey == "" {
		panic("Env variable OPENROUTER_API_KEY not found")
	}

	lspClient, err := lsp.LSPClientFromEnvironment()
	if err != nil {
		log.Fatalf("error creating lsp client: %v", err)
	}
	client := openai.NewClient(option.WithAPIKey(apiKey), option.WithBaseURL(baseUrl))

	catalog, err := skills.NewCatalog(".claude/skills")
	if err != nil {
		log.Fatal(err)
	}

	fork := func(ctx context.Context, prompt string) (string, error) {
		subTools := tools.NewRegistry(tools.NewRead())
		subagent := agent.New(agent.Config{
			Client: &client,
			Tools:  subTools,
			Model:  model,
		})

		return subagent.Run(ctx, prompt)
	}

	defaultTools := []tools.Tool{
		tools.NewRead(),
		tools.NewBash(),
		tools.NewSkill(catalog, fork),
	}

	var syncer tools.DocumentSyncer

	if lspClient != nil {
		fmt.Fprint(os.Stderr, "LSP client connected\n")
		syncer = lspClient
		defaultTools = append(defaultTools, tools.NewLSP(lspClient))
	}

	defaultTools = append(defaultTools, tools.NewWrite(syncer))

	registry := tools.NewRegistry(defaultTools...)

	runner := agent.New(agent.Config{Client: &client, Skills: catalog, Tools: registry, Model: model})

	resp, err := runner.Run(context.Background(), prompt)
	if err != nil {
		panic(err)
	}

	fmt.Print(resp)
}
