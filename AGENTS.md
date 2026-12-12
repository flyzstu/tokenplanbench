# Repository Guidelines

## Project Overview

TokenPlanBench is a Go CLI for comparing exactly two Token Plans against the same selected tasks and model settings. Current execution supports **OMP Agent (`omp-agent`)** and **OpenCode (`opencode`)** harnesses; results include raw JSONL, a SQLite resume index, CSV exports, and standalone HTML reports.

- A score difference does not prove plan-based model degradation. Model/version, routing, prompts, reasoning settings, quota, rate limits, and service quality are separate factors.
- Direct API providers, other agent adapters, Kubernetes task execution, multi-agent orchestration, LLM judges, weighted scores, and bootstrap confidence intervals are not implemented. The Docker command sandbox is specific to the DeepSeek v2 Agent track.

## Architecture & Data Flow

`cmd/tpb` loads experiment YAML through `config.Load`, selects task YAML through `dataset.Load`, and calls `runner.Run`. The runner loops **repetition → plan → task**, invokes `agent.Run`, scores output/workspace artifacts with `metrics.Score`, and appends a `model.Record` through `storage.Store`. Reporting reads JSONL through `metrics.Load`, then aggregates or exports it.

- **Dependency direction:** `model` is the shared leaf; `storage` depends on `model`, never `runner`; `metrics` depends on `model` and `storage`; `runner` coordinates config, dataset, agent, metrics, and storage. `internal/runner/types.go` currently aliases `model.Record`.
- **State/resume:** run IDs are `<experiment>-<plan>-<task>-r<repetition>`, shared by workspace paths and the SQLite resume key. Any indexed run is skipped, including failures. Preserve IDs when resuming; use a new experiment ID for a changed experiment. JSONL is append-only and contains fuller records than SQLite. Deleting only the index can cause duplicate raw records.
- **Execution:** sequential despite the `concurrency` field. `A_then_B`/`B_then_A` select plan order; `random` chooses once per invocation using clock parity, not a reproducible seed. Timeout uses contexts; cooldown is cancellable.
- **Isolation:** each run receives a private working directory but inherits HOME and normal OMP configuration/credential discovery. This is **not a sandbox**. Keep `allow_host_execution: false`; never fall back to unrestricted host execution when Docker is required.
- Preserve attempted-run output, errors, timestamps, and workspace paths. Never put credentials in YAML, prompts, raw records, reports, or workspaces; scope cleanup to the selected experiment under `.tpb/` or `reports/`.

## Key Directories

- `cmd/tpb/`, `internal/`: CLI wiring and narrowly scoped Go packages; see the dependency direction above.
- `configs/`: experiment templates. Relative paths resolve against process CWD, **not the config file's directory**.
- `datasets/{reasoning,coding,agent}/`: one `.yaml` task per file, with IDs such as `R001`, `C001`, `A001`.
- `datasets/deepseek-flash-v1/`: 16 versioned exact-output tasks in `ds_*` categories, excluded by the original mock category filter. Smoke/AB/BA configs pin task IDs; do not silently expand a recorded experiment.
- `datasets/deepseek-flash-v2/`, `fixtures/agent-v2/`, `sandbox/agent-v2/`: 24 no-tool and eight Docker command tasks with independent grading. Use the per-track `configs/deepseek-flash-v2-*.yaml` and do not mix v1/v2 results.
- `testdata/`: deterministic OMP-compatible fixture command; `scripts/`: raw-record analysis.
- `.tpb/`: generated workspaces, JSONL, and SQLite; `reports/`: generated CSV/HTML.
- `docs/`: architecture, usage, and historical verification evidence. Update the relevant docs and `README.md` when behavior or supported scope changes.

## Development Commands

Run from the repository root:

```sh
go mod tidy                          # bootstrap dependencies/checksums
make build                           # go build ./cmd/tpb
make test                            # go test ./...
make fmt                             # gofmt across Go sources; changes files
go vet ./...                         # standard static check; no custom linter configured
make test-integration                # isolated CLI mock workflow; no live model
make run-mock                        # repository-root mock experiment
go run ./cmd/tpb dataset list --root datasets
go run ./cmd/tpb benchmark run --config configs/example.yaml --data datasets
mkdir -p reports
go run ./cmd/tpb result export --raw .tpb/raw/exp-omp-example.jsonl --out reports/results.csv
go run ./cmd/tpb report generate --raw .tpb/raw/exp-omp-example.jsonl --out reports/report.html
python3 scripts/analyze.py .tpb/raw/exp-omp-example.jsonl
```

`make run-example` runs the real benchmark command above; it is not a harmless smoke test. `dataset validate` currently follows the same loading/listing path as `dataset list`, not a separate comprehensive validator. Resume by rerunning `benchmark run`; dedicated experiment/provider/status/resume subcommands do not exist.

## Code Conventions & Common Patterns

- Use ordinary Go packages, exported `CamelCase` names, unexported `camelCase`, and explicit `snake_case` YAML/JSON tags. Sources are gofmt-formatted; format changed files and avoid unrelated rewrites. `make fmt` excludes generated workspaces and dependency caches.
- Prefer concrete structs and explicit function arguments (`config.Config`, task slices, `agent.Request`, `storage.Store`); no DI framework, global application state store, or async framework is used. Keep cancellation in `context.Context` and subprocess execution in the agent adapter.
- Return errors through package boundaries; subprocess results carry output, duration, exit status, timeout, and error. Do not suppress infrastructure failures or replace unavailable measurements with zeros.
- Keep dependencies minimal: YAML parsing uses `gopkg.in/yaml.v3`; SQLite is deliberately accessed through the system CLI rather than a Go SQL driver/CGO. HTML uses `html/template`; CSV uses `encoding/csv`.
- Tasks require `id` and `prompt`; selection uses IDs/categories. Scoring modes: `exact`, `json_equal`, case-insensitive `contains_all`, and `file_exact`. Exact text trims whitespace and normalizes CRLF; JSON comparison preserves types, array order and number lexemes. `scoring.field` is not a dispatcher.
- Success requires both a passing deterministic score and no agent error. Failed scoring currently stores `score: null`. Unknown usage/quota/TTFT fields must stay null; distinguish provider usage, agent-reported usage, and estimates with explicit source fields if collection is added. Open-ended subjective scoring needs blind human-review support.
- **Aggregation caveat:** `internal/metrics/aggregate.go` divides score totals by all runs; `scripts/analyze.py` averages only non-null scores. Do not assume their averages agree or silently convert missing scores to zero.
- Several config fields are declarative only: `concurrency`, `parameters`, `budget_limit`, `model_version`, `output_dir`, plan `api_key_env` and `base_url`. Do not claim enforcement/forwarding; export destinations come from CLI `--out`.
- The v1 DeepSeek wrapper requests `high`. V2 requests `max`, checks route and exact active tools via RPC before prompting, and exposes only `sandbox_exec` to the Agent track. `.tpb-verdict` is written by the host wrapper after independent grading, never by model commands. The Go adapter scores only final completed assistant text or the requested artifact; raw streams and exit evidence remain in JSONL.

## Important Files

| Path | Responsibility |
| --- | --- |
| `cmd/tpb/main.go` | CLI dispatch and flags |
| `internal/config/config.go`, `internal/dataset/dataset.go` | Experiment/task schemas, defaults, loading and selection |
| `internal/runner/runner.go`, `internal/agent/omp.go`, `internal/agent/opencode.go` | Scheduling/resume, OMP/OpenCode arguments, workspace and subprocess handling |
| `internal/model/record.go`, `internal/storage/storage.go` | Nullable raw-record schema, JSONL persistence and SQLite index |
| `internal/metrics/score.go`, `internal/metrics/aggregate.go`, `internal/report/report.go` | Deterministic checks, summaries/CSV, embedded HTML template |
| `configs/example.yaml`, `configs/mock.yaml`, `testdata/mock-omp.sh` | Real/mock experiment inputs and deterministic fixture command |
| `go.mod`, `Makefile`, `Dockerfile` | Dependencies, development targets, optional container image |
| `docs/architecture.md`, `docs/usage.md`, `docs/test-report.md` | Design constraints, workflow, historical verification |

## Runtime/Tooling Preferences

- Go **1.22+** and Go modules (`module tokenplanbench`); sole direct dependency is `gopkg.in/yaml.v3 v3.0.1`, with checksums in `go.sum`. Dependency bootstrap may need network access. No Node/Bun package-manager workflow.
- `sqlite3` must be on PATH for benchmarks/storage tests. Python 3 runs the standard-library analysis script. Live OMP inherits HOME for normal authentication; never copy credentials into workspaces. Keep JSON stdout and stderr separate.
- Root `Dockerfile` is optional Go packaging. V2 Agent uses `sandbox/agent-v2/Dockerfile` and a local Docker context; both v2 tracks require Node 24 via PATH and OMP RPC. See `docs/deepseek-flash-v2.md` for offline preflight and sandbox constraints. No Node package installation is needed.
- `configs/mock.yaml` uses repository-relative paths and stores output under `.tpb/mock/`. Run from the repository root. Explicit executable paths are resolved against process CWD in `config.Load`, before changing into the workspace; bare commands retain PATH lookup. Keep `testdata/mock-omp.sh` executable.

## Testing & QA

- Tests use standard-library `testing`, colocated `*_test.go`, and `t.TempDir()`. Unit coverage includes deterministic scoring, dataset ID filtering, the empty-workspace guard, and JSONL/SQLite round-trip/resume lookup. No coverage threshold is configured.
- Run changed-package tests and `go test ./...` after code changes. The full suite includes `cmd/tpb/main_test.go`, which builds the CLI and requires `sqlite3`, Python 3, and `sh`; it does not call OMP. Config validation, statistical edge cases, and real OMP execution still need separate coverage.
- Keep storage tests dependent on `model.Record`, not `runner.Record`; importing `runner` from `package storage` creates a test import cycle.
- `make test-integration` checks six successful records, artifact content, null metrics, SQLite indexing, resume without re-execution, CSV/HTML exports, Python summaries, and startup/nonzero-exit failures in a temporary checkout with spaces. `make run-mock` writes `.tpb/mock/raw/exp-mock.jsonl`; rerunning skips indexed failures as well as successes.
- For OMP adapter changes, also smoke-test `omp --print --no-session --no-tools` with a harmless prompt in a dedicated temporary workspace, subject to credential/workspace restrictions.
- For v2, run `python3 scripts/check-v2-answers.py` (PyYAML and fixed Go/Node/Python snippets) and the model-free `--preflight` for each route/track. A paid model run is not part of preparation.
- `docs/test-report.md` distinguishes current verification from historical missing-Go/image-pull blockers. Report only executed checks; a mock pass does not establish live OMP authentication, sandbox safety, crash-atomic recovery, or correct statistics for missing scores.
