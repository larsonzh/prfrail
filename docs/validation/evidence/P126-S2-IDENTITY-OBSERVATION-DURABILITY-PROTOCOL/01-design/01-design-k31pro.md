DESIGN: FINDINGS

## 0. 开头发现与裁定边界

存在以下 **Medium+ 设计风险**，因此不能直接进 ②；须由停点 1 先裁定，本文不代替用户作决定：

1. **High｜耐久证据不足**：B3b 的 C2 `proven` 仅限 VirtualBox 前提 P′，不覆盖物理目标环境；C6 尚无同等级注入证据。P126 只能定义升级路径，**不得直接把 Windows 或 `RecordRequest` 改为 `proven`**。
2. **High｜C6 覆盖范围**：C6 只覆盖 R/C；launch-intent、launch-identity、terminal-intent/closure 不走槽容器。C6 证据不能解锁 spawn、结算或 S-G8，判定必须增加“机制 × 记录类”覆盖边界。
3. **High｜令牌生命周期**：当前令牌在 spawn 内派生，而 Step 6b 更早。身份观测接入要求把派生提前为单一租约，观测与首次 spawn 共用同一主令牌；二次派生不能证明同一运行事实。
4. **Medium｜锚复验兼容性**：身份域 `:1` 尚无生产摘要，可冻结首版向量；但不得复用四槽 `managedWriteProofShape` 的计算结果。旧锚只允许在 `current` 下按旧语义复验，非 `current` 缺身份字段必须拒绝。
5. **Medium｜ACL 时序**：锚先于制品发布且不可改写，ACL 必须分为“创建观测前预供给”和“锚/制品落地后文件供给”两段，最终复验应在首次派发前完成。
6. **Medium｜模型留痕**：P126 台账已预告 OB-162，但当前准则正文仍为 OB-161 最大值；对照模型的 OB-162 与 ① 例外块是后续必落登记，不能视为已经存在。

只读依据包括 [CN 契约身份/耐久段](docs/CONTRACTS.md#L231)、[EN 对照](docs/CONTRACTS_EN.md#L225)、[P124 三缺口](docs/validation/s2-sg8-revalidation-2.md)、[P125 §4.5/§4.6](docs/validation/s2-gate-reassessment.md)、[P120 身份域先例](docs/validation/s2-identity-evidence.md)、[P111 协议先行先例](docs/validation/s2-argv-evidence.md)、[C6 既有设计](docs/validation/evidence/CONTRACTS-S7-DURABILITY/01-arch/design-r2.md#L55)及 [B3b 结论账本](docs/validation/t027-b3b-durability.md)。

---

## 1. 双案总览与推荐

| 方案 | 身份接入 | Windows 路径 | 选择面 | 评价 |
|---|---|---|---|---|
| **A（推荐）** | 四槽域 `:2` + 身份域 `:1` 双证明；独立身份 Shape；同一令牌租约 | **C6 条件激活**，按记录类解锁；本片不激活 | `run` 旗标， schemas/fixtures 零改动 | 守恒最强，契合 P120/P124 与既有 C6 接缝 |
| B | 同双域，但身份证据载体可更简化 | 改走普通发布原语 **C2** | 链配置身份字段 | C2 有 P′ 证据但实现面与 Schema 面更大；仍不能立即升级 |

**推荐 A，但不推荐在 P126 内兑现任何运行时升级。** P126 的退出形态应是“契约获批 + 后续 C6 实现/注入/独立评审/激活片任务分解”。实际激活仍须另一次协议先行修订。

---

## 2. 方案 A 的 CONTRACTS 修订形状

### 2.1 A：身份观测域 `:1` 接入（目标：冻结锚 Shape 段、身份域段、ACL 段）

#### A1. 锚字段与旧锚边界

**拟增 CN：**

> 新建冻结锚必须同时记录 `managedIdentityKind`、`managedIdentityWriteProofShape` 与 `managedIdentityWriteProof`。身份 Shape 的闭集为 `creation` / `reuse`，仅用于身份观测域自身的槽位重建，不参与、不改变 `managedWriteProofShape` 的四槽重建。身份观测向量固定为 `[平台半面 | 身份种类 | 主体绑定 | 策略目录 | 父目录 | 制品 | 锚]`，缺席槽以 `∅` 占位；主体绑定包含实际用户 SID、主令牌形态及 restricted/deny-only 集合，不包含令牌句柄、凭据或会话秘密。该向量及摘要不得与四槽域或任何跨版本摘要比较为相等。既有锚不迁移；旧锚仅在选择 `current` 时允许按原四槽语义复验，任何非 `current` 选择缺少上述字段即 fail-closed。

**EN draft:**

> New frozen anchors must record `managedIdentityKind`, `managedIdentityWriteProofShape`, and `managedIdentityWriteProof`. The identity shape closed set is `creation` / `reuse` and serves only the identity domain's own slot reconstruction; it neither joins nor changes the four-slot reconstruction of `managedWriteProofShape`. The identity vector is `[platform half | identity kind | subject binding | policy directory | parent directory | artifact | anchor]`, with `∅` for absent slots. Subject binding covers the effective user SID, primary-token shape, and restricted/deny-only sets, never a token handle, credential, or session secret. Neither this vector nor its digest may be compared for equality with a four-slot or cross-version digest. Existing anchors are not migrated: a legacy anchor may be re-verified under the legacy four-slot semantics only for `current`; every non-`current` selection fails closed when these fields are absent.

#### A2. Step 6b 与同一令牌租约

**拟增 CN：**

> Step 6b 前必须按同一个 `AgentCLI.Identity` 派生唯一的受管令牌租约。创建期与重入期的身份观测和首次 spawn 必须共用该主令牌，禁止为观测与启动分别派生。观测复制的 impersonation 句柄用后关闭；主令牌在 `CreateProcessAsUserW` 返回后关闭。其后的复验可从同一声明来源派生**仅用于复验的新令牌**并比较确定性身份事实，不得用于再次启动；派生、绑定、impersonate、revert 或复验任一失败均不得回落操作员令牌，且不得首次派发或 promotion。零值 `current` 不携带令牌，既有行为不变。

**EN draft:**

> Before Step 6b, assembly derives one managed-token lease from the same `AgentCLI.Identity`. Creation and re-entry identity observations and the first spawn share that primary token; separate derivation for observation and launch is forbidden. The duplicated impersonation handle closes after observation, and the primary token closes after `CreateProcessAsUserW` returns. Later re-verification may derive a verification-only token from the same declared source and compare deterministic identity facts, but never launch with it. Any derivation, binding, impersonation, revert, or re-verification failure refuses operator-token fallback, first dispatch, and promotion. The zero value `current` carries no token and preserves existing behavior.

#### A3. ACL 两段供给与恢复

**拟增 CN：**

> ACL 供给顺序固定为：创建观测前，先记录基线并施加 run root 非继承 deny、策略目录双 deny ACE 与 workspace 显式 Modify；锚先于制品发布后，再对锚与制品施加逐文件显式 deny，并在首次派发前复验当前全集。每次写 ACL 前必须已有对应基线；收尾在受管进程停止后按逆序 revert，并按既有逐槽「存在性 → DACL 存在性对等 → 显式 DACL 全等」判定恢复。任一供给或恢复失败均 fail-closed，不得派发或 promotion；完整 SDDL 差异只作记录，空白/非法 SDDL 必拒。授予受管主体任一 mutation right 仍须 REFUSED，拒绝证据保留非空摘要。

**EN draft:**

> ACL provisioning is two-phased: before the creation observation, capture the baseline and apply the non-inheriting run-root deny, the policy-directory dual deny ACEs, and the explicit workspace Modify grant; after the anchor and then the artifact are published, apply explicit per-file denies and re-verify the complete current set before first dispatch. Every ACL write needs a corresponding pre-captured baseline. At closeout, after managed processes stop, revert in reverse order and keep the existing per-slot verdict “existence -> DACL-presence equality -> explicit-DACL equality”. Any provisioning or restoration failure blocks dispatch and promotion. Full-SDDL differences remain informational; blank or invalid SDDL is refused. Any mutation right granted to the managed subject still yields REFUSED with a non-empty refusal digest.

**理由/守恒：**保留 P116–P118 既有 deny 矩阵与恢复判据；解决“锚不可改写”与“逐文件 deny”之间的时序矛盾，不把 ACL 证据并入第三摘要域。

---

### 2.2 B：Windows 发布耐久升级路径（目标：replay store 段、耐久三态段、C6 段）

#### B1. 判定单元改为“平台 × 前提 + 机制/记录类覆盖”

**拟改 CN：**

> 判定单元仍为（平台 × 前提 P），但每份 `proven` 证据还必须绑定 `mechanismId` 与其覆盖的 `recordClasses`。记录类之间不得继承等级；某操作只可在其自身记录类被同一前提下的生产机制证据覆盖时解除对应拒绝。R/C、launch-intent/identity、terminal-intent/closure 分别判定；C6 仅覆盖 R/C，不得据此启动 spawn、结算或宣告 S-G1/S-G8 解锁。

**EN draft:**

> The judgment unit remains **(platform × premise P)**, but every `proven` claim must additionally bind its `mechanismId` and covered `recordClasses`. Durability never propagates between record classes. An operation is released only when its own class is covered by evidence for the production mechanism under the same premise. R/C, launch-intent/identity, and terminal-intent/closure are judged separately. C6 covers R/C only and therefore cannot authorize spawn, settlement, or any S-G1/S-G8 unlock.

#### B2. `RecordRequest` 的 C6 条件解锁

**拟增 CN：**

> Windows C6 仅在以下条件同时成立时允许 `RecordRequest` 发布 R 并返回 `first-dispatch`：① 契约已登记精确的（平台 × 前提 × C6 × R/C）激活条目及证据摘要；② 生产构建携带与该条目一致的槽实现；③ 本次 `PrebuildReplaySlots` 全集预建或重开核验成功；④ 激活条目经独立评审。任一不满足，平台能力仍为 `unproven`，`RecordRequest` 返回既有 durability-unproven 错误、不创建 R、绝不返回 `first-dispatch`；零值不得绕过。激活条目只能由后续协议先行修订加入，调用方提交的证据不得自行激活。既有重放、孤儿、corruption 与无写重读规则不变。

**EN draft:**

> Windows C6 permits `RecordRequest` to publish R and return `first-dispatch` only when all of these hold: the contract registers an exact (platform × premise × C6 × R/C) activation entry with evidence digests; the production build carries the matching slot implementation; this store's full-set `PrebuildReplaySlots` or reopen verification succeeds; and the entry has passed independent review. Otherwise capability remains `unproven`: `RecordRequest` returns the existing durability-unproven error, creates no R, and never returns `first-dispatch`; a zero value cannot bypass this gate. Activation entries may be added only by a later protocol-first revision and can never be self-activated by caller-supplied evidence. Existing replay, orphan, corruption, and write-free reread semantics are unchanged.

#### B3. C6 证据要求

**拟增 CN：**

> C6 激活证据至少覆盖 `slot-created`、`slot-written`、`slot-data-synced`、`slot-header-written`、`slot-header-synced` 各切点，并分别测量物理槽、未提交载荷与逻辑记录；R 与 C 分行判定。必须同时具有：可复算 rounds/journal、无真孤儿；同装置同写入器同记录级载荷下负对照至少一次丢失且正对照零丢失；逐轮 `MoveFileExW(WRITE_THROUGH,no-replace)`、锁、两次 flush 与头提交机制令牌；生产实现/配置摘要绑定；装置保真度、统计分辨率与部署前提说明；独立评审。任一缺失封顶 `unresolved`，可归属反例为 `disproven`，运行期两者均按 `unproven` 拒绝。不得使用永久耐久或跨前提保证措辞。

**EN draft:**

> C6 activation evidence covers `slot-created`, `slot-written`, `slot-data-synced`, `slot-header-written`, and `slot-header-synced`, measuring the physical slot, uncommitted payload, and logical record separately, with R and C judged independently. Required evidence includes recomputable rounds/journal with no true orphan; at least one loss in the negative control and none in the positive control under the same rig, writer, and record-level payload; per-round tokens for `MoveFileExW(WRITE_THROUGH,no-replace)`, locking, both flushes, and header commit; binding to the production implementation/configuration digests; rig fidelity, statistical resolution, and deployment-premise statements; and independent review. Any missing element caps the result at `unresolved`; an attributable counterexample is `disproven`, and both behave as `unproven` at runtime. No permanent or premise-spanning durability claim is allowed.

**关键边界：**升级仅解除对应记录类的写拒绝；launch/terminal 仍需各自证据；AT-23、独立评审、postflight、门禁和 S-G8 均不豁免。

---

### 2.3 C：生产选择面边界（目标：CLI Agent 段，与 A/B 捆绑）

**拟增 CN：**

> 生产选择面采用 `prfrail run` 旗标而非新增链配置字段：`--agent-identity=current|restricted|dedicated`，缺省 `current`；`--agent-identity-account` 仅允许 dedicated 使用且只接受本地短账户名，current/restricted 携带该值即拒。首版不开放 SID 旗标，restricted 使用既有默认闭集；appcontainer、未知 kind 或非法组合一律 fail-closed。该选择是身份规格的唯一来源，必须同时进入令牌派生、冻结锚与 `ProcessSpec.Identity`，不得分别设置。非 `current` 选择在身份观测、ACL 供给或对应记录类耐久证据未全部就绪时仍拒绝，不得因可填写旗标而视为可启动。

**EN draft:**

> The production selection surface uses `prfrail run` flags rather than a new chain-config field: `--agent-identity=current|restricted|dedicated`, defaulting to `current`. `--agent-identity-account` is dedicated-only and accepts a local short account name; carrying it with current/restricted is refused. The first version exposes no SID flags, so restricted uses the existing default closed set. Appcontainer, unknown kinds, and invalid combinations fail closed. This single identity specification feeds token derivation, the frozen anchor, and `ProcessSpec.Identity`; separate settings are forbidden. A non-`current` selection is still refused whenever identity observation, ACL provisioning, or durability evidence for the required record class is incomplete; the presence of a flag never proves launchability.

**理由：**避免链配置 Schema/夹具扩张；防止 P123 的“只进启动、未进观测”裂口。P126 只定边界，不实现旗标。

---

## 3. 域版本与守恒裁定建议

| 项 | 推荐 | 风险/理由 |
|---|---|---|
| 身份域版本 | **保持 `:1`** | P120 明写未生产摘要，当前是冻结首版观测向量，不存在旧摘要迁移或兼容断裂；升版无收益。 |
| 四槽域 | **`:2` 恒等，原句逐字不动** | 不参与身份 Shape；不得扩槽、不得重用其摘要。 |
| 既有锚 | **不迁移、不回填身份字段** | 旧锚仅 current 按旧语义复验；非 current 缺字段拒绝。 |
| 跨版本摘要 | **任何不同域/版本不得比较为相等** | 身份域、四槽域、后续版本各自独立。 |
| 耐久等级 | **保持三态；unresolved/disproven 运行期仍按 unproven** | 不新增第四态，不把机制候选级结论写成平台级结论。 |
| 激活判定 | **强化为机制 × 记录类覆盖** | 属于收紧，不是放宽；避免 C6 R/C 证据洗白 launch/terminal。 |

**必须原样保留的核心句：**

- [VM 等价句](docs/CONTRACTS.md#L228)：没有内核、架构、文件系统、进程、权限、网络边界等价证明，不得产生正式 compatible 结论。
- 四槽域名、四槽顺序、`∅`、跨版本不等式。
- `managedWriteProofShape` 闭集、缺字段/未知值拒绝、既有锚不迁移。
- 身份 kind 闭集、kind/token 不一致拒绝、身份派生绝不回落操作员令牌、Linux 非 current 拒绝、其他平台拒绝。
- mutation right ⇒ REFUSED 且非空拒绝摘要、ACL 恢复三级判定、空白/非法 SDDL 拒绝。
- 耐久三态及其 (a)(b)(c) 判据、区分力门、`unproven` 下不写 R/不 first-dispatch/零值不绕过、孤儿与 corruption fail-closed。
- C6 仅 R/C 槽容器、其他 store-local 记录不得迁入；C6 激活不豁免任一观测域；AT-23 与 T027 状态不被文档改变。

---

## 4. 方案 B 对照及不推荐理由

B 采用普通发布原语 C2，并以链配置字段表达身份：

- **C2 优点**：B3b 已有可复算注入证据，普通 R/C 路径无需预建槽。
- **限制**：该证据仅限 P′；生产当前仍是 C1，切换到 C2 需重新绑定实现摘要并对每个记录类分别注入，不能直接把 B3b 的候选级 `proven` 写成平台等级。
- **配置面代价**：链配置身份字段需要 Schema、正反夹具及兼容性说明，违反本片 schemas 预计零改动；身份、ACL 与耐久三者仍须同一裁决捆绑。
- **风险评级：Medium+**。若停点 1 选 B，应另列 C2 实现/注入片和 Schema/fixtures 工作包，并登记 ADR；不得把 B 当作绕过 C6 证据要求的捷径。

---

## 5. 双语等价与守恒计划

1. **同批镜像**：每个 CN 修订块在同轮配置 EN 对应块；先 CN 权威语义，再逐句映射，不从英文反推新义务。
2. **G3(a)**：契约对 numstat 对称；报告对除 numstat 外，核六形状——行数、标题位置、加粗、竖线、空行、反引号；`artifacts` 围栏逐字节一致。
3. **G4b**：先跑新字预检；出现 unknown 即改写复用既有字，**绝不扩 `cjk-newwords` 白名单**。重点预检“租约、槽、前提、复验、供给、耐久、派发”等组合。
4. **G6-4**：避免“数字 + 行”及聚合计数措辞；写“该条目/该记录”，不写“N 行/N 个文件/共 N”。原始读数放证据件并标时点。
5. **最小改动面**：只替换“后续子片定义接入”和耐久升级边界所需句，其他句逐字保留；每处保存改前/改后 hunk 与 SHA256。
6. **机械核验**：保持 fixtureCount=157、Schema 零 diff、生产代码零 diff、门表零 diff；G2、G4a、G4b、G6-4、G7、G8 与三作用域复跑。

---

## 6. 波及面与文档同步清单

| 项 | 计划 |
|---|---|
| CONTRACTS 对 | 必改，按停点 1 采用案；CN/EN 同轮。 |
| 报告对 | 在 [docs/validation/](docs/validation/) 新增 P126 同名协议报告及 `_EN` 对照，含停点 1、采用案、守恒、门禁、风险与 §12 回填槽。 |
| 证据包 | 在 [docs/validation/evidence/](docs/validation/evidence/) 新建 P126 同名包：起跑原文、输入/自由度、双案、停点裁定、契约 hunk/SHA、③ 核对、⑤⑥盲审⑦、GLM、门禁读数；MANIFEST 与 SHA256SUMS 同轮重算。 |
| 台账 | 仅更新 [P126 段](docs/t027/REMAINING_SLICES.md) 的状态与完成记录，不重复增段；EN 同步。 |
| DEV_PLAN | 在 [P1.9](docs/DEV_PLAN.md#L220) 追加 P126 产品任务；EN 同步。 |
| 准则 | §12.4 新增 OB-162（① 对照临时授权，四/五要素、非白名单、不得作先例）+“同类额度例外处置记录”① 例外块；**v1.96 不升版、规则语义不动**。 |
| ADR | 见 §10；仅按停点 1 裁定落 ADR-052 或零改动。 |
| schemas / fixtures | **推荐零改动**：锚与激活条目均 store-local/实现侧证据，CLI 旗标不进链 Schema；现有 P120 身份夹具继续覆盖域不变量，fixtureCount 保持 157。若裁定必须改 Schema，停报，不暗中扩张。 |
| cjk-newwords | 按需预检，目标零改动；unknown 即停报改写。 |

**明确不动：**生产 `internal/**`、`go.mod`、CI/workflows、门表、`tools/gates/**` 及其白名单、契约验证 JS、SECURITY、README、v106 及更早快照、P112–P125 冻结报告/证据包、ADR-044/045/049/051 原文、P124 保留临时树、sessbridge 仓库；不 commit/push，不推 gitee。

---

## 7. 环境、试点、模型与轮次

- **环境**：Windows 本机只读；不开 Ubuntu VM、不开代理、探针 0、无提升腿、无真实 dispatch、无断电注入、无 Linux 原生执行。
- **提升腿**：dedicated 双腿继续 **UNCOVERED/pending**，引用 P124 §5/§17，不重测、不写 PASS；P124 保留树不动。
- **试点**：ADR-051 双轨① ⇒ **非试点、无顺延**，独立登记位第 33 次不变；试点通过不代表 S-G8 通过。
- **模型/轮次照 P126 锁定**：① 主 V4 Pro 1 读 + ① 对照 Kimi K3.1 Pro 临时 1 读；②③⑧ Flash 实派（② CONTRACTS 硬边界必派、③ ≥1）；⑤ V4 Pro 1+1；⑥ MAI ≤3；盲审 Codex 常规档 1；⑦ Sol Max 1+3 + Neon Extra High 1；GLM ×3；探针 0。不得中途升档或加轮。
- 对照调用不进入白名单，OB-162 留痕；逐次派单回执按 OB-161 后续要求落 `{role, model, stage, startedAt, reason, retryOf}`，不以汇总数冒充机械审计。

---

## 8. 停点 1 五项候选（推荐而非裁定）

| 项 | 推荐 | 风险标注 |
|---|---|---|
| a 修订面 + 双案采用 | **选 A；C6 仅条件激活；P126 不升级 Windows、不实现生产代码** | High：证据与记录类覆盖；不得把契约路径当运行结论 |
| b 双语与守恒 | 采用 §5；`:1`/`:2` 均不升版，旧锚不迁移 | Medium：身份向量首版定义与旧锚兼容 |
| c 波及面 | 采用 §6；schemas/fixtures/生产代码零改动，OB-162 必落 | Medium：配置面或 fixture 若被要求扩张须停报 |
| d 环境 | Windows 本机、无 VM/代理、探针 0、无提升腿 | 提升腿 UNCOVERED |
| e 试点 + 模型轮次 | 非试点无顺延；照 §7 锁定 | 对照模型仅临时一次，OB-162，不开先例 |

---

## 9. 风险清单与停止条件

| 风险 | 级别 | 处置/停止条件 |
|---|---|---|
| 将 P′ 的 C2 证据或未注入的 C6 直接写成 Windows `proven` | **High** | 停止该主张；没有同前提、同机制、同记录类证据不得激活 |
| C6 R/C 证据被用于 launch/terminal/spawn/AT-23/S-G8 | **High** | 立即停止；按记录类拒绝 |
| 观测与 spawn 分两次派生令牌或失败回落操作员 | **High** | 停止实现；回 ① 重设单一租约 |
| 为省字段而复用四槽 Shape/摘要，或迁移旧锚 | **Medium+** | 停止；保持独立身份 Shape，旧锚只走 current |
| ACL 后补顺序导致锚被改写、文件漏 deny 或恢复不完全 | **Medium+** | 停止派发/promotion，按逆序恢复并举证 |
| 选 B 或配置字段引发 Schema/fixtures 超边界 | **Medium+** | 停报用户；不得暗中扩范围 |
| OB-162 未登记却继续后续环节，或把对照授权常设化 | **Medium** | 停止，先补独立留痕；不得作先例 |
| 双语/numstat/G4b/G6-4 不合规，fixtureCount 或生产代码出现意外 diff | **Medium** | 停⑨，改写并复跑，不扩白名单 |
| 主控连续 ≥2 次行为漂移 | **High** | 按 §13.1.8 停报并建议升 V4 Pro，不静默切换 |

---

## 10. ADR 建议

**建议：若停点 1 采用 A，登记 ADR-052（决策记录，非临时授权例外）**，因为“机制 × 记录类覆盖边界、C6 条件激活、永久 CLI 身份选择面、同一令牌租约”构成长期架构决策。内容应含：

- 裁决人、日期、采用 A 的理由、用户停点 1 原文；
- 未选 B 的理由（C2/P′ 不覆盖目标环境、链配置 Schema 面）；
- 身份域 `:1` 不升、四槽 `:2` 不动、旧锚不迁移；
- C6 仅 R/C，launch/terminal 独立取证；
- 不豁免 AT-23、不解锁 S-G1/S-G8、不改变当前 Windows `unproven`；
- 后续实现/注入/独立评审/协议激活片的回退条件。

OB-162 本身不需另立 ADR；它只覆盖 ① 对照模型一次临时授权。若停点 1 仅要求文字澄清、不形成上述永久边界，可不登记 ADR，但不得借“少文档”弱化记录类覆盖裁定。

---

只读交付：diff 为空；未修改文件；未运行测试或 lint；未执行探针、VM、提升腿、commit 或 push。