package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
)

type writeArgs struct {
	FilePath string `json:"file_path"`
	Content  string `json:"content"`
}

type DocumentSyncer interface {
	SyncDocument(path string) error
}

type writeTool struct {
	syncer DocumentSyncer
}

func NewWrite(syncer DocumentSyncer) *writeTool {
	return &writeTool{
		syncer: syncer,
	}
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

func (w writeTool) Call(ctx context.Context, rawArgs string) (string, error) {
	var args writeArgs

	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return "", fmt.Errorf("failed to parse arguments: %w", err)
	}

	err := os.WriteFile(args.FilePath, []byte(args.Content), 0o644)
	if err != nil {
		return "", fmt.Errorf("failed to write new file content: %w", err)
	}

	if w.syncer != nil {
		if err := w.syncer.SyncDocument(args.FilePath); err != nil {
			return "", fmt.Errorf("file written but synchronization failed: %w", err)
		}
	}

	return "OK", nil
}
