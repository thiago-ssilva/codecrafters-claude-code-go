package lsp

import (
	"fmt"
	"os"
	"path/filepath"
)

func (l *LSPClient) DidOpen(path string) error {
	languageID, ok := l.ExtensionToLanguage[filepath.Ext(path)]
	if !ok {
		return fmt.Errorf("no LSP language configured for %q", filepath.Ext(path))
	}

	uri, err := pathToURI(path)
	if err != nil {
		return err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read document content: %w", err)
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
	if err != nil {
		return fmt.Errorf("send didOpen notification: %w", err)
	}

	return nil
}
