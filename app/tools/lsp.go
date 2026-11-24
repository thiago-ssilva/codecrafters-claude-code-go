package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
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

type lspLocation struct {
	URI   string `json:"uri"`
	Range struct {
		Start struct {
			Line      int `json:"line"`
			Character int `json:"character"`
		} `json:"start"`
	} `json:"range"`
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
		return "", err
	}

	absolutePath, err := filepath.Abs(args.FilePath)
	if err != nil {
		return "", err
	}

	content, err := os.ReadFile(absolutePath)
	if err != nil {
		return "", err
	}

	uri := (&url.URL{
		Scheme: "file",
		Path:   absolutePath,
	}).String()

	languageID, ok := l.client.ExtensionToLanguage[filepath.Ext(absolutePath)]
	if !ok {
		return "", fmt.Errorf("no LSP language configured for %q", filepath.Ext(absolutePath))
	}

	_, err = l.client.Call("notify", map[string]any{
		"method": "textDocument/didOpen",
		"params": map[string]any{
			"textDocument": map[string]any{
				"uri":        uri,
				"languageId": languageID,
				"version":    1,
				"text":       string(content),
			},
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to open LSP document: %w", err)
	}

	switch args.Operation {
	case "goToDefinition":
		return l.reqGoToDefinition(&args, uri)
	case "findReferences":
		return l.reqFindReferences(&args, uri)
	default:
		return "", fmt.Errorf("unsuported LSP operation call: %v", args.Operation)
	}
}

func (l lspTool) reqGoToDefinition(args *lspArgs, uri string) (string, error) {
	rawJSON, err := l.client.Call("request", map[string]any{
		"method": "textDocument/definition",
		"params": map[string]any{
			"textDocument": map[string]any{
				"uri": uri,
			},
			"position": map[string]any{
				"line":      args.Line - 1,
				"character": args.Character - 1,
			},
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to request LSP definition: %w", err)
	}

	var location lspLocation

	if err := json.Unmarshal([]byte(rawJSON), &location); err != nil {
		return "", fmt.Errorf("failed to parse returned location: %w", err)
	}

	parsedURI, err := url.Parse(location.URI)
	if err != nil {
		return "", fmt.Errorf("failed to parse returned location URI: %w", err)
	}

	absolutePath := filepath.FromSlash(parsedURI.Path)

	workingDir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get working directory: %w", err)
	}

	displayPath, err := filepath.Rel(workingDir, absolutePath)
	if err != nil {
		displayPath = absolutePath
	}

	return fmt.Sprintf(
		"%s:%d:%d",
		displayPath,
		location.Range.Start.Line+1,
		location.Range.Start.Character+1,
	), nil
}

func (l lspTool) reqFindReferences(args *lspArgs, uri string) (string, error) {
	rawJSON, err := l.client.Call("request", map[string]any{
		"method": "textDocument/references",
		"params": map[string]any{
			"textDocument": map[string]any{
				"uri": uri,
			},
			"position": map[string]any{
				"line":      args.Line - 1,
				"character": args.Character - 1,
			},
			"context": map[string]any{
				"includeDeclaration": true,
			},
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to request LSP references: %w", err)
	}

	var locations []lspLocation

	if err := json.Unmarshal([]byte(rawJSON), &locations); err != nil {
		return "", fmt.Errorf("failed to parse LSP response: %w", err)
	}

	if len(locations) == 0 {
		return "No references found.", nil
	}

	fileReferences := make(map[string][]string)

	for _, location := range locations {
		relPath, err := relPathFromURI(location.URI)
		if err != nil {
			return "", fmt.Errorf("failed to get relative location from %v: %w", location.URI, err)
		}

		bucket := fileReferences[relPath]

		bucket = append(bucket, fmt.Sprintf("%d:%d", location.Range.Start.Line+1, location.Range.Start.Character+1))

		fileReferences[relPath] = bucket
	}

	var result strings.Builder

	fmt.Fprintf(&result, "Found %d references across %d files:\n", len(locations), len(fileReferences))

	for file, refs := range fileReferences {
		fmt.Fprintf(&result, "\n%s:\n", file)

		for _, ref := range refs {
			fmt.Fprintf(&result, " Line %s\n", ref)
		}
	}

	fmt.Fprint(os.Stderr, "debug:", result.String())

	return result.String(), nil
}

func relPathFromURI(uri string) (string, error) {
	parsedURI, err := url.Parse(uri)
	if err != nil {
		return "", fmt.Errorf("failed to parse URI: %w", err)
	}

	absolutePath := filepath.FromSlash(parsedURI.Path)

	workingDir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get working directory: %w", err)
	}

	displayPath, err := filepath.Rel(workingDir, absolutePath)
	if err != nil {
		displayPath = absolutePath
	}

	return displayPath, nil
}
