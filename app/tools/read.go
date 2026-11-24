package tools

import (
	"context"
	"encoding/json"
	"os"
)

type readArgs struct {
	FilePath string `json:"file_path"`
}

type readTool struct{}

func NewRead() *readTool {
	return &readTool{}
}

func (readTool) Definition() Definition {
	return Definition{
		Name:        "Read",
		Description: "Read and return the contents of a file",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"file_path": map[string]any{
					"type":        "string",
					"description": "The path to the file to read",
				},
			},
			"required": []string{"file_path"},
		},
	}
}

func (readTool) Call(ctx context.Context, rawArgs string) (string, error) {
	var args readArgs
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return "", err
	}

	data, err := os.ReadFile(args.FilePath)
	if err != nil {
		return "", err
	}

	return string(data), nil
}
