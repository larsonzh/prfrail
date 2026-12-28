`PRE-REVIEW: PASS`

**⑤ 预审员（deep-reasoner，只读）· P146 S2-P133-RESIDUAL-CLOSEOUT · pre-review-r1**
基线：HEAD = `b9ad665`；审查输入 = 停点 1 裁定 `02-stop1/02-stop1-ruling.md`、① 方案书 r1、② diff（`04-reviews/05-code.diff`）、磁盘原文（setter / 测试 / lib / 生产读取面）、③ 结论摘要（用户提供，③ 报告全文未在 tmp 落盘——见 I-6）、④ 机械读数。
独立实测（全程只读；一处临时核对文件建后即删、目录已复原）：`05-code.diff` 与 `git diff HEAD` **SHA256 MATCH**；本机（非提升）实跑契约测试 **PASS（264.7s，含全部 N-1 拒绝断言与 sentinel 守恒）**；`TestP133AdmissionWitnessForDigestWindows` PASS；`TestP133AdmissionProofWindows` 分类 SKIP（非假绿）；setter `EF BB BF` + 0 CR/1727 LF + PS 5.1 Parser 0 错误；`gofmt -l` 本片 Go 文件为空。

---

## 逐项结论

### 1. R-1 安全目标 — 闭合 ✅
- **写门位置正确**：`Set-P133AdmissionState.ps1:1618-1631`，位于全部既有校验之后（witness :1569、proof :1571、摘要绑定 :1573-1575、父目录/重解析点/终路径 :1576-1599、待写字节重校验 :1607-1608）且在 `Initialize-P133PathBinding` + `WriteStateAtomically`（:1632-1633）之前；门之前零文件创建（fix12 保证），门拒绝 = 零写入零残留。实测：sentinel 子例逐字节守恒通过。
- **Gate 1 可靠**：复用 `p116-acl-lib.ps1:94-112` `Test-P116Elevated`（kernel32 GetCurrentProcess + advapi32 OpenProcessToken(TOKEN_QUERY) + GetTokenInformation TokenElevation class 20，非 Administrators SID 判定）；非提升 throw 串与 lib `Assert-P116Admin`（:113-115）**逐字一致**，并与测试常量 `p133ElevationRefusal`（测试 :48）逐字一致。
- **Gate 2 正确**：`Initialize-P133CredentialBinding`（setter :477-560）——仅 `CredEnumerateW` 枚举，不调 CredRead、不触 CredentialBlob；`CRED_TYPE_GENERIC=1`（与 SDK wincred.h 一致，代码内注释已注明勘误）；`LegacyGeneric:target=` 前缀剥离 + OrdinalIgnoreCase 匹配 `proofrail/agent-runner`（:532-542）；UserName 与 `subjectAccount` OrdinalIgnoreCase 相等（:522-524）；枚举失败/无条目/空 UserName 一律 fail-closed；`CredFree` 在 finally（:527）。CREDENTIAL_RECORD 布局与 CREDENTIALW 字段序一致。
- **witness 交叉核对钉满足**：`Assert-P133AdmissionWitness` 11 字段闭集 + 8 布尔「显式 bool 且全真」（setter :1485-1516）**未动**；写门内 `witness.elevated`/`witness.managedTokenBound` 与两门实测事实共同强制（实测为假即拒、声称非真已被既有校验拦截）——语义闭合，字段零新增。
- **绕过面排查**：非提升调用→Gate 1 拒；伪造全真 witness 非提升→Gate 1 拒；提升+错 UserName→Gate 2 拒；空/缺失凭据→fail-closed；大小写/前缀变体→已归一；Gate↔写之间 TOCTOU 仅提升受信 operator 可利用（见 L-4/残余）；错误分支（Add-Type 失败）走既有 `{ok:false,...}` 出口。无新增绕过面。

### 2. 既有拒绝串与语义守恒 — 守恒 ✅
diff 仅**新增**：头注释改写（setter :1-5，事实性澄清）、CredentialBinding 块、写门。全部既有拒绝串/失败用例断言零改动（refusal-proof 逐字串 :1341 族、摘要不匹配、parent directory、reparse point 族等均未触）；`-Clear`/`-Status`/句柄绑定路径零改动；`Assert-P133AdmissionWitness` 闭集未变；`-Set` 成功面（提升+绑定）保留（N-3/N-4）。实测：全部既有失败子例在本机全绿。

### 3. 测试条件化与 N-1..N-4 — 正确 ✅
- **N-1 精确拒绝**：`p133RequireSetRefusal`（exit 1 + 逐字串 + ok=false + 状态不存在）与 `p133RequireSetRefusalPreservesState`（+ sentinel 逐字节不变）——**本机实跑 PASS**，非跳过。
- **N-2**：提升+无凭据分支走 `wantRefusal=绑定拒绝串`，不假绿、不跳过；N-2b 已按 ② fix1 移入子测试并用 `t.Skipf` 分类跳过（父子例其余断言不受影响）——磁盘已核实。
- **N-3/N-4**：提升+绑定分支保留原成功断言（首写/二次替换/±14:00 偏移/`-Status` 回读）。
- **helper 不泄密**：仅 `t.Logf` 输出布尔；UserName 仅用于本地账户解析、不落日志；diff 无 argv/secret 输出面。
- 残余的跳过均为**分类跳过**（junction 环境不可用、无备选账户的 N-2b 子测试、提升腿 opt-in），无静默跳过。

### 4. 与用户裁定及硬边界一致性 — 一致 ✅
- `git diff HEAD --stat`：代码改动**仅两个允许文件**（测试 .go + setter .ps1）；`ADR_REGISTER/DEV_PLAN/REMAINING_SLICES` 三对文档与证据目录属步骤 0 登记/⑧ 范围，非代码越界。
- `p116-acl-lib.ps1`、`internal/console/agent_runner_admission_state*.go`、`agent_runner_identity_selection.go`、`schemas/`、`testdata/contracts/`、`tools/gates/**` 零改动（均不在 diff）；R-8 生产键零改动；`runRoot` 未新写校验。

### 5. 需登记残余（⑧/ADR-072 责任，不在代码层阻塞）
- **F-6**：同用户可预植入同名凭据，但非提升被 Gate 1 拒；提升 operator 受信残余（P133 §7 R-1 口径保持）。
- **N-3/N-4 提升腿 UNCOVERED**（本机实测 SKIP，需用户提升会话按 `05-elevated` 口径执行；裁定 d 已确认）。
- **`CRED_TYPE_GENERIC=1` 勘误**：实现取 1 并带 SDK 注释（setter :509-510）；建议 ADR-072/报告 §7 如实登记「裁定聊天消息所写 type=2 系笔误，SDK 实证 =1」。
- **CI/本机均无「提升+无凭据」环境**：该分支精确拒绝逻辑正确但属部分 UNCOVERED，绑定拒绝串已由 N-2b 在用户提升会话钉死——建议报告如实标注。

### 6. 机械验证复核 — 与磁盘一致 ✅（独立抽查）
`05-code.diff` 与现场 diff SHA256 恒等；gofmt 仅列冻结 `tmp/P135-...` 两文件；④ 证据件（build/vet/linux-vet/c6slot-vet EXIT_CODE=0、gate-tree TOTAL_FAIL=0、integrity：P133 证据 125 文件 0 diff、schemas 38、fixtures 17、编码违规 0）全部核读一致；本人补跑两次 `go test` 实证。

---

## Findings 清单（无 Medium+；以下为 Low/Info）

- **L-1（Low）** `Set-P133AdmissionState.ps1:1621-1624、1630-1632`：写门内两条 witness 交叉核对分支相对 `Assert-P133AdmissionWitness` 为**不可达死代码**（既有校验已强制 8 布尔显式真）。交叉核对语义由「既有校验 + 双门实测」合取实现，不构成缺陷；建议报告注明其防御性性质，保留即可。
- **L-2（Low）** `p133_admission_proof_windows_test.go:880-885`：「提升+无凭据」分支无现实执行环境（CI 非提升、本机有凭据），其精确拒绝断言 UNCOVERED（见 §5）。非代码缺陷，属登记项。
- **L-3（Low）** Go 探针与 C# 在 `UserName==nil` 边缘行为表述不同（Go 返回 `("",true)` 后续视为未绑定，C# `continue` 整体 false）——两侧均 fail-closed，语义等价，仅一致性注记。
- **L-4（Low/残余）** `-Clear` 仍任意调用方可执行（删状态 = 移除式 DoS）：P133 既定成对语义、停点 1 裁定 R-1 仅涉 `-Set`；非本片引入，维持并如实登记。
- **I-1（Info）** `-Clear`/`-Status`/`-Set` 参数仲裁与拒绝串出口（`$_.Exception.Message` 直通）机制未变，新增拒绝串走同一出口，测试逐字钉死。
- **I-2（Info）** `Initialize-P133CredentialBinding` 编译失败抛出内部错误串（非拒绝句、测试不断言），走 `ok:false` 出口，符合 fail-closed。
- **I-3（Info）** 测试用 `syscall.UTF16ToString`（已弃用）仅出现在测试 helper，可接受。
- **I-4（Info）** 头注释改写（setter :1-5）为事实性澄清（「modifies」/「only enumerates」），与实现一致。
- **I-5（Info）** F-6、N-3/N-4 UNCOVERED、CRED_TYPE_GENERIC 勘误的登记落点（ADR-072 + 报告 §7 + 台账）由 ⑧ 负责，预审确认无代码层欠账。
- **I-6（Info）** ③ 报告全文未在 `tmp/P146-*/` 落盘（仅回执件），本预审以用户提供的结论摘要为输入并已对 F-1/F-2 修复点做磁盘独立核实；建议 ⑧a 归档时确认 ③ 报告原文入库。

## ⑥ 准入判定
**可进入 ⑥（及后续 盲审 → ⑦ 链）。** 无 Medium+ 发现；R-1 闭合、拒绝串与语义守恒、测试条件化与伪造防护断言、硬边界零越界、机械读数均经磁盘原文与实跑双通道核实。残余均为既定登记项（F-6 / N-3/N-4 UNCOVERED / 勘误登记），不阻塞、不涉及用户权限事项代裁。建议 ⑥ 复核时重点抽查：写门行号位置、双拒绝串与 lib/测试常量三方逐字一致、N-2b 子测试隔离、提升腿 skip 口径。
