package agent

import (
	"context"
	"errors"
	"fmt"

	"github.com/codecrafters-io/claude-code-starter-go/app/skills"
	"github.com/codecrafters-io/claude-code-starter-go/app/tools"
	"github.com/openai/openai-go/v3"
)

type Agent struct {
	client *openai.Client
	skills *skills.Catalog
	tools  *tools.Registry
	model  string
}

// Config contains the dependencies and model used by an agent.
type Config struct {
	Client *openai.Client
	// Skills is optional. Nil disables skill preparation.
	Skills *skills.Catalog
	Tools  *tools.Registry
	Model  string
}

func New(cfg Config) *Agent {
	return &Agent{client: cfg.Client, skills: cfg.Skills, tools: cfg.Tools, model: cfg.Model}
}

func (a *Agent) Run(ctx context.Context, prompt string) (string, error) {
	messages, err := a.initialMessages(prompt)
	if err != nil {
		return "", err
	}

	for {
		completion, err := a.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
			Model:    a.model,
			Messages: messages,
			Tools:    toOpenAITools(a.tools.Definitions()),
		})
		if err != nil {
			return "", err
		}
		if len(completion.Choices) == 0 {
			return "", errors.New("model returned no choices")
		}

		message := completion.Choices[0].Message
		messages = append(messages, message.ToParam())
		if len(message.ToolCalls) == 0 {
			return message.Content, nil
		}
		messages = append(messages, a.executeTools(ctx, message.ToolCalls)...)
	}
}

func (a *Agent) initialMessages(prompt string) ([]openai.ChatCompletionMessageParamUnion, error) {
	if a.skills == nil {
		return []openai.ChatCompletionMessageParamUnion{openai.UserMessage(prompt)}, nil
	}
	prompts, err := a.skills.Resolve(prompt)
	if err != nil {
		return nil, err
	}
	messages := []openai.ChatCompletionMessageParamUnion{openai.SystemMessage(a.skills.Describe())}
	for _, prompt := range prompts {
		messages = append(messages, openai.UserMessage(prompt))
	}
	return messages, nil
}

func (a *Agent) executeTools(ctx context.Context, calls []openai.ChatCompletionMessageToolCallUnion) []openai.ChatCompletionMessageParamUnion {
	messages := make([]openai.ChatCompletionMessageParamUnion, 0, len(calls))
	for _, call := range calls {
		result, err := a.tools.Call(ctx, call.Function.Name, call.Function.Arguments)
		if err != nil {
			result = fmt.Sprintf("%s\nTool error: %v", result, err)
		}
		messages = append(messages, openai.ToolMessage(result, call.ID))
	}
	return messages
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
