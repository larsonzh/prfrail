# P120 `S2-IDENTITY-EVIDENCE` · ① 前置设计方案书（契约修订候选）

> 角色：① 前置设计（只读研究 + 方案书落盘；未修改任何已跟踪文件、未执行任何 git 写操作）。
> 本件 = 停点 1 候选回执的输入材料；推荐不构成裁定，裁定权在用户。
> 落盘路径：`tmp/P120-S2-IDENTITY-EVIDENCE/01-proposal/01-proposal.md`（UTF-8、LF 行尾、无 BOM，主控之后补 BOM）。
> 日期：2026-12-10。下文所有条目号均为磁盘实测值；引文以磁盘原文逐字为准。

## §1 目标与范围

- **目标**：对 `docs/CONTRACTS{,_EN}.md` 的「受管身份写保护观测摘要域」段与「C6 判定路径」段做**域 / 向量扩法**，把 P115 的 IdentityKind / 令牌观测证据与 P116–P118 的 ACL 写保护证据域纳入**机器契约**；协议先行（CONTRACTS 双语 → schema / 合同 fixtures → 实现）。
- **范围**：本片输出候选方案书（域 / 向量扩法草案、实现波及面、schemas / fixtures 波及面、试点确认、模型与轮次确认），停于停点 1 报用户裁定；实现与验证留裁定后步骤。
- **边界（硬约束，全部继承起跑消息）**：
  - 本片**不解锁 S-G1 / S-G8**（ADR-044 附条件 (c) 延续：实施报告明写「B 段不解锁 S-G1 / S-G8」）；**不宣称解锁**；探针 0。
  - 零门表、零准则（v1.96 不动）、零 S-G 断言改写、不改 `docs/SECURITY.md`。
  - 不 touch 冻结文件（P114 / P115 / P116–P118 / P112 / P113 报告与证据包、CHECKLIST_v100 及更早快照）。
  - 契约扩法**不得弱化守恒语义**：给受管主体任一 mutation right ⇒ 仍 REFUSED 的表述保持 fail-closed，A-neg 守恒反例在契约与 fixtures 中保真。
  - 不 commit / push、不做 gitee、停于 ⑩ 报授权。

## §2 现状锚点（磁盘核实）

### 2.1 CN `docs/CONTRACTS.md`

- **四槽域段（实测 :233）**：

  > 受管身份写保护观测的摘要域为 `proofrail:agent-runner-policy-write-guard:2\n`（域版本 `:2`）；观察向量固定为四槽 `[策略目录 | 父目录 | 制品 | 锚]`，缺失的槽以规范空标记 `∅` 占位，槽序与槽数不随对象是否存在而变化，跨版本摘要不得比较为相等。

- **冻结锚 Shape 段（实测 :231，位于四槽域段之前一段）**：

  > 冻结策略制品在装配期封存时，其摘要锚必须以 `managedWriteProofShape` 记录 `ManagedWriteProofShape`（闭集仅 `creation` 与 `reuse`）；重入复验按该 Shape 重建同域并逐字节对证，字段缺失或取值未知一律拒绝（fail-closed），既有锚不迁移。

- **「C6 判定路径」段（实测 :241 起，单条长段）**，与本片相关的前后两段逐字摘录：

  > （C6 定义）C6 指每 requestId 的 R/C 记录文件作为槽文件在首次派发前预建：目录项一次性建立、此后永不重建或替换；发布 = 槽内写 payload + 数据 flush + 槽内头标志提交（payloadLen 0→len）+ 头 flush，可见性以槽内头标志界定而非目录项创建（出处 `docs/validation/t027-windows-publication-durability.md:28`、`docs/ADR_REGISTER.md:23`）。

  > （激活语义）槽路径仅在「构建携带槽实现」且「该 store 本次 `PrebuildReplaySlots` 成功完成（首次预建或重开核验）」两者同时成立时对该 store 启用；构建携带实现但未预建成功的 store（含未调用预建的非生产入口）维持普通记录路径逐字不变；预建失败留下的部分空槽不改变该判定，重开仍按「从未预建」幂等核验补建。

- **VM 等价句段（实测 :228，同条内）**：

  > 虚拟机、模拟器或 CI runner 只有在能证明目标内核、架构、文件系统、进程、权限与网络边界等价时才可作为对应平台的完整 enforcement 证据，否则只用于开发反馈或能力探测，不得产生正式 compatible 结论。平台专属代码通过窄接口和按平台实现隔离，共享 wire、状态机和 fail-closed 语义不得依赖 Windows 命令或路径。

### 2.2 EN `docs/CONTRACTS_EN.md`

- **四槽域段（实测 :227）**：

  > The digest domain of the managed-identity write-protection observation is `proofrail:agent-runner-policy-write-guard:2\n` (domain version `:2`); the observed vector is always the four fixed slots `[policy directory | parent directory | artifact | anchor]`, an absent slot is written as the canonical empty marker `∅`, and the slot order and count do not vary with which objects exist, so digests from different domain versions are never compared as equal.

- **冻结锚 Shape 段（实测 :225，比 CN 位置提前两条）**：

  > When the frozen policy artifact is sealed at assembly, its digest anchor must record `ManagedWriteProofShape` in `managedWriteProofShape` (closed set: `creation` and `reuse` only); re-entry re-verification rebuilds the same domain from that shape and compares byte for byte, refusing a missing or unknown value (fail-closed), and existing anchors are not migrated.

- **「C6 Decision Path」段（实测 :235 起，单条长段）**，起始句逐字摘录：

  > **C6 Decision Path**: (C6 definition) C6 means that, per requestId, the R/C record files are prebuilt as slot files before the first dispatch: the directory entry is established once and is never rebuilt or replaced afterwards; publication = write the payload inside the slot + data flush + in-slot header-flag commit (payloadLen 0→len) + header flush, and visibility is defined by the in-slot header flag rather than by directory-entry creation (sources `docs/validation/t027-windows-publication-durability.md:28`, `docs/ADR_REGISTER.md:23`).

- **VM 段（实测 :222）**：

  > A VM, emulator, or CI runner may provide complete enforcement evidence for a target platform only when target-kernel, architecture, filesystem, process, permission, and network-boundary equivalence is proven; otherwise it provides development feedback or capability-probe evidence only and cannot produce a compatible verdict. Narrow platform interfaces isolate platform-specific code, while shared wire formats, state machines, and fail-closed semantics remain free of Windows command and path assumptions.

### 2.3 锚点漂移标注

- **schemas 计数漂移**：起跑口径称「schemas/ 目前 41 个 schema 文件」，磁盘实测 = **38 个**（`Get-ChildItem -File | Measure-Object`）。差额 3 无磁盘对应物，本角色按实测 38 记账；该漂移不影响任何候选判定，仅如实登记。
- 其余锚点（:233 / :231 / :241 / :228、:227 / :225 / :235 / :222、DIRECTIVE :1099、OB-156 登记位）全部命中，无漂移。

## §3 候选 a —— 域 / 向量扩法草案

### 3.1 选项 A（加法式新域）—— 推荐

- **形态**：新增独立观测域，候选域名（二选一，待用户裁定）：
  - `proofrail:agent-runner-policy-write-guard-identity:1\n`（本角色倾向：与既有域同前缀，语义 = 「写保护观测的受管身份半面」）；
  - subject 变体 `proofrail:agent-runner-policy-write-guard-subject:1\n`（突出「观测主体」语义，与 P115 实现里 `Subject` 命名对齐）。
- **纳入机器契约的内容**：IdentityKind 闭集 `current/dedicated/restricted/appcontainer`；令牌来源与 SID 证据（dedicated = `CredReadW`+`LogonUserW(BATCH)`、restricted = `CreateRestrictedToken` 闭集语义）；观测函数按受管令牌判定（spec.Kind 与令牌句柄一致绑定，不一致即拒）；平台口径（Windows = 受管令牌 impersonate 探测；Linux / 其他 = 仅 current 可观测、任何非 current 请求拒绝）。
- **守恒句处理**：四槽域段与跨版本不等式句**逐字不动**（域版本不升）；「C6 判定路径」段与冻结锚 Shape 段各做**加法式引用句**（指明新域独立存在、不参与四槽向量、不与 :2 摘要比较相等）。
- **风险**：**Medium**。裁定点 = 域名二选一；域增殖治理（新域引入后既有 38 schema / 合同 fixtures 零变更，但需长期注释防混淆）；与 :228 平台等价句的接线必须在契约明写（见 3.5）。

### 3.2 选项 B（扩槽升版）

- **形态**：四槽向量扩为更多槽（加入身份槽与 ACL 供给证据槽），域版本 `:2`→`:3`。
- **后果**：既有锚 fail-closed 拒绝 +「既有锚不迁移」句 ⇒ **历史 P85 / P109 锚重读一致性风险**（历史证据包内锚与新版无法重读对证；任何既有冻结锚在复验时必拒）。
- **风险**：**High**。裁定点 = 是否接受历史锚重读断裂（若接受需用户明示豁免口径并登记，不得作先例）。

### 3.3 选项 C（仅叙述不改域）

- **形态**：只在叙述句层面补写身份 / ACL 证据事实，不新增机器域。
- **风险**：**Medium**。可能被 ⑦ / 用户判为「未纳入机器契约」（无域 ⇒ 无摘要 ⇒ 无法机械判定），与「纳入机器契约」的起跑目标相悖。

### 3.4 ACL 写保护证据（P116–P118）的两个子选项

- **纳入对象**：显式 DACL（含 `P` 保护位 / `D:` 空拼写段）、deny ACE（策略目录双 ACE + run root 非继承 deny）、成对 apply / revert + 基线 SDDL 恢复、P118 恢复零差异判定（存在性 → DACL 存在性对等 → 显式 DACL 全等；空白 / 非法 SDDL 一律 throw）。
- **子选项 1（独立域）**：候选域名 `proofrail:agent-runner-policy-write-guard-acl:1\n`；风险 **Medium**（第三域命名裁定 + 域增殖）。
- **子选项 2（并入叙述）**：不立域，把 ACL 供给纪律作为 C6 判定路径段或四槽域段的加法式叙述句（供给机器证据不入摘要、由 `apply-policy-acl.ps1` / 守卫腿测试承载）；风险 **Medium**（机器契约承载强度弱于独立域）。
- **本角色倾向**：ACL 供给证据是**过程性机器纪律**（apply/revert 成对、基线恢复零差异），其判据由脚本与守卫腿测试承载已足够；若用户裁定「全量进机器契约」，则与 3.1 新域并列立域。

### 3.5 必须回答的两问

1. **域版本号升不升**：选项 A / C 不升（`:2` 与跨版本不等式句逐字不动）；选项 B 升 `:3`（含全部既有锚 fail-closed 后果）。
2. **与 :228 VM 等价句的口径关系**：**不得弱化平台等价**。身份 / ACL 证据是 Windows 面事实；Linux 半面守恒——Linux 腿维持 mode / ownership / POSIX ACL 观测，**不得跨平台继承结论**（任何 Linux 观测不因 Windows 证据通过而改判；同一候选跨平台摘要仍不可比较为相等）。新域契约句必须显式写「该域证据按平台半面各自独立判定、无跨平台继承」。

### 3.6 停点 1 需用户裁定的点（汇总）

- A-1：选项 A / B / C 三选一（本角色推荐 A）。
- A-2：若 A，域名二选一（推荐 identity 变体）。
- A-3：若 A，ACL 证据走子选项 1（独立域）还是子选项 2（并入叙述）；本角色倾向子选项 2。
- A-4：若 B，历史 P85 / P109 锚重读断裂豁免口径（默认不可接受，本角色不推荐）。

## §4 候选 b —— 实现波及面

### 4.1 现状代码面（磁盘核实）

| 文件 | 关键点 | 实测位置 |
|---|---|---|
| `internal/adapters/agent_runner_policy_write_guard_domain.go` | 域常量 `managedAgentPolicyWriteProofDomain = "proofrail:agent-runner-policy-write-guard:2\n"`；build tag `linux || windows` | :20（注释 :5 起） |
| `internal/adapters/agent_runner_policy_write_guard.go` | 空标记 `managedAgentPolicyDomainEmptySlot = "∅"`；current 身份入口（五参形式，委托 identity-aware 入口并传 `IdentityCurrent` + 零令牌） | :64、:128 附近 |
| `internal/adapters/agent_runner_policy_write_guard_windows.go` | 身份缝：`managedAgentPolicyDomainSubjectForIdentity`（kind / 令牌一致绑定）；导出入口 `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity(directory, directoryID, parent, parentID, files, spec guard.ProcessIdentitySpec, token syscall.Handle)`；current 形式 :74、identity-aware 中间层 :81 | :74、:81、:89–:104 |
| `internal/adapters/agent_runner_policy_write_guard_unix.go` / `_other.go` | identity-aware 入口拒绝非 current（`cannot be observed on this platform`） | :35 / :25 |
| `internal/console/agent_runner_policy.go` | 冻结锚 DTO `agentRunnerFrozenPolicyAnchor`（字段 `ManagedWriteProof` + `ManagedWriteProofShape`，闭集 creation/reuse）；封存 `persistAgentRunnerFrozenPolicyProven`（:373，含测试缝 :365）；复验 `agentRunnerReverifyManagedWriteProof` :1009；Shape 校验 `agentRunnerValidateAnchorShape` :845；生产装配两处调用五参 current 形式 | :158/:176/:190/:204、:373、:775、:987、:1009、:845 |
| `internal/console/runtime_agent.go` | `managedWriteProof` 未导出测试缝（生产恒空，:148–:166 注释明写） | :148、:166 |
| `internal/guard/process.go` | `IdentityKind` 闭集 `current/dedicated/restricted/appcontainer`、`ProcessIdentitySpec` | :47–:63 |
| `internal/guard/process_windows.go` | `deriveManagedIdentityToken`（dedicated = CredReadW + LogonUserW(BATCH)；restricted = CreateRestrictedToken）；`procCreateProcessAsUserW` | :291、:98 |

### 4.2 各选项代码改动清单

- **选项 A**：
  - `agent_runner_policy_write_guard_domain.go`：新增新域常量 + 注释（build tag 不变）；**不动** :20 既有常量。
  - `agent_runner_policy_write_guard.go` / 平台三半面：**零必需改动**（P115 已落地 identity-aware 入口与平台拒绝语义）；仅当新域观测要接入冻结锚时才在 `agent_runner_policy.go` 加字段（本片不预做，留 S2-SG8-REVALIDATION 之前的接线片）。
  - `agent_runner_policy.go`：零改动（本片）；若停点 1 另裁「锚 DTO 增记新域摘要」则 :176–:204 加可选字段 + 复验对证（fail-closed，字段缺失拒绝），**该扩法同样不得改变四槽域 :2 摘要**。
  - 结论：A = docs + 常量声明为主，代码面最小。
- **选项 B**：
  - `agent_runner_policy_write_guard_domain.go` :20 升 `:3`；`agent_runner_policy_write_guard.go` 槽构造（:64 起）扩槽；`agent_runner_policy_write_guard_windows.go` / `_unix.go` / `_other.go` 三半面同步；`agent_runner_policy.go` Shape / 复验 / DTO 同步；`runtime_agent.go` 测试缝口径同步。波及全链、High。
- **选项 C**：零代码改动（docs-only）。

### 4.3 测试波及

- 现有测试件（全部磁盘核实）：`internal/console/p85_r4_m15_m17_shape_tester_test.go`（`TestP85R4M15ShapeDecidesWhichDomainIsSealed` :137、`TestP85R4M17ShortDomainShortcutIsGone` :226）、`internal/console/p85_r6_slot_order_test.go`（`TestP85R6SlotOrderMatchesTheContract` :126）、`internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go`（8 个测试函数）、`agent_runner_policy_write_guard_seam_windows_test.go`（3 个）、`internal/guard/process_identity_windows_test.go` / `process_identity_linux_test.go`。
- 选项 A：上述**全部零改动**（新域不与四槽向量比较）；新增 1–2 个测试钉住新域常量（闭集 kind 与令牌一致绑定、非 current 平台拒绝）。
- 选项 B：上述 shape / slot-order / 三半面测试**全量更新**（High 工作量）。
- 选项 C：零改动。

### 4.4 docs-only 是否可行的判定条件

- 机器契约必须由代码 / 测试承载的**最低程度** =（i）新域常量存在于代码并被测试引用（域字符串不会漂移）；（ii）观测按受管身份判定有测试（P115 已满足，`identity_windows_test.go` / `seam_windows_test.go`）；（iii）A-neg 守恒反例有测试（P115 A-neg(A1)：REFUSED + digest 非空，`s2-managed-identity.md` §3 / §6 已登记）。
- **判定**：选项 A / C 的契约句本身 docs-only 可行（(ii)(iii) 已由 P115 落地）；但「纳入机器契约」必须至少补 (i) 的测试钉住，否则只能判为叙述。选项 B 的 docs-only 不可行（必须代码同步）。

## §5 候选 c —— schemas/ 与合同 fixtures 波及面

### 5.1 schemas/ 现状（实测 38 个，无 policy-write-guard 相关）

- 38 个 schema 文件（清单略，`Get-ChildItem -File` 计数 38）；grep 全目录无 `write-guard` / `write_guard` / `WriteProof` 命中 ⇒ **当前无任何 schema 覆盖 policy-write-guard 域**。
- 冻结锚与写保护观测均为 store-local 载体（不进 wire、不参与 R/C recordHash），故**不一定需要新 schema**：选项 A 建议不立新 schema（由叙述 + Go 测试 + 合同 fixtures 承载）；若用户裁定要 schema 化，新增 `agent-runner-policy-write-guard-identity.schema.json`（Low–Medium 维护面）。

### 5.2 testdata/contracts 现状（三目录）

- `invalid/`：`agent-runner.json`、`ai-availability.json`、`core-config.json`、`evidence-transactions.json`、`operator-interaction.json`、`product-records.json`、`runtime-records.json`、`semantic-rules.json`。
- `valid/`：`agent-runner.json`、`ai-availability.json`、`core-config.json`、`evidence-transactions.json`、`operator-interaction.json`、`product-records.json`、`runtime-records.json`、`semantic-scenarios.json`。
- `vectors/canonical.json`。
- 消费工具：`tools/contracts/`（`validator.js` / `check-contracts.js` / `contracts.test.js` + semantic 层）；fixture 元数据六键（`expected/fixtureId/instance/reason/rejectionLayer/schema`）+ 可选 `expectedSemanticErrors`。
- **波及判断**：`agent-runner.json`（正 / 负例）与 `semantic-scenarios.json` 最可能波及；`evidence-transactions.json` 仅当新域作为证据记录进 wire 时波及（本片不涉及）；其余 fixtures 不波及。

### 5.3 建议 fixtures 形态（随选项 A 落地）

- **正例**：identity 观测摘要合法实例——kind ∈ 闭集、令牌来源 / SID 证据字段齐全、摘要按新域计算（若 schema 化则过 schema + 语义层；否则入 `semantic-scenarios.json` 语义层）。
- **负例**：kind / 令牌不一致（current 带令牌、restricted 无令牌）、kind 取闭集外值、域版本错拼 —— 全部 REFUSED（rejectionLayer = schema 或 semantic）。
- **A-neg 守恒反例**：给受管主体任一 mutation right（如策略目录对 subject 授 `FILE_ADD_FILE`）⇒ 仍 REFUSED + digest 非空（P115 A-neg(A1) 口径保真；fixture 断言 `expected = reject` 且理由携带 REFUSED 分类）。
- **守恒句保真**：fixtures 不得出现「授权后变通过」的任何形态；正例只允许「无可获 mutation right」场景。

## §6 候选 d —— 试点确认（非试点）

> 依据 `docs/DELIVERY_DIRECTIVE.md` §12.1（实测 :1099 起）。

- **① 选择标准四条逐条对照**：
  1. 「首选中等复杂度、行为变更类切片（真门禁、真审查、成本可控）」——本片 = 契约修订片，若含条件实现则中等复杂度，但主体是协议先行修订，非行为变更实现片；
  2. 「避免首个试点就是高风险切片或纯文档切片」——本片属契约语义片（触协议语义，P114 裁定 d 明言），不是实现面试点的最佳对象；
  3. 「新准则或重大修订后，首个切片应为试点」——本准则 = v1.96 既有准则，非新准则 / 重大修订；
  4. 「以 `[SLICE]` 起跑 ⇒ 按顺延条款处理（评估顺延至下一片并台账登记『试点顺延』）」——本片以 `[SLICE]` 起跑。
- **② 双轨① 记录（2026-12-03，P110，ADR-051）**：P109 `S2-ENFORCEMENT-ASSEMBLY` 试点收尾按 §12.1 五项指标全部达标 ⇒ 双轨① 成立——本准则**视为通过试点**；DR-FIX 的复评**转为记录项**、不再触发本节回退；**试点顺延序列终结**。
- **③ 试点顺延独立登记位现状 = 第 33 次（OB-156 台账条目）**：OB-156（§12.4 台账，实测条目 :1304）=「试点继续顺延第 33 次（P108 步骤 0 独立登记）」。
- **结论**：试点顺延序列已因双轨① 终结 ⇒ **本片不挂试点指标、无需顺延登记**；四条选择标准的第 4 条「顺延」在双轨① 之后不再适用（无序列可顺延）；本片为评估 / 契约修订类，亦不构成新试点起点（依据第 1、2 条）。

## §7 候选 e —— 模型与轮次确认（照录不改）

- 主控 DeepSeek V4 Pro Max 全程一档（起跑已定）。
- ①⑤ 1+1。
- ⑥ MAI Code 2 Flash ≤3。
- ⑦ GPT-6.2 Sol Max 深度档 1+3 + Gemini 4 Neon Extra High 交叉 1。
- 盲审抽 1。
- GLM ×4。
- ③ 实派 ≥1。
- 只确认、不得中途升档。

## §8 风险清单

> FINDINGS 口径：以下候选路径风险共 **7 项**（High ×2 / Medium ×5），其中 6 项**须用户停点 1 裁定**；首行为本表 FINDINGS 汇总，非裁定。

| 编号 | 候选路径 | 风险 | 处置 |
|---|---|---|---|
| R-1 | 选项 B 扩槽升版 ⇒ 既有锚 fail-closed 拒绝 +「既有锚不迁移」⇒ 历史 P85 / P109 锚重读一致性断裂 | **High** | 须用户停点 1 裁定（默认不推荐） |
| R-2 | 选项 B 实现波及全链（域常量 + 三半面 + DTO + 复验 + 测试全量更新） | **High** | 随 R-1 裁定 |
| R-3 | 选项 A 新域名命名（identity vs subject 变体）+ 域增殖治理 | **Medium** | 须用户停点 1 裁定 |
| R-4 | 选项 C 仅叙述不改域 ⇒ 可能判为「未纳入机器契约」 | **Medium** | 须用户停点 1 裁定 |
| R-5 | ACL 证据独立域 vs 并入叙述（机器契约承载强度差异） | **Medium** | 须用户停点 1 裁定 |
| R-6 | 新 schema / fixtures 维护面（若裁定 schema 化 / 全量进契约） | **Medium** | 须用户停点 1 裁定 |
| R-7 | :228 平台等价口径被弱化（身份 / ACL 证据跨平台继承） | **Medium** | 契约句显式禁止跨平台继承即可消解，**无须裁定**（写作纪律项） |

## §9 收尾声明

- 本片 ① 只读研究 + 方案书落盘；未修改任何已跟踪文件、未执行任何 git 写操作、未 commit / push。
- 推荐（选项 A + 子选项 2 + 新域 identity 变体）不构成裁定；停点 1 的七项裁定点见 §3.6 与 §8，裁定权在用户。
- 全部磁盘条目号与引文由本角色逐字核实；锚点漂移仅 schemas 计数一项（41 → 38），已如实登记。
