package storage

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"tokenplanbench/internal/model"
)

type Store struct {
	DB  string
	Raw string
}

func (s Store) Init() error {
	if err := os.MkdirAll(filepath.Dir(s.DB), 0700); err != nil {
		return err
	}
	_, err := s.exec("CREATE TABLE IF NOT EXISTS runs (run_id TEXT PRIMARY KEY, experiment_id TEXT NOT NULL, plan TEXT NOT NULL, task_id TEXT NOT NULL, category TEXT NOT NULL, success INTEGER NOT NULL, score REAL, latency_ms INTEGER NOT NULL, input_tokens INTEGER, output_tokens INTEGER, tool_calls INTEGER, error TEXT, output TEXT, workspace TEXT, started_at TEXT NOT NULL, finished_at TEXT NOT NULL); CREATE INDEX IF NOT EXISTS idx_runs_exp ON runs(experiment_id, plan);")
	return err
}
func (s Store) Append(r model.Record) error {
	if err := os.MkdirAll(filepath.Dir(s.Raw), 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(s.Raw, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	b, _ := json.Marshal(r)
	if _, err = f.Write(append(b, '\n')); err != nil {
		return err
	}
	esc := func(v string) string { return "'" + strings.ReplaceAll(v, "'", "''") + "'" }
	nullInt := func(v *int) string {
		if v == nil {
			return "NULL"
		}
		return fmt.Sprint(*v)
	}
	score := "NULL"
	if r.Score != nil {
		score = fmt.Sprint(*r.Score)
	}
	success := "0"
	if r.Success {
		success = "1"
	}
	errValue := "NULL"
	if r.Error != nil {
		errValue = esc(*r.Error)
	}
	q := fmt.Sprintf("INSERT OR REPLACE INTO runs VALUES (%s,%s,%s,%s,%s,%s,%s,%d,%s,%s,%s,%s,%s,%s,%s,%s);", esc(r.RunID), esc(r.ExperimentID), esc(r.Plan), esc(r.TaskID), esc(r.Category), success, score, r.LatencyMS, nullInt(r.InputTokens), nullInt(r.OutputTokens), nullInt(r.ToolCalls), errValue, esc(r.Output), esc(r.Workspace), esc(r.StartedAt.UTC().Format("2006-01-02T15:04:05.999999999Z")), esc(r.FinishedAt.UTC().Format("2006-01-02T15:04:05.999999999Z")))
	_, err = s.exec(q)
	return err
}
func (s Store) exec(sql string) (string, error) {
	out, err := exec.Command("sqlite3", s.DB, sql).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("sqlite3: %w: %s", err, out)
	}
	return string(out), nil
}
func (s Store) HasRun(runID string) bool {
	out, err := s.exec("SELECT 1 FROM runs WHERE run_id='" + strings.ReplaceAll(runID, "'", "''") + "' LIMIT 1;")
	return err == nil && strings.TrimSpace(out) == "1"
}
func ReadJSONL(path string) ([]model.Record, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []model.Record
	decoder := json.NewDecoder(f)
	for {
		var r model.Record
		if err := decoder.Decode(&r); err == io.EOF {
			return out, nil
		} else if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
}
