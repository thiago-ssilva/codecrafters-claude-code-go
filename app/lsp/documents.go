package lsp

func (c *LSPClient) SyncDocument(path string) error {
	uri, err := pathToURI(path)
	if err != nil {
		return err
	}

	fileVersion, isOpen := c.openDocuments[uri]

	if !isOpen {
		_, err := c.ensureOpen(path)
		return err
	}

	next := fileVersion + 1

	doc := versionedTextDocumentIdentifier{
		URI:     uri,
		Version: next,
	}

	err = c.didChange(doc)
	if err != nil {
		return err
	}

	c.openDocuments[uri] = next

	return nil
}
