package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	ExperimentID       string        `yaml:"experiment_id"`
	ExperimentName     string        `yaml:"experiment_name"`
	Description        string        `yaml:"description"`
	Plans              []Plan        `yaml:"plans"`
	Provider           string        `yaml:"provider"`
	Model              string        `yaml:"model"`
	ModelVersion       string        `yaml:"model_version"`
	Parameters         Parameters    `yaml:"parameters"`
	Timeout            time.Duration `yaml:"-"`
	TimeoutText        string        `yaml:"timeout"`
	Concurrency        int           `yaml:"concurrency"`
	Repetitions        int           `yaml:"repetitions"`
	ExecutionOrder     string        `yaml:"execution_order"`
	Cooldown           time.Duration `yaml:"-"`
	CooldownText       string        `yaml:"cooldown"`
	BudgetLimit        int64         `yaml:"budget_limit"`
	WorkspaceRoot      string        `yaml:"workspace_root"`
	OutputDir          string        `yaml:"output_dir"`
	RawDir             string        `yaml:"raw_dir"`
	StoragePath        string        `yaml:"storage_path"`
	AllowHostExecution bool          `yaml:"allow_host_execution"`
	TaskSelection      TaskSelection `yaml:"task_selection"`
}
type Plan struct {
	ID          string            `yaml:"id"`
	Name        string            `yaml:"name"`
	Provider    string            `yaml:"provider,omitempty"`
	Command     string            `yaml:"command"`
	Model       string            `yaml:"model"`
	APIKeyEnv   string            `yaml:"api_key_env"`
	BaseURL     string            `yaml:"base_url"`
	Environment map[string]string `yaml:"environment"`
}
type Parameters struct {
	Temperature     *float64 `yaml:"temperature"`
	TopP            *float64 `yaml:"top_p"`
	MaxOutputTokens *int     `yaml:"max_output_tokens"`
	ReasoningEffort string   `yaml:"reasoning_effort"`
}
type TaskSelection struct {
	Categories []string `yaml:"categories"`
	TaskIDs    []string `yaml:"task_ids"`
}

func Load(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var c Config
	if err := yaml.Unmarshal(b, &c); err != nil {
		return c, err
	}
	if c.ExperimentID == "" || len(c.Plans) != 2 {
		return c, fmt.Errorf("experiment_id and exactly two plans are required")
	}
	if c.Provider == "" {
		c.Provider = "omp-agent"
	}
	if !isSupportedProvider(c.Provider) {
		return c, fmt.Errorf("unsupported provider %q (supported: omp-agent, opencode)", c.Provider)
	}
	if c.Concurrency < 1 {
		c.Concurrency = 1
	}
	if c.Repetitions < 1 {
		c.Repetitions = 1
	}
	c.Timeout, err = time.ParseDuration(c.TimeoutText)
	if err != nil {
		return c, fmt.Errorf("timeout: %w", err)
	}
	if c.CooldownText != "" {
		c.Cooldown, err = time.ParseDuration(c.CooldownText)
		if err != nil {
			return c, fmt.Errorf("cooldown: %w", err)
		}
	}
	for i := range c.Plans {
		planProvider := c.Plans[i].Provider
		if planProvider == "" {
			planProvider = c.Provider
		}
		if !isSupportedProvider(planProvider) {
			return c, fmt.Errorf("plan %s: unsupported provider %q (supported: omp-agent, opencode)", c.Plans[i].ID, planProvider)
		}
		if c.Plans[i].Command == "" {
			if planProvider == "opencode" {
				c.Plans[i].Command = "opencode"
			} else {
				c.Plans[i].Command = "omp"
			}
		}
		// Resolve explicit paths before the adapter changes into its run workspace.
		// Bare executable names remain PATH lookups.
		if !filepath.IsAbs(c.Plans[i].Command) && strings.ContainsAny(c.Plans[i].Command, `/\`) {
			c.Plans[i].Command, err = filepath.Abs(c.Plans[i].Command)
			if err != nil {
				return c, fmt.Errorf("plan %s command: %w", c.Plans[i].ID, err)
			}
		}
	}
	return c, nil
}

func isSupportedProvider(p string) bool {
	return p == "omp-agent" || p == "opencode"
}
