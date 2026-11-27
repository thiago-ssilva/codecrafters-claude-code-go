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

type AgentOption func(*Agent)

type Config struct {
	Client *openai.Client
	Skills *skills.Catalog
	Tools  *tools.Registry
	Model  string
}

func New(client *openai.Client, model string, options ...AgentOption) *Agent {
	a := &Agent{client: client, model: model}
	for _, opt := range options {
		opt(a)
	}
	return a
}

func WithTools(tools *tools.Registry) AgentOption {
	return func(a *Agent) {
		a.tools = tools
	}
}

func WithSkills(skills *skills.Catalog) AgentOption {
	return func(a *Agent) {
		a.skills = skills
	}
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
			Tools:    a.toOpenAITools(),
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

func (a *Agent) initialMessages(firstPrompt string) ([]openai.ChatCompletionMessageParamUnion, error) {
	if a.skills == nil {
		return []openai.ChatCompletionMessageParamUnion{openai.UserMessage(firstPrompt)}, nil
	}
	prompts, err := a.skills.Resolve(firstPrompt)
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

func (a *Agent) toOpenAITools() []openai.ChatCompletionToolUnionParam {
	if a.tools == nil {
		return nil
	}
	definitions := a.tools.Definitions()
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
