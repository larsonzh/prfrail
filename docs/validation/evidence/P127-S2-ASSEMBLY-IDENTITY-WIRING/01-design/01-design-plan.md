# P127 ① 方案书：S2-ASSEMBLY-IDENTITY-WIRING（三缺口实现方案 · 只读设计）

- 切片：`S2-ASSEMBLY-IDENTITY-WIRING`（P127；来源 = P126 报告 §19 立项建议 + P124 报告 §7 解锁路径缺口三项）
- 角色：① 架构（deep-reasoner）；只读设计，不改任何仓库文件；本文件落 `tmp/P127-S2-ASSEMBLY-IDENTITY-WIRING/01-design/01-design-plan.md`。
- 输入依据（磁盘为准，行号仅定位提示）：`docs/CONTRACTS{,_EN}.md` 现行段（:231/:235/:237/:239/:241/:243/:245/:247 一带）、P126 报告 §7.3/§19、P124 报告 §7、P120/P111 报告、`docs/t027/CHECKLIST_v107{,_EN}.md` §四/§六、`docs/t027/REMAINING_SLICES{,_EN}.md` P127 段、`docs/ADR_REGISTER{,_EN}.md`（ADR-044/045/049/051/052）、`docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.96）§2.2/§2.4/§5.2/§7.5/§7.7/§12.1/§13.1.8、P126 证据包 `02-contract/contract-revision-record.md`（A1–A5/B1–B2/C1 编号权威出处）。
- 硬约束（本方案全部遵守）：CONTRACTS 零修订；准则 v1.96 不动、门表零改动、S-G 断言零改写、schema/fixtures 零改动（157）；生产构造三前置成立前保持 `current`；不宣称 Windows/`RecordRequest` proven；身份观测域接入三态；受管令牌同源同绑定；ACL 供给纪律；G4b/G6-4；DR-23 观察口径；环境 = Windows 本机、非提升、无 VM、无代理、探针 0、提升腿 UNCOVERED（引用 P124，不重测）。

---

## 0 结论摘要与裁定建议

- 三缺口落地形态：**Gap 1 = 选择面边界实现为「门禁 + 管道」（不加 CLI 旗标）**；**Gap 2 = Step 6b 身份感知观测全链接入（三态锚 + 单一令牌租约）**；**Gap 3 = Windows 耐久等级改为证据驱动解析 + 记录类分档（生产零证据 ⇒ 恒 `unproven`）**。
- 三前置在本片后的真值（Windows 本机）：① Step 6b 身份感知观测已接入 = **真**（Gap 2 落地）；② ACL 供给纪律生效且准入经身份观测域证明 = **假**（供给+准入周期不在本片范围，结构式 false，fail-closed）；③ （平台×前提）发布耐久 `proven` = **假**（本片只落证据机制，零真实证据）。⇒ 任何非 `current` 选择在本机**恒被拒绝**，且拒绝先于 run-root 标记、零足迹、绝不静默降级。
- 关键裁定点（交停点 1，见 §11）：a-i 选择面形态（管道 or 旗标）；a-ii 令牌租约解读（单一租约 or 两次派生）；a-iii 身份域摘要体形状（kind 前缀）。
- 不宣称：本片不解锁 S-G1/S-G8、不使任何（平台×前提）等级变为 `proven`、不产出准入证据、不重测提升腿。

---

## 1 契约锚点与三缺口（引原文，不改一字）

### 1.1 身份观测域接入三态（A2，CN `:231` / EN `:225`）

> 装配期封存若在锚中携带身份观测摘要，则该摘要必须以本域重建并逐字节对证（与四槽域摘要各自独立重建、永不比较为相等）；身份观测域接入冻结锚装配与复验的形态按三态区分：一、确认未接入（历史旧锚）：仅按既有四槽域规则复验，不得因缺少身份观测摘要被误拒；二、已接入且已确认：必须封存身份观测摘要，复验时摘要缺失、不可重建或不一致一律失败关闭（fail-closed）；三、已接入未确认或接入状态无法确认：无论摘要是否存在，一律失败关闭（fail-closed）。既有锚不迁移、不追溯补签。

实现要点（Gap 2）：锚新增 `identityWriteProof` 字段（`omitempty`）；「确认未接入」的独立确认方式 = **接线后构建封存受管身份锚时无条件写入该字段** ⇒ 字段缺失只可能来自未接线上下文（历史旧锚或 `current` 运行），是构造性确认而非「缺摘要推定」；受管运行遇无字段锚 = 三态三 fail-closed；`current` 运行遇带字段锚 = 不一致 fail-closed。

### 1.2 身份观测域（A3，CN `:235` / EN `:229`）

> 受管身份写保护观测的**身份观测域**为 `proofrail:agent-runner-policy-write-guard-identity:1\n`（域版本 `:1`），独立于四槽观测域存在，二者摘要永不比较为相等。……生产接入落地前不产出本域摘要，接入落地后的摘要义务由接入语义句定义。

实现要点：本片首次产出 `:1` 摘要（仅受管身份封存路径）；四槽 `:2` 域常量与摘要路径逐字不动；两域摘要不等式用钉住测试固化。

### 1.3 受管令牌来源与生命周期（A4，CN `:235` / EN `:229`）

> 受管令牌来源与生命周期：身份观测所用受管令牌必须与 spawn 所用受管令牌同源同绑定（kind 与令牌一致，绑定不一致即 fail-closed）；观测令牌的派生与关闭遵循受管进程令牌生命周期纪律——用完即关、不跨 run 复用，派生失败绝不回落操作员令牌。

实现要点：run 级单一令牌租约（Gap 2 §3.4）；观测与全部串行 spawn 共用同一主令牌；run 结束即关；派生失败 fail-closed（沿用 `deriveManagedIdentityToken` 不回落的既有语义）。

### 1.4 ACL 供给纪律与准入判据（A5，CN `:237` / EN `:231`）

> 在受管身份下执行 ACL 供给时，供给目标 SID 为该受管身份 SID；供给完成后，仅当以同一绑定的受管令牌完成身份观测域（而非仅四槽域）观测，并证明受保护对象上的适用 mutation rights 均被拒绝（未残留可写权限），才可作为该身份的准入证据；观测因发现 mutation right 判 REFUSED 时不得作为准入证据（仍仅供拒绝证据携带）。

实现要点：本片只落「同一绑定令牌的身份观测域观测」这一半（Gap 2）；供给执行 + 准入证据周期**不在本片**（C1 前置二结构式 false，见 §2.3）；`REFUSED 不作准入证据` 用测试钉住（观测报 REFUSED ⇒ 封存失败 ⇒ 永远不可能成为准入证据）。

### 1.5 生产身份选择面边界（C1，CN `:239` / EN `:233`）

> **生产身份选择面边界**：……可选择值必须属于身份观测域的 IdentityKind 闭集；默认与缺省 = `current`。选择面的实现与对外启用由后续实现子片承担；实现落地前生产构造保持 `current`、不得静默切换身份。任一非 `current` 选择以三条前置同时成立为生效边界：该平台 Step 6b 身份感知观测已接入（身份观测域接入语义句）、受管身份 ACL 供给纪律已生效且供给完成后经身份观测域按准入判据证明适用 mutation rights 均被拒绝（受管身份供给纪律句）且该（平台 × 前提）发布耐久等级为 `proven`（升级路径句）；任一前置不满足即拒绝该选择（fail-closed），绝不静默降级为 `current` 放行。

实现要点（Gap 1）：本片实现「门禁 + 管道」，**不对外启用**（见 §2.1 论证）。

### 1.6 Windows 耐久升级路径（B1 CN `:245`/EN `:239`、B2 CN `:243`/EN `:237`）

> **Windows 升级路径（协议前置清单）**：……升级前置 = (i) 本节的协议先行修订已完成并通过独立评审；(ii) 该（平台 × 前提）证据满足本节三要件（可复现注入或对照证据、区分力门、机制证据），允许集按附件 C 逐轮可复算且无真孤儿；(iii) 不存在可归属反例。……升级只解除该证据所覆盖记录类对应的拒绝（记录类覆盖边界：C6 证据仅覆盖 R/C 槽记录类；其他记录类须各自证据覆盖，不得由 C6 证据外推）……

实现要点（Gap 3）：前置 (i) 已由 P126 完成（引用，不重审）；(ii)/(iii) 本机不可满足（见 §4.2）；代码把等级常量改为证据驱动解析，并把耐久门按记录类分档，杜绝 R/C 证据外推。

---

## 2 Gap 1 设计：生产选择面边界 C1（门禁 + 管道，不加旗标）

### 2.1 形态决策与论证（裁定点 a-i，推荐 A）

- **推荐 A（本方案）**：选择面 = **装配级门禁 + 管道**，不新增 CLI 旗标、不新增链配置字段。`cli.go:721` 的 `AgentRunnerCLIOptions` 构造**保持零值 `Identity`（= current）逐字不变**；`AgentRunnerCLIOptions.Identity` 仍是装配身份唯一来源（P123 已钉住）。
- **理由**：① ADR-052 明记「不引入 K3.1 Pro 对照案的……CLI 旗标设计」——本片加旗标与该登记冲突，除非另行裁定；② 本机前置三恒假 ⇒ 旗标任何非 `current` 取值只能得到拒绝错误，对外暴露一个「恒拒绝」的旗标是误导性 UI；③ C1 只要求「实现落地前生产构造保持 current、不得静默切换」，门禁 + 管道完全满足且零外部面；④ 契约把「对外启用」留给后续实现子片，本片是第一实现子片，承担「实现」、把「对外启用」留给前置二/三可成立的后续片，与本片环境事实一致。
- **替代 B（记录在案，供停点 1 裁定）**：`prfrail run --identity <kind>`（闭集值 + 默认 current），走同一门禁；本机非 `current` 恒拒绝。代价：与 ADR-052 登记冲突需另行裁定、帮助文本与报告新增面、UX 误导风险。

### 2.2 门禁实现（新文件 `internal/console/agent_runner_identity_selection.go`）

```go
// ErrAgentRunnerIdentitySelectionRefused 是可识别的选择面拒绝哨兵；任何非
// current 选择在三前置缺一时返回本错误（errors.Is 可识别），绝不静默降级。
var ErrAgentRunnerIdentitySelectionRefused = errors.New("AgentRunner identity selection refused")

// agentRunnerValidateIdentitySelection 评估 C1 三前置。current（零值）恒通过；
// 非 current 逐项评估并按固定顺序拼接缺失前置清单，任一缺失即拒绝。
func agentRunnerValidateIdentitySelection(spec guard.ProcessIdentitySpec, platform string) error

// 三前置的平台级来源：
func agentRunnerStep6bIdentityAwareObservationWired(platform string) bool
//   windows -> true（Gap 2 落地后）；其余 -> false（Linux 半面只可观测 current，
//   非 current 请求一律拒绝 = 未接入；其它平台无观测实现）。
func agentRunnerManagedProvisioningAdmissionInEffect() bool
//   本片恒 false：ACL 供给执行 + 准入证据周期未实现（A5 后半句义务）。
//   结构式 false 的注释必须引用 A5 原文，不得写成「未计划」。
```

- 调用点：`ExecuteAgentRunnerRun`（`internal/console/runtime_agent.go`）在 `ctx.Err()` 检查之后、Step 0（`EvaluateT027BReadiness`）之前调用；拒绝先于探针许可、run-root 标记与任何磁盘足迹（与 P83 T1 的「拒绝即无 run 状态」同口径，错误文本注明 `no run state was created`）。
- 前置三来源：`adapters.PublicationDurabilityFor(runtime.GOOS, "", adapters.RecordClassRequestCompletion) != adapters.PublishDurabilityProven`（Gap 3 导出的解析函数；生产零证据 ⇒ 恒 unproven）。
- 拒绝文本固定列出缺失前置（`step 6b identity-aware observation not wired for this platform` / `managed-identity ACL provisioning admission not proven` / `(platform × premise) publication durability not proven`），可机械核验、不含 argv/秘密/路径。
- **不静默降级保证**：门禁只读 `spec`，绝不改写 `options.AgentCLI.Identity`；测试钉住「拒绝后 options.Identity 仍为原值」。

### 2.3 前置二的状态声明（不实现项 + fail-closed 理由）

- ACL 供给执行（deny ACE 双供给、apply/revert、基线恢复）的机器纪律与守卫腿测试属 P116–P118 资产；**本片不实现供给触发与准入证据周期**。原因：① 供给后准入证据必须用同一绑定受管令牌的身份观测域观测证明「适用 mutation rights 均被拒绝」，而本片无提升腿、探针 0（dedicated 面 UNCOVERED）；② C1 前置三已恒假，供给周期的落地不改变任何可观测行为，先做会扩大波及面且无验证出口；③ 契约把准入证据义务写在「供给完成后」时序内，本片不触发供给即不触发该义务。
- fail-closed 后果：门禁前置二恒 false ⇒ 非 `current` 选择恒拒绝（拒绝证据可识别、可测试）。Gap 2 的观测半面即前置二未来实现所需的全部底层能力，本片先落能力、后接周期。

### 2.4 Gap 1 测试

- 单元（新文件 `agent_runner_identity_selection_test.go`）：零值 spec 通过；非 `current` 在 windows+零证据下拒绝且错误命名前置三（与前置二）；`agentRunnerStep6bIdentityAwareObservationWired=false` 时命名前置一；三前置全真（测试注入）时返回 nil；拒绝不改变传入 spec；`errors.Is(err, ErrAgentRunnerIdentitySelectionRefused)` 成立。
- 装配级：非 `current` 装配在 run-root 目录**未创建**时即返回门禁错误（零足迹断言）。

---

## 3 Gap 2 设计：Step 6b 身份感知观测接入（A1–A5）

### 3.1 锚结构扩展（不迁移既有锚）

`internal/console/agent_runner_policy.go` 的 `agentRunnerFrozenPolicyAnchor` 新增一个字段：

```go
// IdentityWriteProof 是装配期封存的身份观测域摘要（:1 域，仅受管身份运行时
// 非空）。omitempty 使 current 运行与历史旧锚的载荷逐字节不变：既有锚不迁移、
// 不追溯补签（CONTRACTS :231 三态）。
IdentityWriteProof string `json:"identityWriteProof,omitempty"`
```

- `agentRunnerValidateAnchorShape` 扩展：`IdentityWriteProof` 非空且非 `evidence.ValidHash` ⇒ 拒绝（fail-closed，三态三的锚字段面）。
- `agentRunnerFrozenPolicyAnchorPayload` 无需改动（canonical 编码自动带上/省略该字段）。
- 收敛路径：`persistAgentRunnerFrozenPolicyProven` 的复用分支 `expected := onDisk; expected.IdentityWriteProof = <新观测值>`——`current` 运行 ⇒ 空 ⇒ 与历史锚字节恒等 ⇒ 收敛（不迁移）；受管运行 ⇒ 新观测非空 ⇒ 与历史无字段锚字节不等 ⇒ `confirmAgentRunnerFrozenPolicyAnchorFrom` 拒绝（fail-closed，三态三）。

### 3.2 身份域摘要生产（adapters，全加法式）

`internal/adapters/agent_runner_policy_write_guard_windows.go`：

```go
// VerifyManagedIdentityWriteGuardHandles 是身份观测域（:1）的 HANDLE 形观测
// （CONTRACTS :235 A3）。它先按 spec/token 验证受管主体绑定（复用
// managedAgentPolicyDomainSubjectForIdentity：kind 与令牌一致、restricted 形状
// 钉住、dedicated 账户钉住、派生失败不回落），再以受管主体执行逐权探测；
// REFUSED 时仍返回非空摘要供拒绝证据携带（CONTRACTS :235 守恒句）。
func VerifyManagedIdentityWriteGuardHandles(directory *evidence.BoundDir, directoryID evidence.FileID,
	parent *evidence.BoundDir, parentID evidence.FileID, files []ManagedPolicyDomainBoundFile,
	spec guard.ProcessIdentitySpec, token syscall.Handle) (string, error)
```

- 摘要体（裁定点 a-iii，推荐形态）：`evidence.Digest(managedAgentPolicyIdentityWriteProofDomain, spec.Kind + "\n" + strings.Join(observedSlotLines, "\n"))`——槽行渲染复用四槽观测的同一行文本（同一装置、同一写入器口径），域前缀为 `:1`，kind 前缀把身份种类钉进摘要（restricted 与 dedicated 即使同 SID 也永不互认）。替代形态（不推荐）：不加 kind 前缀——残留在「同 SID 异 kind」边角下摘要互认的风险。
- 内部重构：`managedAgentPolicyDomainWriteProofBody(slots, sidText)` 拆出 `managedAgentPolicyDomainWriteProofBodyForDomain(slots, sidText, domain)`；既有 `:2` 调用点（`managedAgentPolicyDomainWriteProofSlotsForSubject` / `managedAgentPolicyDomainWriteProofSlots`）**逐字节不变**。
- **不动**：既有 `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity`（`:2` 受管主体四槽观测）语义与摘要域完全不变——它是封存四槽半面（`ManagedWriteProof`）的受管主体形式；本片只新增 `:1` 入口。既有身份测试（`agent_runner_policy_write_guard_identity{,_domain}_windows_test.go`）零改动保持全绿。

### 3.3 console 平台半面（新文件，三个 build 变体）

```go
// agent_runner_identity_observation.go（共享逻辑）
func (chain *agentRunnerPolicyDomainChain) observeIdentityDomain(
	files []adapters.ManagedPolicyDomainBoundFile,
	spec guard.ProcessIdentitySpec, token uintptr) (string, error)   // 转发平台半面

// agent_runner_identity_observation_windows.go
//   实调 adapters.VerifyManagedIdentityWriteGuardHandles(chain.dir, chain.dirID,
//   chain.parent, chain.parentID, files, spec, syscall.Handle(token))
// agent_runner_identity_observation_linux.go / _other.go
//   非 current 一律返回错误（Linux 半面只可观测 current；其它平台无观测实现）
```

- `observeDomain` 扩展为受管主体感知：`observeDomain(files, spec, token, injected)`——`injected` 非空且 spec 非零 ⇒ 拒绝（测试接缝与受管身份不并存，防把注入摘要当身份观测）；spec 非零 ⇒ 经新接缝 `agentRunnerObserveIdentityAwareWriteProof`（平台半面，`windows` 调 `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity`，其余拒绝）取 `:2` 受管主体四槽证明；spec 零 ⇒ 走既有 `agentRunnerObserveManagedWriteProof` 接缝（**既有 6 个测试文件的接缝替换点零改动**，current 路径字节不变）。
- 新接缝声明：`var agentRunnerObserveIdentityAwareWriteProof = func(chain *agentRunnerPolicyDomainChain, files []adapters.ManagedPolicyDomainBoundFile, spec guard.ProcessIdentitySpec, token uintptr) (string, error)`（包变量，测试可替换；生产恒为平台半面，文档注明「test seam」）。

### 3.4 单一令牌租约（A4 + P126 建议 1，裁定点 a-ii，推荐单一租约）

`internal/guard` 新增最小导出 API（平台三文件）：

```go
// process.go（共享声明与文档）
// DeriveManagedIdentityToken 把身份描述派生为主令牌句柄；current 返回 0。
// 任何失败包裹 ErrSpawnOwnership，绝不回落操作员令牌（CONTRACTS :235 A4）。
func DeriveManagedIdentityToken(identity ProcessIdentitySpec) (uintptr, error)
// CloseManagedIdentityToken 关闭派生句柄；0 为无害空操作。
func CloseManagedIdentityToken(handle uintptr)

// process_windows.go：实现 = deriveManagedIdentityToken(&ProcessSpec{Identity: identity}) + CloseHandle
// process_linux.go / process_unsupported.go：非 current ⇒ ErrSpawnOwnership；current ⇒ 0；Close 空操作
```

`guard.ProcessSpec` 新增：

```go
// IdentityToken 是调用方为同一 Identity 预先派生的借用主令牌句柄（单一租约）。
// 0 保留既有「每次 spawn 内派生」路径；非 0 时平台 start 直接用其
// CreateProcessAsUser，不关闭（借出不拥有，run 级租约负责关闭），
// current 身份携带非 0 句柄一律拒绝（fail-closed，不静默忽略）。
IdentityToken uintptr
```

`process_windows.go` 的 `start` 改造（最小面）：

```go
identityToken := syscall.Token(spec.IdentityToken)
owned := false
if identityToken == 0 {
    derived, err := deriveManagedIdentityToken(spec)
    if err != nil { return nil, err }
    identityToken = derived
    owned = true
}
// managedIdentitySpawnPlan 与既有分支逐字不变；owned 才 defer Close。
```

console 租约生命周期（`internal/console/runtime_agent.go`，`ExecuteAgentRunnerRun` 内）：

1. Step 1 后、Step 5 前：非 `current` ⇒ `managedToken, err := guard.DeriveManagedIdentityToken(copyAgentRunnerProcessIdentity(options.AgentCLI.Identity))`；失败 ⇒ `ErrSpawnOwnership` 包裹 fail-closed（不回落到操作员令牌；本机生产路径因 Gap 1 门禁更早拒绝，此行为可达）。
2. `defer guard.CloseManagedIdentityToken(managedToken)`（run 结束即关、不跨 run 复用）。
3. Step 5：`adapters.AgentRunnerPinnedCLIConfig` 新增 `IdentityToken uintptr` 字段，launcher 在 `guard.ProcessSpec{...}` 中透传 `IdentityToken: launcher.config.IdentityToken`（仅当 `launch.Identity.Kind` 非 current；current 强制 0）。
4. Step 6b：`agentRunnerFreezeRunPolicy(options, tasks, store, managedToken)`（签名加一参）→ `persistAgentRunnerFrozenPolicyProven(..., spec guard.ProcessIdentitySpec, token uintptr, managedWriteProof string)`（两处既有测试调用点机械补 `guard.ProcessIdentitySpec{}, 0`）。
5. 多任务串行：同一租约句柄服务全部串行 spawn（`CreateProcessAsUser` 为每子进程复制令牌，借用句柄保持有效）；run 结束关闭。**观测与首次 spawn 共用同一主令牌**成立（并强于建议——与全部 spawn 共用）。

### 3.5 封存与复验的三态实现

`persistAgentRunnerFrozenPolicyProven` 封存分支（受管身份）：

1. 四槽半面：`proof, err := chain.observeDomain(nil, spec, token, managedWriteProof)`（`ManagedWriteProof` 不变语义，受管主体 `:2`）。
2. 身份半面：`identityProof, err := chain.observeIdentityDomain(nil, spec, token)`（`:1`）；`ManagedWriteProof` 或身份观测任一 REFUSED（发现 mutation right）⇒ 封存失败（fail-closed），拒绝证据（非空摘要）只进错误链不落锚——**REFUSED 永不作准入证据**（A5）。
3. 锚写入 `IdentityWriteProof: identityProof`（`current` 运行恒空，`omitempty` 保字节）。

`agentRunnerReverifyManagedWriteProof` / `loadAgentRunnerFrozenPolicy` 三态（签名新增 `spec guard.ProcessIdentitySpec, derive func(guard.ProcessIdentitySpec) (uintptr, error)`，生产 derive = `guard.DeriveManagedIdentityToken`；`agentRunnerRuntime` 新增 `identitySpec` 字段供发布/复核端口透传）：

| 态 | 判定（顺序固定） | 动作 |
|---|---|---|
| 一 确认未接入 | `IdentityWriteProof == ""` 且 spec 为 current | 仅既有四槽域复验（current 路径，逐字不变） |
| 二 已接入且已确认 | 字段非空 + 合法哈希 + spec 非 current | 派生新鲜同源令牌 → `observeIdentityDomain` → 逐字节对证 → 用完即关；四槽半面同样以新鲜令牌按 `:2` 复验；任一缺失/不可重建/不一致 ⇒ fail-closed |
| 三 未确认 | 字段非空但 spec 为 current；或字段为空但 spec 非 current；或哈希非法 | 一律 fail-closed（错误文本指名锚与判定分支，不引用摘要值） |

- 复验新鲜派生的「同源同绑定」：同一 spec 从同一来源（操作员令牌 / dedicated 凭据）派生，形状钉住在 `managedAgentPolicyDomainSubjectForIdentity`（restricted 闭集 + deny-only、dedicated 账户钉住），kind/令牌不一致即拒——A4 句逐项落实。
- `agentRunnerVerifyFrozenPolicyAnchor` / `confirmAgentRunnerFrozenPolicyAnchorFrom` 不变（字节比对自然覆盖新字段）。
- 签名波及：`loadAgentRunnerFrozenPolicy` 的两处调用（`runtime_agent.go` 的 `verifyFrozenPolicyArtifact`、`p85_r4_m13_chain_tester_test.go:56`）机械补参。

### 3.6 Gap 2 测试

- adapters（新 `agent_runner_policy_write_guard_identity_domain_windows_test.go` 追加）：`:1` 摘要为合法哈希；同装置同载荷下 `:1` ≠ `:2`（不等式钉住）；REFUSED 保留非空摘要 + `ErrManagedAgentPolicyWriteProof`；同实例复跑字节恒等；kind/token 不一致拒绝（沿用既有用例）。
- console（新 `p127_s2_identity_wiring_test.go`，Windows 非提升可跑）：
  - restricted 身份封存：真实派生 restricted 令牌 → 封存 → 锚带合法 `identityWriteProof` → 复验通过；篡改字段 → 复验 fail-closed；删除字段（受管运行）→ fail-closed；`current` 运行锚无字段 → 四槽复验通过（态一）。
  - 字节守恒：`current` 封存锚与接线前（HEAD 语义）字节恒等（`omitempty` 钉住）。
  - 四槽守恒：接线前后 `current` 运行 `ManagedWriteProof` 摘要字节恒等。
  - 租约：`guard.DeriveManagedIdentityToken` 派生失败不回落到操作员令牌（restricted 非法 SID 拒绝）；`ProcessSpec.IdentityToken` 非 0 + current kind 拒绝。
- 既有测试必须全绿：P123 7 项、adapters 身份 9+1、`p85_*` 冻结锚族、guard 全包（含 `TestStartManagedDedicatedNeverFallsBackWindows`）。

---

## 4 Gap 3 设计：Windows 发布耐久激活路径（B1–B2）

### 4.1 代码改动（证据驱动解析 + 记录类分档）

`internal/adapters/agent_runner_replay_store.go` 新增（共享层）：

```go
// RecordClassRequestCompletion / RecordClassLaunch / RecordClassTerminal 是发布
// 记录类闭集（B2 记录类覆盖边界：C6 证据仅覆盖 R/C 槽记录类）。
type AgentRunnerReplayRecordClass string
const (
    RecordClassRequestCompletion AgentRunnerReplayRecordClass = "request-completion"
    RecordClassLaunch            AgentRunnerReplayRecordClass = "launch"
    RecordClassTerminal          AgentRunnerReplayRecordClass = "terminal"
)

// PublicationDurabilityFor 按（平台 × 前提 × 记录类）解析等级：仅当存在同时
// 满足三要件（可复现注入/对照证据、区分力门、机制证据）且无可归属反例、且覆盖
// 该记录类的证据条目时才为 proven；生产证据集恒空 ⇒ 恒 unproven；
// unresolved/disproven 一律按 unproven 行为执行（B1 运行期口径）。
func PublicationDurabilityFor(platform, premise string, recordClass AgentRunnerReplayRecordClass) PublishDurability
```

- 纯函数 + 包内证据集（生产 nil；测试经不导出辅助 `resolvePublicationDurability(..., evidence []publicationDurabilityEvidence)` 直测判定逻辑，**无全局注册状态**）。
- `publicationDurabilityEvidence` 字段：`platform/premise/recordClass` + `injectionEvidence/discriminatingGate/mechanismEvidence/counterexample`（三要件结构 + 反例）。
- 平台文件：`agent_runner_replay_store_windows.go` 的 `replayStorePublicationDurability()` 改为 `return PublicationDurabilityFor(runtime.GOOS, "", RecordClassRequestCompletion)`（生产前提声明 = ""，无证据 ⇒ 恒 unproven，行为与今日逐字节一致）；`agent_runner_replay_store_unix.go` 保持 proven（契约认可的本地 Unix 前提实例）并新增 `replayStoreLaunchPublicationDurability()` / `replayStoreTerminalPublicationDurability()` 两函数返回 proven。
- **记录类分档（B2 反外推的结构化保证）**：store 新增私有字段 `launchPublicationDurability` / `terminalPublicationDurability`（构造时取自上述平台函数；Windows 恒 unproven、Unix 恒 proven），新增方法 `LaunchPublicationDurability()` / `TerminalPublicationDurability()`；`agent_runner_replay_store_launches.go:87/:205` 与 `agent_runner_terminal_publisher.go:134/:253/:271` 改调对应类方法。`PublicationDurability()` 保持 R/C 类语义不变。⇒ 未来 R/C 证据升级**结构上不可能**把 launch/terminal 带成 proven（Windows 侧该两类无证据登记点）。
- `syncReplayStoreParentDirectory`（Windows no-op）不动：机制证据义务属未来证据包（该证据必须含父目录耐久步骤），本片只声明不实现。

### 4.2 本机可产出证据与不可产出项（如实边界）

- **可产出**：① 机制执行证据（C6 槽写管道实际执行 `FlushFileBuffers` 等，测试可观察）——属机制要件的一部分，**不构成**耐久主张；② 解析器与记录类分档的可证伪单元证据（缺任一要件 ⇒ unproven、有反例 ⇒ 按 unproven 执行、无证据 ⇒ unproven）；③ Windows `RecordRequest` 拒绝路径的实机证据（`ErrAgentRunnerReplayStoreDurabilityUnproven` 可 `errors.Is` 识别、不创建 R、绝不返回 `first-dispatch`）。
- **不可产出（本片，探针 0 / 无 VM / 非提升 / 提升腿 UNCOVERED 引用 P124 §5 不重测）**：断电注入（页缓存丢失）轮、进程 kill 注入轮的允许集复算、区分力门（负对照丢失 + 正对照零丢失）、可归属反例筛查完整性。⇒ B1 前置 (ii)/(iii) **不满足**，Windows（任何前提）保持 `unproven`；`RecordRequest` 首次派发门维持既有拒绝语义逐字不变；三态负保险（unresolved/disproven 按 unproven 执行）在解析器内落实。
- **不得宣称**：Windows 或 `RecordRequest` 任何等级为 proven；B3b C2 分级不构成整体升级；不豁免 AT-23 / 独立评审 / 协议先行。

### 4.3 Gap 3 测试

- `agent_runner_replay_store_windows.go` 相关测试（新 `agent_runner_publication_durability_windows_test.go` + 既有文件追加）：生产证据集空 ⇒ unproven 且 `RecordRequest` 拒绝（errors.Is、R 不创建、无 first-dispatch）；解析器纯函数：三要件缺一 ⇒ unproven、带反例 ⇒ unproven 行为、全要件 + 覆盖 ⇒ proven（仅解析器返回值，**不**接入任何生产 store）；记录类分档：R/C 类解析为 proven 时 `LaunchPublicationDurability()`/`TerminalPublicationDurability()` 仍 unproven（Windows）。
- 既有测试机械更新（把 launch/terminal 流程的 `store.publicationDurability = PublishDurabilityProven` 改为对应类字段）：`agent_runner_launch_receipt_test.go`（4 处）、`agent_runner_replay_dispatcher_test.go`（2 处）、`agent_runner_replay_store_terminals_test.go`（4 处）、`agent_runner_terminal_publisher_test.go`（4 处）；`agent_runner_replay_root_test.go:36/:517-519` 核对（R/C 类，不动）；unix 测试（`agent_runner_launch_receipt_unix_test.go:75`、`agent_runner_replay_store_unix.go` 路径）保持 proven 全绿。

---

## 5 A1–A5 / B1–B2 / C1 覆盖矩阵

| 契约项（锚点） | 实现代码 | 测试 | 证据工件 | 守恒声明（逐字不动） | 状态 |
|---|---|---|---|---|---|
| A1（:231 指针微调） | 无新实现（由 A2 兑现其指向） | A2 三态测试即覆盖 | 报告 §守恒 | :231 原文不动；`current` 封存仍仅四槽域 | 由 A2 实现 |
| A2（:231 三态接入 + 既有锚不迁移） | 锚 `identityWriteProof`（omitempty）+ 三态复验 + 收敛字节恒等 + shape 校验扩展 | 三态五面用例（§3.6） | 锚字节恒等证据、篡改/缺失拒绝日志 | 既有锚不迁移、不追溯补签；四槽 Shape 重建不含身份域 | 实现 |
| A3（:235 身份域 `:1` 摘要义务） | `VerifyManagedIdentityWriteGuardHandles` + 域参数化（`:2` 路径逐字不动） | `:1`≠`:2` 钉住、REFUSED 保留摘要 | 摘要域不等式实测 | `:1`/`:2` 常量零改动；跨版本摘要不等式句不动 | 实现 |
| A4（:235 令牌同源同绑定 + 生命周期） | `guard.Derive/CloseManagedIdentityToken` + `ProcessSpec.IdentityToken` + run 级租约 + 复验新鲜派生 | 派生失败不回落、kind/令牌不一致拒绝、current+句柄拒绝、租约关闭 | Windows 实机 restricted 租约用例 | spawn 内派生路径（token=0）逐字不变；不回落句不动 | 实现 |
| A5（:237 ACL 供给 + 准入判据） | 观测半面实现；**供给执行 + 准入证据周期不实现**（§2.3） | REFUSED ⇒ 封存失败（永不作准入证据）钉住 | 拒绝证据链 | A5 原文不动；恢复判定句与 fail-closed 句不动 | 观测半面实现 / 供给周期不实现（fail-closed，理由见 §2.3） |
| B1（:245 三态/判定单元/升级边界/禁句） | 解析器三要件结构 + unproven 行为执行 | 缺要件/反例/无证据三面可证伪用例 | 解析器用例日志 | 禁止句式纪律（报告零出现）；平台等级 ≠ 候选机制等级口径 | 实现（机制）；任何等级升级不实现 |
| B2（:243 升级路径 (i)(ii)(iii) + 记录类覆盖边界） | 记录类分档访问器（launch/terminal 恒 unproven on Windows） | 反外推用例（R/C proven 不带动 launch/terminal） | 分档实测 | (i) 引用 P126（不重审）；(ii)/(iii) 本机不可满足 ⇒ 恒 unproven；`RecordRequest` 拒绝语义逐字不变 | 机制实现；升级不实现（fail-closed） |
| C1（:239 选择面边界三前置） | `agentRunnerValidateIdentitySelection` 门禁（Step 1 前、零足迹、错误可识别、不降级） | 门禁五面用例 + 装配零足迹 | 门禁拒绝日志（命名缺失前置） | 生产构造保持 `current`（`cli.go:721` 零值逐字不动）；闭集值约定 | 门禁 + 管道实现；对外启用不实现（裁定点 a-i） |

---

## 6 P126 §7.3 的 3 条 High + 2 段建议逐条应对

| 项 | 本设计动作 | 明确拒绝 |
|---|---|---|
| High ① 耐久证据不足 | 只落证据驱动解析机制 + 零证据默认 unproven；`RecordRequest` 拒绝路径实测并固化 | 不把 Windows/`RecordRequest` 写成 proven；不宣称解锁；B3b C2 分级不充当升级 |
| High ② C6 仅覆盖 R/C | 记录类分档访问器（launch/terminal 在 Windows 结构上无证据登记点） | 不让 C6/R-C 证据外推到 spawn、结算或 S-G8 |
| High ③ 令牌生命周期 | 单一 run 级租约：观测与全部串行 spawn 共用同一主令牌（§3.4）；派生失败不回落到操作员令牌 | 不复用跨 run；不在复验时复用已关闭的 spawn 令牌（复验用新鲜同源派生） |
| 建议 1 单一令牌租约 | 同上，落为 A4 实现 | — |
| 建议 2 ACL 两段供给 | **不实现**：供给执行与准入证据周期不在本片（前置二恒 false，fail-closed）；观测半面已备 | 不宣称任何供给已生效或任何身份已获准入证据 |

---

## 7 守恒证明计划

1. **契约零修订**：⑨ 前断言 `git diff HEAD -- docs/CONTRACTS.md docs/CONTRACTS_EN.md` 为空；本方案所有引用只出现在代码注释与报告，不回写契约。
2. **既有 fail-closed 句只引用不改写**：`「字段缺失或取值未知一律拒绝（fail-closed），既有锚不迁移」`、`「派生失败绝不回落操作员令牌」`、`「给受管主体授予任一 mutation right 时，观测仍必须判 REFUSED」` 等原文不动。
3. **既有锚不迁移**：`current` 路径锚载荷字节恒等（omitempty 钉住测试）；复用收敛对历史锚字节比对；受管运行遇无字段锚 fail-closed。
4. **四槽域 `:2` 恒等**：`managedAgentPolicyWriteProofDomain` 常量与全部 `:2` 摘要路径零改动；接线前后 `current` 运行四槽摘要字节恒等实测。
5. **身份域 `:1` 不升版**：`managedAgentPolicyIdentityWriteProofDomain` 常量零改动；两域摘要不等式钉住。
6. **零门表 / 零准则规则语义 / 零 S-G 断言 / 零 schema / fixtures 157**：不触碰 `s1-exit{,_EN}.md`、准则正文、`schemas/`、`testdata/contracts/**`、`tools/gates/**`；SELFTEST 849 起不降。
7. **生产默认 current**：`cli.go:721` 构造零改动；P123 7 项全绿。
8. **P124–P126 报告对与证据包冻结不追改**；`tmp/P124-S2-SG8-REVALIDATION-2` 保留不清理。

---

## 8 测试计划

### 8.1 Windows 实机证据设计（非提升、探针 0）

- restricted 身份封存/复验/REFUSED 全链（真实派生、真实逐权探测、真实磁盘锚）落证据包 `.raw` 日志（`go test -run ... -v`）。
- 三态五面、`:1`≠`:2`、四槽守恒、租约三面（不回落/一致绑定/current+句柄拒绝）。
- 耐久拒绝路径：`RecordRequest` 在 unproven 下拒绝（errors.Is、R 不创建、无 first-dispatch）；解析器三要件可证伪矩阵；记录类分档反外推。
- 门禁：零足迹拒绝 + 前置命名 + 不降级。
- 既有基线：P123 7 项、adapters 身份族、p85 冻结锚族、guard 全包（含 `TestStartManagedDedicatedNeverFallsBackWindows`）、`go test ./...` 全绿。

### 8.2 不可测试面（UNCOVERED 口径）

- 提升腿：P124 已备 `05-elevated/run-elevated.ps1`（dedicated 供给与 REFUSED 面），本片**不重测**，报告引用 P124 口径标注 UNCOVERED；探针 0；无 VM、无代理、无断电/进程 kill 注入轮。
- Linux 半面：既有 `GOOS=linux` vet/build 编译面 + 本片 linux 变体的非 current 拒绝单测（可编译运行于 Linux CI，本机以交叉编译 + 既有证据引用）。

### 8.3 突变/可证伪点（什么会使哪条断言转红）

- 删除门禁调用 ⇒ 装配级零足迹断言红（非 `current` 不再提前拒绝）。
- 去掉 `omitempty` ⇒ `current` 锚字节恒等测试红。
- 受管封存漏写身份字段 ⇒ 复验态三/封存后重载测试红。
- 身份摘要误用 `:2` 域 ⇒ 两域不等式与摘要域钉住测试红。
- 删除记录类分档 ⇒ 「R/C proven 不带动 launch/terminal」反外推测试红。
- 解析器空证据返回 proven ⇒ Windows `RecordRequest` 拒绝测试红。
- 派生失败回落操作员令牌 ⇒ 租约不回落测试 + 既有 `TestStartManagedDedicatedNeverFallsBackWindows` 红。
- 复验篡改摘要后仍通过 ⇒ 逐字节对证测试红。

### 8.4 DR-23 观察口径

- `internal/guard` 的 `TestRunManagedCancellationVerifiesStopWithinBoundedContext` 属观察类（DR-23）：本片测试轮若再现同一断言串（`process_test.go:194: stop verification never ran`），按 DR 处置口径边界①如实登记（观察类、同断言串、复跑结果），**不主动修**、不升格；报告如实记录，不阻断本片。

---

## 9 波及面与文档同步清单

### 9.1 代码改动（预计）

| 文件 | 改动 |
|---|---|
| `internal/console/agent_runner_identity_selection.go`（新） | C1 门禁 + 哨兵错误 + 前置一/二求值 |
| `internal/console/agent_runner_identity_observation{,_windows,_linux,_other}.go`（新） | 身份观测平台半面 + 新接缝 |
| `internal/console/agent_runner_policy.go` | 锚字段、observeDomain 扩展、封存/复验/load 签名与三态 |
| `internal/console/runtime_agent.go` | 门禁调用、租约派生/关闭、launcher 配置、runtime.identitySpec、freeze 传参 |
| `internal/console/cli.go` | **零改动**（推荐 A 下）；若裁定 B 则加旗标（另计） |
| `internal/adapters/agent_runner_policy_write_guard_windows.go` | `:1` 观测函数 + body 域参数化（`:2` 路径不动） |
| `internal/adapters/agent_runner_replay_store.go` | 解析器 + 记录类闭集 + 类字段/访问器 |
| `internal/adapters/agent_runner_replay_store_windows.go` / `_unix.go` | 等级函数改证据驱动 / 新增 launch、terminal 等级函数 |
| `internal/adapters/agent_runner_replay_store_launches.go` / `_terminals.go` | 改调类访问器 |
| `internal/adapters/agent_runner_pinned_cli.go` | `AgentRunnerPinnedCLIConfig.IdentityToken` + ProcessSpec 透传 |
| `internal/guard/process.go` / `process_windows.go` / `process_linux.go` / `process_unsupported.go` | `ProcessSpec.IdentityToken`、`Derive/CloseManagedIdentityToken`、start 借用句柄分支 |
| 测试（新） | console `p127_s2_identity_wiring_test.go`、`agent_runner_identity_selection_test.go`；adapters 身份域与耐久解析测试 |
| 测试（机械更新） | `p85_f01_domain_tester_test.go`、`p85_t2_frozen_policy_tester_test.go`（persist 补参）；`p85_r4_m13_chain_tester_test.go`（load 补参）；launch/terminal 类字段 14 处（§4.3） |

### 9.2 文档同步

- 新建：报告对 `docs/validation/s2-assembly-identity-wiring{,_EN}.md`（双语镜像、含 §12 回填槽）；证据包 `docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/`（MANIFEST.md + SHA256SUMS.txt 同轮）。
- 修改：`docs/t027/REMAINING_SLICES{,_EN}.md`（P127 状态行 + 完成记录）；`docs/DEV_PLAN{,_EN}.md` P1.9（追加 P127 条目）；`docs/ADR_REGISTER{,_EN}.md`（预计 ADR-053：停点 1 裁定的选择面形态 / 租约解读 / 摘要体形状，决策记录体例同 ADR-052）；准则 §12.4（预期零 OB）。
- 门禁纪律：G4b 新字预检改写规避、绝不扩白名单；G6-4 规避「数字 + 行」措辞（用 `file:line` 形态）。

### 9.3 显式「不动」清单

- `docs/CONTRACTS{,_EN}.md`（本体零 diff）；准则正文（v1.96）；门表 `docs/validation/s1-exit{,_EN}.md`；`docs/t027/CHECKLIST_v107{,_EN}.md` 及更早快照；P124–P126 报告对与证据包；`schemas/` 与 fixtures（157 不变）；`tmp/P124-S2-SG8-REVALIDATION-2`；`README.md`；`SECURITY.md`（若实现连带信任边界叙述 ⇒ 停止条件，见 §10）；`tools/gates/**`；sessbridge 仓库。

---

## 10 风险与停止条件

| # | 风险 | 等级 | 处置 |
|---|---|---|---|
| R-1 | guard spawn 路径引入借用令牌句柄（P41 类句柄机器） | **Medium+** | 停点 1 裁定（a-ii）；借出不拥有、current+句柄拒绝、观察时形状钉住三重防线；② 深审 + ③ 契约事实核对必须覆盖 |
| R-2 | 选择面形态（管道 vs 旗标）解读 | Medium | 停点 1 裁定（a-i）；两种形态均不违反契约字面，管道形态与 ADR-052 登记一致 |
| R-3 | 记录类分档触碰 launch/terminal 生产门 | Medium | 机械替换 + 14 处测试字段迁移；Unix 行为逐字节不变（既有 unix 测试全绿为证） |
| R-4 | 身份域摘要体形状（kind 前缀）是新形状决策 | Medium 偏低 | 停点 1 裁定（a-iii）；登记 ADR-053；与「判定单元改造」禁令无涉（不扩判定单元、不加槽） |
| R-5 | 复验新鲜派生在 dedicated 面依赖凭据存在性 | Low（提升面 UNCOVERED） | restricted 面全测；dedicated 面标注 UNCOVERED 引用 P124 |
| R-6 | `agentRunnerObserveManagedWriteProof` 接缝语义被误解为可注入身份观测 | Low | 接缝与受管身份并存即拒绝（§3.3）；注释钉住 |

停止条件（任一命中即停报终态，不自行决定）：
1. 方案书出现 Medium+ 设计风险或与准则/契约冲突（R-1 未获停点 1 明确裁定前不得进入实现）。
2. 实现连带需要改 `SECURITY.md` 信任边界叙述 ⇒ 停报，不自行设计该改动。
3. ⑤⑥⑦ 报 Medium+ 且原位重跑未清零；R 达 2；临时件 D 达 3；⑦ 额度用尽。
4. G4b 新字无法通过改写规避（unknown 非空且无合规改法）⇒ 停报。
5. DR-23 再现同一断言串 ⇒ 如实登记（观察类，不阻断）；若连续两片以上复现，按 DR 口径升格建议交由用户裁定。
6. 主控连续漂移 ≥2 次 ⇒ 停报升 V4 Pro。

---

## 11 停点 1 五项候选推荐（a–e）

- **a 三缺口实现方案**：**推荐采纳**，附三项子裁定——(i) 选择面 = 门禁 + 管道、不加旗标（§2.1 推荐 A；风险 Medium，与 ADR-052 登记一致）；(ii) 单一 run 级令牌租约、借用句柄语义（§3.4 推荐；风险 Medium+，见 R-1，需 ② 深审）；(iii) 身份域摘要体 = `kind + 槽行` 于 `:1` 域（§3.2 推荐；登记 ADR-053）。若不采纳 (ii) 则回落「两次派生同源同绑定」最小方案（guard 改动面更小，但需在报告如实登记与建议 1 的差异）。
- **b 守恒与测试计划**：**推荐采纳**（§7/§8；CONTRACTS 零 diff 断言、锚字节恒等、`:2`/`:1` 常量不动、既有测试全绿 + 机械更新清单、UNCOVERED 口径、DR-23 观察）。风险 Low。
- **c 波及面与文档同步清单**：**推荐采纳**（§9；fixtures 157、SELFTEST 849 起、schemas/门表/准则零改动声明；do-not-touch 清单逐项核对）。风险 Low。
- **d 环境确认**：**确认**：Windows 本机、不开 Ubuntu VM、不开网络代理（推送走 SSH、gh 直连）、探针 0、无提升腿（UNCOVERED 引用 P124 §5，不重测）。风险无。
- **e 试点确认 + 模型与轮次**：**确认**：ADR-051 双轨① 序列已终结 ⇒ 非试点、无需顺延登记（试点顺延独立登记位维持第 33 次不动）；模型与轮次照起跑消息（① 1+1、② 必派、③ 必派 ≥1、⑤ 1+1、⑥ ≤3、盲审 1、⑦ Sol Max 1+3 + Neon 交叉 1、GLM ×3、探针 0），只确认不升档。风险无。

---

## 附录 A 环境与证据边界（本片口径）

- 平台：Windows 本机非提升；Go 1.22 工具链；无 VM、无代理、探针 0。
- 可产出：非提升 restricted 面实机证据、解析器可证伪矩阵、拒绝路径实测、锚字节守恒实测。
- UNCOVERED（引用 P124，不重测）：提升腿（dedicated 供给面 / 提升 REFUSED 面）；断电注入与 kill 注入轮；区分力门；Linux 实机半面（仅交叉编译 + 既有证据）。
- 本片不宣称：Windows/`RecordRequest` proven、任何（平台×前提）等级升级、S-G1/S-G8 解锁、任何身份的准入证据成立。
