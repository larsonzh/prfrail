# P134 `S2-DURABILITY-EVIDENCE-PRODUCTION` ① 实现方案书（停点 1 供裁定）

磁盘核对完毕：`publicationDurabilityProductionEvidence`（`agent_runner_replay_store.go:79`）当前为空、`resolvePublicationDurability`（`:95`）为纯函数；C6 槽五阶段经既有 `replayStorePublishStageHook` 报告（`c6_windows.go`）；生产构建不带 `c6slot`（仓库内无带 tag 的发布构建）；附件 C kill 列允许集已在 `c6AllowedSetCases` 中钉住。以下全部行号仅定位、以磁盘为准。

## A. 证据生产装置与矩阵规模

**A.1 前提 P（冻结、逐字入 `premise.json`）**
- 主机 OS/文件系统/存储：Windows 11 本机 + NTFS 本卷 + 本机存储栈（装置 preflight 实测 build 号并冻结进证据包；不写死版本号）。
- 构建：`windows && c6slot`（写入器 = `go test -tags ...` 编译出的测试二进制）。
- 注入方式：**进程 kill**（父进程 `Process.Kill` = TerminateProcess；页缓存完整保留）——**不是断电**。
- 载荷：记录级 ~1 KiB（槽 payload = 16B 头 + 记录体，实测字节数入 premise）。
- 单主机、探针 0、无 VM/代理；N=5/格。
- 边界（逐字声明）：不覆盖断电/物理硬件/固件写回、其他平台、其他文件系统、SMB/共享卷、提升态。与附件 C「进程 kill」列一致。

**A.2 kill 矩阵与允许集**
- 机制 = C6 预建槽（`windows && c6slot`；`PrebuildReplaySlots` 激活）。
- 矩阵 = R 槽 × 5 阶段 + C 槽 × 5 阶段 = **10 格 × N=5 = 50 轮**（R/C 两槽各一次独立被测发布）。
- 每格允许集逐字取附件 C kill 列：`slot-created`/`slot-written`/`slot-data-synced` ⇒ {absent}；`slot-header-written`/`slot-header-synced` ⇒ {dispatched-unknown}；corruption 一律 fail-closed。
- **决定格 = {slot-header-written, slot-header-synced}**（R/C 各 2 格）。机制令牌 = 子进程 marker 内完整 stage 轨迹：hook 在机制步骤**之后**触发，故到达 `header-written` ⇒ 头提交已执行；到达 `header-synced` ⇒ flush #2 已返回。A7 教训照录：kill 下两决定格观察等价，flush 是否执行不可由最终状态区分——**机制证据只由轨迹给出，绝不读成断电耐久**。前 3 格非决定格（作负对照臂）。

**A.3 区分力门**（同装置/同写入器/同载荷天然成立）
- 负对照 = 头提交前 kill（`slot-written`+`slot-data-synced`，R+C 共 20 轮）⇒ 读侧必须 absent（丢失）。
- 正对照 = `slot-header-synced` 后 kill（R+C 共 10 轮）⇒ 必须 dispatched-unknown（存活）。
- 判定式：`负对照丢失 ≥1 且 5/5 全部丢失` ∧ `正对照 5/5 存活` ⇒ 门成立；否则全片封顶 unresolved。B3b 型卷 flush 标定臂**不需要**（kill 无断电、读侧即真相）。
- 降级臂（可选，默认不做，候选 e 供选）：用既有 `slotFlushFn`/`slotHeaderWriteFn` 私有接缝跳过头提交 ⇒ 存活轮不得兑现（mechanism evidence missing），B3b 变异臂形态；边界 = 只证明「机制证据在把关」，不产生新主张。

**A.4 五条件落点**
① 10 格 × N=5 全落在允许集（ok=50 void=0）；② 决定格 20 轮 marker 轨迹完整且命中；③ A.3 门成立；④ 全局不变量：0 corruption、0 真孤儿 C、重开 `State` 与底层 `inspectReplaySlot` 分类一致、prebuild-set 重开核验通过、无目录项重建；⑤ journal 全链 + plan/cut/reconcile 完整。
- **机械验证器**：独立复算器（推荐 PS，B3b 形态）`tools/p134-rig/Get-P134Verdict.ps1`：输入 = `rounds/<id>/round.json` + `journal.jsonl`；输出 = per-round verdict + 汇总 + exit 0/1。Go 侧加「验证器自检」钉针测试；禁止只有隐式 verdict.json。

**A.5 真实 kill 装置（零新生产接缝）**
- A7 helper 模式复用：子进程 = `go test` 自身（`-test.run=^TestP134NativeDurabilityHelper$`）；环境变量 `P134_STAGE`/`P134_SLOT=R|C`/`P134_ROOT`/`P134_MARKER`/`P134_ROUND`/`P134_ROUNDS`（默认 5，门禁可选 20，A7 口径）。
- helper：构造 store → `PrebuildReplaySlots` → 装 `replayStorePublishStageHook`（累积 trace，到目标 stage 写 marker 后 `time.Sleep` 阻塞）。
- 父进程：轮询 marker（=阶段命中确认，逐字归档）→ `Process.Kill()` → 重开 store（含预建核验）+ 底层槽读分类 → 写 round.json。
- 新文件：`internal/adapters/agent_runner_native_p134_windows_test.go`（`//go:build p134native && windows && c6slot`）；装置脚本 `tools/p134-rig/`（Invoke-Matrix / Get-Verdict / New-Evidence / Test-Rig 自检，B3b 形态）。
- 生产接缝：**零新增**（复用 `replayStorePublishStageHook`；`slotFlushFn`/`slotHeaderWriteFn` 已存在、仅降级臂用）。

**A.6 证据包**（步骤 0 暂存 tmp，⑧a 归档）
`docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/`：`MANIFEST`+`SHA256SUMS`（同轮）、`premise.json`、`matrix/{plan,cut,reconcile,verdict}.json`（verdict 必须可由 rounds+journal 复算）、`rounds/<id>/round.json`（plan/cut/reconcile+marker 副本）、`journal.jsonl`（round/slot/stage/cut 时刻/marker 摘要）、`verifier/` 原始输出。

## B. 解析器接线形态

**B.1 精确填充**：`publicationDurabilityProductionEvidence` 恰 1 条：`{Platform:"windows", Premise:"", RecordClass:RecordClassRequestCompletion, InjectionEvidence:true, DiscriminatingGate:true, MechanismEvidence:true, Counterexample:false}`。struct 不改、`resolvePublicationDurability` 本体零改动。launch/terminal/linux 无条目 ⇒ 恒 unproven（反 C6 外推）。

**B.2 前提可追溯性（不改 resolve、不破坏生产调用面）**：证据条目上方代码注释逐字引用前提 P + 证据包路径；`premise.json` 为 P 的单一权威；测试钉住（断言条目三要件真、Premise==""、注释含证据包路径常量）；不需要 additional API。风险：追索性靠注释+证据包而非运行时值——已由 F-8 预置口径，须候选 a 确认。

**B.3 测试更新**：`TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows` 改为分档断言（R/C=proven；launch/terminal/linux=unproven）；`TestResolvePublicationDurabilityFalsifiableMatrix` 不动；`TestAgentRunnerReplayStoreProductionRecordRequestRefusesWindows` 在默认构建**仍绿**（方案 X 下默认构建证据空）；c6slot 构建下新增 `TestP134...FirstDispatchAllowed`。反例优先/缺要件矩阵保持可证伪。

**B.4 c6slot 构建关系（停点 1 a 核心决策，不代裁）**
- **方案 X（推荐）**：证据集初始化放新文件 `agent_runner_replay_store_c6_evidence.go`（`//go:build windows && c6slot`），共享变量保持声明为空+注释更新。默认构建零行为变化（`RecordRequest` 仍拒、现有测试全绿）；`windows && c6slot` 构建才 proven。
- **方案 Y（不推荐）**：共享文件直接接线。风险：默认 Windows 构建走普通记录路径却标 proven，与 B1「平台等级只由生产实现所采用机制的证据决定」脱节 = 假 proven（契约违反面）。
- 与 B1 (ii) 对齐：证据前提 = 「windows && c6slot 构建 + 预建激活 + 进程 kill」即目标部署环境覆盖；若未来发布构建不带 c6slot ⇒ proven 不生效（fail 自洽）。
- **须用户裁定**：生产发布构建后续是否带 `c6slot`（决定 ③ 转真在生产二进制的实际生效面）。

## C. ③ 转 proven 落盘判定与机械可验口径

1. 命令清单（期望输出）：
   - `go test -tags c6slot -count=1 ./internal/adapters/` ⇒ exit 0（TestC6 全量 + 接线新测，含 `R/C proven` 断言输出）；
   - `$env:PROOFRAIL_P134_ROUNDS=5; go test -tags "p134native,c6slot" -count=1 -run TestP134NativeDurabilityMatrix ./internal/adapters/` ⇒ 50 轮 ok=50 void=0；
   - `go build/vet ./...`、`go test -count=1 ./...`（默认构建全绿）、`GOOS=linux go vet ./...`、npm contracts 157；
   - `Get-P134Verdict.ps1` exit 0，per-round verdict 与矩阵机器输出逐行一致；
   - 判据行：c6slot 构建下 `PublicationDurabilityFor("windows","",RecordClassRequestCompletion) == proven`（报告引用测试输出原文）。
2. 结论句式（逐字模板）：「在前提 P（Windows 本机 / NTFS 本卷 / `windows && c6slot` 构建与预建激活 / 进程 kill（页缓存仍在）/ 记录级 ~1 KiB / N=5）下，R/C 记录类 C6 槽发布路径未观测到反例、机制确已执行、装置具备区分力；不构成长期保证、非断电耐久、非跨平台、不覆盖 launch/terminal 类。」
3. 不宣称解锁：③ 真后三前置 = 真/假/真（② 待用户执行腿）⇒ C1 仍拒非 current；门表 s1-exit 零改动（SHA256 基线复算五证据）。
4. ③ 核对清单：证据条目唯一性与三要件/反例位；解析器反例优先分支；launch/terminal/linux 反外推；50 轮 rounds+journal 逐轮复算一致；默认构建零回归（`RecordRequest` 仍拒）；门表哈希恒等。

## D. 停点 1 五项候选

| 项 | 推荐 | 风险标注 |
|---|---|---|
| a 方案 | 方案 X + A7 helper 装置 + 50 轮矩阵 + PS 复算器 + ⑦ 锁定照录（Sol Max 深度档 M 1+2 + Neon 交叉 1 同环，起跑已授权不重开） | 空前提槽追索性（中，靠注释+证据包+测试钉住）；c6slot vs 生产构建脱节（若选 Y 为高，X 已规避）；须用户裁生产发布构建 tag |
| b 双语守恒 | 报告对/台账 P134 段双语镜像；装置脚本注释英文；G6-4/G4b 规避、cjk 词条按需登记 unknown 即停报；numstat 对称 | 低（B3b/P133 先例成熟） |
| c 波及面 | DEV_PLAN P1.9 追加 P134；ADR-061 按需（登记「空前提槽+c6slot 构建绑定」决策）；门表零改动声明 | 低 |
| d 环境 | 本机 kill 矩阵；默认**无提升腿**（TerminateProcess 对子进程、槽创建 MoveFileExW 均无需提权）；探针 0、无 VM/代理 | 低；需用户确认本机可跑 `-tags c6slot` 测试 |
| e 试点轮次 | 非试点、无顺延；N=5 报告/门禁 20 可选；降级臂默认不做（可选项）；〇.5 用户腿仅登记进度不代执行 | 低 |

## E. 波及面与文档同步

- 改动/新增：`agent_runner_replay_store.go`（注释更新）、新 `agent_runner_replay_store_c6_evidence.go`（X）、新 `agent_runner_native_p134_windows_test.go`、`agent_runner_publication_durability_windows_test.go`（分档断言）、新 `tools/p134-rig/` 四脚本、证据包、报告对、台账 P134 段、DEV_PLAN P1.9、ADR-061（按需）、cjk-newwords（按需）。
- 零改动证明对象：准则 v1.99、CONTRACTS（双语）、门表 s1-exit、schemas/fixtures（157）、`tools/gates/**`、P124–P133 报告与证据包、sessbridge。
- G4b/G6-4 规避点：报告禁句（「断电/长期保证/跨平台」）；双语六形状；numstat 对称（报告对+台账对+DEV_PLAN 对）。

## F. 已知风险与可证伪性

1. **空前提槽 vs B1 可追溯**（中）：缓解 = 注释+`premise.json`+测试钉住；可证伪 = 删注释引用即测试红。
2. **c6slot vs 生产构建脱节**（Y 为高/X 规避）：生产构建不带 tag 时 proven 永不生效（fail 自洽）；可证伪 = 默认构建 `RecordRequest` 仍拒（现有测试绿）。
3. **kill 下机制证据区分力**（中）：决定格观察等价（A7 CP4≡CP5），机制证据仅来自轨迹；可证伪 = 篡改 marker 轨迹 ⇒ 复算器拒绝兑现；误读断电 = 报告禁句 grep。
4. **跨平台 CI 执行面**（低）：p134native 不进 CI（A7 先例）；linux 腿 vet 覆盖编译面。
5. **证据包复算自指**（低）：Go 生成 / PS 复算分属不同语言，SHA256SUMS 由 ⑨ 独立复算；「整体重写只能靠外部锚点」如实声明（B3b 教训）。
6. **统计分辨率**：0 丢失 ⇒ 单侧 95% 上界（B3b 口径），句式必须带「该装置与统计分辨率内」。

—— 以上为推荐与风险标注，**停点 1 五项（尤其 a 方案 X/Y、d 提升腿、e 降级臂）待用户裁定，不代裁**。
