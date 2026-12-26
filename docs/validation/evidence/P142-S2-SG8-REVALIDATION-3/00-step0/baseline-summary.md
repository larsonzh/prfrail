# P142 步骤 0 基线摘要

- 切片：P142 `S2-SG8-REVALIDATION-3`（S-G8 复验 + 环境前置登记 · 验证复验 + 条件实现类 · M · 中高风险）
- 日期：2026-12-26；阶段：步骤 0（锚点核对与基线登记）；状态：步骤 0 完成，进入 ① 复验方案书
- 口径：本摘要为步骤 0 的机械读数记录；三作用域基线在工作区干净态（porcelain 0）实测。

## 锚点与机械读数

| 项 | 读数 | 核对命令 / 证据 |
|---|---|---|
| HEAD | `b660943` | `git rev-parse --short HEAD`（`b660943e4e19e48782f31918b234ff02da76feb3`） |
| origin/main | `b660943` | `git rev-parse --short origin/main` |
| 工作区 | porcelain 0（起跑前） | `git status --porcelain=v1 -uall` |
| 准则版本 | v1.99 | `docs/DELIVERY_DIRECTIVE.md` 头部 |
| SELFTEST | 849/849 | `00-step0/selftest-baseline.txt` |
| 三作用域 | tree changed=0 / index changed=0 / ci changed=4；均 `TOTAL_FAIL=0` | `00-step0/gate-baseline-{tree,index,ci}.txt` |
| 滚动窗口 | v117=279 / v118=303 / v119=327（no-tail，CN/EN 对称） | 磁盘按 LF 计数 |
| P141 报告对 | no-tail = 470（CN/EN 对称） | `docs/validation/p141-s2-lt-durability-class-granularity-wiring{,_EN}.md` |
| P140 报告对 | no-tail = 316（CN/EN 对称） | `docs/validation/p140-s2-lt-durability-class-granularity-contract{,_EN}.md` |
| c6slot 构建证据条目现状 | 3 条（`request-completion` / `launch-intent` / `terminal-intent`） | `internal/adapters/agent_runner_replay_store_c6_evidence.go` |
| ADR max | 67（下一可用 = ADR-068，顺延预告） | `docs/ADR_REGISTER.md`（ADR-067 已登记） |
| OB max | 166 | `docs/DELIVERY_DIRECTIVE.md` / v119 §五 |
| DR max | 23 | `docs/t027/REMAINING_SLICES.md` |
| 试点顺延独立登记位 | 第 33 次（本片非试点、无顺延） | `docs/t027/CHECKLIST_v119.md` §一 |
| sessbridge | 零改动（porcelain 空） | `git -C d:\LZProjects\sessbridge status --porcelain` |
| tmp 顶层 | `.gitkeep` + `gates-cache/` + `P135-S2-REAL-DISPATCH-PILOT/`（起跑前） | `Get-ChildItem tmp -Force` |

## 步骤 0 落盘与工作目录

- 证据包：`docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/`；初始件含 `00-briefing.md`、`freedom-list.md`、`input-list.md`、`00-step0/`。
- 临时件目录：`tmp/P142-S2-SG8-REVALIDATION-3/`（⑧c 前只增不删；后续阶段日志在 `tmp/` 内同步留存）。
- R/D 基线：R = 0、D = 0。
- ADR 顺延预告：ADR-068（本片立项 + 停点 1 裁定 + ② 升级条款如触发，比照 ADR-064 / ADR-066 / ADR-067 先例；停点 1 裁定后登记）。
- OB 预告：OB-167（仅当停点 1 裁定 OB 登记形态时登记）。
- 探针：0；环境：Windows 本机；不开 Ubuntu VM、不开网络代理；`GOOS=linux go vet` 对向覆盖编译面、CI ubuntu 腿补真实测试；P135 提升腿证据只读引用、不重跑、不代执行。
