# TokenPlanBench

TokenPlanBench (TPB) compares the same model and task set under two token plans. It supports the local OMP Agent CLI (`provider: omp-agent`) and the OpenCode CLI harness (`provider: opencode`), keeping raw execution records so plan effects are not confused with model or prompt differences.

## Current scope

Implemented: YAML experiment configuration, two-plan A/B and B/A execution order, repetitions, SQLite run index, JSONL raw records, deterministic exact/contains/file scoring, isolated OMP workspaces, timeout/cooldown, resume by run ID, CSV export library, HTML report, Python summary script, Docker build environment, and initial reasoning/coding/agent tasks.

Not implemented in v1: OpenAI-compatible API provider, Anthropic/Gemini/Mistral providers, Codex/Claude Code/Mistral Vibe adapters, Kubernetes-in-Docker benchmark execution, multi-agent orchestration, quota API collection, and LLM judge scoring. Missing token/quota fields remain null; no values are inferred.

## Requirements

- Go 1.22+ (compile and tests)
- Python 3 (analysis and CLI integration tests)
- `sqlite3` command
- OMP CLI (`omp`) or OpenCode CLI (`opencode`) for live runs
- Docker for the optional build image or the DeepSeek v2 Agent track; v2 wrappers also require Node 24.

Dependency checksums are committed in `go.sum`. Use `go mod download` to bootstrap a fresh checkout.

## Configure two plans

Edit `configs/example.yaml` (OMP) or `configs/opencode-example.yaml` (OpenCode). Each plan has an independent `id`, `name`, optional `provider` override (`omp-agent` or `opencode`), `command`, `model`, and environment map. Keep API keys in the environment or a secret manager; do not put them in YAML or prompts. `allow_host_execution` is false by default and should remain false for agent tasks.

## First benchmark

```sh
go run ./cmd/tpb dataset list --root datasets
go run ./cmd/tpb benchmark run --config configs/example.yaml --data datasets
go run ./cmd/tpb report generate --raw .tpb/raw/exp-omp-example.jsonl --out reports/exp-omp-example.html
python3 scripts/analyze.py .tpb/raw/exp-omp-example.jsonl
```

The benchmark creates one workspace per run under `.tpb/workspaces`, a SQLite index at `.tpb/tokenplanbench.sqlite`, and append-only raw JSONL under `.tpb/raw`. Re-running resumes completed run IDs. A real OMP run requires authenticated OMP configuration; no live API test is performed by default.

## Deterministic mock workflow

Run from the repository root; no OMP authentication or model access is needed:

```sh
make run-mock
go run ./cmd/tpb result export --raw .tpb/mock/raw/exp-mock.jsonl --out reports/mock-results.csv
go run ./cmd/tpb report generate --raw .tpb/mock/raw/exp-mock.jsonl --out reports/mock-report.html
python3 scripts/analyze.py .tpb/mock/raw/exp-mock.jsonl
```

A fresh experiment produces six successful records (three tasks per plan). Re-running skips indexed runs, including failures, and does not append duplicate records. Mock output is separate from real experiments under `.tpb/mock/`. Configuration paths are relative to process CWD; explicit command paths such as `./testdata/mock-omp.sh` are resolved before entering the run workspace. Bare commands such as `omp` still use PATH.

## DeepSeek Flash route comparison

The versioned 16-task suite and smoke/AB/BA configs compare `commandcode/deepseek/deepseek-v4.1-flash` against `nanorouter/deepseek-v4-1-flash-1017` through the same no-tools OMP wrapper. See [the comparison workflow](docs/deepseek-flash-comparison.md) for controls, commands, authentication caveats and scoring limitations. Model identifiers are user-supplied; no live provider call was made while preparing these inputs.

The [v2 workflow](docs/deepseek-flash-v2.md) requests `max` on both routes and separates 24 no-tool tasks from eight Docker-constrained Agent command tasks. Each track has its own smoke, AB, and BA configs. Run the local preflight before submitting model prompts.

## Same model, two providers

`configs/gpt-sol-smoke.yaml` and `configs/gpt-sol-full.yaml` route the same wire model ID `gpt-6.1-sol` through `timicc` and `nanorouter` under one harness at `--thinking=max`. See [the provider comparison](docs/gpt-sol-route-comparison.md) for why OMP needs `--tools read` here, why the thinking level dominates the default-`high` results, and how to read them without over-claiming.

## OpenCode harness

TokenPlanBench also supports the local OpenCode CLI (`provider: opencode`). See [the OpenCode harness guide](docs/opencode-harness.md) for binary installation, `configs/opencode-example.yaml`, offline mock verification (`configs/mock-opencode.yaml`), and local run instructions.

## Testing

```sh
make test                 # includes CLI mock integration; needs sqlite3, Python 3 and sh
make test-integration     # fresh isolated mock workflow, exports, failures and resume
make build
make vet
make fmt                  # formats project Go sources only
```

Docker build fallback:

```sh
docker build -t tokenplanbench:dev .
docker run --rm -v "$PWD:/workspace" tokenplanbench:dev dataset list --root /workspace/datasets
```

## Architecture

`cmd/tpb` loads config/tasks; `internal/runner` schedules both plans and resumes SQLite run IDs. `internal/agent` uses an isolated working directory, inherited HOME, timeout and JSON mode; only completed final assistant text is scored. JSONL retains raw stdout, stderr, exit code and timeout. `internal/storage` persists JSONL and a SQLite index through `sqlite3`; `internal/metrics` scores/aggregates and `internal/report` emits HTML.

The report labels task-level results only. It does not claim that a plan changes model intelligence: model, routing, configuration, quota, latency, and execution environment are separate experimental factors and must be compared from the recorded configuration and raw events.
