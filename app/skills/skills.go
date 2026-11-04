package skills

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

const skillFilename = "SKILL.md"

var argumentPattern = regexp.MustCompile(`\$(ARGUMENTS|[0-9]+)`)

type Skill struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Context     string `yaml: "context"`
	Path        string `yaml:"-"`
}

type Catalog struct {
	skills map[string]Skill
}

func NewCatalog(dir string) (*Catalog, error) {
	skills, err := load(dir)
	if err != nil {
		return nil, fmt.Errorf("load skill catalog: %w", err)
	}

	return &Catalog{skills: skills}, nil
}

func (c *Catalog) Describe() string {
	if len(c.skills) == 0 {
		return ""
	}

	names := make([]string, 0, len(c.skills))
	for name := range c.skills {
		names = append(names, name)
	}
	slices.Sort(names)

	var b strings.Builder
	b.WriteString("You have access to the following skills:\n\n")

	for _, name := range names {
		skill := c.skills[name]
		fmt.Fprintf(&b, "- %s: %s\n", skill.Name, skill.Description)
	}

	b.WriteString("\nIf a skill matches the user's request, ")
	b.WriteString("call the Skill tool with its name and ")
	b.WriteString("follow the instructions it returns.\n")

	return b.String()
}

func (c *Catalog) Resolve(prompt string) ([]string, error) {
	rest := strings.TrimLeftFunc(prompt, unicode.IsSpace)
	var names []string

	for len(rest) > 0 {
		end := strings.IndexFunc(rest, unicode.IsSpace)
		if end == -1 {
			end = len(rest)
		}

		name, ok := strings.CutPrefix(rest[:end], "/")
		if !ok {
			break
		}

		if _, exists := c.skills[name]; !exists {
			break
		}

		names = append(names, name)
		rest = strings.TrimLeftFunc(rest[end:], unicode.IsSpace)
	}

	if len(names) == 0 {
		return []string{prompt}, nil
	}

	messages := make([]string, 0, len(names))
	for _, name := range names {
		message, err := c.Invoke(name, rest)
		if err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}

	return messages, nil
}

func (c *Catalog) Invoke(name, args string) (string, error) {
	skill, ok := c.skills[name]
	if !ok {
		return "", fmt.Errorf("skill %q not found", name)
	}

	path := filepath.Join(skill.Path, skillFilename)

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read skill %q: %w", name, err)
	}

	_, body, err := parseSkill(data)
	if err != nil {
		return "", fmt.Errorf("parse skill %q: %w", name, err)
	}

	body = replaceArguments(body, args)

	return fmt.Sprintf(
		"Skill: %s (located at %s)\n"+
			"Paths in the instructions below are relative to that folder.\n\n%s",
		skill.Name,
		skill.Path,
		body,
	), nil
}

func (c *Catalog) ShouldFork(name string) bool {
	skill, ok := c.skills[name]
	if !ok {
		return false
	}

	if skill.Context != "fork" {
		return false
	}

	return true
}

func load(dir string) (map[string]Skill, error) {
	skills := make(map[string]Skill)

	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return skills, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read directory %q: %w", dir, err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		file := filepath.Join(path, skillFilename)

		data, err := os.ReadFile(file)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read %q: %w", file, err)
		}

		skill, _, err := parseSkill(data)
		if err != nil {
			return nil, fmt.Errorf("parse %q: %w", file, err)
		}

		if skill.Name == "" {
			return nil, fmt.Errorf("%s: missing skill name", file)
		}

		if _, exists := skills[skill.Name]; exists {
			return nil, fmt.Errorf("duplicate skill name %q", skill.Name)
		}

		skill.Path = path
		skills[skill.Name] = skill
	}

	return skills, nil
}

func parseSkill(data []byte) (Skill, string, error) {
	var skill Skill

	content := strings.ReplaceAll(string(data), "\r\n", "\n")

	content, ok := strings.CutPrefix(content, "---\n")
	if !ok {
		return skill, "", errors.New("missing opening frontmatter delimiter")
	}

	frontmatter, body, ok := strings.Cut(content, "\n---\n")
	if !ok {
		return skill, "", errors.New("missing closing frontmatter delimiter")
	}

	if err := yaml.Unmarshal([]byte(frontmatter), &skill); err != nil {
		return skill, "", fmt.Errorf("decode frontmatter: %w", err)
	}

	return skill, strings.TrimSpace(body), nil
}

func replaceArguments(body, rawArgs string) string {
	args := strings.Fields(rawArgs)

	return argumentPattern.ReplaceAllStringFunc(body, func(match string) string {
		if match == "$ARGUMENTS" {
			return rawArgs
		}

		index, err := strconv.Atoi(match[1:])
		if err != nil || index >= len(args) {
			return match
		}

		return args[index]
	})
}
