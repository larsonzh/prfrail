# P139 停点 1 五项候选（主控回执：推荐 + 风险标注；待用户真实裁定）

> 依据：起跑消息〇「停点 1 五项候选（回执给推荐 + 风险标注，不得自行决定）」；① 证据方案书 `01-plan/01-proposal-r1.md`（`deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 读；最终消息逐字副本见 `04-reviews/01-design-r1.md`）。本文件只给推荐与风险，不构成裁定；用户裁定前不得进入 ②。
>
> **重要停报点**：① 方案书 H 节发现解析器接线与 P137 修订后 CONTRACTS 的记录类覆盖边界存在直接冲突（见下方「H-1 关键裁定点」）。本片按既有契约执行、零契约改动；该冲突不得由主控自行消化，须由用户在停点 1 一并裁定。

## H-1 关键裁定点（契约覆盖边界冲突；必须先裁）

**事实（磁盘核对）**
- `CONTRACTS.md`「记录类覆盖边界」句明定：C6 槽机制证据覆盖 R/C 槽记录类与 L/T（launch-intent、terminal-intent）槽记录类；**launch-identity、terminal-closure 及其它记录类不在本覆盖范围，须各自证据覆盖**（`docs/CONTRACTS.md` 记录类覆盖边界句；EN 镜像同句）。
- 代码现状：`RecordClassLaunch` 注释覆盖 launch-intent 与 process-identity；`RecordClassTerminal` 注释覆盖 terminal-intent 与 terminal-closure（`internal/adapters/agent_runner_replay_store.go`）。`RecordLaunchIdentity` 与 `RecordTerminalClosure` 的耐久门与 intent 发布共用 `LaunchPublicationDurability` / `TerminalPublicationDurability`（`agent_runner_replay_store_launches.go` / `_terminals.go`）；这两个 accessor 在构造时由 `replayStoreLaunchPublicationDurability` / `replayStoreTerminalPublicationDurability` 从 `PublicationDurabilityFor(GOOS,"",RecordClassLaunch/Terminal)` 初始化（`agent_runner_replay_store_windows.go` / `agent_runner_replay_store.go` 构造处），且 `activateReplaySlotsLocked` 不触碰 L/T durability。
- **后果**：若按原目标③直接在 `agent_runner_replay_store_c6_evidence.go` 增填 `{windows,"",L}` 与 `{windows,"",T}` 两条，resolver 会把 `RecordClassLaunch` / `RecordClassTerminal` 整体判为 `proven`，从而同时放开本应「各自证据覆盖」的 `launch-identity` / `terminal-closure`；并且 fresh c6slot store 在构造时即得到 L/T proven，早于自身 `PrebuildReplaySlots` 激活。该行为与 CONTRACTS 覆盖边界句冲突。
- 既有 B7 钉住测试中，`agent_runner_publication_durability_p136_windows_test.go`（Windows 默认与 c6slot 双构建均运行）钉住 L/T resolver 恒 unproven；`agent_runner_publication_durability_c6slot_windows_test.go` 钉住证据集恰 1 条、L/T 恒 unproven、fresh store L/T 恒 unproven。增填两条必然使这些断言失败，须同轮同步（属预期改测，不是回归）。

**处置选项（不代裁）**
- **H-1-A（① 推荐，主控同列推荐）仅取证、暂不接线**：按 ① 方案完成 L/T 两矩阵取证与三要件论证；若证据达标，报告如实写明「证据满足 (a)(b)(c)，但生产解析器接线因记录类覆盖边界冲突暂缓，生产 L/T 保持 unproven」；解析器零改动（保留 P134 单条 request-completion），把记录类粒度/窄化门控登记为后续协议片候选。该路径完全在零契约改动、零生产判定面变化边界内，但 P135 提升腿保持阻断、本片不产生生产解锁。
  - 风险：中（本片不能完成原目标③④的生产接线；但换来不越界、证据可复用；后续协议片承接明确）。
- **H-1-B（备选，需用户明确扩 ② 范围）取证 + 增填两条 + 窄化 gate**：达标后增填 `{windows,"",L}` / `{windows,"",T}`，同时把 `RecordLaunchIdentity` / `RecordTerminalClosure` 的耐久门改为独立、继续保持 unproven 的门控（并明确 fresh c6slot store 的 L/T 门控只在自身 prebuild 激活后生效，或按用户裁定口径）。不改 CONTRACTS 文字，但超出「仅增填两条」的原始接线面，触生产判定面/并发与门控语义，须 ⑤⑥⑦ 深审与新增钉住测试。
  - 风险：高（生产判定面改动 + 新函数/accessor 形态 + L/T 激活时点语义待钉；若用户选此项，须明确授权扩范围；若评审发现必须改契约则停报转协议片）。
- **H-1-C（协议先行）先修订 CONTRACTS 再谈接线**：把记录类粒度或「仅 intent 走槽证据」明确成契约文字并独立评审，再另立接线片；本片按停点 1 裁定仅做取证或停在停点 1。本片零契约改动边界不允许自行执行本选项。
  - 风险：中（周期拉长；但契约与实现长期自洽）。

**推荐**：H-1-A（仅取证、不接线；转协议片承接接线）。若用户希望本片完成生产接线，请明确选 H-1-B 并授权范围扩展，或选 H-1-C 另立协议片。

> 除此之外，① 方案书未发现其他 Critical/High 契约冲突；若用户裁定 H-1-A，②→⑩ 全部工作不触碰 CONTRACTS / 准则 / 门表 / schemas / fixtures / `tools/gates/**` / P136 rig / 冻结证据。

---

## a 证据方案书 + ⑦ 锁定复核

**方案要点（出自 01-proposal-r1）**
- **前提 P 与矩阵**：Windows 本机 + 本地 NTFS 固定卷 + `windows && c6slot` 且 `PrebuildReplaySlots` 四槽激活 + 真实子进程 kill（页缓存保留、非断电）+ 记录级实测载荷 + 单主机、探针 0；L 槽矩阵与 T 槽矩阵各 5 切点 × N=5 = 25 轮，合计 50 轮，两类独立复算、禁止跨类混算；每类载荷尺寸本片实测冻结（不沿用 P136 plain-link 字样）。
- **允许集**：逐字取附件 C 进程 kill 列：`slot-created`/`slot-written`/`slot-data-synced` ⇒ {absent}；`slot-header-written`/`slot-header-synced` ⇒ {dispatched-unknown}；corruption 一律 fail-closed；每轮先定场景（本片 = 进程 kill）再选表、不混用。
- **断电恢复取舍**：推荐 ①「不覆盖」——只产出进程 kill 证据、逐句声明非断电安全；备选 ②「仅模型模拟」（用私有 `slotFlushFn`/`slotHeaderWriteFn` 消减机制，非真实页缓存丢失，不产断电主张，须逐句标注）；③ 物理/受控断电需硬件或受控电源，越出本机无 VM 边界，不立项。**待用户裁定**。
- **装置**：推荐 `tools/p139-rig/`（P134/P136 先例）而非 `harnesses/`（现为 c/generic/go 产品 harness 脚手架）；四件 PS 脚本（Invoke/GetVerdict/NewEvidence/TestRig，PS5.1/pwsh7 双 shell）+ `internal/adapters/agent_runner_native_p139_windows_test.go`（`//go:build p139native && windows && c6slot`）；子进程 = `go test` 自身，真实构造 store → `PrebuildReplaySlots` → 测试内抬升 L/T seam（被测面是槽发布机制，非生产门禁）→ 发布 → 到目标 stage 写 marker 后阻塞；父进程 marker → `Process.Kill()` → 重开 store 核对预建 + 槽读分类 → round.json；journal 全链。
- **允许集逐轮复算器**：`Get-P139Verdict.ps1` 独立复算（Go 生成、PS 复算，拒绝读 verdict 自证）：按类隔离、逐轮 stage 允许集、corruption fail-closed、无真孤儿、round/journal 交叉与摘要绑定、计数不符/越集/缺轨迹/无效轮拒绝；含 `Test-P139Rig.ps1` 双 shell 负测/变异臂。
- **区分力门**：同装置 / 同写入器 / 同记录级载荷；每类独立：负对照 = `slot-written` + `slot-data-synced` × 5 = 10 轮/类，必须全部 absent（≥1 丢失且全丢失）；正对照 = `slot-header-synced` × 5 轮/类，必须全部 dispatched-unknown；门不成立 ⇒ 该类全片封顶 unresolved。`slot-created` 为平凡 absent、`slot-header-written` 仅作机制观测格，不入正负对照。
- **机制证据**：stage hook 在各操作完成后报告；轨迹含 `slot-header-written` ⇒ payloadLen 0→len 头写已执行，含 `slot-header-synced` ⇒ 头 flush #2 已返回；机制只由轨迹给出，不读 kill 后最终状态（kill 下两决定格最终态相同）。可选变异臂（默认不做）：跳 flush #2 后轨迹缺失、不得兑现，仅证明机制证据把关。
- **解析器接线（条件性）**：仅当三要件达标且用户裁定接线时，按 H-1 裁定结果执行；默认推荐 H-1-A 解析器零改动。若选 H-1-B，须增填两条并同步 B7 钉住测试（默认构建恒空集恒 unproven 反外推守恒；P136 默认/c6slot 双构建测试随证据集同步；P134 c6slot 单条断言随证据集同步）。
- **提升腿**：仅在达标且经用户裁定后解除该平台该前提前置；提升腿由用户重跑、本片不代执行；不宣称 S-G1/S-G8 解锁、门表零改动。
- **P138 交接残余**：F-4 由 ③ 补并发同槽唯一赢家/收敛与 terminal publisher 端到端专测；L-1 由 ② 对齐 fix7.1 回收协程后再复位 seam；L-3 仅 H-1-B/裁定接线时改 `p83_security_findings_test.go` 预建空 L 槽断言（H-1-A 不动）；M-2 保持旧 prebuild-set 跨版本 fail-closed、不升 schemaVersion。
- **测试与验证**：新增 p139native 矩阵、`tools/p139-rig/`、证据包；本地 Windows 跑 p139native 矩阵、c6slot 全包（`-timeout 30m`）、默认全量、`p136native` 不回归、gofmt/build/vet/`GOOS=linux go vet`、npm contracts 157；CI ubuntu 腿补真实测试，p139native 不进 CI（先例）；推送后观察 Race 腿。

**推荐**：采纳 01-proposal-r1 的证据方案（50 轮、N=5、`tools/p139-rig/`、断电不覆盖、机制证据只由轨迹、独立复算器）；**同时按 H-1-A 只取证、暂不接线**（除非用户另裁 H-1-B/C）。⑦ 维持起跑消息锁定授权（`GPT-6.2 Sol (copilot)` Max 深度档高风险 1+4 + `Gemini 4 Neon (copilot)` Extra High 交叉 1 双腿同环，第 2/3 次复审收窄输入、第 4 次只核第 3 次 Medium+ 闭合路径），不重开。

**风险标注**
- **Critical**：H-1 记录类覆盖边界冲突（直接增填两条即越界放开 identity/closure；须按用户 H-1 裁定执行）。
- **High**：统计分辨率（N=5、0 丢失 ⇒ 结论句必须限「该前提下、该装置与统计分辨率内」）；证据包自证（Go/PS 双语言 + SHA256SUMS 独立复算；整体重写仅靠外部锚点，如实声明）。
- **Medium**：kill 时序竞态（marker 到 kill 窗口；无 marker 轮作废重跑，不得计为有效轮）；跨平台（linux 仅 vet/CI 编译与共享层测试面）；c6slot 全包测试时长（既有 10 分钟超时风险，用 `-timeout 30m`）；若选 H-1-B，生产判定面改动与 L/T 激活时点语义须钉住。
- **Low**：L/T 载荷尺寸与 P136 字样差异（实测冻结）；hook 阻塞窗口时长；编码/双语门禁。

## b 双语守恒计划

- 报告对 `docs/validation/p139-s2-lt-durability-slot-evidence{,_EN}.md` 逐句等价、同序同型；台账 P139 段、DEV_PLAN P1.9 双语镜像；`git diff --numstat` 对称；`artifacts` 围栏逐字节相同；`sixstage` 围栏五段齐全且结论一致；`.md` UTF-8 with BOM + LF；`.json` without BOM + LF；G4b 新字改写规避、`unknown=[]`；G6-4 规避「数字 + 行」措辞；代码/脚本注释与输出英文。

**推荐**：采纳。**风险**：低。

## c 波及面与文档同步清单

- **必改（H-1-A 推荐路径）**：证据装置 `tools/p139-rig/` 四脚本 + `internal/adapters/agent_runner_native_p139_windows_test.go`（+ P138 残余测试收口：`agent_runner_replay_store_c6_lt_windows_test.go` 等；不触碰生产解析器）；报告对 `docs/validation/p139-s2-lt-durability-slot-evidence{,_EN}.md`；证据包 `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`（`MANIFEST.md` + `SHA256SUMS.txt` 同轮）；台账 P139 段；`docs/DEV_PLAN{,_EN}.md` P1.9 P139 行；`docs/ADR_REGISTER{,_EN}.md` 按需（ADR-065：② 升级条款 / 停点偏离 / 协议片候选）；`tools/gates/cjk-newwords.txt` 按需（unknown 即停报）。
- **条件性追加（仅 H-1-B 裁定）**：`internal/adapters/agent_runner_replay_store_c6_evidence.go` 两条 + 窄化 identity/closure 门控 + `agent_runner_publication_durability_*_test.go` B7 同步 + `internal/console/p83_security_findings_test.go`（L-3）；须用户明确授权扩范围。
- **零改动声明**：`docs/CONTRACTS{,_EN}.md`（P137 已修订，本片只取证不改契约）、准则（v1.99）、门表 s1-exit、schemas、fixtures（157）、`tools/gates/**` 判据本体、`tools/p136-rig/` 与 P136 冻结证据/报告、P125–P138 报告对与证据包、v117 及更早快照、README、INSTALLATION{,_EN}、OPERATIONS{,_EN}、ARCHITECTURE / BUSINESS_WORKFLOWS（连带波及即停报）、SECURITY（连带信任边界即停报）、DOCUMENTATION_PLAN{,_EN}、S1_SUPPORT_MATRIX / RELEASE_NOTES、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT/`。

**推荐**：采纳（并按 H-1 裁定选定路径）。**风险**：低（H-1-B 路径风险高）。

## d 环境确认

- Windows 本机；kill/crash 注入矩阵本机执行；不开 Ubuntu VM、不开网络代理（`GOOS=linux go vet ./...` 对向覆盖编译面，CI ubuntu 腿补真实测试）；探针 0；提升腿由用户本人执行（P135 先例），本片不代执行。
- ⑨ 口径：三作用域 `TOTAL_FAIL=0` + `SELFTEST: PASS 849/849` 起 + `gofmt -l` 空 + `go build ./...` + `go vet ./...` + `GOOS=linux go vet ./...` + `go test -count=1 ./...`（15 包全 ok）+ c6slot 构建面 `go vet -tags c6slot` 与测试（含 `-timeout 30m`）+ p136native 不回归 + `npm contracts`（157）+ 双语六形状 + numstat 对称 + G4b `unknown=[]`。
- **确认**：以上为环境与验证口径建议；请用户确认。

**推荐**：确认。**风险**：低（测试时长与 PowerShell 子测慢属既有基线）。

## e 轮次确认

- ① = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1（已用 1 读，余 1）；② = `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 必派；③ = `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 必派 ≥1（G7-g）；⑤ = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1；⑥ = `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 必做；盲审 = 必抽 1 次（触「停机」触发词——kill/crash 矩阵 = 停机语义；⑦ 前、不附清单、另计 +1、Codex 常规档、不推进窗口）；⑦ = `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档高风险 1+4 + `Gemini 4 Neon (copilot)` Extra High 交叉 1（双腿同环；第 2/3 次复审收窄、第 4 次只核第 3 次 Medium+ 闭合路径）；⑧ = `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` 实派；批量辅助 = `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3（建议实派：矩阵轮次/双语镜像/数字核对负担大，未派如实登记）；探针 0；全档不加轮（② 整改角色临时升级预授权为唯一例外：仅当 ⑦ 复审额度用尽且残余问题缺口较大时可升 `DeepSeek V4 Pro (deepseek)`，下不为例、须 ADR-065 登记、不得作先例）。

**推荐**：锁定（与起跑消息一致）。**风险**：⑦ 深水轮上限内须收敛；建议第 2/3 读即收窄输入。

---

**状态**：停点 1 真实停点；以上五项候选与 H-1 关键裁定点均待用户裁定，裁定前不得进入 ②。
