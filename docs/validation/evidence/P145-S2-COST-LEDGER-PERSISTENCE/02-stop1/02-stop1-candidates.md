# P145 停点 1 五项候选（主控汇总 · 只给推荐 + 风险标注，不得自行裁定）

> 性质：停点 1 真实停点候选回执；全部结论待用户 2026-12-28 裁定。① 方案书原文见 `01-plan/01-proposal-r1.md`（① = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`；回执 `tmp/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/01-design.json`，`startedAt` = 2026-12-28T05:30:58+08:00）。本文件不复制方案书全文，仅汇总候选、推荐与风险标注，并附主控对磁盘事实的补充核对。

## 候选 a：方案书（接线选型与实证依据 + 结算回写点与幂等键 + scope/Root 绑定选型 + 崩溃一致语义 + `cost report --ledger` 兼容 + c6slot 证据条目判定 + 波及面判定 + 验收断言清单 + ⑦ 锁定复核）

- **推荐**：候选 **A —— `internal/tickets` 同包新增文件 `durable_cost_ledger_path.go`，提供 `OpenDurableCostLedgerAt(ctx, path, record)`**，把既有盘上 `<runDir>/cost-ledger.json` 绑定到 P39/P40 冻结的 `DurableCostLedger` 协议（共享锁 + 锁内重读 + 五阶段提交 + 三态分类 + ack）；**P39/P40 冻结件 6 文件零改动**（同包新增文件访问未导出字段/方法，不修改冻结字节）。备选 B（改冻结件 `DurableCostLedgerConfig` 增加显式文件名）/ C（console 自写原子写回）/ D（改默认路径语义）/ E（复制迁移到派生路径）均已呈列，不推荐（C/D/E 破坏单一写入口或读取面，B 破冻结件边界与派生不变量）。
- **接线设计要点**：
  - 回写点 = `internal/adapters/agent_runner_terminal_publisher.go` `settleTerminalIntent`（`RecordTerminalIntent` 之后、`RecordCompletion` / `RecordTerminalClosure` 之前）；publisher 新增字段 `CostLedgerSink *tickets.DurableCostLedger`，非 nil 时走 `Settle` → `ack.RequireEntry(outcome.EntryHash)` 门（ack 无效即拒绝），nil 时保留既有内存兼容路径（既有 publisher 测试零改动）；三处调用点（新决策 + `convergeTerminal` 两处）传 `ctx`。
  - 幂等键沿用 `intent.SettlementIdempotencyKey` / `SettlementEntryID`（`stableTerminalSettlementKey(requestId, completionRecordHash)` → `settle-<20hex>`）；同键同载荷重放由 `DurableCostLedger.Settle` 在锁内重读后幂等重新确认，同键异载荷 `ErrCostSettlementConflict`，同 reservation 异键 `ErrCostReservationSettled`。
  - 崩溃一致：完全沿用 P39 设计评审 §3 提交序列与 §5 失败矩阵；提交失败三态（`ErrDurableNotCommitted` / `ErrDurableVisibleUnconfirmed` / `ErrDurableOutcomeUnknown`）在 publisher 一律返回错误、不发布 C/closure、不回滚；可见未确认不删快照、不释放额度；重放/恢复按原 intent 原键重走 sink 重新确认。Windows 目录屏障 no-op 口径照录（`durable_cost_lock_windows.go:92-96`）。
  - scope/Root：Root = runDir；canonical = `<runDir>/cost-ledger.json`（保持现有读取面不变）；identity 七字段取自 CLI 已解码的 `CostLedgerRecord`（`LedgerID` / `CreatedAt` / `ScopeKind` / `ScopeHash` / `Currency` / `PricingMode` / `PricingVersion`）；账本缺失 fail-closed（不创建、不写 `.init`、不重发初始额度）；旁路 `.lock` 与 `.init` 位于同目录。
  - `cost report --ledger` / `--run-dir`：写入字节 = `evidence.EncodeCanonical`（UTF-8 无 BOM canonical JSON），`DecodeCostLedgerRecord` / `LoadCostLedger` 可读、summary 正确更新；路径解析与 `trustedLedgerPath` 零改动 ⇒ `cost report --ledger` 不回归（硬要求），`--run-dir` 默认路径不变。
  - c6slot 证据条目：**不新增**（结算不属 replay 发布记录类闭集 5 类，不参与 publish durability 判定；现状 3 条 = `request-completion` / `launch-intent` / `terminal-intent` 不变）。
  - 波及面（预判）：`internal/tickets/**` 新增 2 文件（冻结件 6 文件零改动）；`internal/adapters/agent_runner_terminal_publisher.go` + 测试；`internal/console/runtime_agent.go` + `internal/console/cli.go`；`schemas/`（38）/`testdata/contracts/`（17）/`CONTRACTS{,_EN}.md`/`DELIVERY_DIRECTIVE{,_EN}.md`（v1.100）/`INSTALLATION{,_EN}.md`/`SECURITY{,_EN}.md`/`OPERATIONS{,_EN}.md`/`ARCHITECTURE{,_EN}.md`/`tools/gates/**`（101）预判零改动；另有常规：报告对、证据包、台账 P145 段、`DEV_PLAN{,_EN}.md` P1.9、`ADR_REGISTER{,_EN}.md` ADR-071。
- **可机械核验验收断言**（方案书 §八，硬要求）：① 结算后盘上 canonical ledger 含 settlement 条目（`idempotencyKey=settle-<hex20>`）；② `sequence` 连续无洞；③ 重开（`OpenDurableCostLedgerAt` + `LoadCostLedger`）验证通过；④ 同键重放不追加重复条目且重新确认；⑤ `cost report --ledger`（及 `--run-dir`）兼容不回归；⑥ unknown 语义不变（`OutstandingReservations()==0` / `UnknownHoldReservations()==1` / 共享上限仍计）；⑦ SELFTEST 849/849 不变；⑧ schemas（38）/fixtures（17）/门表/CONTRACTS/准则/`tools/gates/**`（101）零改动（SHA256 基线核对）；⑨ `gofmt` / `go build ./...` / `go vet ./...` / `GOOS=linux go vet` / `go test ./...` / `go vet -tags c6slot ./internal/console ./internal/adapters` / npm contracts（157）；⑩ G4b `unknown=[]`。
- **越界呈列项**：① `internal/tickets` 同包新增文件是否视为触碰「P39/P40 冻结件」边界（推荐：不触碰——冻结 6 文件文件级零改动；该新增能力已在本候选显式呈列，须停点 1 确认）；② 若 ② 复查发现 `CONTRACTS` / `OPERATIONS` / `ARCHITECTURE` 需连带修订 ⇒ 越界，停报转治理片（不得自行改）。
- **⑦ 锁定复核（预设，用户可同轮另裁）**：主读 = `independent-reviewer` + `GPT-6.2 Sol (copilot)` **Max**、**1 终审 + 2 复审**（第 2 次复审收窄输入）+ 交叉 = `independent-reviewer` + `Gemini 4 Neon (copilot)` **Extra High** 交叉 1（§5.2 组合条款、双腿同环排期；触计费语义 ⇒ 深度档，Codex/Carbon 不得单独承担）。预设低于 M 档行 1+4 字面（少 2 读），系用户 2026-12-28 裁定（预算背景 = Copilot Max 已用 99% + 额外 0%）；如实标注、不得作先例；按 OB-37 元规则由 ADR-071 独立登记（四要素 + 不得作为先例）；用户可同轮另裁 1+4。
- **风险标注**：**中高**（触计费/结算语义 + 崩溃一致写路径）；同包新增文件边界解释风险（呈列项①）；路径别名纪律由「派生唯一」变为「调用方唯一」（唯一生产调用方 = console，受 `trustedLedgerPath` 约束）；Windows 目录屏障 unproven 口径下「可见未确认」分支可达性差异（照录 P39 待裁定，不改判）；冻结件测试注释陈旧不改（仅登记）。

## 候选 b：双语等价与守恒计划

- **推荐**：报告对 `docs/validation/p145-s2-cost-ledger-persistence{,_EN}.md`（CN 权威 + EN 严格同位逐句镜像，含 §12 回填槽）；numstat 对称 + G3(a.1) 镜像硬门 + 六形状（行数/标题/加粗/竖线/空行/反引号）核对；G6-4 规避（不写「数字 + 行」类过期字面量）；G4b 规避（新字预检、unknown 即停报、**绝不扩白名单**）；G6-5（§ 引用可解析）；台账 P145 段双语同位；`DEV_PLAN{,_EN}.md` P1.9 同步。
- **风险标注**：报告对新增双语内容须逐行配平（`**`/`|`/空行/标题）；语义漂移由 ③/⑤/⑦ 人工核验；证据包 MANIFEST + SHA256SUMS 须在每次增删文件后重算（⑧b 定稿）。

## 候选 c：波及面与文档同步清单（含 ADR-071 预登记位）

- **推荐**：按起跑消息 §七 全清单 + 方案书 §九：必改 = 报告对、证据包（MANIFEST + SHA256SUMS 同轮）、台账 P145 段（候选转正 + 状态行 + 完成记录）、`DEV_PLAN{,_EN}.md` P1.9 追加 P145 条目（已由步骤 0 落盘）、`ADR_REGISTER{,_EN}.md` ADR-071（本片立项 + 停点 1 裁定 + ② 升级条款如触发 + ⑦ 预设低于字面之用户裁定登记）、`tools/gates/cjk-newwords.txt` 按需；可能改（停点 1 呈列裁定，预判零改动）= `CONTRACTS{,_EN}.md`（若方案触及结算/计费语义正文）、`schemas/` 与契约 fixtures、`INSTALLATION{,_EN}.md`、`OPERATIONS{,_EN}.md`；显式不动 = 门表 s1-exit、准则 v1.100、`tools/gates/**` 判据本体、超出方案书范围的 `internal/**`、v121 及更早快照（冻结）、P125–P144 报告对与证据包（冻结不追改）、README、ARCHITECTURE / BUSINESS_WORKFLOWS（ARCHITECTURE §4.1 已准确描述 DurableCostLedger，预判零改动；连带波及 ⇒ 停报）、SECURITY（连带信任边界 ⇒ 停报）、DOCUMENTATION_PLAN{,_EN}、S1_SUPPORT_MATRIX / RELEASE_NOTES、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT`（工作集只读复用）、.github（含 copilot-instructions）。
- **ADR-071 预登记位**：停点 1 裁定后登记（本片立项 + 停点 1 裁定 + ② 升级条款如触发 + ⑦ 预设口径），比照 ADR-064/066/067/068/069/070 先例；ADR max 70 → 71。
- **风险标注**：若 ② 复查发现 `CONTRACTS` / `OPERATIONS` / `ARCHITECTURE` 连带 ⇒ 按停止条件①停报转治理片（不得自行扩范围）。

## 候选 d：环境确认

- **推荐**：确认 Windows 本机、不开 Ubuntu VM、不开网络代理、探针 0；`GOOS=linux go vet` 对向覆盖编译面，CI ubuntu 腿（含 Race 腿）补真实测试；⑨ = 三作用域 `TOTAL_FAIL=0` + SELFTEST 849 起 + gofmt/build/vet/linux vet/`go test ./...` + `go vet -tags c6slot ./internal/console ./internal/adapters` + npm contracts（157）+ 双语六形状 + numstat 对称 + G4b `unknown=[]` + 零改动 SHA256 基线核对。
- **风险标注**：Windows 本机无法跑 `-race`（无 gcc），Race 腿由 CI 承担；Windows 目录屏障按契约 `unproven` 口径照录；本片为生产代码接线，CI 双腿证据待 ⑩ 授权推送后观测。

## 候选 e：轮次确认

- **推荐**：确认起跑消息固定的模型与审查链：主控 Flash Max 全程一档（漂移安全阀 = 连续 ≥2 次行为漂移 ⇒ 停报升 V4 Pro）；① `deep-reasoner` + V4 Pro 1+1（已用 1 读，余 1 = 停点整改后复核）；② `prfrail-implementer` + Flash **必派**（实现类有生产代码）；③ `prfrail-tester` + Flash **必派 ≥1**（G7-g；接线/幂等/崩溃一致事实核对）；⑤ `deep-reasoner` + V4 Pro 1+1；⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 必做；**盲审 = §7.7 步骤 0 判定 = 不抽**（三触发词不成立；P135–P143 属必抽类不计分子；P144 第 1 个非必抽、P145 第 2 个非必抽，2 < 4；见下主控补充核对）；⑦ Sol Max 1 终审 + 2 复审（第 2 次复审收窄输入）+ Neon Extra High 交叉 1 同环（预设低于 M 档行 1+4 字面，系用户 2026-12-28 裁定、如实标注、不得作先例；用户可同轮另裁 1+4）；⑧ `prfrail-documenter` + Flash 实派；GLM ×3（`deep-reasoner` + `GLM-5.3-Flash (glm)`）实派；探针 0；K3.1 Pro 不派；全档不得加轮（唯一例外 = ② 整改角色临时升级条款）。
- **② 升级条款（按起跑消息原文口径）**：仅当 ⑦ 复审额度用尽（= 2 次复审已用完）且残余缺陷敞口较大且停点裁定需派 ② 时，② 整改角色可由 Flash 临时升级为 `DeepSeek V4 Pro (deepseek)`——下不为例；须按 ADR-061/063/064/065/066/067/068/069/070 先例登记 ADR-071、回执如实标注、不得作为先例；其余角色与档位不变。
- **风险标注**：⑦ 预设低于 M 档行字面，按 OB-37 元规则须 ADR-071 独立留痕并如实标注；全档不加轮 ⇒ 审查链耗尽额度且残余 Medium+ 时正确动作 = 停下升级（§7.8），不得自行加轮。

## 主控补充核对（磁盘事实，供停点 1 裁定参考）

1. 步骤 0 锚点已实测核对：HEAD = origin/main = `7ce641b`；porcelain 0（起跑前）；准则 v1.100；SELFTEST 849/849；三作用域 `TOTAL_FAIL=0`（index changed=0 / tree changed=0 / ci changed=2 = 步骤 0 实测值）；滚动窗口 v119=327 / v120=341 / v121=362（no-tail）；ADR 70 / OB 167 / DR 24 / 顺延 33；P144 报告对 no-tail = 432 / P143 = 378 / P142 = 509；c6slot 构建证据 3 条（`internal/adapters/agent_runner_replay_store_c6_evidence.go`）；sessbridge 零改动；tmp 顶层（起跑前）`.gitkeep` + `gates-cache/` + `P135-S2-REAL-DISPATCH-PILOT/`；schemas 38 个 `.json`；`testdata/contracts` 递归 17 文件；`tools/gates/**` 101 文件基线清单已落 `00-step0/tools-gates-baseline-sha256.txt`。
2. 基线 SHA256 实读：门表 CN `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc` / EN `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a`；CONTRACTS CN `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` / EN `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`；准则 v1.100 CN `bb13a76266d238f665449613bba8f6751516b56c8cbc16402e7995722429caf8` / EN `61a73a6544db18e26ba2fb7c4823cf63d7a3b3eeea22951f7dc1dea64548e556`。
3. ① 方案书关键事实抽核（主控）：`internal/tickets/durable_cost_ledger.go` 的 `durableLedgerFileName` 派生 `cost-<scopeKind>-<hashhex>.json`，与 `internal/console/cost.go` 的 `defaultCostLedgerName = "cost-ledger.json"` 存在结构性张力（① 已作为选型核心呈列）；`settleTerminalIntent` 现调用 `publisher.CostLedger.Settle`、调用点在 `RecordTerminalIntent` 之后与 `RecordCompletion` / `RecordTerminalClosure` 之前（与磁盘核验一致）；P39/P40 冻结件当前 6 文件（`durable_cost_ledger.go` / `durable_cost_lock_{shared,unix,windows}.go` / `durable_cost_fault.go` / `durable_cost_ledger_test.go`）无生产调用方。
4. 步骤 0 后门禁预检（tree 作用域）：`TOTAL_FAIL=0`（G1-a / G3(a) / G4b `unknown=[]` / G6-4 / G8-a/b/c/d 全 PASS）；证据包 `MANIFEST.md` + `SHA256SUMS.txt` 已按步骤 0 文件生成（⑧b 定稿时按最终字节重算）。
5. 盲审 §7.7 复核：主控判定与步骤 0 一致 = **不抽**。风险标注：附录 C.0 各片「审查」行「盲审不抽」与 §12.4 ⑬（2026-12-27）「P135–P143 均属必抽类」存在表面张力；若用户裁定前者为各片真实口径（P136–P143 为非必抽），按比例窗口分子将 ≥4 ⇒ 抽位触发、判定反转。建议以 §12.4 ⑬ 为唯一权威（本片不追改附录 C.0、仅登记）。
6. ① 回执已落盘：`tmp/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/01-design.json`（OB-161 六字段，`startedAt` = 2026-12-28T05:30:58+08:00，`retryOf` = null）。
7. 起跑消息偏差登记（方案书 §2.4 呈列）：起跑消息引 precheck「cli.go:685-695」与磁盘现状（`cli.go:754-766`）行号不同但事实一致；冻结件测试注释陈旧（`durable_cost_ledger_test.go:19-21` 红测阶段遗留文字）不改动、仅登记。
