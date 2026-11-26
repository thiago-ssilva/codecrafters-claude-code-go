package lsp

import (
	"fmt"
	"net/url"
	"path/filepath"
)

type DocumentURI string

func pathToURI(path string) (DocumentURI, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve absolute path %q for file URI: %w", path, err)
	}

	uri := url.URL{
		Scheme: "file",
		Path:   absolutePath,
	}

	return DocumentURI(uri.String()), nil
}

func (uri DocumentURI) Path() (string, error) {
	parsed, err := url.Parse(string(uri))
	if err != nil {
		return "", fmt.Errorf("parse URI %q: %w", uri, err)
	}

	if parsed.Scheme != "file" {
		return "", fmt.Errorf("unsupported URI scheme %q", parsed.Scheme)
	}

	return filepath.FromSlash(parsed.Path), nil
}
