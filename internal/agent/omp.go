package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Request struct {
	Provider           string
	Command            string
	Prompt             string
	Workspace          string
	Model              string
	Environment        map[string]string
	Timeout            time.Duration
	AllowHostExecution bool
}
type Result struct {
	Output    string
	RawStdout string
	Stderr    string
	ExitCode  int
	TimedOut  bool
	Duration  time.Duration
	Error     error
}

func Run(ctx context.Context, r Request) Result {
	start := time.Now()
	if r.Workspace == "" && !r.AllowHostExecution {
		return Result{ExitCode: -1, Duration: time.Since(start), Error: fmt.Errorf("isolated workspace required")}
	}
	if r.Workspace == "" {
		r.Workspace = "."
	}
	absWorkspace, err := filepath.Abs(r.Workspace)
	if err != nil {
		return Result{ExitCode: -1, Duration: time.Since(start), Error: err}
	}
	if err := os.MkdirAll(absWorkspace, 0700); err != nil {
		return Result{ExitCode: -1, Duration: time.Since(start), Error: err}
	}
	args, err := buildArgs(r, absWorkspace)
	if err != nil {
		return Result{ExitCode: -1, Duration: time.Since(start), Error: err}
	}
	cmd := exec.CommandContext(ctx, r.Command, args...)
	// Give sandbox wrappers time to stop children and remove their temporary volumes.
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 25 * time.Second
	cmd.Dir = absWorkspace
	cmd.Env = os.Environ()
	for k, v := range r.Environment {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	res := Result{RawStdout: stdout.String(), Stderr: stderr.String(), Duration: time.Since(start), ExitCode: -1}
	if cmd.ProcessState != nil {
		res.ExitCode = cmd.ProcessState.ExitCode()
	}
	if ctx.Err() != nil {
		res.TimedOut = ctx.Err() == context.DeadlineExceeded
		res.Error = ctx.Err()
	} else if err != nil {
		res.Error = err
	} else {
		res.Output, res.Error = parseOutput(r.Provider, stdout.Bytes())
	}
	return res
}

func buildArgs(r Request, absWorkspace string) ([]string, error) {
	switch r.Provider {
	case "", "omp-agent":
		args := []string{"--print", "--no-session", "--mode", "json", "--cwd", absWorkspace}
		if r.Model != "" {
			args = append(args, "--model", r.Model)
		}
		return append(args, r.Prompt), nil
	case "opencode":
		return openCodeArgs(r), nil
	default:
		return nil, fmt.Errorf("unsupported agent provider %q", r.Provider)
	}
}

func parseOutput(provider string, raw []byte) (string, error) {
	switch provider {
	case "", "omp-agent":
		return finalText(raw)
	case "opencode":
		return openCodeFinalText(raw)
	default:
		return "", fmt.Errorf("unsupported agent provider %q", provider)
	}
}

// finalText accepts only a completed final assistant message, never deltas or logs.
func finalText(raw []byte) (string, error) {
	var final struct {
		Role       string `json:"role"`
		StopReason string `json:"stopReason"`
		Content    []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	found := false
	for {
		var event struct {
			Type     string            `json:"type"`
			Messages []json.RawMessage `json:"messages"`
		}
		if err := decoder.Decode(&event); err == io.EOF {
			break
		} else if err != nil {
			return "", fmt.Errorf("OMP JSON stream: %w", err)
		}
		if event.Type == "error" {
			return "", fmt.Errorf("OMP emitted an error event; see raw stdout")
		}
		if event.Type == "agent_start" {
			found = false
		}
		if event.Type != "agent_end" {
			continue
		}
		if len(event.Messages) == 0 {
			return "", fmt.Errorf("OMP agent_end has no messages")
		}
		// Reset before decoding so absent fields cannot reuse an earlier answer.
		final.Role, final.StopReason, final.Content = "", "", nil
		if err := json.Unmarshal(event.Messages[len(event.Messages)-1], &final); err != nil {
			return "", fmt.Errorf("OMP final message: %w", err)
		}
		found = true
	}
	if !found || final.Role != "assistant" {
		return "", fmt.Errorf("OMP stream missing final assistant agent_end")
	}
	if final.StopReason != "stop" {
		return "", fmt.Errorf("OMP final stop reason %q is not a completed answer", final.StopReason)
	}
	var answer strings.Builder
	for _, block := range final.Content {
		if block.Type == "text" {
			answer.WriteString(block.Text)
		}
	}
	if strings.TrimSpace(answer.String()) == "" {
		return "", fmt.Errorf("OMP final assistant message has no text")
	}
	return answer.String(), nil
}
