package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
	"tokenplanbench/internal/config"
	"tokenplanbench/internal/storage"
)

func TestMockWorkflow(t *testing.T) {
	for _, command := range []string{"go", "sqlite3", "python3", "sh"} {
		if _, err := exec.LookPath(command); err != nil {
			t.Fatalf("integration prerequisite %s: %v", command, err)
		}
	}
	source, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "mock checkout with spaces")
	for _, path := range []string{"configs/mock.yaml", "testdata/mock-omp.sh", "datasets/agent/A001.yaml", "datasets/coding/C001.yaml", "datasets/reasoning/R001.yaml", "scripts/analyze.py"} {
		data, err := os.ReadFile(filepath.Join(source, path))
		if err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, data, 0700); err != nil {
			t.Fatal(err)
		}
	}
	binary := filepath.Join(root, "tpb")
	build := exec.Command("go", "build", "-o", binary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	run := func(command string, args ...string) []byte {
		t.Helper()
		cmd := exec.Command(command, args...)
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", command, args, err, out)
		}
		return out
	}
	read := func(path string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	raw := ".tpb/mock/raw/exp-mock.jsonl"
	run(binary, "benchmark", "run", "--config", "configs/mock.yaml", "--data", "datasets")
	records, err := storage.ReadJSONL(filepath.Join(root, raw))
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 6 {
		t.Fatalf("fresh mock records = %d, want 6", len(records))
	}
	seen := map[string]bool{}
	for i, record := range records {
		plan := []string{"A", "B"}[i/3]
		task := []string{"A001", "C001", "R001"}[i%3]
		wantID := fmt.Sprintf("exp-mock-%s-%s-r1", plan, task)
		if record.RunID != wantID || record.Plan != plan || record.TaskID != task || seen[record.RunID] {
			t.Fatalf("unexpected run ordering/identity: %+v, want %s", record, wantID)
		}
		seen[record.RunID] = true
		if !record.Success || record.Score == nil || *record.Score != 100 || record.Error != nil {
			t.Fatalf("mock task did not pass: %+v", record)
		}
		if record.StartedAt.IsZero() || record.FinishedAt.Before(record.StartedAt) || record.Output == "" {
			t.Fatalf("missing execution evidence: %+v", record)
		}
		if record.RawStdout == "" || record.Stderr != "mock diagnostic\n" || record.ExitCode == nil || *record.ExitCode != 0 || record.TimedOut {
			t.Fatalf("missing separated execution evidence: %+v", record)
		}
		wantWorkspace := filepath.Join(".tpb/mock/workspaces", wantID)
		if record.Workspace != wantWorkspace {
			t.Fatalf("workspace = %q, want %q", record.Workspace, wantWorkspace)
		}
		if task == "A001" && string(read(filepath.Join(wantWorkspace, "answer.txt"))) != "tokenplanbench-agent-ok" {
			t.Fatal("workspace artifact content mismatch")
		}
		if record.InputTokens != nil || record.OutputTokens != nil || record.ReasoningTokens != nil || record.ToolCalls != nil || record.TTFTMS != nil || record.TokensPerSecond != nil || record.QuotaBefore != nil || record.QuotaAfter != nil || record.QuotaUnit != nil {
			t.Fatal("unavailable usage metrics must remain null")
		}
	}
	if got := strings.TrimSpace(string(run("sqlite3", ".tpb/mock/runs.sqlite", "SELECT count(*) FROM runs;"))); got != "6" {
		t.Fatalf("SQLite indexed runs = %s, want 6", got)
	}
	before := read(raw)
	// Fail if resume invokes the adapter again, even if duplicate writes are hidden.
	if err := os.WriteFile(filepath.Join(root, "testdata/mock-omp.sh"), []byte("#!/bin/sh\nprintf unexpected > ../../../../unexpected-invocation\nexit 7\n"), 0700); err != nil {
		t.Fatal(err)
	}
	run(binary, "benchmark", "run", "--config", "configs/mock.yaml", "--data", "datasets")
	if !bytes.Equal(before, read(raw)) {
		t.Fatal("resume modified append-only raw records")
	}
	if _, err := os.Stat(filepath.Join(root, "unexpected-invocation")); !os.IsNotExist(err) {
		t.Fatalf("resume invoked an already indexed run: %v", err)
	}
	run(binary, "result", "export", "--raw", raw, "--out", "reports/results.csv")
	csvRows, err := csv.NewReader(bytes.NewReader(read("reports/results.csv"))).ReadAll()
	if err != nil || len(csvRows) != 7 {
		t.Fatalf("CSV rows = %d, want header + 6; err=%v", len(csvRows), err)
	}
	for i, row := range csvRows[1:] {
		if row[0] != records[i].RunID || row[4] != "true" || row[5] != "100" {
			t.Fatalf("CSV lost run result: %v", row)
		}
	}
	run(binary, "report", "generate", "--raw", raw, "--out", "reports/report.html")
	html := string(read("reports/report.html"))
	for _, record := range records {
		if !strings.Contains(html, record.RunID) {
			t.Fatalf("HTML report missing run %s", record.RunID)
		}
	}
	analysis := run("python3", "scripts/analyze.py", raw)
	lines := bytes.Split(bytes.TrimSpace(analysis), []byte("\n"))
	if len(lines) != 2 {
		t.Fatalf("analysis = %s, want two plan summaries", analysis)
	}
	for i, line := range lines {
		var summary struct {
			Plan         string   `json:"plan"`
			Tasks        int      `json:"tasks"`
			SuccessRate  float64  `json:"success_rate"`
			AverageScore *float64 `json:"average_score"`
		}
		if err := json.Unmarshal(line, &summary); err != nil {
			t.Fatal(err)
		}
		if summary.Plan != []string{"A", "B"}[i] || summary.Tasks != 3 || summary.SuccessRate != 1 || summary.AverageScore == nil || *summary.AverageScore != 100 {
			t.Fatalf("incorrect analysis: %s", line)
		}
	}
	// Failed launches and nonzero exits are also persisted and skipped on resume.
	var failure config.Config
	if err := yaml.Unmarshal(read("configs/mock.yaml"), &failure); err != nil {
		t.Fatal(err)
	}
	failure.ExperimentID = "exp-failure"
	failure.Plans[0].Command = "./testdata/absent-omp"
	failure.Plans[1].Command = "./testdata/mock-omp.sh"
	encoded, err := yaml.Marshal(failure)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "configs/failure.yaml"), encoded, 0600); err != nil {
		t.Fatal(err)
	}
	run(binary, "benchmark", "run", "--config", "configs/failure.yaml", "--data", "datasets")
	failureRaw := ".tpb/mock/raw/exp-failure.jsonl"
	failed, err := storage.ReadJSONL(filepath.Join(root, failureRaw))
	if err != nil || len(failed) != 6 {
		t.Fatalf("failed records = %d, err=%v", len(failed), err)
	}
	for _, record := range failed {
		if record.Success || record.Error == nil || record.StartedAt.IsZero() || record.FinishedAt.Before(record.StartedAt) || record.Workspace == "" {
			t.Fatalf("failure evidence missing: %+v", record)
		}
	}
	failureBefore := read(failureRaw)
	run(binary, "benchmark", "run", "--config", "configs/failure.yaml", "--data", "datasets")
	if !bytes.Equal(failureBefore, read(failureRaw)) {
		t.Fatal("resume duplicated failed runs")
	}
}

func TestMockOpenCodeWorkflow(t *testing.T) {
	for _, command := range []string{"go", "sqlite3", "sh"} {
		if _, err := exec.LookPath(command); err != nil {
			t.Fatalf("integration prerequisite %s: %v", command, err)
		}
	}
	source, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "opencode checkout")
	for _, path := range []string{"configs/mock-opencode.yaml", "testdata/mock-opencode.sh", "datasets/agent/A001.yaml", "datasets/coding/C001.yaml", "datasets/reasoning/R001.yaml"} {
		data, err := os.ReadFile(filepath.Join(source, path))
		if err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, data, 0700); err != nil {
			t.Fatal(err)
		}
	}
	binary := filepath.Join(root, "tpb")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	cmd := exec.Command(binary, "benchmark", "run", "--config", "configs/mock-opencode.yaml", "--data", "datasets")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("opencode mock run: %v\n%s", err, out)
	}
	records, err := storage.ReadJSONL(filepath.Join(root, ".tpb/mock-opencode/raw/exp-mock-opencode.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 6 {
		t.Fatalf("opencode mock records = %d, want 6", len(records))
	}
	for _, record := range records {
		if record.Provider != "opencode" || !record.Success || record.Score == nil || *record.Score != 100 || record.Error != nil {
			t.Fatalf("unexpected opencode mock record: %+v", record)
		}
	}
}
