# gpt-6.1-sol 双 Provider 对比（timicc vs nanorouter）

同一个 wire 模型 ID `gpt-6.1-sol` 在本机 OMP 里由两个 provider 暴露：

- A / `timicc`：`timicc/gpt-6.1-sol`
- B / `nanorouter`：`nanorouter/gpt-6.1-sol`（`nanorouter` 的 baseUrl 为 `https://openai.fly97.fun:8443/v1`）

二者是两条实际的调用路径（不同账号/网关），**不能**由此推断服务端权重、缓存或路由策略相同。结论只描述"这两条路径在固定任务上的差异"。

## 为什么必须 `--thinking=max`

OMP 的 `--print` 模式没有工具循环兜底，模型思考档位直接决定正确率：

- `timicc` 默认档 `high`：`V2-R05` 这类需要枚举的计数题直接给出错误答案 `5`（期望 `6`），单题 ~2900 ms 完成；
- `timicc`/`nanorouter` 加 `--thinking=max`：同一题都回答 `6`，且 `usage.reasoningTokens` 从缺失变为 274 / 228。

所以默认档下的低通过率主要反映"该 provider 默认思考预算不足"，不是模型能力。`--thinking=max` 两个 provider 都支持（`omp models list`：`timicc` 与 `nanorouter` 的 `gpt-6.1-sol` 均到 `max`），本对比统一使用 `max`。

## OMP 侧干扰对比的行为（已处理）

| 现象 | 原因 | 处理 |
| --- | --- | --- |
| `--no-tools` 时 `nanorouter/gpt-6.1-sol` 报 `Model "nanorouter/gpt-6.1-sol" not found`，而 `omp models list` 存在 | OMP 19.4.9 在 `--no-tools` 路径下对该 provider 的模型解析失败；`--tools read` / `--tools bash` 正常 | harness 传 `--tools read`，两个 plan 相同 |
| `timicc` 每轮 stderr 都有 `bili-plugin: legacy id lane bail …` | 宿主机 OMP 扩展（bili 兼容 lane）对该 provider 的请求不走 anthropic lane | 仅告警，不影响答案；原始 JSONL 保留 |
| 后台 judge/spotlight 可能多打一次模型 | `judge` 角色默认 `nanorouter/zai-glm-5-3-flash` | 未加 `--no-judge/--no-spotlight`（实测加上后 `nanorouter` 又解析失败）；`--offline` 已把辅助服务限定在激活 provider |

`--tools read` 与 `--no-tools` 在任务上等价：24 道题都是自包含文本题，作答不需要读文件；`read` 只是让 OMP 走能解析该 provider 的路径。原始 JSONL 里每个 `agent_end` 的 `provider`/`model` 可核对真实路由。

## 配置

| 文件 | 用途 |
| --- | --- |
| `configs/gpt-sol-smoke.yaml` | 4 题冒烟（`V2-R01`、`V2-C01`、`V2-D01`、`V2-I01`），1 轮 |
| `configs/gpt-sol-full.yaml` | 24 道 v2 无工具题（reasoning/code/data/instruction 各 6），`repetitions: 2`，`A_then_B` 两轮 |

两者共用 `scripts/omp-compare-readonly.sh`：与 `scripts/omp-compare.sh` 相同的 OMP 参数，`--no-tools` 换成 `--tools read`，并统一 `--thinking=max`。

```sh
cd /root/workspace/gitea/tokenplanbench
go run ./cmd/tpb benchmark run --config configs/gpt-sol-smoke.yaml --data datasets/deepseek-flash-v2
go run ./cmd/tpb benchmark run --config configs/gpt-sol-full.yaml  --data datasets/deepseek-flash-v2
python3 scripts/analyze.py .tpb/gpt-sol/raw/gpt61-sol-route-max.jsonl
```

产物：`.tpb/gpt-sol/raw/<experiment_id>.jsonl`（raw stdout/stderr/退出码）、`.tpb/gpt-sol/workspaces/<run_id>/`、`.tpb/gpt-sol/runs.sqlite`（按 run ID 断点续跑；换实验必须换 `experiment_id`，否则旧结果会被跳过）。

## 结论（`max` 档，24 题 × 2 轮 = 48 次/route）

| Plan | 通过 | 中位耗时 | reasoning | code | data | instruction |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `timicc` | **41/48** | 11.0 s | 11/12 | 9/12 | 9/12 | 12/12 |
| `nanorouter` | **43/48** | 11.5 s | 11/12 | 10/12 | 10/12 | 12/12 |

- 分轮：`timicc` 20/24 → 21/24；`nano` 22/24 → 21/24 —— 两轮之间没有随时间漂移的固定差异，2 题差值落在噪声内，**没有证据表明两条路径能力不同**。96 次运行全部 `stopReason: stop`、0 执行错误，`message_end.provider` 与 plan 逐一匹配。
- 24 题中 19 题两边两轮结果完全一致；有分歧的只有 5 题：`V2-C02`（`timicc` 0/2，`nano` 2/2）、`V2-D01`（1/2 vs 2/2）、`V2-R04`（1/2 vs 2/2），以及反向的 `V2-C06`（1/2 vs 0/2）、`V2-R06`（2/2 vs 1/2）。
- `V2-C02`（Go defer 求值顺序）是本轮唯一两轮都稳定复现的差异：`timicc` 输出 `C16…` 与 `C14…` 各一次，`nano` 两次均为正确的 `C16|B13|A3|3,13`（已用 Go 1.22 本地 `go run` 复核期望值）。单题不足以支撑结论，只能作为"若继续扩大样本，优先加测这一题"的线索。

### 前缀缓存与 token 计入口径

- 两个 provider 对每次请求随机地**整段命中**或**完全不命中**前缀缓存：48 次运行中 `timicc` 26 次命中、`nano` 22 次；命中时 `usage.input` 只剩几十到几千 token、`cacheRead` ≈ 10.7k，未命中时 `input` ≈ 10–11k。命中与否与题型、题长、轮次都无关，是服务端两侧各自的前缀生存期，不是两条路径的差异。
- 因此 `usage.input` 中位（`timicc` 2.5k vs `nano` 10.2k）**不能**读作 `timicc` 更省 token。TPB 的 `input_tokens` 字段当前对所有 provider 恒为 `null`（`internal/model/record.go` 里字段已存在但适配器没有填充），接入时若只取 `input` 会制造这种假象；应取 `input + cacheRead`（两侧中位都在 10.7k 左右）或同时报命中率。
- 端到端延迟中位 11.0 s vs 11.5 s，无实际差别。


## 对照：默认 `high` 档（`gpt61-sol-route-full`，2 轮 × 24 题，已废弃）

| Plan | 通过 | 中位耗时 |
| --- | --- | ---: |
| `timicc` | 14/48 | 3.15 s |
| `nanorouter` | 36/48 | 11.6 s |

差距集中在 `V2-R02/R03/R05/R06`、`V2-I04`、`V2-C05`（`timicc` 两轮全错、`nano` 两轮全对），且 `timicc` 单题多在 3 s 内返回、`usage.reasoningTokens` 缺失 —— 这是默认思考预算的差异，不是能力差异，**不用于排名**。改为 `max` 后同一批题两边都接近满分。`gpt61-sol-route-smoke-ro` 等旧产物同样是 `high` 档，不要与 `max` 结果混用。

## 解释边界

- 24 题是小型确定性筛查集，只覆盖无工具、单轮、精确输出；不覆盖开放式工程、长上下文、工具调用或并发负载。
- `max` 是相同的请求设置，服务端实际推理预算仍可能不同（`usage.reasoningTokens` 可对比）。
- TPB 的 `input_tokens`/`output_tokens`/`reasoning_tokens`/`ttft_ms` 目前恒为 `null`；原始 JSONL 的 assistant 消息带 `usage.input/output/cacheRead/reasoningTokens`、`duration`、`ttft`、`cost`，需要时可直接从这里统计，本文的通过率与延迟直接来自 TPB 汇总，token 相关数字按上文口径从原始 JSONL 统计。
