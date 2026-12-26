# P141 步骤 0 基线摘要

- 切片：P141 `S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING`（L/T 记录类粒度解析器接线 · 实现类 · M-L · 高风险）
- 日期：2026-12-26；阶段：步骤 0（锚点核对与基线登记）；状态：步骤 0 完成，进入 ① 实现方案书
- 口径：本摘要为步骤 0 的机械读数记录；三作用域基线在 HEAD 的干净 detached worktree 上运行，避免步骤 0 新写入的证据文件污染基线作用域。

## 锚点与机械读数

| 项 | 读数 | 核对命令 / 证据 |
|---|---|---|
| HEAD | `fd66f08` | `git rev-parse --short HEAD`（全哈希 `fd66f086c522610cadf79f45942e750e01cc4087`） |
| origin/main | `fd66f08` | `git rev-parse --short origin/main` |
| 工作区 | porcelain 0（起跑前） | `git status --porcelain=v1 -uall` |
| 准则版本 | v1.99 | `docs/DELIVERY_DIRECTIVE.md` 头部 |
| SELFTEST | 849/849 | `00-step0/selftest-baseline.txt` |
| 三作用域 | tree changed=0 / index changed=0 / ci changed=4；均 `TOTAL_FAIL=0` | `00-step0/gate-baseline-{tree,index,ci}.txt`（HEAD 干净 detached worktree） |
| 滚动窗口 | v116=267 / v117=279 / v118=303（no-tail，CN/EN 对称） | 磁盘按 LF 计数 |
| P140 报告对 | no-tail = 316（CN/EN 对称） | `docs/validation/p140-s2-lt-durability-class-granularity-contract{,_EN}.md` |
| c6slot 构建证据条目现状 | 1 条（`{windows,"",request-completion}`） | `internal/adapters/agent_runner_replay_store_c6_evidence.go` |
| ADR max | 66（下一可用 = ADR-067，顺延预告） | `docs/ADR_REGISTER.md`（ADR-066 已登记） |
| OB max | 166 | `docs/DELIVERY_DIRECTIVE.md` / v118 §五 |
| DR max | 23 | `docs/t027/REMAINING_SLICES.md` |
| 试点顺延独立登记位 | 第 33 次（本片非试点、无顺延） | `docs/t027/CHECKLIST_v118.md` §一 |
| sessbridge | 零改动（porcelain 空） | `git -C d:\LZProjects\sessbridge status --porcelain` |
| tmp 顶层 | `.gitkeep` + `gates-cache/` + `P135-S2-REAL-DISPATCH-PILOT/`（起跑前） | `Get-ChildItem tmp -Force` |

## 步骤 0 落盘与工作目录

- 证据包：`docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/`；初始件含 `00-briefing.md`、`freedom-list.md`、`input-list.md`、`00-step0/`。
- 临时件目录：`tmp/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/`（⑧c 前只增不删；基线与后续阶段日志在 `tmp/` 内同步留存）。
- 基线 worktree：`tmp/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/baseline-wt/`（detached HEAD，仅用于取得不受步骤 0 写入影响的干净三作用域读数；⑧c 时随本片临时目录一并清理并执行 worktree 清理）。
- R/D 基线：R = 0、D = 0。
- ADR 顺延预告：ADR-067（本片立项 + 停点 1 裁定 + ② 升级条款如触发，比照 ADR-064 / ADR-066 先例；停点 1 裁定后登记）。
- 探针：0；环境：Windows 本机；不开 Ubuntu VM、不开网络代理；`GOOS=linux go vet` 对向覆盖编译面、CI ubuntu 腿补真实测试；提升腿由用户执行、本片不代执行。
