# P106 `S2-ENFORCEMENT-PREVALIDATION` ① 方案书（架构阶段）

> 角色：① 架构（`deep-reasoner` + DeepSeek V4 Pro，只读）。切片 = P106；类型 = M 档评估类 docs-only。范围 = 六项前置逐项复核口径 + OB-59 契约侧方案（三方向对比 + 推荐）。**只设计不实施、不落任何文件、不执行 git 写操作。** 锚点全部经本阶段读盘核对；未能核实的锚点一律写 `待 ③ 实测`。

---

## Part 1 六项前置逐项复核口径（P104 §4）

### 1.1 逐项结论总表

| # | 前置项 | 结论 | S1 可执行 / S2 域 | 解锁条件（blocked 项） |
|---|---|---|---|---|
| 1 | enforcement 真实接入（ADR-044 接口已提前 S1，验证留 S2） | **blocked** | S2 域 | H-1：S2 enforcement 真实接入 + 真实候选装配完成后方可重评 S-G1 / 解锁 S-G8 |
| 2 | P79 + P83/84/86/85 安全整改已闭、F1–F8 闭合 | **pass** | S1 可复核（本片核对锚点即可） | — |
| 3 | ADR-047 = `COMPENSATED` 维持 | **pass** | S1 可复核（状态维持 + 补偿义务事实核对） | — |
| 4 | `s1-exit{,_EN}.md` 门表零改动 | **pass**（维持型约束） | S1 可执行（本片以 `git diff` 路径集机械证明零触） | — |
| 5 | 试点收尾且双轨③ 合并判定已执行（建议项） | **blocked** | S2 域（且本片 docs-only 不得作试点） | H-3：独立业务行为变更片以 `[PILOT]` 起跑、指标全达标，DR-FIX 复评按 §12.2 双轨③ 并入同一次判定 |
| 6 | evidence 形态（报告对 + 证据包 + 三作用域读数） | **blocked + note** | 形态模板已由先例钉定（S1 可执行 = 本片按同形态交付）；重评证据本体 S2 域 | 重评证据只能由 S2 前重评自身产生 |

### 1.2 逐项复核口径

**第 1 项：enforcement 真实接入 —— `blocked`（S2 域）**
- 已真（S1 侧）：ADR-044 已裁（`docs/ADR_REGISTER.md:55`）——`Sandbox` 接口从 S2 提前到 S1，三附条件 (a) 接口与调用点同片落地、(b) 死代码禁令处置先于或同片、(c) 实施报告明写「B 段不解锁 S-G1/S-G8」；P73 `T027B-ADMISSION` 闭环（`docs/t027/CHECKLIST_v87.md:85`）。T027-B 宣告「完成（部分不适用）」（`CHECKLIST_v87.md:131`）。
- 仍缺：真实 enforcement 接入与真实候选装配。ADR-045 已裁「R-3 真实 CLI 端到端暂不可起跑；S-G8 保持 blocked 直到 S2 enforcement 接入」（`docs/ADR_REGISTER.md:56`），S-G8 状态行在 `CHECKLIST_v87.md:145`。
- 解锁条件（H-1 口径）：重评晚于 enforcement——S-G8 解锁与 S-G1 重评都依赖 enforcement 真实接入与候选装配（P104 §4 原文口径）。

**第 2 项：安全整改闭环、F1–F8 闭合 —— `pass`（S1 可复核）**
- 依据锚点（v87 §四与 P85 闭环断言，逐行读盘核对）：P79 闭环（三面 `FINDINGS`、F1–F8 移交修复片、ADR-047 翻 `COMPENSATED`，`CHECKLIST_v87.md:94`）；P83 部分闭合（F2/F5/F7 闭、F3/F6/F8 顺延 P84/P85，`:95`）；P84 部分闭合（残余 N13-UNC 与证据归因由 P86 闭合，`:96`）；P86 闭环（F1 全闭合，`:97`）；P85 闭环（F3/F6/F8 收口、**F1–F8 全闭合**，`:98`）。终态句：「S1 Exit 收口（门级侧完成；安全整改 F1–F8 全部收口）」（`:131`）与「独立安全评审前置已由 P79 履行、P83/P84/P86/P85 完成 F1–F8 修复 ⇒ ADR-047 回退条款不再阻断」（`:150`）。
- 口径警示（供 ③ 机械核对采用）：P83/P84 行内「部分闭合」是**阶段时点结论**，引用终态必须以 `:98`、`:131`、`:150` 的「全部收口」句为主锚，阶段行仅作溯源，不得只引阶段行（否则会读作 F1–F8 未闭）。
- S1 侧动作：本片仅核对锚点一致（本方案书已完成）；锚点与磁盘事实漂移时报告阻断，不代改。

**第 3 项：ADR-047 = `COMPENSATED` 维持 —— `pass`（S1 可复核）**
- 锚点：`docs/ADR_REGISTER.md:58`——状态列 `COMPENSATED`（已补偿；裁决人 = 用户；日期 = 2026-11-20；理由 = 补偿义务已履行——评审完成 + 结论登记 + `SECURITY{,_EN}` 注记 + 报告归档）；P79 注记（2026-11-19）：补偿义务已履行——独立安全评审已完成（评审者 = 独立终审 ⑦ 深度档；结论 = `FINDINGS`；报告 = `docs/validation/s2-pre-independent-security-review{,_EN}.md`）。回退条款「到期未补评 ⇒ 不得启动 S2 的相关实测」已被第 2 项终态解除（`CHECKLIST_v87.md:150`）。
- S1 侧动作：本片不改 ADR_REGISTER（边界承诺）；仅核对状态词维持 `COMPENSATED`。

**第 4 项：门表零改动 —— `pass`（维持型约束，S1 可执行）**
- 锚点：门表 = `docs/validation/s1-exit.md:48`（`## RFC §14 S1 Exit`）下 9 行（`:52`–`:60`）；P71 适用性说明已钉定「门表 9 行的行名、行数与状态判定全部不变」（`:62`）。
- S1 侧动作：本片以 ⑨ 的 `git diff` 路径集证明 `s1-exit{,_EN}.md` 零出现；若任何阶段触碰即判结构缺陷退回。

**第 5 项：试点收尾与双轨③ 合并判定（建议项）—— `blocked`（S2 域）**
- 锚点：§12.1 试点选择标准（`docs/DELIVERY_DIRECTIVE.md:1080`——不得落在高风险或纯文档切片）+ 顺延两条配套（`:1100`——顺延 ≥2 次须按 §1.7.2 升级用户裁决）；§12.2 双轨优先规则③（`:1108`——复评合并到新试点收尾时一次判定）；DR-FIX 复评 3/5 不达标、按双轨③ 合并（`DELIVERY_DIRECTIVE.md:1133` OB-14 行）；OB-59 行 D-1 注记已裁定不立试点、试点顺延第 32 次留待本片步骤 0 登记（`DELIVERY_DIRECTIVE.md:1186`）。
- 已真：无（试点从未执行；DR-FIX 复评已按双轨③ 转记录项合并）。
- 仍缺：一个满足 §12.1 选择标准的行为变更片以 `[PILOT]` 起跑并全达标；合并判定执行。本片为 docs-only 评估片，**自身不得作试点**。
- 解锁条件（H-3 口径）：未过试点不得宣称准则已验证；顺延 ≥2 次须逐片升级用户裁决——本片步骤 0 登记 OB-155（第 32 次）即履行该升级动作。

**第 6 项：evidence 形态 —— `blocked + note`**
- 锚点：P104 报告六项清单⑥「evidence 形态（报告对 + 证据包 + 三作用域读数）」（`docs/validation/strategic-readiness.md` §4）。
- 已真：形态模板已由 P104 / P105 先例钉定（证据包 `docs/validation/evidence/P104-STRATEGIC-READINESS/` 与 `P105-LEDGER-COLUMN-DRIFT-FIX/`，含 MANIFEST + SHA256SUMS + 报告对 + 三作用域读数）。
- 仍缺：S2 前重评的证据本体只能由重评自身产生 ⇒ S2 域。S1 可执行部分 = **本片自身交付物必须按同形态交付**（报告对 + 证据包 + 三作用域读数 + 双语六形状），作为「形态持续可用」的活证据。

---

## Part 2 OB-59 契约侧方案（三方向对比 + 推荐）

### 2.1 事实基线（读盘核对）

- 契约 A6 段（`docs/CONTRACTS.md:263`）已含：恒定写入口径（执行到写入点时，无子进程写 0 字节空文件，有子进程写一行一 pid；写前中断或写失败 ⇒ 报告可缺失且必须按证据缺口 fail-closed）；三态语义与互推禁令（缺失≠空，前者缺陷、后者事实）；文件名是 pinned stub 约定而非 wire 契约，「接入真实 CLI 候选时必须重新评估文件名，恒定写与空文件语义不变」。
- 写侧现状：`tools/agent-stub/main.go:136-141`（`execute()` 内恒定写调用点）、`:179-183`（Start 失败写空报告返回 5）、`:187-192`（pid 列表写失败杀子进程返回 6、留缺失报告）、`:260-268`（`writeEmptyChildPIDReport()` 写失败 exit 11）；P46 `CONTRACTS-QUOTA-ALIGN` 已闭合（`docs/validation/contracts-quota-align.md:52-55`），路径 D `internal/adapters/ai_probe_copilot.go` 零改动（`:57`）。
- 消费侧现状（四读者三态一致，OB-110 已收口）：`internal/adapters/agent_runner_run.go:319`（`readAgentRunnerChildPIDs` 三值返回）、`:261`（`agentRunnerVerifyTreeGoneWith` 缺失立即返回 false 不轮询）；`internal/adapters/agent_runner_evidence.go:36`（文件名常量）、`:79`（`PidReportsComplete`）、`:163-164`（缺口时 `ErrAgentRunnerEvidenceGap` 拒绝）、`:351/:359/:369-371`（第六枚事实摘要）；harness 镜像 `tools/b4-e2e/ports.go:367`（`managedProcessesGone`）与 `:511`（`readPIDs`）、`postflight.go:222`（`alivePIDs`）、`runmap.go:90`（`mirrorVerifyTreeGone`）。
- 残余缺口：真实 CLI / 生产路径的写入方仍是「候选 CLI 自身」，prfrail `internal/**` 检索无写报告入口（P99 评估实测：`docs/validation/evidence/P99-OB-TRIAGE-ASSESSMENT/01-arch/01-arch-assessment.md:28`）⇒ 真实候选不写报告时，生产正向链判 `uncertain`。生产路径 = `internal/adapters/agent_runner_run.go:44-56`（`AgentRunnerPinnedCLIRun.Run` 编排）+ `internal/console/runtime_agent.go:1350`（生产 `managedProcessesGone` 镜像）。

### 2.2 三方向对比

| 方向 | 改动面（file:line 与契约段落） | 可证伪断言设计 | 风险 | 结论 |
|---|---|---|---|---|
| **A：探针侧注入报告**（写入方 = prfrail 探针/CLI 适配器侧；实施点属 S1 可达域，本片只设计，实施另立实现片重过 §1.6 分级） | 候选写入点 = `agent_runner_run.go:56` 的 `Run` 编排内、等待/采集前（launcher 已知其直接派生的子进程 pid）；消费侧 `:261/:319`、`agent_runner_evidence.go` 各锚点、harness 镜像四读者**零改动**。契约面：不新增条文；是否触及 `CONTRACTS.md:263` 的「写入方」语义须实现片先做覆盖核查（见风险 ②） | **A-pos**：驱动生产路径（`PinnedCLIRun.Run` 全链）且不派生任何子进程 ⇒ `evidenceDir` 内存在 0 字节 `stub-child.pid`（断言 exists + size 0）⇒ 树验证可证「无子进程」返回 true。该断言在现码上必红（无写入口 ⇒ 缺失 ⇒ `present=false` ⇒ `treeGone=false`），实施后转绿——「先在现码红、实施后绿」即可证伪性。**A-neg1**：强制写失败/写前中断 ⇒ 报告缺失 ⇒ `readAgentRunnerChildPIDs` 返回 `present=false` ⇒ 树验证 false ⇒ 终局 `uncertain`（fail-closed 不被 A 破坏）。**A-neg2**：空报告不得读作「从未写」（消费者三态回归，OB-110 一致性不变） | ① 注入面只覆盖 prfrail 直接派生的子进程（candidate CLI 自身），candidate 内部孙进程不在可注入面——粒度弱于 A6「CLI 报告它派生的子进程」全文语义；孙进程树证明仍由 guard 停机证据与平台 containment 兜底（`agent_runner_run.go` 注释明写平台 containment 是主保证），该边界必须在实现片报告显式声明；② 若 A 的落地把写入方从「候选 CLI」换成「prfrail 侧」，即改写 A6 写入方语义——`CONTRACTS.md:263` 的「接入真实 CLI 候选时必须重新评估文件名」句是否覆盖「写入方换手」存疑，覆盖不足 ⇒ 触发 §1.4 协议先行，实现片须升级评估，不得静默实施；③ 生产路径在 S2 enforcement 接入前无真实流量，S1 内实施 = 无真实调用者的写路径，与 B2 §8 第 8 条死代码禁令同型冲突（ADR-044 为此付出用户裁决代价） | **设计采纳，实施后置**：作为缺口闭合方向写入报告；实施另立实现片、重新过 §1.6 分级、时机与 S2 enforcement 接入同窗（或用户点名提前） |
| **B：消费侧口径调整**（改 A6 三态语义的消费侧；仅评估、留 S2） | 需要改写 `CONTRACTS.md:263` 三态语义与互推禁令，并同步四读者（`agent_runner_run.go:261/:319`、`ports.go:367/:511`、`postflight.go:222`、`runmap.go:90`）与 harness | 断言必须先改契约文本才能定义 ⇒ 本片不设计（越界）。对现行代码，若直接放宽「缺失 ⇒ 无子进程」，A-neg1 立即失败（缺口被读作事实）——现码 fail-closed 恰是该方向的负例 | **High**：撤销 OB-110 收口的四读者一致性；弱化 fail-closed，与 ADR-046「核心链阻断强度须保持」直接冲突；触契约语义须协议先行（§1.4） | **不推荐**；仅评估结论入报告，留 S2 |
| **C：维持 fail-closed 至 S2**（现状） | 零改动：契约、写侧、消费侧、harness 全部不动 | **C-pos**：现有测试全绿（stub 侧三态测试 + 读者一致性回归持续通过）；**C-neg**：生产路径无写入口的事实持续成立（P99 实测口径），真实候选不写报告 ⇒ `uncertain`——该负例在 S1 无真实流量（ADR-045）故无实质影响，其存在本身即缺口留痕 | 中低：S2 enforcement 接入时若仍未实施 A，首次真实运行即面临「恒定写由谁履行」的空白窗 ⇒ 缓解 = 本片把 A 方案完整交接 + 在报告与 OB-59 行注记中预挂「S2 同窗实施」义务 | **采纳为现况落点**（零成本、零契约改动） |

### 2.3 三态形态与写入义务（真实 CLI 路径）

| 方向 | missing（报告不存在） | empty（0 字节） | non-empty（pid 列表） | 写入义务归属 |
|---|---|---|---|---|
| A | 证据缺口 ⇒ fail-closed `uncertain`（与 A6 一致，不得与 empty 互推） | 确实无子进程（prfrail 在恒定写点落空文件） | 按行解析 pid（prfrail 注入其直接派生子进程 pid） | **prfrail 探针/适配器侧**（恒定写点 = Run 编排内；写失败即缺失） |
| B | 被重新定义为「无子进程」（或新增降级态） | 同左弱化 | 同左 | 契约改写后由新口径定义（本片不设计） |
| C | 证据缺口 ⇒ fail-closed `uncertain` | 确实无子进程（仅 agent-stub 离线路径可证） | 按行解析（仅 agent-stub 离线路径可证） | 维持 A6 现文：写义务名义上在候选 CLI，prfrail 生产侧无写入口（OB-59 残余） |

### 2.4 推荐

**推荐 = C 为本片落点 + A 为交接方案；B 排除。** 理由：① 本片 docs-only、只设计不实施（A 的实施必须另立实现片并重新过 §1.6 分级——起跑消息已固定，freedom-list F-3 同步声明）；② 生产路径在 ADR-045 阻断域内、S1 无真实流量 ⇒ S1 内实施 A 是「无真实调用者的写路径」（死代码之嫌），维持 C 至 S2 无实质成本；③ B 触契约语义、撤销 OB-110 读者一致性、弱化 fail-closed，与 ADR-046 的阻断强度保持要求冲突 ⇒ 排除；④ A 的写入方换手可能触及 A6 写入方语义 ⇒ 实施片须先做契约覆盖核查（§1.4 协议先行），这是把 A 留给独立实现片的第二理由；⑤ **本片明确承诺：`CONTRACTS{,_EN}.md`、`schemas/`、契约 fixtures 零改动**，方案只进报告，由 ⑨ 的 `git diff` 路径集机械证明。

---

## Part 3 风险与机械核对清单

### 3.1 设计风险（Medium+，如有）

| 风险 | 等级 | 缓解 |
|---|---|---|
| R-1 口径错位：把 S2 域 blocked 项写成 pass，或把「阶段时点结论」（P83/P84 部分闭合）读作终态 | Medium | 每项结论强制绑定 H-1/H-2 解锁条件句式；安全整改终态以 v87 §四 `:131/:150`「全部收口/不再阻断」为主锚，阶段行仅溯源；② 落稿与 ③ 核对逐项复验 |
| R-2 A 方向被读作「本片已授权实施」 | Medium | 报告正文与 freedom-list F-3 双重声明「只设计不实施；实施另立实现片重过 §1.6 分级」；方案书不出现任何实现代码块 |
| R-3 门表被连带触碰 | Medium | ⑨ 专项核对：`git diff --name-only` 中 `docs/validation/s1-exit{,_EN}.md` 零出现（边界零触清单第 4 项） |
| R-4 G4b 新 CJK 字 / G6-4 数字+行误报（新报告对引入） | Medium | 落稿前对新文本跑 G4b 预检与 `\d{2,}\s*行` 正则 preflight；命中即改写规避（绝不扩白名单），按 2026-10-25 裁定才登记 cjk-newwords |
| R-5 双语六形状/numstat 不对称（新报告对） | Medium | ⑨ 六形状全等 + `git diff --numstat` CN/EN 逐对相等；③ 每轮落稿后即复跑镜像比对 |

### 3.2 机械核对清单（后续阶段必须执行）

1. **双语六形状全等**：报告对（`s2-enforcement-prevalidation{,_EN}.md`）行数、标题行号序列、`**` 总数、`|` 总数、空行数全等。
2. **numstat 对称**：变更集内每对 CN/EN 文件 `git diff --numstat` 增删行逐对相等。
3. **边界零触（`git diff` 路径集白名单核对）**：diff 路径集 ⊆ 声明的 docs 文件（准则对、台账对、P106 报告对、P106 证据包）；以下路径必须零出现：`docs/validation/s1-exit{,_EN}.md`、`docs/CONTRACTS{,_EN}.md`、`schemas/`、契约 fixtures、`tools/gates/**`、`internal/**`、`.github/workflows/**`、`ci.yml`、`docs/DEV_PLAN{,_EN}.md`、`docs/ADR_REGISTER{,_EN}.md`、G4b 白名单、`g6-whitelist.txt`。
4. **门表零改动专项**：`s1-exit{,_EN}.md` 不在 diff（S-G1…S-G8 原样）。
5. **G4b 新 CJK 预检**：`unknown=[]`（改写规避或按裁定登记）。
6. **SELFTEST 820/820 不变**；三作用域（index/tree/ci）`TOTAL_FAIL=0`。
7. **OB-155 行机械核对**：独立登记位最大第 31 次（OB-154）→ 本片登记第 32 次；四要素 + 「不得作先例」；OB-59 行注记句（按停点 1 b 裁定方向）双语同位。

---

## Part 4 停点 1 五项候选的架构侧意见

> 以下为 ① 意见（每条一句理由），**不构成裁定**——是否采纳由用户裁决。

| 项 | 内容 | 意见 | 理由 |
|---|---|---|---|
| a | 片名 / 规模 / 类型 = `S2-ENFORCEMENT-PREVALIDATION` / M / 评估类 docs-only | **同意** | 与 D-3 范围、§1.6 分级及 P104/P105 评估类先例一致，M 档匹配「复核 + 方案设计」工作量 |
| b | 复核与方案 = 六项前置逐项结论（pass/blocked/note + 证据锚点，S1 补缺、S2 标 blocked）+ OB-59 三方向对比 + 推荐 | **同意（附口径）** | 复核口径按本方案 Part 1 执行；OB-59 推荐形态为「C 现况 + A 方案交接、B 排除」，方案只进报告、不改任何契约条文 |
| c | 升版 = MINOR v1.91（头部 + §0.3 新行 + §12.4 OB-155 行 + OB-59 注记句） | **同意** | 仅台账行与版本行、零规则语义变更、零判据改动，符合 MINOR 定义；§0.2 的 MAJOR/MINOR 边界不触发 |
| d | OB-155 顺延登记（步骤 0；现象 = 试点继续顺延第 32 次；四要素 + 不得作先例） | **同意** | 逐片升级是 §12.1 配套② / H-3 的履行动作；机械核对锚 = 既有独立登记位最大第 31 次（OB-154，`DELIVERY_DIRECTIVE.md:1186` 邻域） |
| e | 模型与轮次：⑦ Codex 常规 1+2 / ⑥ ≤2 可跳过 / ⑤ 1+1 / GLM 可选 / 探针 0 | **同意（附条件）** | 不触判据本体 ⇒ ⑦ 常规档合理；⑥ 跳过须逐条核对 §7.2 三条件并经 ⑦ 确认——若 ② 落稿引入任何 `.js` 临时脚本或非纯文档改动，跳过条件自动失效、按 ≤2 执行 |

**风险标注（随停点 1 交付）**：本方案不存在 Medium+ 设计风险（Part 3 的 R-1–R-5 为执行面预防项，非方案固有风险）；若用户裁定 b 项改采 A「立即实施」，则该方向不再属于本片 docs-only 边界，须停下重新定界（实施另立实现片并重过 §1.6 分级），请用户裁定时知悉。
