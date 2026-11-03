package tools

type Definition struct {
	Name        string
	Description string
	Parameters  map[string]any
}

type Tool interface {
	Definition() Definition
	Call(args string) (string, error)
}
