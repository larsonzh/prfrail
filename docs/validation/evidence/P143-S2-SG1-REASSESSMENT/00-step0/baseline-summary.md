# P143 步骤 0 基线摘要

- 切片：P143 `S2-SG1-REASSESSMENT`（S-G1 重估 · 评估/重评类 docs-only · S-M · 中高风险）
- 日期：2026-12-27；阶段：步骤 0（锚点核对与基线登记）；状态：步骤 0 完成，进入 ① 重估方案书
- 口径：本摘要为步骤 0 的机械读数记录；三作用域基线在工作区干净态（porcelain 0）实测。

## 锚点与机械读数

| 项 | 读数 | 核对命令 / 证据 |
|---|---|---|
| HEAD | `84a9594` | `git rev-parse --short HEAD`（`84a9594a8cf98f1d44ff82e331fd507043599c5e`） |
| origin/main | `84a9594` | `git rev-parse --short origin/main` |
| 工作区 | porcelain 0（起跑前） | `git status --porcelain=v1 -uall` |
| 准则版本 | v1.99 | `docs/DELIVERY_DIRECTIVE.md` 头部 |
| SELFTEST | 849/849 | `00-step0/selftest-baseline.txt` |
| 三作用域 | tree changed=0 / index changed=0 / ci changed=2；均 `TOTAL_FAIL=0` | `00-step0/gate-baseline-{tree,index,ci}.txt` |
| 滚动窗口 | v118=303 / v119=327 / v120=341（no-tail，CN/EN 对称） | 磁盘按 LF 计数 |
| P142 报告对 | no-tail = 509（CN/EN 对称） | `docs/validation/p142-s2-sg8-revalidation-3{,_EN}.md` |
| P141 报告对 | no-tail = 470（CN/EN 对称） | `docs/validation/p141-s2-lt-durability-class-granularity-wiring{,_EN}.md` |
| P140 报告对 | no-tail = 316（CN/EN 对称） | `docs/validation/p140-s2-lt-durability-class-granularity-contract{,_EN}.md` |
| c6slot 构建证据条目现状 | 3 条（`request-completion` / `launch-intent` / `terminal-intent`） | `internal/adapters/agent_runner_replay_store_c6_evidence.go` |
| ADR max | 68（下一可用 = ADR-069，顺延预告） | `docs/ADR_REGISTER.md`（ADR-068 已登记） |
| OB max | 167 | `docs/DELIVERY_DIRECTIVE.md` / v120 §五 |
| DR max | 23 | `docs/t027/REMAINING_SLICES.md` |
| 试点顺延独立登记位 | 第 33 次（本片非试点、无顺延） | `docs/t027/CHECKLIST_v120.md` §一 |
| sessbridge | 零改动（porcelain 空） | `git -C d:\LZProjects\sessbridge status --porcelain` |
| tmp 顶层 | `.gitkeep` + `gates-cache/` + `P135-S2-REAL-DISPATCH-PILOT/`（起跑前） | `Get-ChildItem tmp -Force` |
| 门表镜像 SHA256（基线） | CN `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc` / EN `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a` | `docs/validation/s1-exit{,_EN}.md`（与 P142 零改动参照同值） |
| CONTRACTS 镜像 SHA256（基线） | CN `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` / EN `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d` | `docs/CONTRACTS{,_EN}.md`（P141 最终值，本片零改动参照） |

## 步骤 0 落盘与工作目录

- 证据包：`docs/validation/evidence/P143-S2-SG1-REASSESSMENT/`；初始件含 `00-briefing.md`、`freedom-list.md`、`input-list.md`、`00-step0/`。
- 临时件目录：`tmp/P143-S2-SG1-REASSESSMENT/`（⑧c 前只增不删；后续阶段日志在 `tmp/` 内同步留存）。
- R/D 基线：R = 0、D = 0。
- ADR 顺延预告：ADR-069（本片立项 + 停点 1 裁定 + ② 升级条款如触发，比照 ADR-064 / ADR-066 / ADR-067 / ADR-068 先例；停点 1 裁定后登记）。
- 探针：0；环境：Windows 本机；不开 Ubuntu VM、不开网络代理；`GOOS=linux go vet` 对向覆盖编译面、CI ubuntu 腿补真实测试；无新提升腿（P135 证据只读引用、不重跑、不代执行）。
