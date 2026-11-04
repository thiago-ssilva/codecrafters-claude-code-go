package tools

import (
	"encoding/json"

	"github.com/codecrafters-io/claude-code-starter-go/app/skills"
)

type skillArgs struct {
	Name string `json:"name"`
	Args string `json:"args"`
}

type Skill struct {
	catalog *skills.Catalog
}

func NewSkill(catalog *skills.Catalog) *Skill {
	return &Skill{catalog: catalog}
}

func (Skill) Definition() Definition {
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

func (s Skill) Call(rawArgs string) (string, error) {
	var args skillArgs
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return "", err
	}

	return s.catalog.Invoke(args.Name, args.Args)
}
