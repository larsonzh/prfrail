# P146 步骤 0 基线摘要

- 切片：P146 `S2-P133-RESIDUAL-CLOSEOUT`（P133 残余收口 · 安全域实现 + 收口混合 · M · 中高风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）
- 日期：2026-12-28；阶段：步骤 0（锚点核对与基线登记）；状态：步骤 0 完成，进入 ① 方案书
- 口径：本摘要为步骤 0 的机械读数记录；三作用域基线在工作区干净态（porcelain 0）实测。

## 锚点与机械读数

| 项 | 读数 | 核对命令 / 证据 |
|---|---|---|
| HEAD | `b9ad665` | `git rev-parse --short HEAD` |
| origin/main | `b9ad665` | `git rev-parse --short origin/main` |
| origin 远端 | `git@github.com:larsonzh/prfrail.git`（SSH；仅 origin） | `git remote -v` |
| 工作区 | porcelain 0（起跑前） | `git status --porcelain=v1 -uall` |
| 准则版本 | v1.100（日期 2026-12-27） | `docs/DELIVERY_DIRECTIVE.md` 头部 |
| SELFTEST | 849/849 | `00-step0/selftest-baseline.txt` |
| 三作用域 | tree changed=0 / index changed=0 / ci changed=2；均 `TOTAL_FAIL=0` | `00-step0/gate-baseline-{tree,index,ci}.txt`（`--all --skip-base`，干净树态实测；ci 作用域按本地默认 `HEAD^..HEAD`＝`b9ad665` 实测 changed=2） |
| 滚动窗口 | v120=341 / v121=362 / v122=378（no-tail，CN/EN 对称） | 磁盘按 LF 计数 |
| P145 报告对 | no-tail = 422（带尾行 423；CN/EN 对称） | `docs/validation/p145-s2-cost-ledger-persistence{,_EN}.md` |
| 机械读数 | ADR max 71（下一可用 = ADR-072，顺延预告）/ OB max 167 / DR max 24（观察中）/ 顺延 33 | `docs/ADR_REGISTER.md`、`docs/DELIVERY_DIRECTIVE.md`、台账 |
| c6slot 构建证据条目现状 | 3 条（`request-completion` / `launch-intent` / `terminal-intent`） | `internal/adapters/agent_runner_replay_store_c6_evidence.go` |
| schemas / 契约文件 | schemas 38 个 `.json`；`testdata/contracts` 递归 17 文件（契约测试 fixtureCount 口径为 157） | `00-step0/counts-baseline.txt` |
| sessbridge | 零改动（porcelain 0） | `git -C d:\LZProjects\sessbridge status --porcelain=v1 -uall` |
| tmp 顶层 | 起跑前 `.gitkeep` + `gates-cache/` + `P135-S2-REAL-DISPATCH-PILOT/`；步骤 0 新增 `P146-S2-P133-RESIDUAL-CLOSEOUT/` | `Get-ChildItem tmp -Force` |
| 门表镜像 SHA256（基线） | CN `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc` / EN `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a` | `docs/validation/s1-exit{,_EN}.md`（`00-step0/protected-baseline-sha256.txt`） |
| CONTRACTS 镜像 SHA256（基线） | CN `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` / EN `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d` | `docs/CONTRACTS{,_EN}.md`（`00-step0/protected-baseline-sha256.txt`） |
| 准则镜像 SHA256（改前基线） | CN `bb13a76266d238f665449613bba8f6751516b56c8cbc16402e7995722429caf8` / EN `61a73a6544db18e26ba2fb7c4823cf63d7a3b3eeea22951f7dc1dea64548e556` | `docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.100；`00-step0/protected-baseline-sha256.txt`） |
| 判据本体基线 | `tools/gates/**` 101 文件 SHA256 清单 | `00-step0/tools-gates-baseline-sha256.txt` |

## 锚点漂移登记（起跑消息「漂移先登记」）

| 编号 | 锚点 | 起跑消息值 | 磁盘实测 | 原因 | 处置 |
|---|---|---|---|---|---|
| — | — | — | — | 本片步骤 0 实测锚点与起跑消息逐项一致，无漂移 | 无需登记 |

## §7.7 盲审窗口判定（步骤 0 判定并回执申报）

- 判定：**必抽 1 次**（三触发词之一「身份」命中；独立于按比例窗口，不计入按比例分子）。
- 触发词逐词陈述：**身份**成立——本片 R-1 硬化在 PS setter 侧增加提升令牌 / 受管令牌绑定校验（调用方令牌身份语义）并新增伪造防护断言；**所有权**与**停机**不在本片核心语义范围（不新增所有权或停机行为，仅为 setter 身份验证与键名对齐收口）。
- 口径：按起跑消息二「预判命中三触发词 ⇒ 必抽 1（⑦ 前、不附清单、另计 +1、Codex 常规档）」；§12.4 ⑬ 为 P135 起唯一权威口径。
- 登记去向：本片回执申报判定；报告 §7 记录理由；抽位行不新增（按比例无抽查发生；必抽独立于窗口）。
- 窗口说明（供参考）：P135–P143 均属必抽类；P144 / P145 为非必抽正式切片（2 < 4）；本片（P146）为必抽类，不改变按比例窗口计数。

## 步骤 0 落盘与工作目录

- 证据包：`docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/`；初始件含 `00-briefing.md`、`freedom-list.md`、`input-list.md`、`00-step0/`、`MANIFEST.md`、`SHA256SUMS.txt`。
- 临时件目录：`tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/`（⑧c 前只增不删）；`06-dispatch-receipts/` 已建（OB-161 六字段回执件逐次落盘）。
- R/D 基线：R = 0、D = 0。
- ADR 顺延预告：ADR-072（本片立项 + 停点 1 裁定 + ② 升级条款如触发，比照 ADR-064 / ADR-066 / ADR-067 / ADR-068 / ADR-069 / ADR-070 / ADR-071 先例；停点 1 裁定后登记）。
- 探针：0；环境：Windows 本机；不开 Ubuntu VM、不开网络代理；`GOOS=linux go vet` 对向覆盖编译面、CI ubuntu 腿（含 Race 腿）补真实测试。
- 台账：P146 段双语新增（候选转正全字段 + 起跑登记）——见 `docs/t027/REMAINING_SLICES{,_EN}.md`。
- DEV_PLAN：P1.9 追加 P146 条目（§1.8.2 登记分工）——见 `docs/DEV_PLAN{,_EN}.md`。
