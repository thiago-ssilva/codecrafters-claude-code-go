package tools

import (
	"context"

	"github.com/codecrafters-io/claude-code-starter-go/app/lsp"
)

//	type readArgs struct {
//		FilePath string `json:"file_path"`
//	}
type lspTool struct {
	client *lsp.LSPClient
}

func NewLSP(client *lsp.LSPClient) *lspTool {
	return &lspTool{client: client}
}

func (lspTool) Definition() Definition {
	return Definition{
		Name:        "LSP",
		Description: "Returns the file, line, and character where a symbol is defined.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"operation": map[string]any{
					"type":        "string",
					"enum":        []string{"goToDefinition"},
					"description": "The LSP operation to perform.",
				},
				"filePath": map[string]any{
					"type":        "string",
					"description": "Absolute path, or a path relative to the agent's current working directory.",
				},
				"line": map[string]any{
					"type":        "integer",
					"minimum":     "1",
					"description": "1-based line number of the symbol.",
				},
				"character": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"description": "1-based character offset in UTF-16 code units (same as character count for ASCII).",
				},
			},
			"required": []string{"operation", "filePath", "line", "character"},
		},
	}
}

func (lspTool) Call(ctx context.Context, rawArgs string) (string, error) {
	// var args readArgs
	// if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
	// 	return "", err
	// }
	//
	// data, err := os.ReadFile(args.FilePath)
	// if err != nil {
	// 	return "", err
	// }
	//
	// return string(data), nil
	return "LSP is not implemented yet", nil
}
