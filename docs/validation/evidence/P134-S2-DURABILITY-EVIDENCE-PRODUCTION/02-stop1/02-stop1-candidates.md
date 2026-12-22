# P134 停点 1 五项候选（待用户裁定）

- 切片：`S2-DURABILITY-EVIDENCE-PRODUCTION`（P134）；日期：2026-12-21；主控：`DeepSeek V4.1 Flash (deepseek)` Max 全程一档。
- 依据：① 实现方案书 `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/01-plan/01-proposal-r1.md`（`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`，1 读）；起跑消息「〇 切片标识与停点 1」五项候选。
- 纪律：本节只给「候选摘要 + 推荐 + 风险标注」；**不得自行裁定**（§1.7.5 停点代裁禁令）；等用户真实裁定后进入 ②。

## a 实现方案（含 ⑦ 锁定复核）

- **内容摘要**：
  1. 证据生产装置：A7 helper 真进程 kill 模式（子进程 = `go test` 自身；`replayStorePublishStageHook` 在目标 stage 写 marker 后阻塞；父进程轮询 marker 后 `Process.Kill()` = TerminateProcess；重开 store + 核验 prebuild + 读侧分类），零新生产接缝；新原生测试 `internal/adapters/agent_runner_native_p134_windows_test.go`（`//go:build p134native && windows && c6slot`）；装置与复算器 `tools/p134-rig/`（Invoke-Matrix / Get-Verdict / New-Evidence / Test-Rig 自检）。
  2. 矩阵规模：机制 = C6 预建槽（`windows && c6slot` + `PrebuildReplaySlots` 激活）；R/C 记录类 × 5 阶段（`slot-created` / `slot-written` / `slot-data-synced` / `slot-header-written` / `slot-header-synced`）× N=5 = 10 格 × 5 = 50 轮；允许集逐字取 CONTRACTS §7 附件 C 进程 kill 列（前 3 阶段 `{absent}`，后 2 阶段 `{dispatched-unknown}`；corruption 一律 fail-closed）；决定格 = `{slot-header-written, slot-header-synced}`；机制证据只由 stage 轨迹给出；区分力门 = 负对照（头提交前 kill）5/5 丢失 + 正对照（`slot-header-synced` 后 kill）5/5 存活；五条件逐条落点；允许集可由 `rounds/<id>/round.json` + `journal.jsonl` 逐轮复算。
  3. 解析器接线：`publicationDurabilityProductionEvidence` 恰 1 条 `{Platform:"windows", Premise:"", RecordClass:RecordClassRequestCompletion, InjectionEvidence:true, DiscriminatingGate:true, MechanismEvidence:true, Counterexample:false}`；struct 不改、`resolvePublicationDurability` 本体零改动；launch / terminal / linux 无条目 ⇒ 恒 unproven（反 C6 外推）。
  4. **关键决策 A（方案 X vs Y）**：方案 X（推荐）= 证据集初始化放新文件 `agent_runner_replay_store_c6_evidence.go`（`//go:build windows && c6slot`），默认 Windows 构建零行为变化（`RecordRequest` 仍拒、既有测试全绿），`windows && c6slot` 构建下 `PublicationDurabilityFor("windows", "", RecordClassRequestCompletion) == proven`；方案 Y（不推荐）= 共享文件直接接线，默认构建走普通记录路径却标 proven = 假 proven（契约违反面）。
  5. **关键决策 B（与生产构建的关系）**：仓库内当前无带 `c6slot` 的发布构建（已核 `git grep`）；方案 X 下 ③ 转真只在 `windows && c6slot` 构建生效（fail 自洽）；“生产发布构建后续是否带 `c6slot`”另需用户裁定（决定 ③ 转真在生产二进制的实际生效面）。
  6. ③ 转 proven 机械可验：c6slot 构建下 `PublicationDurabilityFor("windows","",RecordClassRequestCompletion) == proven`（测试断言 + 原文归档）；默认构建全绿；`Get-P134Verdict.ps1` exit 0；不宣称解锁（三前置 = 真 / 假 / 真，C1 仍拒 non current）；门表零改动。
- **7 锁定复核**：`independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 M 档 1+2 + `Gemini 4 Neon (copilot)` Extra High 交叉 1 同环（起跑消息已授权，不重开除非用户另裁）。
- **推荐**：采纳 ① 方案书整包，含方案 X（默认构建 fail-closed）+ 上述关键决策 B 另裁；50 轮矩阵 + 复算器；降级臂默认不做。
- **风险标注**：
  - 空前提槽 vs B1「proven 须可追溯到平台 + 前提 + 证据」：以 `premise.json` 单一权威 + 代码注释引用 + 测试钉住（中风险，须 a 确认）。
  - 若选方案 Y：默认构建假 proven 风险（高，不推荐）。
  - 进程 kill 下决定格观察等价（A7 CP4≡CP5），机制证据仅由轨迹给出、不得读成断电耐久（中，报告禁句 + 复算器拒绝空轨迹）。
  - 若用户后续要求生产发布构建启用 `c6slot`：属范围外，届时另立项/另裁（本片不扩范围）。

## b 双语等价与守恒计划（G6-4 / G4b 规避）

- 报告对 `docs/validation/p134-s2-durability-evidence-production{,_EN}.md` 同序同型、逐行镜像（六形状全等 + numstat 对称）；台账 P134 段对、DEV_PLAN P1.9 条目对、ADR-061 对（若登记）同轮双语。
- G6-4：新增行禁止「数字 + 行」措辞（不写 `NN 行`）；G4b：新字先预检，自有散文改写规避，不扩白名单（若为既定原文所需按 §12.4 口径登记）；unknown 即停报。
- 装置脚本注释 / 输出英文（脚本国际化偏好）；证据包内载荷为机器产物，编码按仓库规则。
- **推荐**：采纳。
- **风险标注**：低（P126 / P132 / P133 先例成熟）。

## c 波及面与文档同步清单

- 必改：报告对；证据包 `docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/`（`MANIFEST.md` + `SHA256SUMS.txt` 同轮）；台账 P134 段（状态行 + 完成记录）；`docs/DEV_PLAN{,_EN}.md` P1.9 追加 P134 条目（§1.8.2）；ADR 按需 ADR-061（体例 ADR-052）；`tools/gates/cjk-newwords.txt`（按需）。
- 代码/装置新增（待裁定后）：`internal/adapters/agent_runner_replay_store.go`（注释）、`internal/adapters/agent_runner_replay_store_c6_evidence.go`（X）、`internal/adapters/agent_runner_native_p134_windows_test.go`、`internal/adapters/agent_runner_publication_durability_windows_test.go`（分档断言）、`tools/p134-rig/**`、证据包矩阵/rounds/journal/verifier。
- 门表 `docs/validation/s1-exit{,_EN}.md` 零改动声明（固定 SHA256 / 字节 / LF 复算五证据）。
- 显式不动：准则 v1.99、CONTRACTS、schemas / fixtures（157）、`tools/gates/**` 判据本体、`README.md`、`SECURITY.md`（若连带信任边界 ⇒ 停报）、`docs/t027/CHECKLIST_v114{,_EN}.md` 及更早快照、P124–P133 报告对与证据包、sessbridge。
- **推荐**：采纳。
- **风险标注**：低；ADR 编号顺延 ADR-061（ADR max 60 起）。

## d 环境确认

- Windows 本机；kill 矩阵本机执行（A7 先例；真实进程 kill = TerminateProcess；页缓存仍在）；不开 Ubuntu VM、不开代理；探针 0。
- **是否需提升腿**：默认**无提升腿**（父进程杀子进程、`MoveFileExW` 槽创建均无需提权；A7 先例）。
- 〇.5 用户执行腿（BYOK secret 腿 + 提升态 ACL/准入证明腿 + 正式准入状态安装）为并行项，主控仅登记进度、不代执行、不代裁；截至本回执未收到完成回执（如实登记为未完成/待用户执行）。
- 需用户确认：本机可运行 `go test -tags c6slot ...` / `go test -tags "p134native,c6slot" ...`（原生矩阵测试）。
- **推荐**：采纳（无提升腿）。
- **风险标注**：低。

## e 试点与轮次确认

- 本片非试点、无顺延（ADR-051 双轨①；登记位第 33 次不变）。
- ⑦ 锁定：Sol Max 深度档 M 档 1+2（1 终审 + 2 复审，第 2 次复审收窄输入）+ Neon Extra High 交叉 1 同环；盲审必抽 1 次（触「停机」触发词——kill / 崩溃矩阵 = 停机语义；⑦ 前、不附清单、另计 +1、常规档 Codex；不推进窗口）；⑥ MAI ≤3 必做；GLM ×3；探针 0；K3.1 Pro 不派。
- 轮数假设：报告 N=5/格（50 轮）；门禁/复跑可用 `PROOFRAIL_P134_ROUNDS=20`（A7 口径，可选）；降级臂默认不做（可选项）。
- 〇.5 用户执行腿进度确认：截至本回执未收到完成回执；③ / ⑩ 回执如实登记最新状态。
- **推荐**：采纳（非试点、无顺延、降级臂默认不做）。
- **风险标注**：低。

---

**结论**：以上 a–e 五项为停点 1 候选；主控推荐 a = 方案 X 整包（含关键决策 B 另裁）、b/c/d/e 照摘要采纳；**采纳权在用户**，任何自动回复不构成裁定（§1.7.5）。用户裁定后按起跑消息「停点 1 真实停点 + 裁定后无人值守」进入 ②→⑩。
