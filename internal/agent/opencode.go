package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func openCodeArgs(r Request) []string {
	args := []string{"run", "--format", "json", "--archived", "--standalone", "--auto"}
	if r.Model != "" {
		args = append(args, "--model", r.Model)
	}
	return append(args, "--", r.Prompt)
}

// openCodeFinalText accepts only a completed final assistant step from `opencode run --format json`.
func openCodeFinalText(raw []byte) (string, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	var stepText strings.Builder
	var finalAnswer string
	var stopReason string
	finished := false

	for {
		var event struct {
			Type  string          `json:"type"`
			Error json.RawMessage `json:"error"`
			Part  struct {
				Type   string `json:"type"`
				Text   string `json:"text"`
				Reason string `json:"reason"`
			} `json:"part"`
		}
		if err := decoder.Decode(&event); err == io.EOF {
			break
		} else if err != nil {
			return "", fmt.Errorf("OpenCode JSON stream: %w", err)
		}
		switch event.Type {
		case "error":
			if msg := openCodeErrorMessage(event.Error); msg != "" {
				return "", fmt.Errorf("OpenCode error: %s", msg)
			}
			return "", fmt.Errorf("OpenCode emitted an error event; see raw stdout")
		case "step_start":
			stepText.Reset()
			finalAnswer = ""
			stopReason = ""
			finished = false
		case "text":
			stepText.WriteString(event.Part.Text)
		case "step_finish":
			finalAnswer = stepText.String()
			stopReason = event.Part.Reason
			finished = true
		}
	}
	if !finished {
		return "", fmt.Errorf("OpenCode stream missing completed step_finish")
	}
	if stopReason != "stop" {
		return "", fmt.Errorf("OpenCode final stop reason %q is not a completed answer", stopReason)
	}
	if strings.TrimSpace(finalAnswer) == "" {
		return "", fmt.Errorf("OpenCode final assistant step has no text")
	}
	return finalAnswer, nil
}

func openCodeErrorMessage(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	var asString string
	if err := json.Unmarshal(trimmed, &asString); err == nil && strings.TrimSpace(asString) != "" {
		return strings.TrimSpace(asString)
	}
	var obj struct {
		Type    string `json:"type"`
		Name    string `json:"name"`
		Message string `json:"message"`
		Data    struct {
			Message string `json:"message"`
		} `json:"data"`
	}
	if err := json.Unmarshal(trimmed, &obj); err == nil {
		for _, candidate := range []string{obj.Message, obj.Data.Message, obj.Type, obj.Name} {
			if strings.TrimSpace(candidate) != "" {
				return strings.TrimSpace(candidate)
			}
		}
	}
	return ""
}
