package lsp

import (
	"encoding/json"
	"fmt"
)

type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type Range struct {
	Start Position `json:"start"`
}

type textDocumentIdentifier struct {
	URI DocumentURI `json:"uri"`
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
	URI   DocumentURI `json:"uri"`
	Range Range       `json:"range"`
}

func (l *LSPClient) FindReferences(path string, position Position) ([]Location, error) {
	uri, err := pathToURI(path)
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

	if err := json.Unmarshal([]byte(rawJSON), &locations); err != nil {
		return nil, fmt.Errorf("decode references response: %w", err)
	}

	return locations, nil
}

func (l *LSPClient) GoToDefinition(path string, position Position) (Location, error) {
	uri, err := pathToURI(path)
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

	if err := json.Unmarshal([]byte(rawJSON), &location); err != nil {
		return Location{}, fmt.Errorf("decode definition response: %w", err)
	}

	return location, nil
}
