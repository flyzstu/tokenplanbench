package dataset

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSelection(t *testing.T) {
	d := t.TempDir()
	if e := os.WriteFile(filepath.Join(d, "a.yaml"), []byte("id: A\nprompt: p\ncategory: x\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(d, "b.yaml"), []byte("id: B\nprompt: p\ncategory: y\n"), 0600); e != nil {
		t.Fatal(e)
	}
	rows, e := Load(d, map[string]bool{"B": true}, nil)
	if e != nil || len(rows) != 1 || rows[0].ID != "B" {
		t.Fatalf("rows=%+v err=%v", rows, e)
	}
}
