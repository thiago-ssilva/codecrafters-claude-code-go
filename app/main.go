package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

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

	client := openai.NewClient(option.WithAPIKey(apiKey), option.WithBaseURL(baseUrl))

	skills, err := skills.Load(".claude/skills")
	if err != nil {
		panic("error loading skills")
	}
	var sb strings.Builder

	sb.WriteString("You have access to the following skills:\n\n")

	for _, skill := range skills {
		fmt.Fprintf(&sb, "- %s: %s\n", skill.Name, skill.Description)
	}

	if potentialSkill, ok := strings.CutPrefix(prompt, "/"); ok {
		for _, skill := range skills {
			if skill.Name == potentialSkill {
				prompt = skill.Body
				break
			}
		}
	}

	messages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage(sb.String()),
		openai.UserMessage(prompt),
	}

	toolRegistry := tools.NewRegistry(tools.NewRead(), tools.NewWrite(), tools.NewBash())

	for {
		resp, err := client.Chat.Completions.New(context.Background(),
			openai.ChatCompletionNewParams{
				Model:    model,
				Messages: messages,
				Tools:    toOpenAITools(toolRegistry.Definitions()),
			},
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if len(resp.Choices) == 0 {
			panic("No choices in response")
		}

		message := resp.Choices[0].Message

		messages = append(messages, message.ToParam())

		if len(message.ToolCalls) == 0 {
			fmt.Print(message.Content)
			break
		}

		for _, tool := range message.ToolCalls {
			resp, err := toolRegistry.Call(tool.Function.Name, tool.Function.Arguments)
			if err != nil {
				panic(err)
			}

			openai.ToolMessage(resp, tool.ID)

			messages = append(messages, openai.ToolMessage(resp, tool.ID))
		}
	}
}

func toOpenAITools(definitions []tools.Definition) []openai.ChatCompletionToolUnionParam {
	out := make([]openai.ChatCompletionToolUnionParam, len(definitions))

	for i, d := range definitions {
		out[i] = openai.ChatCompletionFunctionTool(openai.FunctionDefinitionParam{
			Name:        d.Name,
			Description: openai.String(d.Description),
			Parameters:  d.Parameters,
		})
	}
	return out
}
