# P108 报告：`S2-ENFORCEMENT-HOOKUP`（S2 enforcement 接入准备 · 范围 a）

- 切片：`S2-ENFORCEMENT-HOOKUP`（P108）· 分级 `[SLICE]` · 规模 M · 类型 = 评估 / 准备类 docs-only
- 日期：2026-12-03 · 主控 = `DeepSeek V4.1 Flash (deepseek)` High
- 停点：⑩ 停点，只暂存、不提交（提交授权请求见第 9 节）

## 1 结论

- **产出 ①（真实候选装配准备）**：准入链与运行链逐点钉到 `file:line`；S2 挂接候选点 = `internal/console/runtime_agent.go:1488`，即真实候选 argv 的注入面。
- **产出 ②（S-G8 验证准备清单）**：harness 设计、验证环境清单与逐项验收口径齐备，每项标注「执行片 = 后续子片」；本片不执行。
- **产出 ③（S2 路线图细化）**：装配片 → 验证片 → S2 前重评片的次序、依赖、规模与试点候选标注逐项写明。
- **ADR-049 立项**：停点 1 的 b 项裁定落为「S2 启动裁定」，性质为决策记录，非临时授权例外。
- **S-G8 保持 blocked 至 S2 enforcement 接入**：本片不触门表，不追溯改写 ADR-045。
- 本片属评估 / 准备类 docs-only，**只设计不执行**：无真实候选调用、无真实端到端装配、无 S-G8 验证本体，探针额度 0。

## 2 范围与边界

- 范围 a = 装配准备 + 验证准备 + 路线图细化；真实端到端装配与 S-G8 验证本体留后续子片。
- 改动面仅 `docs/`：准则对、台账对、`ADR_REGISTER{,_EN}.md`、报告对与 P108 证据包。
- 零触碰：`s1-exit{,_EN}.md` 门表、`docs/t027/CHECKLIST_v91.md`、`CONTRACTS{,_EN}.md`、`schemas/`、`tools/gates/**`、`internal/**`、`ci.yml`、workflows、`DEV_PLAN{,_EN}.md`、G4b 白名单。
- 探针额度 0；本片不 commit、不 push；暂存与提交授权请求见第 9 节。

## 3 产出 ①：真实候选装配准备

### 3.1 准入路径

- 准入链：`internal/console/ai.go:571`（探针构造）→ `internal/adapters/ai_preflight.go:83-136`（准入序：接收方绑定 → 安装源 → BYOK 禁闭证明 → 凭证解析 → Probe）→ `internal/adapters/ai_probe_copilot.go:230`（`Probe` 入口）。
- 探针参数面：`ai_probe_copilot.go:326`（`copilotCLIProbeArgs`）、`:338`（`--max-ai-credits` 下限 30）；计量单位 = premium credit。
- 运行链：`internal/console/runtime_agent.go:189/:195`（`ExecuteAgentRunnerRun`）→ `:422`（`agentRunnerDispatchWaiter` 装配 `AgentRunnerPinnedCLIRun`）→ `internal/adapters/agent_runner_run.go:109-113`（P107 恒定写调用点）；空报告写入器定义在 `agent_runner_run.go:268`。
- S2 挂接候选点 = `internal/console/runtime_agent.go:1488`：`chain.AgentRunnerLaunchRequest` 由 `adapters.AgentRunnerProcessConfig` 派生，是真实候选 argv 的注入面；装配片的可改面由此起算。

### 3.2 BYOK 与宿主认证形态

- AuthMode 为闭集，仅 `host` / `secret` 两值（`internal/adapters/ai_provider.go:57-68`）。
- `secret`（BYOK）：须同时给 `secretRef` 与 `baseUrl`，env 恒定注入四个 `COPILOT_*` 键（`COPILOT_PROVIDER_WIRE_API` 仅 `WireAPI` 非空时注入），argv 去 `-C`；`host`：保留 `-C <workingDirectory>`，不受 BYOK 禁闭门约束。
- 模型名不得取 `"auto"`：契约句在 `docs/CONTRACTS.md:222`，argv 层 fail-closed 实现在 `internal/adapters/ai_probe_copilot_executor.go:436-441`。

### 3.3 FrozenSpawn 现状

- 探针路径已有冻结模板语义：字段在 `ai_probe_copilot.go:41`，冻结模板的配套构造在 `:184-194`，禁闭与平台裁决自 `:136` 起（裁决绑定 `:163-179`）。
- 任务 run 侧的冻结启动对账 = **未证实**；本片不作断言，交后续装配片实测。

### 3.4 enforcement 约束映射

- stub 侧四处写入点：`tools/agent-stub/main.go:144-146`、`:183-187`、`:189-194`、`:268-272`；编排侧一点：`agent_runner_run.go:109-113`。
- 真实候选的 enforcement 矩阵须按 capability 逐项重立（矩阵类型在 `internal/adapters/agent_runner_enforcement.go:20-46`），并与真实 argv 的 `--deny-url` / `--available-tools` / `--deny-tool` 对应。
- Sandbox 接口已由 ADR-044 提前到 S1；S1 触发环境变量名在 `internal/console/sandbox_preflight.go:15`，默认 off 的分支在 `:37-48`，Windows 空实现 verdict 为 unknown。

### 3.5 P107 装配位置确认与剩余缺口

- 已就绪：三态（缺失 / 空 / 非空）的 prfrail 侧写入方——恒定写点 `agent_runner_run.go:109-113`、`O_EXCL` 不截断候选自写列表、写失败留缺失并 fail-closed；三态读取调用 `:302`、定义 `:356`。
- 缺口 ①：真实 CLI 自写子 pid 列表的义务名义仍在候选（A6 现文，`docs/CONTRACTS.md:263`），KL-1 在真实候选上生效。
- 缺口 ②：`O_EXCL` 的真实多进程竞态未证（KL-4）。
- 缺口 ③：写入前取证据目录失败的路径需在 S2 实机回归。

## 4 产出 ②：S-G8 验证准备清单（只设计不执行）

### 4.1 harness 设计

- 被测面：`prfrail run` 的真实 CLI 候选 + `agent-runner-cli` 通道受监督路径的端到端。
- 判定口径：A5 六枚冻结事实（含 pid 报告腿的重读重算对账，`docs/CONTRACTS.md:261`）+ A6 三态 + 终态映射；任一缺口不得判 `completed`。
- 负例注入：timeout / 外部 stop / 日志截断三类，用于证明终态不是被宽松接受。

### 4.2 验证环境清单

- 宿主：Ubuntu VM `10.0.0.199`（用户 `larson`，Ubuntu 24.04，go1.22.12，与 CI 对齐；SSH 须 `bash -lc`）。
- 候选：pinned Copilot CLI + 显式模型名（禁 `auto`）；计量 = premium credit，`--max-ai-credits` 下限 30。
- 证据落点：沿用本片证据包形态（`MANIFEST.md` + `SHA256SUMS.txt` + 报告对 + 三作用域读数）。

### 4.3 逐项验收口径

| 环境 | 命令形态 | 验收口径 | 预期读数 |
|---|---|---|---|
| host-auth | `ai check` | 认证可用性 | `available` 且 `RequestsUsed=1` |
| secret / BYOK | `ai check` | 禁闭证明与注入 | 无 `byok_confinement_unproven`；四键恒定注入，`COPILOT_PROVIDER_WIRE_API` 可选 |
| host-auth | `prfrail run` | 端到端终态 | `completed` + 六事实 + postflight pid 腿对账 |
| host-auth | 三态注入 | 三态互不推 | 缺失判 `uncertain` / 空 = 无子进程 / 非空 = 解析列表 |
| 任意 | `prfrail run` | 计量可核 | `usage.json` 严格解码且结算带 R/C 摘要 |
| 任意 | 矩阵对照 | 准入接受 | enforcement 矩阵与真实 argv 一致即接受 |
| 任意 | 负例注入 | 非 completed 终局 | 停机证据齐备，`exitCode` 仅自然退出记录 |

- 上述七项一律标注「执行片 = 后续子片」；本片对它们不执行，探针额度 0。

## 5 产出 ③：S2 路线图细化

- 次序：`S2-ENFORCEMENT-ASSEMBLY`（装配片，行为变更实现，M）→ `S2-SG8-VALIDATION`（验证片，M）→ `S2-PRE-REASSESSMENT`（S2 前重评片，评估，S）。
- 依赖：装配片依赖 ADR-049 与停点 1 裁定；验证片依赖装配片；重评片依赖验证片结论。
- **试点候选标注**：装配片可作 §12.1 试点候选（中等复杂度、行为变更、有真门禁真审查）；验证片是否可作试点取决于是否含判据落地；重评片为评估类，**不可作试点**。
- H-3 注记：试点已顺延第 33 次（OB-156）；装配片若以 `[PILOT]` 起跑且指标全达标，双轨① 成立、DR-FIX 复评转记录项。

## 6 ADR-049 与版本登记

- ADR-049 = 「S2 启动裁定」：R-3 由「暂不可起跑 (A)」转**评估推进**；P108 范围 = a；真实端到端装配与 S-G8 验证本体留后续子片；S2 首个实现子片 = 真实候选装配。
- 四要素：裁决人 = 用户；日期 = 2026-12-03；理由 = S1 侧前置已齐（ADR-044 落地 / ADR-047 `COMPENSATED` / P107 A 写入侧就绪 / P106 六项前置复核完成），真实端到端成本与论证义务在 S1 内不可承受（ADR-045 理由链）；依据 = 用户 2026-12-03 停点 1 裁定消息原文。
- 性质：**决策记录，非临时授权例外**（§1.7.4 五要素不适用）；硬边界 = 不触门表，S-G8 保持 blocked 至 S2 enforcement 接入，不追溯改写 ADR-045。
- 回退：后续证据若推翻「前置已齐」或子片未立项，另立 ADR 重判。
- 准则登记：v1.92 → v1.93（头部 + §0.3 新行 + §12.4 OB-156）；ADR 行插在 ADR-048 之后（`docs/ADR_REGISTER.md:59` 起）。

## 7 审查链与偏离

- 额度口径：⑤ = `deep-reasoner` / `DeepSeek V4 Pro (deepseek)` 1 终审 + 1 复审 + 1 单点收窄读（用户裁定授权，ADR-050；UI Max 档）；⑥ = `independent-reviewer` / `MAI Code 2 Flash (copilot)` ≤2；⑦ = `independent-reviewer` / `GPT-5.3-Codex (copilot)` 常规档 1+2；⑧ = `prfrail-documenter` / Flash；GLM 可选；盲审不抽；不得加轮。
- 审查链结论：⑤ `deep-reasoner` / `DeepSeek V4 Pro (deepseek)` 三读（r1 `PASS WITH FIXES` 4 Medium → 整改 → r2 `PASS WITH FIXES` 1 Medium → 整改 → r3 单点收窄读 `PASS`，r3 经用户裁定授权，见 ADR-050）；⑥ `independent-reviewer` / `MAI Code 2 Flash (copilot)` 两读（r1 `INDEPENDENT SCAN: FINDINGS` 4 High + 4 Medium → 整改 → r2 `INDEPENDENT SCAN: PASS`）；⑦ `independent-reviewer` / `GPT-5.3-Codex (copilot)` 两读（r1 `PASS WITH FIXES` 2 Medium + 2 Low → 整改 → r2 `RE-REVIEW: PASS`）；盲审不抽；GLM 0 次；探针 0。
- 偏离基线：R = 0、D = 0；① 由 `deep-reasoner` 承接、② 由 `prfrail-implementer` 承接，均非主控替代；⑤ 实际 3 读（r1 `PASS WITH FIXES` → r2 1 Medium → r3 `PASS`），超出 1+1 额度 1 次 ⇒ 按 §7.8.3 停下升级，未自行认定通过，交用户裁决。
- 登记一（不得作先例）：① 判工作量偏 S 档，用户裁定维持 M；理由 = ADR-049 落盘与台账回写并入后 M 自洽。
- 登记二（不得作先例）：① 建议 ⑦ 用 `deepseek-v4-pro`、⑥ 上限 ≤3，两项均未采纳；⑦ 载体白名单仅 `gpt-5.3-codex` 等，V4 Pro 仅在 ①⑤ 位，⑥ 维持 ≤2。
- ④ 的中态说明：④ 阶段未暂存，`tree` 侧 `G7-b`（新建报告未入索引）与 `G7-f`（⑥ 转录尚未落）各报一条；⑩ 精确暂存后 `G7-b` 转绿，`G7-f` 由 ⑧a 补入 ⑥ 转录后转绿，均不构成判据缺陷。

## 8 机械读数与门禁

- 步骤 0 锚点实况：准则头部、§0.3 新行、§12.4 OB-156 与台账 P108 段均已落盘（台账段双语对称，+22/−0）。
- 三作用域（`--all --skip-base`，⑨ 精确暂存后读数）：`ci` = `TOTAL_FAIL=0`；`tree` = `TOTAL_FAIL=0`；`index` = `TOTAL_FAIL=0`；④ 阶段的 `G7-b` / `G7-f` / `G5(f)` 均随暂存与 ⑧a 转录转绿（第 7 节）。
- `SELFTEST`：`PASS 820/820`（本片不改 `tools/gates/**`）。
- 双语六形状（报告对）：行数 186 / 加粗 29 / 管道 45 / 空行 54 / 反引号 362，标题级别序列逐行全等，逐行结构三元组失配 0。
- numstat 对称：准则对 `3/1` 对 `3/1`、台账对 `23/0` 对 `23/0`、ADR 对 `2/0` 对 `2/0`、报告对 `186/0` 对 `186/0`，四对均相等。
- 提交与 CI：主提交 `42709cb`；CI run `47021167354` 双腿 `success`（两腿日志实测 `SELFTEST: PASS 820/820`、`GATE REPORT scope=ci changed=15`、`TOTAL_FAIL=0`）；按 §11.2，本回填提交自身的 CI 只作观察记录。

## 9 暂存与提交授权请求

- 本片止步于 ⑩ 停点：**只暂存、不提交**（暂存于 ⑩ 执行，当前尚未暂存）；本片全程未执行任何 git 写操作。
- 建议提交信息（英文）：`docs: add P108 S2 enforcement hookup preparation and ADR-049`。
- 建议 2 commit + 2 push（第 2 个为 CI 证据回填），**均需用户同轮授权后方可执行**；只推 `origin`，不推 gitee。
- 授权后按 `git add <具体文件>` 精确暂存，避免 `git add -A`；本次已精确暂存 15 项（准则对 2 / 台账对 2 / ADR 对 2 / 报告对 2 / 证据包 7），未使用 `git add -A`。

## 10 结论

- 三件产出全部落定，ADR-049 立项，S-G8 保持 blocked 至 S2 enforcement 接入；本片只设计不执行，探针额度 0。
- 下一步 = 装配片 `S2-ENFORCEMENT-ASSEMBLY`：以停点 1 裁定与 ADR-049 为输入，在 `runtime_agent.go:1488` 的注入面落地真实候选 argv 与 enforcement 矩阵。

## 11 ⑥ 原文转录

- 转录口径：⑥ `independent-reviewer` / `MAI Code 2 Flash (copilot)` 第 2 轮输出按原序逐条转录，未删改任何发现或推理；围栏首段与末行取同一结论值，注记置于围栏之外。

```sixstage
## Section A
INDEPENDENT SCAN: PASS

## Section B
无

## Section C 证据与推理（逐条）
1. CN 配额闭合：`docs/ADR_REGISTER.md:61` 原文为「⑤ 于 §7.5「预审员」行的单片上限 = 1 终审 + 1 整改后复审」，与 `docs/DELIVERY_DIRECTIVE.md:844` 的「≤ 1（整改后复审 +1）」一致；无 `1+2`。

2. CN 计数闭合：同行原文为「窗口内 P97（OB-146）为第 1 例，本片为第 2 例 ⇒ 未达 §1.7.4 ⑤ 阈值（≥3）」；并明确排除 ADR-025 的旧口径，闭合。

3. EN 配额闭合：`docs/ADR_REGISTER_EN.md:62` 原文为「1 final review + 1 post-remediation re-review」，与 CN 镜像一致。

4. EN 计数闭合：同行原文为「P97（OB-146） is case 1 and this slice is case 2」，未达 `≥3`。

5. CN 台账状态闭合：`docs/t027/REMAINING_SLICES.md:2852` 原文为「停点 1 于 2026-12-03 裁定 a–e 整批采纳并立 ADR-049；审查链进行至 ⑥」。

6. EN 台账状态闭合：`docs/t027/REMAINING_SLICES_EN.md:2839` 原文为「stop 1 ruled on 2026-12-03 with a–e adopted in full and ADR-049 established」，镜像一致。

7. CN 缺口闭合：`docs/t027/REMAINING_SLICES.md:2857` 原文已改为「三件产出已落报告对与证据包（只设计不执行）；ADR-049 与 ADR-050 已立项」。

8. EN 缺口闭合：`docs/t027/REMAINING_SLICES_EN.md:2844` 对 CN 同义镜像。

9. 报告对核对：`docs/validation/s2-enforcement-hookup.md:102` 与英文 `_EN.md:102` 均明确记录 r2 的 1 Medium 经 r3 收窄闭合，无遗留 Medium+。

## Section D 可证伪性审计
8 项均可被现文逐句反驳；反例包括配额回写为 `1+2`、计数回写为 P97 已达阈值、台账恢复旧「三项未产出」、双语镜像不一致、报告对重新出现未闭合 Medium+。材料化基线 `tree=2 / index=1 / ci=0 / SELFTEST=820/820` 与报告对自述无矛盾；未发现新增 Medium+。

## Section E 无法验证部分 + 什么会推翻 PASS
本轮只读且无实时命令，无法在本次复核中重新执行 git 暂存、CI 或实际差异审计；上述内容依材料化基线核验。若实时复核发现 ADR-050 配额或计数口径变化、CN/EN 台账与 ADR 镜像不一致、报告对形状或六形状失配，或实际 diff 新增 Medium+，即推翻当前 PASS。
INDEPENDENT SCAN: PASS
```

> 注记：原文的加粗伪标题已归一为 `## Section A` 至 `## Section E` 五段标题，正文未删改；G7-f 要求注记在围栏外，故本条紧随围栏之后。

## 12 变更清单（artifacts）

```artifacts
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/validation/s2-enforcement-hookup.md	repo
docs/validation/s2-enforcement-hookup_EN.md	repo
docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/00-briefing.md	repo
docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/01-arch/01-arch-design.md	repo
docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/02-stop1-candidates.md	repo
docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/freedom-list.md	repo
docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/input-list.md	repo
docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/MANIFEST.md	repo
docs/validation/evidence/P108-S2-ENFORCEMENT-HOOKUP/SHA256SUMS.txt	repo
```
