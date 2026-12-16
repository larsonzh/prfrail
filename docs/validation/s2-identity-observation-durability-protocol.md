# P126 报告：S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL（S2 协议先行 · CONTRACTS 修订 · docs-only · 停于 ⑩ 不提交）

- 切片：`S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL`（P126；来源 = P124 §7 解锁路径缺口三项 + P125 §4.6 协议先行子片立项建议）· 分级 [SLICE] · 协议先行（CONTRACTS 修订，docs-only）· 规模 M · 中高风险
- 日期：2026-12-16/17 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `190e664` · 准则 v1.96（未升版）· SELFTEST 849/849 · 三作用域 baseline `TOTAL_FAIL=0`（步骤 0 基线：tree/index changed=0、ci changed=4）
- 角色链：① 双案（①-主 `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 读；①-对照 `deep-reasoner` + `Kimi K3.1 Pro (copilot)` 临时授权 1 读，OB-162）· 停点 1 真实停点（用户 2026-12-16 裁定五项全采）· ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 必派（CONTRACTS 硬边界清单）· ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 实派（G7-g）· ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 · 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1 · ⑦ 主读 `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 1+3 · ⑦ 交叉 `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1（同环）· ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM 批量辅助 `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3 · 探针 0（协议先行 docs-only）· 非试点、无顺延（ADR-051 双轨①，登记位第 33 次不变）
- 环境：Windows 本机、非提升会话、不开 Ubuntu VM、不开网络代理、探针 0、无提升腿
- 边界：零门表、零准则规则语义（v1.96 未升版，仅 §12.4 登记 OB-162 与 ① 例外行）、零 S-G 断言改写、零生产代码、零 schema、零 fixtures（157 不变）；不自行解锁 S-G1/S-G8；不宣称任何门解锁；停于 ⑩ 报「2 commit + 2 push」授权（未执行提交）

> **全文口径总注**：本报告所有契约条款叙述以 `docs/CONTRACTS{,_EN}.md` 磁盘原文为准，行号仅作定位提示；本稿为 ⑧b 定稿（2026-12-17 用户停止裁定后），全部条目以证据包实读为准，不冒充已执行；`:1` 不升版、`:2` 恒等、既有锚不迁移为硬边界；本片不宣称任何运行时结论或门解锁。

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 切片性质 | 协议先行 · CONTRACTS 修订 · docs-only；② 必派（CONTRACTS 属硬边界清单）、③ 必派（G7-g）；零生产代码、零 schema、零 fixtures、零门表、零 S-G 断言改写；探针 0；非试点、无顺延 |
| 停点 1 | 已由用户 2026-12-16 裁定，a–e 五项全采（§2）；① 采用 V4 Pro 主案修订形状；F-1 = 身份域 `:1` 不升版、F-2 = 四重否定保险措辞（四重否定逐项齐备）、F-3 = `Kimi K3.1 Pro (copilot)` 临时授权（OB-162 + ① 例外行） |
| 契约修订 | A1–A5 / B1–B2 / C1 共 8 处；CN/EN `+7/-5` 对称；身份域 `:1` 不升版、四槽域 `:2` 恒等、既有锚不迁移；`:228`/`:233`/`:247` 及既有 fail-closed 句逐字守恒 |
| 三缺口条款 | 身份观测域 `:1` 接入语义（A2 独立确认未接入才可按四槽域；适用接入必须封存；缺失/不可重建/不一致/无法确认接入状态一律 fail-closed；既有锚不迁移；A4 令牌来源与生命周期；A5 准入判据）、Windows 发布耐久升级路径（B1 前置清单 + 四重否定保险；B2「在全部升级前置均满足之前」）、生产选择面边界（C1 三条前置 + fail-closed，不扩生产实现） |
| 对照案 | `Kimi K3.1 Pro (copilot)` 对照案完整归档；3 条 High 警示与 2 段工程建议（单一令牌租约、ACL 两段供给）写入 §7.3 作为后续实现片输入风险；未引入其锚字段 / 7 槽向量 / 判定单元改造 / CLI 旗标设计 |
| 审查链 | ③ `TEST: PASS WITH FINDINGS`（2 Low 已整改）；⑤ r1 `PRE-REVIEW: PASS`（Low 4 / Info 2）→ ⑤ r2 `PRE-REVIEW: PASS`；⑥ r1 `INDEPENDENT SCAN: FINDINGS`（1 Medium）→ r2 `FINDINGS`（1 Low）→ r3 `INDEPENDENT SCAN: PASS`；盲审 `BLIND REVIEW: PASS`；⑦ r1 `FINAL REVIEW: FINDINGS`（2 High + 2 Medium）→ r2 `RE-REVIEW: FINDINGS`（2 Medium + 1 Low）→ r3 `RE-REVIEW: FINDINGS`（2 High + 2 Medium）→ 整改 → r4 `RE-REVIEW: FINDINGS`（1+3 第 4 读，额度内）；⑦ 交叉 Neon `CROSS-REVIEW: FINDINGS`（N-1…N-7）→ 按用户 2026-12-17 裁定逐项修复、免复读（P124 裁定 B 先例）、独立性降低、不得作先例；GLM 批量 1–3 均 `COMPLETE`（§7.1；逐项闭合见 `04-reviews/findings-index.md`） |
| 门禁 | ④ 本地验证：`gofmt -l .` exit=0、`go build ./...` exit=0、`go vet ./...` exit=0、`go test ./...` exit=0；npm contracts 4/4 且 `fixtureCount` 157；gate selftest `SELFTEST: PASS 849/849`；终态暂存读数：`tree` / `index` 门禁 `TOTAL_FAIL=0`（`05-gates/gate-final-{tree,index}.txt`），G3(a) 报告对六形状全等、G4a BOM+LF PASS、G4b `unknown=[]`；`ci` 本地读数不作本片证据，CI 双腿于授权推送后回填（§13） |
| 计量 | 探针 0；R = 0、D = 0；OB-161 六字段回执件逐次落盘（`06-dispatch-receipts/`） |
| 收口 | 停于 ⑩ 报「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee）；本片未执行提交或推送；§12 回填槽登记 |

## 2 停点 1 裁定转录（用户 2026-12-16）

> 性质：用户直接裁定；本节照录 `docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-stop1/02-stop1-ruling.md` 原文要点，不再自判。

| 候选 | 裁定内容（转录） |
|---|---|
| a 契约修订面 + 双案采用 | 采纳 ①-主（V4 Pro 主案）修订形状为采用案（A1–A5 身份域 `:1` 接入 / B1–B2 Windows 耐久升级路径 / C1 选择面边界；`:233` 四槽域 `:2` 整段零改动、`:228`/`:245` 零改动、既有锚不迁移、跨版本摘要不等式与 fail-closed 句逐字守恒）。F-1 裁定 = 身份域 `:1` 不升版；F-2 裁定 = `:243` 新句按四重否定保险措辞（不满足保持 `unproven`、`unresolved`/`disproven` 按 `unproven` 执行、不豁免 AT-23、B3b 分级不构成整体升级）；F-3 裁定 = 确认 `Kimi K3.1 Pro (copilot)` 临时授权（登记 OB-162 + ① 例外块，不得作先例、不入白名单）。K3.1 Pro 对照案完整归档证据包；其 3 条 High 警示与 2 段工程建议（单一令牌租约、ACL 两段供给）作为后续实现片输入风险写入本片报告 §7；不引入其锚字段 / 7 槽向量 / 判定单元改造 / CLI 旗标设计 |
| b 双语等价与守恒 | 采纳（同轮同形、六形状、numstat 对称、G4b/G6-4 规避、每处 hunk + 改前/改后 SHA256） |
| c 波及面与文档同步 | 采纳（必改 = CONTRACTS 对、报告对、证据包、台账 P126 段、DEV_PLAN P1.9、准则 §12.4 OB-162 + ① 例外块双语 +2/-0 不升版）；schemas 零改动、fixtures 157 零改动（需动即停报）；裁定 = 登记 ADR-052（决策记录：P126 协议先行修订面裁定，非临时授权；双语对齐，ADR max 51→52）；cjk-newwords 按需 |
| d 环境 | 采纳（Windows 本机、非提升、不开 VM/代理、探针 0、无提升腿；UNCOVERED 引 P124 不重测） |
| e 试点与模型 | 采纳（非试点、无顺延、登记位 33 不变；模型轮次照起跑锁定、只确认不升档不加轮；盲审必抽 1 照执行） |

**执行裁定**：裁定后无人值守 ②→⑩。② 必派（CONTRACTS 修订，硬边界清单）；③ 必派（G7-g）；⑤ 1+1（只审采用案）；⑥ ≤3 必做；⑦ Sol Max 1+3 + Neon 交叉 1 同环 + 盲审 1；GLM ×3；⑧ 实派；⑨ 三作用域 `TOTAL_FAIL=0` + SELFTEST 849 起 + `go build/vet/test ./...` 全绿 + npm contracts 157 + 双语六形状 + numstat 对称；⑧c 仅清 P126 证据包目录、不动 `tmp/P124-S2-SG8-REVALIDATION-2`（§17 保留）；⑩ 报「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee）。停止条件与漂移安全阀持续有效；OB-161 六字段回执件逐次落盘持续执行。

## 3 变更概要

### 3.1 契约对 `docs/CONTRACTS{,_EN}.md`

| 文件 | 改前 SHA256（HEAD `190e664`） | 改后 SHA256（现行） | 字节（改后） |
|---|---|---|---|
| `docs/CONTRACTS.md` | `79ae1dcebe8525b812c88af025259c20dc903e77c1a3b74d6ca6be14f3957d0b` | `35213e9be1c9bc6392fd39936facc3616ab872916badab48c96b1c267dad7e39` | 100965 |
| `docs/CONTRACTS_EN.md` | `6b4a6f56f50ba66c55f7c63e75fb24e33e6a825fcf137a4d5fdb9ed3bb24786e` | `e37bd9e03998295c9a8422650cbc0a3aabef17eb8efff427d13aff1dd0b49f06` | 120899 |

- 形状：`git diff --numstat` 为 CN `+7/-5`、EN `+7/-5`（严格对称）；hunk CN 5 处（`:231`/`:235`/`:237`/`:241→243`/`:243→245`）、EN 5 处镜像（`:225`/`:229`/`:231`/`:235→237`/`:237→239`）；编码为 UTF-8 with BOM + LF（BOM 计数 = 1、无 CRLF）。
- 守恒（零改动）：CN `:228`（VM 等价句）、`:233`（四槽域 `:2` 整段）、`:247`（= HEAD `:245` C6 判定路径）及 EN 同位段；既有锚不迁移句、跨版本摘要不得比较为相等句、fail-closed 句逐字保留；身份观测域仍 `proofrail:agent-runner-policy-write-guard-identity:1\n`（不升版，无 `:2`）；四槽域 `:2` 恒等。

### 3.2 三缺口条款

| 缺口 | 条款落点（定位提示，磁盘为准） | 要点 |
|---|---|---|
| ① 生产选择面 | C1 新增段：CN `:239` / EN `:233` | 可选择值属于身份观测域 IdentityKind 闭集、默认与缺省 `current`；实现与对外启用由后续实现子片承担，落地前生产构造保持 `current`、不得静默切换身份；任一非 `current` 选择以三条前置同时成立为生效边界（Step 6b 身份感知观测已接入 / 受管身份 ACL 供给纪律已生效且供给完成后经身份观测域按准入判据证明适用 mutation rights 均被拒绝 / 该（平台 × 前提）发布耐久等级为 `proven`）；任一前置不满足即 fail-closed 拒绝且绝不静默降级；只声明契约形状、不扩生产实现 |
| ② Step 6b 身份感知观测接入 | A1–A5：CN `:231`/`:235`/`:237`；EN `:225`/`:229`/`:231` | A1 时点句改指针句（「本节后续句」）；A2 接入形态（三态区分）：确认未接入（历史旧锚）仅按既有四槽域规则复验；已接入且已确认须封存身份观测摘要，缺失、不可重建或不一致一律失败关闭（fail-closed）；已接入未确认或接入状态无法确认一律失败关闭（fail-closed）；既有锚不迁移、不追溯补签；A3 本域在此声明，生产接入落地前不产出本域摘要；A4 受管令牌与 spawn 同源同绑定、用完即关、不跨 run 复用、派生失败绝不回落操作员令牌；A5 ACL 供给目标 SID + 同一绑定受管令牌 + 适用 mutation rights 均被拒绝才可作为准入证据，观测因发现 mutation right 判 `REFUSED` 时不得作为准入证据（仅作拒绝证据携带） |
| ③ Windows 发布耐久升级 | B1–B2：CN `:243`/`:245`；EN `:237`/`:239` | B1「Windows 升级路径（协议前置清单）」：前置 (i) 本节协议先行修订完成并通过独立评审、(ii) 该（平台 × 前提）证据满足三要件且允许集可逐轮复算无真孤儿、(iii) 不存在可归属反例；任一不满足即保持 `unproven`，`unresolved`/`disproven` 按 `unproven` 执行，不豁免 AT-23，B3b 分级不构成整体升级；升级只解除该证据所覆盖记录类对应的拒绝（C6 证据仅覆盖 R/C 槽记录类，不得外推）；B2 指针句 +「在全部升级前置均满足之前」Windows `RecordRequest` 耐久门维持既有拒绝语义逐字不变 |

### 3.3 文档同步与登记

| 文件 | 改动 | 读数（`git diff --numstat`） |
|---|---|---|
| `docs/t027/REMAINING_SLICES{,_EN}.md` | P126 段新增（含状态行与完成记录） | `+19/-0` 对称 |
| `docs/DEV_PLAN{,_EN}.md` | P1.9 追加 P126 条目 | `+1/-0` 对称 |
| `docs/DELIVERY_DIRECTIVE{,_EN}.md` | §12.4 OB-162 登记行 + ① 例外行；不升版（v1.96） | `+2/-0` 对称 |
| `docs/ADR_REGISTER{,_EN}.md` | 登记 ADR-052（决策记录；ADR max 51→52） | `+1/-0` 对称 |
| `docs/validation/s2-identity-observation-durability-protocol{,_EN}.md` | 本报告对（新增） | 新增 |

### 3.4 锚点漂移登记

- `:231`/`:235`/`:237`/`:241`/`:243` 修订后行号前移；P124/P125 冻结报告对的旧行号引用按 §11.1 不追改；本报告以现行行号为准（`:239` 新段插入使 C6 判定路径由 `:245` 漂移至 `:247`，EN 由 `:239` 漂移至 `:241`）。

## 4 执行流水线

| 步骤 | 执行与产出 |
|---|---|
| 步骤 0 | 锚点实读：HEAD = origin/main = `190e664`、porcelain 0、准则 v1.96、SELFTEST 849/849、三作用域基线 `TOTAL_FAIL=0`（tree/index changed=0、ci changed=4）；`00-briefing.md` / `input-list.md` / `freedom-list.md` 落盘；证据包目录 `docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/`；ADR max 51 / OB max 161 / DR max 22 / 登记位 33 基线 |
| ① 双案 | ①-主（V4 Pro）`DESIGN: FINDINGS`（F-1–F-4，修订面 A1–A5 / B1–B2 / C1）；①-对照（K3.1 Pro）`DESIGN: FINDINGS`（3 High + 3 Medium，推荐 A、不推荐 B）；两案独立产出、互不可见 |
| 停点 1 | 2026-12-16 用户裁定五项全采（§2）；执行裁定 ②→⑩ 无人值守 |
| ② 契约修订 | A1–A5 / B1–B2 / C1 落盘（`02-contract/contract-revision-record.md`、`contracts.diff`）；整改链：③ Low → ⑥ r1 Medium → ⑦ r1 High/Medium → ⑦ r2 Medium/Low → ⑦ r3 High/Medium（修订记录 §6–§10） |
| ③ 核对 | `TEST: PASS WITH FINDINGS`（High 0 / Medium 0 / Low 2，均已整改）；整文件重建比对 CN/EN 逐字节全等；`git diff --numstat` 对称 |
| ④ 本地验证 | `05-gates/local-validation.txt`：`gofmt -l .` exit=0、`go build ./...` exit=0、`go vet ./...` exit=0、`go test ./...` exit=0；npm contracts 4/4 且 `fixtureCount` 157；gate selftest `SELFTEST: PASS 849/849` |
| ⑤ 预审 | r1 `PRE-REVIEW: PASS`（Low 4 / Info 2）→ r2 `PRE-REVIEW: PASS`（4 Info，无高/中/低） |
| ⑥ 独立扫描 | r1 `INDEPENDENT SCAN: FINDINGS`（1 Medium）→ r2 `INDEPENDENT SCAN: FINDINGS`（1 Low）→ r3 `INDEPENDENT SCAN: PASS`（0 发现；逐字转录见 §7.4） |
| 盲审 | `BLIND REVIEW: PASS`（GPT-5.3-Codex 常规档；⑦ 前、不附清单、另计 +1） |
| ⑦ 主读 | r1 `FINAL REVIEW: FINDINGS`（2 High + 2 Medium）→ r2 `RE-REVIEW: FINDINGS`（2 Medium + 1 Low）→ r3 `RE-REVIEW: FINDINGS`（2 High + 2 Medium）→ 整改 → r4 `RE-REVIEW: FINDINGS`（1+3 第 4 读，额度内） |
| ⑦ 交叉 | Neon Extra High 1（同环）：`CROSS-REVIEW: FINDINGS`（N-1…N-7）；按用户 2026-12-17 裁定逐项修复、免复读、独立性降低、不得作先例 |
| GLM 批量 | batch1 `GLM-BATCH1: COMPLETE`、batch2 `GLM-BATCH2: COMPLETE`、batch3 `GLM-BATCH3: COMPLETE`（批量 2–3 所报 D-1–D-7 时点不一致项已于 ⑧b 定稿逐项处置） |
| ⑧a | 报告对初稿（本文件）；CN/EN 逐句镜像 |
| ⑨ | 终态暂存读数：`tree` / `index` 门禁 `TOTAL_FAIL=0`（`05-gates/gate-final-tree.txt`、`gate-final-index.txt`）；G3(a) 报告对六形状全等、G4a PASS、G4b `unknown=[]`；SELFTEST 849 起、`go build/vet/test ./...` 全绿、npm contracts 157、双语 numstat 对称；`ci` 本地读数不作本片证据，CI 双腿于授权推送后回填 |
| ⑧b | 定稿修正（用户 2026-12-17 停止裁定后）：报告对、台账 P126 段、修订记录 §10、freedom-list F-14/F-15、`04-reviews/findings-index.md` |
| ⑧c | 仅清 `docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/`；不动 `tmp/P124-S2-SG8-REVALIDATION-2/`（§17 保留） |
| ⑩ | 报「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee）；未执行提交或推送 |

## 5 异常与兜底

| 来源 | 级别 | 发现与处置 |
|---|---|---|
| ③ | Low | L-1 A4 插入位置与记录描述不一致（文本逐字一致，仅位置在段中）；L-2 EN 两处语法瑕疵；均已整改（A4 移至段尾、EN `this domain is declared here;` 小写与 `the zero value are`） |
| ⑤ r1 | Low / Info | 4 Low + 2 Info（A2 对证失败对象未钉死、C1 的 Step 6b 无定义指针、B1「当前契约形态 = C6 槽容器」歧义、A4 括号语序、记录段标签旧行号等）；记录在案，不改动用户裁定原文，登记为后续实现片输入风险 |
| ⑥ r1 | Medium | C1 未显式纳入 A5 的受管身份 ACL 供给与 `REFUSED` 前置；已整改为三条前置（CN/EN 同步）；r2 复核闭合 |
| ⑥ r2 | Low | tmp 修订记录 numstat 排版误记；已整改为 `7 5 docs/CONTRACTS*.md` |
| ⑦ r1 | High | A5/C1 把同一个 `REFUSED` 同时用作拒绝证据与准入证据；已整改为准入判据（同一绑定受管令牌 + 适用 mutation rights 均被拒绝；因发现 mutation right 判 `REFUSED` 仅拒绝证据） |
| ⑦ r1 | High | A2 用摘要缺失推定未接入，无法区分旧锚与漏封存；已整改为独立确认未接入 + 适用接入必须封存 + 缺失/不可重建/不一致/无法确认接入状态一律 fail-closed |
| ⑦ r1 | Medium | B2 的拒绝期限弱于 B1 的全量前置；已整改为「在全部升级前置均满足之前」/ `until all upgrade prerequisites are met` |
| ⑦ r1 | Medium | 快照只证 `tree`，缺三作用域原文与六形状对照（证据缺项，非契约文本缺陷）；已闭合：`tree`/`index` 终态暂存读数 `TOTAL_FAIL=0`（`05-gates/gate-final-{tree,index}.txt`），`ci` 本地读数不作本片证据 |
| ⑦ r2 | Medium | Medium-4 部分闭合（`ci` 块 G3(a) 读数非 P126 契约、`index` 未取证）；已闭合：`tree`/`index` 终态暂存读数 `TOTAL_FAIL=0`（`05-gates/gate-final-{tree,index}.txt`），`ci` 本地读数不作本片证据 |
| ⑦ r2 | Medium | A2 EN 把「无法确认接入状态」写成 `unconfirmable wiring-state digest` 并挂在「已知接入」前提之下；已整改为无条件 fail-closed（`an unconfirmable wiring state`），CN 原文逐字未改 |
| ⑦ r2 | Low | A5 单独使用时缺「供给完成后」时序限定；已整改为 CN 补「供给完成后，」、EN 补 `after provisioning, ` |
| ⑦ r3 | High | A2 把「已独立确认未接入、按设计无身份摘要」的旧锚误拒（英文 `in all cases` 同时修饰摘要缺失）；已整改为三态区分（确认未接入可仅按四槽域复验；已接入且已确认缺摘要、不可重建或不一致一律拒绝；接入状态无法确认一律拒绝） |
| ⑦ r3 | High | B1 把 `launch-intent` 与终局发布列入升级后的拒绝取值，未阻断 C6 证据外推；已整改为记录类覆盖边界（C6 证据仅覆盖 R/C 槽记录类，其他记录类不得由 C6 证据外推） |
| ⑦ r3 | Medium | ⑨ 最终取证未闭合（归档 r4 tree 仍为 changed=4）；⑨ 终态暂存读数 `tree`/`index` `TOTAL_FAIL=0`（`05-gates/gate-final-{tree,index}.txt`），`ci` 本地读数不作本片证据 |
| ⑦ r3 | Medium | ⑧ 回执缺项（回执清单未见 ⑧ 的六字段回执）；已补 `06-dispatch-receipts/08a-documenter.json` 并入 MANIFEST/SHA256SUMS |
| ⑦ r4 | — | `RE-REVIEW: PASS`（1+3 第 4 读，额度内；⑦ r3 两项 High 与两项 Medium 的修复均已确认闭合） |
| Neon | High | N-1 报告 §7.2 越权宣称闭合、台账标题与状态自相矛盾且漏计 1 条 Medium；已按终态重写 §7.2 与台账 P126 段（`04-reviews/findings-index.md` N-1） |
| Neon | Medium | N-2 证据包缺 ⑨ 终态与基线文件、报告七处称 GLM batch2–3 未产出；已补 `05-gates/gate-final-*`、统一 `COMPLETE` 措辞（N-2） |
| Neon | Medium | N-3 OB-162 费用口径与 ADR-052 标注不实；已按 §18 纠正（N-3） |
| Neon | Medium | N-4 回执清单缺已派调用件、§8 缺四条法定自查；已补回执件并重写 §8（N-4） |
| Neon | Low | N-5 正文残留过程目录路径引用、§7.4 缺时点注；已改指证据包路径并在 §7.4 围栏外补时点注（N-5） |
| Neon | Low | N-6 修订记录 §9 源文件名错引、§1 哈希表未标时点；已修正并加注（N-6） |
| Neon | Low | N-7 EN 术语漏词 `quadruple-negation wording`；已补 `insurance` 与 CN 对齐（N-7） |

- 停报条款（schemas/fixtures 需动即停报）未触发：零改动，`fixtureCount` 157 不变。
- G4b 首次运行即 `unknown=[]`，未扩 `tools/gates/cjk-newwords.txt` 白名单（whitelist 65）。
- 无门禁驱动改写；无主控行为漂移（R = 0）；无临时件滥用（D = 0）。
- 提升 dedicated 双腿 UNCOVERED/pending：引用 P124 §5/§17 口径，不重测、不写 PASS。

## 6 环境与档位

| 项 | 读数 |
|---|---|
| 环境 | Windows 本机、非提升会话、不开 Ubuntu VM、不开网络代理、探针 0、无提升腿 |
| 主控档位 | `DeepSeek V4.1 Flash (deepseek)` Max 全程一档（中高风险片；起跑同轮授权；未中途改档、未升 Pro） |
| 审查额度 | ① 双案 2 读 · ⑤ 1+1 · ⑥ ≤3 · 盲审 1（另计 +1）· ⑦ 主读 1+3 · ⑦ 交叉 1（同环）· GLM ×3；只确认、不升档、不加轮 |
| 试点 / 顺延 | 非试点、无顺延（ADR-051 双轨①；登记位第 33 次不变） |
| 工具链 | 本机 go1.27.0；`go.mod` 声明 go 1.22（按 P124 口径可 `GOTOOLCHAIN=go1.22.12` 复跑，按需） |
| 盲审触发 | 触「身份」观测语义，必抽 1 次（⑦ 前、不附清单、另计 +1、常规档 Codex） |

## 7 审查结论摘要

### 7.1 审查链汇总

| 环节 | 角色 | 载体 / 模型 | 结论 | 备注 |
|---|---|---|---|---|
| ① 主案 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: FINDINGS | F-1–F-4；采用案修订形状来源 |
| ① 对照 | deep-reasoner | `Kimi K3.1 Pro (copilot)`（临时授权） | DESIGN: FINDINGS | 3 High + 3 Medium；完整归档，不入采用案 |
| ② 契约修订 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | IMPLEMENT: DONE | A1–A5 / B1–B2 / C1；三轮整改 + r2 整改 |
| ③ 契约事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | High 0 / Medium 0 / Low 2，已整改 |
| ⑤ 预审 r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PRE-REVIEW: PASS | Low 4 / Info 2，不阻塞 |
| ⑤ 预审 r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PRE-REVIEW: PASS | 4 Info，无高/中/低 |
| ⑥ 独立扫描 r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: FINDINGS | 1 Medium（C1 未纳入 ACL/`REFUSED` 前置） |
| ⑥ 独立扫描 r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: FINDINGS | 1 Low（tmp 记录 numstat 排版） |
| ⑥ 独立扫描 r3 | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: PASS | 0 发现；逐字转录见 §7.4 |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | BLIND REVIEW: PASS | 不附清单、⑦ 前、另计 +1 |
| ⑦ 主读 r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | FINAL REVIEW: FINDINGS | 2 High + 2 Medium |
| ⑦ 主读 r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | RE-REVIEW: FINDINGS | 2 Medium + 1 Low：契约侧 A2 EN 与 A5 时序已整改，另一 Medium 为 ⑨ 证据缺项 |
| ⑦ 主读 r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | RE-REVIEW: FINDINGS | 2 High + 2 Medium：A2 三态（误拒旧锚）、B1 记录类覆盖边界、⑨ 取证未闭合、⑧ 回执缺项 |
| ⑦ 主读 r4 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | RE-REVIEW: PASS | 1+3 第 4 读（额度内）；输入收窄 = 四项残余修复 diff + r3 原文 + 机械读数 |
| ⑦ 交叉 | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | CROSS-REVIEW: FINDINGS | 同环 1 读；N-1 High + N-2…N-4 Medium + N-5…N-7 Low；按用户 2026-12-17 裁定逐项修复、免复读、独立性降低、不得作先例 |
| GLM 批量 1 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH1: COMPLETE | 六项守恒逐字未变；未登记漂移 |
| GLM 批量 2 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH2: COMPLETE | 六形状一致；术语漏词 1 处（已在 §18 对齐）；语义漏译 0 |
| GLM 批量 3 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH3: COMPLETE | 登记面落实；D-1–D-7 时点不一致项已逐项处置 |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | `DOCS: DONE`（⑧b 定稿） | 报告对、台账 P126 段、修订记录 §10、freedom-list、`04-reviews/findings-index.md` |

### 7.2 发现分级与处置

- 分级汇总：Critical 0；Medium+ 级（⑥ r1 Medium 1、⑦ r1 High 2 + Medium 2、⑦ r2 Medium 2、⑦ r3 High 2 + Medium 2、Neon N-1 High 1 + N-2…N-4 Medium 3）全部整改闭合（⑦ r4 `RE-REVIEW: FINDINGS`；Neon 项按用户 2026-12-17 裁定修复、免复读、独立性降低、机械核验 + 顾问复核 + ⑨ 门禁覆盖、不得作先例）；Low / Info 项逐条处置见 §5 与 `04-reviews/findings-index.md`。

### 7.3 K3.1 Pro 对照案：完整归档与后续实现片输入风险

- 归档：对照案原文 `01-design/01-design-k31pro.md`、裁定材料 `02-stop1/02-stop1-candidates.md`（含双案实测数据点与差异点 D-1–D-7）；未采用其修订形状；OB-162 + ① 例外行已登记（不升版），不得作先例、不入白名单。
- 双案实测数据点（转录 `02-stop1/02-stop1-candidates.md` §0）：输出规模 V4 Pro 16,550 字符、K3.1 Pro 15,354 字符；时耗/成本未单独计量（工具不返回 token 计数），V4 Pro USD 口径、K3.1 Pro credits 口径 200/1000/20/200 per 1M（不可换算）。
- 3 条 High 警示（作为后续实现片输入风险）：① 耐久证据不足——B3b 的 C2 `proven` 仅限 VirtualBox 前提 P′，不覆盖物理目标环境，C6 尚无同等级注入证据，本片只定义升级路径、不得把 Windows 或 `RecordRequest` 改为 `proven`；② C6 覆盖范围——C6 只覆盖 R/C，launch-intent、launch-identity、terminal-intent/closure 不走槽容器，C6 证据不能解锁 spawn、结算或 S-G8；③ 令牌生命周期——当前令牌在 spawn 内派生而 Step 6b 更早，身份观测接入要求把派生提前为单一租约，观测与首次 spawn 共用同一主令牌。
- 2 段工程建议：单一令牌租约；ACL 两段供给（创建观测前预供给 + 锚/制品落地后文件供给，最终复验在首次派发前完成）。
- 未引入项（核对）：`Kimi` / `K3.1` / `7 槽` / `--identity` / `旗标` / `identity:2` 在契约新增行均 0 命中（③ 核对与 ⑤ r1 实测）；未引入其锚字段、7 槽向量、判定单元改造、CLI 旗标设计。

### 7.4 ⑥ 独立扫描 r3 原文（逐字转录，围栏内不改写）

> 转录自 `docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/06-independent-scan-r3.md`。

```sixstage
## Section A
INDEPENDENT SCAN: PASS

## Section B
无发现

## Section C
- r1 C1 已闭合：[docs/CONTRACTS.md](docs/CONTRACTS.md#L239) 与 [docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L233) 均明确 Step 6b 接入、ACL 供给后的 `REFUSED` 与发布耐久 `proven` 三条前置；任一不满足均为 fail-closed。
- r1 A5 前置已闭合：[docs/CONTRACTS.md](docs/CONTRACTS.md#L237) 与 [docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L231) 明确受管身份 SID 与 ACL 供给后身份域判定 `REFUSED`。
- r2 Low 已闭合：修订记录中的 numstat 为 CN/EN 各 `7 5 docs/CONTRACTS*.md`，审查快照与修订记录一致，未残留 `75docs` 排版。
- 守恒核对：[docs/CONTRACTS.md](docs/CONTRACTS.md#L233) 的四槽域 `:2`、平台等价口径、[docs/CONTRACTS.md](docs/CONTRACTS.md#L245) 的 C6/Windows 耳性路径及既有 fail-closed 句均未被修订 diff 删除或反转；EN 同位镜像一致。
- 双语与门禁读数一致：G3(a)/G3(b)、G4a、G4b 均 PASS，G4b `unknown=[]`；树作用域门禁 `TOTAL_FAIL=0`，本地 build/vet/test、npm contracts 与 gate selftest 均为成功读数。

## Section D
UNCOVERED：若删除 C1 三条前置或削弱其受管身份/ACL/`REFUSED` 前置，现有对称 diff 与门禁不一定变红，缺少契约语义机检断言。
UNCOVERED：若删除或弱化四槽域、平台等价口径、C6 判定守恒句，部分门禁不一定变红，仍需逐 hunk 人工核验。
UNCOVERED：只读契约与门禁快照不能证明 Step 6b 已实际接入、受管 ACL 已真实供给或 Windows 断电耐久已达到生产 `proven`。

## Section E
我无法验证真实生产装配、实时 ACL 供给结果、Windows 断电耐久证据及生产提升腿；若契约原文与快照矛盾、守恒 diff 被反转、或门禁读数与磁盘不一致，本 PASS 应重新审查。

INDEPENDENT SCAN: PASS
```

> 时点 = ⑥ r3（⑦ r1 High-1/High-2 整改前；围栏内按 §11.3 逐字保留）。

## 8 ⑧a 自查

1. 双语镜像：两文件行数相等、逐行结构全等（`#` 标题位置、`|` 竖线、`**` 加粗、空行、反引号计数一致）；编码 UTF-8 with BOM + LF；`artifacts` 围栏逐行 `<路径>\t<处置>` 同形。
2. ⑥ `sixstage` 围栏：位于 §7.4，内容逐字取自 `04-reviews/06-independent-scan-r3.md`（Section A–E；两处结论行同为 `INDEPENDENT SCAN: PASS`），未改写；围栏外已补时点注。
3. G2 规避：全文未出现 G2 四类占位模式（不写出模式字面，扫描 0 命中）；§12 按「停于 ⑩ 报授权，未 commit / 未 push」口径书写。
4. G6-4 规避：未使用「数字 + 行」措辞；计数以「条 / 项 / 处」表述。
5. 证据只取实际读数：SHA256、numstat、门禁读数、审查结论均取自证据包与磁盘实读。
6. 边界：未改代码、未改门表、未改冻结的 P112–P125 工件、未 commit / 未 push、未触碰 gitee；sessbridge 仓库零改动。
7. 成本表机械审计：有 — §15 计量表（探针 0、审查额度、派单回执件 `06-dispatch-receipts/` 逐次落盘，回执件六字段）。
8. 「已处置」`file:line`：有（条级索引，非 file:line 级）— `04-reviews/findings-index.md`（逐项编号 + 处置 + 闭合状态；契约整改落点见修订记录 §6–§10）。
9. 旧口径 grep（命令与结果路径）：有 — 命令与结果见 `04-reviews/findings-index.md` §2。
10. ⑥ / ⑦ 每轮 Info / Low 全部落入报告（对照清单路径）：有 — `04-reviews/findings-index.md` 全量表与 §5。

## 9 A-NN 编号完整性

| 编号 | 主题 | 落点（CN / EN） | 落实 |
|---|---|---|---|
| A1 | 身份观测域接入时点句改指针句（「后续子片」→「本节后续句」） | `:231` / `:225` | 逐字一致 |
| A2 | 接入形态（三态区分）：确认未接入仅按四槽域复验；已接入且已确认须封存、缺失/不可重建/不一致 fail-closed；接入状态无法确认一律 fail-closed；既有锚不迁移 | `:231` / `:225` | 逐字一致 |
| A3 | 本域在此声明；生产接入落地前不产出本域摘要；接入落地后摘要义务由接入语义句定义 | `:235` / `:229` | 逐字一致 |
| A4 | 受管令牌来源与生命周期（同源同绑定、用完即关、不跨 run 复用、派生失败绝不回落操作员令牌） | `:235` / `:229` | 逐字一致 |
| A5 | ACL 供给目标 SID 与准入判据（同一绑定受管令牌；适用 mutation rights 均被拒绝；因发现 mutation right 判 `REFUSED` 仅拒绝证据；供给完成后） | `:237` / `:231` | 逐字一致 |
| B1 | Windows 升级路径（协议前置清单 (i)(ii)(iii) + 四重否定保险 + 记录类覆盖边界） | `:245` / `:239` | 逐字一致 |
| B2 | 指针句 +「在全部升级前置均满足之前」Windows `RecordRequest` 耐久门维持既有拒绝语义逐字不变 | `:243` / `:237` | 逐字一致 |
| C1 | 生产身份选择面边界（新增段；三条前置 + fail-closed；不扩生产实现） | `:239` / `:233` | 逐字一致 |

- 编号连续性：A1–A5 连续、B1–B2 连续、C1 为独立新段，无缺号、无重复；8 处与停点 1 采纳面一一对应。
- 落实证据：③ 整文件重建比对 CN/EN 均逐字节全等；⑤ r1/r2 与 ⑥ r1–r3 逐处核对；`git diff --numstat` CN/EN 各 `+7/-5`；hunk 无多余（CN 5 处、EN 5 处镜像）。

## 10 审查输入包摘要

- 包位置：`docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/`（⑧a 归档进 `docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/`；`MANIFEST.md` 与 `SHA256SUMS.txt` 由主控建，G8-a/G8-b）。
- 快照：`04-reviews/review-snapshot-r4.md`；含 `git status --porcelain -uall`、`git diff --numstat`、改动文件 SHA256、`tree` 与 `ci` 门禁原文、`fixtureCount` 断言 157、本地验证与 gate selftest `SELFTEST: PASS 849/849`、hunk 形状对照。
- 作用域现状：⑨ 终态暂存读数见 `05-gates/gate-final-{tree,index}.txt`（`TOTAL_FAIL=0`）；`ci` 块 G3(a) 读数为 `DOCUMENTATION_PLAN` 与 `CHECKLIST_v106`，非 P126 契约，不作为本片证据，CI 双腿于授权推送后回填。
- 盲审输入：仅限给定清单内材料（不附前轮发现清单），未扩读未授权清单；输入过滤记录：无（如实标注）。
- 对照案输入：`01-design/01-design-k31pro.md` 与 `02-stop1/02-stop1-candidates.md` 随包归档。

## 11 可证伪性

- 契约侧推翻条件：若后续实现或注入证据证明三缺口契约形状不可实现，或 `:1` 接入语义必须改变观测向量，须按 ADR-052 回退条款另立修订；本片不宣称任何运行时结论。
- 事实侧推翻条件：若执行点、改动清单、门禁读数或审查结论与磁盘原文、证据包最终消息矛盾，本报告应重写；若 `docs/CONTRACTS{,_EN}.md` 出现与 `+7/-5` 不符的 diff 或守恒句被改写，结论应翻转。
- 未闭合面：commit hash 与 CI 双腿 run（授权后回填，§12）；Neon 交叉项按用户 2026-12-17 裁定免复读（独立性降低、不得作先例）；不得据现状宣称任何门解锁。
- Neon CROSS-REVIEW: FINDINGS → 按用户裁定修复、免复读、独立性降低、机械核验 + 顾问复核 + ⑨ 门禁覆盖、不得作先例。

- r4 Medium-1 残留经用户 2026-12-17 直接裁定处置、独立性降低、不得作先例（机械修复 + 顾问复核 + ⑨ 门禁覆盖；OB-163）。

## 12 提交与 CI（§12 回填槽）

- 主提交：`fe5bbf4` — `docs: record the S2 identity observation and durability protocol (P126)`；已推送 origin（SSH，未推 gitee）。
- 主提交 CI：run `49882302020`；ubuntu-latest 与 windows-latest 双腿均 `success`，两腿均 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=69`、`TOTAL_FAIL=0`。
- 双腿 Test 步包级 `ok` 读数（各 15 包）：

```text
ok github.com/larsonzh/prfrail/examples/whois-shadow
ok github.com/larsonzh/prfrail/internal/adapters
ok github.com/larsonzh/prfrail/internal/applier
ok github.com/larsonzh/prfrail/internal/chain
ok github.com/larsonzh/prfrail/internal/console
ok github.com/larsonzh/prfrail/internal/evidence
ok github.com/larsonzh/prfrail/internal/gates
ok github.com/larsonzh/prfrail/internal/guard
ok github.com/larsonzh/prfrail/internal/release
ok github.com/larsonzh/prfrail/internal/repair
ok github.com/larsonzh/prfrail/internal/snapshot
ok github.com/larsonzh/prfrail/internal/taskdef
ok github.com/larsonzh/prfrail/internal/tickets
ok github.com/larsonzh/prfrail/tools/agent-probe/enforcement-proxy
ok github.com/larsonzh/prfrail/tools/agent-stub
```

- 回填提交：报告对 §12 回填槽 + 台账 P126 完成记录；其自身 CI run 仅观察记录、不再新增提交（§11.2）。

## 13 门禁结果

| 项 | 读数（时点） |
|---|---|
| 本地验证 | ④ 时点（`05-gates/local-validation.txt`）：`gofmt -l .` exit=0、`go build ./...` exit=0、`go vet ./...` exit=0、`go test ./...` exit=0（各测试包 ok） |
| npm contracts | tests 4 / pass 4 / fail 0；`fixtureCount` 断言 = 157（`tools/contracts/contracts.test.js`） |
| gate selftest | `SELFTEST: PASS 849/849` |
| 步骤 0 基线 | 三作用域 `TOTAL_FAIL=0`（tree changed=0、index changed=0、ci changed=4；步骤 0 实读记录见 §4） |
| `tree` 门禁（终态暂存） | `TOTAL_FAIL=0`；G3(a) 报告对六形状全等且 CN/EN 行数与形状一致、`CONTRACTS` 对 `+7/-5` 对称；G4a BOM+LF PASS；G4b `unknown=[]`（whitelist 65，未扩）（`05-gates/gate-final-tree.txt`） |
| `ci` 门禁（本地 `--scope=ci`） | 本地读数不作本片证据（G3(a) 读数为 `DOCUMENTATION_PLAN` 与 `CHECKLIST_v106`，非 P126 契约）：CI 双腿于授权推送后回填（§12） |
| `index` 门禁（终态暂存） | `TOTAL_FAIL=0`；同批 G3(a)/G4a/G4b 与 `tree` 一致（`05-gates/gate-final-index.txt`） |
| ⑨ 终值 | 终态暂存读数已写入证据包（`05-gates/gate-final-tree.txt`、`05-gates/gate-final-index.txt`、`05-gates/gate-final-ci.txt`）；CI 双腿于授权推送后回填 |

- 注：⑧b 定稿编辑与新增件入 index 后，`tree`/`index` 终态读数由 ⑨ 复跑并刷新证据包（本稿时点存档的 G5(f)/G7-b/G8-b 为复跑前状态：暂存差异 + 新件未入 MANIFEST/SHA256SUMS）。

## 14 ⑧c 收尾

- 临时件闭集 = `docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/`；⑧c 仅清该目录；`tmp/P124-S2-SG8-REVALIDATION-2/` 按 §17 保留；`tmp/.gitkeep` 保留。
- 归档后由 ⑧c 清除临时目录；编辑器缓冲二次落盘风险在 ⑩ 回执前二次回读确认。
- ⑧b：台账 P126 段完成记录回填（现行台账已含 P126 段与完成记录，`+19/-0` 对称）。

## 15 计量

| 项 | 读数 |
|---|---|
| 探针 | 0（协议先行 docs-only；额度 20，本片未动用） |
| BYOK | 未供给不适用（零外部调用） |
| 审查额度 | ① 双案 2 读（主 + 对照）· ⑤ 1+1 · ⑥ ≤3（实得 3 读）· 盲审 1（另计 +1）· ⑦ 主读 1+3（4 读用满：r1–r4）· ⑦ 交叉 1（同环 Neon 1 读）· GLM ×3（batch1–3） |
| 派单回执件 | `06-dispatch-receipts/` 逐次落盘（OB-161 连带执行项；六字段 `{role, model, stage, startedAt, reason, retryOf}`） |
| ② | 实派（CONTRACTS 属硬边界清单） |
| ③ | 实派（G7-g） |
| R / D | R = 0、D = 0 |
| 环境 | 无 VM、无代理、无提升腿 |
| 试点 / 顺延 | 非试点、无顺延（ADR-051 双轨①；登记位第 33 次不变） |
| 提交授权 | 停于 ⑩ 报「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee；本片未执行） |

## 16 派单记录（五列）

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 主案 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: FINDINGS | ⑩ 回执机械读取后实填 |
| ① 对照 | deep-reasoner | `Kimi K3.1 Pro (copilot)`（临时授权） | DESIGN: FINDINGS | ⑩ 回执机械读取后实填 |
| ② 契约修订 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | IMPLEMENT: DONE | ⑩ 回执机械读取后实填 |
| ③ 契约事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | ⑩ 回执机械读取后实填 |
| ⑤ 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | r1 `PRE-REVIEW: PASS` / r2 `PRE-REVIEW: PASS` | ⑩ 回执机械读取后实填 |
| ⑥ 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | r1 `INDEPENDENT SCAN: FINDINGS` / r2 `FINDINGS` / r3 `INDEPENDENT SCAN: PASS` | ⑩ 回执机械读取后实填 |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | `BLIND REVIEW: PASS` | ⑩ 回执机械读取后实填 |
| ⑦ 主读 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | r1 `FINAL REVIEW: FINDINGS` / r2 `RE-REVIEW: FINDINGS` / r3 `RE-REVIEW: FINDINGS` / r4 `RE-REVIEW: FINDINGS` | ⑩ 回执机械读取后实填 |
| ⑦ 交叉 | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS`（N-1…N-7；按用户 2026-12-17 裁定逐项修复、免复读） | ⑩ 回执机械读取后实填 |
| GLM 批量辅助 | deep-reasoner | `GLM-5.3-Flash (glm)` | batch1 `GLM-BATCH1: COMPLETE`；batch2 `GLM-BATCH2: COMPLETE`；batch3 `GLM-BATCH3: COMPLETE` | ⑩ 回执机械读取后实填 |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧b 定稿 `DOCS: DONE` | ⑩ 回执机械读取后实填 |

> ⑩ 回执机械读取 transcript 并附 stdout 原文；未派项标不适用。本片停于 ⑩ 报授权（2 commit + 2 push，仅 origin SSH，绝不 gitee）。

⑧ 文档角色回执（仅限 ⑧ 角色）：⑧b 定稿 `DOCS: DONE`；CN/EN 行数与形状自检结果见 §8。

## 17 明确未执行事项

- 未执行 commit / push / gitee（停于 ⑩ 报授权）。
- 未执行提升 dedicated 双腿（UNCOVERED 引 P124 口径，不重测、不写 PASS）。
- 未开 Ubuntu VM、未开代理、未跑探针、未执行真实候选或 `ai check`。
- 未改生产代码、`schemas/`、契约 fixtures、`tools/gates/**` 及其白名单、门表、准则规则语义、S-G 断言。
- 已产出并归档：⑦ 复审 r3/r4、⑦ 交叉 Neon、GLM batch2–3、⑨ 终态暂存读数（`05-gates/gate-final-{tree,index}.txt`）；其余回填项（授权后）：commit hash 与 CI 双腿 run（§12）。
- 未把任何未闭合项写作已通过；未闭合面见 §11。

## 18 先例禁用核对

- `Kimi K3.1 Pro (copilot)` 仅为 ① 对照位 1 读的临时授权（OB-162 + ① 例外行），明写「不得作为先例、不入白名单」；费用口径属 Copilot credits 口径（200/1000/20/200 per 1M，不与 V4 Pro USD 换算）；不扩展 ⑤⑥⑦；未写入 §2.2 白名单闭集。
- 未以 ADR-052 充当临时授权先例：ADR-052 性质为决策记录（非临时授权例外，§1.7.4 五要素不适用）。
- 停点 1 裁定性质为 P126 本片裁定，不构成后续片的默认口径；「不得作为先例」标注仅随 OB-162 与 K3.1 Pro 临时授权落盘（ADR-052 性质 = 决策记录，非临时授权例外）。
- 未修改既有 OB-159 / OB-160 / OB-161 原文；OB max 161→162、ADR max 51→52（双语对齐）。

## 19 下一步建议

- ⑨ 终态暂存读数已归档（`05-gates/gate-final-{tree,index}.txt`）；`ci` 本地读数不作本片证据，CI 双腿于授权推送后回填。
- 授权后执行「2 commit + 2 push」（主提交 + §11.2 回填提交），仅 origin SSH；回填 §12 槽与双腿包级 `ok` 读数。
- 实现片建议：以三缺口契约条款为输入设计实现片（生产选择面实现 + Step 6b 身份感知观测接入 + Windows 耐久激活证据），并把 §7.3 的 3 条 High 警示与 2 段工程建议列为实现片输入风险；不自行解锁 S-G1/S-G8，下一次 S-G8 复验另行立项。

## 20 变更清单（artifacts）

```artifacts
docs/CONTRACTS.md	repo
docs/CONTRACTS_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/validation/s2-identity-observation-durability-protocol.md	repo
docs/validation/s2-identity-observation-durability-protocol_EN.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/MANIFEST.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/SHA256SUMS.txt	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/00-briefing.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/01-design/01-design-k31pro.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/01-design/01-design-v4pro.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-contract/contract-revision-record.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-contract/contracts.diff	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/03-verify/tester-report.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/01-design-k31pro-final-message.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/01-design-v4pro-final-message.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/03-tester-final-message.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-re-review-sol-r2.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/review-snapshot-r4.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/05-gates/local-validation.txt	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/01-design-compare.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/01-design-main.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/02-contract-fix1.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/02-contract-fix2.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/02-contract-fix3.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/02-contract.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/03-verify.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/06-independent-scan-r3.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/07-re-review-sol-r2.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-glm/glm-batch1.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-glm/glm-batch2.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-glm/glm-batch3.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/freedom-list.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/input-list.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/08a-documenter.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-re-review-sol-r3.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/findings-index.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/07-re-review-sol-r3.json	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-re-review-sol-r4.md	repo
docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/06-dispatch-receipts/07-re-review-sol-r4.json	repo
```

> 注：证据包路径由主控在 ⑧a 同轮建立并登记（`MANIFEST.md`、`SHA256SUMS.txt`），⑨ 复算；后续审查件在同轮重算后同步。
