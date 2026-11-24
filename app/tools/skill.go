package tools

import (
	"context"
	"encoding/json"

	"github.com/codecrafters-io/claude-code-starter-go/app/skills"
)

type skillArgs struct {
	Name string `json:"name"`
	Args string `json:"args"`
}

type forkFn func(ctx context.Context, prompt string) (string, error)

type skillTool struct {
	catalog *skills.Catalog
	fork    forkFn
}

func NewSkill(catalog *skills.Catalog, fork forkFn) *skillTool {
	return &skillTool{catalog: catalog, fork: fork}
}

func (skillTool) Definition() Definition {
	return Definition{
		Name:        "Skill",
		Description: "Load a skill's instructions into the conversation",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name": map[string]any{
					"type":        "string",
					"description": "The name of the skill to use",
				},

				"args": map[string]any{
					"type":        "string",
					"description": "Optional arguments for the skill",
				},
			},
			"required": []string{"name"},
		},
	}
}

func (s skillTool) Call(ctx context.Context, rawArgs string) (string, error) {
	var args skillArgs
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return "", err
	}

	content, err := s.catalog.Invoke(args.Name, args.Args)
	if err != nil {
		return "", err
	}

	if !s.catalog.ShouldFork(args.Name) {
		return content, nil
	}

	return s.fork(ctx, content)
}
