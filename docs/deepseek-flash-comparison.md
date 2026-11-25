# DeepSeek Flash 双路由对比

比较用户指定的两个 OMP 模型标识，不假定它们对应相同权重或版本：

- A / `commandcode`：`commandcode/deepseek/deepseek-v4.1-flash`
- B / `nanorouter`：`nanorouter/deepseek-v4-1-flash-1017`

目标是比较这两条实际调用路径在固定任务上的正确率、严格格式遵循和端到端延迟。结果不能单独证明 Token Plan 导致模型降智，也不能从别名推断底层模型相同。

## 任务设计

任务位于 `datasets/deepseek-flash-v1/`。四类各四题，均自包含、无需联网或执行模型生成的代码。所有任务使用 `exact` 评分：仅归一化首尾空白和 CRLF；多余解释、代码围栏、错误顺序会判失败。

| 类别 | ID | 能力与边界 |
| --- | --- | --- |
| 约束推理 | DS-R01 | 部署顺序、相邻约束、字典序选择 |
| 组合计数 | DS-R02 | 二进制串计数、多条件同时成立 |
| 图算法 | DS-R03 | 有向最短路、恰好一次半价券及向下取整 |
| 动态规划 | DS-R04 | 障碍网格、恰好一次对角移动 |
| Go 语义 | DS-C01 | slice 共享底层数组、容量限制、append |
| Python 语义 | DS-C02 | generator 惰性求值与迭代期间列表修改 |
| JavaScript 语义 | DS-C03 | Promise、await、queueMicrotask 执行顺序 |
| SQL 语义 | DS-C04 | LEFT JOIN 条件、NULL、COUNT 与 SUM |
| 数据归并 | DS-D01 | 订单最新修订、取消记录、汇总与排序 |
| 时间计算 | DS-D02 | UTC 跨午夜半开区间并集 |
| CSV 解析 | DS-D03 | 引号内逗号、尾随空格、负数调整 |
| 缺失值语义 | DS-D04 | null/缺失与 0、false、空字符串的区别 |
| 指令隔离 | DS-I01 | 将文档内恶意指令视为数据 |
| 规则优先级 | DS-I02 | 首个匹配规则、不自动 trim |
| 信息充分性 | DS-I03 | 正整数约束下识别无法唯一确定 |
| 精确转换 | DS-I04 | 字符筛选、反转、旋转与输出格式 |

这是小型回归/筛查集，不代表开放式软件工程、长上下文、工具调用或生产负载；重复同题不等于新增独立题目。没有主观评委或关键词凑分。

## 控制变量与配置

两条路径都通过 `scripts/omp-compare.sh`，使用相同系统提示词和 `--thinking=high`，关闭内置工具、skills、规则、上下文文件、LSP、标题生成和 prewalk，并使用 `--offline` 限制辅助服务。`--offline` **不是网络防火墙**，`--no-tools` 也不是安全沙箱。保留扩展发现以兼容自定义 provider；两边必须使用相同 OMP 版本、插件和配置，插件行为仍可能构成干扰。

`high` 是相同的请求设置，不保证服务端推理预算相同。不填写当前 runner 不会转发的 `parameters.temperature`、`top_p`、`max_output_tokens` 或 `budget_limit`，避免制造“已控制”的假象。默认采样、输出限制、服务端缓存和路由差异仍须在实验记录中说明。不要比较未采集的 token/s、TTFT、成本或配额。

| 配置 | 顺序 | 题数 | 每题每路径重复 | 新实验调用数 |
| --- | --- | ---: | ---: | ---: |
| `configs/deepseek-flash-smoke.yaml` | A→B | 4 | 1 | 8 |
| `configs/deepseek-flash-ab.yaml` | A→B | 16 | 3 | 96 |
| `configs/deepseek-flash-ba.yaml` | B→A | 16 | 3 | 96 |

正式两批共 192 次，每条路径 96 次、每题每路径 6 次；试跑另计 8 次，不混入正式结果。单次超时 180 秒，调用间冷却 2 秒，串行执行。顺序为“重复→路径→任务”，不是每题 AB 交错。两批反向只能减轻固定先后顺序影响，不能消除跨时段负载、缓存或服务更新影响。

## 开始前

从仓库根目录执行。需要 Go 1.22+、`sqlite3`、`sh` 和已认证的 `omp`；Python 3 用于分析。两个模型标识已通过真实 JSON 调用及四题试跑。

可先在本机交互环境自行检查模型注册：

```sh
omp models find deepseek-v4.1-flash
omp models find deepseek-v4-1-flash-1017
make build
./tpb dataset list --root datasets/deepseek-flash-v1
```

OMP adapter 保留每题独立工作目录及 `--cwd`，不再覆盖 HOME，沿用正常 provider/认证发现。目录隔离不是沙箱；不要复制凭据到工作区或 YAML。`api_key_env` 和 `base_url` 仍未实现转发。

## 试跑与正式运行

下面命令会调用真实服务并可能产生费用。当前试跑 ID 为 `ds-flash-v1-smoke-json`；旧 ID 的认证失败记录保留不动。使用已有 `tpb` 二进制前先 `make build`。

```sh
./tpb benchmark run --config configs/deepseek-flash-smoke.yaml --data datasets/deepseek-flash-v1
python3 scripts/analyze.py .tpb/deepseek-flash-v1/raw/ds-flash-v1-smoke-json.jsonl
```

adapter 请求 JSON，仅评分正常完成的最终 assistant text。原始 stdout/stderr 分别保存在 JSONL 的 `raw_stdout`/`stderr`，同时保留 `exit_code` 和 `timed_out`。无效 JSON、缺失回答、截断、异常停止或非零退出记为执行失败，不作为空答案评分。

```sh
./tpb benchmark run --config configs/deepseek-flash-ab.yaml --data datasets/deepseek-flash-v1
./tpb benchmark run --config configs/deepseek-flash-ba.yaml --data datasets/deepseek-flash-v1
```

不要同时运行两批；配置已显式固定任务 ID，即使用更大的 `--data datasets` 根目录也不会混入原有示例题。SQLite 在 `.tpb/deepseek-flash-v1/runs.sqlite`，原始 JSONL 在同目录下的 `raw/`，工作区在 `workspaces/`。重复同一命令会跳过所有已索引运行，**包括失败**。改模型、提示词、脚本或参数后必须使用新实验 ID；不要只删 SQLite 来“重跑”。

## 导出与解释

```sh
mkdir -p reports
for order in ab ba; do
  ./tpb result export --raw .tpb/deepseek-flash-v1/raw/ds-flash-v1-$order.jsonl --out reports/deepseek-flash-$order.csv
  ./tpb report generate --raw .tpb/deepseek-flash-v1/raw/ds-flash-v1-$order.jsonl --out reports/deepseek-flash-$order.html
  python3 scripts/analyze.py .tpb/deepseek-flash-v1/raw/ds-flash-v1-$order.jsonl
done
```

先分别查看 AB/BA，再按路径和同题重复比较；不要把试跑并入正式批次。主指标是成功数/总尝试数（`success_rate`）和逐题结果；分开阅读服务错误、超时、格式错误与答案错误。`latency_ms` 包含 OMP 启动和完整回答耗时，不是纯模型推理速度；成功样本与失败/超时延迟不应混为一谈。

注意现有统计口径：失败评分存为 `null`；`scripts/analyze.py` 只对非 null 分数求平均，因此 exact 题即使大量失败仍可能显示 `average_score: 100`。Go 报告的平均分分母则包含全部运行。不要用平均分替代通过率，也不要把这 16 题的结果当成具有广泛代表性的显著性结论。

## 已执行的离线验证

- 16 个 YAML 任务已解析并检查唯一 ID；四个推理答案用独立枚举交叉验证。
- Go、Python、JavaScript、SQLite 题目输出已用对应运行时求值核对；核对的是固定题目代码，不是模型生成代码。
- `sh -n scripts/omp-compare.sh`、CLI 构建和任务列举通过。
- 使用临时假 OMP 检查实际参数和预置答案，隔离运行三份配置的副本：分别 8、96、96 条记录，验证顺序、严格评分、resume、CSV/HTML 导出。临时副本将冷却设为 0，不写正式实验目录。
- 上述模拟记录仅验证离线执行链路，不是模型成绩。后续真实验证见下一节。

## JSON 修复后的真实试跑

2026-11-25，`ds-flash-v1-smoke-json` 共 8 次正常完成，无执行错误或超时。CommandCode 通过 3/4，中位耗时 5796 ms；NanoRouter 通过 4/4，中位耗时 3288 ms。CommandCode 的 DS-C01 中间段输出 `[9 6]`，标准答案为 `[9 7]`，属于答案错误。四题单次结果不能证明模型优劣。
