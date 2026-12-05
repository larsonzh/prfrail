# P112 S2-SG8-VALIDATION · 02-vm 执行注记（02-execution-notes）

- 切片：P112 `S2-SG8-VALIDATION` · 角色：② 执行者（`DeepSeek V4.1 Flash (deepseek)`）· 日期：2026-12-05
- 执行环境：Ubuntu VM `10.0.0.199`（用户 `larson`，go1.22.12，repo 已对齐 `b95b4be`）
- **结论：步骤 0 探查后命中停止条件 ②（CLI 不可用 / 凭据不可得），C1–C8 全部未执行；本片停在证据采集起点，未消耗任何 premium credits，未改动任何生产代码。**

## 1 步骤 0 执行事实

- VM 连通性正常；`~/go1.22/bin/go` = go1.22.12（与 CI 对齐）；网络可达 `registry.npmjs.org`（HTTP 200，2.17 s）与 `github.com`（HTTP 200，0.87 s）。
- VM repo 初始 HEAD = `dc785ed6`（b95b4be 的祖先），带 6 项 P53 `FIX-GAP-77-SYMLINK-ESCAPE` 时代未提交遗留（2 修改 + 4 未跟踪）；已备份至 VM `~/p112-sg8-work/vm-dirty-backup/` 后按切片指示 `git fetch origin && git checkout -f b95b4be` 对齐，**porcelain = 0**。
- **pinned Copilot CLI 不存在**：方案书 §环境事实 所列路径（`~/copilot-cli`、`~/.local/bin` 等）全部为空；`-xdev` 全盘搜索唯一命中是 VS Code 扩展缓存 VSIX（`github.copilot-chat-0.45.1`），非 CLI。
- **`/usr/bin/copilot` 是 VS Code 1.149.0 的 Rust shim（自动安装器）**：符号链接 → `/usr/share/code/bin/copilot-shim/copilot`；运行只输出「GitHub Copilot CLI was not found…」，本体需交互式终端安装（`Install GitHub Copilot CLI? [y/N]`）或 VS Code 策略放开自动下载——本机 `/etc/vscode/policy.json` 不存在（默认策略下 shim 拒绝自动安装），且**安装本体仍无法解决凭据问题**。
- **host-auth 凭据四路径全缺**：`~/.config/gh` 缺失、`~/.config/github-copilot` 缺失、env 无 `GH_*`/`COPILOT_*` 键、无 `secret-tool`；`~/.copilot` 仅存 2026-08-28 的 IDE 旧配置（`config.json` 131 字节），非 CLI 凭据。
- **无 sudo / 无 node / 无 npm**：`sudo -n true` 失败；`which npm node npx` 全空；apt 仅列候选（nodejs 18.19.1 / npm 9.2.0）但无 sudo 不可安装。

## 2 F-1 修正登记（方案书环境事实与实况不符处，② 按裁定修正）

| # | 方案书引用 | 方案书表述 | 实况 | 修正 |
|---|---|---|---|---|
| E-1 | 任务简报「环境事实（已核实，直接复用）」第 2 条 | pinned Copilot CLI sha256 `D3F3BB7B…0F671EE2`、144,796,448 字节（DR-1 记录）；「VM 常见路径 `~/copilot-cli`、`~/.local/bin` 等」 | 该 sha256 文件为 **Windows 平台二进制**（`copilot-win32-x64\copilot.exe`，已在 Windows 主机逐字复核）；VM 全盘无该 sha 文件、无任何 Linux Copilot CLI | 该环境事实**不成立**：DR-1 的 pin 是 Windows exe，不可在 Ubuntu 执行；VM 无任何可执行 pinned CLI。「从 Windows 主机搜索同 sha256 文件并 scp 上传」不可行（PE 二进制在 Linux 上不可执行） |
| E-2 | 方案书 §8 风险 2 | 「VM 网络 / pinned CLI 可用性：C1 作前置预检，失败即停并升级」 | VM 网络可用；**CLI 不可用 + 凭据不可得** | 按方案书自身条款执行：C1 预检失败 ⇒ 停并升级（本注记即升级依据） |
| E-3 | 方案书 §1 环境列「host-auth」 | 假定 VM 上 host-auth 凭据已就绪 | 凭据四路径全缺；探针子进程环境白名单（`copilotCLIEnvironmentAllowlist`，`internal/adapters/ai_probe_copilot_executor.go:88-93`）不含 `GH_TOKEN`/`GITHUB_TOKEN`，host-auth 只能依赖 CLI 自身持久凭据，而该持久凭据不存在 | host-auth 在 VM 上**条件不可执行**（与 C2 BYOK 的「凭据不可得 ⇒ 判不可执行」同原则） |
| E-4 | 方案书 §1 命令形态（C1–C8 全套旗标） | `--channel/--copilot/--max-requests/--out/--chain/--json` 与 run 侧七旗标组 | 本机源码核对一致（`internal/console/ai.go:291-298`、`internal/console/cli.go:492` runUsage）；但未能在 VM 实机 `--help` 验证（prfrail 未构建即停） | 旗标形态无需修正；**VM 实机 `--help` 读数缺失**，留待环境解锁后补做 |
| E-5 | 方案书 §3.3 / C3/C7 | KL-4 写模式与崩溃半写实测落 C3/C7 | 未执行 | 留待环境解锁 |

## 3 停止条件判定

- 命中**停止条件 ②**：「C1 预检失败（CLI 不可用 / 网络不通 / VM 不可达）」——CLI 不可用成立（pinned 二进制不存在、凭据不存在、无法非交互安装）。
- 未命中其它停止条件：① 额度用尽（未到执行点）；③ 实测暴露需改生产代码的缺陷（未执行任何验证）；④ 连续 2 次读数冲突（未执行验证）。

## 4 各验收项终态（均未执行，无读数可报告）

- 验收 1（C1 host-auth `ai check`）：**未执行**——CLI / 凭据不可得。
- 验收 2（C2 BYOK `ai check`）：**未执行**——BYOK 凭据不可得（同 C1）；按 R-1 裁定原则如实标注，不伪造读数。
- 验收 3（C3 端到端 completed + 六事实 + pid 对账）：**未执行**。
- 验收 4（三态）：**未执行**（空态复用源 C3 不存在；C4/C5 未跑）。
- 验收 5（usage.json / R-C 严格解码）：**未执行**（依赖 C3 工件）。
- 验收 6（enforcement 矩阵对照）：**未执行**（依赖 C3 cmdline 快照）。
- 验收 7（三负例 C6/C7/C8）：**未执行**。
- 六事实与 pid 腿逐字节对账：**无对象**（无任何 run 执行）。
- 三态互不推、负例闭集断言：**无实测数据**。

## 5 计量汇总

- 付费调用执行 0 / 8；premium credits 实际消耗 **0 / 190**（上界未动用）；重试 0。
- 无任何 provider 调用发生，无 `usage.json`、无结算 R/C 记录。

## 6 解锁选项（升级用户裁决，② 不自行继续）

1. **（推荐）用户裁定 C1 预检失败后的去向**：a) 在 VM 上预置 pinned Linux Copilot CLI（如 `github/copilot-cli` 官方发布包，pin 其二进制 sha256）+ 完成 host-auth（设备流登录或显式授权将凭据注入 VM）；b) 将执行环境改为 Windows 本机（DR-1 pin `D3F3BB7B…` 与 Credential Manager 凭据已就绪）——属方案书环境修订，需用户裁定；c) 判 C1/C2 不可执行、以替代证据（`agent_runner_native_a6_test.go`、`p85_t8a_tester_test.go` 单测 + P109/P111 装配证据）收口并如实标注缺口。
2. 任一解锁路径确认后，② 按本账继续 C1 记账 → 执行。

## 7 风险登记（Medium+，供 ⑤⑥⑦ 审查）

- **R-1（High · 环境不可执行）**：VM 无 pinned CLI、无凭据、无 sudo ⇒ 七项验收整体无法执行；方案书「已核实」环境事实失真（E-1/E-3）。建议 ① 修订方案书环境段或用户裁定执行环境迁移。
- **R-2（Medium · 凭据转移边界）**：Windows 主机 `gh` 令牌（larsonzh）未经用户授权不得注入 VM；若选择 VM 继续，凭据注入方式必须由用户显式授权并保持值不落盘、不进日志、不进证据。
- 无其它 Medium+。

## 8 证据工件落点

- `02-vm/00-step0/00-step0-transcript.md`（五次探查原始读数 + Windows 侧核实）
- `02-vm/00-step0/01-probe-scripts.md`（脚本逐字存档）
- `02-vm/02-probe-ledger.md`（探针账）
- `02-vm/02-execution-notes.md`（本件）
- `02-vm/replay.md`（VM 状态重建步骤）
- 未创建 `c1/..c8/` 目录：无任何付费调用执行，无 run-dir 工件。

IMPLEMENT: BLOCKED — 停止条件 ②：VM 无 pinned Copilot CLI 二进制、无 host-auth 凭据、无 sudo（证据：`02-vm/00-step0/00-step0-transcript.md` §1–§6）；C1–C8 全部未执行，付费 0/8、credits 0/190，待用户裁定解锁路径（本注记 §6）。
