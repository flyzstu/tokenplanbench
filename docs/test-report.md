# Test Report

## Current verification — 2026-11-24

Verified with Go 1.26.4 on Linux/amd64, using workspace-local Go build/module caches and temporary directories. Go 1.22 is the declared minimum; this run did not test that minimum version.

- `go mod tidy`: passed; dependency checksums are committed in `go.sum`.
- `gofmt`: applied to project Go sources.
- `make test` (`go test ./...`): passed, including `TestMockWorkflow`.
- `make vet` (`go vet ./...`): passed.
- `make build` (`go build ./cmd/tpb`): passed.
- `go test ./cmd/tpb -run '^TestMockWorkflow$' -count=1 -v`: passed.
- `make run-mock`: completed three tasks per plan with the portable checked-in configuration.
- `./tpb result export --raw .tpb/mock/raw/exp-mock.jsonl --out reports/mock-results.csv`: passed.
- `./tpb report generate --raw .tpb/mock/raw/exp-mock.jsonl --out reports/mock-report.html`: passed.
- `python3 scripts/analyze.py .tpb/mock/raw/exp-mock.jsonl`: returned three tasks, success rate 1.0, average score 100 for each plan.

## Integration guarantees exercised

`cmd/tpb/main_test.go` builds and launches the real CLI in a disposable checkout whose path contains spaces. No real OMP/model call is made. Assertions cover:

- Six ordered, unique records for three tasks × two plans; each succeeds with score 100.
- Expected workspace file contents, timestamps, output, and null unavailable usage/quota metrics.
- Six SQLite index entries and matching JSONL results.
- Resume leaves raw records byte-identical and does not invoke the fixture executable again.
- CSV preserves per-run identities and results; HTML includes every run ID; Python emits correct plan summaries.
- Missing-executable launches and nonzero exits persist failure evidence; rerunning skips indexed failures without duplicating raw records.

The implementation repairs the storage-test import cycle and unused adapter import, resolves explicit relative command paths before entering workspaces, and corrects the reasoning mock trigger to match the actual task prompt.

## Not established by this run

- Live OMP authentication/model behavior was not tested. The adapter import cleanup changes no execution behavior.
- Docker builds, sandbox enforcement, crash-atomic JSONL/SQLite recovery, timeout handling, and statistical correctness for missing scores are not covered by this verification.
- Workspace-local HOME and working directories are not a security sandbox.
- Resume currently skips failed runs too; it does not validate unchanged task/config contents.

## Historical evidence

An earlier workstation run recorded YAML/task checks, SQLite and Python smoke checks, and live OMP no-tools/workspace checks. At that time Go was missing and a Docker image pull timed out, so Go tests/builds were not executed. Those historical blockers are superseded by the current Go checks above, not by a new Docker or live OMP verification.

## DeepSeek comparison inputs — offline verification

- Parsed all 16 task YAML files and checked unique IDs/round-trip content. Independently enumerated four reasoning answers and evaluated the fixed Go/Python/JavaScript/SQLite snippets to check code-task answers.
- `sh -n scripts/omp-compare.sh`, CLI build and listing the 16-task suite passed.
- Ran isolated copies of smoke/AB/BA configurations against a temporary fake OMP command: 8/96/96 records, with actual model and wrapper arguments, scoring, scheduling order, byte-identical resume, CSV row counts and HTML run IDs checked. Only temporary copies used zero cooldown.
- These 200 fixture records are harness verification, not model performance. No live model call, credential read or online registration/authentication verification was performed. Temporary fixtures were removed after verification.
- Usage and statistical caveats are documented in `docs/deepseek-flash-comparison.md`; this preparation does not fix the existing missing-score aggregation discrepancy.

## OMP JSON execution — 2026-11-25

- HOME is inherited, working directories remain separate, and only completed final JSON assistant text is scored. JSONL retains raw stdout, stderr, exit code and timeout.
- Adapter regressions cover malformed/large JSON, missing completion, error events, abnormal stops, nontext exclusion, inherited HOME, working directory, stderr separation, nonzero exit and timeout. CLI integration checks persisted stream separation.
- `go test ./internal/agent ./internal/storage ./cmd/tpb`, `go test ./...` and `go vet ./...` passed.
- Real smoke `ds-flash-v1-smoke-json`: all 8 calls completed normally; CommandCode 3/4 (median 5796 ms), NanoRouter 4/4 (median 3288 ms). CommandCode's DS-C01 was an answer error. This small sample is not a model-quality conclusion. Old authentication failures remain preserved; no credential files were read/copied.

## DeepSeek v2 preparation — 2026-11-25

- `python3 scripts/check-v2-answers.py` passed for 24 tasks, including actual execution of six fixed code snippets. CLI dataset listing loaded all 32 v2 tasks. `go test ./...`, `go vet ./...`, and CLI build passed.
- OMP 19.1.1 RPC preflight confirmed each requested route at `max`, with no active tools on the reasoning track and only `sandbox_exec` on Agent. No prompts were sent through either live route.
- All eight Docker graders rejected original fixtures and accepted reference outputs. A deliberate input mutation was rejected. Verified non-root UID, loopback-only networking, read-only system files, and no accessible grader, original fixture or Docker socket in command containers.
- Real CLI smoke through a temporary RPC fixture produced 8/8 reasoning and 4/4 Agent passes and byte-identical resume. Agent used real Docker command execution and grading. Verified all six config task counts/orders and no remaining sandbox containers/volumes after the smoke. Fixture runs do not measure model quality, latency, authentication or provider-side effort.
- Interrupting an offline Agent attempt with SIGINT persisted one canceled record and left no sandbox container or volume.
