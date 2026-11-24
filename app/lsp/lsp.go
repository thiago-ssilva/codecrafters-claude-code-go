package lsp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

type LSPClient struct {
	url                 string
	client              *http.Client
	ExtensionToLanguage map[string]string `json:"extensionToLanguage"`
}

type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type Range struct {
	Start Position `json:"start"`
}

type textDocumentIdentifier struct {
	URI string `json:"uri"`
}

type textDocumentPositionParams struct {
	TextDocument textDocumentIdentifier `json:"textDocument"`
	Position     Position               `json:"position"`
}

type referenceContext struct {
	IncludeDeclaration bool `json:"includeDeclaration"`
}

type referenceParams struct {
	textDocumentPositionParams
	Context referenceContext `json:"context"`
}
type Location struct {
	URI   string `json:"uri"`
	Range Range  `json:"range"`
}

func (loc Location) Path() (string, error) {
	parsed, err := url.Parse(loc.URI)
	if err != nil {
		return "", fmt.Errorf("parse URI %q: %w", loc.URI, err)
	}

	if parsed.Scheme != "file" {
		return "", fmt.Errorf("unsupported URI scheme %q", parsed.Scheme)
	}

	return filepath.FromSlash(parsed.Path), nil
}

func LSPClientFromEnvironment() (*LSPClient, error) {
	if _, configured := os.LookupEnv("CODECRAFTERS_LSP_URL"); !configured {
		return nil, nil
	}
	return NewLSPClient()
}

func NewLSPClient() (*LSPClient, error) {
	url := os.Getenv("CODECRAFTERS_LSP_URL")
	if url == "" {
		return nil, fmt.Errorf("run with the course LSP transport")
	}
	lsp := &LSPClient{url: url, client: &http.Client{Timeout: 10 * time.Second}}
	configuration, err := lsp.Call("configuration", map[string]any{})
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(configuration, lsp); err != nil {
		return nil, err
	}
	return lsp, nil
}

func (l *LSPClient) Call(action string, payload any) (json.RawMessage, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	response, err := l.client.Post(l.url+"/"+action, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != 200 {
		return nil, fmt.Errorf("LSP transport: %s", data)
	}
	return json.RawMessage(data), nil
}

func (l *LSPClient) OpenDocument(path string) error {
	languageID, ok := l.ExtensionToLanguage[filepath.Ext(path)]

	if !ok {
		return fmt.Errorf("no LSP language configured for %q", filepath.Ext(path))
	}

	uri, err := fileURI(path)
	if err != nil {
		return fmt.Errorf("failed to get URI: %w", err)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read file content: %w", err)
	}
	_, err = l.Call("notify", map[string]any{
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

	return err
}

func (l *LSPClient) GoToDefinition(path string, position Position) (Location, error) {
	uri, err := fileURI(path)
	if err != nil {
		return Location{}, fmt.Errorf("failed to get URI: %w", err)
	}

	rawJSON, err := l.Call("request", map[string]any{
		"method": "textDocument/definition",
		"params": textDocumentPositionParams{
			TextDocument: textDocumentIdentifier{
				URI: uri,
			},
			Position: position,
		},
	})
	if err != nil {
		return Location{}, fmt.Errorf("failed to request LSP definition: %w", err)
	}

	var location Location

	if err := json.Unmarshal([]byte(rawJSON), &location); err != nil {
		return Location{}, fmt.Errorf("failed to parse returned location: %w", err)
	}

	return location, nil
}

func (l *LSPClient) FindReferences(path string, position Position) ([]Location, error) {
	uri, err := fileURI(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get URI: %w", err)
	}
	rawJSON, err := l.Call("request", map[string]any{
		"method": "textDocument/references",
		"params": referenceParams{
			textDocumentPositionParams: textDocumentPositionParams{
				TextDocument: textDocumentIdentifier{URI: uri},
				Position:     position,
			},
			Context: referenceContext{
				IncludeDeclaration: true,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to request LSP references: %w", err)
	}
	var locations []Location

	if err := json.Unmarshal([]byte(rawJSON), &locations); err != nil {
		return nil, fmt.Errorf("failed to parse LSP response: %w", err)
	}

	return locations, nil
}

func fileURI(path string) (string, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	return (&url.URL{
		Scheme: "file",
		Path:   absolutePath,
	}).String(), nil
}
