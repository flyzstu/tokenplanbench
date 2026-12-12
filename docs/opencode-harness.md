# OpenCode Harness 使用与本地运行指南

TokenPlanBench 已内置 OpenCode CLI Harness（`provider: opencode`），可用于在相同任务集下对比两套 OpenCode 套餐/模型/路由，也支持在同一实验中按 Plan 混跑对比 `omp-agent` 与 `opencode`。

## 1. 环境准备

- Go 1.22+
- `sqlite3` 与 Python 3
- `opencode` CLI（建议 `v2.5.1+`）

### 安装最新 `opencode` 二进制（Linux x86_64）

```sh
VER=$(curl -fsSL https://api.github.com/repos/anomalyco/opencode/releases/latest | jq -r .tag_name)
tmp=$(mktemp -d)
curl -fsSL "https://github.com/anomalyco/opencode/releases/download/${VER}/opencode-linux-x64.tar.gz" -o "$tmp/opencode.tar.gz"
tar -xzf "$tmp/opencode.tar.gz" -C "$tmp"
install -m 0755 "$tmp/opencode" /usr/local/bin/opencode
rm -rf "$tmp"

opencode --version
```

### 检查认证与可用模型

```sh
opencode models
# 如需登录新的 Provider：
opencode auth login
```

模型标识格式为 `provider/model`，也支持通过 `#variant` 指定思考档位（例如 `provider/model#high`）。

## 2. 离线 Mock 验证（无需模型与鉴权）

在仓库根目录执行：

```sh
go run ./cmd/tpb benchmark run --config configs/mock-opencode.yaml --data datasets
go run ./cmd/tpb result export --raw .tpb/mock-opencode/raw/exp-mock-opencode.jsonl --out reports/mock-opencode.csv
go run ./cmd/tpb report generate --raw .tpb/mock-opencode/raw/exp-mock-opencode.jsonl --out reports/mock-opencode.html
python3 scripts/analyze.py .tpb/mock-opencode/raw/exp-mock-opencode.jsonl
```

也可以运行完整单元与集成测试：

```sh
make vet
make test
```

## 3. 本地运行真实评测

### 3.1 复制并编辑配置模板

```sh
cp configs/opencode-example.yaml configs/my-opencode-ab.yaml
```

关键配置项说明：

- `experiment_id`：实验唯一 ID，也是 SQLite 断点续跑主键。**修改模型、提示词或题集后务必更换新 ID**，避免混入旧记录或被直接跳过。
- `provider: opencode`：顶层默认 Harness。若 `plan.command` 留空，自动默认为 `opencode`。
- `plans[].provider`（可选）：单个 Plan 可覆盖顶层 `provider`（`omp-agent` 或 `opencode`），便于跨 Harness 对比。
- `plans[].model`：分别指定 Plan A 与 Plan B 的模型（如 `opencode/deepseek-v4.1-flash-free` 或不同路由/套餐模型）。
- `plans[].environment`：可为两个 Plan 传入不同环境变量（如自定义配置路径）；**请勿在 YAML 中明文写入 API Key**，优先在 shell 环境中导出。
- `execution_order`：支持 `A_then_B`、`B_then_A`、`random`。正式对比建议同时跑一组 AB 与一组 BA（使用不同 `experiment_id`）以抵消时段波动。
- `allow_host_execution: false`：保持为 `false`，确保每次运行都在独立的 `.tpb/opencode/workspaces/<run_id>` 目录下执行。

### 3.2 选择题目并启动评测

先查看可用数据集：

```sh
go run ./cmd/tpb dataset list --root datasets
```

建议先选 1~2 道确定性评分题（例如 `datasets/deepseek-flash-v2/reasoning/` 中的 `V2-R01`、`V2-C01`）做小规模冒烟，再扩大题集与 `repetitions`：

```sh
go run ./cmd/tpb benchmark run --config configs/my-opencode-ab.yaml --data datasets
```

> 注：基础样例中的 `R001` 是用于离线 mock 集成测试的占位题，不建议用于真实模型准确率对比。

### 3.3 中断续跑与结果分析

执行过程中随时可 `Ctrl+C` 中断，重跑同一条 `benchmark run` 命令会自动跳过 SQLite 中已索引的 `run_id`（包括失败记录）。

完成后导出结果与报告：

```sh
RAW=.tpb/opencode/raw/<experiment_id>.jsonl
mkdir -p reports
python3 scripts/analyze.py "$RAW"
go run ./cmd/tpb result export --raw "$RAW" --out "reports/<experiment_id>.csv"
go run ./cmd/tpb report generate --raw "$RAW" --out "reports/<experiment_id>.html"
```

## 4. Harness 适配细节与边界

- **命令调用**：Adapter 在每个 run 的独立工作目录中执行：
  ```sh
  opencode run --format json --archived --standalone --auto [--model <model>] -- <prompt>
  ```
  - `--archived` 避免批量评测污染本地交互会话列表；
  - `--standalone` 使用独立私有服务实例，避免并发/残留后台状态干扰；
  - `--auto` 避免非交互评测在工具权限确认处阻塞；
  - `--` 防止以 `-` 开头的 prompt 被误解析为 CLI 参数。
- **JSON 流解析规则**（[internal/agent/opencode.go](../internal/agent/opencode.go)）：
  - 仅采纳最后一个完整步骤（`step_start` → `text` → `step_finish`）且 `reason == "stop"` 的文本输出；中间工具调用步骤的过渡文本不会混入最终答案。
  - 遇到 `error` 事件、未闭合步骤、非 `stop` 终止（如 `tool-calls` / `length`）、空文本、非零退出码或超时，均记录为执行失败。
- **原始证据与指标边界**：
  - `raw_stdout`、`stderr`、`exit_code`、`timed_out` 均完整落盘到 JSONL（包含 OpenCode 原生 `step_finish` 中的 token/cost 事件）。
  - `model.Record` 中的 `input_tokens`/`output_tokens`/`ttft_ms` 等字段目前保持 `null`，不作推断；如需统计 OpenCode 上报的 token 用量，可直接解析 JSONL 中的 `raw_stdout`。
  - 工作目录隔离不是安全沙箱；若需对 Agent 命令做容器级隔离，请参考 [DeepSeek Flash v2 Docker 沙箱流程](deepseek-flash-v2.md)。
