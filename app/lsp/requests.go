package lsp

import (
	"encoding/json"
	"fmt"
)

func (l *LSPClient) FindReferences(path string, position Position) ([]Location, error) {
	uri, err := l.ensureOpen(path)
	if err != nil {
		return nil, err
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
		return nil, fmt.Errorf("request references: %w", err)
	}

	var locations []Location

	if err := json.Unmarshal(rawJSON, &locations); err != nil {
		return nil, fmt.Errorf("decode references response: %w", err)
	}

	return locations, nil
}

func (l *LSPClient) GoToDefinition(path string, position Position) (Location, error) {
	uri, err := l.ensureOpen(path)
	if err != nil {
		return Location{}, err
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
		return Location{}, fmt.Errorf("request definition: %w", err)
	}

	var location Location

	if err := json.Unmarshal(rawJSON, &location); err != nil {
		return Location{}, fmt.Errorf("decode definition response: %w", err)
	}

	return location, nil
}
