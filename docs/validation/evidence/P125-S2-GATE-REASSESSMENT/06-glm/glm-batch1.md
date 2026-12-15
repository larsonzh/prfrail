# P125 S2-GATE-REASSESSMENT · GLM 批量辅助 1（判据链与证据锚核对）

## 元信息

| 项 | 值 |
|---|---|
| 角色 | `deep-reasoner`（GLM 批量辅助 1：判据链与证据锚核对） |
| 模型 | `GLM-5.3-Flash (glm)` |
| 日期 | 2026-12-16 |
| 只读声明 | 本批零文件修改、零提交、零推送；仅读取与只读机械命令（哈希/LF 计数/git rev-parse/文件存在性） |
| 探针 | **0**（无任何外部真实调用；额度 20 未动用） |
| 输入 | P125 报告对（`s2-gate-reassessment{,_EN}.md`）§3/§4/§5/§6；指定只读基线 8 份；代码锚抽查；P124 证据包锚件 |

## 核对表

| # | 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|---|
| 1 | EN 镜像 §3（S-G1）/§4（S-G8，§4.1–§4.6）/§5 与 CN 对应 | 逐节对读 | EN §3.1–§3.4、§4.1–§4.6、§5 全部在位，判定句、锚列、建议句标注与 CN 逐句等价 | 一致 |
| 2 | 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false | 对读 P114 §4（判定式定义）→ P121 §1/§5 → P122 §3 → P124 §1/§3 → P125 §4.1 | 五处同式同值 false；P125 §4.1 因子名用 P114 §4 原名（P1 enforcement 真实接入落地 / P2 S1 同身份恒拒解除实证 / P3 七项验收口径），非 P121/P122 简称，更贴源 | 一致 |
| 3 | 七项口径 ① 读数（EXIT=0 / ok=true / status=available / requestsUsed=1 / DURATION_MS=19985 / profileConfigHash `sha256:a718e384...379a67c` / availability SHA256 `251D87BE...F4FCEE` / 597 B / 探针 1/20 剩 19） | 对读 P124 §4 ① 行 + 终端机械核验证据包 `03-run/availability.json` | 全部读数与 P124 §4 ① 逐字一致；磁盘实测 SHA256=`251D87BE38A17A11A4A4D39DDDAF89E64931256AE78322DF033E83E648F4FCEE`、597 B，精确命中；profileConfigHash「与 P112 C1-r2/P121 一致」表述仅绑定哈希字段（P121 同哈希、DURATION_MS 与 availability 哈希为各片独立实测，P125 未作跨片恒等声称），无误配。「探针 1/20」系承继 P124 实测（本片探针 0，§1/§8 已分列），归属由表头「承继 P124 §4」+锚列双重锚定 | 一致 |
| 4 | 七项口径 ② = R-1（五键全 `PRESENT=False`；`ProofRail` MATCHES=0） | 对读 P124 §4 ② / P121 §3 ② + 锚件存在性 | 判定与读数一致（P121 措辞为「凭据目标 0」，实质同）；锚件 `03-byok/00-byok-credential-recheck.txt` 在位；「不以可用性替代禁闭结论」口径保留 | 一致 |
| 5 | 七项口径 ③–⑦ 结构性不可执行（fail-closed，不写作通过） | 对读 P124 §4 ③–⑦ + P108 §4.3 七项口径原文 | ③–⑦ 判定词、归因（Step 6b 冻结先于引擎 / 无 run 无产物 / 无 `usage.json` / 无真实 argv / KL-4 未观测）逐项同源；P108 §4.3 七行（host-auth 可用性→负例注入）实质对应，③–⑦ 行名沿 P124（如「否定三例」vs P108「负例注入」），三类负例实质一致，属命名继承非错引 | 一致 |
| 6 | 四反例（① 提升 dedicated UNCOVERED/pending 等） | 对读 P124 §5 + §17 + §9 提升腿行；P114 §4 反例集 | CE1–CE4 判定、测试名（`TestP116AclRehearsalWindows` / `TestManagedPolicyProofRefusedForDedicatedSubjectWindows` / `TestStartManagedDedicatedNeverFallsBackWindows`）、`03-ce/ce1` raw 件、`05-elevated/run-elevated.ps1` 锚均同源；提升面统一写 UNCOVERED/pending、不写 PASS，且「引用 P124 §5/§17 口径」经核属实（§17 保留优先规则 + §9「不写成 PASS」行）；P121 历史提升 PASS 未被冒充为本片实测 | 一致 |
| 7 | 反例③ 口径（P124 裁定 b：同实例确定性 + 拒因恒同；P114 历史引用加注记） | 对读 P124 停点 1 裁定 b / §5 ③ / ce3-03 根因链 + 代码锚 | 判据句逐字同源；同实例 `sha256:4185ae84...55694`、P112 冻结值 `sha256:3bc7b850...7fe5eb`「仅历史记录」注记在位；「观测行含 FileID」经代码实证：`agent_runner_policy_write_guard_windows.go:807/:836`（`FileIDAt` 读取）+ `:848-849`（观测行 `id:` 字段拼入 FileID）+ `:654`（观测行串入摘要），四锚全部命中 | 一致 |
| 8 | 推翻条件四条（P114 §4） | 对读 P114 §4 原句 + P124 §6 | 四条条件文字与 P114 §4 逐条对应（含②「仍判定…却返回 nil」的语义保留）；核查结论（不适用 / 无触发证据 / 前提不成立）逐条承继 P124 §6；「四条均未命中」结论成立 | 一致 |
| 9 | 缺口三项与协议先行子片建议 | 对读 P124 §7 + 契约/代码锚机械定位 | 缺口①②③ 事实句与锚同源；`docs/CONTRACTS.md:231`（接入由后续子片协议先行定义）、`:235`（身份观测域独立声明）、`:228`（平台等价条款）行号精确命中；代码锚 `cli.go:721`（`AgentRunnerCLIOptions{` 字面量，实读无 `Identity` 字段）、`agent_runner_policy.go:768/:986/:987`（观测走四槽 current wrapper）、`agent_runner_replay_store.go:382/:386-387`（durability 非 proven 即拒）、`agent_runner_replay_store_windows.go:5-8`（`PublishDurabilityUnproven` 常量）、`process_linux.go:63-69`（非 current 一律拒）、`agent_runner_pinned_cli.go:294/:306`（`ProcessSpec` 字面量 + `:306` 已带 `Identity` 透传）全部命中；子片名候选 `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL`、范围/退出判据与 P124 §7 建议一致，且通篇为建议态、本片不自行立项 | 一致 |
| 10 | 候选议题余项形态 | 对读 v105 §四/§六 + P122 §7 + 停点 1 裁定源件 | 余项集 = 脚本手段判定 / Flash 1214 ①⑤ 对照评估，与 v105 §四/§六 点名集一致；「待用户裁定：立片或并入后续治理片」与裁定源件逐字同源（源件 `tmp/P125-S2-GATE-REASSESSMENT/02-stop1/02-stop1-ruling.md` 在位并已对读）；P122 §7 议题②③ 出处属实；议题①（整改主体三分类）不属 v105 点名余项集，P125 §5 未列不构成遗漏；§2 转录对源件 a–e 五项忠实 | 一致 |
| 11 | S-G1 判据链主锚 | 对读 v105 §四层 1 行 + `ADR_REGISTER.md` ADR-046 + `s1-exit.md` | v105 行判据句「CLI 可真实启动经准入的 AI 候选并计费」、状态「不通过（Q2=(a) 判据字面）」、依据「P76 §4；ADR-046」逐字命中；ADR-046 登记（Q2=(a) 判据字面、否决折中）在位；`s1-exit.md` 确含「S-G1 依据 = AT-23 阶段 1 条件闭合」字样且 P71 注明确认该文件不引入 S-G 编号体系——P125 §3.1 对其「仅作范围与字样出处」的定性准确 | 一致 |
| 12 | v105 快照点名句 | 对读 v105 §四 | 「下一项 = S2 前重评（S-G1 / S-G8）」及输入三项（P124 §3/§7 缺口 + 协议先行建议 + P121/P122 口径）逐字命中；P125 前七步收束清单（P115/P116–P118/P120/P121/P122/P123/P124）与 v105 §四收束列表一致 | 一致 |
| 13 | 门表零改动机械证据（§6） | 终端实测两门表文件 SHA256/字节/LF 计数 + git rev-parse + 对读 P122 §8 | 磁盘实测：CN `07864149...E20A4FC`/10221 B/LF 计数 76、EN `6CF72DCA...B4339C8A`/11792 B/LF 计数 76，CR=0，与 §6.1 及 P122 §8 参照值完全恒等；HEAD = origin/main = `fbfa79f`（即 v105 快照提交，链路 `017d862→d9433ca→1ae1437→fbfa79f` 与 v105 记述一致）；`tmp/P124-S2-SG8-REVALIDATION-2/` 在位（§17 保留声明与磁盘实况一致） | 一致 |
| 14 | Step 6b/Step 8 行号漂移并列（§3.2/§4.2 ③） | 代码实读 `runtime_agent.go` | 磁盘现行 `:380`（`agentRunnerFreezeRunPolicy`）先于 `:499`（`chain.New`）——P124 锚命中；`:376/:465` 为 P121 时点旧行号，P125「行号漂移如实并列」表述与实况相符 | 一致 |
| 15 | 建议/门表边界（「通过」冒充与门表更新检查） | 全文扫描 §3–§6 判定句 | 所有逐门判定句均带「建议、待用户裁定、不构成门表更新」标注；①「通过」限定为「仅可用性面」并显式声明不构成 run 级证据；②–⑦ 全部写 R-1/结构性不可执行；无任何把建议写成门表更新的句式；§6 为零改动证明而非状态改写 | 一致 |

## 发现清单

| 编号 | 严重度 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| F-1 | Low | `docs/validation/s2-gate-reassessment.md` §6.3（S-G8 行引用）；EN 同句 `docs/validation/s2-gate-reassessment_EN.md:170` | 依据链压缩句「P108–P111 未改 / P108–P111 unchanged」与 v105 门表行原文不符：源行逐项为「P108 未改；**P109 已装配**；P110 / P111 未改」，P109 在源行中的登记是「已装配」而非「未改」，压缩后丢失该事件且字面上把 P109 归入「未改」。不影响两门判定与判定式引用（状态 blocked、结论不受影响），属引文保真度问题 | CN/EN 同步改为逐项照录「P108 未改、P109 已装配、P110/P111 未改」，或在引文处显式标注「压缩转述、以 v105 行原文为准」 |

无 Medium+ 发现。

## 说明性观察（非发现）

- §4.2 表头已声明「承继 P124 §4 四列现状，逐项照录」，故表内「探针 1/20，剩 19」的 P124 归属不产生本片探针冒充；P125 自身探针 0 在 §1/§8 分列清晰。
- §4.6 后续路径较 P124 建议增加「→ 再行 S2 后重评」一步，与 v105 §四「再后 = S2 后重评项（S-G5 第二步 + S-G7）」一致，且为建议态。
- P108 §4.2 验证环境清单（Ubuntu VM 宿主）为设计时点规划，P125 未引用该节、亦未据其宣称任何 VM 证据，无冲突。

GLM-BATCH1: COMPLETE
