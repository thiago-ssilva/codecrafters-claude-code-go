package tools

import (
	"encoding/json"
	"os/exec"
)

type bashArgs struct {
	Command string `json:"command"`
}
type Bash struct{}

func NewBash() *Bash {
	return &Bash{}
}

func (Bash) Definition() Definition {
	return Definition{
		Name:        "Bash",
		Description: "Execute a shell command",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"command": map[string]any{
					"type":        "string",
					"description": "The command to execute",
				},
			},
			"required": []string{"command"},
		},
	}
}

func (Bash) Call(rawArgs string) (string, error) {
	var args bashArgs

	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return "", err
	}

	cmd := exec.Command("sh", "-c", args.Command)
	out, err := cmd.CombinedOutput()

	return string(out), err
}
