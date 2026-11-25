# Architecture

TokenPlanBench v1 uses a deterministic task runner around the local OMP CLI.

- `cmd/tpb`: command parsing and user-facing errors.
- `internal/config`: YAML validation, plan and execution settings.
- `internal/dataset`: independent YAML task definitions and selection filters.
- `internal/agent`: absolute per-run working directory, inherited HOME for normal configuration/auth discovery, JSON stdout, separate stderr, context timeout and workspace guard.
- `internal/runner`: identical task sequence across two plans, repetitions, ordering, cooldown, and SQLite-based resume.
- `internal/model`: shared run record. Null pointers represent unavailable token/quota values.
- `internal/storage`: append-only JSONL plus SQLite index via the system `sqlite3` executable.
- `internal/metrics`: deterministic scoring and plan summaries.
- `internal/report`: standalone HTML output.

A run is identified by `experiment-plan-task-repetition`. The SQLite primary key makes resume idempotent. Raw output remains in JSONL even when scoring fails. Scores are not inferred from missing token or quota fields.

The generic OMP adapter isolates the working directory only; its inherited HOME and environment are not a sandbox. `allow_host_execution: false` rejects missing workspaces. Only the dedicated v2 Agent wrapper constrains model-issued commands to Docker. Never copy credentials into workspaces.

The same model/provider parameters should be kept equal between plans unless the experiment intentionally measures a configuration difference. Reports must treat model, routing, reasoning settings, quota, and service quality as separate variables.

## Executable paths and deterministic integration

`config.Load` resolves explicit relative plan command paths (containing a path separator) against process CWD. Bare commands retain PATH lookup semantics. Resolution must happen before `agent.Run` switches to the isolated workspace. Other relative configuration paths remain CWD-relative.

`configs/mock.yaml` uses the repository fixture command and stores state under `.tpb/mock/`. `cmd/tpb/main_test.go` builds the real CLI and exercises six successful runs, workspace artifacts, SQLite/JSONL consistency, resume without invocation, CSV/HTML output, Python analysis, startup failures, and nonzero-exit persistence in a disposable checkout. It runs as part of `go test ./...` and does not require OMP.

Resume skips every indexed run, including failures. It does not compare changed configuration or task contents; use a new experiment ID for a changed experiment. JSONL append and SQLite insertion are not an atomic transaction, so crash-consistent recovery remains outside this integration guarantee.

The initial Go baseline now uses `model.Record` directly in storage tests, avoiding a storage-test → runner → storage import cycle. Sources are gofmt-formatted and dependency checksums are committed. Workspace isolation remains directory/environment isolation, not a sandbox.

## Controlled route-comparison inputs

The 16-task DeepSeek suite pins task IDs and uses the same no-tools/high-thinking wrapper for both routes. Provider extensions remain enabled. The adapter passes `--print --no-session --mode json --cwd <workspace>` and inherits HOME. It accepts only the last assistant message of `agent_end`, with `stopReason: stop` and nonempty text. Malformed JSON, absent completion, abnormal stop, nonzero exit or timeout fail execution. JSONL retains `raw_stdout`, `stderr`, nullable `exit_code`, and `timed_out`; SQLite remains a resume index. Record reads use a JSON decoder to support events exceeding 64 KiB.

## Fixed-max v2 tracks

`scripts/omp-agent-max.mjs` adapts OMP RPC into the JSON event stream consumed by the Go adapter. Both tracks request `max` and verify the selected route, effort, and exact tool inventory before submitting a prompt. The reasoning track registers no tools; the Agent track registers only `sandbox_exec` and blocks other tool execution in the OMP extension policy. `--no-tools` alone does not suppress all ambient tools in OMP 19.1.1.

`sandbox/agent-v2/containers.mjs` creates a bounded, disposable Docker tmpfs workspace per Agent attempt. Commands execute in separate non-root, network-disabled containers sharing that workspace. The independent grader mounts it read-only with the original fixture and checker. Only the trusted wrapper writes the scored verdict on the host. The OMP subprocess still inherits authentication; its environment is not forwarded to command containers. See the [v2 workflow](deepseek-flash-v2.md) for limits and setup.
