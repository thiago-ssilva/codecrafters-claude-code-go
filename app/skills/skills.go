package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type Skill struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Body        string `yaml:"-"`
	Path        string `yaml:"-"`
}

func Load(dir string) ([]Skill, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []Skill{}, nil
		}
		return nil, err
	}

	var skills []Skill

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		skill := Skill{}

		path := filepath.Join(dir, entry.Name())

		data, err := os.ReadFile(filepath.Join(path, "SKILL.md"))
		if err != nil {
			return nil, err
		}

		content, ok := strings.CutPrefix(string(data), "---")

		if !ok {
			return nil, fmt.Errorf("Invalid file, '%s'", entry.Name())
		}

		frontMatter, body, ok := strings.Cut(content, "---")

		if !ok {
			return nil, fmt.Errorf("Invalid file, '%s'", entry.Name())
		}

		if err := yaml.Unmarshal([]byte(frontMatter), &skill); err != nil {
			return nil, err
		}

		skill.Body = strings.TrimSpace(body)
		skill.Path = path

		skills = append(skills, skill)
	}

	return skills, nil
}

func Describe(skills []Skill) string {
	var sb strings.Builder

	sb.WriteString("You have access to the following skills:\n\n")

	for _, skill := range skills {
		fmt.Fprintf(&sb, "- %s: (located at %s)\nPaths in the instructions below are relative to that folder.\n%s\n", skill.Name, skill.Path, skill.Description)
	}

	return sb.String()
}

func Resolve(prompt string, skills []Skill) []string {
	var matched []Skill
	rest := prompt

	for {
		word, after, _ := strings.Cut(rest, " ")

		name, ok := strings.CutPrefix(word, "/")
		if !ok {
			break
		}
		skill, found := findSkill(skills, name)
		if !found {
			break
		}

		matched = append(matched, skill)
		rest = strings.TrimLeft(after, " ")
	}

	if len(matched) == 0 {
		return []string{prompt}
	}

	messages := make([]string, 0, len(matched))
	for _, skill := range matched {
		body := replaceArguments(skill.Body, rest)
		info := fmt.Sprintf("Skill: %s (located at %s)\nPaths in the instructions below are relative to that folder.\n\n", skill.Name, skill.Path)
		messages = append(messages, info+body)
	}
	return messages
}

func replaceArguments(body string, rawArgs string) string {
	args := strings.Fields(rawArgs)

	body = strings.ReplaceAll(body, "$ARGUMENTS", rawArgs)

	var placeholder string

	for i, arg := range args {
		placeholder = "$" + strconv.Itoa(i)
		body = strings.ReplaceAll(body, placeholder, arg)
	}

	return body
}

func findSkill(skills []Skill, name string) (Skill, bool) {
	for _, s := range skills {
		if s.Name == name {
			return s, true
		}
	}
	return Skill{}, false
}
