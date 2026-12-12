package runner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
	"tokenplanbench/internal/agent"
	"tokenplanbench/internal/config"
	"tokenplanbench/internal/dataset"
	"tokenplanbench/internal/metrics"
	"tokenplanbench/internal/storage"
)

func Run(ctx context.Context, c config.Config, tasks []dataset.Task) error {
	store := storage.Store{DB: c.StoragePath, Raw: filepath.Join(c.RawDir, c.ExperimentID+".jsonl")}
	if e := store.Init(); e != nil {
		return e
	}
	order := c.Plans
	if c.ExecutionOrder == "B_then_A" {
		order = []config.Plan{c.Plans[1], c.Plans[0]}
	}
	if c.ExecutionOrder == "random" && time.Now().UnixNano()%2 == 1 {
		order = []config.Plan{c.Plans[1], c.Plans[0]}
	}
	for rep := 1; rep <= c.Repetitions; rep++ {
		for _, p := range order {
			for _, t := range tasks {
				if err := ctx.Err(); err != nil {
					return err
				}
				runID := fmt.Sprintf("%s-%s-%s-r%d", c.ExperimentID, p.ID, t.ID, rep)
				if store.HasRun(runID) {
					continue
				}
				start := time.Now()
				ws := filepath.Join(c.WorkspaceRoot, runID)
				if e := os.MkdirAll(ws, 0700); e != nil {
					return e
				}
				provider := first(p.Provider, c.Provider)
				child, cancel := context.WithTimeout(ctx, c.Timeout)
				res := agent.Run(child, agent.Request{Provider: provider, Command: p.Command, Prompt: t.Prompt, Workspace: ws, Model: first(p.Model, c.Model), Environment: p.Environment, Timeout: c.Timeout, AllowHostExecution: c.AllowHostExecution})
				cancel()
				score, ok := metrics.Score(t, res.Output, ws)
				fin := time.Now()
				r := Record{ExperimentID: c.ExperimentID, RunID: runID, Plan: p.ID, Provider: provider, Model: first(p.Model, c.Model), TaskID: t.ID, Category: t.Category, Success: ok && res.Error == nil, Score: &score, LatencyMS: res.Duration.Milliseconds(), Output: res.Output, Workspace: ws, StartedAt: start, FinishedAt: fin}
				r.RawStdout, r.Stderr, r.ExitCode, r.TimedOut = res.RawStdout, res.Stderr, &res.ExitCode, res.TimedOut
				if res.Error != nil {
					s := res.Error.Error()
					r.Error = &s
				}
				if !ok || res.Error != nil {
					r.Score = nil
				}
				if e := store.Append(r); e != nil {
					return e
				}
				if err := ctx.Err(); err != nil {
					return err
				}
				if c.Cooldown > 0 {
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-time.After(c.Cooldown):
					}
				}
			}
		}
	}
	return nil
}
func first(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
