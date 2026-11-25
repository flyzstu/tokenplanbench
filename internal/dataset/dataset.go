package dataset

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Task struct {
	ID               string   `yaml:"id"`
	Title            string   `yaml:"title"`
	Category         string   `yaml:"category"`
	Prompt           string   `yaml:"prompt"`
	Expected         string   `yaml:"expected"`
	ExpectedContains []string `yaml:"expected_contains"`
	ExpectedFile     string   `yaml:"expected_file"`
	ExpectedContent  string   `yaml:"expected_content"`
	Scoring          Scoring  `yaml:"scoring"`
}
type Scoring struct {
	Type  string `yaml:"type"`
	Field string `yaml:"field"`
}

func Load(root string, selection map[string]bool, categories map[string]bool) ([]Task, error) {
	var out []Task
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || filepath.Ext(path) != ".yaml" {
			return nil
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		var t Task
		if e = yaml.Unmarshal(b, &t); e != nil {
			return fmt.Errorf("%s: %w", path, e)
		}
		if t.ID == "" || t.Prompt == "" {
			return fmt.Errorf("%s: id and prompt required", path)
		}
		if len(selection) > 0 && !selection[t.ID] {
			return nil
		}
		if len(categories) > 0 && !categories[t.Category] {
			return nil
		}
		out = append(out, t)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no tasks selected")
	}
	return out, nil
}
func Normalize(s string) string { return strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n")) }
