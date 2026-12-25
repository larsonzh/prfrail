# P140 步骤 0 基线摘要

- 切片：P140 `S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT`（L/T 记录类粒度/覆盖句协议修订 · 协议修订类 docs-only · M · 中高风险）
- 日期：2026-12-26；阶段：步骤 0（锚点核对与基线登记）；状态：步骤 0 完成，待停点 1 用户裁定
- 口径：本摘要是步骤 0 的机械读数记录；三作用域基线在 HEAD 的干净 detached worktree 上运行，避免步骤 0 新写入的证据文件污染基线作用域。

## 锚点与机械读数

| 项 | 读数 | 核对命令 / 证据 |
|---|---|---|
| HEAD | `886a206` | `git rev-parse --short HEAD` |
| origin/main | `886a206` | `git rev-parse --short origin/main` |
| 工作区 | porcelain 0（起跑前） | `git status --porcelain=v1 -uall` |
| 准则版本 | v1.99 | `docs/DELIVERY_DIRECTIVE.md` 头部 |
| SELFTEST | 849/849 | `00-step0/selftest-baseline.txt` |
| 三作用域 | tree changed=0 / index changed=0 / ci changed=2；均 `TOTAL_FAIL=0` | `00-step0/gate-baseline-{tree,index,ci}.txt`（HEAD 干净 detached worktree） |
| 滚动窗口 | v116=267 / v117=279 / v118=303（no-tail，CN/EN 对称） | 磁盘按 LF 计数 |
| P139 报告对 | no-tail = 623 | `docs/validation/p139-s2-lt-durability-slot-evidence{,_EN}.md` |
| ADR max | 65（ADR-066 未登记，顺延预告） | `docs/ADR_REGISTER.md` |
| OB max | 166 | `docs/DELIVERY_DIRECTIVE.md` |
| DR max | 23 | `docs/t027/REMAINING_SLICES.md` |
| 试点顺延独立登记位 | 第 33 次（本片非试点、无顺延） | `docs/t027/CHECKLIST_v118.md` §一 |
| sessbridge | 零改动（porcelain 空） | `git -C d:\LZProjects\sessbridge status --short` |
| tmp 顶层 | `.gitkeep` + `gates-cache` + `P135-S2-REAL-DISPATCH-PILOT/`（起跑前） | `Get-ChildItem tmp -Force` |

## 步骤 0 落盘与工作目录

- 证据包：`docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/`；初始件含 `00-briefing.md`、`freedom-list.md`、`input-list.md`、`00-step0/`。
- 临时件目录：`tmp/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/`（⑧c 前只增不删；基线与后续阶段日志在 `tmp/` 内同步留存）。
- 基线 worktree：`tmp/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/baseline-wt/`（detached HEAD，仅用于取得不受步骤 0 写入影响的干净三作用域读数；⑧c 时随本片临时目录一并清理并执行 worktree 清理）。
- R/D 基线：R = 0、D = 0。
- ADR 顺延预告：ADR-066（停点 1 裁定后按需登记；② 升级条款触发时按 ADR-061 / 063 / 064 / 065 先例登记）。
- 探针：0；环境：Windows 本机；不开 Ubuntu VM、不开网络代理。
