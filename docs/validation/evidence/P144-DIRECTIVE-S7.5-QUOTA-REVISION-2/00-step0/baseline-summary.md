# P144 步骤 0 基线摘要

- 切片：P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2`（§7.5 额度分层第二次修订 · 治理片 docs-only · M · 中高风险 · 停点 1 真实停点 + 裁定后无人值守 · 停于 ⑩ 不提交）
- 日期：2026-12-27；阶段：步骤 0（锚点核对与基线登记）；状态：步骤 0 完成，进入 ① 修订方案书
- 口径：本摘要为步骤 0 的机械读数记录；三作用域基线在工作区干净态（porcelain 0）实测。

## 锚点与机械读数

| 项 | 读数 | 核对命令 / 证据 |
|---|---|---|
| HEAD | `d2683e6` | `git rev-parse --short HEAD` |
| origin/main | `d2683e6` | `git rev-parse --short origin/main` |
| 工作区 | porcelain 0（起跑前） | `git status --porcelain=v1 -uall` |
| 准则版本 | v1.99 | `docs/DELIVERY_DIRECTIVE.md` 头部 |
| SELFTEST | 849/849 | `00-step0/selftest-baseline.txt` |
| 三作用域 | tree changed=0 / index changed=0 / ci changed=4；均 `TOTAL_FAIL=0` | `00-step0/gate-baseline-{tree,index,ci}.txt`（`--all --skip-base`，干净树态实测） |
| 滚动窗口 | v118=303 / v119=327 / v120=341（no-tail，CN/EN 对称） | 磁盘按 LF 计数 |
| P143 报告对 | 实测 no-tail = 378（CN/EN 对称）；起跑消息锚点 = 377（**漂移 +1，已登记**，见下） | `docs/validation/p143-s2-sg1-reassessment{,_EN}.md` |
| P142 报告对 | no-tail = 509（CN/EN 对称） | `docs/validation/p142-s2-sg8-revalidation-3{,_EN}.md` |
| P141 报告对 | no-tail = 470（CN/EN 对称） | `docs/validation/p141-s2-lt-durability-class-granularity-wiring{,_EN}.md` |
| 机械读数 | ADR max 69（下一可用 = ADR-070，顺延预告）/ OB max 167 / DR 23（观察中）/ 顺延 33 | `docs/ADR_REGISTER.md`、`docs/DELIVERY_DIRECTIVE.md`、台账 |
| c6slot 构建证据条目现状 | 3 条（`request-completion` / `launch-intent` / `terminal-intent`） | 台账 P141/P142 完成记录（只读） |
| sessbridge | 零改动（porcelain 0） | `git -C d:\LZProjects\sessbridge status --porcelain=v1 -uall` |
| tmp 顶层 | `.gitkeep` + `gates-cache/` + `P135-S2-REAL-DISPATCH-PILOT/`（起跑前） | `Get-ChildItem tmp -Force` |
| 门表镜像 SHA256（基线） | CN `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc` / EN `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a` | `docs/validation/s1-exit{,_EN}.md`（与 P143 零改动参照同值） |
| CONTRACTS 镜像 SHA256（基线） | CN `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` / EN `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d` | `docs/CONTRACTS{,_EN}.md`（与 P143 零改动参照同值） |
| 准则镜像 SHA256（改前基线） | CN `6d50b10687169fb53d4ee50811cf745f722822699d39f8d4695752d2346aee49` / EN `c43125f927f6891ed27331429d198bdb146901ada1ae3e13f622a8708d13b427` | `docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.99） |

## 锚点漂移登记（起跑消息「漂移先登记」）

| 编号 | 锚点 | 起跑消息值 | 磁盘实测 | 原因 | 处置 |
|---|---|---|---|---|---|
| A-DRIFT-1 | P143 报告对 no-tail | 377 | 378（CN/EN 对称） | ⑪ 回填提交 `d2683e6`（`docs: P143 closeout backfill CI evidence (§11.2)`）将 §12 表 5 行占位替换为 6 行（净 +1 行）；起跑消息锚点取自回填前读数 | 如实登记，不追改 P143 报告（冻结）；后续行数以磁盘实测为准 |

## 起跑消息 ↔ 准则冲突登记（COD-1）

| 编号 | 冲突面 | 起跑消息 | 准则（权威） | 处置 |
|---|---|---|---|---|
| COD-1 | DEV_PLAN P1.9 P144 行 | §四 / §七 要求「DEV_PLAN P1.9 P144 行 / 追加 P144 条目（§1.8.2）」 | §1.8.2「准则治理片不登记 DEV_PLAN（§11.2 的 OB-12 域划分不变）」+ §11.2 OB-12「准则治理切片的权威台账 = 附录 C.0–C.0x，不回写 DEV_PLAN」+ P129（同型 §7.5 修订治理片）先例未回写 | 按起跑消息首段「有冲突以准则为准」⇒ 步骤 0 不写 DEV_PLAN；冲突逐条登记并列入停点 1 候选 c 交用户裁定（不得自行决定） |

## §7.7 盲审窗口判定（步骤 0 判定并回执申报）

- 判定：**不抽**（非必抽，按比例窗口未满 4）。
- 必抽三触发词（所有权 / 停机 / 身份）：§7.5 额度修订不触 ⇒ 不成立。
- 窗口口径：按 §12.4 按比例抽查记录块 P131–P134 补登注记 ④「后续窗口自 P135 起按 §7.7 正常推进」；计数对象 = 非必抽正式切片（含判定片自身，v1.99 起）。
- 窗口读数：P135–P143 均为必抽盲审 1 次（不计入按比例分子）；P144 为非必抽正式切片、窗口第 1 片（1 < 4）⇒ 不抽。
- 登记去向：本片 §12.4 按比例抽查记录块新增 P144 判定行（CN/EN 对称）；本片报告 §7 记录理由。

## 步骤 0 落盘与工作目录

- 证据包：`docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/`；初始件含 `00-briefing.md`、`freedom-list.md`、`input-list.md`、`00-step0/`。
- 临时件目录：`tmp/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/`（⑧c 前只增不删）；`06-dispatch-receipts/` 已建（OB-161 六字段回执件逐次落盘）。
- R/D 基线：R = 0、D = 0。
- ADR 顺延预告：ADR-070（本片立项 + 停点 1 裁定 + ② 升级条款如触发，比照 ADR-064 / ADR-066 / ADR-067 / ADR-068 / ADR-069 先例；停点 1 裁定后登记）。
- 探针：0；环境：Windows 本机；不开 Ubuntu VM、不开网络代理；`GOOS=linux go vet` 对向覆盖编译面、CI ubuntu 腿（含 Race 腿）补真实测试。
- 台账：P144 段双语新增（候选转正全字段 + 起跑登记）——见 `docs/t027/REMAINING_SLICES{,_EN}.md`。
