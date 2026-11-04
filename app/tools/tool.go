package tools

import "context"

type Definition struct {
	Name        string
	Description string
	Parameters  map[string]any
}

type Tool interface {
	Definition() Definition
	Call(ctx context.Context, args string) (string, error)
}
