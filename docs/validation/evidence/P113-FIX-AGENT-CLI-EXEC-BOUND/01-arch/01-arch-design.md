# P113 FIX-AGENT-CLI-EXEC-BOUND · ① 修复方案书（架构设计）

| 项 | 值 |
|---|---|
| 切片 | P113 FIX-AGENT-CLI-EXEC-BOUND（修复/实现 · M 档 · 中高风险） |
| 角色/模型 | ① 架构师：`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（operator UI Max；起跑消息同轮授权） |
| 依据 | `00-briefing.md`（2026-12-05）+ P112 挂起件 `02-vm/04-blocked-2-adjudication.md` + 本机仓库实况 |
| 边界 | 只设计不实现；不跑真实候选；无 git 写操作；除本文件外不改任何文件 |

锚点核验：全部 `file:line` 已于 2026-12-05 对盘复核；两常量、四处直接引用、一处断言与 briefing 一致（见 §1.1）。

## 1 根因与修复目标

### 1.1 事实面

| 位置 | 符号/形态 | 语义 |
|---|---|---|
| `internal/adapters/ai_probe_copilot_executor.go:29` | `copilotCLIExecutableMaxBytes = int64(64 << 20)`（:28 注释 "bounds the executable the probe binds"） | 探针绑定可执行体的字节上限；直接引用 :41（`CopilotCLIExecutableHash`）、:66（`requireSameExecutableFile`）、:722（`Execute` 预绑定打开）；经函数转引 :587；跨文件引用 `internal/adapters/ai_install_proof.go:431`（`OpenBoundDirFile`） |
| `internal/guard/executable_binding.go:35` | `managedExecutableMaxBytes = int64(64 << 20)` | **通用受管 spawn 守卫**上限；:73 `evidence.NewBoundFile(file, managedExecutableMaxBytes, false)`（`verifyApprovedExecutable` 内）；调用点 `process_windows.go:236` / `process_linux.go:72` |
| `internal/console/ai.go:60` | `adapters.CopilotCLIExecutableHash(executablePath)` | `validateAIProbeBinding` 前置哈希；超限拒绝 = P112 实测 `errorClass=cli_unavailable` 出处 |
| `internal/console/ai_test.go:486`（注释）+ :493 | `oversized.Truncate(64<<20 + 1)` | 显式超限断言（"one byte past the 64 MiB cap"→拒绝） |
| 测试引用 | `p83_fixround5_tester_test.go:93/:123`、`p83_fixround6_tester_test.go:29` | 测试侧引用常量（值随常量自动跟随） |
| 起源 | `P83-SECURITY-FINDINGS-REMEDIATION/01-arch/remediation-plan.md:294` `aiProbeExecutableMaxBytes int64 = 64 << 20` | 安全整改 A.3：上限保护「摘要必须描述子进程从中创建的整个对象」免受无界读取（DoS） |

### 1.2 两处保护语义的异同

- **探针侧（Copilot 专用）**：`allowTruncation=false`（拒绝类绑定）——超限在打开时即拒，绝不降级为截断哈希；错误面映射到稳定闭集分类（`executable-unreadable` / `executable-binding-mismatch`，console 侧归为 `cli_unavailable`）。
- **守卫侧（通用受管 spawn）**：守卫**所有**带已批准摘要的受管可执行体（Windows 持柄 deny-write/delete；Linux fd exec `/proc/self/fd/3`），不只 agent-runner CLI；同款拒绝类绑定（`NewBoundFile(…, false)`）。
- **共同点**：fail-closed（超限即拒、句柄由构造器关闭、零启动）；防 DoS 有界读取；摘要与对象身份出自同一句柄。
- **不同点**：作用域（Copilot 探针 vs 任意受管可执行体）、错误面（探针证据分类 vs `ErrExecutableBinding`）。⇒ 两者是**独立语义面**，见 §2.5。

### 1.3 阻断机理与修复目标

P112 C1 实测：pinned CLI 144,796,448 B = 64 MiB（67,108,864 B）的 2.16×，先被探针侧绑定拒绝；即使提高探针侧，探针路径仍必经守卫——`ai_probe_copilot_executor.go:813-815` 以 `ExecutableDigest/Domain/FileID` 走 `guard.RunManaged` ⇒ `verifyApprovedExecutable` 必经 `managedExecutableMaxBytes`。**两常量必须同步提高，缺一不可。**
目标：解除阻断、使 S-G1/S-G8 真实候选探针路径可跑；**保留 fail-closed 拒绝路径与防 DoS 语义**（拒绝集只在高段收缩，判定方式逐字不变）。

## 2 候选 a：上限方案

### 2.1 方案 A（推荐）：固定 256 MiB

两常量 64→`256 << 20`（268,435,456 B）。对当前 CLI 余量 = 268,435,456 / 144,796,448 ≈ **1.85×**（85% 增长空间；十进制约 1.77×）。fail-closed 拒绝路径不变：>256 MiB 仍在打开时拒绝（`boundread.go` 的 `size > bound` 检查、`ErrBoundArtifactExceedsBound`）。改动面 = 两常量值 + 两条注释 + 测试断言（§3）；配置面零新增。

### 2.2 方案 B：参数化（配置驱动 + 默认值提高）

在链配置 `ai` 段或 executor 构造面引入可调上限（默认 256 MiB）。代价：① 新增配置字段须过**契约先行**——`CONTRACTS.md:222`（链配置 `ai` 只持久化 `profiles[]` 与 `channels[]`）与 `chain.schema.json` 均须修订，直接违反候选 c 的「零契约改动」前提；② 新增校验/默认值/文档/测试矩阵；③ 引入算子可调安全面：可被下调回阻断值（重现本片缺陷）、可被上调削弱防 DoS 语义；④ 超出本片边界「只修上限与断言」。

### 2.3 对比

| 维度 | A 固定 256 MiB | B 参数化 |
|---|---|---|
| 改动面 | 2 常量 + 注释 + 断言 | + 契约/schema + 校验/文档/测试矩阵 |
| fail-closed 与 DoS 保持 | 完整保留 | 保留，但上限可被算子下调破坏可用性 |
| 增长余量 | 85%（1.85×） | 算子可控 |
| 配置面新增成本 | 零 | 高（触 §1.4） |
| 测试面 | 边界两向（§3.3） | + 配置解析/默认值/越界用例 |

### 2.4 推荐与风险标注

**推荐方案 A（固定 256 MiB）。** 理由：契约零改动前提成立；DoS 上界是产品级安全常量，与「pinned CLI 版本以代码常量固定」（`CONTRACTS.md:263`）同哲学——随产品版本走、不随算子配置漂移；参数化收益（未来免改代码）当前无法兑现其契约成本。**风险标注**：若 pinned CLI 未来增长 >85% 需再开修复片；届时按 §1.4 正式评估参数化。若停点 1 用户裁定改 B，则本片升级为「协议先行 + 实现」片，§4 结论重做——此为停点 1 明确裁项。

### 2.5 两常量统一还是独立取值

**独立取值、同值提高（均 256 MiB）。** 论证：
- 守卫侧 `managedExecutableMaxBytes` 守卫**所有**受管可执行体 spawn——提高它**只扩大接受面**（≤256 MiB 的对象可被摘要绑定），**不弱化拒绝**：>256 MiB 仍被 `NewBoundFile` 拒绝；摘要仍覆盖整个对象；身份比对（`FileID`）与 `ExecutableFileID` 引脚逐字不动。拒绝路径的 fail-closed 性在数值上是单调的。
- 独立理由：两常量分属 `adapters` / `guard` 两包、守卫两个不同语义面（§1.2）；统一需引入共享导出符号，使通用守卫耦合 Copilot 专用增长决策；未来探针侧若改流式摘要，不应拖动通用守卫。**注意**：只提探针侧不提守卫侧不是可选项（§1.3——修复必要条件）。

## 3 候选 b：同步面清单

### 3.1 代码改动

1. `internal/adapters/ai_probe_copilot_executor.go:29`：`copilotCLIExecutableMaxBytes = int64(64 << 20)` → `int64(256 << 20)`；:28 注释同步（注明 256 MiB 依据 = 真实 pinned CLI 144.8 MB 留 1.85× 余量 + 防 DoS 语义保留）。:41/:66/:722 零改动（值随常量）。
2. `internal/adapters/ai_install_proof.go:431`：零改动（引用同常量）。
3. `internal/guard/executable_binding.go:35`：`managedExecutableMaxBytes` 同步 → `int64(256 << 20)`；:32-34 注释同步。:73 零改动。
4. 常量导出（推荐，供 console 测试断言跟随，见 §3.2）：`copilotCLIExecutableMaxBytes` → `CopilotCLIExecutableMaxBytes`（仅名称首字母、注释与同包引用 3 处同步）。

### 3.2 测试改动

- `internal/console/ai_test.go:486`（注释）与 :493（`Truncate(64<<20 + 1)`）改法：**推荐**引用导出常量 `adapters.CopilotCLIExecutableMaxBytes + 1`，注释同步——保留「断言随上限走」的变异可证伪性（未来再调上限，断言若不跟则红）。备选：字面量 `256<<20 + 1`——改动最小，但变异检验弱化（再调上限该断言不红）。**此为停点 1 可裁项**；推荐前者。稀疏文件 `Truncate` 为 O(1)，测试时长不受 256 MiB 影响。
- 受影响但零改动的既有测试：`p83_fixround5_tester_test.go:93/:123`、`p83_fixround6_tester_test.go:29`（常量自动跟随）；`ai_probe_copilot_test.go:272` 等经 `CopilotCLIExecutableHash` 的用例不受影响（其文件远小于上限）。

### 3.3 新增 §13.1.2 回归测试设计（两向）

| 测试 | 放置 | 断言形态 |
|---|---|---|
| `TestP113ExecBoundAdmitsAtCap`（正常绑定向） | `internal/adapters/p113_exec_bound_tester_test.go`（新） | `Truncate(copilotCLIExecutableMaxBytes-1)` → `evidence.OpenBoundFile(path, copilotCLIExecutableMaxBytes)` 成功、`Hash` 可算 |
| `TestP113ExecBoundRefusesOverCap`（超限拒绝向） | 同上 | `Truncate(copilotCLIExecutableMaxBytes+1)` → `errors.Is(err, evidence.ErrBoundArtifactExceedsBound)`；变异契约：删除 `NewBoundFile` 的 `size > bound` 检查即红 |
| `TestP113GuardAdmitsAtCap`（守卫正常向） | `internal/guard/p113_exec_bound_tester_test.go`（新，`//go:build windows || linux`） | 稀疏文件 `Truncate(managedExecutableMaxBytes-1)`，先用 `OpenBoundFile(…, managedExecutableMaxBytes).Hash` 取期望摘要（免 256 MiB 内存物化），再 `verifyApprovedExecutable` 返回 `approved != nil, err == nil` 并 `Close` |
| `TestP113GuardRefusesOverCap`（守卫超限向） | 同上 | `Truncate(managedExecutableMaxBytes+1)` → `verifyApprovedExecutable` 返回 `errors.Is(err, ErrExecutableBinding)`；附句柄释放控制（照 `p83_fixround7_windows_test.go` T3c 的 rename 手法） |

console 侧：既有 `TestAICheckRefusesReceiverMismatchWithoutReadingStore` 的 `receiver-binding-refuses-…` 子测试改上限后即承担超限拒绝向；正常绑定向由同包既有正常大小用例 + adapters 新测试覆盖。守卫侧域 `p83Fix7ExecutableDomain`（`p83_fixround7_tester_test.go:26`）可复用。

### 3.4 文档回写（§13.1.18）

必改 = 台账 P113 段与完成记录 + 报告 `fix-agent-cli-exec-bound{,_EN}.md` + 证据包；不动 = DELIVERY_DIRECTIVE（v1.95）、门表、CHECKLIST、P112 挂起件 27 件与台账 P112 段、CONTRACTS/schemas（§4 论证）。

## 4 候选 c：契约先行判定（结论：零契约改动、零 schema 改动，§1.4 不触发）

### 4.1 CONTRACTS 逐字核验（2026-12-05 对盘）

- 全文 grep `64 MiB|64MiB|67,108,864|executableMaxBytes|MaxBytes`：**0 命中**。
- grep `MiB|上限|limit|bound|executable|可执行` 命中 10 处，逐处核验**均非可执行体字节上限**：`:116`（toolchain schema 声明来源/平台/executable probe，无大小数值）；`:192`（「资源/输出/时长必须可执行限制」= 限制须可执行/可配置，非数值上限）；`:216`（安装来源不可变证明：路径→文件身份→摘要，无字节上限）；`:220`（BYOK 零启动的「有界内存输出」——**有界对象是输出，非可执行体大小**）；`:224`（AgentRunner 摘要绑定 external CLI）；`:230`（argv 摘要口径）；`:257`、`:263`（pinned CLI **版本**以代码常量固定——版本而非字节上限）、`:399`（预算行）。
- 仓库内唯二「64 MiB 可执行体上限」文字出处在 P112/P113 证据与 P83 整改计划（A.3）——均为实现层设计，未上升为契约。

### 4.2 schemas 零改动

grep `bytes|size|MaxBytes` 命中 4 文件：`export-record`（`sizeBytes` 导出事实）、`hook`（`memoryBytes/outputBytes` 钩子资源限制）、`plan-preview`（`estimatedStoreBytes`）、`snapshot-manifest`（`sizeBytes` 事实）——均与本片常量无关。

### 4.3 上限是否属协议可观察行为：否

① 上限不进入任何 wire/store 记录（binding 摘要输入 = `profileHash+channel+executableHash`，不含大小）；② 拒绝分类稳定闭集不变（`CONTRACTS:220`「拒绝证据只用稳定闭集分类」——`cli_unavailable` 等分类逐字不动）；③ 唯一变化 = 错误文本中的字节数（`…at the 67108864 byte bound`→新值），而契约只要求**分类**稳定、不要求文本稳定；④ 对 ≤64 MiB 的既有对象，行为逐字节不变（拒绝集仅在高段收缩）。

### 4.4 结论与留痕

上限是 P83 安全整改引入的**实现级**防 DoS 措施（CONTRACTS 未收录）⇒ 数值调整属实现层参数调整，不属 §1.4「语义变化」⇒ 契约先行顺序不触发。**留痕位置**：本方案书 §4（判定原文）→ 停点 1 回执引述 → 台账 P113 段 → 报告 `fix-agent-cli-exec-bound{,_EN}.md`（⑧a 落盘）。

## 5 候选 d：规模与 ⑦ 档位确认

- **规模 M**：多文件行为变更（2 包代码 + 3 个测试文件、接受域扩大、有测试点）⇒ §5.2 中等行：①需 ②需 ③需 ⑤需 ⑥**必** ⑦**必** ⑧需 ⑨需。
- **高风险 ⇒ ⑦ 额度 1（终审）+ 3（复审）**：触 executable binding 守卫（安全语义：摘要绑定 / fail-closed / DoS）+ 机器状态（受管 spawn 路径）⇒ 按 §7.5 分档判定规则（同时命中多行取复审最多一行）取高风险行 1+3。
- **深度档命中论证（§5.2 选型矩阵）**：深度档判据 =「硬门/高风险轮次：A7/B2/B3/B4 级切片、安全/机器状态/协议语义、发布前终审」——本片命中「安全 / 机器状态」⇒ ⑦ = `gpt-6.2-sol` 主读（Sol 取 Max 须同轮授权——本片起跑消息已授权）+ `gemini-4-neon` Extra High 交叉复核（深水轮必配；本片为高风险轮次，起跑消息已声明 Neon 交叉；符合组合触发条款）。适用域排除句不适用（Sol 主读合法）。
- **⑥ 必做论证（§7.2.1）**：行为变更切片（改 `.go`、触进程治理/安全路径）⇒ 三条件之②不满足 ⇒ 启用；MAI ≤3 次（§7.2 成本上限）。

## 6 候选 e：模型与轮次表

| 角色 | 轮次 | 载体 / 限定名模型 |
|---|---|---|
| ① 架构 | 1（本次调用） | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（§2.2 架构师行） |
| ② 实现 | ≤3 | `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` |
| ③ 测试 | 1 | `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` |
| ⑤ 预审 | 1 + 1（整改后复审） | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（首选；备用 GLM-5.3 不启用） |
| ⑥ 独立扫描 | ≤3（必做） | `independent-reviewer` + `MAI Code 2 Flash (copilot)` |
| ⑦ 终审 | 1（终审）+ 3（复审） | `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 主读 + `Gemini 4 Neon (copilot)` Extra High 交叉复核 |
| ⑧a / ⑧b | 各 1 | `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` |
| GLM（批量辅助） | 可选、不设下限 | 起跑消息口径，本片不主动启用 |
| 盲审 | **不抽**（判定见下） | — |

**§7.7 必抽盲审触发词判定：不命中。** 触发词 = 所有权 / 停机 / **身份**语义。判定：本片改的是绑定**字节上限**（两常量 + 一处断言），不是判定逻辑本身——① 所有权边界（guard 提供包含与停机机制、adapter 负责 spawn、chain 决定路由）逐字不动；② 停机机制（job-close / 进程组）零改动；③ **身份判定逻辑**（`FileID` 比对、`ExecutableFileID` 引脚、digest 比对、identity 拒绝路径）逐字不动——上限只决定「多大以内的对象可以**参与**身份证明」，不改变身份证明的判定规则；提高只扩大接受集、拒绝集的判定方式不变且 fail-closed 保留。反方论点（接受集扩大 = 身份准入域变化）按字面不成立：§7.7 的「触及语义」指判定逻辑变化。**理由补充**：P112 已裁定「抽 1 次盲审」随 P112 复跑履行，覆盖 P112 的停机+身份双语义与按比例抽查窗口义务（最近 4 片触及面最广者）；本片 ⑦ 已配 Sol Max 主读 + Neon Extra High 交叉复核。**结论：建议不抽；此判定为停点 1 五项候选之一，交用户裁定——若裁定命中，则 +1 次盲审（GPT-5.3-Codex 常规档、不附清单、不占 1+3，先例 = P112 裁定）。**

## 7 与准则 / 契约的冲突自查

- §1.4 协议先行：不触发（§4 论证；上限非契约语义）。
- §7.5 额度：高风险行 1+3；⑥ ≤3；⑤ 1+1；① ≤1。超出即升级用户裁决，不自行加轮。
- §13.1.2 回归测试：两向回归已设计（§3.3）；「未执行测试/lint」将在 ④ 显式登记。
- §13.3.18 执行载体偏离：①⑤=`deep-reasoner`、②③⑧=`prfrail-*`、⑥⑦=`independent-reviewer`——全部符合 §2.2 载体绑定；⑦ 模型按 §5.2 选型矩阵取 Sol/Neon（载体不变）⇒ **无载体偏离**。预防性提示：②③ 派单必须显式传限定名 model（P112 D=1 教训），否则记 D + 附独立影响评估。
- **Medium+ 设计风险：无**（参数化被否、双常量同步、断言改法选导出常量，均已化解；残余不确定性列 §8）。

## 8 未知与风险清单

1. **256 MiB 对未来增长的充足性**：当前余量 85%（1.85×）；pinned CLI 若跨 2× 增长需再开片（低概率）。届时按 §1.4 评估参数化。
2. **参数化落点冲突**（仅当停点 1 改裁 B 时）：落点候选 = 链配置 `ai` 段（触 `CONTRACTS:222` + `chain.schema.json`）或 executor 构造参数（需改 console/`ai_preflight` 构造链）——本片不实现，若裁定改 B 则 §4 结论重做。
3. **`ai_test.go:486/:493` 改法**：导出常量（推荐）扩大 `adapters` 公共面 1 枚只读常量；字面量改法则削弱变异检验。停点 1 可裁项。
4. **稀疏文件可移植性**：`Truncate(256 MiB)` 在 NTFS/ext4 为 O(1)；CI 双平台均支持稀疏。低风险。
5. **错误文本数字变化**：`cli_unavailable` 文本中的 byte bound 数字改变——历史证据（P112 C1 存档）不受影响；契约只要求分类稳定（§4.3）。
6. **衔接风险**：修复 CI 绿后 P112 从 C1 复跑（a–e、盲审抽 1、8 次付费/190 沿用）；本片不触碰 P112 挂起件 27 件、台账 P112 段、次级阻断（管理员只读安装目录）。
