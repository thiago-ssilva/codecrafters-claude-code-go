package tools

import (
	"context"
	"fmt"
)

type Registry struct {
	tools []Tool
}

func NewRegistry(tools ...Tool) *Registry {
	return &Registry{
		tools: tools,
	}
}

func (r *Registry) Call(ctx context.Context, name string, args string) (string, error) {
	t, err := r.find(name)
	if err != nil {
		return "", err
	}

	return t.Call(ctx, args)
}

func (r *Registry) Definitions() []Definition {
	definitions := make([]Definition, 0, len(r.tools))

	for _, tool := range r.tools {
		definitions = append(definitions, tool.Definition())
	}

	return definitions
}

func (r *Registry) find(name string) (Tool, error) {
	for _, t := range r.tools {
		if t.Definition().Name == name {
			return t, nil
		}
	}

	return nil, fmt.Errorf("unknown tool: %s", name)
}
