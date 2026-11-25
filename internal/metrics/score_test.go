package metrics

import (
	"os"
	"path/filepath"
	"testing"
	"tokenplanbench/internal/dataset"
)

func TestScoreDeterministicModes(t *testing.T) {
	if score, ok := Score(dataset.Task{Expected: "yes", Scoring: dataset.Scoring{Type: "exact"}}, " yes\n", "."); !ok || score != 100 {
		t.Fatalf("exact score = %v %v", score, ok)
	}
	if score, ok := Score(dataset.Task{ExpectedContains: []string{"alpha", "beta"}, Scoring: dataset.Scoring{Type: "contains_all"}}, "alpha and beta", "."); !ok || score != 100 {
		t.Fatalf("contains score = %v %v", score, ok)
	}
	dir := t.TempDir()
	if e := os.WriteFile(filepath.Join(dir, "answer.txt"), []byte("ok\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if score, ok := Score(dataset.Task{ExpectedFile: "answer.txt", ExpectedContent: "ok", Scoring: dataset.Scoring{Type: "file_exact"}}, "", dir); !ok || score != 100 {
		t.Fatalf("file score = %v %v", score, ok)
	}
}

func TestScoreJSONEqual(t *testing.T) {
	task := dataset.Task{Expected: `{"items":[9007199254740993,false,""],"count":3}`, Scoring: dataset.Scoring{Type: "json_equal"}}
	for _, tc := range []struct {
		answer string
		pass   bool
	}{
		{`{ "count": 3, "items": [9007199254740993, false, ""] }`, true},
		{`{"count":3,"items":[9007199254740992,false,""]}`, false},
		{`{"count":3,"items":[false,9007199254740993,""]}`, false},
		{`{"count":3,"items":[9007199254740993,0,""]}`, false},
		{task.Expected + ` null`, false},
	} {
		if _, got := Score(task, tc.answer, ""); got != tc.pass {
			t.Errorf("Score(%s) = %t, want %t", tc.answer, got, tc.pass)
		}
	}
}
