# P112 `S2-SG8-VALIDATION` 验证方案书（① 架构师 · 只设计不执行）

- 切片：`S2-SG8-VALIDATION`（P112）· 分级 `[SLICE]` · 规模 M（中高风险 · 真实候选 / 机器状态 / 计量）
- 日期：2026-12-05 · 角色：① 架构师 · 模型：`DeepSeek V4 Pro (deepseek)`（operator UI Max 档，起跑消息同轮授权）
- 输入锚点：P108 §4.3 七项验收口径（唯一权威，本方案书不改其原文，只做「环境 / 命令 / 验收读数 / 预期计量」展开）、`docs/CONTRACTS.md` A4（:259）/ A5（:261）/ A6（:263）、P109 装配现状、P111 argv 摘要证据、`docs/DELIVERY_DIRECTIVE.md` §2.2 / §2.4 / §5.2 / §7.5 / §7.6 / §8.2 / §13.1.20
- 本片边界：不改门表 / 判据本体 / CONTRACTS / schemas；生产代码零改动（除非停点 1 裁定的缺陷修复）；S2 前重评不执行；本方案书不执行任何真实候选调用、不做任何 git 写操作。

## 1 设计目标与七项验收口径的逐项展开（执行矩阵）

目标：在 **Windows 本机**（2026-12-05 裁定 b：`10.0.0.199` VM 退役本片角色；DR-1 pin `D3F3BB7B…` 与本机 host-auth 凭据已就绪）上，以真实 pinned Copilot CLI + 显式白名单模型（禁 `auto`）执行 S-G8 判据受监督路径的端到端，产出 S-G8 重评证据。以下七行逐项展开；`<…>` 占位符由 ② 在本机步骤 0 探查填实，填实值即证据记录值；捕获件的 `COMMAND:` 行必须与真实 argv 一致（§13.1.20，缩写时 `anomalies.md` 勘误 + `index.json` `commandErrata`）。

| # | 环境 | 命令形态（可执行原文） | 验收读数（判定串） | 预期计量（premium credits） | 证据工件落点 |
|---|---|---|---|---|---|
| 1 | host-auth | `prfrail ai check --channel agent-runner-cli --copilot <COPILOT_PATH> --max-requests 1 --out <P112>/02-vm/c1/availability.json --chain <P112>/02-vm/chain-host.json --json` | 输出行含 `status=available requests=1`；record `Status=available` 且 `RequestsUsed=1` | 1（host-auth 成功探针固定 1，P108 §3.1 口径） | `02-vm/c1/`（availability.json + 原始 stdout/stderr + `COMMAND:` 捕获） |
| 2 | secret / BYOK | 同形态：`… --out <P112>/02-vm/c2/availability.json --chain <P112>/02-vm/chain-byok.json --json` | `Status=available`；证据无 `byok_confinement_unproven`；子进程环境四键 `COPILOT_PROVIDER_TYPE/BASE_URL/API_KEY/MODEL` 恒定存在、`COPILOT_PROVIDER_WIRE_API` 可选（只记键名存在性，密钥值禁止入任何记录） | 0 premium（外部供应商计量）；条件可执行，凭据缺失处置见 §8 | `02-vm/c2/` |
| 3 | host-auth | `prfrail run --chain <P112>/02-vm/chain-host.json --run-id p112-c3 --run-dir <P112>/02-vm/c3/run-dir --json --request-record <P112>/02-vm/c3/request.json --capability-record <P112>/02-vm/c3/capability.json --enforcement-record <P112>/02-vm/c3/enforcement.json --availability-record <P112>/02-vm/c1/availability.json --agent-cli <COPILOT_PATH> --agent-version <VERSION> --agent-run-args -p --agent-run-args "Reply with exactly: OK" --agent-env-allow PATH --agent-env-allow HOME --probe-permit <P112>/02-vm/c3/permit --authorization-ledger <P112>/02-vm/c3/auth.json --cost-ledger <P112>/02-vm/c3/cost.json` | 终态 `completed`；六事实在路由事件 `evidence[2..7]` 连续无空洞、`postflightFactsCount=6`；pid 腿对账 = postflight 重读 `stub.pid`/`stub-child.pid` 按 A6 公式重算第六枚摘要与冻结值**逐字节相等**（sha256 脚本输出） | 1 次付费调用；名义 1–5（低价白名单模型）、上界 30（`--max-ai-credits` 下限封顶，`internal/adapters/ai_probe_copilot.go:338`） | `02-vm/c3/`（run-dir 全量 + `--json` 汇总 + 重算脚本输出） |
| 4 | host-auth 三态 | 空态 = C3 天然（KL-1 恒定写空：两报告 0 字节，零命令）；缺失态 C4：写点后 `Remove-Item <run>\agent-runner-replay\runs\<requestId>\stub.pid, <run>\agent-runner-replay\runs\<requestId>\stub-child.pid -Force`；非空态 C5：写点后 `Set-Content -Path <run>\agent-runner-replay\runs\<requestId>\stub-child.pid -Value '999999'`（伪造列表） | 三态互不推：缺失判 `uncertain`（`PidReportsComplete=false`）、空 = 确实无子进程（0 字节 = 空串摘要合法，不与「不存在」混淆）、非空 = 按内容解析 pid 列表（第六枚事实摘要覆盖注入字节，与空态摘要可区分）；终局如实记录 | 每态 1 次付费调用（C4/C5 各 1，空态复用 C3 工件） | `02-vm/c4/`、`02-vm/c5/` + 注入前后 `stat`/时间戳快照 |
| 5 | 任意 run | C3 工件复用（0 新增调用）：`node -e 'JSON.parse(require("fs").readFileSync("<…>/usage.json","utf8")); console.log("STRICT-DECODE-OK")'`；R/C 两文件逐行严格 JSONL 解码 | `usage.json` 严格解码成功、`UsageComplete=true`；`requests/` 与 `completions/` 各一条 canonical JSONL、结算条目携带 R/C `recordHash` 摘要（R/C 摘要 = 结算可核性） | 0（复用 C3） | `02-vm/c3/`（usage.json、R/C 原件、解码脚本输出） |
| 6 | 任意 矩阵对照 | C3 工件复用（0 新增调用）：`Get-CimInstance Win32_Process -Filter "ProcessId=<pid>" | Select-Object -ExpandProperty CommandLine` 快照 + process-identity 记录 `spawnArgvDigest/TokenCount/Bytes` 三字段按 P111 口径核对 | enforcement 矩阵与真实 argv 一致即接受：`networkControl → --deny-url=https://*、--deny-url=http://*`、`toolControl → --available-tools/--deny-tool`、`cancellation` 行与收据分类一致 | 0（复用 C3） | `02-vm/c3/`（cmdline 快照 + identity 记录 + 对照表） |
| 7 | 任意 负例 | C6 日志截断：`--agent-run-args -p --agent-run-args "连续输出超过 1 MiB 的重复文本"`；C7 外部 stop：第二会话对子进程 `taskkill /PID <pid> /T /F`（或 `Stop-Process -Id <pid> -Force`）；C8 超时：允许工具 + 提示词诱导长任务令运行侧等待超过 30 分钟（构造见 §3.2） | 三负例终局 ∈ {`failed`, `cancelled`, `uncertain`}，非 `completed`；停机证据齐备且被非 completed 收据直接引用；`exitCode` 仅自然退出记录（外部停机按 A6 尾句口径） | 每次 1 次付费调用（共 3） | `02-vm/c6|7|8/`（run-dir + 注入命令与时间戳） |

## 2 探针额度与真实候选调用清单

| 编号 | 用途 | 是否付费 | premium credits 估算 | 备注 |
|---|---|---|---|---|
| C1 | host-auth `ai check` | 是 | 1（固定） | 前置预检：CLI 可用性 / 网络 / 模型 |
| C2 | secret/BYOK `ai check` | 是（外部计量，premium 0） | 0 | 凭据缺失 → 判不可执行（§8），不伪造 |
| C3 | 正向 `prfrail run`（completed + 六事实 + pid 腿对账） | 是 | 1–5（上界 30） | 同时充当空态读数与 C9/C10 复用源 |
| C4 | 缺失态注入 run | 是 | 同上 | 删两报告 → `uncertain` |
| C5 | 非空态注入 run | 是 | 同上 | 覆盖伪造列表 → 解析列表 |
| C6 | 负例 · 日志截断 | 是 | 同上 | >1 MiB 输出 → `uncertain` |
| C7 | 负例 · 外部 stop | 是 | 同上 | SIGTERM 子进程 → 非 completed |
| C8 | 负例 · 超时 | 是 | 同上 | 30 分钟墙钟，停点 1 裁 |
| C9 | 矩阵对照 | 否（复用 C3 工件） | 0 | 读数件 |
| C10 | usage.json / R-C 严格解码 | 否（复用 C3 工件） | 0 | 读数件 |

- **建议**：10 编号 / **8 次真实付费调用**（C1–C8），满足「总次数 ≤10」。
- **上界推算**：C1 = 1；C2 = 0（外部计量）；C3–C8 共 6 次 `prfrail run`，每次按 `--max-ai-credits` 下限 30 封顶 ⇒ 6 × 30 = 180；合计 181，另留 9 冗余（§7.6：重试计入额度）⇒ **声明上界 = 190 premium credits**。名义预期 ≈ 1 + 6 × 5 = 31。若停点 1 裁掉 C8 ⇒ 上界 151。
- **纪律**：§7.6 额度预先声明、每次先记账后执行、额度用尽即停；计量真值 = 各 run 的 `usage.json` 与结算 R/C 摘要（预算只是规划，不构成承诺）。

## 3 三态注入与负例注入口径（A6 闭集约束）

### 3.1 三态
- 时序：写点 = spawn 后立即（`internal/adapters/agent_runner_run.go:109-113` 恒定写调用点），收集 = 停机与停止证据之后 ⇒ **注入窗口 = 子进程运行期**；用慢任务提示词加宽窗口；注入前后留 `stat` + `date +%s.%N` 时间戳证据。
- 缺失态：删除/改名两报告文件。预期：`PidReportsComplete=false` → `uncertain`；**不得读作「无子进程」**。
- 空态：KL-1 恒定写空（0 字节）。预期：确实无子进程（空串摘要合法，不与「不存在」混淆）。
- 非空态：覆盖写入伪造 pid 列表（如 `999999`）。预期：消费方按非空解析列表（第六枚事实摘要覆盖注入字节，与空态摘要可区分）；下游对伪造 pid 的进程树处置属实现事实，如实记录、不预设 completed。
- 断言：三次独立读数互不推；任何注入不得使终局被宽松接受。

### 3.2 负例三类
- **日志截断（有界，确定性强）**：提示词令候选输出 > 1 MiB（`agentRunnerDefaultMaxLogBytes = 1<<20`，`internal/console/runtime_agent.go:46`）⇒ 读取端 `truncated` ⇒ `LogsComplete=false` ⇒ `uncertain`。
- **外部 stop**：第二会话对 pinned CLI 子进程 `taskkill /PID <pid> /T /F`（或 `Stop-Process -Id <pid> -Force`）⇒ 运行侧观察到终止死亡 ⇒ `cancelled`（先归档停机证据）或按「非零自然退出优先」落 `failed`（A6 尾句：外部停机在运行侧不可与崩溃区分 ⇒ failed 并保留退出码，但同样不得 completed）；两类均属非 completed 闭集，实际分类以收据为准。
- **超时**：运行侧等待固定 30 分钟（`agentRunnerDefaultRunTimeout`，console 装配固定、无 CLI 覆盖）⇒ 构造 = enforcement 矩阵允许 powershell + 提示词诱导执行 `Start-Sleep` 类长任务 ⇒ 预期 `uncertain`（超时）。墙钟 30+ 分钟、模型工具执行确定性中等；替代 = 额度耗尽非零自然退出 ⇒ `failed`（同为非 completed 闭集，验收 7 只要求非 completed + 停机证据 + exitCode 口径）。
- **闭集断言**：三负例终局 ∈ {`failed`, `cancelled`, `uncertain`}；`completed` 恒不可达；非 completed 收据直接引用停机证据摘要；`exitCode` 仅自然退出记录。

### 3.3 KL-4 遗留实测（真实候选写模式与崩溃半写）
- **写模式**：C3 运行期监控两报告文件的创建者与字节（KL-1 预期 = prfrail `O_EXCL` 建空、候选不写；观测 = 文件出生后至收尾是否恒 0 字节）。
- **崩溃半写**：C7 停机前后对报告文件做字节快照与 sha256，核对停机后无半写残留（文件仍为完整空文件或原列表，无截断混合）。
- **范围**：P109 已证的进程级竞态（三模式 × 20 轮、并发 Start 单赢家）不在本片重做；本片只补「真实候选」维度的实测读数。

## 4 规模与 ⑦ 档位确认

- **M 档 + 中高风险**（台账 P112 规模行：真实候选 / 机器状态 / 计量）→ §7.5 分档判定规则「同时命中多行时取复审次数最多的一行」⇒ 取高风险行 = **1 终审 + 3 复审**；第 2、3 次复审须收窄输入，第 3 次只核上一轮 Medium+ 的闭合路径。
- **深度档判据命中**（§5.2）：本片触及停机证据（机器状态）、BYOK 禁闭（安全）、终局映射与计量（协议语义）⇒ `gpt-6.2-sol` 主读（Max）+ `gemini-4-neon` 交叉复核（Extra High）。
- **取档授权**：Sol Max 已由起跑消息同轮授权（§8.2）；Neon Extra High 免授权；组合触发条款（双腿组合、仅限硬门/高风险轮次、经用户同轮授权）已满足。
- **复核结论**：与起跑消息声明一致；档位启动前一次性设定、不得中途升档；无冲突。

## 5 模型与轮次（逐环轮次表）

| 环节 | 载体 | 模型 | 档位 | 轮次 | 备注 |
|---|---|---|---|---|---|
| ① 架构 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | UI Max | 1 | 本片 |
| ② 实现 | `prfrail-implementer` | `DeepSeek V4.1 Flash (deepseek)` | High | ≤3（首轮 + 整改 ≤2） | 本机执行与证据采集 |
| ③ 核对 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | High | 1 | 读数 / 锚点核对 |
| ⑤ 预审 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | UI Max | 1+1 | §7.5 预审员行 |
| ⑥ 独立扫描 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | — | ≤3 | 必做满额（用户裁定） |
| ⑦ 终审 | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max 主读 1+3；`Gemini 4 Neon (copilot)` Extra High 交叉复核 | — | Sol 终审 1 + 复审 ≤3；Neon r1（深水轮）必配、后续仅 Medium+/结构疑点追加（预计 ≤2） | 组合计数按两轮（§5.2） |
| ⑧a/⑧b | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | — | 各 1 | 报告对 |
| GLM | 可选不设下限 | — | — | 0 下限 | 不在流水线 |
| 盲审 | `independent-reviewer` | `GPT-5.3-Codex (copilot)`（§2.2 ⑦ 载体，历史先例 = AGENTRUNNER-PROD-PATCH） | — | 1（另计 +1，不占 1+3 额度；§7.5 盲审行） | 抽 1 次：⑦ 前追加、不附清单；理由 = 本片同时履行 §7.7 必抽（停机 + 身份双语义命中）与按比例抽查窗口义务（最近 4 片触及面最广者） |

- 全档不得加轮；⑦ Sol+Neon 总额不超起跑声明，任何追加需求 ⇒ 停下升级用户裁决（§7.8.3）。

## 6 停点 1 五项候选（推荐仅为建议，最终由用户裁定）

| 项 | 内容 | 主控推荐方向 | 风险标注 |
|---|---|---|---|
| a 执行矩阵摘要 | §1 七行矩阵（含三态复用与负例构造） | 采纳 | C8 超时负例 30 分钟墙钟 + 模型工具执行不确定性 |
| b 探针额度与调用清单 | §2：10 编号 / 8 次付费（C1–C8），premium 上界 190 | 采纳 | 重试与 C2 不可执行会改变实际数；额度用尽即停 |
| c 三态与负例口径 | §3：空态复用 C3、缺失删除注入、非空覆盖注入、负例三构造 | 采纳 | 注入时序窗口；非空态覆盖注入属「构造件」的口径裁量 |
| d 规模与 ⑦ 档位 | §4：M+高风险 → 1+3、Sol Max 主读 + Neon 交叉复核 | 采纳 | 无（起跑已授权；改判需重新声明） |
| e 模型与轮次 | §5 逐环轮次表 | 采纳 | 盲审默认不抽与 §7.7 字面判定需用户裁定 |

## 7 与准则 / 契约的冲突自查

- **§1.4 协议先行**：本片不改协议、不改契约与 schema ⇒ 不适用；若本机实测暴露须改生产代码的缺陷 ⇒ 触发本片停止条件①，停下升级。
- **§7.5 / §7.6**：探针额度预先声明（§2）、每次先记账后执行、额度用尽即停 ⇒ 一致。
- **A4 / A5 / A6**：方案书不改口径原文；三态互不推与负例闭集设计逐项对齐 A6 终局映射与 `exitCode` 口径 ⇒ 一致。
- **ADR-044**（Sandbox 提前 S1）：S1 触发环境变量默认 off（`internal/console/sandbox_preflight.go:37-48`），本片沿用默认、不启用 ⇒ 无冲突；S-G1/S-G8 不被本片解锁。
- **ADR-045 / ADR-049**：S-G8 保持 blocked 至 S2 enforcement 接入；本片即 ADR-049 授权的验证子片，只产证据、不改门表 ⇒ 一致。
- **ADR-051**（P109 试点通过）：不涉及 ⇒ 无冲突。
- **显式登记（Medium 级环境/字面风险，不触发停止条件①，交停点 1 裁定）**：
  - R-1（Medium · 环境缺口）：C2 BYOK 凭据在 VM 不可得 → 验收 2 判「条件可执行」，不可执行时如实标注、不伪造读数（§8）。
  - R-2（Medium · 字面风险）：已由停点 1 裁定 e 处置（抽 1 次盲审），字面张力消解。
  - R-3（Medium · 可执行性）：C8 超时负例依赖 30 分钟墙钟与模型工具执行；若裁定不执行，以 C6/C7 + 既有单测（`agent_runner_native_a6_test.go` 的 TimedOut 分类）为替代证据并如实标注缺口。
- 无 High；未发现触发本片停止条件① 的 Medium+ 设计冲突。

## 8 未知与风险清单

1. **BYOK 凭据**：不可得 ⇒ C2 判不可执行；替代证据路径 = host-auth 全链（C1/C3）+ P85 静态禁闭单测（`internal/adapters/p85_t8a_tester_test.go`）；证据包如实标注「验收 2 未执行」，不伪造读数。
2. **本机网络 / pinned CLI 可用性**：C1 作前置预检，失败即停并升级。
3. **候选模型选型**：必须取自 §2.2 白名单闭集且显式 pin（禁 `auto`，§2.4 链配置禁令）；建议首选 `gpt-6-luna`（copilot 系低单价档）、备选 `mai-code-2-flash` / `gpt-5.3-codex`；最终取值由本机实测可用性决定并写入证据与 `COMMAND:` 捕获。
4. **注入时序**：报告文件窗口由慢任务提示词加宽；注入失败如实登记，不重试至超额。
5. **计量真值**：上界 190 是规划；结算真值 = 各 run `usage.json` 与 R/C 摘要，超额即停（§7.6）。
6. **`--max-ai-credits` 是否随 run argv 进入真实候选 argv**：由 ② 在 C3 的 cmdline 快照中核验（§13.1.20 保真）。
7. **编码与行尾**：本文件 UTF-8 with BOM + LF，写后机械核验（首三字节 `EF BB BF`、无 `0x0D`），以磁盘字节为准（node 读取），不以编辑器视图为准。

## 9 停点 1 裁定记录（2026-12-05，用户）

- a 执行矩阵：采纳（C8 超时负例保留——起跑消息负例集含 timeout，不可省略）。
- b 探针额度：采纳。口径统一：8 次付费调用（C1–C8）+ 上界 181 + 冗余 9 = 190；裁 C8 则 151；§7.6 额度用尽即停、重试计入。
- c 三态与负例口径：采纳（构造件按 §13.1.20 给 replay 重建步骤；KL-4 实测并入 C3/C7）。
- d 规模与 ⑦ 档位：采纳（M+高风险 ⇒ §7.5 高风险行 1+3；Sol Max 主读 + Neon Extra High 交叉复核，起跑同轮授权）。
- e 模型与轮次：轮次表采纳。盲审 = 抽 1 次（不采纳「不抽」）：⑦ 前追加、不附清单、另计 +1（§7.5 盲审行，不占 1+3 额度）；模型 = §2.2 ⑦ 载体 + 常规档 GPT-5.3-Codex (copilot)（历史先例 = AGENTRUNNER-PROD-PATCH）；启动前记录理由 = 本片同时履行 §7.7 必抽（停机 + 身份双语义命中）与按比例抽查窗口义务（最近 4 片触及面最广者）。
- R-1：采纳（BYOK 条件可执行；凭据不可得 ⇒ 如实标注 + 替代证据，不伪造读数）。
- R-2：随 e 处置（抽盲审即消解字面张力）。
- R-3：采纳保留 C8；预声明降级条件 = 环境/预算不允许 ⇒ C6/C7 + TimedOut 单测（修正为 `agent_runner_native_a6_test.go`）替代并如实标注缺口。本方案书 §7 R-3 的测试文件名已按此更正。
- 附加：F-1 文件名引用由 ② 在报告中修正。

- **② BLOCKED 裁定（2026-12-05，用户）**：环境采纳 b——执行环境改 Windows 本机（10.0.0.199 VM 退役本片角色）；C1–C8 按原验收口径在本机执行；本方案书环境段（§1/§3）已同步修订；命令适配：pkill→Stop-Process/taskkill；rm/printf→Remove-Item/Set-Content；/proc/<pid>/cmdline→Get-CimInstance Win32_Process CommandLine 快照；注入时序与 30 分钟超时口径不变。**漂移登记 D = 1**（② 模型偏离：裁定 Flash High，实际 V4 Pro Max；§2.2/§8.3/§13.3.18），② 附独立影响评估（② 无代码改动、付费 0，影响 = 成本 + 独立性表述），台账与报告对如实登记，不得省略；**本片主控漂移计数 = 1**（再 1 次触发停止条件⑥）。账目：付费 0/8、premium 0/190 维持不变；C1 先记账后执行、失败即停并升级。R-1 维持（BYOK 凭据主机可用性由 ② 探查后如实标注）；R-3 的 C8 保留，降级条件照旧。其余裁定（a–e 原裁定 + 盲审抽 1 次）不因环境变更而改。
