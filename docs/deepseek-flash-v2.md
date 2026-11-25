# DeepSeek Flash v2：固定 max 双路由实验

A 为 `commandcode/deepseek/deepseek-v4.1-flash`，B 为 `nanorouter/deepseek-v4-1-flash-1017`。两条路线都请求 `max`，且发题前检查 OMP 实际选中的模型、思考档和工具列表。不假定提供方分配相同的推理预算，也不推断别名背后的模型权重相同。v2 的题目、执行方式和档位均不同于 [v1](deepseek-flash-comparison.md)，不要合并统计。

## 两个独立赛道

| 赛道 | 题库 | Smoke | AB / BA（各自） |
| --- | --- | ---: | ---: |
| 无工具推理 | `V2-{R,C,D,I}01–06`：约束与调度、代码语义、数据规则、指令遵循 | 4 题 × 2 路 = 8 次运行 | 24 题 × 2 路 × 2 轮 = 96 次运行 |
| Agent 命令执行 | `V2-A01–08`：日志与 CSV 整理、文件清单、CLI 修复、库存回放、权限快照、配置合并 | 2 题 × 2 路 = 4 次运行 | 8 题 × 2 路 × 2 轮 = 32 次运行 |

Agent 一次运行可能包含多个模型请求。AB 和 BA 每轮分别先跑完 A 或 B 的全部选题；不要把两个顺序当成并发。无工具题用 `exact` 或 `json_equal`；后者忽略 JSON 对象键顺序和空白，保留数组顺序、值类型和数字字面量。Agent 题看独立验收结果，不看模型自报是否完成。跨赛道不要直接比较延迟：Agent 延迟包含容器初始化、命令和验收。

## 准备和离线预检

从仓库根目录执行。TPB 需要 Go 1.22+ 和 `sqlite3`；v2 wrapper 需要 Node 24 和 OMP（预检使用 19.1.1）；Agent 另需本机 Docker，使用 `default` context，支持 Linux tmpfs 命名卷。两条模型路线沿用 OMP 自己的认证配置，不拷贝凭据。只有正式 `benchmark run` 才提交模型提示词。

```sh
make build
# 仅 Agent；构建固定 digest 的本地镜像。首次缺基镜像时需拉取。
docker build -t tpb-agent-v2:1 sandbox/agent-v2
for model in commandcode/deepseek/deepseek-v4.1-flash nanorouter/deepseek-v4-1-flash-1017; do
  ./scripts/omp-compare-max.sh --preflight "$model" # tools: []
  ./scripts/omp-agent-max.mjs --preflight "$model"  # tools: ["sandbox_exec"]
done
# 校验无工具题；额外要求 Python 3 与 PyYAML，代码题会运行仓库内固定片段。
python3 scripts/check-v2-answers.py
```

预检只检查本地 OMP 状态，不验证模型请求、上游认证或服务端推理预算。Docker 镜像缺失或执行失败时，Agent 不会回退到宿主机 shell。

## 开跑与定位失败

```sh
./tpb benchmark run --config configs/deepseek-flash-v2-reasoning-smoke.yaml --data datasets/deepseek-flash-v2
./tpb benchmark run --config configs/deepseek-flash-v2-agent-smoke.yaml --data datasets/deepseek-flash-v2
python3 scripts/analyze.py .tpb/deepseek-flash-v2/raw/ds-flash-v2-max-agent-smoke.jsonl
```

Smoke 检查通过后，分别把文件名末尾的 `smoke` 改成 `ab` 和 `ba`。输出在 `.tpb/deepseek-flash-v2/`，与 v1 隔离。JSONL 的 `raw_stdout` 包含 `tpb_rpc_state`，Agent 另外记录 `tpb_sandbox_command`、`tpb_grader`；用 `error`、`timed_out`、`stderr` 区分执行失败和答错。先看每条路线的通过数、尝试数、错误及超时；现有 Go 和 Python 汇总对空分的平均值分母不同。已有运行 ID（包括失败）会跳过；改了题目、环境或要重跑失败时，用新的实验 ID。

## Agent 执行边界

- OMP 与认证留在宿主机。`sandbox_exec` 是 Agent 唯一可调用工具；实际命令由每次新建的容器执行。仅 `/work` 中的文件跨调用持久化，不保留进程。OMP `--offline` 不是防火墙；网络隔离施加在执行容器上。
- 无网络、只读根、无 capabilities、非 root UID 10001，无 Docker socket、宿主机 HOME、认证环境或仓库挂载。每次最多 16 次命令，每次 15 秒、64 KiB 输出缓冲限制；容器限制 1 CPU、256 MiB 内存、64 个 PID，`/work` 为 32 MiB tmpfs 卷。
- 验收在另一个容器中运行，将 `/work`、原始 fixture 和验收器挂为只读。两道 CLI 修复题用额外输入执行目标程序；宿主 wrapper 只在验收后写 `.tpb-verdict`。命令容器看不到验收器、答案和 verdict；任务文件不复制回宿主机。
- 正常退出和可处理的中断会清理容器和卷。不要用 `kill -9` 停止运行；强杀或 Docker 守护进程故障后，可能需要检查残留的 `tpb-v2-` 容器和卷。Docker 隔离不是强隔离 VM，仅用于本基准的合成小任务。
