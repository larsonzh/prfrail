# P140 GLM 批次 1 —— 枚举与数字核对报告（只读审计）

- 审计角色：P140 切片批量辅助 GLM 批次 1（`GLM-5.3-Flash (glm)`，枚举与数字核对；只读审计，仅写出本文件）
- 审计日期：2026-12-26；对应派单回执：`06-dispatch-receipts/06-glm-batch1.json`（stage `06-glm-batch1`，startedAt `2026-12-26T03:11:41+08:00`）
- 方法与边界：只读核对磁盘文件与主控落盘读数；**未执行任何命令、未重算哈希/行数/git 读数**。凡标注「实测」者为本员以文件读取/检索直接核对磁盘原文；凡标注「引用」者为主控落盘机械读数（`00-step0/`、`04-reviews/06-input-package.md`、`04-reviews/07-r2-remediation.md` §4），本员仅核其跨件一致性，不构成 ⑨ 验收。
- 输入源：证据包现有全部件（32 件）+ `docs/CONTRACTS{,_EN}.md`、`docs/t027/REMAINING_SLICES{,_EN}.md`、`docs/ADR_REGISTER{,_EN}.md`、`docs/DEV_PLAN{,_EN}.md`、`docs/DELIVERY_DIRECTIVE.md`、`docs/t027/CHECKLIST_v118.md`、P139 报告对 `docs/validation/p139-s2-lt-durability-slot-evidence.md`
- 结论速览：**PASS（枚举完整 / 数字一致 / 登记一致）**。发现 2 条：G1-1（Low）、G1-2（Info）；无 Medium+，不阻断。

## 1. 枚举核对（交付清单 vs 证据包实况）

证据包现有 **32 件**（本报告落盘后为 33 件），目录形态与 P139 先例同型：

| 位置 | 件数 | 实况 |
|---|---|---|
| 根件 | 3 | `00-briefing.md` / `input-list.md` / `freedom-list.md` ✅ |
| `00-step0/` | 5 | `gate-baseline-index.txt` / `gate-baseline-tree.txt` / `gate-baseline-ci.txt` / `selftest-baseline.txt`（input-list 第 10 项登记的 4 件）+ `baseline-summary.md`（任务简报与基线摘要自身引用的汇总件）✅ |
| `01-plan/` | 1 | `01-proposal-r1.md` ✅ |
| `02-stop1/` | 2 | `02-stop1-candidates.md` / `02-stop1-ruling.md` ✅ |
| `02-contract/` | 2 | `contract-revision-record.md` / `contracts.diff` ✅ |
| `03-verify/` | 1 | `tester-report.md`（`TEST: DONE`，Low 3）✅ |
| `04-reviews/` | 9 | `05-pre-review-r1.md` / `06-independent-scan-r1.md` / `06-input-package.md` / `06-input-changes.diff` / `07-blind-review.md` / `07-final-review-sol-r1.md` / `07-cross-review-neon.md` / `07-r2-remediation.md` / `07-re-review-sol-r2.md` ✅ |
| `06-dispatch-receipts/` | 9 | `01-design` / `03-verify-r1` / `05-pre-review-r1` / `06-independent-scan-r1` / `06-glm-batch1` / `07-blind-review` / `07-final-review-sol-r1` / `07-re-review-sol-r2` / `07-cross-review-neon`（均 `.json`）✅ |
| `06-glm/` | 0→1 | 本报告 `batch1.md`（P139 先例同型落点） |

**预期缺失（均确认不存在，属后续 ⑧a/⑨/⑧b/⑧c 阶段，非缺陷）**：

| 缺失件 | 所属阶段 | 实测 |
|---|---|---|
| 报告对 `docs/validation/p140-s2-lt-durability-class-granularity-contract{,_EN}.md` | ⑧a | `docs/validation/` 下无 p140 前缀报告件 ✅（与起跑消息「尚未产出报告对」一致） |
| `MANIFEST.md` / `SHA256SUMS.txt` | ⑨ 重建 | 不存在 ✅ |
| `08-docs-a.json` / `08-docs-b.json` 回执 | ⑧a/⑧b | 不存在 ✅ |
| `06-glm-batch2.json` / `06-glm-batch3.json` 回执 | GLM 批次 2/3 | 不存在 ✅（仅 batch1 已派） |
| `05-gates/` 门禁日志目录 | ⑨ | 不存在 ✅ |
| 报告对/台账/DEV_PLAN 完成态（`[x]`）回写 | ⑧b | DEV_PLAN P140 行仍 `[ ]`（预期中间态）✅ |

无预期外的缺失件；无越权目录/文件。② 无回执符合「默认不派」；④ 无回执符合「修订执行由主控承担」；⑨ 由主控执行、无 09 回执（P139 先例同口径）。

## 2. 数字核对

| 项 | 预期 | 实核 | 方式 | 结论 |
|---|---|---|---|---|
| HEAD | `886a206`（= origin/main） | 起跑消息 / `00-step0/baseline-summary.md` / ⑤ / ⑥ 输入包 / ⑦ r2 整改 §4 一致记载 | 引用+跨件一致 | ✅ |
| 准则版本 | v1.99 | `docs/DELIVERY_DIRECTIVE.md:3`「版本：v1.99」 | 实测 | ✅ |
| SELFTEST | 849/849 | `00-step0/selftest-baseline.txt:854`「SELFTEST: PASS 849/849」 | 实测 | ✅ |
| 三作用域基线 | index 0 / tree 0 / ci 2 | `gate-baseline-index.txt` changed=0、`gate-baseline-tree.txt` changed=0、`gate-baseline-ci.txt` changed=2；三者均 TOTAL_FAIL=0 | 实测 | ✅ |
| 滚动窗口 | v116=267 / v117=279 / v118=303（no-tail） | `CHECKLIST_v118.md:11`（v116（267）/ v117（279）复核照录、v118 自身行数 303）与基线摘要 / 台账起跑登记一致 | 实测锚点+引用 | ✅ |
| P139 报告对 no-tail | 623 | 基线摘要 / 台账起跑登记一致；结构自洽（§15 变更清单起于 `:365` + artifacts 围栏 ≈255 行 ⇒ 文件尾 ≈620–623 行相容） | 引用+结构旁证 | ✅ |
| ADR max | 65→66 | 起跑前 `CHECKLIST_v118.md:272`「ADR max = 65」；现 `ADR_REGISTER{,_EN}.md` 末行为 ADR-066，其第四列含「ADR max 65→66 / ADR max 65→66.」 | 实测 | ✅ |
| OB max | 166 | `DELIVERY_DIRECTIVE.md:1318` OB-166 行在册；`CHECKLIST_v118.md:272`「§12.4 最大 OB = 166」 | 实测 | ✅ |
| DR max | 23 | `REMAINING_SLICES.md:3677` DR-23 为 DR 表末位；ci 基线门禁读「registered DR set {1..23}」 | 实测 | ✅ |
| 试点顺延登记位 | 第 33 次 | `CHECKLIST_v118.md:11` / `:37` / `:272`「第 33 次（P139 非试点、无顺延）」 | 实测 | ✅ |
| CONTRACTS 改前 SHA256 | CN `767a9468…` / EN `4086c159…` | `02-contract/contract-revision-record.md` §1 与 ③ 报告所录一致 | 引用 | ✅ |
| CONTRACTS 改后 SHA256 | CN `0ae2baea…` / EN `2e4f6ac2…` | 修订记录 §1（CN `0ae2baea5e58bedc8e88344947d65ef5508b57dd06769a9402156a8e2762b6ea`、EN `2e4f6ac2205f3f510a23470c76895b7bfe61b8d361b3e78be29d6215c8c424ad`）与 ⑦ r2 整改 §4 逐字一致 | 引用 | ✅ |
| 改后 SHA256 时点差说明 | — | ③ 报告所录「改后」`28a31bd4…` / `f1777697…` 为 **⑦ r1 整改前初版**读数；修订记录 §1 已注明初版与定稿关系，非矛盾 | 引用 | ✅ |
| CONTRACTS 改动行号 | CN `:245` / `:310`；EN `:239` / `:298` | CN:245 含「记录类闭集 = 五名…」、CN:310 含「本表适用对象 = …」；EN:239 含 "the closed set of record classes…"、EN:298 含 "this table does not apply to…" | 实测 | ✅ |
| numstat 四对对称 | CONTRACTS 各 +2/-2；ADR 各 +1/-0；DEV_PLAN 各 +1/-0；REMAINING_SLICES 各 +28/-0 | ③ 关键读数 / ⑥ `06-input-package.md` / ⑦ r2 整改 §4 / Neon §3 四处一致；`06-input-changes.diff` 恰 8 个 `diff --git` 段 = 4 对文件 | 引用+实测段数 | ✅ |
| ③ 发现 | Low 3 | F-1 / F-2 / F-3，`TEST: PASS WITH FINDINGS` → `TEST: DONE` | 实测 | ✅ |
| ⑤ 预审 | 通过，Medium+ 0 | `PRE-REVIEW: PASS`；Low 2 + Info 2 | 实测 | ✅ |
| ⑥ 独立扫描 | 1 次 PASS，Low 2 | `INDEPENDENT SCAN: PASS`；Section B 恰 2 Low | 实测 | ✅ |
| 盲审 | 1 次 PASS，0 | `BLIND REVIEW: PASS`；无 Medium+；严重度清单 Critical/High/Medium/Low 均无（Info 1：受控过渡态提示） | 实测 | ✅ |
| ⑦ Sol r1 | FINDINGS（1M+2L） | M-1 + L-1 + L-2，`FINAL REVIEW: FINDINGS` | 实测 | ✅ |
| ⑦ Sol r2 | RE-REVIEW PASS（0） | `RE-REVIEW: PASS`；Sol M-1/L-1/L-2、Neon N-1…N-8、③ F-2 全部闭合；「新增 Critical/High/Medium/Low/Info 均为 0」；N-8 承接 ⑨ | 实测 | ✅ |
| Neon 交叉 | FINDINGS（3M+4L+1I）全部闭合/承接 | N-1/N-2/N-3 Medium、N-4…N-7 Low、N-8 Info；逐条处置见 `07-r2-remediation.md` §二，r2 复核闭合 | 实测 | ✅ |
| 配额使用 | ① 1/2、③ 1、⑤ 1/2、⑥ 1/3、盲审 1、⑦ Sol 2/3、Neon 1 | 回执逐一对应：① 1（`01-design`，V4 Pro）、③ 1（Flash）、⑤ 1（V4 Pro）、⑥ 1（MAI）、盲审 1（Codex）、⑦ Sol 2（r1+r2，M 档 1+2=3 内）、Neon 1（Extra High）；另 GLM 1/3（batch1） | 实测回执 | ✅ |

## 3. 登记一致性

- **台账 P140 段**（`REMAINING_SLICES.md:3624` 起 / `REMAINING_SLICES_EN.md:3611` 起）：全字段、授权四要素、额度口径披露、起跑登记、停点 1 裁定段齐全；状态行 CN/EN 已同步为「停点 1 已裁定（G1 粒度拆分），② 契约修订已执行；②→⑩ 无人值守；停于 ⑩ 报授权不提交 / will stop at ⑩ pending authorization, not committed」——③ F-1 已闭合。残留的「待用户裁定」仅存在于起跑登记历史叙述（候选上报时点的正确历史描写，⑤ 已裁定无需改）。
- **P141 候选登记**（CN `:3650` / EN `:3637`）：launch 侧句「P141 须契约化 launch-intent 允许 spawn 与 launch-identity 未证之间的耦合（identity 发布门独立、恒拒直至各自证据覆盖）」+ terminal 侧对称句「P141 亦须契约化 terminal-intent（C6 覆盖）与 terminal-closure（独立门控、恒拒直至各自证据覆盖）在 AgentRunnerTerminalPublisher（pre-settlement 门、完整链无写重放门、不完整链恢复门，及不得记录无法闭合的结算不变式）上的耦合」双侧在位——Neon N-2 整改落地；登记不启动。
- **ADR-066**（`ADR_REGISTER.md:77` / `ADR_REGISTER_EN.md:78`）：M-1 修正后 **明列 C6 覆盖三名**（`request-completion`、`launch-intent`、`terminal-intent`）+「`launch-identity` 与 `terminal-closure` 独立门控、恒拒直至各自证据覆盖」；含 terminal 对称耦合注记；② 未触发句仅第四列单处「截至本轮未触发 / not triggered as of this round」（N-6 整改落地，第二列重复句已除）；EN 含 `table body unchanged`（L-1/N-5 整改落地）；「ADR max 65→66」在册。
- **DEV_PLAN P140 行**（`DEV_PLAN.md:245` / `DEV_PLAN_EN.md:246`）：`[ ]`（未至 ⑧b，预期）；含 G1（粒度拆分：记录类闭集五名）、附件 C 表头注记扩展适用（不改表体 / table body unchanged）、「停于 ⑩ 报授权 / will stop at ⑩ pending authorization」（L-2 整改落地）。
- **CONTRACTS 整改句磁盘实测全部在位**：N-1（EN `the resolver enumeration and gating keep their current implementation unchanged`，旧译 `parser enumeration … wording verbatim` 零残留）；N-3（CN「以及未来经协议修订新增的其它记录类」/ EN "and any other record class added by future protocol amendment"）；N-4（EN `this table does not apply to`）；③ F-2（EN `are not coupled to L/T slot evidence`，旧译 `never lifted by` 零残留）；R2 兜底句 CN/EN 各 1。
- **`no table copy` 残留检查**：现行 P140 条目（ADR-066、DEV_PLAN P140 行、台账 P140 段）零残留；现存匹配仅位于历史冻结件（`ADR_REGISTER_EN.md:76` = ADR-065 行、`REMAINING_SLICES_EN.md:3543` = P139 段、`p137-s2-lt-durability-contract-amendment_EN.md:26` = P137 报告）与证据包内描述该整改过程本身的支持件（`06-input-changes.diff` 快照、Neon/Sol r1/r2 整改记录）——符合「历史 P137/ADR-064 不改」要求。
- **P139 结论冻结**：P139 报告对不在 8 文件 diff 集内；关键结论句实测在位（H-1-A 仅取证暂不接线、三要件满足、生产 L/T 恒 `unproven`、P135 提升腿维持阻断、`launch-identity`/`terminal-closure` 未覆盖转 P140）；与 CONTRACTS R2 兜底句逐字同源。
- **越界**：`06-input-changes.diff` 仅 8 个已跟踪文档；准则 v1.99 / 门表 s1-exit / schemas+fixtures（157）/ `tools/gates/**` / `internal/**` / B7 两件钉住测试 / P136、P139 冻结件 / sessbridge 零改动（③⑤⑥⑦ 一致结论 + ⑦ r2 复核）。

## 4. 发现与注意事项

| 编号 | 级别 | 内容与证据 | 建议 |
|---|---|---|---|
| G1-1 | Low | **① 方案书落盘件缺文末结稿标记 `DESIGN: DONE`**：`01-plan/01-proposal-r1.md` 磁盘件（一–十一章 + 六/七章草案全文，内容完整）不含该标记行；P139 先例同位置件含之（`evidence/P139-.../01-plan/01-proposal-r1.md:103` `DESIGN: DONE`），且本片 `02-stop1-candidates.md` 头部引用「（`DESIGN: DONE`，2026-12-26）」。系转录落盘时标记行未随正文写入，属登记形态不一致；不影响方案书内容、停点 1 裁定效力与已完成的评审链。 | 由主控裁量：⑧a 前补齐该标记（证据包件非冻结件、补记不改语义）或在报告 §4/§7 如实登记该转录差异。 |
| G1-2 | Info | **机械读数口径与 ⑨ 计数基点**：本员受「不执行命令」约束，未重算 SHA256 / numstat / 行数 / git 读数，以上均「引用主控落盘读数 + 跨件一致」口径（HEAD、四对 numstat、滚动窗口 267/279/303、P139 no-tail 623、CONTRACTS 改前/改后 SHA256）。证据包现 32 件并将继续增长（batch1/2/3、05-gates 日志、报告对相关引用件）；⑥ 预检 `changed=26`、⑦ r2 整改时点 `changed=36` 均为过程读数。 | 维持 ⑦ r2 N-8 承接：⑨ 必须全量重跑三作用域门禁、SELFTEST 849、Go/Linux vet/test、npm contracts（157）与双语六形状，并以 ⑨ 时点实况重建 `MANIFEST.md` / `SHA256SUMS.txt`；⑧b 报告不沿用任何中间时点读数。 |

## 5. 结论

- **枚举核对：PASS**——证据包现有件与交付清单逐项对齐，预期缺失件与起跑消息「尚未产出报告对与 ⑨ 读数」的声明一致，无预期外缺失、无越权件。
- **数字核对：PASS**——任务列出的全部读数（HEAD、准则 v1.99、SELFTEST 849/849、三作用域 0/0/2、滚动窗口、P139 no-tail 623、ADR 65→66、OB 166、DR 23、顺延 33、CONTRACTS 哈希与行锚点、numstat 四对对称、③⑤⑥盲审⑦/Neon 发现计数与闭合状态、配额使用）逐项一致；CONTRACTS 四处整改句磁盘实测在位。
- **登记一致性：PASS**——台账 P140 状态行/停点 1 裁定段/P141 双侧耦合义务、ADR-066（M-1 修正后形态）、DEV_PLAN P140 行均与裁定及整改闭合一致；`no table copy` 于 P140 现行条目零残留（历史件不动）；P139 结论冻结逐字维持。
- **总体判定：PASS**；发现 2 条（G1-1 Low、G1-2 Info），无 Medium+，不阻断。本报告不构成 ⑨ 验收；G1-2 所列 ⑨ 承接项维持。

GLM BATCH 1: DONE
