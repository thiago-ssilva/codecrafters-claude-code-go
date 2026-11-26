package lsp

import (
	"fmt"
	"os"
	"path/filepath"
)

type textDocumentItem struct {
	textDocumentIdentifier
	LanguageID string `json:"languageId"`
	Version    int    `json:"version"`
	Text       string `json:"text"`
}

type versionedTextDocumentIdentifier struct {
	textDocumentIdentifier
	Version int `json:"version"`
}

func (l *LSPClient) didOpen(doc textDocumentItem) error {
	_, err := l.Call("notify", map[string]any{
		"method": "textDocument/didOpen",
		"params": map[string]any{
			"textDocument": doc,
		},
	})
	if err != nil {
		return fmt.Errorf("send didOpen notification: %w", err)
	}

	return nil
}

func (l *LSPClient) didChange(doc versionedTextDocumentIdentifier) error {
	path, err := doc.URI.Path()
	if err != nil {
		return err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	_, err = l.Call("notify", map[string]any{
		"method": "textDocument/didChange",
		"params": map[string]any{
			"textDocument": doc,
			"contentChanges": []map[string]any{{
				"text": string(content),
			}},
		},
	})
	if err != nil {
		return fmt.Errorf("send didChange notification: %w", err)
	}

	return nil
}

func (l *LSPClient) ensureOpen(path string) (DocumentURI, error) {
	uri, err := pathToURI(path)
	if err != nil {
		return "", err
	}

	if _, exists := l.openDocuments[uri]; exists {
		return uri, nil
	}

	ext := filepath.Ext(path)

	languageID, supported := l.ExtensionToLanguage[ext]

	if !supported {
		return "", fmt.Errorf("no LSP language configured for %q", ext)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read document: %w", err)
	}

	doc := textDocumentItem{
		URI:        uri,
		LanguageID: languageID,
		Version:    1,
		Text:       string(content),
	}

	if err := l.didOpen(doc); err != nil {
		return "", err
	}

	l.openDocuments[uri] = doc.Version

	return uri, nil
}
