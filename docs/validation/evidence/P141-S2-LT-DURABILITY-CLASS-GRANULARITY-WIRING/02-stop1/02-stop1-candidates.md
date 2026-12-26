# P141 停点 1 五项候选（主控汇总 · 只给推荐 + 风险标注，不得自行裁定）

> 性质：停点 1 真实停点候选回执；全部结论待用户 2026-12-26 裁定。① 实现方案书原文见 `01-plan/01-proposal-r1.md`（① = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`；回执 `06-dispatch-receipts/01-design.json`）。本文件不复制方案书全文，仅汇总候选、推荐与风险标注，并附主控对磁盘事实的补充核对。

## 候选 a：实现方案书（枚举拆分形态选型 + 门控重映射表 + 证据条目形态 + 行为守恒与钉住测试矩阵 + 耦合契约修订形态选型 + 修订草案全文 CN/EN + 独立评审计划）+ ⑦ 锁定复核

- **推荐**：采纳 `01-proposal-r1.md` 的推荐组合：
  - **枚举形态 A（五值枚举拆值）+ 兼容层 C1**：`RecordClassLaunchIntent` / `RecordClassLaunchIdentity` / `RecordClassTerminalIntent` / `RecordClassTerminalClosure`；旧字段 `launchPublicationDurability` / `terminalPublicationDurability` 语义收窄为 intent 门，新增 identity/closure 字段；新增四个粒度访问器；旧聚合访问器 `LaunchPublicationDurability()` / `TerminalPublicationDurability()` 改为「intent AND identity / intent AND closure」严格合取，保持 P136/P139 native rig 测试与 console 探针零改动（冻结约束）。
  - **门控重映射**：四发布点各用各自粒度门，拒绝串逐字不变（`launch receipt publication` / `process identity publication` / `terminal intent publication` / `terminal closure publication`）；c6slot 激活（prebuild + 卷前提 P）将 R/C + 两 intent 门 lift 为 proven，identity/closure 恒 unproven 不联动；失败/降级把 R/C + 两 intent 门同步降回 unproven。
  - **publisher 三门**：pre-settlement 顺序 = `terminal-intent`（原串）→ `terminal-closure`（新串 `terminal publication requires proven terminal closure publication durability`）→ R/C（原串）；完整链无写重放门 = intent ∧ closure ∧ R/C 任一未证则 Replayed 不 Settle；不完整链恢复门 = intent（原串 `terminal recovery`）→ closure（新串 `terminal recovery requires proven terminal closure publication durability`）→ C 缺失时 R/C（原串）。「不得记录无法闭合的结算」显式化为三记录类齐证才可结算；c6slot 下 publisher 新终局发布仍拒（因 closure 恒 unproven）。
  - **证据条目**：c6slot 构建 3 条固定顺序条目（request-completion / launch-intent / terminal-intent，均 `{windows,"",…,true,true,true,false}`）；仅引用 P139 证据包（原包零改动不重建）；P134 既有注释 needle 逐字保留；默认构建证据集恒空。
  - **行为守恒**：默认 Windows 五类全 unproven（判定值与拒绝串逐字不变）；c6slot R/C 路径零变化；唯一预期变化 = c6slot launch-intent / terminal-intent 门 unproven → proven（仅 prebuild 激活 + 卷前提 P 满足、引用 P139 证据）；Unix 五类保持 proven（本地 Unix 文件系统前提实例，行为守恒）；identity/closure 在 Windows 两构建恒 unproven。
  - **耦合契约修订形态 = A 单片内协议先行（分段子门）**：②a 契约修订落盘并冻结 SHA256/差异快照 → 门 A1（③ 契约事实核对 + ⑤ r1 + ⑥ r1）无 Medium+ 后 → ②b 接线 → 门 A2（③ r2 → ⑤ r2 → ⑥ 余量 → 盲审 → ⑦ Sol Max 1+4 + Neon 1 同环）→ ⑨。
  - **⑦ 锁定复核**：Sol Max 深度档高风险 1+4 + Neon Extra High 交叉 1 同环（起跑消息已授权，不重开除非用户另裁）。
- **风险标注**：
  1. 两条 publisher closure 新拒绝串为拆分前不存在的独立串（fail-closed 方向、三构建无放行变化），需用户/审查认可；pre-settlement 顺序必须 intent 在前以守恒既有测试串。
  2. 兼容层 C1 使旧聚合访问器由「单字段」变「双门 AND」；需在代码注释写明历史名与合取语义，避免 ⑥/⑦ 判 Low；`c6_lt_active_windows_test.go:59-62` 等非冻结测试断言须机械改精确访问器。
  3. 单片内嵌契约修订：须严格冻结 ②a 契约快照（SHA256 + diff）并在接线阶段保持字节不变，否则违反「先落地并通过独立评审，再谈接线」。
  4. B7 改钉 `TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows` 不得把 intent 两值纳入 c6slot 下的「恒 unproven」循环（windows "" 有条目）；仅 identity/closure 恒 unproven + intent 的非默认前提/平台臂。
  5. 若不采纳兼容层 C1 而改 rig 测试 ⇒ 与「P136 rig / P139 证据包零改动」硬约束冲突（回炉）。

## 候选 b：双语等价与守恒计划

- **推荐**：① 方案 §8 草案采用「既有句逐字不动 + 2 文件各 2 处段末追加句」：CN `:257`（launch 段末）与 `:263`（终局发布段末）各追加 1 句，EN `:251` 与 `:257` 对应追加 1 句；预期 CN/EN 各 `+2/-2` numstat 对称；P140 五名闭集句（CN `:245` / EN `:239`）与 R2 兜底句逐字不动（其「生产接线落地前」条件因本片接线自然到期，不改措辞）；G3(a.1) 镜像、G6-4/G4b 规避、新 CJK 预检（unknown 即停报）；CN/EN 逐句等价由 ③ 契约事实核对与 ⑥ 独立扫描逐锚复核。
- **风险标注**：草案 EN 终局侧插入句在 ① 原文写作「…之前段落句尾追加」，按上下文应为「…之后（句尾）追加」——② 落盘时须按「postflight acceptance is outside this protocol.」句号后追加并逐句对译；若用户裁定改写措辞，须保持既有句逐字不动且更新 ②a 快照与审查输入。

## 候选 c：波及面与文档同步清单

- **推荐**：按起跑消息 §七执行：必改 `docs/CONTRACTS{,_EN}.md`（按裁定形态）、`internal/adapters/**`（枚举/字段/访问器/门控/证据条目/B7 改钉与新钉住测试，含既有测试 helper 机械更新）、报告对 `docs/validation/p141-s2-lt-durability-class-granularity-wiring{,_EN}.md`、证据包（MANIFEST + SHA256SUMS 同轮）、台账 P141 段（候选转正 + 状态行 + 完成记录）、`docs/DEV_PLAN{,_EN}.md` P1.9 P141 行、`docs/ADR_REGISTER{,_EN}.md` ADR-067（本片立项 + 停点 1 裁定 + ② 升级条款如触发）、`tools/gates/cjk-newwords.txt`（按需，unknown 即停报）。不动清单照 §七 全列（含准则 v1.99、门表、schemas/fixtures 157、`tools/gates/**` 判据本体、v118 及更早快照、P125–P140 报告对与证据包、P136 rig、README/INSTALLATION/OPERATIONS/ARCHITECTURE/BUSINESS_WORKFLOWS/SECURITY/DOCUMENTATION_PLAN/S1_SUPPORT_MATRIX/RELEASE_NOTES/sessbridge/P135 工作集/.github）。
- **风险标注**：ADR-067 必登记；`internal/console/runtime_agent_e2e_test.go` 在兼容层下零改动（若裁定弃用兼容层则需机械更新）；`tools/p136-rig/**`、`tools/p139-rig/**` 与两个 native rig 测试零改动（目录/文件级核对）。

## 候选 d：环境确认

- **推荐**：确认 Windows 本机、不开 Ubuntu VM、不开网络代理、探针 0、提升腿由用户执行（本片不代执行）；`GOOS=linux go vet` 对向覆盖编译面 + CI ubuntu 腿（含 Race 腿）补真实测试；⑨ 执行 `gofmt` / `go build ./...` / `go vet ./...` / `GOOS=linux go vet ./...` / `go test -count=1 ./...` / `go test -count=1 -tags c6slot ./internal/adapters`（本机 c6slot 面聚焦）+ 三作用域门禁 + SELFTEST 849 起 + npm contracts（157）+ 双语镜像/numstat/G4b + 行为守恒钉住矩阵全绿；另加 `-tags "p136native c6slot"` / `-tags "p139native c6slot"` 两个 native rig 标签的编译与聚焦运行（确认兼容层下冻结 rig 不回归）。
- **风险标注**：`p136native`/`p139native` 仅本机聚焦、不进 CI；若其运行涉真进程 kill 需控制只跑轻量验证或仅编译（`-run '^$'`）并按实际读数如实登记。

## 候选 e：轮次确认

- **推荐**：确认起跑消息固定的模型与审查链：主控 Flash Max 全程一档；① V4 Pro 1+1（已用 1 读，余 1）；② `prfrail-implementer` + Flash 必派（含 ②a/②b 与 fix 轮）；③ `prfrail-tester` + Flash 必派 ≥1（计划 2 次：门 A1 契约 + 门 A2 全量）；⑤ `deep-reasoner` + V4 Pro 1+1（门 A1 r1 + 门 A2 r2）；⑥ `independent-reviewer` + MAI Code 2 Flash ≤3 必做（门 A1 r1 + 门 A2 余量）；盲审必抽 1 次（触「身份」与「停机」触发词；⑦ 前、不附清单、另计 +1、Codex 常规档）；⑦ Sol Max 深度档高风险 1+4 + Neon Extra High 交叉 1 同环；⑧ `prfrail-documenter` + Flash 实派；GLM ×3 实派；② 整改角色临时升级条款仅按预授权条件触发且须 ADR-067 登记、不得作先例；全档不得加轮。
- **风险标注**：分段子门将消耗 ⑤ r1 与 ⑥ 1 次于契约修订面；若停点 1 裁定形态 B（拆片），P141 配额另按新片重排，本片暂停等待。

## 主控核对补充（不改 ① 原文，供裁定参考）

1. **既有测试受影响的补充清单**（① §6.3 之外的实测核对）：
   - `agent_runner_replay_store_c6_lt_windows_test.go` 的 `TestC6LTUnprovenGateRejectsBeforeAnyWrite`（约 :530-590）直接断言 after-prebuild 下 `PublicationDurabilityFor(windows,"",Launch/Terminal)` 与 `RecordLaunchReceipt` / `RecordTerminalIntent` 以 durability-unproven 拒绝；P141 后 c6slot 激活下两 intent 门为 proven ⇒ 该测试必须按新口径改钉（intent 正例迁移 + identity/closure 恒拒臂另立）。
   - `c6LTProvenStore`（同文件约 :58-66）仅抬升旧两字段；`TestC6LTMixedStorageSameDirectoryIsolation` 随后调用 `RecordLaunchIdentity` / `RecordTerminalClosure` 期望成功 ⇒ 兼容层 C1 下须同时抬升 identity/closure 两新字段。
   - `c6LTProvenReopenedStore`（`c6_lt_active_windows_test.go` 约 :42-68）断言聚合访问器 proven ⇒ 同样须补抬两端新字段（或改断言精确访问器）。
   - `TestC6GateActivationReportsEvidenceDrivenDurability`（`c6_windows_test.go` 约 :1303-1319）在 prebuild 后断言聚合访问器 unproven：C1 下仍绿（identity/closure 恒 unproven），但应按 ⑤ 新钉住臂补粒度断言（intent proven + identity/closure unproven）。
   - 其余直写旧字段的测试（`agent_runner_launch_receipt_test.go`、`agent_runner_replay_store_terminals_test.go`、`agent_runner_terminal_publisher_test.go`、`agent_runner_replay_dispatcher_test.go:864`、`agent_runner_replay_root_test.go`、`agent_runner_replay_store_test.go` 的 `replayStoreMustNew`）按 intent/identity 与 intent/closure 逐点拆分更新，具体清单由 ② 实现 + ③ 核对逐项确认。
2. **B7 改钉命名**：`TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows` 历史名与五值对象不再字面一致；建议保留函数名以保持跨片引用稳定，并在注释写明「历史名；P141 改钉对象 = 五值反外推 + identity/closure 恒 unproven（launch-intent/terminal-intent 在 c6slot 激活后为 proven，不在本测试的 windows \"\" 恒 unproven 循环内）」；若用户裁定需更名，② 同步更新报告与台账。
3. **① 方案书 §5 已明确**：c6slot 下 publisher 新终局发布仍拒（因 terminal-closure 恒 unproven），这是「不得记录无法闭合的结算」的必然结果，不属违背「唯一预期变化」——唯一预期变化指 `RecordLaunchReceipt` / `RecordTerminalIntent` 两个 store 发布点的 intent 门由 unproven 拒绝变为 proven 通过。
4. **磁盘事实核对**：`p134EvidenceBundlePath` 存在且 `TestP134C6EvidenceSourceTraceability` 在 c6slot 测试文件 :380 钉住 P134 证据包路径；新增 `p139EvidenceBundlePath` 需同步补 traceability 断言（建议纳入 ⑤ 改钉矩阵）。
