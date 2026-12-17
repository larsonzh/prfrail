# ⑤ 预审报告 — P127 `S2-ASSEMBLY-IDENTITY-WIRING`（r1 · deep-reasoner + DeepSeek V4 Pro）

**PRE-REVIEW: PASS**

预审范围：工作树只读核查（`git diff/status`、全部改动文件逐 hunk 审读、契约原文逐句对照、聚焦 + 全包测试独立复跑、禁用文件与守恒清单核对）。测试独立复跑结果（本机磁盘真相）：

- `go test ./internal/console/ -count=1` → ok（含 7 项选择门禁 + 4 项 P127 接线 + p85 族全绿）
- `go test ./internal/adapters/ ./internal/guard/ -count=1` → 均 ok
- P127 聚焦用例（console 11 / adapters 9 顶层 / guard 6）全部 PASS、0 FAIL、0 SKIP

---

## 1 设计符合性（方案书 §2/§3/§4 + 停点 1 裁定 a-i/a-ii/a-iii）

**无静默偏离**，逐点确认：

- **a-i（门禁 + 管道）**：`cli.go` 零 diff；`AgentRunnerCLIOptions` 构造逐字不变。门禁 `agentRunnerValidateIdentitySelection`（新文件）在 `ctx.Err()` 之后、Step 0（`EvaluateT027BReadiness`）之前调用（`runtime_agent.go:203-208`），拒绝文本含 `no run state was created`，`errors.Is` 可识别，只读 spec 绝不改写（`reflect.DeepEqual` 钉住）。装配级零足迹测试 `TestAgentRunnerIdentitySelectionAssemblyRefusesWithZeroFootprint` 断言 runRoot 未创建。
- **a-ii（单一 run 级租约 + 借用句柄）**：`guard.Derive/CloseManagedIdentityToken` + `ProcessSpec.IdentityToken`（借用、不拥有）已落地；`defer CloseManagedIdentityToken(managedToken)` 注册于赋值后，派生失败/零句柄两条错误路径均无泄漏。租约派生位置在全部 Step 1 前置与沙箱预检之后、探针许可领取与 run-root 标记之前——比方案书字面「Step 1 后、Step 5 前」更靠前，但符合方案书「no run state was created」的零足迹注释意图，不构成偏离。
- **a-iii（kind + 槽行摘要体）**：`:1` 摘要 = `evidence.Digest(identityDomain, kind+"\n"+joinedSlotLines)`；`:2` 调用点经 `ForSubjectDomain(..., "", "")` 逐字节不变，由 `TestManagedIdentityWriteProofDigestPinsDomainsAndKindPrefix` 钉住（`:2` 体 == 旧 `Digest(domain, joined)`）。域常量逐字节匹配契约（`...:2\n` / `...-identity:1\n`）。

## 2 契约覆盖（A1–A5 / B1–B2 / C1）

| 项 | 结论 |
|---|---|
| A2 三态 | ✅ 态一（`""`+current）仅四槽复验、不误拒旧锚；态二（非空+非 current）新鲜同源令牌重观测逐字节对证；态三（非空+current / 空+非 current / 非法哈希）一律 fail-closed。`omitempty` + 字节恒等测试钉住「不迁移、不追溯补签」。 |
| A3 `:1` | ✅ 独立域、`:1`≠`:2` 钉住、REFUSED 保留非空摘要、平台半面三分（Windows 观测 / Linux 仅 current 无摘要 / 其它全拒）。 |
| A4 令牌 | ✅ 同源同绑定（观测/spawn 共用租约、复验新鲜派生同源）；用完即关（run 级 defer + 复验 defer）；不跨 run 复用（局部变量）；派生失败包 `ErrSpawnOwnership` 不回落（`TestStartManagedDedicatedNeverFallsBackWindows` 未动且全绿）。 |
| A5 | ✅ 观测半面实现；供给/准入周期结构式 `false` 且注释引用 A5 原文；REFUSED ⇒ 封存失败、摘要只进错误链（`TestP127IdentityDomainRefusalFreezesNothingWindows`）。 |
| B1 | ✅ 纯函数解析器（无注册面）、三要件 + 反例矩阵 9 子用例可证伪、`unresolved/disproven` 均以 unproven 行为返回、零升级宣称。 |
| B2 | ✅ 记录类闭集三分、launch/terminal 访问器与调用点（launches 2 / terminals 2 / publisher 3）、Windows 三类恒 unproven、反外推测试钉住「R/C proven 不带动 launch/terminal」、`RecordRequest` 仍走 R/C 类（拒绝语义逐字不变，`TestAgentRunnerReplayStoreProductionRecordRequestRefusesWindows`）。 |
| C1 | ✅ 默认 current、三前置逐项命名、零足迹、不降级；`TestAgentRunnerIdentitySelectionKeepsRunLevelLeaseUnreachable` 钉住生产租约路径不可达。 |

四槽 `:2` 路径逐字节恒等：`managedAgentPolicyDomainWriteProofBody` → `...ForDomain(..., managedAgentPolicyWriteProofDomain, "")` → 旧摘要体逐字一致（代码审读 + 纯函数钉住测试双重确认）。

## 3 句柄/租约安全（R-1，Medium+ 风险）——五要素逐项复核

- **派生**：`deriveManagedIdentityTokenForLease` 复用 `deriveManagedIdentityToken(&ProcessSpec{Identity: identity})`，任何失败回 0 + `ErrSpawnOwnership`，零回落。current ⇒ 0（测试钉住）。
- **借用透传**：launcher 仅非 current 透传（current 强制 0），`StartManaged` 借出不关闭；`TestP127PinnedCLILauncherIdentityTokenPassThroughWindows` 三子面（current 强制 0 / restricted 透传后句柄仍有效 / 非法句柄到达 guard 拒绝而非被丢弃）。
- **串行独占**：单一租约服务全部串行 spawn 与 Step 6b 观测；`TestStartManagedBorrowedIdentityTokenLeaseWindows` 连续两次运行后句柄仍有效。
- **关闭时机**：spawn 仅关闭自派生句柄（`owned` 分支，`IdentityToken != 0 && owned` 才 defer Close）；借出句柄唯一关闭点 = run 级 defer；复验新鲜令牌独立 defer 关闭。**无双重关闭路径**：控制台在派生错误/零句柄返回前 `managedToken` 仍为 0，`CloseManagedIdentityToken(0)` 空操作。`TestBorrowedIdentityTokenLeaseIsNotClosedBySpawnWindows` + `TestCloseManagedIdentityTokenInvalidatesHandleWindows`（GetTokenUser 探针证明关闭后失效）补齐 F-2.3。
- **current + 非零句柄拒绝**：四道防线齐全——guard Windows start 拒绝（`TestStartManagedRefusesCurrentWithBorrowedTokenHandleWindows`，且 OnSpawn hook 未执行）、Linux/unsupported start 拒绝、console `observeDomain` 拒绝、launcher current 强制 0。

## 4 测试质量

- 新测试**可证伪且有意义**：篡改/删除身份摘要 ⇒ 复验拒绝并指名分支；REFUSED ⇒ 封存失败 + 锚/制品均未落盘；current 锚省略字段 + canonical == raw；受管复用收敛不重写 / 分歧拒绝不重写；`:1`≠`:2`；门禁零足迹。
- **19 处测试字段迁移全部纯机械替换**（launch_receipt 5 / dispatcher 1 / root 2 / terminals 5 / store 2 / publisher 4），逐 hunk 核对断言条件、期望值、错误判断原样，**无弱化无删除**；`agent_runner_policy_write_guard_identity_domain_windows_test.go` 为纯追加（+103/-0）。
- 既有 6 个接缝测试文件零改动（git status 仅 3 个计划内 p85 补参文件）；`agentRunnerObserveManagedWriteProof` 接缝签名与用法未动（`policy.go:1034-1097`）。

## 5 守恒

- 禁用文件全部零 diff（CONTRACTS、DELIVERY_DIRECTIVE、s1-exit、CHECKLIST_v107、P124–P126 工件、schemas、testdata/contracts、README、SECURITY、tools/gates、`cli.go`）；`tmp/P124-S2-SG8-REVALIDATION-2` 未动。
- fixtures/schemas 目录零改动 ⇒ 计数（含计划所称 157 口径）随 HEAD 自动守恒；`npm --prefix tools/contracts test` 4/4；SELFTEST 849/849。
- 门禁 `gate-tree-pre-review.txt`：TOTAL_FAIL=0，G3 镜像 +17/-0 对称、G4b newCJK unknown=[]、G6-4 无违规；`docs/t027/REMAINING_SLICES{,_EN}.md` 仅新增 P127 状态行（🔄 进行中，未宣称完成/未宣称 ADR-053 已登记，与计划文档同步时序一致）。

## 6 ③ 两条 Low 修复确认——**存在且扎实**

- **F-1 修复**：`TestP127IdentityDomainRefusalFreezesNothingWindows`（console 层）：授予 mutation right 后仅替换 `:2` 接缝、`:1` 走真实探针，断言封存失败 + 错误含 `identity-domain write guard`/`mutation right` + 锚与制品路径均 `os.ErrNotExist`。成立。
- **F-2 修复**：2.1 `TestP127ManagedIdentityReuseConvergenceWindows`（非 current 复用/收敛/分歧拒绝/缺字段拒绝四段）；2.2 `TestAgentRunnerIdentitySelectionKeepsRunLevelLeaseUnreachable`；2.3 `TestCloseManagedIdentityTokenInvalidatesHandleWindows` + `TestBorrowedIdentityTokenLeaseIsNotClosedBySpawnWindows`。四条均 PASS，独立复跑确认。

## 7 Findings（均为 Info，无需修复，仅登记）

1. **Info** `agent_runner_identity_selection.go:79` — C1 门禁不校验 IdentityKind 闭集成员（仅 current/非 current 二值）。结构上无风险：生产上任何非 current 恒被前置二/三拒绝，越门后 guard 派生层对未知 kind 仍拒绝（`process_windows.go` default 分支）。同 ③ F-3，建议报告照录「闭集义务由 guard 派生层承担」。
2. **Info** `agent_runner_replay_store.go:78` — `publicationDurabilityProductionEvidence` 为包级 var（无导出、无注册面），理论上可被同包测试改写。生产值为 nil，测试均经 `resolvePublicationDurability` 注入自备证据集。可接受（同 ③ §七.6）。
3. **Info** run 级租约关闭无端到端断言：控制台 `defer CloseManagedIdentityToken` 关闭时机为结构保证，guard 级失效探针测试已覆盖关闭语义本身；与既有生产 defer 口径一致，可接受。
4. **Info** 方案书 §3.2「既有身份测试零改动」与 §3.6「`_domain` 测试文件追加」措辞内嵌（实测为 +103/-0 纯追加、零断言改动），仅文档口径，无行为影响。

**结论**：实现与停点 1 裁定三子项、方案书 §2–§4 及契约 A1–A5/B1–B2/C1 全部对齐，无 High/Medium 缺陷，无静默偏离，句柄生命周期五要素全部落实且测试可证伪。建议进入下一环节。
