package agent

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestOpenCodeArgs(t *testing.T) {
	got := openCodeArgs(Request{Provider: "opencode", Model: "opencode/deepseek-v4.1-flash-free", Prompt: "- leading dash"})
	want := []string{"run", "--format", "json", "--archived", "--standalone", "--auto", "--model", "opencode/deepseek-v4.1-flash-free", "--", "- leading dash"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	noModel := openCodeArgs(Request{Provider: "opencode", Prompt: "hello"})
	wantNoModel := []string{"run", "--format", "json", "--archived", "--standalone", "--auto", "--", "hello"}
	if !reflect.DeepEqual(noModel, wantNoModel) {
		t.Fatalf("got %q, want %q", noModel, wantNoModel)
	}
}

func TestOpenCodeFinalText(t *testing.T) {
	stepStart := `{"type":"step_start","part":{"type":"step-start"}}`
	stepFinishStop := `{"type":"step_finish","part":{"type":"step-finish","reason":"stop"}}`
	valid := stepStart + "\n" + `{"type":"text","part":{"type":"text","text":"o"}}` + "\n" + `{"type":"text","part":{"type":"text","text":"k"}}` + "\n" + stepFinishStop
	multiStep := strings.Join([]string{
		stepStart,
		`{"type":"text","part":{"type":"text","text":"checking..."}}`,
		`{"type":"tool_use","part":{"type":"tool","tool":"write"}}`,
		`{"type":"step_finish","part":{"type":"step-finish","reason":"tool-calls"}}`,
		stepStart,
		`{"type":"text","part":{"type":"text","text":"DONE"}}`,
		stepFinishStop,
	}, "\n")

	for _, tc := range []struct{ name, raw, want, wantErr string }{
		{"single step concatenated", valid, "ok", ""},
		{"multi step uses final step only", multiStep, "DONE", ""},
		{"large intermediate event", `{"type":"tool_use","part":{"output":"` + strings.Repeat("x", 70000) + `"}}` + "\n" + valid, "ok", ""},
		{"missing finish", stepStart + "\n" + `{"type":"text","part":{"type":"text","text":"ok"}}`, "", "missing completed step_finish"},
		{"incomplete next step", valid + "\n" + stepStart, "", "missing completed step_finish"},
		{"bad JSON", valid + "\nbroken", "", "OpenCode JSON stream"},
		{"error object", `{"type":"error","error":{"type":"provider.no-route","message":"Model unavailable"}}`, "", "Model unavailable"},
		{"error string", `{"type":"error","error":"rate limited"}`, "", "rate limited"},
		{"error legacy data", `{"type":"error","error":{"name":"APIError","data":{"message":"bad key"}}}`, "", "bad key"},
		{"error empty", `{"type":"error"}`, "", "emitted an error event"},
		{"tool-calls stop reason", stepStart + "\n" + `{"type":"text","part":{"type":"text","text":"hi"}}` + "\n" + `{"type":"step_finish","part":{"type":"step-finish","reason":"tool-calls"}}`, "", "not a completed answer"},
		{"length stop reason", stepStart + "\n" + `{"type":"text","part":{"type":"text","text":"hi"}}` + "\n" + `{"type":"step_finish","part":{"type":"step-finish","reason":"length"}}`, "", "not a completed answer"},
		{"empty text", stepStart + "\n" + stepFinishStop, "", "has no text"},
		{"whitespace text", stepStart + "\n" + `{"type":"text","part":{"type":"text","text":" \n\t "}}` + "\n" + stepFinishStop, "", "has no text"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := openCodeFinalText([]byte(tc.raw))
			if tc.wantErr == "" {
				if err != nil || got != tc.want {
					t.Fatalf("got %q, %v; want %q, nil", got, err, tc.want)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got %q, %v; want error containing %q", got, err, tc.wantErr)
			}
		})
	}
}

func TestRunUnsupportedProvider(t *testing.T) {
	r := Run(context.Background(), Request{Provider: "unknown", Command: "true", Workspace: t.TempDir(), Timeout: time.Second})
	if r.Error == nil || !strings.Contains(r.Error.Error(), "unsupported agent provider") {
		t.Fatalf("expected unsupported provider error, got %+v", r)
	}
}

func TestRunOpenCodeProcess(t *testing.T) {
	if os.Getenv("TPB_OC_CHILD") == "1" {
		mode := os.Getenv("TPB_OC_MODE")
		if mode == "exit" {
			os.Stderr.WriteString("opencode failed")
			os.Exit(5)
		}
		wd, _ := os.Getwd()
		payload, _ := json.Marshal(wd + "|" + os.Getenv("TPB_OC_ARGS"))
		os.Stderr.WriteString("oc diagnostic")
		os.Stdout.WriteString(`{"type":"step_start","part":{"type":"step-start"}}` + "\n")
		os.Stdout.WriteString(`{"type":"text","part":{"type":"text","text":` + string(payload) + `}}` + "\n")
		os.Stdout.WriteString(`{"type":"step_finish","part":{"type":"step-finish","reason":"stop"}}` + "\n")
		os.Exit(0)
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	wrapper := filepath.Join(root, "mock-opencode")
	script := "#!/bin/sh\nTPB_OC_ARGS=\"$*\" exec \"$TPB_OC_BINARY\" -test.run=^TestRunOpenCodeProcess$\n"
	if err := os.WriteFile(wrapper, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}

	ws := filepath.Join(root, "ok")
	r := Run(context.Background(), Request{
		Provider:    "opencode",
		Command:     wrapper,
		Model:       "opencode/deepseek-v4.1-flash-free",
		Prompt:      "hello world",
		Workspace:   ws,
		Environment: map[string]string{"TPB_OC_CHILD": "1", "TPB_OC_MODE": "ok", "TPB_OC_BINARY": binary},
	})
	wantArgs := "run --format json --archived --standalone --auto --model opencode/deepseek-v4.1-flash-free -- hello world"
	if r.Error != nil || r.Output != ws+"|"+wantArgs || r.Stderr != "oc diagnostic" || r.ExitCode != 0 {
		t.Fatalf("unexpected opencode run result: %+v", r)
	}

	rErr := Run(context.Background(), Request{
		Provider:    "opencode",
		Command:     wrapper,
		Prompt:      "hello",
		Workspace:   filepath.Join(root, "exit"),
		Environment: map[string]string{"TPB_OC_CHILD": "1", "TPB_OC_MODE": "exit", "TPB_OC_BINARY": binary},
	})
	if rErr.Error == nil || rErr.ExitCode != 5 || rErr.Stderr != "opencode failed" {
		t.Fatalf("unexpected opencode error result: %+v", rErr)
	}
}
