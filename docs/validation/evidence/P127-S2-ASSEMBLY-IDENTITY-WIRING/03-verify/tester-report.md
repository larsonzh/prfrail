# P127 `S2-ASSEMBLY-IDENTITY-WIRING` ③ 契约事实核对报告

**TEST: PASS WITH FINDINGS**

说明：本次核对全程只读，未修改任何仓库文件。所有结论都以工作区磁盘上的 diff、实际运行命令的输出和契约原文为依据。

---

## 一、核查发现（Findings）

### F-1（Low）A5「REFUSED 从不作为准入证据」在 console 封存层缺少可证伪测试

- 契约 `docs/CONTRACTS.md`（A5）写道：「观测因发现 mutation right 判 REFUSED 时不得作为准入证据（仍仅供拒绝证据携带）」。
- 实现部分正确：`internal/adapters/agent_runner_policy_write_guard_windows.go:668-707` 在 `managedAgentPolicyDomainWriteProofBodyForDomain` 中保留 `proofResult{digest, err}`；`internal/console/agent_runner_policy.go:552-566` 在 `err != nil` 时直接返回封存失败。但从测试层面看，`p127_s2_identity_wiring_test.go` 只覆盖了「封存成功 ⇒ 摘要合法」；adapter 层 `agent_runner_policy_write_guard_identity_domain_windows_test.go` 覆盖了「REFUSED ⇒ 返回非空摘要 + `ErrManagedAgentPolicyWriteProof`」，而 **console 层没有测试：当身份域 REFUSED 时，`persistAgentRunnerFrozenPolicyProven` 会失败并且不写入锚**。建议补一条用例：把已封存目录放开写权限，断言封存返回 `ErrInvalidConfig`，且锚文件不存在或未写入。原因是：当 mutation right 可用时，`:2` 检查路径也会同步拒绝，与原来相同，所以此缺口不影响语义，只影响用例能否证伪。

### F-2（Low）三条新增分支缺少定向用例

1. **受管复用/收敛分支**：`agent_runner_policy.go:460-497` 新增的两处 `onDisk.IdentityWriteProof` 存在性判断，以及 `expected.IdentityWriteProof = identityProof`，在受管身份（非 current）下没有任何测试走到。现有 `p85_*` 测试全部使用 zero spec（current 分支，`identityProof == ""`），而 `p127_s2_identity_wiring_test.go` 只做「创建 + 重新加载」。此分支属于 fail-closed 保守代码，但测试未覆盖。
2. **run 级租约路径不可达**：`runtime_agent.go:302-316` 的 `guard.DeriveManagedIdentityToken` 位于 C1 门禁之后，而门禁的前置二在 `agent_runner_identity_selection.go:37-39` 中是一个硬编码 `return false`，加上前置三恒为 false，因此生产装配永远到不了该派生分支（与方案书 §3.4「本机生产路径因门禁更早拒绝」一致）。租约本身的语义（派生、借用、不关闭、current+非零句柄拒绝）由 `internal/guard/p127_managed_token_lease_windows_test.go` 和 `p127_identity_token_lease_windows_test.go` 直接测试。
3. **关闭动作断言**：`CloseManagedIdentityToken` 在 guard 测试中仅被调用，没有断言调用后句柄失效；`agentRunnerReverifyIdentityAwareManagedWriteProof`（`policy.go:1123`）与 run 级租约（`runtime_agent.go:316`）的关闭都只靠 `defer` 结构保证，没有可证伪的「关闭时机」测试。

### F-3（Info）C1 门禁本身不校验 `IdentityKind` 闭集

- 契约 C1 写道：「可选择值必须属于身份观测域的 IdentityKind 闭集」。
- `agentRunner_identity_selection.go:79-102` 只判断 current 与非 current，并评估三条前置，不校验 `spec.Kind` 是否在 `{current, dedicated, restricted, appcontainer}` 内。
- 不加这项校验也仍满足契约：任何非法 kind 在生产路径都会因前置二恒为 false 而被拒绝，进入 guard 后也会被 `deriveManagedIdentityToken` 的 `default` 分支拒绝（`internal/guard/process_windows.go:327-328`，错误为 `unknown managed identity kind`）；只有测试注入全前置为真时，门禁才会放行。建议 ⑤⑥⑦ 记录这一点：闭集义务由 guard 派生层承担，而不在门禁层。

### F-4（Info）新增包级 var 测试接缝

- `internal/console/agent_runner_identity_observation.go:26-30` 新增 `agentRunnerObserveIdentityAwareWriteProof`（测试接缝；生产值恒为平台半面）。方案书 §3.3 明确将其作为设计内容，予以保留供 ⑤⑥⑦ 复核接缝面扩张。

### F-5（Info）摘要体实现与裁定 a-iii 对齐

- `internal/adapters/agent_runner_policy_write_guard_windows.go:90-104` 实现 `:1` 域摘要，形式为 `domain + kind + "\n" + strings.Join(slotLines)`；`:2` 路径传入空前缀，调用点（`managedAgentPolicyDomainWriteProofBody`、`...ForSubject`）逐字节保持一致。固定测试 `TestManagedIdentityWriteProofDigestPinsDomainsAndKindPrefix` 实测验证通过，`:2` 摘要与 `evidence.Digest(domain, joined)` 完全一致。

---

## 二、覆盖矩阵逐项核对（A1–A5 / B1–B2 / C1）

| 项 | 契约句（摘录） | 代码落点 | 测试 | 结论 |
|---|---|---|---|---|
| A1 | 「装配期封存若在锚中携带身份观测摘要，则该摘要必须以本域重建并逐字节对证」 | 由 A2 实现；`:1` 摘要由 `observeIdentityDomain` 经 `VerifyManagedIdentityWriteGuardHandles` 产生 | 同 A2 | ✅ 由 A2 兑现 |
| A2 | 「确认未接入…仅按既有四槽域规则复验，不得…误拒；已接入且已确认…缺失、不可重建或不一致一律 fail-closed；已接入未确认…一律 fail-closed；既有锚不迁移、不追溯补签」 | `policy.go`：锚新增 `IdentityWriteProof`（`omitempty`，:206）；`agentRunnerValidateAnchorShape` :899-901；`agentRunnerReverifyManagedWriteProof` :1065-1092 三态分支（`""+current`→四槽、`""+!current`→拒、非空+current→拒、两者皆有→新派生令牌逐字节对证）；复用分支存在性检查 :463-475 | `TestP127ManagedIdentityFreezeAndReverifyWindows`（篡改/删除拒绝）、`TestP127CurrentIdentityAnchorConservationWindows`（字段省略、字节规范、current 遇字段拒绝、非法哈希拒绝） | ✅ 实现与三态一致 |
| A3 | 「身份观测域为 `proofrail:agent-runner-policy-write-guard-identity:1\n`…独立于四槽观测域存在，二者摘要永不比较为相等」 | 常量 `agent_runner_policy_write_guard_domain.go:35` 逐字节匹配；`VerifyManagedIdentityWriteGuardHandles` :124-133；`:2` 摘要体参数化空前缀，`managedAgentPolicyDomainWriteProofBody` 行为不变 | `TestManagedIdentityWriteGuardHandlesIdentityDomainWindows`（`:1`≠`:2`、复跑字节恒等）、`TestManagedIdentityWriteProofDigestPinsDomainsAndKindPrefix`、`TestManagedPolicyIdentityDomainRejectsKindTokenMismatchWindows` | ✅ 实测验证 |
| A4 | 「同源同绑定…kind 与令牌一致，绑定不一致即 fail-closed；用完即关、不跨 run 复用，派生失败绝不回落操作员令牌」 | `guard.ProcessSpec.IdentityToken`（借用、不关闭）；`process_windows.go:661-684` `owned` 分支：借用句柄从不 Close、自派生才 Close、current+非零句柄拒绝；run 级租约 `runtime_agent.go:302-316`（派生失败包 `ErrSpawnOwnership`，`defer` 关闭）；复验新鲜派生 `policy.go:1109-1126`（`defer Close`）；launcher 透传 `agent_runner_pinned_cli.go:305-325`；`:1`/`:2` 观测均复用 `managedAgentPolicyDomainSubjectForIdentity` 绑定校验 | `TestDeriveManagedIdentityTokenLeaseWindows`（不回落、闭集拒绝、current+选项拒绝）、`TestStartManagedRefusesCurrentWithBorrowedTokenHandleWindows`、`TestStartManagedBorrowedIdentityTokenLeaseWindows`（两次复用后句柄仍有效）、`TestP127PinnedCLILauncherIdentityTokenPassThroughWindows`（current 强制 0 / 非 current 透传 / 非法句柄到达 guard 拒绝） | ✅ 四句逐句落实；关闭断言缺口见 F-2 |
| A5 | 「供给完成后，仅当以同一绑定的受管令牌完成身份观测域…观测因发现 mutation right 判 REFUSED 时不得作为准入证据（仍仅供拒绝证据携带）」 | 观测半面实现（`observeIdentityDomain` + `:1` 域）；供给/准入周期显式不实现：`agent_runner_identity_selection.go:37-39` 结构式 `false`，注释引 A5 原文；观测失败 ⇒ 封存直接返回错误（`policy.go:554-566`），摘要仅作错误链携带 | adapter 层 REFUSED+非空摘要测试；console 层缺直接用例（F-1） | ✅ 观测半面实现 / 周期拒绝（fail-closed），测试缺口 F-1 |
| B1 | 「没有任何前提满足全部判据时平台等级为 `unproven`，运行期 `unresolved` 与 `disproven` 一律按 `unproven` 行为执行」 | `agent_runner_replay_store.go:60-113` 纯函数解析器 + 空生产证据集；`resolvePublicationDurability` 反例优先返回 unproven；三要件缺一 unproven | `TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows`（三记录类 + linux 均 unproven）、`TestResolvePublicationDurabilityFalsifiableMatrix`（9 子用例：缺注入/缺区分力门/缺机制/反例/仅覆盖类/异前提/异平台） | ✅ 实现，零升级宣称 |
| B2 | 「升级只解除该证据所覆盖记录类对应的拒绝（记录类覆盖边界：C6 证据仅覆盖 R/C 槽记录类；其他记录类须各自证据覆盖，不得由 C6 证据外推）…Windows `RecordRequest` 的耐久门维持既有拒绝语义逐字不变」 | 记录类闭集 `RecordClassRequestCompletion/Launch/Terminal`；store 三字段 + 分档访问器；`replay_store_launches.go:87/:205` → `LaunchPublicationDurability()`；`replay_store_terminals.go:86/:206` 与 `terminal_publisher.go:134/:253/:271` → `TerminalPublicationDurability()`；Windows 平台三函数均走 `PublicationDurabilityFor(runtime.GOOS, "", class)` 恒 unproven；`RecordRequest` 仍走 `PublicationDurability()`（R/C） | `TestAgentRunnerReplayStoreProductionRecordRequestRefusesWindows`（errors.Is、无 `first-dispatch`、R 不创建）、`TestAgentRunnerReplayStoreLaunchAndTerminalDoNotInheritRequestCompletionDurabilityWindows`（R/C proven 不带动 launch/terminal，resolver 层亦不外推） | ✅ 反外推结构化成立 |
| C1 | 「默认与缺省 = `current`…三前置…任一前置不满足即拒绝该选择（fail-closed），绝不静默降级为 `current` 放行」 | `agent_runner_identity_selection.go`（哨兵 `ErrAgentRunnerIdentitySelectionRefused`、三前置逐项评估、固定顺序拼接缺失清单、不读写 spec）；调用点 `runtime_agent.go:203-208`（`ctx.Err()` 后、Step 0 前）；`cli.go` 零改动（`git diff` 空，`cli.go:721` 构造未变）；前置一 Windows=true/Linux 及其它=false，前置二结构式 false，前置三 `PublicationDurabilityFor(...RequestCompletion) != proven` | `agent_runner_identity_selection_test.go` 6 用例：current 恒过、Windows 拒绝且 `errors.Is` + 命名缺失前置 + 不写 spec、仅缺前置一时只点名该项、全真返回 nil、前置来源真值、装配级零足迹（runRoot 未创建） | ✅ 实现且与 a-i 裁定一致 |

---

## 三、R-3 记录类拆分核对

- 机械替换点：`agent_runner_replay_store.go`（新增类型、证据结构、解析器、三个访问器）、`replay_store_launches.go`(2 处)、`replay_store_terminals.go`(2 处)、`terminal_publisher.go`(3 处)、`replay_store_windows.go`(3 个平台函数)、`replay_store_unix.go`(2 个新增函数，均 proven)。
- 测试字段迁移共 **19 行**（launch_receipt_test 5、replay_dispatcher_test 1、replay_root_test 2、terminals_test 5、replay_store_test 2、terminal_publisher_test 4），全部为把 `publicationDurability` 精确改为对应记录类字段；**未发现断言被弱化或删除**（逐 diff 核对：断言条件、期望值、错误判断全部原样）。
- 少量出入：方案书 §4.3 预计 launch_receipt 4 处 / dispatcher 2 处，实测为 5 处 / 1 处（总数相符，属数点差异，不是行为差异）。
- Unix 守恒：`replayStorePublicationDurability()` 保持 proven；新增 launch/terminal 两函数同样 proven；既有 unix 测试未改（本机 Windows 无法执行，Linux 下 `GOOS=linux go vet/build ./...` 通过）。

---

## 四、禁用文件核对

- `git diff --stat -- docs/CONTRACTS{,_EN}.md docs/DELIVERY_DIRECTIVE{,_EN}.md docs/validation/s1-exit* docs/t027/CHECKLIST_v107{,_EN}.md schemas testdata/contracts README.md SECURITY.md tools/gates tmp/P124-S2-SG8-REVALIDATION-2` → **空输出**（零改动）。
- 本次改动仅限：`internal/{adapters,console,guard}` 及 `docs/t027/REMAINING_SLICES{,_EN}.md`（G3 镜像对称通过）。
- `npm --prefix tools/contracts test`：4/4 通过（「all schemas compile and every catalog matches its independent expectation」）；schema/fixtures 未被触碰。

---

## 五、租约生命周期五要素（R-1）

| 要素 | 实现 | 测试 |
|---|---|---|
| 派生 | `guard.DeriveManagedIdentityToken`（Windows 复用 `deriveManagedIdentityToken`；Linux/unsupported 非 current 拒绝、current 返回 0）；失败包 `ErrSpawnOwnership` 不回落 | `TestDeriveManagedIdentityTokenLeaseWindows` ✅ |
| 借用透传 | `ProcessSpec.IdentityToken` → `process_windows.go:661-670` 非 0 直接用、`owned=false` 不 Close；launcher 仅非 current 透传，current 强制 0 | `TestStartManagedBorrowedIdentityTokenLeaseWindows`、`TestP127PinnedCLILauncherIdentityTokenPassThroughWindows` ✅ |
| 串行独占 | 同一 run 单一租约 handle；多任务串行复用同一句柄（借出不拥有）；复验路径另派生新鲜令牌并在 `defer` 关闭 | 借用测试两次连续运行后句柄仍有效 ✅（多 task 串行复用未直接以 e2e 断言） |
| 关闭时机 | run 级 `defer CloseManagedIdentityToken`（`runtime_agent.go:316`）；复验 `defer Close`（`policy.go:1123`）；自派生 spawn 关闭（`owned`） | 结构保证；无「关闭后句柄失效」断言（F-2.3） |
| current+非零句柄拒绝 | Windows `process_windows.go:665-669` 拒绝并包 `ErrSpawnOwnership`；Linux/unsupported 拒绝；console `observeDomain` 对 current+token 拒绝 | `TestStartManagedRefusesCurrentWithBorrowedTokenHandleWindows` ✅ |

---

## 六、验证命令实测结果

| 命令 | 结果 |
|---|---|
| `gofmt -l .` | 无输出（EXIT=0） |
| `go build ./...` | EXIT=0 |
| `go vet ./...` | EXIT=0 |
| `GOOS=linux go vet ./...` | EXIT=0 |
| `GOOS=linux go build ./...` | EXIT=0 |
| `go test ./... -count=1` | **16 包全部 `ok`，0 FAIL**（adapters 56.2s、console 31.3s、guard 16.1s 等；5 包 `[no test files]`） |
| 聚焦测试（console） | 9 PASS / 1 SKIP（`TestP85T3ReentryConfirmsDirectoryDurabilityBeforeAdoptingCarrier` 因平台条件跳过）/ 0 FAIL：选择门禁 6 + `TestP127ManagedIdentityFreezeAndReverifyWindows` + `TestP127CurrentIdentityAnchorConservationWindows` + `TestAgentRunnerAssemblyRefusesOnUnprovenDurability` |
| 聚焦测试（adapters） | 13 顶层 PASS（含 3 子测试）0 FAIL：`:1` 观测、摘要 pin、解析器矩阵、RecordRequest 拒绝、反外推、launcher 透传、`ManagedPolicyIdentityDomainRejectsKindTokenMismatchWindows` 等 |
| 聚焦测试（guard） | 3 PASS 0 FAIL（派生/借用复用/current+句柄拒绝） |
| `node tools/gates/gate.js --all --skip-base --scope=tree` | **TOTAL_FAIL=0**（G3 镜像 +17/-0 对称、G4a BOM+LF 36 文件、G4b CJK、G5、G6-1..8、G9 全通过） |
| `npm --prefix tools/contracts test` | tests 4 / pass 4 / fail 0 |

---

## 七、解释口径风险（提交 ⑤⑥⑦ 链复核）

1. **「确认未接入」= 字段缺失**：实现以构造性方式确认（接线后受管封存无条件写字段），因此受管运行遇无字段锚一律按三态三 fail-closed（`policy.go:1077-1078`）。这与方案书 §1.1 一致，但 contract 文本未规定「确认方式」，⑤⑥⑦ 应确认不视为语义外推。
2. **`agentRunnerObserveManagedWriteProof` 接缝未改**：state-one 路径仍经原接缝（`policy.go:1089-1095`）；新增 `agentRunnerObserveIdentityAwareWriteProof` 作为第二条接缝（F-4）。
3. **`agent_runner_replay_store_terminals.go` 2 处**（Intent/Closure）+ publisher 3 处 = 与方案书 §4.1 一致。
4. **`agent_runner_replay_root_test.go:37-38` 两行 fixture**：仅为 Windows 夹具同步补齐 launch/terminal 晋级位，行为等价，未改既有断言。
5. **`agentRunnerRuntime.identitySpec`** 在测试夹具中为零值（current），故 `p85` 族行为与原逐字节一致；生产装配在 `runtime_agent.go:447` 注入真实 spec。
6. **`publicationDurabilityProductionEvidence` 为包级 var**（无注册面、无 export）；包内测试原则上可改写，⑤⑥⑦ 可确认可接受。
7. **A5 供给周期未实现**：代码中为结构式 `false` 并引用 A5；不触发供给即不触发准入证据义务（方案书 §2.3）。

---

## 八、UNCOVERED（不重测，引用 P124）

- 提升（elevated）腿、dedicated 账户真实派生路径的实机验证、断电/进程 kill 注入轮、区分力门与允许集复算、可归属反例筛查：本机非提升/探针 0/无 VM，UNCOVERED，引用 P124 报告，本片不重测。
- `agent_runner_replay_store_unix.go` 本地 Unix 前提运行时行为：本机为 Windows，仅静态（`GOOS=linux` build/vet）验证，未执行 unix 测试。
- `Contract` 硬门：本片未解锁任何 S-G 断言、未使任何（平台 × 前提）等级变为 `proven`、未产出准入证据（代码/测试均未宣称）。

---

**TEST: PASS WITH FINDINGS** — 无 High/Medium 缺陷；2 条 Low（A5 console 封存层缺可证伪用例；三条新增分支缺少定向用例与关闭断言）、3 条 Info（门禁不校验 kind 闭集、新增测试接缝、摘要体实现口径），均属测试补强与口径登记，不阻塞本片契约事实成立。