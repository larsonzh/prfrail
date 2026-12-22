# freedom-list（P134 S2-DURABILITY-EVIDENCE-PRODUCTION 执行自由度清单）

> 依据：准则 §1.7 执行自由度与升级边界。本清单在步骤 0 落盘（`docs/validation/evidence/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/`，⑧c 前只增不删），逐条标注是否 in-bounds。

| 编号 | 自由度 | 使用方式 | 是否 in-bounds |
|---|---|---|---|
| F-1 | 步骤 0 三件落盘物的写法 | 沿用 P132 / P133 先例（00-briefing / input-list / freedom-list），落在证据包目录；00-briefing 逐字落原起跑消息 | in-bounds（§13.1 步骤 0） |
| F-2 | 台账 P134 段的字段粒度 | 沿用 P133 段全字段（标识 / 状态 / 类型规模风险 / 目标 / 授权四要素 / 停点 1 / 步骤与产出 / 文档同步 / 编码纪律 / 执行要点 / 额度口径披露 / 起跑条件 / 分级 / 探针额度 / 执行自由度清单落盘路径 / R/D 基线 / 临时件落点声明）+ 完成记录由 ⑧b 回填 | in-bounds（台账既有形态） |
| F-3 | 机械性文件编写手段 | 编码 / 行尾归一（BOM+LF）、锚点断言与台账模板回写用原子化机械脚本完成，脚本置 `tmp/` 并在 ⑧c 前清除 | in-bounds（机械变换按工具处理） |
| F-4 | ① 方案书的呈现粒度 | 覆盖实现方案三子面（耐久证据生产装置与矩阵规模 / 解析器接线形态 / ③ 转 proven 判定与机械可验口径），并对停点 1 五项候选给推荐 + 风险标注，不自行裁定 | in-bounds（§1.7.5 停点 1 真实停点；待用户裁定） |
| F-5 | 证据生产装置形态 | 在 A7 先例形态（前提 P + kill 矩阵 + 允许集 + 五条件）内选择真进程 kill 注入装置（Windows 本机、C6 五阶段切点、R/C 两类各 N=5、允许集可逐轮复算、机制证据、区分力门、全局不变量、journal 全链）；机制选点与装置实现由停点 1 a 裁定 | 待停点 1 裁定（候选 a） |
| F-6 | 解析器接线形态 | 只填充 `publicationDurabilityProductionEvidence`（严格平台 / 前提 / 记录类匹配）；不改 `resolvePublicationDurability` 判定逻辑本体；反 C6 外推（launch / terminal 恒 `unproven`）；B1 允许集可逐轮复算 + 无归属反例 | 待停点 1 裁定（候选 a） |
| F-7 | ③ 转 proven 落盘判定 | 机械可验 = `PublicationDurabilityFor("windows", "", RecordClassRequestCompletion) == proven`；不自行宣称解锁（③ 真后三前置 = 真 / 假 / 真，C1 仍拒非 current） | 待停点 1 裁定（候选 a） |
| F-8 | 前提 P 与空前提槽的对应 | 以生产调用面 `PublicationDurabilityFor(runtime.GOOS, "", 类)` 的空字符串前提为单位槽，同时在证据与代码注释中显式定义前提 P；不得把结论改写为无前提平台级结论 | 待停点 1 裁定（候选 a） |
| F-9 | 证据锚与既有读数 | 只读引用既有证据（P114 / P121 / P124 / P126 / P127 / P131 / P132 / P133），不新做外部探针；kill 矩阵本机执行（A7 先例） | in-bounds（起跑消息三 / 六） |
| F-10 | 波及面与文档同步 | 报告对 + 证据包 + 台账 + DEV_PLAN P1.9 + ADR 按需（ADR-061）+ cjk-newwords（按需）；零契约、零 schema、零准则（v1.99 不动）、零门表、零 fixtures（157）、零 `tools/gates/**` 判据本体 | in-bounds（起跑消息七） |
| F-11 | 临时件与 Git 纪律 | 临时件仅 `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/`（⑧c 前只增不删）；不 commit / push，停于 ⑩ 报「2 commit + 2 push」授权，仅 origin SSH、绝不 gitee | in-bounds（§1.5.1 / 起跑消息八 / 九） |
| F-12 | 模型与审查链 | 起跑已一次性定死（主控 Flash Max、①⑤ V4 Pro 1+1、②③⑧ Flash 实派、⑥ MAI ≤3、盲审必抽 1、⑦ Sol Max 1+2 + Neon 交叉 1、GLM ×3），全程不升档、不加轮 | in-bounds（起跑消息二 / 八） |
| F-13 | 试点建议 | 本片非试点、无顺延；由用户停点 1 e 确认 | 待停点 1 裁定（候选 e） |
| F-14 | 探针与环境 | 探针 0；Windows 本机、不开 VM / 代理；提升腿默认无（由停点 1 d 裁定）；〇.5 用户执行腿仅登记进度、不代执行 | 待停点 1 裁定（候选 d） |
| F-15 | 停点 1 等待纪律 | 停点 1 必须等用户真实裁定；任何自动回复不构成裁定（P131 D-1 教训，§1.7.5 代裁禁令） | in-bounds（起跑消息〇 / 八） |
| F-16 | 停点 1 后的执行范围 | 按停点 1 裁定执行 ②→⑩ 无人值守；门表零改动、不宣称解锁；若发现需改准则 / CONTRACTS / schemas / fixtures / `tools/gates/**` ⇒ 即刻停报 | in-bounds（起跑消息六 / 八） |
| F-17 | 〇.5 用户执行腿承接 | 仅如实登记进度（完成 / 未完成 / 用户执行中）；不代执行、不代裁；失败按 R-1 / fail-closed 口径记录 | in-bounds（起跑消息〇.5 / 六） |

## 行使记录（⑥ 后 / ⑦ 前，2026-12-21）

- F-3：编码/行尾归一、锚点断言与台账/证据模板回写均以 `tmp/` 下原子脚本完成；脚本随 ⑧c 清理。
- F-4 / F-5：① 方案书由 `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 读产出，覆盖证据生产装置与矩阵规模（A7 五条件）、解析器接线形态、③ 转真判定；停点 1 五项候选由主控整理并交用户真实裁定。
- F-5 / F-6：按用户裁定落方案 X（`windows && c6slot` 构建标签文件填充 1 条 `{windows, "", R-C}` 证据；共享声明默认空；`resolvePublicationDurability` 零改动；反外推 launch/terminal/linux）。⑥ r1 MEDIUM 后追加「store 级 proven 绑定成功 PrebuildReplaySlots / slotsActive」激活门（仅 c6slot 构建；默认 Windows/Unix 行为不变）。
- F-6：证据生产装置 = A7 helper 真进程 kill 模式（子进程写 marker 后阻塞、父进程 `Process.Kill`、重开 `PrebuildReplaySlots` 核验 + `State`/`inspectReplaySlot` 分类）；50 轮 = R/C × 5 阶段 × N=5；区分力门负 20/20 丢失、正 10/10 存活；journal 50 行 hash chain；`tools/p134-rig/` 4 脚本（PS5.1/pwsh7 双通过；`Get-P134Verdict` 独立复算；`Test-P134Rig` checks=17 failures=0）；未新增生产接缝（复用 `replayStorePublishStageHook` 测试件钩子）。
- F-8：空前提槽可追溯性以 `premise.json` 为单一权威 + 证据源文件注释/常量 `p134EvidenceBundlePath` + `TestP134C6EvidenceSourceTraceability` 逐 token 钉住实现。
- F-10：波及面限定在 `internal/adapters/**`、`internal/console/**`（仅构建分档测试与一处注释）、`tools/p134-rig/**`、台账 P134 段；DEV_PLAN P1.9 / ADR-061 / 报告对 / 证据包由 ⑧a 落盘；零 CONTRACTS/准则/门表/schemas/fixtures/`tools/gates/**` 改动。
- F-11 / F-15：停点 1 等用户真实裁定后才进入 ②→⑩；临时件仅 `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/`（⑧c 清理）；未 commit/push。
- F-13 / F-14 / F-17：非试点、无顺延；Windows 本机无提升腿、探针 0；〇.5 用户执行腿仅登记进度（未完成）。
- 未越界执行自由度：未改契约/门表/准则/schemas/fixtures/`tools/gates/**`；未在发布构建启用 c6slot；未自行加轮。

## 行使记录（停点后用户裁定 / fix6 后，2026-12-21/22）

- F-10 / F-16（用户 2026-12-21 停止态裁定驱动）：`docs/DELIVERY_DIRECTIVE{,_EN}.md` 仅按用户裁定增 OB-165 行与「同类额度例外处置记录」P134 行（§1.7.4 五要素 / §7.8.5 五字段 / 不得作先例 / §7.5 修订片候选义务），规则正文与版本号（v1.99）零改动；`docs/t027/REMAINING_SLICES{,_EN}.md` P134 段增停点裁定与违规登记行（D = 1）。
- F-3 / F-11：Fix6 类级整扫（类 A 删除/替换安全、类 B 复算真值、类 C 路径判定、LOW 头注释）+ 协调者后补：`Move-P134StagingIntoPlace` 有界重试（保持非覆盖）、IDE 告警清理（gopls 本地 tag 增 `p134native`、默认/c6slot 测试双变体编译 + 运行时 skip、`replayStoreC6SlotBuild` 运行时标志合并初始耐久函数）、dead-code 清理（`$rollbackNeeded`/陈旧诊断刷新）；行为默认构建与 c6slot 构建不变，双变体测试与 rig 双 shell 复跑通过。
- F-17 / 〇.5：用户腿仍未完成（BYOK secret 腿、提升态 ACL/准入证明腿、`Set-P133AdmissionState -Set`），仅登记进度、不代执行。

## 行使记录（r4 后用户裁定 / fix7，2026-12-22）

- 〇 登记：OB-165 接受为记录态登记（不计 D）；`docs/DELIVERY_DIRECTIVE{,_EN}.md` 记录态追加 OB-166 行 + 「同类额度例外处置记录」P134 r5 行（+2 行/文件；规则正文与版本号 v1.99 零改动）；`docs/t027/REMAINING_SLICES{,_EN}.md` P134 段登记 r4 裁定、方案 A′、D-2（本片 D 累计 = 2：D-1 v114、D-2 %TEMP% 诊断残留）与 R/D 基线更新。
- F-5 / F-16，方案 A′ fix7：`New-P134Evidence.ps1` 删除 `-Replace` 与回滚重命名分支（含 `P134BoundDirectory` / rename / delete-on-close 辅助与白名单函数），仅支持干净 `-Out`、任何预存在目标一律拒绝；归档更新 = 操作员显式删除后重跑；单写者纪律文档化。
- F-3：M1 默认构建测试按 build tag 分文件并显式断言 unproven（`windows && !c6slot` / `!windows || !c6slot`，禁以被测结果 `t.Skip`）；M2 卷探测测试加独立 kernel32 卷类型探针，非固定 NTFS 显式 SKIP（本机 NTFS 未触发，登记为可跳过路径）；L1 `Get-P134Verdict.ps1` 按声明清单逐件校验 `verifier/` 原始输出（`invoke-matrix.stdout.txt` / `stderr.txt` / `exit.txt`，exit 行 `rounds=` 按 `roundsPerCell` 校验）；L2 整数读取范围收紧为 Int32，超宽整数给结构化越界失败。
- F-11：fix7 仅改 `tools/p134-rig/**`、`internal/adapters/**`、`internal/console/**` 测试与准则/台账记录态；未 commit/push；临时件仅 `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/`。
- F-17 / 〇.5：用户腿仍未完成（仅登记进度）。

## 行使记录（r5 后用户裁定 / fix8，2026-12-22）

- 〇 登记：`docs/ADR_REGISTER{,_EN}.md` 增 ADR-061（② 位临时升 `DeepSeek V4 Pro`，仅 fix8 三项；§1.7.4 五要素；升级非降级、不占 Copilot 预算、不得作先例；ADR max 60→61）；`docs/DELIVERY_DIRECTIVE{,_EN}.md` OB-166 结论行回填 r5 `FINAL REVIEW: FINDINGS`；`docs/t027/REMAINING_SLICES{,_EN}.md` P134 段登记 r5 裁定 / 方案 C′+ / fix8 范围与收尾口径。
- F-12（用户 2026-12-22 裁定方案 C′+）：② `prfrail-implementer` 临时升 `DeepSeek V4 Pro (deepseek)` 执行 fix8（仅本片本轮，ADR-061）；fix8 仅三项：M1 归档入口检查 `$args` / `UnboundArguments` 拒绝任何开关参数 + 静态移除面令牌扩展至 15 项 + 全新目标 `-Replace`/未知开关反例；M2 残留扫描改 `Get-P134RecursiveItems` 全树递归（不跟随 reparse point）+ 嵌套 staging 检出反例；L1 verifier stdout/exit 读取 try/catch 结构化摘要 + 文件独占锁反例；fix8 后 ② 恢复白名单口径。
- F-11 / F-16：fix8 仅改 `tools/p134-rig/{New-P134Evidence,Get-P134Verdict,Test-P134Rig}.ps1`；未改 Go/契约/门表/schemas/fixtures/`tools/gates/**`；未 commit/push。
- F-17 / 〇.5：用户腿仍未完成（仅登记进度）。
