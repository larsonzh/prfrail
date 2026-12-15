# P125 S2-GATE-REASSESSMENT · ③ 测试工程师核对报告（只读核对）

- 环节/载体：③ 事实核对 / `prfrail-tester`　模型：`DeepSeek V4.1 Flash (deepseek)`
- 时间：2026-12-15　仓库根：`d:\LZProjects\prfrail`　基线 HEAD = origin/main = `fbfa79f`
- 只读声明：本环节全程只读——未修改任何文件、未执行任何 git 写操作、未发起任何外部/网络调用（探针 0）；下列“实测”均为本地只读命令或磁盘读取（node 复算 / `git diff*` / `read_file`）。
- 核对对象：`docs/validation/s2-gate-reassessment.md`（CN 权威）、`docs/validation/s2-gate-reassessment_EN.md`（EN 镜像）；来源见任务书只读来源清单。

---

## A 切片 meta 与锚点（核对组 1）

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| HEAD = origin/main = `fbfa79f` | `git rev-parse --short HEAD` / `origin/main` | 两者均输出 `fbfa79f`；报告 §meta、§3.4 两处一致 | PASS |
| 准则 v1.96（未升版） | 读 `docs/DELIVERY_DIRECTIVE.md:3` | “版本：v1.96。日期：2026-12-10”；报告 3 处引用一致 | PASS |
| SELFTEST 849/849 | 读 v105 §一 + P124 §16/§23（本环节未重跑 selftest，按源读核对） | v105 §一 表“SELFTEST 849/849”；P124 两腿同值；报告 2 处一致 | PASS |
| 三作用域 baseline `TOTAL_FAIL=0` | 读 `tmp/P125-S2-GATE-REASSESSMENT/gate-baseline-{tree,index,ci}.txt` | 三件均 `TOTAL_FAIL=0`；tree/index `changed=0`，ci `changed=4`；报告 §meta 写“步骤 0 基线 changed=0”（承继方案书 §1.1 措辞） | PASS（Low L-1） |
| 滚动窗口 v103=252 / v104=253 / v105=252 | node 复算 6 件 CHECKLIST 的 LF 计数 | 252/252、253/253、252/252，与 v105 §一 表逐项一致；报告未复述该组数（属 v105 锚点） | PASS |
| ADR max=51 / OB max=160 / DR max=22 / 顺延登记位=33 | node 扫描 ADR_REGISTER、DIRECTIVE、台账、v105 | ADR 最大 `ADR-051`；OB 最大 `OB-160`；台账最大 `DR-22`（DIRECTIVE 内 DR 最大仅 10，DR 登记台账在 `REMAINING_SLICES`）；v105 §一 四读数同值；报告引用“登记位第 33 次不变”3 处 | PASS |
| tmp 顶层含 `P124-S2-SG8-REVALIDATION-2` 与 `P125-S2-GATE-REASSESSMENT` | `Get-ChildItem tmp -Force` | 顶层 = `.gitkeep` / `gates-cache` / `P124-S2-SG8-REVALIDATION-2` / `P125-S2-GATE-REASSESSMENT`；报告 §10/§2 提及一致 | PASS |
| 报告对自身编码 | node 复算 | CN 31332 B / SHA256 前缀 `c26e0bc1911f` / LF 288 / CR 0 / BOM true；EN 38080 B / `3a490feb8bcf` / LF 288 / CR 0 / BOM true | PASS |

---

## B 判定式与结论（核对组 2）

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false（承继 P124 §3） | 对照 `docs/validation/s2-sg8-revalidation-2.md` §3 表 | 报告 §1/§4.1 字面一致；P124 §3 三因子均“不成立”，合取 false | PASS |
| S-G1 维持不通过（P76 §4 / ADR-046 / P121 口径） | 对照 v105 §四 层 1 表 + `docs/ADR_REGISTER.md` ADR-046 + P121 §5 | v105 S-G1 行 =「不通过（Q2=(a) 判据字面）｜P76 §4；ADR-046」；ADR-046 原文含“Q2 = (a) 判据字面（S-G1 判据不满足 ⇒ 不通过）”；P121 §5 判定式 false | PASS |
| 每处建议句标注「建议、待用户裁定、不构成门表更新」 | node 统计精确短语 + 逐节抽查 | 精确短语 18 处；§1 列头、§3/§4/§5 章节总注、§6.3 行尾覆盖；含“建议”但未重复完整短语的非表格行共 12 处，均为标题、章节总注已设的 §3/§4/§5 条目、§4.6 子条「（建议）」短标或 §6.3 只读门表现状引用 | PASS（Low L-2） |
| 重评触发条件逐字引用 P122 §4 | 对照 `docs/validation/s2-pre-reassessment.md` §4 | 报告 §3.4 两条与 P122 §4“维持/重评触发条件/重评所需证据”逐句一致 | PASS |
| 停点 1 裁定转录 a–e | 对照 `tmp/P125-S2-GATE-REASSESSMENT/02-stop1/02-stop1-ruling.md` | §2 五候选与执行段逐项一致（含 a/b/c/d/e 关键限定语） | PASS |

---

## C 代码 / 文档锚点核对（核对组 3）

| 核对项 | 方法 | 实测（磁盘关键行） | 结论 |
|---|---|---|---|
| `internal/console/cli.go:721` 无 Identity 设置的选择面锚 | 读 719–742 | `721: AgentCLI: AgentRunnerCLIOptions{`，块内仅 Executable/Version/VersionArgs/RunArgs/EnvAllow/Timeout/MaxLogBytes，无 `Identity` | PASS |
| `runtime_agent.go:71/:1522/:1660`（P1 透传半面） | 读锚点行 | `71: Identity guard.ProcessIdentitySpec`；`1522: func agentRunnerRunRequest(...)`（`:1535 Identity: copyAgentRunnerProcessIdentity(...)`）；`1660: func agentRunnerProcessConfig(...)`（`:1666` 同深拷贝） | PASS |
| `runtime_agent.go:376/:465` 与 `:380/:499`（Step 6b 冻结先于 Step 8 引擎） | 读锚点行 | `376` 注释“only then may the engine exist…”；`380: if err := agentRunnerFreezeRunPolicy(options, tasks, store); err != nil {`；`465: return RunSummary{}, err`；`499: engine, err := chain.New(ctx, chain.Options{` | PASS |
| `agent_runner_replay_dispatcher.go:50/:56/:212/:222` | 读锚点行 | `50: Identity guard.ProcessIdentitySpec`；`56: func copyAgentRunnerProcessIdentity(...)`；`212: launchRequest := chain.AgentRunnerLaunchRequest{`；`222: Identity: copyAgentRunnerProcessIdentity(dispatcher.Process.Identity)` | PASS |
| `chain/agent_runner_launcher.go:42` | 读锚点行 | `42: Identity guard.ProcessIdentitySpec` | PASS |
| `agent_runner_pinned_cli.go:294/:306` | 读锚点行 | `294: process, err := guard.StartManaged(ctx, guard.ProcessSpec{`；`306: Identity: copyAgentRunnerProcessIdentity(launch.Identity)` | PASS |
| `agent_runner_policy.go:768/:775/:986/:987`（current wrapper） | 读锚点行 | `768: func (... chain *agentRunnerPolicyDomainChain) observeDomain(...)`；`775` 调 `adapters.VerifyManagedAgentCannotWritePolicyDomainHandles(...)`；`986` 定义 `agentRunnerObserveManagedWriteProof`，`987` 同调用（非身份感知入口） | PASS |
| 身份观测域 `:1`“仅声明未接入” | 读 CONTRACTS 相关行 | 声明在 `docs/CONTRACTS.md:235`（域 `...guard-identity:1`）；契约“由后续子片协议先行定义”（:231）。报告 §4.5 在 `agent_runner_policy.go:768…` 之后写“身份观测域 `:1` 仅声明未接入”，易被误读为同一文件的 `:1` 行号（实际 `agent_runner_policy.go:1` 为 `package console`） | PASS（Low L-3） |
| `agent_runner_replay_store.go:382/:386-387` | 读锚点行 | `382: func (store *AgentRunnerReplayStore) RecordRequest(...)`；`386: if store.PublicationDurability() != PublishDurabilityProven {`；`387: return "", fmt.Errorf("%w: request publication", ErrAgentRunnerReplayStoreDurabilityUnproven)` | PASS |
| `agent_runner_replay_store_windows.go:5-8`（文件实际名） | 存在性与行号 | 文件存在（`//go:build windows`）；`5–7`：`replayStorePublicationDurability()` 返回 `PublishDurabilityUnproven` | PASS |
| `internal/guard/process_linux.go:63-69` | 读锚点行 | `63: switch spec.Identity.Kind {`；`64–67` 仅 `""/IdentityCurrent` 且选项检查；`69: return nil, fmt.Errorf("%w: managed identity kind %q is unsupported on this platform", ErrSpawnOwnership, ...)` | PASS |
| `docs/CONTRACTS.md:231`（后续子片协议先行） | 读 231 | 含“身份观测域在契约中独立声明；其接入冻结锚装配与复验由后续子片协议先行定义，当前生产封存与复验仅按四槽域执行” | PASS |
| `docs/CONTRACTS.md:228`（平台范围） | 读 228 | “当前 AgentRunner 产品开发与交付范围仅为 `windows/amd64`…`linux/amd64` 以 Ubuntu 24.04 VM…” | PASS |
| `agent_runner_policy_write_guard_windows.go:654/:807/:836/:848-849` | 读锚点行 | `654: digest := evidence.Digest(managedAgentPolicyWriteProofDomain, ...)`；`807`/`836: before/after, err := evidence.FileIDAt(slot.path)`；`848–849` 观测行拼接（路径 + `"id:" + identity`） | PASS |
| 门表行引用 `docs/validation/s1-exit.md` | grep S-G1/S-G8 | s1-exit.md:52 为“核心任务链与 fail-close 场景｜BLOCKED”，仅含“**S-G1 依据 = AT-23 阶段 1 条件闭合**”字样，无 S-G1 判据句 / 不通过状态；S-G1 判据行在 v105 §四 层 1 表与 ADR-046 | PASS（Low L-4） |

---

## D 七项口径读数与状态（核对组 4）

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| ① host-auth `ai check` 全部读数 | 对照 P124 §4 ① 行 | EXIT=0、ok=true、status=available、requestsUsed=1、DURATION_MS=19985、profileConfigHash=`sha256:a718e384...379a67c`、availability.json SHA256=`251D87BE38A17A11A4A4D39DDDAF89E64931256AE78322DF033E83E648F4FCEE`、597 B、探针 1/20 剩 19——逐项一致 | PASS |
| ① 与 P121 旧读数区分 | 对照 P121 §3 ① | P121 为 DURATION_MS=20821、availability SHA256=`352B04FA…B7945`；报告标注“承继 P124”，未混用旧值 | PASS |
| ② R-1（五键 `PRESENT=False`；`ProofRail` MATCHES=0） | 对照 P124 §4 ② | 一致 | PASS |
| ③–⑦ 结构性不可执行（fail-closed 归因，非通过） | 逐行读报告 §4.2 + 对照 P124 §4 | ③–⑦ 判定列均为“结构性不可执行”，无“通过”字样；② 为 R-1 不可执行 | PASS |
| “通过”措辞抽查 | node 列出全部含“通过”的行 | 20 处命中逐条检视：均为“不通过”“①通过（仅可用性面）”“不冒充通过”“窄替代只登记不判通过”“前提不成立”等，无冒充通过表述 | PASS |
| `ai check` 可用性不表述为 run 级证据 | 读 §3.3/§4.2 | 两处均明写“仅证可用性，不构成 run 级启动/准入/计费证据” | PASS |

---

## E 四反例（核对组 5）

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| ① 守恒 | 对照 P124 §5 ① | 非提升 restricted 2/2 PASS、提升 dedicated（`TestP116AclRehearsalWindows`、`TestManagedPolicyProofRefusedForDedicatedSubjectWindows`）命令包已备且写 UNCOVERED/pending（不写 PASS）、`03-ce/ce1/ce1-restricted-conservation.raw` 路径一致；结构面固化（Step 6b 先于 Step 8 + 未提交 run / permit 0）一致 | PASS |
| ② 身份回归 | 对照 P124 §5 ② | 非提升 30 PASS / 2 提升-only SKIP；`TestStartManagedDedicatedNeverFallsBackWindows` PASS；`TestP123*` 7/7 PASS；提升 A1 双腿 UNCOVERED/pending；`03-ce/ce2/*.raw` 锚一致 | PASS |
| ③ S1 同身份对照 | 对照 P124 §5 ③ | name/handle REFUSED；策略目录与父目录各 5 mutation rights；同实例摘要 `sha256:4185ae84...55694`；跨实例结构性不可行（FileID，ce3-03 根因件，锚 `:654/:807/:836/:848-849` 实测对位）；判据 = 同实例确定性 + 拒因恒同；P114 历史引用加注记；P112 冻结值 `sha256:3bc7b850...7fe5eb` 仅历史记录 | PASS |
| ④ 平台等价 | 对照 P124 §5 ④ | 全 Windows 本机面；无 VM；Linux 仅 `GOOS=linux` vet/build 编译面；引 `docs/CONTRACTS.md:228`（实测行内容相符）；`03-ce/ce4/ce4-platform-check.md` 锚一致 | PASS |

---

## F 推翻条件、解锁路径缺口与候选议题（核对组 6）

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| 推翻条件四条 | 对照 P124 §6 表 | ①不适用 / ②无触发证据 / ③无触发证据 / ④前提不成立；四条均未命中，结论一致 | PASS |
| 解锁路径缺口三项 | 对照 P124 §7 与代码锚 | ①生产选择面（cli.go:721 零值 current；P123 R-2 已接受）；②Step 6b 身份感知观测接入（policy 四锚 current wrapper + CONTRACTS:231 协议先行）；③Windows `RecordRequest` 耐久升级（replay_store:382/:386-387 + windows:5-8 + process_linux:63-69） | PASS |
| 协议先行子片建议名称 | 对照 P124 §7 | `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL` 字面一致，标注建议态、不自行立项 | PASS |
| 候选议题余项 | 对照停点 1 裁定 b、v105 §四/§六 | 脚本手段判定 + Flash 1214 ①⑤ 对照评估，形态“待用户裁定：立片或并入后续治理片”，另列历史沿用的反例③ 口径议题 | PASS |

---

## G 门表零改动证明读数（核对组 7）

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| `docs/validation/s1-exit.md` SHA256/字节/LF | node 复算 | `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC`、10221 B、LF 计数 76、CR 0、BOM true —— 与报告 §6.1 完全一致 | PASS |
| `docs/validation/s1-exit_EN.md` SHA256/字节/LF | node 复算 | `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A`、11792 B、LF 计数 76、CR 0、BOM true —— 与报告 §6.1 完全一致 | PASS |
| 两文件 `git diff` 与 `git diff --cached` 为空 | `git diff -- <两路径>` / `--cached` | 均无输出 | PASS |
| name-only / numstat 不含门表两路径 | `git diff --name-only` / `--numstat` | 仅台账两件（各 17/0），不含 `s1-exit*` | PASS |
| artifacts 声明不含门表两路径 | node 解析 artifacts 围栏 | 未出现 `s1-exit` | PASS |
| 报告 §6.2 引证据件 `05-gates/08-gate-table-zero-change.txt` | `Test-Path` 证据目录 | 目录 `docs/validation/evidence/P125-S2-GATE-REASSESSMENT` 当前不存在（见 L-5） | PASS（Low L-5） |

---

## H 禁止措辞与报告对六形状（核对组 8）

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| 7 条禁止正则 | node 逐行扫描 CN/EN | `/\d{2,}\s*行/`、`/\d{2,}\s*个?\s*文件/`、`/共\s*\d{2,}/`、`/待[^\n]{0,6}回填/`、`/尚未提交/`、`/待同轮授权/`、`/pending the push/` 两文件命中数均为 0 | PASS |
| 六形状 | node 比对 | split 后 289/289；标题级别序列逐行相等（`headings eq true`）；`**` 126/126；`|` 480/480；空行 68/68；反引号 414/414；空行位置失配 0 | PASS |
| 编码/行尾 | node 复算 | 两文件均 UTF-8 BOM + LF，CR 0 | PASS |

---

## I artifacts 围栏格式（核对组 9）

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| 每行 `<路径>` + TAB + `repo` | node 正则 `^[^\t]+\trepo$` 判定围栏内全部条目 | CN/EN 各 21 条，全部匹配；空格替代 TAB 的行 0 | PASS |
| CN/EN 围栏一致性 | 序列比较 | 两文件条目序列逐条相同（`identical true`） | PASS |

---

## J 未执行项 fail-closed 归因覆盖性（核对组 10）

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| ②–⑦ 无“通过”措辞 | 逐行读 §4.2 + “通过”命中检视 | ② 写“R-1 不可执行”；③–⑦ 写“结构性不可执行”；无冒充通过 | PASS |
| 提升 dedicated 双腿写 UNCOVERED/pending | 读 §1/§4.3 | §1“提升 dedicated 双腿 UNCOVERED/pending”；§4.3 反例①/② 均标 UNCOVERED/pending，未写 PASS | PASS |
| 判定式三因子均“不成立” | 读 §4.1 | P1/P2/P3 结论列均为“不成立”，合取 false，建议维持 blocked | PASS |

---

## 发现汇总

FAIL（Medium+）：无。

Low 备注（不改变 PASS 结论）：

| 编号 | 等级 | 位置 | 说明 |
|---|---|---|---|
| L-1 | Low | §meta / 方案书 §1.1 | “步骤 0 基线 changed=0”对 tree/index 成立；ci 作用域步骤 0 基线实测 `changed=4`（`gate-baseline-ci.txt:1`），属继承措辞的窄化表述，建议后续成文写成“tree/index changed=0、ci changed=4” |
| L-2 | Low | §4.6 子条 | 子条以「范围（建议）」等短标承接章节头全文标注，未逐条重复完整短语；抽查无裸建议句，章节总注已覆盖 |
| L-3 | Low | §4.5 ② 行 | “身份观测域 `:1` 仅声明未接入”紧邻 `agent_runner_policy.go:768/:775/:986/:987` 书写，易误读为该文件 `:1` 行号；实测该域声明在 `docs/CONTRACTS.md:235`，`agent_runner_policy.go:1` 为 `package console` |
| L-4 | Low | §3.1 ① / §6.3 | 将 `s1-exit.md` 与 v105 §四 并列称为“门表行”；实测 s1-exit.md:52 仅含“S-G1 依据 = AT-23 阶段 1 条件闭合”字样，S-G1 判据句与“不通过”状态位于 v105 §四 层 1 表与 ADR-046（报告已声明“行号锚仅作定位提示，以磁盘原文为准”） |
| L-5 | Low | §6.2 / §9 / §13 | 证据包目录与 §6.2 所引证据件、`docs/DEV_PLAN{,_EN}.md` P125 条目、台账 §P125 完成记录侧当前均未落盘（台账 P125 段仍为“起跑”态）；属成稿时点的前置声明，⑨ 终值与证据件落地后应回读核对 |

## ③ 对证据包 / 门禁的补充说明

1. 本环节全部实测为本地只读；未重跑 `gate.js --selftest` 与三作用域门禁（避免任何写入面），SELFTEST 与门禁读数以 v105 §一、P124 §16/§23 为源读参照；报告 §9 的 ⑨ 终值属时点读数，留 ⑨ 实测确认。
2. 报告 §6 门表零改动三件可现地复算的证据（两文件 SHA256/字节/LF、两路径 diff 与 cached diff 为空、name-only/numstat 不含）已全部核实通过，读数与 P122 §8 参照值一致。
3. 报告对六形状与 artifacts 围栏（21 条，全 TAB 分隔，CN=EN 逐条相同）符合 G3(a)/G7-b 的机械判据；未命中任何禁止措辞。
4. 建议 ⑧b 前复读一次 §13 artifacts 与实际落地目录清单（MANIFEST.md / SHA256SUMS.txt 同轮重算），并顺带处置 L-1、L-3、L-4 三处表述精度（均为定位提示级，不影响判定结论）。

TEST: DONE