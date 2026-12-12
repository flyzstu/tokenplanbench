# Usage

1. Install Go 1.22+, `sqlite3`, Python 3, and authenticate the local `omp` command.
   For mock runs, OMP and authentication are not required; Go, `sqlite3`, Python 3, and `sh` are sufficient.
2. Copy `configs/example.yaml` and set plan names/models. Keep credentials in the shell environment.
3. List and validate the dataset:

```sh
go run ./cmd/tpb dataset list --root datasets
go run ./cmd/tpb dataset validate --root datasets
```

4. Run the paired benchmark:

```sh
go run ./cmd/tpb benchmark run --config configs/example.yaml --data datasets
```

5. Generate outputs:

```sh
mkdir -p reports
go run ./cmd/tpb result export --raw .tpb/raw/exp-omp-example.jsonl --out reports/results.csv
go run ./cmd/tpb report generate --raw .tpb/raw/exp-omp-example.jsonl --out reports/exp-omp-example.html
python3 scripts/analyze.py .tpb/raw/exp-omp-example.jsonl
```

`A_then_B`, `B_then_A`, and `random` are supported. Re-running the same experiment skips run IDs already committed to SQLite. A cancelled process can therefore be resumed by invoking the same command again.

The OMP adapter does not claim API token or quota values. Those fields remain null unless a future adapter obtains them from a trustworthy source. Codex, Claude Code, Mistral Vibe, Kubernetes task containers, API Providers, and multi-agent orchestration are not part of v1.

## Portable mock experiment

From the repository root:

```sh
make run-mock
go run ./cmd/tpb result export --raw .tpb/mock/raw/exp-mock.jsonl --out reports/mock-results.csv
go run ./cmd/tpb report generate --raw .tpb/mock/raw/exp-mock.jsonl --out reports/mock-report.html
python3 scripts/analyze.py .tpb/mock/raw/exp-mock.jsonl
make test-integration
```

The checked-in config works in any checkout path, including paths containing spaces. Explicit command paths are resolved relative to process CWD before the adapter changes directory; bare executable names use PATH. All other relative configuration paths also use process CWD, not the config directory.

A fresh `exp-mock` produces six records, each scoring 100. Its workspaces, SQLite index, and raw output are under `.tpb/mock/`; report destinations come from `--out`. Re-running leaves indexed successes and failures unchanged. To run a new experiment after changing tasks or commands, copy the config and choose a new `experiment_id`; there is no failed-run retry command yet.

`make test-integration` builds the real CLI, copies fixtures into a temporary checkout with spaces in its path, and checks task artifacts, null usage fields, SQLite indexing, unchanged raw records on resume, CSV/HTML exports, Python summaries, missing executable failures, and nonzero exits. It neither calls a real model nor modifies the checked-in config.

`dataset validate` currently loads/lists tasks like `dataset list`; duplicate-ID and scoring-schema validation are not yet implemented. Execution remains sequential even if `concurrency` is greater than one.

## DeepSeek Flash comparison

Use [the dedicated workflow](deepseek-flash-comparison.md) with `datasets/deepseek-flash-v1/` and `configs/deepseek-flash-{smoke,ab,ba}.yaml`. Smoke makes 8 calls; AB/BA make 96 each. The same no-tools/high-thinking wrapper is used. The JSON adapter inherits HOME, retains separate working directories, scores final assistant text and persists raw stdout/stderr plus exit/timeout evidence. Smoke now uses `ds-flash-v1-smoke-json`; previous failed records remain intact. Rebuild existing CLI binaries before running.

For the separate fixed-`max` experiment, see [DeepSeek Flash v2](deepseek-flash-v2.md). Use `--data datasets/deepseek-flash-v2` and a track-specific config. Agent command execution requires the local `tpb-agent-v2:1` Docker image; it never falls back to running model commands on the host.

## OpenCode harness

To run paired comparisons with the local `opencode` CLI (`provider: opencode`), see [OpenCode Harness guide](opencode-harness.md) and `configs/opencode-example.yaml` / `configs/mock-opencode.yaml`.
