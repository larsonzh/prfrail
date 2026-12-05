# P112-RESUME · 02-win 复跑探针账（02-probe-ledger-resume）

- 切片：P112-RESUME `S2-SG8-VALIDATION` · 角色：② 执行者（`DeepSeek V4.1 Flash (deepseek)`，High 档）· 日期：2026-12-05
- 执行环境：**Windows 本机**（原裁定 b）· repo HEAD = `4f8a5c6`
- 口径：原裁定 b 沿用——8 次付费调用（C1–C8）+ premium credits 上界 **190**；**复跑从 0 计，全额度可用**；每次**先记账后执行**；重试计入；额度用尽即停。
- 记账口径（沿用旧件 02-probe-ledger.md）：`paid= 是/否` 由**是否发生真实 provider 请求**决定；被预检/安装来源判据拒绝、未 spawn 子进程的调用记 `paid=否`、credits 结算 0。
- 本件为复跑新增账本（旧件 `02-probe-ledger.md` 属冻结 27 件，未动）；付费/premium 真值 = 各 run 的 `usage.json` 与结算 R/C 摘要。

## 1 账目表（执行前登记）

| # | 用途 | 是否付费 | credits 估算 | 状态（执行前） |
|---|---|---|---|---|
| C1 | host-auth `ai check`（验收 1，复跑） | 是 | 1（host-auth 成功探针固定 1） | 已登记（结算见 §2） |
| C2 | secret/BYOK `ai check`（验收 2） | 是（外部计量，premium 0） | 0 | 已登记，待 C1 之后判定 |
| C3 | 正向 `prfrail run`（验收 3/4 空态/5/6） | 是 | 1–5（上界 30） | 已登记，待 C1 之后 |
| C4 | 缺失态注入 run（验收 4） | 是 | 同上 | 已登记，待 C3 之后 |
| C5 | 非空态注入 run（验收 4） | 是 | 同上 | 已登记，待 C4 之后 |
| C6 | 负例 · 日志截断（验收 7） | 是 | 同上 | 已登记，待 C5 之后 |
| C7 | 负例 · 外部 stop（验收 7） | 是 | 同上 | 已登记，待 C6 之后 |
| C8 | 负例 · 超时（验收 7） | 是 | 同上 | 已登记，待 C7 之后 |

## 2 结算读数

| # | 用途 | 是否付费 | credits 估算 | 终态 | 结算读数 |
|---|---|---|---|---|---|
| C1 | host-auth `ai check`（复跑） | **否**（安装来源判据拒绝，未 spawn） | 0（原估 1，未发生） | 拒绝：`exit=1`、`errorClass=cli_unavailable`；错误 = 安装来源判据在 `C:\Users\妙妙呜` 的 DELETE 权探测共享冲突（详见 `00-resume-probe/03-install-source-precheck.txt`） | provider 请求 0、premium 0；**无 `--out` 记录**（拒绝早于 record 落盘）。证据：`c1-resume/01-stdout.txt`、`c1-resume/03-out-record-absent.txt` |
| C2–C8 | — | **未执行** | 0 | 未执行 | 依赖 C1 `available`；C1 拒绝 ⇒ 按起跑消息「二 次级阻断处置」停下报用户 |

**合计**：执行 1 次（C1，0 付费）/ 8；**premium credits 0 / 190**；重试 0；未发生任何 provider 请求，故无 `usage.json`、无 R/C 结算摘要。

## 3 记账纪律自述

- C1 的登记在**执行前**完成（本文件 §1 已含 C1 行），执行后回填 §2 结算读数，符合「先记账后执行」。
- 未发生「重试计入」情形（无重试）；未发生额度透支。
- 计量真值口径未变：若后续解锁执行，仍以各 run 的 `usage.json` 与结算 R/C 摘要为真值，超出上界即停。

## 4 复执登记（2026-12-05 · 管理员只读安装目录就绪后 · 用户点名继续）

- 前置事实（落盘 `00-resume-probe/04-admin-install-dir-precheck.txt`）：`C:\Program Files\prfrail-copilot\copilot.exe` 与 DR-1 pin 逐字节一致；目录/叶节点所有者 = `BUILTIN\Administrators`、`Users:(OI)(CI)(RX)` 只读；产品校验器判 `WINDOWS_DENIES=true`、`OK`。旧探查件与旧 C1 捕获件（c1-resume/）未动。
- 额度口径：付费 8 次 / premium 190 不变（用户点名原文）；复执登记先于执行。

| # | 用途 | 是否付费 | credits 估算 | 状态（执行前登记） |
|---|---|---|---|---|
| C1-r2 | host-auth `ai check`（复执，`--copilot "C:\Program Files\prfrail-copilot\copilot.exe"`） | 是 | 1（host-auth 成功探针固定 1） | 已登记（结算见 §5） |
| C2 | secret/BYOK `ai check`（验收 2） | 是（外部计量，premium 0）；凭据缺失 ⇒ 判不可执行 | 0 | 已登记，待 C1 之后 |
| C3 | 正向 `prfrail run`（验收 3/4 空态/5/6） | 是 | 1–5（上界 30） | 已登记，待 C1 之后 |
| C4 | 缺失态注入 run（验收 4） | 是 | 同上 | 已登记，待 C3 之后 |
| C5 | 非空态注入 run（验收 4） | 是 | 同上 | 已登记，待 C4 之后 |
| C6 | 负例 · 日志截断（验收 7） | 是 | 同上 | 已登记，待 C5 之后 |
| C7 | 负例 · 外部 stop（验收 7） | 是 | 同上 | 已登记，待 C6 之后 |
| C8 | 负例 · 超时（验收 7） | 是 | 同上 | 已登记，待 C7 之后 |

## 5 复执结算读数

| # | 用途 | 是否付费 | credits | 终态 | 结算读数 |
|---|---|---|---|---|---|
| C1-r2 | host-auth `ai check`（复执） | **是** | **1**（host-auth 成功探针固定 1，与裁定口径一致） | `exit=0`、`status=available`、`requestsUsed=1`、DUR=25.4 s | 1 次真实 provider 请求（host-auth 凭据 + `gpt-6-luna`）；premium credits = 1。`--out` record 已落盘且 recordHash 自洽。证据：`c1-pass/01-stdout.txt`、`c1-pass/availability.json`。安装来源 carrier 已随 C1-r2 首次发布（链配置目录旁，非冻结件） |
| C2 | secret/BYOK `ai check` | **否（不可执行）** | 0 | 未执行（凭据不可得，R-1） | BYOK 四必需键 + 可选 `WIRE_API` 均 `PRESENT=False`、`ProofRail/*` 凭据目标 0 个；按 R-1 判「不可执行」+ 替代证据**仅 C1-r2 host-auth 可用性 + P85 `p85_t8a_tester_test.go` 静态禁闭单测**（BYOK 正向禁闭与注入未验证；「host-auth 全链」因 C3 未执行而不存在，本行已收窄）；不伪造读数。证据：`c2-pass/00-byok-credential-recheck.txt` |
| C3–C8 | — | **未执行（结构性阻断）** | 0 | 未执行 | 见 §6：本机 AgentRunner 装配在 Step 6b 冻结策略处被管理身份写入证明恒拒绝，拒绝早于 spawn；② 按起跑消息第 8 条停下回报 |

**复跑累计合计**：执行 1 次付费（C1-r2）+ 1 次零付费拒绝（首轮 C1）+ 1 次不可执行登记（C2）；**付费 1/8、premium credits 1/190**（预算口径，非供应商账单；真值以 usage.json / R-C 结算为准）、重试 0、permit 认领 0。

## 6 结构性阻断（2026-12-05 · 0 付费 / 0 permit）

- 触发：② 在执行 C3 之前读取装配调用链并实测生产守护函数，确认 `prfrail run` 在本机必然被拒（早于 Step 8 引擎与任何 spawn）。
- 判据自述：`internal/adapters/agent_runner_policy_write_guard.go:21-24`——「On S1 the managed identity IS the operator's identity … the proof cannot succeed. That is the intended outcome, not a bug: the assembly refuses (fail-closed) and no dispatch happens.」
- 实测（生产同一函数，name + handle 两形态）：`REFUSED`，摘要 `sha256:3bc7b850699ea4ac4d933070e38e37e0b103aa6231b0b0b27103ec42d67fe5eb`；错误同时点名 policy directory 与 **parent directory**（run root）各「5 mutation right(s)」⇒ 无 ACL 预制旁路。
- 拒绝点：`internal/console/runtime_agent.go:295`（permit 认领）→ `:304` 标记 → `:309` replay store → `:326` 快照 → `:376` `agentRunnerFreezeRunPolicy`（**拒绝**）→ `:465` Step 8 引擎（不可达）。
- 计量：C3–C8 **未发生**；`paid=否`、`credits=0`；**0 枚 permit 被认领**（`c3/permit` 等路径未创建）；无 `usage.json`、无 R/C 结算摘要。
- 证据：`c3/00-guard-precheck.txt`、`c3/01-guard-probe-source.go.txt`、`c3/02-code-anchors.md`、`c3/03-stop-report.md`。
- 处置：按第 8 条停下回报主控；未自行加轮、未降级（**C8 的 R-3 降级未援引**：其替代前提 C6/C7 同未执行 ⇒ 前提不成立）、未伪造读数。
- **KL-4**：未观测（真实候选从未启动）；P109 进程级竞态证据不受影响亦未被本片补强。
- **预登记时序独立佐证（如实标注层级）**：文件级可证——本账本文件的 NTFS 创建时间早于 `availability.probedAt`（09:30:44Z），⑤ 独立实测旁证；**行级（§4 的 C1-r2 行在执行前已写入）无法事后独立核验**，以执行轮内操作顺序自述为准（§4 与执行同轮、§5 结算后置；③ 复读未发现逆序），如实标注该限制。
- **M-7.2 闭合（2026-12-05，机械自证）**：`05-frozen-integrity-raw.txt` 的 SCRIPT 段已改为 `frozen-recheck.ps1` 去 BOM 的逐字节存档（node 断言 `scriptSection === ps1-minus-bom`，989 字符全等；stdout 段 27 行 `^OK [0-9a-f]{16} <path>$`、0 报错、无 U+FFFD）；该闭合为零模型机械字节比对（§13.3.19），⑤ r2 已核其余全部子项 PASS。
