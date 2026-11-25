package model

import "time"

type Record struct {
	ExperimentID       string    `json:"experiment_id"`
	RunID              string    `json:"run_id"`
	Plan               string    `json:"plan"`
	Provider           string    `json:"provider"`
	Model              string    `json:"model"`
	TaskID             string    `json:"task_id"`
	Category           string    `json:"category"`
	Success            bool      `json:"success"`
	Score              *float64  `json:"score"`
	InputTokens        *int      `json:"input_tokens"`
	OutputTokens       *int      `json:"output_tokens"`
	ReasoningTokens    *int      `json:"reasoning_tokens"`
	ToolCalls          *int      `json:"tool_calls"`
	RetryCount         int       `json:"retry_count"`
	LatencyMS          int64     `json:"latency_ms"`
	TTFTMS             *int64    `json:"ttft_ms"`
	TokensPerSecond    *float64  `json:"tokens_per_second"`
	QuotaBefore        *float64  `json:"quota_before"`
	QuotaAfter         *float64  `json:"quota_after"`
	QuotaUnit          *string   `json:"quota_unit"`
	HumanInterventions int       `json:"human_interventions"`
	Error              *string   `json:"error"`
	Output             string    `json:"output"`
	RawStdout          string    `json:"raw_stdout"`
	Stderr             string    `json:"stderr"`
	ExitCode           *int      `json:"exit_code"`
	TimedOut           bool      `json:"timed_out"`
	Workspace          string    `json:"workspace"`
	StartedAt          time.Time `json:"started_at"`
	FinishedAt         time.Time `json:"finished_at"`
}
