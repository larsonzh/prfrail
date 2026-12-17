# P127 报告：S2-ASSEMBLY-IDENTITY-WIRING（S2 三缺口实现 · internal 生产代码 · 停于 ⑩ 不提交）

- 切片：`S2-ASSEMBLY-IDENTITY-WIRING`（P127；来源 = P126 报告 §19 下一步建议 + P124 报告 §7 解锁路径缺口三项）· 分级 [SLICE] · 实现类（internal 生产代码 + Windows 平台原语证据；CONTRACTS 零修订）· 规模 M · 中高风险
- 日期：2026-12-17 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `86a4905` · 准则 v1.96（未升版）· SELFTEST 849/849 · 三作用域基线 `TOTAL_FAIL=0`（tree/index changed=0、ci changed=6）
- 角色链：① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 读 · 停点 1 真实停点（用户 2026-12-17 裁定五项全采）· ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 必派（fix8 单任务临时升 `DeepSeek V4 Pro (deepseek)`，ADR-054）· ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 实派（G7-g）· ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 · 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1 · ⑦ 主读 `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 1+3（r5 收窄读额度外、用户 2026-12-17 裁定、F-17、不得作先例）· ⑦ 交叉 `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1（同环）· ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · 探针 0 · 非试点、无顺延（ADR-051 双轨①）
- 环境：Windows 本机、非提升会话、不开 Ubuntu VM、不开网络代理、探针 0、无提升腿
- 边界：CONTRACTS 零 diff；准则正文 v1.96 不变（仅 §12.4 登记块，不升版）；门表零改动；S-G 断言零改写；schemas/fixtures 零改动（157）；生产构造保持 `current`；不宣称 Windows / `RecordRequest` proven；不宣称解锁 S-G1/S-G8；停于 ⑩ 报「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee）

> **全文口径总注**：本报告所有契约条款叙述以 `docs/CONTRACTS{,_EN}.md` 磁盘原文为准，行号仅作定位提示；本稿为 ⑧b 回填（基于 ⑧a 初稿），读数与结论取自证据包 `docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/` 与工作区实读，不冒充已执行；本片不宣称任何门解锁，不宣称 Windows 或 `RecordRequest` 为 `proven`。

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 切片性质 | 实现类（internal 生产代码 + Windows 平台原语证据；CONTRACTS 零修订）；② 必派（internal 属硬边界清单）、③ 必派（G7-g）；门表零改动、S-G 断言零改写、schemas 与 fixtures 零改动（157 不变）、生产构造保持 `current`；探针 0；非试点、无顺延 |
| 停点 1 | 已由用户 2026-12-17 裁定，a–e 五项全采（§2.1）；三子裁定 = a-i 门禁 + 管道（不加 CLI 旗标）、a-ii 单一 run 级令牌租约（借用句柄）、a-iii 身份域摘要体 = `kind` + 槽行（`:1` 域）；登记 ADR-053（决策记录） |
| 三缺口实现 | Gap 1 = 生产选择面边界 C1 的门禁 + 管道（`cli.go` 零改动、零足迹、不静默降级）；Gap 2 = Step 6b 身份感知观测全链接入（三态锚 + `identityWriteProof` omitempty + `:1` 身份观测域 + run 级单一令牌租约）；Gap 3 = Windows 发布耐久证据驱动解析 + 记录类分档（生产零证据 ⇒ 恒 `unproven`，反 C6 外推） |
| 三前置真值 | ① Step 6b 身份感知观测已接入 = 真（Windows 接线后）；② ACL 供给纪律生效且准入经身份观测域证明 = 假（供给 + 准入周期不实现，结构式 false）；③（平台 × 前提）发布耐久 `proven` = 假（零真实证据）⇒ 任何非 `current` 选择在本机恒被拒绝且零落盘 |
| 审查链 | ③ r1 `TEST: PASS WITH FINDINGS`（2 Low 已整改）→ r2 `PASS WITH FINDINGS`（1 Low 观察 + 2 环境 flake 观察）→ r3 `TEST: FINDINGS`（1 Medium：DC 枚举值不存在）→ r4 `PASS WITH FINDINGS`；⑤ r1 `PRE-REVIEW: PASS`（4 Info）→ r2 `PRE-REVIEW: PASS`；⑥ r1 `FINDINGS`（2 Medium + 1 Low）→ r2 `INDEPENDENT SCAN: PASS` → r3 `FINDINGS`（1 Medium，已整改、额度已尽未再复扫）；盲审 `BLIND REVIEW: PASS`；⑦ Sol Max r1–r4 全 `FINDINGS`（1+3 用尽停报）→ r5 收窄读 `RE-REVIEW: FINDINGS`（1 Medium：M2 域控制器边界；用户 2026-12-17 裁定停报交终裁）→ 用户裁定 ② 临时升 V4 Pro 整改 M2 单（ADR-054）→ ③ r4 复核 → Neon 交叉 `CROSS-REVIEW: PASS`（零 High/Medium；2 Low + 1 Info 记录为后续建议）；⑦ 终态 = r5 收窄读结论（额度外、用户裁定、不得作先例、F-17），未取得 ⑦ `PASS` |
| 门禁 | ④ 本地验证：`gofmt -l .` exit=0、`go build ./...` exit=0、`go vet ./...` exit=0、`go test ./...` exit=0；`GOOS=linux` vet 与 build 通过；npm contracts 4/4 且 `fixtureCount` 157；gate selftest `SELFTEST: PASS 849/849`；终态暂存 `tree` 门禁 `TOTAL_FAIL=0`（§13） |
| 计量 | 探针 0；R = 0、D = 0；六字段派单回执件 `06-dispatch-receipts/` 逐次落盘（§15） |
| 收口 | 停于 ⑩ 报「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee）；本片未执行提交或推送；§12 回填槽登记 |

## 2 停点 1 与后续裁定转录

### 2.1 停点 1 五项候选（用户 2026-12-17）

> 性质：用户直接裁定；本节照录 `02-stop1/02-stop1-ruling.md` 要点，不再自判。

| 候选 | 裁定内容（转录） |
|---|---|
| a 三缺口实现方案 | 采纳（含 a-i / a-ii / a-iii 三子裁定，见 §2.2） |
| b 守恒与测试计划 | 采纳（守恒与测试计划照方案书 §7/§8；DR-23 观察口径照 §8.4） |
| c 波及面与文档同步 | 采纳（波及面与文档同步照 §9；fixtures 157 / SELFTEST 849 起 / schemas、门表、准则零改动声明逐项核对） |
| d 环境 | 确认（Windows 本机、无 VM/代理、探针 0、无提升腿，UNCOVERED 引用 P124 不重测） |
| e 试点与模型 | 确认（非试点、无顺延；模型与轮次照起跑消息，只确认不升档） |

### 2.2 停点 1 三子裁定（转录）

| 子项 | 裁定 |
|---|---|
| a-i 选择面形态 | 采纳 A：门禁 + 管道，不加 CLI 旗标；`cli.go` 零改动、生产构造保持 `current`；备选 B 不采用（与 ADR-052 登记冲突 + 恒拒绝旗标误导 UX） |
| a-ii 令牌租约 | 采纳单一 run 级令牌租约（借用句柄语义照方案书 §3.4）；R-1 加严处置：② 深审必核借用句柄生命周期五要素（派生 / 借用透传 / 串行独占 / 关闭时机 / current + 非零句柄拒绝）；③ 必核 A4 四句落实与 `owned=false` 分支的关闭责任边界 |
| a-iii 身份域摘要体 | 采纳 `kind` + 槽行（`:1` 域、kind 前缀）；登记 ADR-053（决策记录，体例同 ADR-052） |

### 2.3 第二轮停报处置裁定（用户 2026-12-17，转录 `02-stop1-ruling-2.md`）

| 项 | 裁定 |
|---|---|
| 受停报事实 | ⑦ 1+3 用尽、r4 余 4 Medium、未暂存未提交未推送，停报合规、执行无责 |
| 处置 1 | ② 按 Sol r4 整改指引逐条整改 4M；每处 hunk + 改前/改后 SHA256 |
| 处置 2 | ③ 补验 4M 整改面 + 新增四类回归测试；④ gofmt/build/vet/test 全绿 + GOOS=linux + npm 157 + SELFTEST 849 起 |
| 处置 3 | ⑥ 复扫 1 次（额度剩余 1，额度内） |
| 处置 4 | Sol r5 收窄读：输入 = 4M 整改 diff + 关联测试 + r4 原文，不重审全片；合规登记（§7.5 表尾升级用户裁决、§1.7.4 五要素、§12.4 同类额度例外块挂账）；重申 §7.5 修订片义务（P119 处置指向，不阻断本片） |
| 处置 5 | Sol r5 报 Medium+ ⇒ 终态停报交用户终裁，不再加任何轮、不执行 Neon；Sol r5 PASS ⇒ Neon 交叉 1 读（额度内）→ GLM ×3 → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ 报授权 |

### 2.4 M2 终裁（用户 2026-12-17，转录 `02-stop1-ruling-3.md`）

| 项 | 裁定 |
|---|---|
| 受停报事实 | M1/M3/M4 已闭环、仅余 M2；未加轮、未执行 Neon，执行合规 |
| 处置 1 | ② 临时升档整改 M2（仅限本单）：载体 = `prfrail-implementer` + `DeepSeek V4 Pro (deepseek)`；范围 = 机器 SID 归属判定替代 `PolicyAccountDomainInformation` + 域账户反例回归测试 + IDE 告警清理；§1.7.4 五要素齐备；登记 ADR-054（体例同 ADR-032，位别偏离、不得作先例、仅本单有效、完成即回退 Flash）；后续新整改轮次不自动继承 |
| 处置 2–3 | ③ 补验 M2 整改面；④ gofmt/build/vet/test 全绿 + GOOS=linux + npm 157 + SELFTEST 849 起 + tree `TOTAL_FAIL=0`；Neon 交叉 1 读（起跑已授权、额度内、本裁定启用） |
| 处置 4–5 | Neon 报 Medium+ ⇒ 终态停报交用户；Neon PASS ⇒ GLM ×3 → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ 报授权；合规登记（§12.4 同类额度例外块挂账、ADR-053 + ADR-054、报告如实记 7 轮整改与 r1–r5 收敛轨迹） |

## 3 变更概要

### 3.1 三缺口实现

| 缺口 | 实现落点 | 要点 |
|---|---|---|
| Gap 1 C1 选择面边界 | `internal/console/agent_runner_identity_selection.go`（新）+ `runtime_agent.go` 调用点 | 三前置逐项评估、固定顺序拼接缺失清单、哨兵 `ErrAgentRunnerIdentitySelectionRefused`；拒绝先于 Step 0、零足迹、不写 spec、不静默降级；`cli.go` 零改动 |
| Gap 2 Step 6b 身份感知观测 | `internal/console/agent_runner_policy.go`、`agent_runner_identity_observation{,_windows,_linux,_other}.go`（新）、`internal/adapters/agent_runner_policy_write_guard_windows.go`、`internal/guard/process*.go` | 锚新增 `identityWriteProof`（omitempty）与三态复验；`:1` 身份观测域 `kind` + 槽行摘要；run 级单一令牌租约（`DeriveManagedIdentityToken` / `CloseManagedIdentityToken` / `ProcessSpec.IdentityToken` 借用句柄，借出不拥有、current + 非零句柄拒绝、`sync.Cond` 排水）；复验新鲜派生同源令牌；`owned=false` 分支不关闭 |
| Gap 3 Windows 发布耐久 | `internal/adapters/agent_runner_replay_store.go`、`_windows.go`、`_unix.go`、`_launches.go`、`_terminals.go`、`agent_runner_terminal_publisher.go` | 纯函数 `PublicationDurabilityFor(platform, premise, recordClass)` + 空生产证据集 ⇒ 恒 `unproven`；记录类闭集三分 + 分档访问器（launch/terminal 在 Windows 恒 `unproven`，反 C6 外推）；`RecordRequest` 维持既有拒绝语义 |

### 3.2 A1–A5 / B1–B2 / C1 覆盖矩阵

| 契约项 | 实现 | 测试 | 结论 |
|---|---|---|---|
| A1 `:231` 指针句 | 由 A2 兑现 | 三态用例 | 由 A2 实现，原文不动 |
| A2 三态接入 + 既有锚不迁移 | `identityWriteProof`（omitempty）+ 三态分支 + 复用收敛字节比对 | 三态五面、字节恒等、篡改/缺失拒绝 | 实现 |
| A3 `:235` 身份观测域 `:1` | `VerifyManagedIdentityWriteGuardHandles` + 域参数化（`:2` 路径逐字不动） | `:1` 不等于 `:2` 钉住、REFUSED 保留摘要 | 实现 |
| A4 `:235` 令牌同源同绑定 + 生命周期 | 租约三函数 + 借用句柄 + 复验新鲜派生 | 派生不回落、kind/令牌不一致拒绝、current + 句柄拒绝、关闭失效 | 实现 |
| A5 `:237` ACL 供给与准入判据 | 观测半面实现；供给执行与准入周期不实现（结构式 false） | REFUSED ⇒ 封存失败（永不作准入证据）钉住 | 观测半面实现 / 周期不实现（fail-closed） |
| B1 `:245` 三态执行与升级边界 | 解析器三要件 + 反例优先 + 记录类分档 | 缺要件 / 反例 / 无证据可证伪矩阵 | 机制实现；等级升级不实现 |
| B2 `:243` 升级路径 + 记录类覆盖边界 | 类访问器（launch/terminal 恒 `unproven` on Windows） | 反外推用例 | 机制实现；升级不实现 |
| C1 `:239` 选择面边界 | `agentRunnerValidateIdentitySelection` 门禁 + Step 0 前调用 | 门禁五面用例 + 装配零足迹 | 门禁 + 管道实现；对外启用不实现 |

### 3.3 代码变更读表

| 工件 | 读数 |
|---|---|
| `05-gates/code-revision-hashes.md` | 新增与修改文件逐件改前/改后 SHA256（修改 25 处 + 新文件 13 处） |
| `05-gates/code-hunks.txt` | 终态 hunk 清单（113 hunk，含 13 个新文件） |
| `05-gates/code-changes.diff` | 终态完整代码 diff |
| `05-gates/code-revision-hashes-r1-stale.md` / `code-changes-r1.diff` / `code-hunks-r1.txt` | r1 快照，留存不删 |

### 3.4 文档同步与登记

| 文件 | 改动 | 读数（`git diff --numstat`） |
|---|---|---|
| `docs/t027/REMAINING_SLICES{,_EN}.md` | P127 段状态行与标题翻完成 + 完成记录追加 | `+19/-0` 对称 |
| `docs/DEV_PLAN{,_EN}.md` | P1.9 追加 P127 条目 | `+1/-0` 对称 |
| `docs/ADR_REGISTER{,_EN}.md` | 追加 ADR-053 与 ADR-054 | `+2/-0` 对称 |
| `docs/DELIVERY_DIRECTIVE{,_EN}.md` | §12.4 同类额度例外块 P127 条目 + §7.5 表尾用户裁决登记块（不升版） | `+5/-0` 对称 |
| `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md` | 本报告对（新增；P123 同名报告保留于 `s2-assembly-identity-wiring{,_EN}.md`） | 新增 |
| `docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/` | 证据包（`MANIFEST.md` + `SHA256SUMS.txt` + 载荷 68 件） | 新增 |

### 3.5 文件名与既有报告的冲突处置

- 本片台账 P127 段「文档同步」字段所写报告路径为 `docs/validation/s2-assembly-identity-wiring{,_EN}.md`，该路径已被 P123（同名切片）的报告占有；为不改写既有结论，本片报告对另立为 `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md`（`-2` 后缀沿用 `s2-sg8-revalidation-2` 体例），P123 报告零改动。

## 4 执行流水线

| 步骤 | 执行与产出 |
|---|---|
| 步骤 0 | 锚点实读：HEAD = origin/main = `86a4905`、porcelain 0、准则 v1.96、SELFTEST 849/849、三作用域基线 `TOTAL_FAIL=0`（tree/index changed=0、ci changed=6）；`00-briefing.md` / `input-list.md` / `freedom-list.md` 落盘；台账 P127 段双语新增（`+17/-0` 对称）；R/D 基线 0 |
| ① 方案书 | `01-design/01-design-plan.md`（三缺口设计 + A1–A5/B1–B2/C1 覆盖矩阵 + P126 §7.3 三条 High 与两条建议逐条应对 + 守恒/测试/波及面/风险） |
| 停点 1 | 2026-12-17 用户裁定五项全采与三子裁定（§2.1 / §2.2）；执行裁定 ②→⑩ 无人值守 |
| ② 实现 | 三缺口初版实现 + 9 轮整改（§4.1），10 次派单 |
| ③ 核对 | r1 契约事实核对（2 Low 已整改）→ r2（4M 整改面）→ r3（M2 首轮修复，报 1 Medium + 1 Low）→ r4（DC 门禁修正后复核，通过） |
| ④ 本地验证 | `05-gates/local-validation.txt`：`gofmt -l .` exit=0、`go build ./...` exit=0、`go vet ./...` exit=0、`go test ./...` exit=0；`GOOS=linux` vet 与 build exit=0；npm contracts 4/4 且 `fixtureCount` 157；gate selftest `SELFTEST: PASS 849/849` |
| ⑤ 预审 | r1 `PRE-REVIEW: PASS`（4 Info）→ r2 `PRE-REVIEW: PASS` |
| ⑥ 独立扫描 | r1 `FINDINGS`（2 Medium + 1 Low）→ r2 `INDEPENDENT SCAN: PASS` → r3 `FINDINGS`（1 Medium，已整改、额度已尽） |
| 盲审 | `BLIND REVIEW: PASS`（GPT-5.3-Codex 常规档；⑦ 前、不附清单、另计 +1；2 条 UNCOVERED 注记） |
| ⑦ 主读 | r1–r4 全程 `FINDINGS`，配额 1+3 用尽 ⇒ 停报；用户裁定追加 r5 收窄读（额度外、F-17、不得作先例）余 1 Medium；用户裁定 ② 升 V4 Pro 整改 M2 单并启用 Neon 交叉 1 读 |
| ⑦ 交叉 | Neon Extra High 1（同环，额度内）：`CROSS-REVIEW: PASS`（零 High/Medium；2 Low + 1 Info 记录为后续建议） |
| ② fix8 / fix9 | fix8（② 临升 V4 Pro，仅 M2 单，ADR-054）：机器 SID 归属判定 + 回归测试 + IDE 告警清理；fix9（② 回退 Flash）：DC 角色门禁改 `DsRoleGetPrimaryDomainInformation` + UTF16 有界读 |
| ⑧a | 报告对、证据包（MANIFEST + SHA256SUMS）、台账 P127 段、DEV_PLAN P1.9、ADR-053/054、准则 §12.4 登记（本稿） |
| ⑨ | 由主控在 ⑧a 后执行（未执行） |
| ⑧b | ⑧b 回填（本稿）：GLM ×3 回执入包、报告 §5/§15/§16/§17 回填、MANIFEST 与 SHA256SUMS 刷新 |
| ⑧c | 清理 `tmp/P127-S2-ASSEMBLY-IDENTITY-WIRING/`；不动 `tmp/P124-S2-SG8-REVALIDATION-2/`（未执行） |
| ⑩ | 停于此并报「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee）；未执行提交或推送 |

### 4.1 ② 派单与整改轮次

| 轮次 | 派单件名 | 来源与要点 |
|---|---|---|
| 初版 | `02-implement` | 三缺口实现（Gap 1 门禁 + 管道 / Gap 2 三态锚 + 标识域 + 租约 / Gap 3 解析器 + 记录类分档） |
| fix1 | `02-implement-fix1` | ③ r1 Low F-1/F-2：console 层 REFUSED 封存失败用例、受管复用/收敛用例、租约关闭失效探针；并修 `observeIdentityDomain` 错误未包 `ErrInvalidConfig` |
| fix2 | `02-implement-fix2` | ⑥ r1：借用句柄 kind 闭集；冻结锚规范字节比对；C1 门禁拒绝 current + options |
| fix3 | `02-implement-fix3` | ⑦ r1：借用令牌绑定校验；锚 `IdentityWiring` 声明与三态；terminal / R-C 记录类耐久前置；结构化身份拒绝摘要；C1 门禁 kind 闭集 |
| fix4 | `02-implement-fix4` | ⑦ r2：不透明 `ManagedIdentityLease`；移除错误 Administrators SID 启发式；`ConfirmLegacyIdentityNotWired` 入口；完整链只读；发布拒绝携带 `:1` 摘要 |
| fix5 | `02-implement-fix5` | ⑦ r3：观测侧主体形状对齐；租约共享关闭状态；legacy 确认改为按锚原始字节摘要 allow-list；recovery 结算前校验磁盘 C 绑定；`:2` 拒绝补 `:1` 读取 |
| fix6 | `02-implement-fix6` | ⑦ r4 4M：foundClosure 统一磁盘 C 绑定；本机 SAM 域 SID 限定 + `SidTypeUser`；`TokenUser` 自身 SID deny-only；租约借用保活 |
| fix7 | `02-implement-fix7` | ⑥ r3：借用句柄值贯穿校验与 `CreateProcessAsUserW`（不再复读 `Handle()`）；并发关闭交错测试 |
| fix8 | `02-implement-fix8-m2` | ② 临时升 V4 Pro（ADR-054，仅本单）：机器 SID 归属判定替代 `PolicyAccountDomainInformation`；回归测试；IDE 告警清理 |
| fix9 | `02-implement-fix9-dc-gate` | ③ r3 Medium：DC 角色门禁改 `DsRoleGetPrimaryDomainInformation`；`managedPolicyUTF16ZText` 有界读 |

## 5 异常与兜底

| 来源 | 级别 | 发现与处置 |
|---|---|---|
| ③ r1 | Low | F-1 console 层 REFUSED 封存失败用例缺失、F-2 三条新增分支缺定向用例 → 已由 fix1 整改 |
| ⑤ r1 | Info | 4 Info（门禁不校验 kind 闭集、包级 var 证据集、关闭时机无端到端断言、方案书措辞内嵌）→ 记录，不阻塞 |
| ⑥ r1 | Medium | 借用句柄 kind 校验；锚在加载/复验的规范字节比对；current + options 须在门禁拒绝 → 已由 fix2 整改、r2 复核通过 |
| ⑥ r3 | Medium | 借用后经 `lease.Handle()` 复读，并发关闭可致误拒 → 已由 fix7 整改；额度已尽未再复扫 |
| ⑦ r1 | Medium | 4 Medium + 2 Low（借用令牌绑定、独立接线确认、C 耐久门与结算顺序、证据表过期、拒绝摘要丢失、C1 kind 闭集）→ 已由 fix3 整改 |
| ⑦ r2 | Medium | 2 Medium + 3 Low（同源证明 + 标准用户误拒、确认历史未接入入口、完整链只读、发布拒绝摘要、新文件 hunk）→ 已由 fix4 整改 |
| ⑦ r3 | Medium | 4 Medium + 1 Low（观测侧主体对齐、租约可复制、legacy 入口可达、恢复结算先于 C 绑定、拒绝摘要）→ 已由 fix5 整改 |
| ⑦ r4 | Medium | 4 Medium（foundClosure 磁盘 C 绑定、本机 SAM 域 + `SidTypeUser`、调用者自身 SID deny-only、借用句柄保活）→ 配额用尽停报 → 用户裁定后已由 fix6 整改 |
| ⑦ r5 | Medium | 1 Medium（M2 域控制器归属边界）；M1/M3/M4 已闭环 → 用户裁定 ② 临时升 V4 Pro 整改（fix8）；随后 ③ r3 报 DC 枚举值不存在 → fix9 整改 |
| ③ r2 | Low | 1 Low 观察（`Handle()` 未借用）+ 2 条环境 flake 观察（`internal/gates` 两项；隔离/重跑均绿；不新登记 DR） |
| ③ r3 | Medium | 1 Medium（`NetSetupDomainController=4` 不存在，DC 兼容 `NetSetupDomainName`）+ 1 Low（UTF16 固定 256 切片）→ 已由 fix9 整改；r4 复核全绿 |
| Neon | Low / Info | `CROSS-REVIEW: PASS`（零 High/Medium）；2 Low（`VirtualQuery` 区域边界 + checkptr 单测跨界；零条目 `TokenRestrictedSids` checkptr）+ 1 Info（首个本地用户未限定名）→ 记录为后续建议，不改动 |
| GLM 批量 1 | Low（F-1）/ Info（F-2） | 覆盖矩阵与守恒核对：F-1 Low（台账 P127「文档同步」字段指向 P123 报告路径）→ 主控已修正为 `-2` 报告路径；F-2 Info（B2 锚点行号提示）→ 记录，不改动 |
| GLM 批量 2 | Low / Info | 双语镜像比对：1 Low（EN 拼写 `undispached`）→ 主控已修正；2 Info（措辞 `bounded`、台账编辑引起的 tree 漂移注记）→ 记录，不改动 |
| GLM 批量 3 | Medium（F-2）/ Info（F-3–F-5） | 台账与快照一致性：F-1（EN 拼写单语编辑暂时破坏 G3(a)）→ 暂存后复位、tree 门禁 `TOTAL_FAIL=0`；F-2 Medium（报告 §15/§17 仍称 GLM ×3 未派单）→ 已由 ⑧b 修正；F-3/F-4/F-5 Info → 记录，不改动 |
| IDE 诊断（⑧b 后） | Low | `managedBorrowedIdentityKindSupported` 仅由 `internal/guard/process_windows.go` 调用，darwin 下报 unused → 主控将该 helper 连同文档注释从 `internal/guard/process.go` 移入 `internal/guard/process_windows.go`（无语义变更）；复验 `gofmt -l .`、`go build ./...`、`go vet ./...`（含 `GOOS=darwin` / `GOOS=linux`）、`go test ./internal/guard/ -count=1` 与三作用域门禁全绿 |

- 停报条款（schemas/fixtures 需动即停报）未触发：零改动，`fixtureCount` 157 不变。
- G4b 未扩白名单（whitelist 65）；G6-4 规避。
- 无门禁驱动改写；无主控行为漂移（R = 0）；无临时件滥用（D = 0）。
- 提升 dedicated 双腿 UNCOVERED：引用 P124 §5 口径，不重测、不写 PASS。
- 环境 flake 观察：`internal/gates` 的 `TestGuardExecutorUsesArgvWithoutShell`（第 1 次）与 `TestGuardExecutorCleansDescendantsAfterParentExit`（DR-6，第 2 次）各一次；隔离与重跑均绿；不新登记 DR。
- ⑧a 缺口：证据包 `04-reviews/` 未归档 ⑥ 最终消息原文；§7.6 的 `sixstage` 围栏为重述摘要（非逐字），如实登记。
- GLM ×3 批量辅助在 ⑧a 之后派单（batch1/2/3 `COMPLETE`；回执件 `06-dispatch-receipts/06-glm-batch{1,2,3}.json`）；发现项处置见上表，唯一 Medium（F-2）由 ⑧b 闭环。

## 6 环境与档位

| 项 | 读数 |
|---|---|
| 环境 | Windows 本机、非提升会话、不开 Ubuntu VM、不开网络代理、探针 0、无提升腿 |
| 主控档位 | `DeepSeek V4.1 Flash (deepseek)` Max 全程一档（中高风险片；起跑同轮授权；未中途改档、未升 Pro） |
| 审查额度 | ① 1 读 · ② 10 次派单（9 轮整改）· ③ 4 读（r1–r4）· ⑤ 1+1 · ⑥ ≤3（实得 3 读）· 盲审 1（另计 +1）· ⑦ 主读 1+3（4 读用满）+ r5 收窄读（额度外、用户裁定、F-17）· ⑦ 交叉 1（同环 Neon）· 探针 0 |
| ② 临时升档 | fix8 单任务临时升 `DeepSeek V4 Pro (deepseek)`（仅 M2 单；§1.7.4 五要素；ADR-054；完成即回退 Flash） |
| 试点 / 顺延 | 非试点、无顺延（ADR-051 双轨①） |
| 工具链 | 本机 go1.27.0；`go.mod` 声明 go 1.22 |
| 盲审触发 | 触「身份」观测语义，必抽 1 次（⑦ 前、不附清单、另计 +1、常规档 Codex） |

## 7 审查结论摘要

### 7.1 审查链汇总

| 环节 | 角色 | 载体 / 模型 | 结论 | 备注 |
|---|---|---|---|---|
| ① 方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: FINDINGS | 三缺口设计；方案书见 `01-design/01-design-plan.md` |
| ② 三缺口实现 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)`（fix8 单任务升 V4 Pro） | IMPLEMENT: DONE | 初版 + 9 轮整改（§4.1） |
| ③ 契约事实核对 r1 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | 2 Low + 3 Info，Low 已整改 |
| ③ 契约事实核对 r2 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | 1 Low 观察 + 2 环境 flake 观察 |
| ③ 契约事实核对 r3 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: FINDINGS` | 1 Medium（DC 枚举值不存在）+ 1 Low（UTF16 固定切片） |
| ③ 契约事实核对 r4 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | DC 门禁 Medium 与 UTF16 Low 均闭合；仅观察项 |
| ⑤ 预审 r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS` | 0 High/Medium；4 Info |
| ⑤ 预审 r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS` | ⑥ r1 整改后复核 |
| ⑥ 独立扫描 r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` | 2 Medium + 1 Low |
| ⑥ 独立扫描 r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` | r1 整改后复核 |
| ⑥ 独立扫描 r3 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` | 1 Medium（借用后复读 `Handle()` 竞态）；额度内末读 |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | `BLIND REVIEW: PASS` | 不附清单、⑦ 前、另计 +1；2 条 UNCOVERED 注记 |
| ⑦ 主读 r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `FINAL REVIEW: FINDINGS` | 4 Medium + 2 Low |
| ⑦ 主读 r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `RE-REVIEW: FINDINGS` | 2 Medium + 3 Low |
| ⑦ 主读 r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `RE-REVIEW: FINDINGS` | 4 Medium + 1 Low |
| ⑦ 主读 r4 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `RE-REVIEW: FINDINGS` | 4 Medium；1+3 配额用尽 ⇒ 停报 |
| ⑦ 主读 r5 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `RE-REVIEW: FINDINGS` | 收窄读（额度外、用户裁定、F-17）；1 Medium（M2）；M1/M3/M4 闭环 |
| ⑦ 交叉 Neon | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: PASS` | 零 High/Medium；2 Low + 1 Info 记录为后续建议 |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | `DOCS: DONE`（⑧a 初稿 + ⑧b 回填） | 本报告对 + 证据包 + 台账 + DEV_PLAN + ADR-053/054 + §12.4 登记；⑧b 回填 GLM ×3 归档 |

### 7.2 发现分级与处置

- 分级汇总：Critical 0；全部 Medium+ 已整改闭合（⑥ r1 2 Medium 由 fix2、⑥ r3 1 Medium 由 fix7、⑦ r1 4 Medium 由 fix3、⑦ r2 2 Medium 由 fix4、⑦ r3 4 Medium 由 fix5、⑦ r4 4 Medium 由 fix6、⑦ r5 1 Medium 由 fix8 + fix9、③ r3 1 Medium 由 fix9）。
- Low / Info 记录项：③ r1 2 Low 已整改；③ r2 1 Low 观察 + 2 环境 flake 观察；Neon 2 Low + 1 Info 留作后续建议（不在本片改动）。
- 未取得 ⑦ `PASS`：⑦ 终态 = r5 收窄读结论（`RE-REVIEW: FINDINGS`，额度外、用户 2026-12-17 裁定、不得作先例、F-17）；本报告如实登记。

### 7.3 ⑦ 收敛轨迹（如实）

- r1：4 Medium（借用令牌绑定；独立接线确认；终局结算先于 C 耐久门；证据表过期）+ 2 Low（拒绝摘要丢失；C1 门禁不校验 kind 闭集）。
- r2：2 Medium（同源证明 + 标准用户误拒；确认历史未接入入口缺失）+ 3 Low（完整链只读；发布拒绝摘要；新文件 hunk 缺失）。
- r3：4 Medium（观测侧 Administrators 启发式 + 空 Account；租约值可复制；legacy 入口不可达；恢复结算先于 C 绑定）+ 1 Low。
- r4：4 Medium（foundClosure 分支 C 绑定；本机 SAM 域证明；调用者自身 SID deny-only；借用句柄保活）—— 配额用尽 ⇒ 停报。
- r5（额度外用户特批窄读）：1 Medium（M2 域控制器 `PolicyAccountDomainInformation` 语义）；M1/M3/M4 已闭环。
- ③ r3 对 M2 首轮修复：1 Medium（`NetSetupDomainController=4` 不存在）+ 1 Low（UTF16 固定 256 切片）。
- Neon 交叉：`CROSS-REVIEW: PASS`（零 High/Medium；2 Low + 1 Info 见 §7.4）。

### 7.4 Neon 交叉复核结论（记录为后续建议，本片不修）

- 结论：`CROSS-REVIEW: PASS`（零 High、零 Medium；含 2 项 Low 与 1 项 Info，均不构成安全绕过、协议违背或生产路径故障）。
- Low 1：`managedPolicyUTF16ZText` 的 `VirtualQuery` 边界实为 OS 虚拟内存区而非分配边界，且单测传入 Go 切片在 `checkptr` / Windows `-race` 下致命崩溃；建议后续切片改用 `NetApiBufferSize` 作精确边界校验（或保留 `VirtualQuery` 时校验 `Protect`）。
- Low 2：零条目 `TokenRestrictedSids` 缓冲区在 `checkptr=1` 下触发结构体强转跨界报错（常规构建安全）；建议先读 `uint32` 计数、为 0 时直接返回。
- Info 1：`managedPolicyMachineSIDFromLocalSAM` 使用未限定账号名解析首个本地用户；失败均为 fail-closed，不构成绕过；建议后续加限定名与 `SidTypeUser` 校验。
- 主查结论：M2 域控边界闭环（`DsRoleGetPrimaryDomainInformation` 角色白名单位于 `NetGetJoinInformation` 与 `NetUserEnum` 之前）；M1 / M3 / M4 抽查确认闭环。

### 7.5 环境 flake 观察

- `internal/gates` 的 `TestGuardExecutorUsesArgvWithoutShell`（`local-validation-run1-flake.txt`）与 `TestGuardExecutorCleansDescendantsAfterParentExit`（DR-6，`local-validation-run2-flake.txt`）各失败 1 次；隔离重跑与终次全量 `go test ./...` 均绿。
- 处置：如实登记为环境 flake 观察，不新登记 DR，不阻断本片；终次本地验证（`local-validation.txt`）全包 `ok`、exit=0。

### 7.6 ⑥ 独立扫描结论记录（围栏内为重述摘要，非逐字转录）

> 说明：证据包 `04-reviews/` 未归档 ⑥ 的最终消息原文（仅存 `06-dispatch-receipts/` 回执件与 §7.1 记录）；本围栏按回执与摘要重述，结构照 §11.3 的 `sixstage` 契约，非逐字转录；如实登记为 ⑧a 缺口（§5）。

```sixstage
## Section A 范围

- ⑥ r3 复核 4M 整改面：foundClosure 磁盘 C 绑定、本机 SAM 域 + `SidTypeUser`、调用者自身 SID deny-only、租约借用保活；只读复核，未修改文件。

## Section B 发现

| # | SEVERITY | 描述 |
|---|---|---|
| 1 | Medium | 借用后仍经 `lease.Handle()` 复读：并发关闭可致误拒 |

## Section C 复核与证据

- ④ 本地验证全绿（gofmt / build / vet / test、GOOS=linux、npm contracts 4/4、SELFTEST 849/849）。
- 变更面含 38 处代码路径、113 hunk、13 个新文件；未见禁改路径改动。

## Section D 未覆盖

- UNCOVERED：提升腿、断电 / kill 注入轮、真实 AD 域控制器实机执行不在本读可验证范围。

## Section E 声明

- 若后续改动推翻上述证据，本结论应复评。

INDEPENDENT SCAN: FINDINGS
```

## 8 ⑧a 自查

1. 双语镜像：两文件行数相等、逐行结构全等（`#` 标题位置、`|` 竖线、`**` 加粗、空行、反引号计数一致）；编码 UTF-8 with BOM + LF；`artifacts` 围栏逐行 `<路径>\t<处置>` 同形。
2. 证据只取实际读数：SHA256、numstat、门禁读数、审查结论均取自证据包与磁盘实读；证据包 `SHA256SUMS.txt` 机械复算通过（§13）。
3. G2 规避：全文未出现 G2 四类占位模式；§12 按「停于 ⑩ 报授权」口径书写（不写占位语）。
4. G6-4 规避：未使用「数字 + 行」措辞；计数以「条 / 项 / 处 / 件」表述。
5. 文件路径冲突：报告对使用 `-2` 后缀另立，P123 同名报告零改动（§3.5）。
6. 边界：未改代码文件内容、未改门表、未改 CONTRACTS、未改 P124–P126 报告与证据包、未 commit / 未 push、未触碰 gitee；sessbridge 仓库零改动。
7. 成本表机械审计：有 —— §15 计量表（探针 0、审查额度、派单回执件 `06-dispatch-receipts/` 逐次落盘、六字段）。
8. 「已处置」定位：有（条级索引，非 `file:line` 级）—— §5 异常表与 §7.1 审查链汇总；逐处 diff 与哈希见 `05-gates/code-revision-hashes.md`。
9. 旧口径 grep：本片无旧口径条目；报告与台账中 P123 报告名引用保持指向 P123 报告本体。
10. ⑥ / ⑦ 每轮 Info / Low 落入报告：有 —— §5 与 §7.3 / §7.4 逐条列出。

## 9 覆盖矩阵核对

| 契约项 | 落实 | 证据 |
|---|---|---|
| A1 | 由 A2 兑现，`:231` 原文不动 | `03-verify/tester-report.md` §2；`05-gates/code-hunks.txt` |
| A2 | 三态锚 + `identityWriteProof`（omitempty）+ 既有锚零迁移（字节恒等） | `code-revision-hashes.md`；测试名单见 `05-gates/local-validation.txt` |
| A3 | `:1` 身份观测域常量不动、`kind` + 槽行摘要、`:2` 路径逐字不动 | `code-hunks.txt`；摘要域钉住测试 |
| A4 | 同源同绑定、用完即关、不跨 run 复用、派生失败不回落 | `03-verify/tester-report.md` §5；租约五要素 |
| A5 | 观测半面实现；REFUSED 只作拒绝证据；供给与准入周期不实现（fail-closed） | `03-verify/tester-report.md` §2；`code-hunks.txt` |
| B1 | 解析器三要件 + 反例优先 + `unresolved`/`disproven` 按 `unproven` 执行 | `local-validation.txt` 全包通过 |
| B2 | 记录类闭集 + 分档访问器；`RecordRequest` 拒绝语义逐字不变 | `03-verify/tester-report.md` §3 |
| C1 | 门禁 + 管道；默认与缺省 `current`；不降级 | `03-verify/tester-report.md` §2；门禁五面用例 |

- 矩阵逐项与 `docs/CONTRACTS{,_EN}.md` 三缺口条款一一对应；CONTRACTS 零 diff（§13）。
- 记录类测试字段迁移 19 处（③ 实测；方案书预计 14 处，属数点差异、行为等价）。

## 10 审查输入包摘要

- 包位置：`docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/`（`MANIFEST.md` + `SHA256SUMS.txt` 同轮；载荷 68 件）。
- 快照：`04-reviews/review-snapshot-r1.md`（含 `git status --porcelain -uall`、`git diff --numstat`、HEAD、`tree` 门禁与本地验证摘要）。
- 审查输入：`01-design/01-design-plan.md`、`02-stop1/*`、`03-verify/tester-report.md`、`04-reviews/*`、`05-gates/*`、`06-dispatch-receipts/*`。
- 盲审输入：仅限给定清单内材料（不附前轮发现清单）。
- 过程脚本不归档：`run-local-validation.ps1`、`make-scope-evidence.js`、`make-scope-evidence-v2.js`、`fix-ledger.js` 与 `06-report/` 不入包（见 MANIFEST「未入库文件清单」）。

## 11 可证伪性

- 事实侧推翻条件：若执行点、改动清单、门禁读数或审查结论与磁盘原文、证据包实读矛盾，本报告应重写；若 `git diff --numstat` 与本报告 §3.4 所列不对称，结论应翻转。
- 契约侧推翻条件：若实现需要改 `docs/CONTRACTS{,_EN}.md` 或 `schemas/` 才能成立，本片按停报条款应停报；实际零改动。
- 未闭合面：commit hash 与 CI 双腿 run（授权后回填，§12）；⑦ 未取得 `PASS`；Neon 2 Low + 1 Info 记录为后续建议；③ r3 的 ⑥ 整改未再复扫（⑥ 额度已尽）；不得据现状宣称任何门解锁。

## 12 提交与 CI（§12 回填槽）

- 主提交：`262594f` — `feat: implement the S2 identity wiring and durability evidence path (P127)`；已推送 origin（SSH，未推 gitee）。
- 主提交 CI：run `50054728334`；ubuntu-latest 与 windows-latest 双腿均 `success`，两腿均 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=118`、`TOTAL_FAIL=0`。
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

- 报告对命名口径注记：本片报告对为 `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md`（`-2` 后缀因 P123 已占用无后缀名；P123 报告对零改动）。
- 回填提交：报告对 §12 回填槽 + 台账 P127 完成记录；其自身 CI run 仅观察记录、不再新增提交（§11.2）。

## 13 门禁结果

| 项 | 读数 |
|---|---|
| 本地验证 | ④ 时点（`05-gates/local-validation.txt`）：`gofmt -l .` exit=0、`go build ./...` exit=0、`go vet ./...` exit=0、`go test ./...` exit=0；`GOOS=linux` vet / build exit=0 |
| npm contracts | tests 4 / pass 4 / fail 0；`fixtureCount` 断言 = 157 |
| gate selftest | `SELFTEST: PASS 849/849` |
| 步骤 0 基线 | 三作用域 `TOTAL_FAIL=0`（tree changed=0、index changed=0、ci changed=6） |
| `tree` 门禁（终态暂存） | `TOTAL_FAIL=0`（changed=118）；G3(a) 五对 numstat 对称（报告对 +541/-0）、报告对六形状全等；G4a BOM+LF 118 件 OK（证据树 70 件豁免）；G4b `unknown=[]`（newCjk=601，whitelist 65 未扩）；G7-a/b/e/f/g 全 PASS、G8-a/b/c/d 全 PASS；证据包 `SHA256SUMS.txt` 机械复算 68 件 0 失配（§13 末注） |
| `index` / `ci` 门禁（终态） | `TOTAL_FAIL=0`（`05-gates/gate-final-index.txt`、`05-gates/gate-final-ci.txt`；ci changed=6）；index 同批 G3(a) / G4a / G4b 与 `tree` 一致 |

> 注：本表 `tree` 读数由 ⑧b 在 `git add` 本片工件（含四个新增门禁证据件）后实跑并刷新（changed=118）；`05-gates/gate-final-{tree,index}.txt` 捕获于该四件入包前（changed=114，`TOTAL_FAIL=0`）；`index` / `ci` 终态由 ⑨ 复跑。

## 14 ⑧c 收尾

- 临时件闭集 = `tmp/P127-S2-ASSEMBLY-IDENTITY-WIRING/`；⑧c 仅清该目录；`tmp/P124-S2-SG8-REVALIDATION-2/` 保留；`tmp/.gitkeep` 保留。
- 归档后由 ⑧c 清除临时目录；编辑器缓冲二次落盘风险在 ⑩ 回执前二次回读确认。
- ⑧c 尚未执行（由主控在 ⑧b 后执行）。

## 15 计量

| 项 | 读数 |
|---|---|
| 探针 | 0（实现类；额度未动用） |
| BYOK | 未供给不适用（零外部调用） |
| ① | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 读 |
| ② | `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 10 次派单（初版 + 9 轮整改）；fix8 单任务临时升 `DeepSeek V4 Pro (deepseek)`（ADR-054） |
| ③ | `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 4 读（r1–r4） |
| ⑤ | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1（r1、r2） |
| ⑥ | `independent-reviewer` + `MAI Code 2 Flash (copilot)` 3 读（r1–r3，额度用尽） |
| 盲审 | `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1（另计 +1） |
| ⑦ 主读 | `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 1+3（r1–r4，额度内）+ r5 收窄读（额度外、用户 2026-12-17 直接裁定、F-17、不得作先例） |
| ⑦ 交叉 | `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1（同环，额度内） |
| 批量辅助 | GLM ×3 已于 ⑧a 之后派单（batch1/2/3 `COMPLETE`）；回执件 `06-dispatch-receipts/06-glm-batch{1,2,3}.json`；发现项与闭环见 §5、§17 |
| 派单回执件 | `06-dispatch-receipts/` 32 件派单回执件逐次落盘（OB-161 六字段 `{role, model, stage, startedAt, reason, retryOf}`）；GLM ×3 与 ⑧b 件同轮落盘 |
| R / D | R = 0、D = 0 |
| 环境 | 无 VM、无代理、无提升腿 |
| 试点 / 顺延 | 非试点、无顺延（ADR-051 双轨①） |
| 提交授权 | 停于 ⑩ 报「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee；本片未执行） |

## 16 派单记录（五列）

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 方案书产出（三缺口设计） | ⑩ 回执机械读取后实填 |
| ② 实现（初版） | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | IMPLEMENT: DONE | ⑩ 回执机械读取后实填 |
| ② fix1–fix7 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | IMPLEMENT: DONE（7 轮整改） | ⑩ 回执机械读取后实填 |
| ② fix8（M2 单） | prfrail-implementer | `DeepSeek V4 Pro (deepseek)` | IMPLEMENT: DONE（ADR-054） | ⑩ 回执机械读取后实填 |
| ② fix9（回退 Flash） | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | IMPLEMENT: DONE | ⑩ 回执机械读取后实填 |
| ③ 契约事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | r1 `TEST: PASS WITH FINDINGS` / r2 `PASS WITH FINDINGS` / r3 `TEST: FINDINGS` / r4 `PASS WITH FINDINGS` | ⑩ 回执机械读取后实填 |
| ⑤ 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | r1 `PRE-REVIEW: PASS` / r2 `PRE-REVIEW: PASS` | ⑩ 回执机械读取后实填 |
| ⑥ 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | r1 `INDEPENDENT SCAN: FINDINGS` / r2 `INDEPENDENT SCAN: PASS` / r3 `INDEPENDENT SCAN: FINDINGS` | ⑩ 回执机械读取后实填 |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | `BLIND REVIEW: PASS` | ⑩ 回执机械读取后实填 |
| ⑦ 主读 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | r1 `FINAL REVIEW: FINDINGS` / r2–r4 `RE-REVIEW: FINDINGS` / r5 收窄读 `RE-REVIEW: FINDINGS` | ⑩ 回执机械读取后实填 |
| ⑦ 交叉 | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: PASS` | ⑩ 回执机械读取后实填 |
| GLM 批量 1 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH1: COMPLETE（覆盖矩阵与守恒） | ⑩ 回执机械读取后实填 |
| GLM 批量 2 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH2: COMPLETE（双语镜像比对） | ⑩ 回执机械读取后实填 |
| GLM 批量 3 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH3: COMPLETE（台账与快照一致性） | ⑩ 回执机械读取后实填 |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧a 初稿 | ⑩ 回执机械读取后实填 |
| ⑧ 文档（⑧b 回填） | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧b 回填完成 | ⑩ 回执机械读取后实填 |

> ⑩ 回执机械读取 transcript 并附 stdout 原文；未派项标不适用。本片停于 ⑩ 报授权（2 commit + 2 push，仅 origin SSH，绝不 gitee）。

⑧ 文档角色回执（仅限 ⑧ 角色）：⑧a 初稿与 ⑧b 回填完成；CN/EN 行数与形状自检结果见 §8。

## 17 明确未执行事项

- 未执行 commit / push / gitee（停于 ⑩ 报授权）。
- 未执行 ⑧c 与 ⑨ 终态读数（由主控在 ⑧b 之后执行）；⑧b 回填已执行（本稿）。
- （GLM 批量 ×3 已于 ⑧a 之后实际派单，batch1/2/3 `COMPLETE`；不属未执行项；回执件 `06-dispatch-receipts/06-glm-batch{1,2,3}.json`；F-2 Medium 已由 ⑧b 修正。）
- 未执行提升 dedicated 双腿（UNCOVERED 引用 P124 口径，不重测、不写 PASS）。
- 未开 Ubuntu VM、未开代理、未跑探针、未执行真实候选、未做断电 / kill 注入轮。
- 未改生产代码（除已列代码 diff）、未改 `schemas/`、未改契约 fixtures、未改 `tools/gates/**` 及其白名单、未改门表、未改准则规则语义、未改 S-G 断言、未改 P123–P126 报告与证据包。
- 未把任何未闭合项写作已通过；未闭合面见 §11。

## 18 先例禁用核对

- F-17（⑦ r5 收窄读，额度外）：用户 2026-12-17 直接裁定，仅本片有效、不得作为先例；已登记于 §12.4 同类额度例外块，未写入 §2.2 白名单闭集。
- ADR-054（② 临时升 V4 Pro，仅 M2 单任务）：位别偏离、仅本单有效、不得作为先例、完成即回退 Flash（fix9 起 ② 已回退 Flash）。
- ADR-053（停点 1 三子裁定）：性质为决策记录（非临时授权例外，§1.7.4 五要素不适用）；不自行解锁、不改门表与契约。
- 未修改既有 OB-157–OB-163 原文（本片未新增 OB 号）；ADR max 52→54（双语对齐）。

## 19 下一步建议

- 授权后执行「2 commit + 2 push」（主提交 + §11.2 回填提交），仅 origin SSH；回填 §12 槽与双腿包级 `ok` 读数。
- ⑨ 的执行范围：三作用域门禁读数 + SELFTEST + `go build/vet/test ./...` + npm contracts 157 + 双语六形状。
- 后续实现片建议：A5 的 ACL 供给执行与准入证据周期（C1 前置二结构式 false 的闭合）、受管/提升腿的 dedicated 实机证据（引用 P124 口径）、修复 Neon 记录的 2 Low + 1 Info。
- 不自行解锁 S-G1/S-G8；S-G8 复验另行立项。

## 20 变更清单（artifacts）

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/00-briefing.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/01-design/01-design-plan.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/02-stop1/02-stop1-ruling-2.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/02-stop1/02-stop1-ruling-3.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/03-verify/tester-report.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/07-re-review-sol-r4.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/07-re-review-sol-r5.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/07-sol-r5-input.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/review-snapshot-r1.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/code-changes-r1.diff	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/code-changes.diff	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/code-hunks-r1.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/code-hunks.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/code-revision-hashes-r1-stale.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/code-revision-hashes.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-baseline-ci.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-baseline-index.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-baseline-tree.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-index-pre-review.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-tree-pre-review.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-tree-stop.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/local-validation-run1-flake.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/local-validation-run2-flake.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/local-validation.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/selftest-baseline.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/selftest-final.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/tmp-tree.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix1.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix2.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix3.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix4.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix5.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix6.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix7.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix8-m2.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix9-dc-gate.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/03-verify-r2.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/03-verify-r3.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/03-verify-r4.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/03-verify.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/06-independent-scan-r3.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/07-re-review-sol-r2.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/07-re-review-sol-r3.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/07-re-review-sol-r4.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/07-re-review-sol-r5.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/08a-documenter.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/08b-documenter.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/MANIFEST.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/SHA256SUMS.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/freedom-list.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/input-list.md	repo
docs/validation/s2-assembly-identity-wiring-2.md	repo
docs/validation/s2-assembly-identity-wiring-2_EN.md	repo
internal/adapters/agent_runner_launch_receipt_test.go	repo
internal/adapters/agent_runner_pinned_cli.go	repo
internal/adapters/agent_runner_policy_write_guard_identity_domain_windows_test.go	repo
internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go	repo
internal/adapters/agent_runner_policy_write_guard_local_account_windows_test.go	repo
internal/adapters/agent_runner_policy_write_guard_windows.go	repo
internal/adapters/agent_runner_publication_durability_windows_test.go	repo
internal/adapters/agent_runner_replay_dispatcher_test.go	repo
internal/adapters/agent_runner_replay_root_test.go	repo
internal/adapters/agent_runner_replay_store.go	repo
internal/adapters/agent_runner_replay_store_launches.go	repo
internal/adapters/agent_runner_replay_store_terminals.go	repo
internal/adapters/agent_runner_replay_store_terminals_test.go	repo
internal/adapters/agent_runner_replay_store_test.go	repo
internal/adapters/agent_runner_replay_store_unix.go	repo
internal/adapters/agent_runner_replay_store_windows.go	repo
internal/adapters/agent_runner_terminal_publisher.go	repo
internal/adapters/agent_runner_terminal_publisher_test.go	repo
internal/adapters/p127_identity_token_lease_windows_test.go	repo
internal/console/agent_runner_identity_observation.go	repo
internal/console/agent_runner_identity_observation_linux.go	repo
internal/console/agent_runner_identity_observation_other.go	repo
internal/console/agent_runner_identity_observation_windows.go	repo
internal/console/agent_runner_identity_selection.go	repo
internal/console/agent_runner_identity_selection_test.go	repo
internal/console/agent_runner_policy.go	repo
internal/console/p127_publish_refusal_digest_test.go	repo
internal/console/p127_s2_identity_wiring_test.go	repo
internal/console/p85_f01_domain_tester_test.go	repo
internal/console/p85_r4_m13_chain_tester_test.go	repo
internal/console/p85_t2_frozen_policy_tester_test.go	repo
internal/console/runtime_agent.go	repo
internal/guard/p127_lease_borrow_test.go	repo
internal/guard/p127_managed_token_lease_windows_test.go	repo
internal/guard/process.go	repo
internal/guard/process_linux.go	repo
internal/guard/process_unsupported.go	repo
internal/guard/process_windows.go	repo
```

> 注：工件路径与处置逐行填入；证据包路径由 ⑧a 同轮建立并登记（`MANIFEST.md`、`SHA256SUMS.txt`）；⑨ 复算。
