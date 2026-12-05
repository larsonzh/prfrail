# P112 S2-SG8-VALIDATION · 02-win 探针账（02-probe-ledger）

- 切片：P112 `S2-SG8-VALIDATION` · 角色：② 执行者（`DeepSeek V4.1 Flash (deepseek)`，High 档）· 日期：2026-12-05
- 执行环境：**Windows 本机**（Ubuntu VM `10.0.0.199` 已按 §9「② BLOCKED 裁定」退役本片角色）
- 上界声明（§2/§9 b）：8 次付费调用（C1–C8）+ premium credits 上界 **190**；每次**先记账后执行**；重试计入；额度用尽即停。
- 记账口径：`paid= 是/否` 由**是否发生真实 provider 请求**决定；被预检拒绝、未 spawn 子进程的调用记 `paid=否`、credits 结算 0。

## 1 账目表（执行前登记）

| # | 用途 | 是否付费 | credits 估算 | 状态（执行前） |
|---|---|---|---|---|
| C1 | host-auth `ai check`（验收 1） | 是 | 1（host-auth 成功探针固定 1） | 已执行（结算见 §2） |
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
| C1 | host-auth `ai check` | **否**（预检拒绝，未 spawn） | 0（原估 1，未发生） | 拒绝：`exit=1`、`errorClass=cli_unavailable` | provider 请求 0、premium 0；**无 `--out` 记录**（拒绝早于 record 落盘）。证据：`c1/01-stdout.txt`、`c1/03-out-record-absent.txt` |
| C2 | secret/BYOK `ai check` | **未执行** | 0 | 未执行 | 只读探查：BYOK 四键 `PRESENT=False`、无 `ProofRail/*` 凭据目标（`c2/00-credential-probe.txt`）；且同一 64 MiB 绑定会先行拒绝 |
| C3 | 正向 run | **未执行** | 0 | 未执行 | 依赖 C1 `available`（C1 失败 ⇒ 停止条件 ②） |
| C4 | 缺失态 run | **未执行** | 0 | 未执行 | 依赖 C3 |
| C5 | 非空态 run | **未执行** | 0 | 未执行 | 依赖 C3/C4 |
| C6 | 日志截断负例 | **未执行** | 0 | 未执行 | 依赖 C1/C3 |
| C7 | 外部 stop 负例 | **未执行** | 0 | 未执行 | 依赖 C1/C3 |
| C8 | 超时负例 | **未执行** | 0 | 未执行 | 依赖 C1/C3；**未援引** R-3 降级条件（C6/C7 同样未执行） |

**合计**：执行 1 次（C1，0 付费）/ 8；**premium credits 0 / 190**；重试 0；未发生任何 provider 请求，故无 `usage.json`、无 R/C 结算摘要。

## 3 记账纪律自述

- C1 的登记在**执行前**完成（本文件 §1 已含 C1 行），执行后回填 §2 结算读数，符合「先记账后执行」。
- 未发生「重试计入」情形（无重试）；未发生额度透支。
- 计量真值口径未变：若后续解锁执行，仍以各 run 的 `usage.json` 与结算 R/C 摘要为真值，超出上界即停。

