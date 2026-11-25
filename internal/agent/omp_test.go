package agent

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunRequiresWorkspace(t *testing.T) {
	r := Run(context.Background(), Request{Command: "true", Timeout: time.Second})
	if r.Error == nil {
		t.Fatal("expected isolated workspace error")
	}
}

func TestFinalText(t *testing.T) {
	valid := `{"type":"agent_end","messages":[{"role":"assistant","stopReason":"stop","content":[{"type":"thinking","thinking":"private"},{"type":"text","text":"o"},{"type":"text","text":"k"}]}]}`
	for _, tc := range []struct{ name, raw, want string }{
		{"final text only", `{"type":"message_update"}` + "\n" + valid, "ok"},
		{"large event", `{"type":"delta","text":"` + strings.Repeat("x", 70000) + `"}` + "\n" + valid, "ok"},
		{"missing end", `{"type":"agent_start"}`, ""},
		{"bad JSON", valid + "broken", ""},
		{"error event", valid + `{"type":"error"}`, ""},
		{"incomplete next turn", valid + `{"type":"agent_start"}`, ""},
		{"truncated answer", strings.Replace(valid, `"stopReason":"stop"`, `"stopReason":"length"`, 1), ""},
		{"provider error", strings.Replace(valid, `"stopReason":"stop"`, `"stopReason":"error"`, 1), ""},
		{"not assistant", strings.Replace(valid, `"role":"assistant"`, `"role":"user"`, 1), ""},
		{"no text", `{"type":"agent_end","messages":[{"role":"assistant","stopReason":"stop","content":[]}]}`, ""},
		{"empty messages", `{"type":"agent_end","messages":[]}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := finalText([]byte(tc.raw))
			if got != tc.want || (err != nil) != (tc.want == "") {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestRunJSONProcess(t *testing.T) {
	// Use the test executable as a deterministic child, without shell dependencies.
	if os.Getenv("TPB_TEST_CHILD") == "1" {
		mode := os.Getenv("TPB_TEST_MODE")
		if mode == "timeout" {
			time.Sleep(5 * time.Second)
			os.Exit(0)
		}
		if mode == "exit" {
			os.Stderr.WriteString("provider unavailable")
			os.Exit(7)
		}
		if mode == "malformed" {
			os.Stdout.WriteString("not JSON")
			os.Exit(0)
		}
		wd, _ := os.Getwd()
		text, _ := json.Marshal(wd + "|" + os.Getenv("HOME"))
		os.Stderr.WriteString("diagnostic, not answer")
		os.Stdout.WriteString(`{"type":"agent_end","messages":[{"role":"assistant","stopReason":"stop","content":[{"type":"text","text":` + string(text) + `}]}]}`)
		os.Exit(0)
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// A wrapper strips OMP arguments before launching the helper test.
	root := t.TempDir()
	wrapper := filepath.Join(root, "mock-omp")
	script := "#!/bin/sh\nexec \"$TPB_TEST_BINARY\" -test.run=^TestRunJSONProcess$\n"
	if err := os.WriteFile(wrapper, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", filepath.Join(root, "user-home"))
	for _, mode := range []string{"ok", "exit", "malformed", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			cancel := func() {}
			if mode == "timeout" {
				ctx, cancel = context.WithTimeout(ctx, 200*time.Millisecond)
			}
			defer cancel()
			ws := filepath.Join(root, mode)
			r := Run(ctx, Request{Command: wrapper, Workspace: ws, Environment: map[string]string{"TPB_TEST_CHILD": "1", "TPB_TEST_MODE": mode, "TPB_TEST_BINARY": binary}})
			if mode == "ok" {
				if r.Error != nil || r.Output != ws+"|"+os.Getenv("HOME") || r.Stderr != "diagnostic, not answer" || r.RawStdout == "" || r.ExitCode != 0 {
					t.Fatalf("incorrect stream/environment handling: %+v", r)
				}
			} else if r.Error == nil || r.Output != "" {
				t.Fatalf("failed execution accepted: %+v", r)
			}
			if mode == "exit" && (r.ExitCode != 7 || r.Stderr != "provider unavailable") {
				t.Fatalf("lost exit evidence: %+v", r)
			}
			if mode == "timeout" && !r.TimedOut {
				t.Fatal("timeout not recorded")
			}
		})
	}
}
