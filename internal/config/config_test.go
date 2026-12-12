package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadProviderDefaultsAndValidation(t *testing.T) {
	dir := t.TempDir()
	writeCfg := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		return p
	}

	ocPath := writeCfg("opencode.yaml", `
experiment_id: exp-oc
provider: opencode
timeout: 30s
plans:
  - id: A
    name: Plan A
  - id: B
    name: Plan B
    provider: omp-agent
`)
	cfg, err := Load(ocPath)
	if err != nil {
		t.Fatalf("Load opencode config: %v", err)
	}
	if cfg.Provider != "opencode" {
		t.Fatalf("Provider = %q, want opencode", cfg.Provider)
	}
	if cfg.Plans[0].Command != "opencode" {
		t.Fatalf("Plan A default command = %q, want opencode", cfg.Plans[0].Command)
	}
	if cfg.Plans[1].Command != "omp" {
		t.Fatalf("Plan B default command = %q, want omp", cfg.Plans[1].Command)
	}

	badPath := writeCfg("bad.yaml", `
experiment_id: exp-bad
provider: unknown-harness
timeout: 30s
plans:
  - id: A
  - id: B
`)
	if _, err := Load(badPath); err == nil || !strings.Contains(err.Error(), "unsupported provider") {
		t.Fatalf("expected unsupported provider error, got %v", err)
	}

	badPlanPath := writeCfg("bad-plan.yaml", `
experiment_id: exp-bad-plan
provider: opencode
timeout: 30s
plans:
  - id: A
  - id: B
    provider: invalid
`)
	if _, err := Load(badPlanPath); err == nil || !strings.Contains(err.Error(), "unsupported provider") {
		t.Fatalf("expected plan unsupported provider error, got %v", err)
	}
}
