package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/codecrafters-io/claude-code-starter-go/app/skills"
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

	for {
		resp, err := client.Chat.Completions.New(context.Background(),
			openai.ChatCompletionNewParams{
				Model:    model,
				Messages: messages,
				Tools: []openai.ChatCompletionToolUnionParam{
					openai.ChatCompletionFunctionTool(openai.FunctionDefinitionParam{
						Name:        "Read",
						Description: openai.String("Read and return the contents of a file"),
						Parameters: openai.FunctionParameters{
							"type": "object",
							"properties": map[string]any{
								"file_path": map[string]any{
									"type":        "string",
									"description": "The path to the file to read",
								},
							},
							"required": []string{"file_path"},
						},
					}),
					openai.ChatCompletionFunctionTool(openai.FunctionDefinitionParam{
						Name:        "Write",
						Description: openai.String("Write content to a file"),
						Parameters: openai.FunctionParameters{
							"type": "object",
							"properties": map[string]any{
								"file_path": map[string]any{
									"type":        "string",
									"description": "The path to the file to write to",
								},

								"content": map[string]any{
									"type":        "string",
									"description": "The content to write to the file",
								},
							},
							"required": []string{"file_path", "content"},
						},
					}),
					openai.ChatCompletionFunctionTool(openai.FunctionDefinitionParam{
						Name:        "Bash",
						Description: openai.String("Execute a shell command"),
						Parameters: openai.FunctionParameters{
							"type": "object",
							"properties": map[string]any{
								"command": map[string]any{
									"type":        "string",
									"description": "The command to execute",
								},
							},
							"required": []string{"command"},
						},
					}),
				},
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
			resp, err := execTool(tool)
			if err != nil {
				panic(err)
			}

			openai.ToolMessage(resp, tool.ID)

			messages = append(messages, openai.ToolMessage(resp, tool.ID))
		}
	}
}

func execTool(tool openai.ChatCompletionMessageToolCallUnion) (string, error) {
	fn := tool.Function

	switch fn.Name {
	case "Read":
		return execRead(fn.Arguments)
	case "Write":
		return execWrite(fn.Arguments)
	case "Bash":
		return execBash(fn.Arguments)
	default:
		return "", errors.New("invalid tool")
	}
}

func execRead(arguments string) (string, error) {
	var readArgs struct {
		FilePath string `json:"file_path"`
	}

	if err := json.Unmarshal([]byte(arguments), &readArgs); err != nil {
		return "", err
	}

	data, err := os.ReadFile(readArgs.FilePath)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

func execWrite(arguments string) (string, error) {
	var writeArgs struct {
		FilePath string `json:"file_path"`
		Content  string `json:"content"`
	}

	if err := json.Unmarshal([]byte(arguments), &writeArgs); err != nil {
		return "", err
	}

	err := os.WriteFile(writeArgs.FilePath, []byte(writeArgs.Content), 0o644)
	if err != nil {
		return "", err
	}

	return "OK", nil
}

func execBash(arguments string) (string, error) {
	var bashArgs struct {
		Command string `json:"command"`
	}

	if err := json.Unmarshal([]byte(arguments), &bashArgs); err != nil {
		return "", err
	}

	cmd := exec.Command("sh", "-c", bashArgs.Command)
	out, err := cmd.CombinedOutput()

	return string(out), err
}
