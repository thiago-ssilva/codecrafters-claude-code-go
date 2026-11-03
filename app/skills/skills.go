package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Skill struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Body        string `yaml:"-"`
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

		data, err := os.ReadFile(filepath.Join(dir, entry.Name(), "SKILL.md"))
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
		skills = append(skills, skill)
	}

	return skills, nil
}

func Describe(skills []Skill) string {
	var sb strings.Builder

	sb.WriteString("You have access to the following skills:\n\n")

	for _, skill := range skills {
		fmt.Fprintf(&sb, "- %s: %s\n", skill.Name, skill.Description)
	}

	return sb.String()
}

func Resolve(prompt string, skills []Skill) string {
	if potentialSkill, ok := strings.CutPrefix(prompt, "/"); ok {
		for _, skill := range skills {
			if skill.Name == potentialSkill {
				prompt = skill.Body
				break
			}
		}
	}

	return prompt
}
