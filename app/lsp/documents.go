package lsp

func (l *LSPClient) SyncDocument(path string) error {
	uri, err := pathToURI(path)
	if err != nil {
		return err
	}

	fileVersion, isOpen := l.openDocuments[uri]

	if !isOpen {
		_, err := l.ensureOpen(path)
		return err
	}

	next := fileVersion + 1

	doc := versionedTextDocumentIdentifier{
		URI:     uri,
		Version: next,
	}

	err = l.didChange(doc)
	if err != nil {
		return err
	}

	l.openDocuments[uri] = next

	return nil
}
