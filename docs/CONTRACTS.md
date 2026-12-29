# ProofRail 架构契约规范

[English](CONTRACTS_EN.md)

日期：2026-09-07；S1 架构契约基线（2026-09-23 修订 §7 的门禁/postflight/freeze 次序措辞，统一为实测次序；依据见准则 §12.4 的 OB-22）。本文是 wire、Schema、状态转换、事件、receipt 与跨记录不变式的规范性权威；[项目建议书](RFC-proofrail-unattended-ai-engineering-product.md) 保留来源、范围和设计理由。本文合并 Schema、快照/证据、hook、票据/修复、adapter 五个协议包，减少重复阅读。

## 1. 契约成熟度与兼容

下表语义由本文确立，并保留项目建议书来源追踪；“待冻结”是生产实现阻断项。T002 已建立首批结构 Schema，
但本文不是完整 JSON Schema，也不能代替独立 validator。新增 wire 字段、枚举、canonical 算法和错误码
必须先经 [ADR](ADR_REGISTER.md) 更新本文，再建立 Schema 与正反黄金样例，最后写 Go 代码。

| 契约 | 已确定的语义 | S0 待冻结产物 |
|---|---|---|
| 配置/任务/步骤 | Draft 2020-12；严格 chain/task/四类 step；workspace 拓扑；harness/toolchain 注册表；确定性所有权/合并 | 独立正反 fixtures |
| change-set | 五类严格操作、顺序内存预验证、first-fail-stop、marker/精确断言、原始字节摘要与整组事务 | 跨记录 checker 与正反 fixtures |
| snapshot/evidence | SHA-256 内容寻址、父快照/候选/证据绑定、不可变 | 路径 canonical、hash 输入编码、manifest/receipt schema |
| ticket/repair | 稳定指纹、append-only ledger、三段预算；严格 Prepare→Inspect→Validate→Promote 阶段链 | 跨记录 checker 与正反 fixtures |
| adapter/context/agent-runner | 严格 request/claim/result 信封、recordHash、幂等键、generation fencing、dispatch/takeover receipt、最小上下文；CLI Agent 进程、会话、能力与结果映射 | 现有 adapter 独立信任链 fixtures；AgentRunner Schema/正反样例与真实 CLI 能力探针待冻结 |
| product/lifecycle | 计划预览、导出、授权/撤销、副作用/恢复、成本账本、发行/备份/退役记录 | 独立正反 fixtures 与 S1 运行验收 |

各持久对象独立 `schemaVersion`，不与 CLI 版本或 SessionBridge schemaVersion 混为一谈；首版为
`1.0.0`，未知主版本拒绝，未知 minor/patch 默认只读拒绝。仓库、Schema、运行时与 wire JSON 统一为
UTF-8 无 BOM + LF；canonical 字节还不得含格式空白或尾随换行。仅明确验证 BOM 输入兼容性的 fixture
可带 BOM，且不能复用为业务对象。

## 2. Schema 与静态检查责任

| 对象 | 最小语义 | 非法/动态约束 |
|---|---|---|
| chain definition | `chain.id/profile`、至少一个有序 task、最小 workspace、可选 documentation | task/step ID 跨数组唯一、引用及依赖无环由 checker 判定 |
| run manifest | chain 输入/有效摘要、逐叶值来源、policy/父快照及版本化运行绑定 | checker 验证 pointer/来源闭包、实际加载对象、能力证据和 run 唯一 manifest |
| task | 稳定 id、非空 steps、review、documentationPolicy | id 重复、skip-on-fail 未声明 failureIndependent 拒绝 |
| step | id、kind=code/build/verify/noop；code execution 默认 autonomous | 空 steps、未知 kind 拒绝；noop 必须 reason 且不能启动 hook/agent |
| hook | 独立严格注册表；process/container 判别联合、逐项参数、失败/超时/资源/网络/产物策略 | ID/引用、工具摘要与能力由 checker/preflight 判定；执行结果进入 receipt |
| harness/toolchain | harness 组合语言、参数、hook 和产物；toolchain 声明来源、平台、probe 与证据策略 | checker/preflight 验证唯一引用、版本、来源、摘要、授权与实际可用性 |
| target | 独立严格注册表；稳定 id、class、access、唯一路径 glob；generated 单向来源 | 越界、重叠写、循环生成、未知引用由 checker 拒绝 |
| component/language scope | component root；scope 的 language/harness/toolchain/target ID；依赖；step 取 scope 交集 | ID 唯一、引用存在、无环、harness 可用；同 root 允许不同唯一 target 所有者 |
| state event | append-only envelope；chain/task/step 实体；严格前后状态；序号、前序 hash、证据与原因 | 跨事件序号/hash/实体状态连续性、主体授权和证据存在性由 checker 判定 |
| error/error-set | 37 个封闭 code 及 retry/action 组合；非空错误索引与 primaryErrorId | checker 验证引用、唯一性及按时间/category/code/errorId 的主错误排序 |
| verification report | 16 类固定顺序的跨记录/信任链检查；passed/failed/incomplete | checker 复读对象并验证摘要、适用检查集、顺序与总结果；报告不改变状态 |
| product records | preview/export/authorization/effect/cost/lifecycle 严格判别记录 | checker 验证授权时点、引用闭包、算术、平台事实及禁止的 S1 external-write |
| documentation | required/if-affected/optional/forbidden；impactRules | 命中规则缺有效 doc diff、生成物陈旧拒绝；空白/mtime 不算更新 |
| handoff | execution、`handoffPolicy`（allowedTargets 引用 read-write target、inputPolicy、handoffTimeoutMs、returnActions、hooksAfterReturn） | 单写租约、停机、新鲜 manifest；归还后复检不能由 Schema 单独判定 |
| review/waiver | approve/reject/waive；主体、原因、策略依据、有效期、绑定候选 | 同主体自批、过期、候选变化、范围不符均阻断 |
| supervised records | `supervised-risk-confirmation`（绑定风险确认：绑定 run/task/step/attempt、隔离 workspace 摘要、风险提示版本与哈希、`visible` 投递事实，`selection` 恒为 `confirm`）与 `supervised-report`（`assuranceLevel` 恒为 `reduced`，`unknownDimensions` 非空且必含 `cost`） | 启动前置、版本漂移阻断、确认与投递绑定、报告恒 reduced 均由 checker 判定；未知维度不得显示为安全 |

三层检查不可合并：JSON Schema 判结构；语义 checker 判引用、所有权、循环、静态策略；运行期 gate 判文件 diff、进程、能力、秘密、预算与评审。非法黄金样例标注拒绝层，不能声称 JSON Schema 会检查实际文件或进程。

`schemas/` 已创建 chain、hook、target、workspace、state-event、error、adapter-envelope、adapter-receipt、
snapshot-manifest、evidence-manifest、review-receipt、promotion-receipt、handoff-receipt、hook-result、run-manifest、signature-receipt、error-set、ticket-ledger、repair-transaction、harness、toolchain、change-set、verification-report、plan-preview、export-record、authorization-record、effect-record、cost-ledger、lifecycle-record 等结构 Schema；`testdata/contracts/valid/` 与
`testdata/contracts/invalid/` 已由 T003 建立并通过 `tools/contracts/` 独立 validator。每例携带 fixture ID、契约版本、
expected accept/reject、拒绝层和原因。必须含三任务链、四 kind、C+Go、C+JavaScript+Python、人工交接、
代码文档协同；每一条件至少一正一反。文档中的路径/片段是设计输入，不是已验证可运行样例。

### 2.1 Chain 状态、事件与恢复（T009 权威）

本节是 T009 对 chain/task/step 状态、顺序调度、事件投影和恢复行为的规范性来源。项目建议书
§10.3、§16.9.8 保留为设计来源；两者与本节冲突时阻断实现并修订文档，不由实现者自行选择。

Schema 只接受以下单步转换，未列出的转换、自转换和跨 attempt 原地重跑全部拒绝：

- chain：`NONE→CREATED`；`CREATED→BASELINED|FAILED|CANCELLED`；
	`BASELINED→RUNNING|FAILED|CANCELLED`；`RUNNING→PAUSED|COMPLETED|FAILED|CANCELLED`；
	`PAUSED→RUNNING|FAILED|CANCELLED`。
- task：`NONE→PENDING`；`PENDING→PRECHECK|FAILED|CANCELLED`；
	`PRECHECK→STEPS_RUNNING|FAILED|CANCELLED`；
	`STEPS_RUNNING→WAITING_FOR_OPERATOR|REVIEW_PENDING|REPAIR_PENDING|FAILED|CANCELLED`；
	`WAITING_FOR_OPERATOR→STEPS_RUNNING|FAILED|CANCELLED`；
	`REVIEW_PENDING→PASSED|REPAIR_PENDING|FAILED|CANCELLED`；`FAILED→REPAIR_PENDING`；
	`REPAIR_PENDING→STEPS_RUNNING|FAILED|CANCELLED`。
- step：`NONE→PENDING`；`PENDING→RUNNING|NOOP_RECORDED|FAILED|CANCELLED`；
	`RUNNING→TERMINAL_PENDING|WAITING_FOR_OPERATOR|PASSED|FAILED|CANCELLED`；
	`TERMINAL_PENDING→WAITING_FOR_OPERATOR|PASSED|FAILED|CANCELLED`；
	`WAITING_FOR_OPERATOR→RUNNING|FAILED|CANCELLED`。

`NONE` 只用于创建事件，不是投影可停留状态。`COMPLETED`、`PASSED`、`NOOP_RECORDED` 和
`CANCELLED` 是终态。只有 task 的 `FAILED→REPAIR_PENDING` 可离开失败态；step 修复必须增加 attempt。`TERMINAL_PENDING` 不是可停留的调度态：它只在对应终局路由时离开；重启后无终局证据时按不确定暂停处理。`STEPS_RUNNING→REPAIR_PENDING` 仅由 postflight 拒绝写入（见 §7 postflight acceptance 段），不得用于其他失败路径。

- 每次状态转换先持久化 append-only state event，再更新可丢弃、可重建的 projection；事件按 run 使用
	从 1 开始的连续 sequence 和 previousEventHash 串联，并绑定 entity、前后状态、actor、证据与 reason。
- 创建 run 的首事件只能是 chain `NONE→CREATED`。baseline-0 成功且其证据已持久化后才能追加
	`CREATED→BASELINED`；不能从工作目录名称、文件存在或进程退出码推断状态。
- task 按定义顺序调度。首个 task 从 baseline-0 物化；后续 task 只能从前一 task 经有效 review 和 completed
	promotion receipt 产生的 accepted snapshot 物化，candidate、失败或不确定快照不得成为父快照。
- 每个 task 内 step 按 sequence 执行；`noop` 只允许 `PENDING→NOOP_RECORDED` 且必须记录原因，不启动
	agent、hook 或子进程。T009 使用 fake agent/runner，但其事件与状态规则不得形成替代协议。
- `pause` 在当前原子边界生效，停止启动新 step；`resume` 仅从表中允许的暂停态继续。`cancel` 必须先停止
	受管进程树并归档证据，再写 `CANCELLED`，且同一 run 不可恢复。
- 恢复先证明旧写者失效并取得有效 fencing token，再按 journal 处理未完成写入、重放完整事件链并重建
	projection。断尾、序号/hash/状态不连续、未知 before/after 或外部副作用不确定时保持 `PAUSED` 或
	`REPAIR_PENDING`；禁止猜测成功、重复投递或发布候选。
- 心跳、进度、诊断、review、handoff、takeover 和 promotion receipt 不是状态转换。Schema 判单条形状与
	状态对；checker 判事件链连续性、当前投影、唯一 genesis、actor 权限、证据存在和调度前置条件。

## 3. 配置解析与冻结

`proofrail.toml` 独占 chain/task/step、文档、策略和注册表引用；`workspace.toml` 独占位置、拓扑、平台及
adapter/harness/toolchain 选择，重复/未知键拒绝。优先级固定为 builtin-default < profile < chain < task <
step：缺失继承，scalar 替换，已知 object 递归合并，array 整体替换且绝不拼接；空数组仅在 Schema 允许时
表示明确无项，空字符串不等于 unset，不支持 null 删除。每个最终叶在 run manifest 中必须有唯一 pointer
来源；`config explain` 只读展示值/脱敏引用及覆盖链，不执行或回写。

解析完成再按 RFC 8785 JCS 计算 canonical run manifest 摘要，以 UTF-8 无 BOM 字节输入 SHA-256，
文本表示为 `sha256:` 加 64 位小写十六进制。运行期心跳、credentials、机器探测不得回写用户配置。
父 snapshot、hook 摘要、adapter/harness 版本和已授权策略绑定 run。变更配置只能新建 run，或走本文
明确的暂停、审批和新 manifest 流程；不能覆盖旧事实。

`run-manifest.schema.json` 以 `chainDefinitionHash`/`effectiveChainHash` 区分通过检查的输入定义与完全
展开默认值后的 chain；`resolution` 用 RFC 6901 pointer 记录每个最终叶值来自 builtin/profile/chain/
task/step，`bindings` 固定 adapter/harness/toolchain/hook/policy 的版本、对象摘要和能力证据。绝对路径、
凭据、环境变量值及可变机器探测不进入 manifest；pointer 存在性、来源覆盖完整性、实际加载对象和
runId 唯一 manifest 由 checker 判定。

`harness.schema.json` 只组合语言、toolchain、声明式参数、已注册 hook 与 artifact glob，不复制 runner 或
命令；`toolchain.schema.json` 声明来源、平台、分离的 executable/args probe 和证据策略。注册表存在不证明
工具已安装；引用、版本、来源、摘要及实际能力由 checker/preflight 验证，探测仍需授权。S1 随附
generic/C/Go 不形成核心语言枚举，环境值、凭据和绝对主机路径不得进入注册表或 run manifest。

RFC §16.9.3.1 已冻结 `jcs-001` 与 `state-event-001` 字节级向量，分别覆盖 JCS 排序/转义/Unicode
及 state-event 域分隔摘要；后续 `agent-runner-enforcement-001` 固定 enforcement 域摘要。独立 fixture
由非核心 RFC 8785 实现复算 canonical 字节与摘要。

## 4. 快照、证据与接受事务

`snapshot-manifest.schema.json` 冻结 baseline/candidate 判别、父快照与 task/attempt 绑定、三类路径条目、
排除规则及无秘密环境事实。普通文件摘要直接覆盖原始字节，不转换 BOM/行尾/编码，并显式标记包清单、
锁文件、生成物和 hardlink 组；目录保留空目录，symlink 摘要覆盖原始相对 target 文本。manifest 本身不含
accepted 状态，只有有效 review + promotion receipt 才能授权下游消费。路径排序/唯一、Unicode/大小写
碰撞、父目录与对象闭包、排除命中及可恢复性由独立语义 checker 和跨平台 goldens 验证；Git 元数据只作
显式证据，不能成为恢复来源。

每次状态事件含 run/task、前后状态、单调序号、时间、主体、输入证据和原因；事件哈希链用于发现缺失/重排。对象先临时写、校验、原子落位；事件持久后才更新可重建投影。断尾日志处理不得丢弃已确认事件而猜测成功。

接受事务的 reader contract：只有绑定父快照、task/attempt、候选及证据根的有效 review 和完成发布的 receipt 同时存在，才允许作为下一任务父快照。崩溃在候选、review、receipt、事件或投影之间时均重放 journal 判定；不得靠目录名或单个 PASSED 字段认定接受。哈希证明完整性，不证明发布者身份。

`evidence-manifest.schema.json` 将 evidence root 冻结为单个 task attempt 的评审前不可变索引：绑定任务定义、
解析策略、父/候选 snapshot，并引用状态事件、错误、adapter、hook、artifact、change-set、diff、ticket、
repair、authorization、effect、cost 与 handoff 对象摘要。评审后生成的 verification/export/lifecycle 记录
不得反向进入该 root。它不内嵌日志，不从对象存在推断成功，也不包含 review/waiver/promotion receipt；后者
单向引用 evidence root，避免摘要环。条目排序/唯一、同 attempt 归属、对象存在、必需证据覆盖及脱敏
真实性由独立 checker 判定。

`review-receipt.schema.json` 是唯一产生评审结论的对象，直接引用 `evidenceRootHash` 并输出 `approve/reject/waive` 之一。
`recordedBy.type` 限定 `operator|policy`，禁止 `agent|system` 自批；`reviewMode=policy` 必须绑定已批准的
`policyHash`。`waive` 必须同时给出人工 `authorizedBy`、`policyBasisHash`、豁免 `scope` 和非空 `expiresAt`，
不得等价于匿名自动批准。评审者与候选变更产生者是否同一身份、`evidenceRootHash`/`policyHash` 引用
是否真实存在及 waiver 到期后不得复用，均由独立 checker 判定。

`promotion-receipt.schema.json` 将父/候选 snapshot、evidence root、review receipt、停机与租约证据绑定为
单个发布事务。只有 outcome=completed、acceptedSnapshotHash 等于候选摘要，且 review 为 approve 或仍有效
waive 时，候选才可供下游消费；failed/uncertain 均保持 acceptedSnapshotHash=null 并阻断推进。发布顺序、
同 attempt 唯一 completed receipt、崩溃 reconcile 和 accepted 引用闭包由 journal/checker 判定。

`handoff-receipt.schema.json` 冻结一次 `manual-handoff` 归还的完成事实：绑定 `handoffPolicyHash`、操作员
身份、租约证据与归还前后 manifest/diff；`complete` 要求非空 `hookResultEvidence`，`abort/request-agent`
则必须为空。越界、秘密或未知进程扫描失败不产生该 receipt，只产生 `error` 记录并保持暂停。

managed-change-set：读全部目标→按全局顺序在内存模拟→检查 marker/前置哈希/断言/边界→持久 journal→逐文件原子替换→写后全量核验→记录 receipt；失败整组回滚，回滚本身失败则隔离并暂停。禁止覆盖外部修改，禁止运行进程存活时恢复。

`change-set.schema.json` 封闭 create/delete/replace-exact/insert-before/insert-after 五类操作，并绑定 task
attempt、父 snapshot、前后 manifest、逐操作前后字节摘要、精确 assertion 和行尾策略。insert marker 必须
从 0 次变为恰好 1 次；replace 可选 marker 也遵守该规则。现有文件保留单一既有行尾，创建文件显式选择
LF/CRLF；混合行尾、模糊/regex 匹配、序号断裂、重复 marker 或任一摘要不符均在写入前拒绝。

isolated-workspace：直接工具写入仅限可丢弃运行目录；记录完整前后 manifest/diff/进程/gates；接受边界仍为整个 task。不能把部分语言、部分文件或“代码成功但文档失败”的子集发布。

### 4.1 证据封存屏障与不可变上下文摘要（P43 权威）

一次 task attempt 的接受终局由**封存屏障**独占：引擎必须先把该 attempt 的证据引用闭包落盘为封存记录（`seals/<runId>/<taskId>.<attempt>.seal.json`，独占创建 + fsync，失败不留半写文件），记录绑定父快照、候选摘要、`evidenceRootHash`、review 与 promotion 收据摘要、两项决策值、上下文摘要 K 与闭包成员；随后才写 `task-accepted` 事件，其输入证据末尾附封存记录摘要。写入失败、记录不可读、闭包含非法摘要或 K 不匹配时，一律不得产生 completed 终局，只能转入修复或暂停。

恢复与加载必须验证封存：`New` 与 `Recover` 对每个 PASSED 任务读取封存记录、重算摘要并要求其出现在该事件的输入证据中；缺失、篡改或不匹配按恢复不确定处理，禁止补造、覆盖赢家或继续结算。

K 是不可变上下文摘要（域分隔 `proofrail:context-key:1`），由 run/task/step、解析后的 attempt、父快照、工作区根、执行目标、请求身份与请求摘要构成；重入时重算必须相等，任一项变化（尤其 attempt）都必须拒绝复用。

attempt 的唯一真源是持久执行上下文（`TaskAttemptResolver`）；缺省回退到事件投影中该任务已出现的最大 attempt，从未启动则为 1。请求、收据、实体键与事实提取必须使用同一解析值，不得写死。

### 4.2 就绪分级与探针许可一次性语义（P44 权威）

`readiness.go` 把就绪分为三级且严格分离：`ReadinessGoal` 只有 `GoalProbe` / `GoalAcceptance` / `GoalProduction` 三值。`Readiness` 是 sealed 接口（未导出标签方法），包外无法声明第四级或伪造已有级；三组具体类型 `ProbeReadiness`（仅 `Permit()`）、`AcceptanceReadiness`（仅 `Acceptance()`）、`ProductionReadiness`（仅 `Release()`）各带自己的取值方法，取错级别无法编译，探针结论不能顶替接受结论。`EvaluateT027BReadiness` 是唯一构造入口，且为纯函数：零 I/O、不改输入、不消费许可。

判定按级执行：`GoalProbe` 缺绑定许可 ⇒ `ErrProbePermitMissing`；`GoalAcceptance` 只持探针证据 ⇒ `ErrReadinessProbeNotAcceptance`；`GoalAcceptance` 缺绑定或绑定非法（attempt 小于 1、任务键为空、封存哈希不合形）⇒ `ErrReadinessEvidenceIncomplete`；`GoalProduction` 缺二级材料的判据只看 `Seal == nil`，不看是否带探针证据，命中即 `ErrReadinessAcceptanceMissing`；缺 AT-23 接受哈希 ⇒ `ErrReadinessProductionAT23Required`；哈希非法或 goal 未知 ⇒ `ErrReadinessEvidenceIncomplete`。证据哈希接受 `sha256:` 前缀或裸 64 位小写十六进制。

探针许可是**一次性额度**，三态 `Unused` → `Claimed` → `Spent`，`Spent` 为终态，没有任何转移回到 `Unused`。**线性化点是标记文件的 `O_CREATE|O_EXCL` 创建加 `Sync` 成功**，不是内存 CAS；内存状态只是同进程的快速拒斥缓存，它能领先磁盘、绝不落后于磁盘。`Require` 因而返回 nil 当且仅当标记已在盘：先快速拒斥（已 `Claimed` / 已 `Spent`），再落盘，落盘成功才返回 nil；`O_EXCL` 冲突（他人已持有）与其它落盘失败（空路径、目录创建、写、`Sync` 失败）一律把额度置 `Spent` 并返回 `ErrProbePermitConsumed`，即 fail-closed，绝不退化为静默放行。

失败、超时与重启均不重置额度：`LoadProbePermit` 见到标记即重建为 `Spent`，标记体损坏同样按 `Spent` 处理，无标记才是 `Unused`。`Complete` 以 `CAS(1→2)` 落终态，对已 `Spent` 幂等，对从未 `Require` 的 `Unused` 返回 `ErrProbePermitInUse`，故完成动作不能凭空造出额度。上下文取消发生在落盘之前则不消耗额度；落盘之后取消仍然消耗，被放弃的尝试不退额度。标记文件的生命周期归调用方：删除标记等同于重新签发额度，生产路径不得删除。

边界：本切片只落判定实现与测试，C7 / N4 的端到端接线已由 P69 `T027B-E2E-WIRING` 完成（报告：`docs/validation/t027b-e2e-wiring{,_EN}.md`）；`internal/console/**` 的接线点见该报告 §2。

## 5. Gate Hook 协议

kind 使用 precheck/build/test/verify/review/cleanup；按序执行。`executable + args[]` 不经过隐式 shell，cwd 必须落在授权运行工作区；环境继承白名单，网络默认拒绝，资源/输出/时长必须可执行限制。需要 shell/container/remote/PTY 是独立能力声明，不支持则拒绝而非弱化策略。

`hook-result.schema.json` 分离 `executionOutcome`（runner 事实）、`assessment`（门禁判断）与
`policyDisposition`（后续控制流），并绑定 hook 定义、执行序号、起止、退出码、stdout/stderr、产物、runner/
停机及错误证据。启动失败、超时、资源终止、进程无法停止、产物缺失和扫描失败均有独立 failureKind；
`warn` 仍为 failed 且不得冒充 PASS，retry 消耗统一预算，cleanup 失败不能抹去原失败。跨记录引用、实际
产物、扫描/停机充分性与重试预算由 checker/runtime 判定。

生成 hook A：只从锁定模板生成参数化命令→语法/模板/依赖/危险能力校验→独立批准→哈希绑定挂载。generated 默认禁用；生成器不能修改自己的验证规则或批准自己。任意生成脚本 B 不进入 S1。

## 6. 票据、修复与交接

ticket 分类沿用 task-static/code-fix/noncode；上下文包含所属 run/task/attempt、失败证据、允许动作、预算和租约。相同指纹预算按 pending_review→override_window→hard_block 限制，具体阈值/有效修复证明必须先冻结，禁止模型自行重置预算。

Prepare 在隔离区建立候选与父摘要；Inspect 比较范围/diff/所有权；Validate 运行冻结门禁；Promote 再校验停机、租约、父/候选/验证摘要与授权，原子提升并写 promotion receipt。任何步骤变化都令后续陈旧验证失效。评审拒绝后修复必须新 attempt，不能改写旧 receipt。

handoff：停止受管写者→flush journal→捕获 manifest→WAITING_FOR_OPERATOR→人工独占写租约。complete 收回租约并检查越界/秘密/未知进程、运行规定 gates；abort 保留失败证据、丢弃本次候选；request-agent 建新 attempt 并注入经确认结论。到期/断线不自动通过或转租；secret-direct 无安全终端则暂停。

## 7. AgentRunner 与辅助消息通道边界

ProofRail 端口接受版本化 context envelope：任务契约、父快照、已确认决策、最新失败证据、未决票据、预算、授权 target、允许副作用及引用摘要；返回外部执行事实和候选引用，不返回可信的 task PASS。`agent-runner-request` 以 `requestId/runId/taskId/stepId/attempt` 标识调用，以 `workspaceHash/contextHash/parentSnapshotHash/authorizationHash/budgetHash` 绑定不可变输入，并显式列出 `allowedTargets/allowedEffects`。请求还必须绑定 `effectMappingVersion="1"` 与 `effectMappingHash="sha256:2c9609ee374bfc79bd0ed997aea6cfe4865c82ed0216d1a4a288139e0b0c92d4"`。v1 固定 canonical mapping body 为 `{"local-process":"local-discardable","workspace-write":"local-discardable"}`，摘要输入是 UTF-8 域 `proofrail:agent-runner-effect-mapping:1\n` 后直接拼接该 RFC 8785 canonical JSON；该映射是实现内契约常量，不产生 runtime mapping record。`authorizationHash` 必须精确绑定且唯一定位一条 authorization grant `recordHash`；准入先按该 hash 找到唯一 grant，再按其 `authorizationId` 在授权账本验证 active/unrevoked/unexpired，并要求 `runId/taskId/stepId/allowedTargets` 与请求绑定一致。`budgetHash` 必须精确绑定该 request 的 cost `reservationHash`，不是 `ledgerHash` 或 allocation hash；该 reservation 必须仍 outstanding（不存在 settlement），且 `runId/requestId/authorizationHash` 与请求一致。每个 `allowedEffects` operation 必须存在于请求绑定的映射版本中，映射所得的每个 effect class 必须包含于 grant `effectClasses`；grant 可包含额外 class。未知、缺失或篡改的映射版本/摘要、未知 operation、grant class 覆盖不足均须在消费 request replay 身份或 dispatch 前 fail-closed。这些绑定语义由 Schema、canonical 向量、semantic fixtures 与 Go admission 共同冻结，但不表示 T027 production AgentRunner 已实现或 AT-23 已通过。生产 admission 是纯 preflight 与不可变绑定：不得消费 request replay 身份、不得发布 R/C 或写 replay store、不得启动进程；首次 dispatch 资格与 replay 身份消费由 dispatch 路径在发布 R 之后依据 replay store 判定；admission 的结论是评估时刻的 preflight verdict，不是锁，可能在 dispatch 前失效，dispatch 在发布 R 之后、允许 launch 之前必须重新确认授权未被撤销且预算 reservation 仍 outstanding，任一不满足即 fail-closed，不得把先前的 admission 通过当作 launch 许可。`mode=create` 不得携带 prior session，其首个事件建立该 request 唯一的 session 绑定；`mode=resume` 必须绑定 `priorSessionId` 与 `priorCompletionHash`。每个 attempt 有固定关联身份；启动前持久化请求和授权摘要，同 requestId 同摘要可重放，不同摘要冲突，重复请求不得重复启动未知状态的代理或应用同一候选。新业务 attempt 产生新身份并计费；恢复必须绑定原 attempt、会话和工作区，无法证明连续性时从持久 envelope 建立新 attempt，不猜测续接成功。缺失、重复、异摘要、已结算、过期/撤销、映射或 scope 不匹配一律 fail-closed。

任何 AI 辅助入口启动前必须对实际使用的 provider profile 和通道执行 fail-closed 可用性预检。profile 只保存 provider 类型、base URL、模型、传输选项及不透明 `secretRef`；API key/token 不得进入配置、摘要、日志、错误或证据，运行时只能由系统 SecretStore 解析并临时注入子进程环境。`agent-runner-cli`、`sessionbridge-silent`、`sessionbridge-visible` 分别产生 `available`、`unavailable` 或 `unknown` 结论，彼此不得继承；配置合法、秘密存在、CLI/扩展已安装、IPC 可达或 visible 已投递均不足以证明 AI 可用。只有绑定 profile 配置摘要、通道、探测时间和证据，且在显式请求预算内完成该通道最小真实响应后，才能记录 `available`（CLI 侧额度属于候选平台事实，可高于产品请求预算；实际传参以探测证据的 argv 摘要为准，产品请求预算仍独立强制执行并记录请求用量）；**本记录不含费用维度，但不得因此读作「费用未发生」**——CLI 侧实际计费与调用数由候选平台记录，产品侧不重复计量、也不对货币账单作出保证；陈旧、超时、未执行或证据不完整一律阻断。失败原因至少区分 `configuration_invalid`、`secret_missing`、`credential_rejected`、`account_unavailable`、`quota_exhausted`、`network_unreachable`、`tls_or_proxy_failure`、`provider_unavailable`、`model_unavailable`、`policy_blocked`、`cli_unavailable`、`sessionbridge_unavailable`、`lm_api_unavailable`、`visible_delivery_unavailable`、`response_invalid`、`timeout`、`byok_confinement_unproven` 和 `unknown`。某通道不可用不得自动切换 provider、模型或其他通道；非 AI 功能可继续运行，但对应 AI 入口保持禁用并显示结构化原因。

对 `agent-runner-cli` 通道的可用性探测，探针可执行文件的安装来源必须可证明不可变：Windows 上以稳定绝对路径命名且其所在安装目录的 ACL 对本用户令牌关闭写入/删除；Linux 上其安装目录全路径各组件对本用户不可写，且可执行文件为 ELF 或对其 shebang 解释器同样满足不可变条件；其余平台 fail-closed。该证明以链配置目录派生路径下的 store-local 载体 `ai-install-source-proof.json` 持久化（写入方 = ProofRail 检查命令、读取方 = 检查命令（每次启动前重读）与探针执行器（每次启动前实时重验路径→文件身份→摘要）；载体不得由调用方自选路径）。安装来源不可证明时，不得记录 `available`（以 `cli_unavailable` 分类拒绝）。本载体的 Windows ACL 与 Linux 模式/属主判定分别由平台专属实现承担，判定失败一律 fail-closed。Windows 上该安装来源路径的根名称链（卷根以下各组件）必须逐组件以「打开为自身」分类，junction、symlink 与其他 reparse 标记一律拒绝；UNC、扩展与相对路径同样拒绝。该判据只约束取证绑定的名称链，与 spawn 名的既有表述互不替代。

`windows-credential:<target>` 引用由当前用户的 Windows Credential Manager generic credential 实现，持久性为 local-machine；它不等同于运行隔离，也不证明 provider 可用。`prfrail secret set` 只能从已确认的本地控制台无回显读取秘密，禁止 argv、重定向、管道、JSON 请求体或普通 stdin 注入；`status` 只返回引用与存在性，`delete` 幂等且三个命令都不得显示秘密。adapter 只接收解析后的短暂字节副本，使用后清零；系统错误只返回稳定分类，不得拼接 credential blob。非 Windows 平台在各自 SecretStore backend 完成前明确 fail-closed，不共享或猜测 Windows 凭据。

secret 认证模式的 `agent-runner-cli` 探测在无法证明子进程禁写未脱敏落盘时，不得解析凭据、不得启动子进程（零启动拒发 BYOK）：证明依据 = 白名单 argv（无日志目的地）、环境白名单、仅继承标准流句柄与已验证的可执行文件描述符（Linux 上为 `/proc/self/fd/3` 所引的已验证 fd；不得传递任何其它句柄）、受限工作目录与有界内存输出，外加平台写限制判定（Sandbox 检查层）；任一项不可证即拒发，拒绝证据只用稳定闭集分类。host-auth 路径不适用本门禁。

链配置可选顶层 `ai` 只持久化 `profiles[]` 与 `channels[]`。每个 profile 使用 `profileId/providerType/baseUrl/model/wireApi/authMode/secretRef` 非秘密字段并按 `proofrail:ai-provider-profile:1\n` 计算独立配置摘要；`model` 不得取 `"auto"`（自动路由使实际模型不可核查；host-auth 路径同样适用，operators 须显式 pin 模型），探针 argv 层由代码 fail-closed 拒绝（静态 profile 校验不拒绝该值）；`channels[]` 的每项只含 `channel/profileId`，channel 限于 `agent-runner-cli|sessionbridge-silent|sessionbridge-visible`。两个数组必须按主键字典序排列且拒绝重复；每个 channel 引用已声明 profile，未绑定的通道保持未配置并 fail-closed，不继承其他通道。host 认证不得带 `secretRef`，secret 认证必须带不透明引用与 HTTPS base URL。`config explain` 可显示 profileId、profile 配置摘要及 channel 绑定，不得显示 `secretRef`、凭据存在性或任何解析值；静态 `validate/config explain/preview` 不读取 SecretStore，也不发起可用性探测。

正式 AI 执行通道为 `AgentRunner` 端口的 CLI Agent adapter。adapter 只负责把统一请求映射到经固定版本和摘要绑定的外部 CLI，不把厂商 transcript、私有会话格式或退出码直接提升为核心状态。启动前必须探测并记录：规范化 `os`/`arch`、CLI 平台包/构建指纹 `platformHash`、可执行文件身份/版本、非交互调用方式、工作目录绑定、机器可读事件或完整日志、会话创建/恢复、取消与进程树停机、工具/网络/权限约束、费用用量以及无人值守确认行为。候选身份至少由版本、`os`、`arch`、`platformHash`、`executableHash` 和 `configHash` 共同确定；同版本其他平台不得继承其结论。`platformHash` 不单独证明内核、文件系统或 OS 强制边界，这些仍由 enforcement 配置与运行证据证明。任一 required 能力不可验证即 preflight 阻断；不能用提示词承诺替代 OS/runner 限制。

CLI capability 记录保持候选自身事实，不得因外部补偿而把 `unsupported` 改写为 `verified`。preflight 必须先将当前环境规范化为 `os`/`arch` 并计算 `platformHash`，与 capability 三项精确匹配；即使 capability disposition 为 compatible 也不得跳过平台校验。若工具或网络控制由外部执行边界补偿，必须另有 `agent-runner-enforcement` 记录：以 capability `recordHash`、`executableHash` 和 `configHash` 绑定同一候选，并要求 enforcement、capability 与当前评估环境的 `platformHash` 三方一致，分别记录 `toolControl` 与 `networkControl` 的运行证据，并使用 `proofrail:agent-runner-enforcement:1\n` 域分隔摘要。组合 preflight 只在候选其余十项均为 verified，且两项控制分别由候选自身或绑定的外部边界 verified 时准入；enforcement `probedAt` 不得早于 capability `probedAt`、晚于评估时刻或超过准入策略规定的最大 enforcement 证据年龄。缺记录、错候选/配置/平台绑定、unknown/unsupported、重复或陈旧证据、任一控制项没有 verified 来源均阻断；风险确认、目录隔离、提示词和事后扫描不能替代该记录。外部边界只补偿明确列出的控制项，不改变原 capability disposition，也不证明 task PASS。

当前 AgentRunner 产品开发与交付范围仅为 `windows/amd64`。Windows 版本完成后，`linux/amd64` 以 Ubuntu 24.04 VM 或等价可证明环境作为下一独立开发与探测目标，在完整 capability、enforcement 与 AT-23 证据通过前不列为支持。macOS、ARM 及其他 OS/架构组合只预留扩展点，暂不承诺排期或支持状态；后续可在原生环境或 GitHub Actions runner 上独立探测。虚拟机、模拟器或 CI runner 只有在能证明目标内核、架构、文件系统、进程、权限与网络边界等价时才可作为对应平台的完整 enforcement 证据，否则只用于开发反馈或能力探测，不得产生正式 compatible 结论。平台专属代码通过窄接口和按平台实现隔离，共享 wire、状态机和 fail-closed 语义不得依赖 Windows 命令或路径。

CLI Agent 只在为当前 task/attempt 物化的可丢弃 run-workspace 中工作，不得写源目录、store、策略、门禁实现或接受记录。它可在授权范围内检索/读取文件、直接修改 isolated-workspace、运行允许的开发工具并迭代诊断；不得自行 commit、push、发布、扩大网络/target、批准候选或清除证据。ProofRail 记录启动 argv 的脱敏形式（整条 argv 的 RFC 8785 canonical JSON 摘要，摘要输入固定为 `{"executable":<可执行文件>, "args":[<token>…]}`、域 `proofrail:agent-runner-launch-argv:1\n`，token 数与总字节数均只计 `args`（字节为该 token 的 UTF-8 字节长度），记录三元组按「全缺或全在」出现且任一存在即须齐整，计数须在 `0` 至 `2^53-1`（含）的可精确往返范围内；argv 明文（含不可解码字节）不得进入任何 ProofRail 写入的记录、日志或错误文本）、cwd、环境白名单摘要、agent/config/version 摘要、session ID、进程身份、事件/日志、时间/调用/费用、停止证据以及前后 manifest/diff。机器事件缺失时原始 stdout/stderr 只能作为不透明日志，不能推断工具调用完整性。
冻结策略制品在装配期封存时，其摘要锚必须以 `managedWriteProofShape` 记录 `ManagedWriteProofShape`（闭集仅 `creation` 与 `reuse`）；重入复验按该 Shape 重建同域并逐字节对证，字段缺失或取值未知一律拒绝（fail-closed），既有锚不迁移。写保护观测摘要随身份观测域并存：身份观测域按自身口径独立判定，不参与本 Shape 的四槽重建，与四槽域摘要永不比较为相等。身份观测域在契约中独立声明；其接入冻结锚装配与复验由本节后续句协议先行定义，当前生产封存与复验仅按四槽域执行。身份观测域接入冻结锚装配与复验的形态：装配期封存若在锚中携带身份观测摘要，则该摘要必须以本域重建并逐字节对证（与四槽域摘要各自独立重建、永不比较为相等）；身份观测域接入冻结锚装配与复验的形态按三态区分：一、确认未接入（历史旧锚）：仅按既有四槽域规则复验，不得因缺少身份观测摘要被误拒；二、已接入且已确认：必须封存身份观测摘要，复验时摘要缺失、不可重建或不一致一律失败关闭（fail-closed）；三、已接入未确认或接入状态无法确认：无论摘要是否存在，一律失败关闭（fail-closed）。既有锚不迁移、不追溯补签。接入生效边界由生产选择面边界句与受管身份供给纪律句共同界定。

受管身份写保护观测的摘要域为 `proofrail:agent-runner-policy-write-guard:2\n`（域版本 `:2`）；观察向量固定为四槽 `[策略目录 | 父目录 | 制品 | 锚]`，缺失的槽以规范空标记 `∅` 占位，槽序与槽数不随对象是否存在而变化，跨版本摘要不得比较为相等。

受管身份写保护观测的**身份观测域**为 `proofrail:agent-runner-policy-write-guard-identity:1\n`（域版本 `:1`），独立于四槽观测域存在，二者摘要永不比较为相等。该域证据按平台半面各自独立判定、无跨平台继承：Windows 半面按受管身份观测（IdentityKind 闭集仅 `current` / `dedicated` / `restricted` / `appcontainer`；dedicated = 专用账户主令牌，restricted = 受限令牌；观测必须绑定同一身份，kind 与令牌不一致即 fail-closed；身份派生失败绝不回落操作员令牌）；Linux 半面只可观测 `current`，任何非 `current` 身份请求一律拒绝；非 Windows 且非 Linux 平台尚无观测实现，所有请求一律拒绝。给受管主体授予任一 mutation right 时，观测仍必须判 REFUSED（守恒语义不得弱化）；已完成的观测因 mutation right 判 REFUSED 时仍保留非空摘要供拒绝证据携带（P115 实证属四槽域路径），本域在此声明；生产接入落地前不产出本域摘要，接入落地后的摘要义务由接入语义句定义。闭集定义可命名的身份种类、不承诺每类在当前平台可观测：appcontainer 为已命名但在 S2 阶段一律 fail-closed（不可观测）的 kind。受管令牌来源与生命周期：身份观测所用受管令牌必须与 spawn 所用受管令牌同源同绑定（kind 与令牌一致，绑定不一致即 fail-closed）；观测令牌的派生与关闭遵循受管进程令牌生命周期纪律——用完即关、不跨 run 复用，派生失败绝不回落操作员令牌。

策略写保护供给纪律以叙述并入本观测（P116–P118 口径，不立独立摘要域）：受管主体 deny 供给（策略目录双 deny ACE、run root 非继承 deny）、workspace 显式 Modify 授权与成对 apply/revert + 基线恢复为装配机器纪律；恢复判定按逐槽「存在性 → DACL 存在性对等 → 显式 DACL（含 `P` / `D:` 段）全等」执行，完整 SDDL 差异降级记录，空白或非法 SDDL 一律拒绝；供给证据由供给脚本与守卫腿测试承载，不入本段任何摘要域。在受管身份下执行 ACL 供给时，供给目标 SID 为该受管身份 SID；供给完成后，仅当以同一绑定的受管令牌完成身份观测域（而非仅四槽域）观测，并证明受保护对象上的适用 mutation rights 均被拒绝（未残留可写权限），才可作为该身份的准入证据；观测因发现 mutation right 判 REFUSED 时不得作为准入证据（仍仅供拒绝证据携带）。本句不改变本节既有恢复判定句与 fail-closed 句。

**生产身份选择面边界**：生产入口装配的身份选择面在本契约中独立声明：可选择值必须属于身份观测域的 IdentityKind 闭集；默认与缺省 = `current`。选择面的实现与对外启用由后续实现子片承担；实现落地前生产构造保持 `current`、不得静默切换身份。任一非 `current` 选择以三条前置同时成立为生效边界：该平台 Step 6b 身份感知观测已接入（身份观测域接入语义句）、受管身份 ACL 供给纪律已生效且供给完成后经身份观测域按准入判据证明适用 mutation rights 均被拒绝（受管身份供给纪律句）且该（平台 × 前提）发布耐久等级为 `proven`（升级路径句）；任一前置不满足即拒绝该选择（fail-closed），绝不静默降级为 `current` 放行。本边界只声明契约形状，不扩生产实现，不改变身份观测域与四槽观测域的判据与生效边界，也不改变本节的平台等价口径。

代理报告 completed、退出 0 或最终文本只表示外部执行结束。ProofRail 必须先独立运行声明的 build/test/verify gates（门禁挂钩步是任务步骤表的一员，先于 postflight 与候选冻结执行），再证明进程树停止、重新扫描 workspace、校验范围/秘密/副作用（postflight），随后冻结 candidate；通过后仍进入独立 review/promotion。超时、失联、无法停止、会话恢复失败、日志或费用不完整、外部副作用不明均为 uncertain 并保持暂停，禁止换会话盲重试。AgentRunner 的 request、capability、enforcement、event 与 completion wire 分别使用 `proofrail:agent-runner-request:1\n`、`proofrail:agent-runner-capability:1\n`、`proofrail:agent-runner-enforcement:1\n`、`proofrail:agent-runner-event:1\n`、`proofrail:agent-runner-completion:1\n` 加对应 body 的 RFC 8785 canonical JSON 计算 `recordHash`。集合在计算前按字典序排序并拒绝重复。requestId、probeId、enforcementId、eventId 和 completionId 分别是其主去重键；同键同摘要为幂等重放，同键不同摘要为冲突；event 还禁止同 session/sequence 绑定不同记录或同 request 漂移到不同 session，completion 还禁止同 request 产生不同终局记录。capability 只有固定矩阵全项带运行证据且为 verified 才可单独 compatible；绑定的 enforcement 可按上段规则形成组合准入，但不改写 capability 事实。completion 的 completed 仅表示外部执行、停机与证据采集完整，不表示 task PASS。

`agent-runner` replay store 对每个 requestId 分别以 request 文件 R 和 completion 文件 C 保存一条 canonical JSONL。每个文件必须以原子、无替换发布；协议单调，不得删除、替换或追加已发布文件，且完成方必须先发布 R 后发布 C。如某（平台 × 前提）经本节「C6 判定路径」完成协议先行修订并经独立评审后激活预建槽位实现，则该平台**R/C 与 L/T、`launch-identity` 与 `terminal-closure` 记录文件**的发布可见性以槽内头标志提交为准，其目录项在首次派发前由装配层预建一次性建立、此后永不重建或替换；未激活的平台与激活前的实现维持本段既有口径逐字不变。Unix 构造器只接受已存在的稳定绝对 replay root，并在返回前建立 `requests/`、`completions/`，每建立或确认一个子目录即同步其父 root；任一 bootstrap 同步失败必须使构造器 fail-closed。原子 no-replace 可见性与断电耐久性是不同事实：在本地 Unix 文件系统上，只有新 link 创建成功后其父目录 `fsync` 成功，才可把该次发布记为 `proven`；若父目录同步失败，调用必须 fail-closed，并保留已可见记录而不是回滚它。Windows 实现可提供原子 no-replace 可见性，但新目录项持久性的等级**不是平台常量**：按本节「发布耐久等级与升级条件」逐平台、逐前提判定，生产构造器的发布耐久能力必须报告为该平台当前等级（未满足该条款全部判据时即 `unproven`）；依据 B3b 结论账本（`docs/validation/t027-b3b-durability.md` §4），Windows 结论是**分级**的（C2 `proven`，其余 `unresolved`），不是整体升级，Windows 平台发布耐久等级仍为 `unproven`。任何可能产生 `first-dispatch` 的操作必须先拒绝 `unproven`：`RecordRequest` 返回可由 `errors.Is` 识别的 durability-unproven 错误、不创建 R，且绝不返回 `first-dispatch`；零值也不得绕过此门禁。未证明状态下 `RecordCompletion` 只可无写入地重放已有且绑定有效的 C，任何需要发布 R 或 C 的调用同样拒绝。读取 R/C 时，首次观察到 R 缺失而 C 存在必须进行有界重读以在本地文件系统收敛；在界限内观察到 R+C 是合法终局而非孤儿。稳定的 C-without-R 是真正孤儿，必须 fail-closed，且 `State`、request/completion 重放不得写入 R 来修复它。no-replace 碰撞后的有界重读若仍无法看到或判定赢家，结果是 replay-store convergence failure / uncertain，而不是 request/completion conflict。所有影响安全决定的尾读同样必须收敛；磁盘中 R/C 的绑定不一致是 replay-store corruption，而调用者给出的 request 或 completion 摘要不一致仍按既有 validation/conflict 处理。该局部持久化语义不实现生产 AgentRunner，不改变 T027 `BLOCKED / NOT IMPLEMENTED`，也不使 AT-23 通过。本段的 Windows 升级路径与前置清单见本节「发布耐久等级与升级条件」；在全部升级前置均满足之前，Windows `RecordRequest` 的耐久门维持既有拒绝语义逐字不变。

**发布耐久等级与升级条件**：发布耐久等级为三态 `proven` / `disproven` / `unresolved`（`observed`/`falsified` 等只作证据注释，不作等级）；判定单元是**（平台 × 前提 P）**，任何等级表述必须同时携带平台、前提与证据，禁止把某前提下的等级改述为无前提的平台级等级（平台级等级只可表述 `unproven` 默认态，或携带前提与证据），任何 `proven` 都必须能追溯到“哪个平台 + 哪个前提 + 哪些证据”。同一判定单元内，某机制记 `proven` 必须在**同一前提下**同时具备 (a) 可复现注入或对照证据（有效轮落在允许集内、证据包可由轮次记录与 journal 复算、无真孤儿）、(b) **区分力门**（在同一装置、同一写入器与同一记录级载荷下，负对照出现 ≥1 次丢失、正对照零丢失；门不成立即封顶 `unresolved`）、(c) **机制证据**（该轮所主张的持久化机制确实执行过）；**任一缺失即 `unresolved`**（`unresolved` 只表示未能建立主张，不得读作“不耐久”或“已被证伪”），存在可归属反例（阶段命中且机制确已执行仍丢失）即 `disproven`；不得以“未观测到丢失”或“某轮成功”兑现 `proven`。禁止“永久耐久 / 长期保证 / 已验证断电安全 / 跨前提普遍耐久”类句式；`proven` 只能表述为“该前提下、该装置与统计分辨率内未观测到反例，且机制确已执行，且装置具备区分力”。候选机制等级与**平台发布耐久等级**是不同对象：平台等级只由该平台生产实现所采用的机制在**覆盖目标部署环境的前提**下的证据决定；没有任何前提满足全部判据时平台等级为 `unproven`，运行期 `unresolved` 与 `disproven` 一律按 `unproven` 行为执行。本地 Unix 文件系统上的“新 link 创建成功且父目录 `fsync` 成功”在既有契约口径下视为满足全部判据的实例（其前提即“本地 Unix 文件系统类”，判据映射见本节的 Unix 构造器规则）。**升级的解锁边界**：某（平台 × 前提）升级为 `proven` 后，仅在该平台、该前提覆盖的部署环境内解除对应拒绝——`RecordRequest` 可发布 R 并返回 `first-dispatch`、launch-intent 可发布并允许 spawn、终局发布可在结算之前进行；不解锁任何其它前提或其它平台（各保持自身等级的拒绝），不豁免 AT-23（仍必须通过），不豁免独立评审与协议先行，也不放宽 `first-dispatch` 之外的任何门禁。平台等级升级必须协议先行修订本节、证据可追溯并通过独立评审。**Windows 升级路径（协议前置清单）**：Windows 平台发布耐久等级的升级以生产实现所采用候选机制（当前契约形态 = C6 槽容器，出处本节 C6 判定路径）在覆盖目标部署环境的前提下的证据为准；升级前置 = (i) 本节的协议先行修订已完成并通过独立评审；(ii) 该（平台 × 前提）证据满足本节三要件（可复现注入或对照证据、区分力门、机制证据），允许集按附件 C 逐轮可复算且无真孤儿；(iii) 不存在可归属反例。任一前置不满足即保持 `unproven`，且 `unresolved` / `disproven` 一律按 `unproven` 行为执行；升级只解除该证据所覆盖记录类对应的拒绝（记录类覆盖边界：记录类闭集 = `request-completion`（R 与 C 槽记录文件）、`launch-intent`（L 槽记录文件）、`launch-identity`（`launches/identity.<launchId>.jsonl` 记录）、`terminal-intent`（T 槽记录文件）、`terminal-closure`（`terminals/terminal-closure.<requestId>.jsonl` 记录）；经本修订扩展后，C6 槽机制证据覆盖的记录类为五名闭集全体（即 R/C 槽、L/T 槽、`launch-identity` 槽与 `terminal-closure` 槽记录文件）；各记录类须各自证据覆盖（记录类互不外推，非槽路径观测不得折抵槽取证）；C6 取证完成与是否解除拒绝按记录类分别判定——某一记录类未取证或未满足前置时仅该记录类保持拒绝，不因此对已满足前置的其它记录类新增拒绝；`launch-identity`、`terminal-closure` 以及未来经协议修订新增的其它记录类须各自证据覆盖，其发布门维持独立门控、不受其它记录类槽证据联动，在各自证据覆盖满足三要件前恒拒且恒 `unproven`；升级前置清单不将未满足前置的记录类列入升级后拒绝取值；生产接线落地前，解析器枚举与门控维持现状逐字不变，生产 L/T 恒 `unproven`），不豁免 AT-23、不豁免独立评审与协议先行、不放宽 `first-dispatch` 之外的任何门禁。B3b 分级结论（C2 `proven`、其余 `unresolved`）不构成整体升级，也不改变本节既有判定单元与解锁边界句。

**C6 判定路径**：（C6 定义）C6 指每 requestId 的五名闭集（`request-completion`、`launch-intent`、`launch-identity`、`terminal-intent`、`terminal-closure`）记录文件作为槽文件在首次派发前预建：目录项一次性建立、此后永不重建或替换；发布 = 槽内写 payload + 数据 flush + 槽内头标志提交（payloadLen 0→len）+ 头 flush，可见性以槽内头标志界定而非目录项创建（出处 `docs/validation/t027-windows-publication-durability.md:28`、`docs/ADR_REGISTER.md:23`）。（预建生命周期，Q1=B，2026-11-04 用户裁定）**本裁定推翻 r1 的 High 6 判断**：r1「requestId 在 bootstrap 时刻未知」前提不成立（`runtime_agent.go:148→:181` 次序证明 store 构造时声明式 requestId 全集已确定），r1 的「首次发布前预建」解析作废。预建由生产装配层触发：`ExecuteAgentRunnerRun` 在 `NewAgentRunnerReplayStoreForRun` 返回之后、首次派发之前，以 `agentRunnerAssemblyRecords` 已校验的 requestId 全集调用新增可选方法 `PrebuildReplaySlots(requestIDs []string) error`；不得改 `NewAgentRunnerReplayStoreForRun` 签名，调用方必须传全集、不得分批。预建全集 = 该 requestId 全集的 R/C 槽、L/T 槽、`launch-identity` 槽（`launches/identity.<launchId>.jsonl`，其中 `launchId` 由该 requestId 确定性派生：`launch-<requestId>`，与既有生产实现 `agentRunnerLaunchID` 一致并须通过 `ValidID` 合法性校验）与 `terminal-closure` 槽（`terminals/terminal-closure.<requestId>.jsonl`）；上述五类槽（共六槽 / requestId）在首次派发前一次性预建、此后永不重建或替换；预建全集持久化记录与重开核验覆盖全部槽路径，口径与 R/C 槽相同；已预建但从未发布（payloadLen 恒 0）的槽恒读作 absent，不判 corruption。预建失败语义：任一槽预建失败 ⇒ 整个 run fail-closed（store 不可用、不进入首次派发）；部分成功不得视为可用；已建成的空槽允许保留（供重开幂等核验），但 run 必须停。重开语义：重开时对已存在槽只核验（magic + 长度 + payloadLen 合法性）不重建；分配记录（预建全集）已持久化而槽缺失 = corruption fail-closed；从未预建的槽缺失 = 正常。适用边界：预建只对生产装配路径要求；包内测试、A2 dispatch 测试等非生产入口不强制预建。（激活语义）槽路径仅在「构建携带槽实现」且「该 store 本次 `PrebuildReplaySlots` 成功完成（首次预建或重开核验）」两者同时成立时对该 store 启用；构建携带实现但未预建成功的 store（含未调用预建的非生产入口）维持普通记录路径逐字不变；预建失败留下的部分空槽不改变该判定，重开仍按「从未预建」幂等核验补建。槽激活不改变受管身份写保护观测：身份观测域（`proofrail:agent-runner-policy-write-guard-identity:1\n`）与四槽观测域按各自口径独立判定，槽激活不豁免任一观测，也不改变各域的判据与生效边界。（A7 偏离登记）本实现较 A7 原文的偏离点 = 预建由装配层触发而非 bootstrap 程序内部；该偏离不改 C6 的结构性优势（目录项仍在首次派发前一次性建立）。（预建全集持久化）replay root 内落一条 `prebuild-set.jsonl` store-local 记录；重开时声明集必须与该记录逐项一致（同为全集、无增无减），不一致 fail-closed（计划漂移按 corruption）；记录不存在 ⇒ 按首次预建执行（既有槽幂等核验、缺失槽补建，全部成功后发布记录）。prebuild-set 丢失时，漂移检测一并丢失；此为有意降级，安全后果 = 计划漂移检测失效，但 R/C 绑定、orphan、runID 校验照常执行，且 Windows unproven 阶段 first-dispatch 被拒，该降级无实际运行风险。接受该降级。本降级经用户 2026-11-04 裁定接受。（接缝范围）仅 R/C、L/T（launch-intent、terminal-intent）与 `launch-identity`、`terminal-closure` 记录采用槽容器（五名闭集全体）：新增槽发布函数只由五类记录发布点调用，`writeReplayRecordNoReplace` 主路径不动，ownership 等其余 store-local 记录保持原发布与原读取逐字节不变；显式禁止把 ownership 及五名闭集之外的其它记录迁入槽容器，若后续评估认为必须迁，停下升级用户裁决，不得自行扩域。本句修订即接缝范围句「停下升级用户裁决」的裁决落地：迁移范围由用户停点 1 裁定（P137，2026-12-24，ADR-064）为 L/T 两项，并由用户停点 1 裁定（P148，2026-12-29，ADR-074）扩展至 `launch-identity` 与 `terminal-closure`（五名闭集全体）；裁定之外一律禁迁。激活槽路径时，已激活记录类走槽内头标志提交（既有 R/C 槽行为不变），未激活记录类维持既有普通记录发布，五名闭集之外的 store-local 记录仍按普通 no-replace 发布、不迁入槽容器。（槽容器格式）槽文件 = 16B 固定头（8B magic `PRSLOT1\0` + uint64le payloadLen）+ payload（canonical JSONL，与既有 R/C 文件内容逐字节一致）；「一条 canonical JSONL」（`:230`）由 payload 维持，槽头属容器层不属于记录层。已发布 = payloadLen>0 且总长 = 16+payloadLen；空槽 = 总长 16 且 payloadLen=0。L 槽路径 = `launches/intent.<requestId>.jsonl`、T 槽路径 = `terminals/terminal-intent.<requestId>.jsonl`、`launch-identity` 槽路径 = `launches/identity.<launchId>.jsonl`、`terminal-closure` 槽路径 = `terminals/terminal-closure.<requestId>.jsonl`（路径与既有记录文件一致，槽文件以 PRSLOT1 容器承载，payload 与既有记录内容逐字节一致）；五类槽的已发布/空槽/未提交中间态与核验次序、三时点、仲裁、失败重试全部沿用本条款对 R/C 槽的既有句逐项适用；槽路径激活按记录类分别成立：`launch-identity` 与 `terminal-closure` 槽仅当本次构建携带该两类槽的读写实现、且该 store 本次 `PrebuildReplaySlots` 覆盖全部六槽路径（首次预建或重开核验）成功时才激活；仅携带 R/C 与 L/T 四槽实现的构建不激活该两类槽、该两类记录维持既有普通记录读取；槽路径激活后，已激活记录类的读取方按槽头 payloadLen 判定已发布，不按目录项创建判定；预建、发布可见性与读取均按已激活记录类分别适用（旧四槽构建只激活 R/C 与 L/T 四槽，`launch-identity` / `terminal-closure` 槽须本次六槽路径预建或重开核验成功方激活）；未激活 store、未激活记录类与非 Windows 路径维持既有普通记录读取不变。生产构造器对 `terminals/` 适用与 `launches/` 同等的创建或确认、组件级 symlink/reparse 复检与缺失非空即 corruption 纪律。（未提交中间态冻结与校验顺序）「写 payload 后、头提交前」的读者可见结果恒冻结为 absent；校验顺序冻结：① 先查 magic（错 = corruption fail-closed）；② 再查总长是否 ∈ {16, 16+payloadLen}——总长 16 且 payloadLen=0 = absent；payloadLen=0 且总长>16 = 未提交中间态 ⇒ absent（不判 corruption）；总长<16，或 payloadLen>0 且总长≠16+payloadLen = corruption；③ 再按 payloadLen 有界读 payload 并严格解码 + requestId 校验，失败 = corruption。（三时点）头写可见点 = 头字段写入即可能对读者可见（不等待 flush #2）；允许集按两场景分别冻结：进程 kill（页缓存仍在）——头写后读者可见恒 `dispatched-unknown`，`absent` 不落该场景允许集；断电恢复（页缓存丢失）——头可能未达盘，读者可见 `absent` 亦落允许集，即 `{absent, dispatched-unknown}`；两场景逐切点允许集见本节附件 C，验收器必须按场景选表、不得混用。flush #2 耐久点 = 头 flush 成功（阶段 `slot-header-synced`）；解锁点 = flush #2 成功后释放槽锁与 store 锁。（仲裁协议）写者与读者同句柄（`CreateFileW(OPEN_EXISTING, GENERIC_READ|GENERIC_WRITE, FILE_SHARE_READ|FILE_SHARE_WRITE)`）；写者取 `LockFileEx` 排他锁（范围覆盖槽文件全域）、读者同句柄读；锁序固定 `store.mu → 槽文件锁`，禁止反向取锁、禁止多槽嵌套；取锁等待有界（超出按 uncertain 收敛）；解锁 = 同句柄精确范围解锁后关闭；映射视图不属保护范围（本设计不使用映射 I/O）。（失败重试）未提交中间态允许回收：锁内先截断至 16 再写新 payload（长载荷失败后重试短载荷不残留尾部）；已提交槽（payloadLen>0）绝不改写、绝不截断，按 `fs.ErrExist` 走既有碰撞收敛路径。（关系与引用纪律）C6 与 C1/C2/C3 的关系沿用 ADR-013 既有枚举与 B3b 结论账本（`docs/validation/t027-b3b-durability.md:44-48`、`:122-128`），本条款不改写其中任何结论；引用 C2 的候选级 `proven` 必须带完整括注「（仅限前提 P′；P′ 覆盖物理机目标部署环境未论证）」，不得截断为「C2 proven」。（前置条件）C6 从结构性候选升为可注入候选的前置条件：协议层完成仲裁原语替换——槽文件以 no-replace 一次性建立且永不删除、替换或追加，槽内头标志只允许 0→1 单向翻转并以槽级排他锁仲裁并发写者；该替换必须先修订本节并经独立评审后方可进入注入取证。（逐项取证）(a) 可复现注入或对照证据——在同一（平台 × 前提）装置上对槽预建点与各发布阶段注入，全部有效轮落在允许集内、证据包可由轮次记录与 journal 复算、无真孤儿；(b) 区分力门——同一装置、同一写入器与同一记录级载荷下，负对照（槽创建省略耐久原语或省略任一 flush）出现 ≥1 次丢失，正对照（完整 C6 序列）零丢失，门不成立即封顶 `unresolved`；(c) 机制证据——每轮记录机制令牌（槽创建原语、flush 调用位置与次数、头提交写），变异臂（编译期降级原语）下装置必须拒绝把「机制未执行的存活」兑现为证据。任一判据缺失即 `unresolved`，存在可归属反例即 `disproven`；三判据同时满足仅构成该（平台 × 前提）下 C6 的候选级结论，不自动改变平台发布耐久等级（三判据本体与解锁边界沿用既有句，原文不动）。（L/T 槽取证映射）L/T 槽取证按前款（逐项取证）逐项适用：注入点 = L/T 槽预建点与各发布阶段；区分力门载荷取该记录类实测口径、两类载荷不得混算；机制令牌逐轮记录槽创建原语、flush 调用位置与次数、头提交写，变异臂必须拒绝「机制未执行的存活」兑现为证据；任一判据缺失即 `unresolved`，L/T 槽取证完成前 L/T 恒 `unproven` 拒绝维持（launch 回执段与终局发布段既有句不变）。（launch-identity / terminal-closure 槽取证映射）`launch-identity` 槽与 `terminal-closure` 槽取证按前款（逐项取证）逐项适用：注入点 = 该槽预建点与各发布阶段；区分力门载荷取该记录类实测口径（各记录类载荷不得混算）；机制令牌逐轮记录槽创建原语、flush 调用位置与次数、头提交写，变异臂必须拒绝「机制未执行的存活」兑现为证据；证据按该记录类独立矩阵逐格逐单元判定，不得跨格或跨类合并；统计分辨率口径照 P139 结论（独立同分布假设下单格 0/5 丢失的 95% 单侧上界约 45.1%）；任一判据缺失即 `unresolved`，各自证据覆盖完成前 `launch-identity` / `terminal-closure` 恒 `unproven` 拒绝维持（launch 回执段与终局发布段既有句不变）。（平台等级分层）C6 取证完成前，Windows 平台发布耐久等级保持 `unproven`，first-dispatch、launch-intent 与终局发布继续按 `unproven` 拒绝；取证完成后按本节既有三判据判定并受解锁边界约束——「落地 C6」本身不改变任何等级。（非 Windows 零影响）Unix 路径与既有 proven 实例不受本条款任何影响；C6 仅描述 Windows 分支的可注入判定路径；未激活构建的构造器与发布路径的逻辑路径与执行行为与现状等价（新增守卫行不改变未激活构建的行为）。

生产 replay store 只能由 durable run root 与 runID 确定性推导，并在构造时完成路径安全与所有权 preflight；不再接受任意 caller 自选 root，接受任意绝对路径的构造只保留为包内非生产入口。replay root 固定为 `<runRoot>/agent-runner-replay`；run root 必须已存在且包含常规文件 `events/state-events.jsonl` 作为 durable run root 标记；跨重启定位只依据 `(runRoot, runID)`，禁止扫描或猜测。生产构造器首次打开时创建 replay root 并同步其父 run root，恢复时确认并同样同步其父 root；随后创建或确认 `requests/`、`completions/`，每建立或确认一个子目录即同步其父 root；任一 bootstrap 同步失败必须使构造器 fail-closed。每条已发布 R/C 在加载时其 `runId` 必须与构造绑定的 runID 一致，否则按 corruption fail-closed；尝试写入 runId 不符的 R/C 按 root conflict 拒绝。

replay root 必须与写者根（隔离 workspace）双向不相交；对保护根（source、store 等），保护根等于 replay root 或位于其内即拒绝，保护根包含 replay root 仅在包含链同样覆盖已验证 run root（含相等）时允许；包含或同一性无法判定时一律 fail-closed。路径比较以最深已存在前缀 realpath 归一化与文件同一性判定为准（Windows 上同一性判定覆盖大小写与 8.3 短名别名），尚不存在余段在 Windows 上按大小写不敏感、其它平台按字节比较。对写者根与保护根本身也执行组件级 symlink/reparse 拒绝；caller root 内部（链之外）的 interior link 不在本切片范围，由后续 workspace 物化（ProofRail 自建、不预存链接）与 post-scan 兜底。replay root 全路径（含 `requests/`、`completions/`）任一已存在组件为 symlink（Unix）或 reparse point（Windows，含 junction 与挂载点）即拒绝；组件检查失败必须 fail-closed。该组件级检查在构造时执行，并在每次读写入口（`State`、`RecordRequest`、`RecordCompletion`）加锁后复检：构造完成后目录被替换为链接时，读写必须 fail-closed 且不得落盘到根外。纯用户态组件检查与文件操作之间仍存在无法完全消除的 TOCTOU 残余窗口，属本切片显式记录的已知边界。

replay root 内 `ownership.json` 是 store-local 元数据：不进 wire、不参与任何 recordHash、不属于 R/C 已发布记录集，但自身以 no-replace 单调发布，且不以发布耐久 `proven` 为前置（Windows 同样创建）。字段包含 kind、schemaVersion、runId、runRootPath、runRootHash（域 `proofrail:agent-runner-replay-ownership:1\n`）与 createdAt。标记缺失且根内无已发布 R/C 时由构造器按 no-replace 发布新标记，碰撞后执行有界重读收敛，无法判定即 convergence failure；标记发布与 R/C 相同：若 link 成功后父目录同步失败，调用 fail-closed 并保留已可见标记（不回滚），后续重新打开时按所有权校验自愈；构造失败（含 bootstrap 或低层构造失败）不得遗留 ownership 元数据，因此低层构造在两份子目录引导之后、ownership 发布之前完成。标记缺失但已有 R/C、无法解码或结构非法按 corruption fail-closed；标记 runId 不符，或 runRootHash 与当前 run root 不一致且无法由文件同一性判定为同一目录（大小写/短名别名）时按 root conflict fail-closed，目录被移动或复制即属此类。上述组成语义不实现生产 AgentRunner，不引入真实 dispatch，不改变发布耐久 `unproven` 语义，也不改变 T027 `BLOCKED / NOT IMPLEMENTED` 与 AT-23 结论；新增拒绝与构造失败分别以 `ErrAgentRunnerReplayRootConflict`、`ErrAgentRunnerReplayRootUnsafePath`、既有 corruption 错误与既有 invalid-store 错误返回，全部可由 `errors.Is` 识别。

生产 dispatcher 必须 replay-aware 且先发布 R：admission 通过后，dispatch 先调用 replay store 的 `RecordRequest`，仅当返回 `first-dispatch` 可继续；`unknown-block` 与终局收据各自阻断且绝不启动。在发布 R 之后、允许 launch 之前，dispatch 必须执行窄重确认：以 dispatch 时刻的新授权账本快照与预算账本重检授权 active/未撤销/未过期与 reservation outstanding；任一不满足即 fail-closed（错误可由 `errors.Is` 识别为 launch-reconfirmation 失败并保留底层原因），R 保留审计、不得写 launch 回执、不得启动进程、不得自动重试；admission 通过永远不是 launch 许可。

launch 回执为二文件 store-local 协议（不进 wire、不参与 R/C 的 recordHash）：spawn 之前必须先以 no-replace 单调发布 `launches/intent.<requestId>.jsonl`（launch-intent，含 `launchId`、`requestId` 与 `requestHash`、run/task/step/attempt、`adapterId`、重确认时刻与授权/预算绑定摘要，以及请求 argv 摘要 `requestArgvDigest`/`requestArgvTokenCount`/`requestArgvBytes`（摘要口径见本节 CLI Agent 段；仅当请求显式携带 argv 时记录）；碰撞后有界重读收敛，无法判定即 convergence failure），且仅首个 launch 槽赢家可 spawn；某平台的发布耐久等级为 `unproven` 时（逐平台、逐前提判定，见本节「发布耐久等级与升级条件」），launch-intent 与 R 同规则——pre-write 拒绝、绝不 spawn、绝不返回 first-launch；等级升级只改变**该平台在该前提下的**本规则取值，不影响其它平台或其它前提。spawn 成功后必须以同样规则发布 `launches/identity.<launchId>.jsonl`（process-identity，绑定 intent 摘要、不透明进程身份与实际 spawn argv 摘要 `spawnArgvDigest`/`spawnArgvTokenCount`/`spawnArgvBytes`）。跨平台不变式：无 launch-intent ⇒ 该 requestId 从未 spawn；identity 缺失表示 launch 身份未证；两者都不允许任何盲目 relaunch。等级升级按记录类分别生效：某（平台 × 前提）的 `launch-intent` 发布耐久等级为 `proven` 仅解除该记录类的 pre-write 拒绝——launch-intent 可发布并允许 spawn；`launch-identity` 独立门控、在取得各自证据覆盖前恒拒，launch-intent proven 不解除 launch-identity 的拒绝、不宣称 launch 身份已证；dispatch 的 spawn 后 identity 发布失败路径维持既有回收纪律（停止并回收、不重发 intent、不盲目 relaunch），launch 身份未证缺口如实记录。

dispatch 的 replay 处置规则：仅 R（`unknown-block`）不得 launch；launch-intent 已存在时不得重发或 relaunch；intent+identity 证明已启动，不得 relaunch；R+C 为终局，永不 launch。唯一允许的同进程重试是启动端口按契约保证未 spawn 的失败返回（例如 Start 返回 error），但不得因此重发 launch-intent。接管仍留给后续 operator 切片；结算与终局发布由下段终局发布协议定义。

`launches/` 与 `requests/`、`completions/` 适用同一路径安全、所有权与同步纪律：生产构造器创建或确认它，运行期读写入口复检其组件级 symlink/reparse，标记缺失时非空即 corruption。本切片（A2）本身不结算、不发布 completion、不接 Engine、不运行真实候选（结算与终局发布见下段）；T027 仍为 `BLOCKED / NOT IMPLEMENTED`，AT-23 未通过。

终局发布与结算为 store-local 二文件协议（不进 wire、不参与 R/C 的 recordHash）：`AgentRunnerTerminalPublisher` 必须先以 no-replace 单调发布 `terminals/terminal-intent.<requestId>.jsonl`（terminal-intent，内嵌完整 completion 记录与结算计划：`settlementEntryId`、`settlementIdempotencyKey`、`reservationHash`、结算状态与金额、调用/token 与证据摘要；碰撞后有界重读收敛，无法判定即 convergence failure），随后向成本账本 `Settle` 该计划（账本按 `idempotencyKey` 去重：同键同载荷幂等、同 reservation 异键按结算冲突拒绝，重复回执不可重复结算），再经 replay store 发布 C，最后以同样规则发布 `terminals/terminal-closure.<requestId>.jsonl` 完成链。结算条目的证据必须包含被判定的 C recordHash 与 R recordHash，使“已入账结算必有可审计 C”由条目自身成立。某平台的发布耐久等级为 `unproven` 时（逐平台、逐前提判定，见本节「发布耐久等级与升级条件」），发布器必须在任何结算之前拒绝新的终局发布（不写意图、不结算、不发布 C、不写 closure），已有完整链只可无写重放；等级升级只改变**该平台在该前提下的**本规则取值，不影响其它平台或其它前提。无 terminal-intent 的 C 是孤儿（无法证明任何结算决策记录）必须 fail-closed，且不得回写意图“收养”； reservation 已被异键结算占用时不得发布 C；结算状态为 unknown 时 reservation 保持占用（继续计入 unknown 占用与共享上限、不得复用、不得 relaunch），不得据此伪造完成。崩溃恢复只依据 store-local 记录：intent 是结算计划与完成体的唯一可恢复来源，账本只作强制者（幂等与冲突判定）而非查询源；恢复是完成自己已赢得槽位的幂等补写，不等于接管，接管仍属后续 operator 切片；postflight 接受不在本协议范围内。等级升级按记录类分别生效：某（平台 × 前提）的 `terminal-intent` 发布耐久等级为 `proven` 仅解除该记录类的 pre-write 拒绝；`terminal-closure` 独立门控、在取得各自证据覆盖前恒拒。`AgentRunnerTerminalPublisher` 的 pre-settlement 拒绝、完整链无写重放与不完整链恢复三门，及「不得记录无法闭合的结算」不变式，按各记录类自身等级判定：新终局发布在结算前要求 `terminal-intent`、`terminal-closure` 与 R/C（C）记录类全部 `proven`，任一未证即按相应拒绝执行；不完整链恢复在结算前要求 `terminal-intent` 与 `terminal-closure` 均 `proven`，并仅在 C 尚未发布时还要求 R/C 记录类 `proven`（C 已存在且绑定匹配时，R/C 未证仍允许该次恢复结算一次并补写 closure，但不得跳过 `terminal-closure` 门）；完整链仅在终端两类与 R/C 均 `proven` 时才可调用（幂等）结算，任一未证即只作无写重放、不调用结算。terminal-intent proven 不解除 terminal-closure 的拒绝、不允许结算无法闭合的终局。

chain terminal 路由（A4）：`agent-runner-completion` 的任何状态只表示外部执行结束，不直接驱动任务结论。终端回执必须翻译为 chain 自有 terminal 事实并经核心 `SubmitAgentRunnerTerminal` 显式路由：completed 只允许 step `TERMINAL_PENDING→PASSED`，任务仍依次经过 gates（门禁挂钩步）、postflight、freeze、review 与 completed promotion 才可 PASSED，chain 仅在全部任务接受后 COMPLETED；failed 与 uncertain 落 task `FAILED`（uncertain 另保持 chain `PAUSED` 且禁止重试），cancelled 先归档停机证据再写终态，operator-action-required 在写入 task/step `WAITING_FOR_OPERATOR`（证据含完成记录哈希）的同时把 chain `RUNNING→PAUSED`（同证据）并进入既有 operator-interaction 机器，使“路由即暂停”成立：重启同样能开出交互并收敛。该等待态由 Open 侧加法式接受——等待中的 task/step 与暂停的 chain 可匹配 agent 终局路由写入的转移；控制台账本仍是交互排他性的唯一所有者（该路径上 Open 不校验交互记录哈希，与经典路径的差异是有意的边界）。uncertain 终局只把处于 `RUNNING` 的 chain 置为 `PAUSED`；chain 已因其他原因暂停时不改写暂停原因（转移表不允许 `PAUSED→PAUSED`），使用方须在 task `FAILED` 边界停止而非自动续跑。同一请求的重复终局必须幂等收敛，不同终局为冲突。resume 必须绑定 `priorSessionId` 与 `priorCompletionHash`，且 `priorCompletionHash` 必须存在于该 step 的事件证据历史中；无法证明连续性时拒绝路由并由调用方从持久 envelope 建立新 attempt，禁止猜测续接成功。本段不包含 postflight 接受判定，也不改变下游 acceptance 政策所有权。

postflight acceptance（A5）：completed 终局的翻译必须随附 chain 自有冻结事实 DTO——manifest、diff、log、usage、process-stop、pid-reports 六枚相互不同且与请求/完成摘要互异的记录摘要——否则在路由前整体拒绝；非 completed 终局不得携带冻结事实。全部 step 通过后、写 `REVIEW_PENDING` 之前，chain 运行自有 postflight：从该 step terminal-passed 路由事件证据的前六枚事实摘要重建冻结事实，独立证明受管进程停止、重新生成完整 manifest/diff，执行范围、秘密、文件类型/大小及可观测副作用检查，并逐项与冻结事实对账；其中 pid 报告腿必须是**重读重算对账**：postflight 端口重读 `stub.pid` 与 `stub-child.pid` 两份 pid 报告、按 A6 的口径重算第六枚事实摘要，与冻结值逐字节比对，不一致即 fail（拒绝）；postflight 通过判定必须携带全部六枚事实摘要，任一不完整即暂停或拒绝。只有 postflight 通过才写 `REVIEW_PENDING`，随后依次经过既有 freeze、review 与 completed promotion（门禁挂钩步已在步骤阶段判过），task 才 PASSED，chain 仅在全部任务接受后 COMPLETED；exit 0、completed receipt 或任何 adapter 记录都不直接产生 task PASSED。postflight 拒绝写 task `REPAIR_PENDING` 并暂停 chain，转移 `STEPS_RUNNING→REPAIR_PENDING` 仅由此使用；postflight uncertain 写 task `FAILED` 并把处于 `RUNNING` 的 chain 置 `PAUSED` 且禁止重试；postflight 端口失败写 task `FAILED`，事实缺失或证据不完整同样 fail-closed；同一 task 的 completed 终局若来自多个 step，则整体拒绝而不得猜测事实归属。无变更执行是合法结局（重捕的 workspace manifest 与父快照一致），因此 chain 不以“某枚事实摘要等于父快照摘要”为拒绝理由：该判别需要独立重捕工作区，只属于 postflight 端口，chain 只执法可证明的部分（六枚事实互异、与请求/完成摘要互异、可从路由证据按位置重建：`evidence[2..7]` 六枚连续无空洞，`postflightFactsCount` 为 6）。路由证据布局由 A5 拥有：A5 之前的 completed 路由记录不含事实前缀，重放时按 conflict 整体拒绝且零写入，此类运行不得就地续跑，只能按新 attempt 重新执行。重入已处于 `REVIEW_PENDING` 的任务时，若该任务存在 completed 路由终局，则必须能从该 `REVIEW_PENDING` 转移证据证明它由 postflight 通过产生（该证据含全部六枚事实摘要）；无法证明时零写入拒绝（review 状态未经 postflight 认证），不得继续走向 acceptance。postflight 幂等：`REVIEW_PENDING` 写入后不再重跑，部分写入在重入时按已录证据收敛；adapter 只上报冻结事实，不得把事实解释为通过、不得写 policy 或 acceptance，也不得用 exit code、进程状态或结算状态代替 postflight 判定。本段不改变下游 acceptance 政策所有权，也不改变 A2/A3/A4 已定语义。

离线 pinned CLI 运行（A6）：本段只定义**离线运行与证据口径**，不新增 task/step 状态、不新增 wire 记录、不改变 chain 语义；它定义的六枚事实口径就是 A5 冻结核对的直接对账对象。一次离线运行的全部证据工件位于 `<runRoot>/agent-runner-replay/runs/<requestId>/`：`manifest.pre.json`、`manifest.post.json`、`diff.json`、`logs/stdout.log`、`logs/stderr.log`、`events.jsonl`、`usage.json`、自身 pid 报告 `stub.pid` 与子进程 pid 报告 `stub-child.pid`（文件名是当前 pinned stub 的约定，不是 wire 契约；接入真实 CLI 候选时必须重新评估文件名，恒定写与空文件语义不变）；pid 报告写入口径（恒定写）：在执行到写入点时，无子进程写**空文件（0 字节）**，有子进程写子 pid 列表（一行一个十进制 pid 的纯文本）；若在写入前遭遇外部中断或写入失败，报告可缺失且必须按证据缺口 fail-closed（`uncertain`）处理。消费方三态语义：文件不存在即证据缺口，按 fail-closed 处置（`uncertain`），不得读作「无子进程」；文件存在且为空（0 字节）即确实无子进程；文件存在且非空即按内容解析子 pid 列表。**不得以「文件不存在」与「文件为空」互推**——前者是缺陷，后者是事实；六枚冻结事实摘要分别为 `ManifestHash`=post manifest 摘要、`DiffHash`=diff 工件摘要、`LogHash`=stdout 与 stderr **原始字节**拼接摘要（不得先解码，非 UTF-8 不构成失败）、`UsageHash`=usage 工件摘要、`ProcessStopEvidenceHash`=guard 停机证据摘要、`ProcessPidReportsHash`=两份 pid 报告摘要（`ProcessPidReportsHash = evidence.Digest("proofrail:agent-runner-pid-reports:1\n", "stub.pid " + Digest(父报告字节) + "\nstub-child.pid " + Digest(子报告字节) + "\n")`，即每文件一行、行内「文件名 + 空格 + 该文件字节级摘要」，与 `evidenceRootHash` 同构；内层 `Digest(<文件字节>)` 沿用 `evidenceRootHash` 的每行口径 `evidence.Digest("", <文件原始字节>)`，不得先解码；空报告（0 字节）的摘要合法（= 空串摘要），不与「不存在」混淆）。完整性与缺口口径：日志双流必须各以完整性结束标记收尾才可置 `LogsComplete=true`，有界截断必须置 `truncated` 且 `LogsComplete=false`；events 与 usage 以严格 JSON(L) 解码作为完整性证明，events 工件缺失按空事件日志处理（可为完整），撕裂、截断或任一行不可严格解码即为不完整（events 读取保持有界：超出上界的前缀即视为不完整，上界之外的事件请求不可见，按 uncertain 处置，不得据此声称 completed）；usage 缺失或不可解析时 `UsageComplete=false`；pre/post manifest 与 diff 三者任一不可得即为 manifest 缺口（pre manifest 必须在 spawn 之前捕获，不得以运行后的工作区冒充）。**任一缺口都不得以 completed 终局表达，也不得以 DTO 空字段表达**：非零退出为 failed（**仅限自然退出**），外部 stop/cancel 为 cancelled（含调用方 context deadline 到期，且先归档停机证据——非 completed 收据必须直接引用停机证据摘要），超时、日志或 usage 缺口、events 缺口、manifest 缺口、进程树未验证消失、以及任何未被归类的停机原因均为 uncertain，且不得携带冻结事实；收据的 `exitCode` 只在进程自然退出时记录，被本运行侧停机路径停下的运行必须留空，不得以 `-1` 或 `0` 冒充（operator 等**外部停机**在运行侧不可与崩溃区分——Windows 的 `TerminateProcess` 对运行侧就是一个非零自然退出——因此按 failed 处理并保留退出码，但同样不得 completed）；且**非零自然退出优先于缺口归类**：非零自然退出一律为 failed（进程树状态是收据上的独立字段，仍未验证消失时不得把 failed 降级为 uncertain），缺口只阻断 completed、不得把 failed 降级。进程、取消与超时：运行侧拥有有界的看门狗与停机验证——停机验证必须在由 grace 派生的**有界** context 内完成，不得使用无界后台 context、也不得继承调用方 deadline；（**平台口径**：停机的“已消失”以**进程不再可运行**为判据——Linux 侧已退出但父进程尚未 `wait` 回收的僵尸（state `Z`/`X`/`x`）**不计为存活**，它不可能再执行或写入任何东西，等待其被回收只会把已完成的停机误判为不确定；进程组只要不含非终态成员即视为已消失。Windows 侧“句柄 + 退出码”是该判据的等价实现。）运行宽限取自请求 grace 并回落到配置值；看门狗判负后必须等运行侧完成自身终局对账才可读取进程结果，未完成对账即按 uncertain 处置；超时与取消同时到达必须收敛到同一获胜方（取消获胜：超时分支必须给出由本运行侧派生的**有界**落定窗口，窗口内到达的取消一律获胜；不得让调度顺序决定裁定）且只产生一份停机证据（重复停机为幂等 `already-stopped`）；接管与停机只能经已持久身份（A2 回执与 `<runDir>/managed-process.identity.json` 镜像）走既有 `StopProcessIdentity`，不得新增等价机制：停机**机制只有一条**（guard 的身份停机），入口只有两个——持有活句柄的运行侧用**句柄自身身份**停机（其证据即该次停机的权威证据），不持有句柄的接管/operator 侧用**持久身份**停机；两个入口都必须在身份上先证明所有权（外来或陈旧的 launchId 一律拒绝），不得存在第三条停机通道；该镜像按 run root 唯一，因此同一 run root 同时只允许一个在跑的 launch：启动槽（`<runDir>/managed-process.launch.slot`）必须以**独占创建**原子取得，重复或并发 Start 在被拒时不得创建日志工件、不得覆盖身份镜像；槽位在新鲜度窗口内一律拒绝接管，超出窗口仅在身份镜像证明前任已消失（或从未发布）时才可回收，镜像不可读时不得接管（fail-closed）；槽位取得必须紧随 spawn 之前（预检预算不得计入被占窗口），槽位内容必须记录取得它的 launchID（释放时仅当仍属于该 launch 才可删除），且外部（operator）停机不清槽位——槽位可能比外部停机多存活最多一个新鲜度窗口，该窗口内新启动一律拒绝；新鲜度以槽位 mtime 的墙钟度量，系统挂起或时钟回拨可使其失真，此时仍以身份镜像为准（已发布则拒绝，未发布则可能被回收），因此挂起/时钟跳变下不得把槽位当作唯一防线。自然退出只有在进程树被验证消失后才可记 stopped：Windows 的 job-close 是异步的，adapter 必须在上界内对 stub 自报的子进程集合逐一复验（自然退出与被外部停机的运行都必须复验），报告缺失即证据缺口，按 fail-closed 处置（见本段的 pid 报告三态语义），不得读作"未 spawn 子进程"；无法观察的 pid 按已消失处理——平台遏制（Windows job-close / Unix process group）始终是主保证；超出上界按 uncertain 处置而不静默延长。pinned CLI 版本以代码常量固定，并在 spawn 前用 `--print-version` 预检，不匹配则**不得 spawn**；运行时 `executableHash` 仅作为证据记录，不得作为准入判定依据。所有权边界：guard 提供包含与停机**机制**，adapter 负责 spawn、证据与超时收尾，chain 决定何时停与如何路由；adapter 仍不得写 policy、acceptance 或 chain 状态。本片全程离线：不得连接真实候选、不得访问网络，本段结论不得引为候选兼容性证明。
**多任务串行装配（P50）**：runRoot 级身份镜像与启动槽是「**同一时刻至多一个在跑 launch**」的排他点，不构成 run 生命周期内的一次性唯一。同一 `runId` 的一个 chain 可含多个 task（每 task 一个 isolated-workspace code step）；console 装配层为每个 `(taskId, stepId, attempt)` 绑定各自已持久化的 `agent-runner-request`（各 `requestId` 互异，R/C/终局/工件按 requestId 隔离），并由 chain engine **串行**调度：前一 task 的 launch 必须已证明停机（槽位释放、镜像所指进程死亡或镜像已由新 launch 原子轮换）后，后一 task 才允许发布 R 与 launch-intent；镜像轮换=以新 launch 身份原子覆盖旧镜像，与既有「镜像命名死亡进程时为陈旧、可被替换」语义一致。同一 runRoot 内禁止并发在跑的 launch；并发 Start 败者依旧不得创建日志工件、不得覆盖身份镜像。事件日志仍是该 runRoot 唯一 `events/state-events.jsonl` 全序源；各 task 六枚冻结事实按各自终局路由事件的位置化证据（A5 `evidence[2..7]`）归属，不得跨 task 对账。

需要人工输入时，CLI Agent adapter 只能上报结构化 `operator-action-required`；ProofRail 在原子边界停止或暂停受管代理，持久化请求并令 task/step 进入 `WAITING_FOR_OPERATOR`。通知、答复和控制权归还由 ProofRail 自有 CLI/TUI 承担。用户输入必须经 ProofRail 校验并持久化为适用的 operator interaction、review、authorization 或 handoff 记录；终端/聊天自由文本不能直接改变状态或授权。恢复同一 Agent 会话前须重新验证 attempt、workspace、session、上下文摘要、租约和授权。T025 已冻结一般澄清问答的 `operator-interaction` Schema、正反样例、RFC 8785 摘要、追加式 JSONL 重放和 Engine open/resume 控制 API；控制 API 只在 request/response、当前绑定与等待态一致时返回恢复命令，事件部分写入时保持 chain 暂停并按证据哈希幂等收敛；由 agent 终局路由产生的 `WAITING_FOR_OPERATOR` 转移（证据含完成记录哈希）同样进入该等待态匹配。真实 Agent session 续跑由 T027 接入。

SessionBridge v0.1.1 的 `silent`/`visible`/`auto` 均不是正式 AgentRunner：`silent` 可用于无工具的分类、摘要、计划、结构化分析或 managed-change-set 建议；`visible` 可用于观察、诊断、通知、人工接管及下述受监督黑箱候选流程；`auto` 不进入正式流程，因为其实际路径和能力不确定。任何 SessionBridge 使用仍须内置 v1 文件 IPC 客户端、`legacy=false`、requestId 回执绑定和自身持久幂等；连续辅助会话可使用稳定 `conversationId`，但 history 只作上下文。不得把 visible 投递成功解释为 Agent 完成，也不得在 CLI Agent 失败后自动切换模式继续写入。

`supervised-black-box` 是正式支持但保证降级的候选生产/导入模式，不是 AgentRunner 的执行替代。ProofRail 先物化可丢弃 isolated-workspace、冻结授权 target 和验证计划，再由操作员在 `visible` AI 界面中监督外部代理；该代理及其工具循环均视为不可观测、不可信的外部变更执行者。操作员显式结束并归还工作区后，ProofRail 必须证明已知受管进程停止，重新生成完整 manifest/diff，执行范围、秘密、文件类型/大小及可观测副作用检查，随后独立运行冻结的 build/test/verify gates 和 review/promotion。任何一步不完整即暂停或拒绝；不得从聊天文本、visible 回执或用户口头确认推断执行完成、工具轨迹或安全。

进入该模式前，CLI/TUI 必须展示并持久化显式风险确认：ProofRail 无法证明代理使用了哪些工具/命令、读取了哪些未被 OS 隔离的资源、是否发起网络请求、实际 token/费用/重试、全部后台进程、会话连续性，以及 commit/push/发布等外部副作用。产品只对其自身完成的隔离、归还后产物扫描、独立门禁、证据和接受事务作保证；用户负责选择可信宿主、监督过程、限制凭据/网络和确认未知外部副作用。该责任说明不能豁免源/store 隔离、秘密扫描、独立门禁或评审，也不能把未知项显示为安全。未取得绑定 task/attempt/workspace/风险版本的用户确认时禁止启动；不允许自动 fallback 到此模式。

CLI Agent 退出 0 或报告完成不等于任务通过，只能触发 ProofRail 的独立停机、扫描、门禁、评审和发布流程。

| 外部结果/能力 | ProofRail 行为 |
|---|---|
| CLI Agent completed/exit 0 | 仅记录外部结束；停机、manifest/diff、范围、秘密和独立 gates/review 全部通过后才可推进 |
| CLI Agent timeout/失联/恢复失败/无法停机 | 记录 uncertain 并暂停核对；不得更换 session 或重复启动来猜测结果 |
| CLI Agent 请求额外工具、网络、target 或确认 | 结构化进入授权/操作员流程；未获有效记录不得执行 |
| SessionBridge silent status=ok | 按声明的辅助输出 Schema 检查；可形成分析或 managed-change-set 建议，绝不直接 PASSED |
| SessionBridge visible 已投递 | 仅是 UI 投递/人工观察事实；黑箱模式还须显式归还工作区并从磁盘重建候选，仍不证明模型、工具或任务完成 |
| SessionBridge auto | 正式流程拒绝；不得以自动回退改变执行能力或证据语义 |
| supervised 风险确认 confirmed | 仅解锁工作窗口；不产生任何通过或失败结论，也不产生任何 task/step PASS |
| supervised report | reduced/unknown 事实记录；`assuranceLevel` 恒为 `reduced`，未知维度一律只显示 `unknown` |

SessionBridge 成功缓存和 CLI Agent 私有会话状态都不是持久 exactly-once。ProofRail 自己持久化投递、进程、结果及应用幂等记录；上下文历史、agent transcript 和 UI 内容均不可替代 run manifest、event、receipt、workspace manifest 与 gate evidence。Secret 扫描/脱敏由 ProofRail 保证，不假定外部 Agent 或 SessionBridge 已实现。

文件队列与 IPC 共享 ProofRail request/claim/result 信封，CLI 是消费者形态，不是第三套业务语义。文件队列
每文件恰好一条 canonical JSONL 记录，通过 request 原子移入 inflight 获取 claim；不可变 generation 文件与
`(claimId,generation)` fencing 约束续租、接管和 result。禁止多进程追加或覆盖正式文件。SessionBridge
传输 ID 只在 dispatch receipt 映射，不复用其单槽文件作为持久事实。takeover receipt 绑定旧/新 fencing、
停机证明与授权证据；只有 granted receipt 可被新 claim 引用。平台原子/崩溃边界仍须 T004 实测。
无 IDE、无 AI 测试用确定性 fixture consumer，不调用收费模型。

`signature-receipt.schema.json` 以 detached Ed25519 receipt 为跨主机 adapter 记录、bootstrap 产物和发布
校验和清单提供身份绑定。签名覆盖带 purpose/subjectKind/subjectHash/signer/keyId/公钥指纹/信任策略的
canonical statement，receiptHash 再覆盖 statement 与签名字节；cross-host/bootstrap/release 与其对象
类型和主体严格配对，64 字节签名只接受无 padding base64url。Schema 不证明密钥可信、当时未撤销或验签
成功；这些由独立 crypto validator、信任策略与验证证据判定。该能力在 S1 为可选增强，不是 T017/S1 exit 的强制发布门禁。

`lifecycle-record.schema.json` 的 release 记录始终强制 binary、SBOM、许可证和校验和清单摘要；`signatureReceiptHash` 可为 null。无签名时 `revocationFreshness` 必须为 `unknown` 且不得携带撤销核验证据；存在签名 receipt 时仍按上述严格契约验证。SHA256SUMS 只证明内容完整性，不证明发布者身份。

**§7 附件 C：C6 允许集表**（按单槽自身写管道计，R 槽、C 槽与 L/T、`launch-identity`、`terminal-closure` 槽各自适用；盘点 = kill/crash 后恢复路径读取结果；未进入本槽发布流程的槽恒 absent，不属于任何 cut）。本表对五类槽逐切点适用（允许集不变）；R/C 槽轮、L 槽轮、T 槽轮、`launch-identity` 槽轮、`terminal-closure` 槽轮各自独立复算，禁止跨记录类混算。本表适用对象 = R/C 槽、`launch-intent` 槽（L 槽）、`terminal-intent` 槽（T 槽）、`launch-identity` 槽与 `terminal-closure` 槽的发布门（五名闭集全体）；`launch-identity` 与 `terminal-closure` 的发布门维持独立门控、不受其它记录类槽证据联动，各自证据覆盖满足三要件前恒拒。表内 `dispatched-unknown` 在 L/T、`launch-identity`、`terminal-closure` 槽轮次中表示该单槽头已提交（payloadLen>0，单槽已发布态），`absent` 表示该单槽未提交或空槽；二者均为单槽自身管道态，不与 replay-store 级 R-only（`unknown-block`）态混同。

| 切点 | 进程 kill（页缓存仍在）允许集 | 断电恢复（页缓存丢失）允许集 |
|---|---|---|
| `slot-created`（16B 空槽已建） | {absent} | {absent}（目录项差分丢失仍读作 absent） |
| `slot-written`（payload 已写、头未提交） | {absent}（payloadLen=0 ⇒ 中间态冻结为 absent，不判 corruption） | {absent}（同上，落盘残留亦按长度分类判 absent） |
| `slot-data-synced`（flush #1 完成、头未提交） | {absent} | {absent} |
| `slot-header-written`（头已写、flush #2 未执行） | {dispatched-unknown}（头写经页缓存即时可见；absent 不落允许集） | {absent, dispatched-unknown}（头可能未达盘 ⇒ absent；已达盘 ⇒ dispatched-unknown） |
| `slot-header-synced`（flush #2 完成） | {dispatched-unknown} | {dispatched-unknown} |

注：corruption 不在允许集；验收器见到 corruption 一律判 fail-closed。

规则：同一（切点 × 场景）只允许一个允许集；验收器先定场景（进程 kill 注入 vs 断电模拟）再选表，不得在同轮判定中混用「头写后恒 dispatched-unknown」与「absent 亦允许」。本表与「C6 判定路径」的三时点句一致，不改变三判据本体。
### 7.1 supervised-black-box 显式模式

（a）**绑定风险确认与启动阻断**：进入本模式前必须先持久化一条绑定记录（`supervised-risk-confirmation`），逐字段绑定 run/task/step/attempt、隔离 workspace 摘要、风险提示版本与提示哈希，并如实记录 `visible` 投递事实（通道、投递时刻、投递状态、传输 requestId 与错误证据）以及请求/响应的交互证据；该记录的 `selection` 恒为 `confirm`，风险提示版本或哈希与当前版本常量不一致即为版本漂移，必须在任何工作窗口开启之前阻断。**有效确认之前不存在任何工作窗口**：无绑定确认记录、绑定漂移或投递非已接受时一律停在等待态，不得开启写入。

（b）**显式归还即 handoff complete 回执**：操作员显式结束监督并归还工作区，经 §6 冻结的 handoff 路径表达——停止受管写者、flush journal、捕获前后 manifest/diff、执行越界/秘密/未知进程扫描、运行规定 gates，全部通过才产生 `outcome=complete` 的 handoff 回执。本模式不引入第二枚归还记录；exit code、聊天文本与 `visible` 投递事实都不是归还。

（c）**supervised 五事实与 postflight 分支**：归还回执的 step 事件证据按位置化布局承载五枚互异的冻结事实摘要——handoff 回执、归还后扫描证据、受管进程停止证明、独立门禁证据、reduced/unknown 报告；chain 只从该布局按位置重建事实，任一事实缺失即 fail-closed。`REVIEW_PENDING` 的唯一入口是 supervised postflight 分支：端口重推导五事实并逐字段对账，任一项不可证明即暂停或拒绝；投递、确认与回执本身都不产生 `REVIEW_PENDING`。

（d）**reduced/unknown 报告**：完成后写一枚 `supervised-report` 记录，`assuranceLevel` 恒为常量 `reduced`，`unknownDimensions` 非空且必须含 `cost`，逐项列出外部代理的工具使用、资源读取、网络、费用、后台进程、会话连续性与外部副作用等不可观测维度。**禁止把未知项显示为安全**：报告与渲染对每个未知维度只显示 `unknown`，不得显示 `safe`、`verified` 或任何数字承诺。

四条禁止项的契约后果：ProofRail 不得因 AgentRunner 不可用而自动落入本模式；`visible` 投递回执不得冒充完成；风险确认不得豁免授权、handoff 与门禁；费用、进程与外部副作用等未知项不得被显示为安全。
### 7.2 Sandbox 检查层接口

Sandbox 检查层（`guard.Sandbox`）是**检查层而非执行层**：只回答「当前环境是否满足
enforcement 要求」这一个问题，本身不执行 enforcement。S1 阶段仅落实 fail-closed
拒绝派发；检查通过时不改变任何既有行为。以下八条为该层的接口契约。

（a）**检查层定位**：方法集为 `Check(ctx, CheckSpec) (Verdict, error)`，只做环境判定；
**不提供 Create/Exec/Destroy/Terminate 等进程生命周期方法**，与 `ProcessSpec` /
`ProcessIdentity` / `ManagedProcess` 无类型重叠（三者零改动、零新字段）。

（b）**裁决三态**：`Allowed` / `Denied(reason)` / `Unknown(reason)`；
**`Denied` 与 `Unknown` 均为 fail-closed 拒绝派发**，仅 `Allowed` 放行；
`reason` 随拒绝错误进入审计与诊断信息。

（c）**错误分类**：`ErrSandboxUnavailable` 表示检查能力不可用（如平台无实现），
调用方必须 fail-closed；`ErrSandboxRejected` 表示非 `Allowed` 的 fail-closed 拒绝。
两者都不得被解释为放行。

（d）**检查点位置（方案 i）**：Sandbox 检查位于 **probe permit 认领之前**、
Step 2 run-root marker 之前——环境/配置类拒绝不得消耗不可退还的一次性探针配额。
拒绝时不得创建 run-root marker、不得 spawn，也不得进入 permit 之后的任何启动步骤。

（e）**触发面（S1）**：唯一触发源为环境变量 `PRFRAIL_SANDBOX_CHECK`，
取值 `enforce` / `off`（缺省与空值 = `off`）；非法取值 ⇒ CLI usage error 且零副作用
（先于任何文件读取）。**S1 默认 `off` ⇒ 默认控制流与引入前逐句等价
（零行为变化）**。置 `enforce` 时，两条派发路径均执行检查：AgentRunner 装配路径与
supervised 首次起跑（`freshStart`）分支；supervised 再入路径（非 `freshStart`）
不检查、不消费配额。

（f）**平台实现**：非 Windows 平台（`//go:build !windows`）恒返回 `Unknown` +
`ErrSandboxUnavailable`；Windows 形态 α 在 S1 阶段亦恒返回 `Unknown`，如实陈述
「未执行检查、无法判定」，**不得**以 `Denied` 谎报确定性。两平台的拒绝语义一致。

（g）**边界（不做）**：本子段不改变 chain 判定本体（`internal/chain/**`），不改变
adapters 的 spawn 语义（`internal/adapters/**`），不落真实 enforcement 边界（留 S2）；
B 段接入 enforcement 时填充 `Allowed` 判定逻辑。

（h）**B 段未解锁声明**：本接口落地**不解锁 S-G1 / S-G8**，S1 Exit 门判定不变。

## 8. 错误与验收边界

持久错误区分 schema/static/policy/capability/transport/execution/integrity/storage/review/operator/internal 类原因。
`error.schema.json` 冻结 37 个首版 code，并逐组绑定 category、retryMode 与 suggestedAction；未知 code 按版本
fail-close。`error-set.schema.json` 绑定非空错误索引和 primaryErrorId；主错误按最早 occurredAt，再按固定
category 次序、code、errorId 决定，后续 cleanup 失败不能覆盖原始失败。CLI 按主错误 category 使用 10–20，
用法错误为 2；不得透传 SessionBridge 或 hook/OS 退出码。引用一致性与排序由 checker 判定，错误不得含秘密。

`ticket-ledger.schema.json` 按 `(runId,fingerprint)` 记录唯一 append-only 账本。指纹只覆盖 error code、稳定
subject 和 failurePoint，不含 message、时间、attempt 或证据摘要；failure 跨 attempt 单调计数且 errorHash
不得重复。低于 reviewThreshold 为 pending-review；达到后须有效 override 才进入有限 override-window；达到
hardBlockThreshold 后在该 run 内不可回退。override 不得提高 hard block，resolved 也不重置预算。Schema
判三类 entry 形状；sequence、阈值关系、计数、授权窗口和唯一账本由 checker 判定。

`repair-transaction.schema.json` 将 Prepare/Inspect/Validate/Promote 固化为带前序摘要的 1–4 项阶段链。
只有前一阶段成功才能追加下一阶段；failed/uncertain 立即终止，completed 要求四阶段全部成功。Prepare
绑定父快照、隔离候选、目标、停机和租约；Inspect 绑定 diff/范围/所有权；Validate 绑定冻结计划和 hook
结果；Promote 再验停机、租约、账本与 Validate 摘要，只把候选装入下一 attempt 工作区。它不产生 accepted
snapshot、不进入 PASSED，也不替代独立 review 与 snapshot promotion。

契约验收不是“JSON 能解析”：须验证结构、语义、运行行为、崩溃点、兼容及安全。对应测试目录、用例与阶段见 [TEST_STRATEGY.md](TEST_STRATEGY.md) 和 [DEV_PLAN.md](DEV_PLAN.md)。T003 已运行独立结构/静态语义 validator；运行行为、崩溃点和平台能力仍由 T004/S1 gate 验证。

## 9. 产品与生命周期契约（RFC §19）

下列语义及 wire 字段已由 T002 冻结，并由 T003 补充正反样例与独立验证；未知类型拒绝写入。

| PC | 输入/权威 | 输出/不变式 | 验收 |
|---|---|---|---|
| PC-01 | 用户配置+静态能力声明 | 计划摘要、权限/预算/unknown；不执行 hook/模型/网络/凭据调用；版本探测须另授权 | AT-16 |
| PC-02 | 已接受 snapshot+review+完整引用 | 导出清单绑定父/目标/内容哈希/排除项；仅新目录，临时写后核验完成；失败不输出完成回执 | AT-17 |
| PC-03 | 可信主体签发的范围/manifest/预算/期限 | 新副作用和接受前校验；撤销阻断并请求受控停止，已有副作用不被“抹除”；waiver 不改硬安全门禁 | AT-18 |
| PC-04 | 可信策略定义 effect 类别+runner 可实施能力 | 只读/本地可丢弃/外部写分离；S1 外部写拒绝，未知副作用暂停对账；诊断不变更锁/日志 | AT-19 |
| PC-05 | 所有者预算、价格/计量来源、调用身份 | 调用前持久 reserve，结算去重，unknown 保留占用；共享上限跨 run 生效；不得用重启释放未结算预留 | AT-20 |
| PC-06 | 已核验引用闭包、支持矩阵、保留授权 | 备份包含对象+事件+引用但不含秘密；新 store 恢复；不改旧格式；卸载默认不删证据/共享工具 | AT-21 |

成本契约包含币种、价格版本、estimated/observed/unknown 和结算依据；订阅按调用/token cap 授权时必须标明“不保证货币账单”。预留与实际费用的差异留痕，重复回执不可重复结算；超供应商可控范围的硬币种保证不得宣称成立。

导出/备份 reader 必须验证对象闭包、路径/类型安全、版本、哈希和授权；导出完成不提升原 task/chain 状态，更不代表产品发布。对于活动 run，一致性未知时拒绝备份，不返回可恢复的假成功。处置记录不含被删除秘密值；删除审批和审计保留冲突进入人工决定。

对应结构分别为 `plan-preview.schema.json`、`export-record.schema.json`、`authorization-record.schema.json`、
`effect-record.schema.json`、`cost-ledger.schema.json` 与 `lifecycle-record.schema.json`。跨记录结论写入
`verification-report.schema.json`；固定检查顺序覆盖事件链、引用闭包、身份/attempt/snapshot、证据/review/
promotion、配置/注册表、change-set/repair/ticket、queue fencing、签名信任和生命周期授权。failed 或
incomplete 均 fail closed；报告自身不改变状态或授权。
