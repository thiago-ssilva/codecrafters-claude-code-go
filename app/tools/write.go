package tools

import (
	"context"
	"encoding/json"
	"os"
)

type writeArgs struct {
	FilePath string `json:"file_path"`
	Content  string `json:"content"`
}
type writeTool struct{}

func NewWrite() *writeTool {
	return &writeTool{}
}

func (writeTool) Definition() Definition {
	return Definition{
		Name:        "Write",
		Description: "Write content to a file",
		Parameters: map[string]any{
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
	}
}

func (writeTool) Call(ctx context.Context, rawArgs string) (string, error) {
	var args writeArgs

	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return "", err
	}

	err := os.WriteFile(args.FilePath, []byte(args.Content), 0o644)
	if err != nil {
		return "", err
	}

	return "OK", nil
}
