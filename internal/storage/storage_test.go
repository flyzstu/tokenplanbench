package storage

import (
	"testing"
	"time"
	"tokenplanbench/internal/model"
)

func TestStoreAppendAndHasRun(t *testing.T) {
	d := t.TempDir()
	s := Store{DB: d + "/runs.sqlite", Raw: d + "/runs.jsonl"}
	if e := s.Init(); e != nil {
		t.Fatal(e)
	}
	r := model.Record{ExperimentID: "e", RunID: "e-A-T-r1", Plan: "A", TaskID: "T", Category: "reasoning", Success: true, LatencyMS: 12, Output: "ok", StartedAt: time.Now(), FinishedAt: time.Now()}
	if e := s.Append(r); e != nil {
		t.Fatal(e)
	}
	if !s.HasRun(r.RunID) {
		t.Fatal("completed run not found")
	}
	rows, e := ReadJSONL(s.Raw)
	if e != nil || len(rows) != 1 {
		t.Fatalf("jsonl rows=%d err=%v", len(rows), e)
	}
}
