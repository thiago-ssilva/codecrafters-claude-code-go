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

func New(client *openai.Client, skills *skills.Catalog, tools *tools.Registry, model string) *Agent {
	return &Agent{
		client: client,
		skills: skills,
		tools:  tools,
		model:  model,
	}
}

func (a *Agent) Run(ctx context.Context, prompt string) (string, error) {
	var messages []openai.ChatCompletionMessageParamUnion

	if a.skills != nil {
		messages = append(messages, openai.SystemMessage(a.skills.Describe()))
		prompts, err := a.skills.Resolve(prompt)
		if err != nil {
			return "", err
		}

		for _, m := range prompts {
			messages = append(messages, openai.UserMessage(m))
		}
	} else {
		messages = append(messages, openai.UserMessage(prompt))
	}

	for {
		resp, err := a.client.Chat.Completions.New(ctx,
			openai.ChatCompletionNewParams{
				Model:    a.model,
				Messages: messages,
				Tools:    toOpenAITools(a.tools.Definitions()),
			},
		)
		if err != nil {
			return "", err
		}

		if len(resp.Choices) == 0 {
			return "", errors.New("Invalid response format")
		}

		message := resp.Choices[0].Message

		messages = append(messages, message.ToParam())

		if len(message.ToolCalls) == 0 {
			return message.Content, nil
		}

		for _, tool := range message.ToolCalls {
			resp, err := a.tools.Call(tool.Function.Name, tool.Function.Arguments)
			if err != nil {
				resp = fmt.Sprintf("%s\nTool error: %v", resp, err)
			}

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
