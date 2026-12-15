# P125 S2-GATE-REASSESSMENT · ⑤ 预审 r1

- **角色/载体**：⑤ 预审 · `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（1+1 第 1 读）
- **日期**：2026-12-16
- **审查对象**：CN 权威 `docs/validation/s2-gate-reassessment.md`、EN 镜像 `docs/validation/s2-gate-reassessment_EN.md`、证据包 `docs/validation/evidence/P125-S2-GATE-REASSESSMENT/`（当前 7 件 payload：00-briefing / input-list / freedom-list / 01-plan / 02-stop1 ×2 / 03-verify）
- **对照判据输入**：`tmp/P125-S2-GATE-REASSESSMENT/01-plan/01-reassessment-plan.md`、`tmp/P125-S2-GATE-REASSESSMENT/02-stop1/02-stop1-ruling.md`、P124/P122/P121 报告、P108 §4.2/§4.3、P114 方案书 §4/§5、`docs/t027/CHECKLIST_v105.md`、`docs/validation/s1-exit.md`、`docs/DELIVERY_DIRECTIVE.md`、`docs/ADR_REGISTER.md`
- **只读声明**：本环节未修改任何文件、未执行任何 git 写操作、探针 0；全部结论附本人磁盘/终端实测读数，不凭报告自述。

## Section A 范围

- 审查报告对 §1–§14 全文与证据包 7 件 payload 的迁移保真。
- 逐项核验本片硬约束：零实现/零契约/零门表/零准则/零 schema/零 S-G 断言改写；停点 1 裁定 a/b/c 的结论形态、七项口径、四反例、推翻条件、缺口与子片建议、候选议题余项；事实读数（S-G1 依据链、S-G8 判定式、七项读数、门表机械读数）；门禁口径（G3(a) 六形状 / G4a / G4b / G6-4 / G2 / G7-b / G7-f / G7-g）。
- 不做句级翻译质量审查（该职责属 ⑥ / GLM batch2 / ⑦）。

## Section B 发现

| 编号 | 严重度 | 位置 | 问题 | 建议修法 |
|---|---|---|---|---|
| F-1 | Low | §3.1 依据链 ①、§6.3 S-G1/S-G8 行 | 将 `docs/validation/s1-exit.md` 称为含 S-G1/S-G8 判据句与状态的「门表行」。磁盘实测：`s1-exit.md` §14 门表行名为「核心任务链与 fail-close 场景｜BLOCKED」，仅含「S-G1 依据 = AT-23 阶段 1 条件闭合」字样；该文件自述「本文件不引入该编号，亦不建立其与门表行名的映射」。S-G1/S-G8 判据句与「不通过/blocked」状态实际位于 `CHECKLIST_v105.md` §四 层 1 表（与 ADR-046、p57 §4.2）。③ L-4 已指出，报告保留原措辞。 | 将主锚改为「v105 §四 层 1 表（只读）」与 ADR-046，`s1-exit.md` 仅作零改动范围与「S-G1 依据 = AT-23 阶段 1 条件闭合」字样出处；或在该处加一行归属注记。不影响门表零改动证明本身。 |
| F-2 | Low | §6.2 件 2/3、§9、§14 | §6.2 引用 `05-gates/08-gate-table-zero-change.txt`，§9 引 ⑨ 终值与 `09-gate-readings.txt`，§14 transcript 偏移——当前 `04-reviews/`、`05-gates/`、`06-glm/` 均为 0 件，均属前向引用。与 §13 注记（以 ⑧a 迁入后清单为准）自洽，但属「未落盘即引用」。 | 保持 §13 注记不变；⑧b 回读时必须逐件核对实际目录清单、MANIFEST/SHA256SUMS 同轮重算，并将本发现的销项写入 ⑧b 记录。 |
| F-3 | Low | §4.6 子条 | 子条以「范围（建议）」等短标承接章节头全文标注，未逐条重复完整短语（③ L-2 同口径）。 | 可接受（章节总注已覆盖，无裸建议句）；如 ⑧b 有余量可在子条首行补一句完整标注。 |

无 Critical/High/Medium。

## Section C 证据与推理（逐项核验结论，附锚）

1. **门表零改动（裁定 a 硬要求）**：本人实测 `Get-FileHash`：`s1-exit.md` SHA256 `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC`、字节 10221、LF 计数 76、CR 0、BOM true；`s1-exit_EN.md` `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A`、字节 11792、LF 计数 76、CR 0、BOM true。与报告 §6.1、P122 §8 参照值三方一致（P122 §8 原文见 `s2-pre-reassessment.md` 第 141/142 条）。`git status --porcelain` 对门表/`CONTRACTS{,_EN}.md`/`DELIVERY_DIRECTIVE{,_EN}.md` 输出为空；sessbridge 根 porcelain 0 条。裁定 a「diff 为空」机械证据成立。
2. **停点 1 裁定转录**：§2 a–e 五行 + 执行段与 `02-stop1/02-stop1-ruling.md` 逐项一致（含 a 的「每处建议句显式标注 + diff 为空 + 不自行解锁」、b 的七项口径/四反例全量/推翻四条/缺口三项/候选议题形态/反例① 不重测/反例③ P124 裁定 b、c 的必改 7 类 + 台账不重复新增段、d/e 全采）。
3. **S-G1（§3）**：v105 §四 层 1 表 S-G1 行 =「CLI 可真实启动经准入的 AI 候选并计费｜不通过（Q2=(a) 判据字面）｜P76 §4；ADR-046」——磁盘逐字核对成立；ADR-046 登记原文含「Q2 = (a) 判据字面（S-G1 判据不满足 ⇒ 不通过）」。§3.4 触发条件逐字对应 P122 §4（真实 dispatch permit 认领/R 发布/launch-intent→identity + completed 与计费记录）；当前基线 `fbfa79f` 无 permit 认领、无 run 目录（P124 §4 承继 + 本片 porcelain 无 run 相关变更）。「不附加 PARTIAL 类状态词」与 ADR-046 先例一致。
4. **S-G8（§4）**：判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false 与 P124 §3 一致。七项口径读数与 P124 §4 四列表逐项一致：① EXIT=0、ok=true、status=available、requestsUsed=1、DURATION_MS=19985、profileConfigHash `sha256:a718e384...379a67c`、availability.json SHA256 `251D87BE38A17A11A4A4D39DDDAF89E64931256AE78322DF033E83E648F4FCEE`、597 B、探针 1/20 剩 19（且未混用 P121 旧读数 DURATION_MS=20821/`352B04FA…B7945`）；② R-1 五键 `PRESENT=False`、`ProofRail` MATCHES=0；③–⑦ 判定列均为「结构性不可执行（fail-closed）」，全文含「通过」的 20 处命中均属否定/限定语境（③ 逐条检视）。
5. **四反例与推翻条件**：§4.3 与 P124 §5 一致——① 提升 dedicated 双腿 UNCOVERED/pending 并引用 P124 §5/§17 口径、不重测、不写 PASS；② 非提升 30 PASS/2 提升-only SKIP、P123 7/7；③ 判据 = 同实例确定性（`sha256:4185ae84...55694`）+ 拒因恒同，P114 原文仅历史引用加注记，P112 冻结值 `sha256:3bc7b850...7fe5eb` 仅历史记录；④ 全 Windows 本机面、引 `CONTRACTS.md:228`。§4.4 四条与 P124 §6 一致、均未命中。P124 §17 保留规则（`tmp/P124-S2-SG8-REVALIDATION-2` 原样保留）磁盘实测成立。
6. **缺口与子片建议**：缺口三项（生产选择面 / Step 6b 身份感知观测接入 / Windows `RecordRequest` 耐久升级）与 P124 §7 一致；子片名 `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL` 字面一致、建议态、不自行立项；§5 候选议题余项（脚本手段判定 / Flash 1214 ①⑤ 对照评估，形态「待用户裁定：立片或并入后续治理片」）+ 反例③ 历史沿用行与裁定 b 完全对应。
7. **代码锚逐锚实读（磁盘为准）**：`cli.go:721` 为 `AgentCLI: AgentRunnerCLIOptions{` 块内无 `Identity`；`agent_runner_policy.go:768/:775/:986/:987` 均走 `VerifyManagedAgentCannotWritePolicyDomainHandles`（current wrapper）；`agent_runner_replay_store.go:382/:386/:387` 耐久门拒绝；`agent_runner_replay_store_windows.go:5-7` 返 `PublishDurabilityUnproven`；`process_linux.go:63/:69` 非 current 拒绝；`runtime_agent.go:380` 冻结调用先于 `:499` `chain.New` 引擎（P121 锚 `:376/:465` 漂移如实并列）；`:71/:1522/:1660`、`agent_runner_replay_dispatcher.go:50/:56/:212/:222`、`agent_runner_launcher.go:42`、`agent_runner_pinned_cli.go:294/:306` 透传半面；`agent_runner_policy_write_guard_windows.go:654/:807/:836/:848-849` FileID 根因；`CONTRACTS.md:228/:231/:235`（VM 等价句 / 协议先行句 / 身份观测域 `:1` 声明）全部对位。与③核对组 3 结论一致。
8. **门禁口径**：G3(a) 六形状本人实测——行数 289/289、标题 29/29（行号逐行一致）、`**` 126/126、`|` 480/480、空行 68/68；G4a 报告对与证据包 7 件 .md 全 BOM+LF、CR 0；G4b 按正确判据（新件 CJK 字集 − 1767 个已跟踪 .md 语料字集 − 白名单 105 字）= 0，与报告 §9 `unknown=[]` 一致；G6-4 两文件 `\d{2,}\s*行` 命中 0；G2 占位符 0；G7-b artifacts 围栏 21 条全 `<路径>`+TAB+`repo`、CN=EN 序列逐条相同；G7-g §14 ③ 派单行在。
9. **证据包迁移保真**：`01-plan/01-reassessment-plan.md` 与 `03-verify/03-tester-report.md` 与 tmp 源件逐字节相同；其余 5 件去 BOM/归一化后内容相同（差异仅 tmp CRLF → 证据包 BOM+LF 的编码转换，符合 G4a）。
10. **基线与环境**：终端实测 HEAD = origin/main = `fbfa79f`；准则头部 v1.96；ADR-044/045/046/049/051 登记内容与引用一致；v105 §四「下一项 = S2 前重评（S-G1 / S-G8）」点名即本片落地；台账 `REMAINING_SLICES{,_EN}.md` 各 +17 条且无重复新增段（裁定 c 遵守）；porcelain 仅台账两件修改 + 报告对/证据包未跟踪——与「停于 ⑩ 未提交」一致。
11. **① → ④ 各节要求覆盖核查**：§1 结论摘要覆盖 8 项（切片性质 / S-G1 / S-G8 / 门表处置 / 缺口与子片建议 / 候选议题余项 / 环境探针 / 停点 1 与收口）；§2 停点裁定 a–e + 执行段；§3 S-G1 四小节（建议结论+依据链五条 / 三因子 / 现状读数 / 触发条件）逐项对应方案书 §2.1/§3.2.8；§4 S-G8 六小节（判定式 / 七项四列 / 四反例 / 推翻四条 / 缺口三项 / 子片建议）逐项对应方案书 §3.2.1–§3.2.7。均无缺节。

## Section D 可证伪性审计

- 本报告全部判定句均为建议态（精确短语 18 处，③ 统计 + 本人抽查 §3.1/§3.4/§4.4），并附可复核读数（哈希/字节/LF 计数/磁盘锚/机械证据），无凭自述当证据。
- 「重评触发条件仍未发生」可证伪：出现 permit 认领、R 发布、launch-intent→identity、completed 或计费记录任一即被推翻；当前基线 porcelain 与 run 目录实测均无。
- 判定式 false 可由磁盘锚（`cli.go:721`、policy 四锚、耐久门、`process_linux.go`）逐项复算；七项口径 ②–⑦ 无任何「通过」等效措辞，fail-closed 归因不可冒充。
- 门表零改动由三方一致的 SHA256 + 空 diff + name-only/numstat 不含双路径构成，可随时复验。

## Section E 无法验证与推翻条件

- **⑨ 时点终值未发生**：SELFTEST 849/849、三作用域 `TOTAL_FAIL=0`、`go build/vet/test` 全绿、npm contracts 157、numstat 对称、G7-f ⑥ 转录围栏、G8-a/G8-b MANIFEST/SHA256SUMS 同轮重算——本环节（⑤ 预审）时点尚未产生，留 ⑧b/⑨ 回读复核（报告已作前向声明，见 F-2）。本人未重跑 `gate.js --selftest` 与三作用域门禁（避免写入面），SELFTEST 以 v105 §一 / P124 §16/§23 源读为准。
- **提升 dedicated 双腿 UNCOVERED/pending**：引用 P124 §5/§17 口径不重测（裁定 b）。其回传结果构成反例①/② 的推翻条件——若回传 FAIL，需重新评估该两面。
- **EN 镜像**：本环节验证到六形状机械等价级，句级翻译质量由 ⑥ / GLM batch2 / ⑦ 覆盖。
- **探针 0**：本片无外部真实调用，本环节与 ③ 的全部读数均为本地只读命令/磁盘读取。

PRE-REVIEW: PASS WITH FIXES
