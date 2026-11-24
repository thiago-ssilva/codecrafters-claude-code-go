package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/codecrafters-io/claude-code-starter-go/app/lsp"
)

type lspArgs struct {
	Operation string `json:"operation"`
	FilePath  string `json:"filePath"`
	Line      int    `json:"line"`
	Character int    `json:"character"`
}

func (a lspArgs) toLSPPosition() lsp.Position {
	return lsp.Position{
		Line:      a.Line - 1,
		Character: a.Character - 1,
	}
}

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
					"enum":        []string{"goToDefinition", "findReferences"},
					"description": "The LSP operation to perform.",
				},
				"filePath": map[string]any{
					"type":        "string",
					"description": "Absolute path, or a path relative to the agent's current working directory.",
				},
				"line": map[string]any{
					"type":        "integer",
					"minimum":     1,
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

func (l lspTool) Call(ctx context.Context, rawArgs string) (string, error) {
	var args lspArgs

	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return "", fmt.Errorf("decode LSP arguments: %w", err)
	}

	if err := l.client.OpenDocument(args.FilePath); err != nil {
		return "", fmt.Errorf("open LSP document %q: %w", args.FilePath, err)
	}

	switch args.Operation {
	case "goToDefinition":
		return l.goToDefinition(args)
	case "findReferences":
		return l.findReferences(args)
	default:
		return "", fmt.Errorf("unsupported LSP operation %q", args.Operation)
	}
}

func (l lspTool) goToDefinition(args lspArgs) (string, error) {
	location, err := l.client.GoToDefinition(
		args.FilePath,
		args.toLSPPosition(),
	)
	if err != nil {
		return "", fmt.Errorf(
			"go to definition at %s:%d:%d: %w",
			args.FilePath,
			args.Line,
			args.Character,
			err,
		)
	}

	path, err := displayPath(location)
	if err != nil {
		return "", fmt.Errorf("format definition location: %w", err)
	}

	return fmt.Sprintf(
		"%s:%d:%d",
		path,
		location.Range.Start.Line+1,
		location.Range.Start.Character+1,
	), nil
}

func (l lspTool) findReferences(args lspArgs) (string, error) {
	locations, err := l.client.FindReferences(
		args.FilePath,
		args.toLSPPosition(),
	)
	if err != nil {
		return "", fmt.Errorf(
			"find references at %s:%d:%d: %w",
			args.FilePath,
			args.Line,
			args.Character,
			err,
		)
	}

	if len(locations) == 0 {
		return "No references found.", nil
	}

	fileReferences := make(map[string][]lsp.Position)

	for _, location := range locations {
		path, err := displayPath(location)
		if err != nil {
			return "", fmt.Errorf("format reference location: %w", err)
		}

		fileReferences[path] = append(
			fileReferences[path],
			location.Range.Start,
		)
	}

	var result strings.Builder

	fmt.Fprintf(
		&result,
		"Found %d references across %d files:\n",
		len(locations),
		len(fileReferences),
	)

	for file, positions := range fileReferences {
		fmt.Fprintf(&result, "\n%s:\n", file)

		for _, pos := range positions {
			fmt.Fprintf(
				&result,
				" Line %d:%d\n",
				pos.Line+1,
				pos.Character+1,
			)
		}
	}

	return result.String(), nil
}

func displayPath(loc lsp.Location) (string, error) {
	path, err := loc.Path()
	if err != nil {
		return "", err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}

	relativePath, err := filepath.Rel(cwd, path)
	if err != nil {
		return path, nil
	}

	return relativePath, nil
}
