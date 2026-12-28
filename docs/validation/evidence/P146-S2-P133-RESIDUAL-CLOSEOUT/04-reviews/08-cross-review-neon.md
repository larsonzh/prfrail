CROSS-REVIEW: PASS

## 结论摘要
- **独立交叉结论**：无 Critical / High / Medium 发现；R-1（案 A 仅 PS 侧写入门）、M-1/M-2/M-3/L-1 整改、既有拒绝串与行为守恒、两文件代码边界均闭合，可进入 ⑧ 文档定稿与 ⑨ 全量机械复核。
- **独立实证（只读，未改文件）**：现场 `git diff HEAD -- tools internal` 与 [tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-code-r3.diff](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-code-r3.diff) SHA-256 恒等（`4cf4e117f5543916`）；r3 终态实跑 `gofmt -l`（本片 Go 文件为空）、`go build ./...`（0）、`go vet ./...`（0）、`GOOS=linux go vet ./internal/...`（0）、`go vet -tags c6slot ./internal/console ./internal/adapters`（0）、`TestP133AdmissionWitnessForDigestWindows`（PASS）、`TestP133AdmissionProofWindows`（分类 SKIP）、PowerShell AST 解析（0 错误）；两代码文件编码与行尾合规；P133 冻结证据目录磁盘实测 125 文件（与 HEAD 125 项一致、零多余文件）；`sessbridge` 干净。
- **需 ⑧/⑨ 落实的三项 Low 提醒**：① `CredEnumerateW` 在 Win32 堆层对 Generic 凭据会载入 `CredentialBlob` 且 `CredFree` 不擦除（应用层未读取，但文档须精确表述并与 G-3 纪律边界区分）；② 裸 target 与带前缀 target 并存时 C# any-match、Go 测试 first-match 与生产 `CredReadW` exact-match 存在语义边界差异；③ ④ 目录全部机械读数早于 fix2/fix3（差约 93 分钟），⑨ 必须以 r3 最终磁盘态全量重跑覆验，不得将 fix1 读数宣称为 r3 终态实证。

---

## 逐项核对

### 1. R-1 目标闭合与守恒
- **写门位置**：[写门块](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1609-L1632) 位于全部既有校验（witness 闭集、proof 语义与本地 SAM 校验、`proofSha256` 绑定、祖先重解析点链、父目录存在与最终路径复核、待写字节重校验）之后、且在 [句柄绑定原子写](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1633-L1634) 之前；门前零创建目录/文件，拒绝时零写入、零残留，既有拒绝串顺序与文本完全守恒。
- **Gate 1**：复用 [Test-P116Elevated](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L94-L111)（`OpenProcessToken` + `GetTokenInformation` class 20 `TokenElevation`，不受 UAC deny-only Administrators SID 干扰）；拒绝串与 [Assert-P116Admin](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L113-L115) 及 [测试常量](internal/adapters/p133_admission_proof_windows_test.go#L48) 三方逐字一致。
- **Gate 2**：[Initialize-P133CredentialBinding](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L477-L565) 使用 `CredEnumerateW`，`CREDENTIAL_RECORD` 字段顺序与对齐同 Win32 `CREDENTIALW` 及 [windowsCredential](internal/adapters/ai_secret_windows.go#L30-L44) 一致；`CRED_TYPE_GENERIC = 1u`（与 SDK `wincred.h` 一致，修正了裁定消息 `type=2` 笔误）；[IsAgentRunnerTarget](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L551-L560) 仅剥离一次可选 `LegacyGeneric:target=` 前缀再对 `proofrail/agent-runner` 做 `OrdinalIgnoreCase` 全等匹配；[用户名比对](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L541) 为 `OrdinalIgnoreCase` 全等（不 trim、不去域前缀）；枚举失败/无匹配/空指针一律 fail-closed；`CredFree` 位于 [finally 块](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L546-L548)；新拒绝串与裁定及 [测试常量](internal/adapters/p133_admission_proof_windows_test.go#L49) 逐字一致。
- **witness 钉与既有能力守恒**：[Assert-P133AdmissionWitness](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1483-L1513) 11 字段闭集与 8 布尔显式真未变；写门内 [两条 witness 复检](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1621-L1624) 与 [第二条复检](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1629-L1632) 作为防御性不可达分支与前置闭集校验 + 双门实测合取成立；[-Clear](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1649-L1680)、[-Status](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1682-L1727) 及 [PathBinding 句柄写入](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L55-L466) 零改动。

### 2. 测试与整改闭环（条件化 / N-1..N-4 / M-2 / M-3 / L-1）
- **4 处成功子例条件化**：[门状态判定](internal/adapters/p133_admission_proof_windows_test.go#L913-L920) 按 `elevated && boundOK` 分支；首次 `-Set`（[N-3/N-1](internal/adapters/p133_admission_proof_windows_test.go#L1417-L1434)）、二次 `-Set` 与 `-Status` 回读（[N-4/sentinel](internal/adapters/p133_admission_proof_windows_test.go#L1473-L1544)）、`±14:00` offset ×2（[条件断言](internal/adapters/p133_admission_proof_windows_test.go#L1589-L1607)）在 `!installAllowed` 时均转精确拒绝（无静默跳过），且因写门后置，offset ×2 仍间接验证前置时间与 ASCII-only 路径折叠校验通过。
- **M-1 / M-2 / M-3 / L-1**：
  - [冻结提升入口](docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/run-elevated.ps1#L22) 仅跑 `TestP133AdmissionProofWindows`，现已在 Step 7 前接入 [N-2b](internal/adapters/p133_admission_proof_windows_test.go#L2613-L2638) 与 [N-4](internal/adapters/p133_admission_proof_windows_test.go#L2640-L2746)，均使用 `t.TempDir()` 临时 `-StatePath`，不触碰正式状态，不污染 `outDir` 清单。
  - **M-2**：[Step 7 阻断门](internal/adapters/p133_admission_proof_windows_test.go#L2751-L2753) 在 [创建正式 witness](internal/adapters/p133_admission_proof_windows_test.go#L2766) 与正式 `-Set` 前检查 `n2bPassed && n4Passed`；`t.Run` 对 `t.Skipf` 返回 `true`（缺备用账户仅分类跳过 N-2b，不阻断 Step 7），对子测试失败返回 `false`（严格阻断正式安装）。
  - **M-3**：[首写读回断言](internal/adapters/p133_admission_proof_windows_test.go#L2663-L2679) 验证首份 proof 已真实落盘（`TakenAtUtc` 与两项域摘要），随后二次 `-Set` 验证替换为 `secondProof` 且零 `.agent-runner-admission.*.tmp` 残留与 `-Status` 合法。
  - **L-1**：[p133TryDecodeScriptOutput](internal/adapters/p133_admission_proof_windows_test.go#L423-L436)、[p133RequireSetRefusal](internal/adapters/p133_admission_proof_windows_test.go#L443-L461)、[p133RequireSetRefusalPreservesState](internal/adapters/p133_admission_proof_windows_test.go#L466-L488) 及 [N-2b 进程失败分支](internal/adapters/p133_admission_proof_windows_test.go#L2634-L2636) 均不再输出原始 stdout、结果 map、拒绝原文或 I/O 错误路径；所有 `t.Logf` 仅输出布尔。
- **CI 风险评估**：在提权且无受管凭据的 CI Windows 宿主上，测试将进入 `elevated=true, credentialBound=false, installAllowed=false` 分支（`wantRefusal = p133CredentialBindingRefusal`）；Gate 1 通过后 Gate 2 `Add-Type` + 空库 `CredEnumerateW` 返回 `false` → 抛逐字绑定拒绝串，预期绿且可实证 N-2a，无假绿/CI 红风险。

### 3. 硬边界与守恒
- `git status --porcelain` 代码改动仅 2 文件：[tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1)（`efbbbf` BOM + LF，1727 行）与 [internal/adapters/p133_admission_proof_windows_test.go](internal/adapters/p133_admission_proof_windows_test.go)（无 BOM + LF，2807 行）。
- 零改动核实：[tools/agent-probe/s2-acl/p116-acl-lib.ps1](tools/agent-probe/s2-acl/p116-acl-lib.ps1)、[internal/console/agent_runner_admission_state.go](internal/console/agent_runner_admission_state.go)、[internal/console/agent_runner_admission_state_windows.go](internal/console/agent_runner_admission_state_windows.go)、[internal/console/agent_runner_identity_selection.go](internal/console/agent_runner_identity_selection.go)、`schemas/`（38）、`testdata/contracts/`（17）、`tools/gates/**`、门表/CONTRACTS/准则 v1.100、P133 冻结报告对及 125 项证据文件、R-8 生产键 `COPILOT_MODEL`、`runRoot` 校验语义、`sessbridge`。
- SELFTEST 基线 849/849 登记于 [baseline-summary.md](docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/baseline-summary.md#L15)（改后复跑待 ⑨）。

### 4. 验收断言分类核对（A-1..A-8 / B-1..B-10）

| 断言 | 当前精确状态 | 核对依据与防夸大注记 |
|---|---|---|
| A-1 | **r1 已实证；r3 待 ⑨ 覆验** | N-1 在 r1 经 ③/④/⑤ 实跑通过；fix2/fix3 修改了测试 helper，⑨ 须对 r3 重跑确认 |
| A-2 | **r1 已实证；r3 待 ⑨ 覆验** | refusal-proof 逐字拒绝在门前触发且未改，同需 ⑨ 终态跑通 |
| A-3 | **UNCOVERED** | Step 7 断言守恒，待用户提升会话实跑 |
| A-4 | **部分实证，待 ⑨ 覆验** | 本轮实跑 `WitnessForDigestWindows` PASS；r3 完整 `StateScriptContractWindows` 须 ⑨ 留存原始日志（② fix3 自报通过但未落盘至 ④） |
| A-5 | **UNCOVERED（选测缺口已闭合）** | M-1/M-2/M-3 已在 `TestP133AdmissionProofWindows` 落地，待用户提升会话实跑 |
| A-6 | **待 ⑨** | 目前仅有步骤 0 基线 849/849，改后 SELFTEST 尚未落盘 |
| A-7 | **守恒（逐文件清单待 ⑨）** | 受保护 6 文档 SHA-256 与 schemas 38 / fixtures 17 计数未变；`schemas/` 与 `testdata/contracts/` 逐文件校验待 ⑨ 补齐 |
| A-8 | **满足（待 ⑨ 复核）** | 报告对及 HEAD 125 项零差异，且本轮实测磁盘总数 = 125（无多余未跟踪文件） |
| B-1 | **满足** | `tools/agent-probe/s2-acl/` 仅改 setter，`p116-acl-lib.ps1` 零 diff |
| B-2 | **部分实证（N-1 已证 / N-2 UNCOVERED）** | 非提升全真 witness 被拒；提升绑定反例待实跑 |
| B-3 | **r3 编译/vet 满足，全量测试待 ⑨；两项字面受冻结 `tmp/P135-...` 影响** | 本轮实跑 `go build`/`go vet`/`GOOS=linux go vet ./internal/...` exit 0；本机 `gofmt -l .` 与 `GOOS=linux go vet ./...` 分别列出/报错于未入库冻结目录 `tmp/P135-S2-REAL-DISPATCH-PILOT/`，⑧ 须如实注明且不得改冻结件 |
| B-4 | **vet 满足；c6slot 测试待 ⑨ 落盘** | 本轮实跑 `go vet -tags c6slot` exit 0；r3 `go test -tags c6slot` 待 ⑨ 留存原始日志 |
| B-5 | **满足** | 生产 Go 读取面与凭据注入路径零改动 |
| B-6 | **tree/contracts 为 r1 读数；三作用域待 ⑨** | r3 及 ⑧ 文档落地后须重跑 tree/index/ci 与 `tools/contracts npm test` |
| B-7 | **守恒（101 项改后清单待 ⑨）** | 准则双语未改、`tools/gates/**` 零 diff；改后 101 项 SHA-256 比对待 ⑨ |
| B-8 | **满足** | 本轮复核 setter 为 `efbbbf` + LF + PS 解析 0 错误（setter 自 r1 后未改） |
| B-9 | **待 ⑧/⑨** | 报告对尚未生成，按流程预期 |
| B-10 | **满足（冻结工作集哈希待 ⑨）** | porcelain 确认历史报告、快照、`.github`、`sessbridge` 零改动；`tmp/P135-...` 改后校验留 ⑨ |

- **防夸大提醒**：① ⑤ L-2 称“CI 必为非提升”与仓库历史 CI 证据（DR-18）存在偏差，⑧ 不应预设 CI 无法跑 N-2a，应以 §11.2 实际 CI 日志为准；② 本片采用案 A（生产 Go 读取面零改动），报告不可把 setter 加固表述为“阻止所有绕过 setter 直接写状态文件的同用户路径”；③ [docs/ADR_REGISTER.md](docs/ADR_REGISTER.md#L83)、[docs/DEV_PLAN.md](docs/DEV_PLAN.md#L250) 与 [docs/t027/REMAINING_SLICES.md](docs/t027/REMAINING_SLICES.md#L3797-L3819) 当前均为立项/停点 1 登记态，须由 ⑧ 在 ⑨ 后补全残余登记与完成记录。

---

## Findings（Critical/High/Medium/Low/Info）

- **Critical**：无。
- **High**：无。
- **Medium**：无。
- **Low XR-1｜`CredEnumerateW` 内存语义与 G-3 清零纪律边界**
  - **位置**：[Set-P133AdmissionState.ps1](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L517)、[CredFree](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L547)；[p133_admission_proof_windows_test.go](internal/adapters/p133_admission_proof_windows_test.go#L373-L382)（对照同文件 G-3 清零 [p133CredentialPresent](internal/adapters/p133_admission_proof_windows_test.go#L528-L532) 与生产 [process_windows.go](internal/guard/process_windows.go#L572-L580)）
  - **证据**：Win32 `CredEnumerateW(null, 0, ...)` 会把当前用户全部 `CRED_TYPE_GENERIC` 凭据的 `CredentialBlob` 载入进程堆，且 `CredFree` 不清零。应用代码虽未解引用 `CredentialBlob`，且非提升调用在 Gate 1 即中止、不触发枚举，但在提升路径下与仓库既有 G-3 清零纪律不对称。
  - **建议**：不阻塞本片（`CredEnumerateW` 系停点 1 裁定指定且为短生命周期运维脚本/测试进程）；⑧ 在报告 §7 / ADR-072 精确表述为“应用层仅枚举并读取 TargetName/UserName、不解引用 CredentialBlob”，并将“Win32 堆层 blob 载入且 `CredFree` 未清零”纳入残余注记；后续如再硬化可在 `CredFree` 前清零非空 blob 或收窄枚举范围。
- **Low XR-2｜裸 target 与 `LegacyGeneric:target=` 前缀条目并存时的语义分歧**
  - **位置**：[IsSubjectBound](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L519-L544)、[p133AgentRunnerCredentialUser](internal/adapters/p133_admission_proof_windows_test.go#L384-L403)（对照生产 [managedDeriveDedicatedIdentity](internal/guard/process_windows.go#L558-L568)）
  - **证据**：生产 `CredReadW("proofrail/agent-runner", ...)` 仅读裸 target；setter Gate 2 对裸 target 与带前缀 target 做 any-match；Go 测试 helper 做 first-match（且若首条 `UserName == nil` 返回 `("", true)` 后视为未绑定，与 C# `continue` 略有差异）。
  - **建议**：前缀归一为停点 1 硬要求且同用户凭据可预植入已登记为残余 F-6，不改代码；⑧ 在报告中说明“凭据库存在多同名变体时 Gate 2 按任意匹配判定、生产 `CredReadW` 仅消费裸 target”的边界即可。
- **Low XR-3｜④ 机械读数滞后于 fix2/fix3，且 `go-vet-linux` 范围为 `./internal/...`**
  - **位置**：[tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-test-all.txt](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-test-all.txt)（mtime `16:11Z` 早于测试文件 fix3 `17:44Z`）；[go-vet-linux.txt](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-vet-linux.txt#L1-L3)
  - **证据**：fix2/fix3 在测试文件新增约 180 行后尚未刷新 ④ 目录；另本轮实测确认 `GOOS=linux go vet ./...` 因冻结 `tmp/P135-S2-REAL-DISPATCH-PILOT/probe/main.go`（非本片）返回 1，而 `GOOS=linux go vet ./internal/...` 返回 0。
  - **建议**：⑨ 阶段必须以 r3 最终态重跑并落盘全量测试、定向测试、`c6slot` 测试、SELFTEST 849/849、三作用域门禁及 `tools/gates/**` 101 项 / `schemas` / `fixtures` / `tmp/P135` 完整性校验；报告明确区分“r3 终态实测”与“冻结 `tmp/P135` 引起的本地字面偏离”。
- **Info XI-1｜⑤ 预审 L-2 对 CI Windows 提权态的预设偏差**：[05-pre-review-r1.md](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/05-pre-review-r1.md#L36) 假定 CI 为非提升；按本仓 DR-18 记录，GitHub Actions `windows-latest` 可为提权态（届时可实跑 N-2a）。⑧ 应待 §11.2 依据实际 CI 日志定性，勿预先写死。
- **Info XI-2｜N-4 异常读回诊断格式轻微不对称**：[p133_admission_proof_windows_test.go](internal/adapters/p133_admission_proof_windows_test.go#L2714) 失败路径仍以 `%v` 输出临时文件路径错误（仅 `TempDir`，不含凭据主体或 secret）；无需为此重开代码整改。
- **Info XI-3｜契约测试函数头注释微滞后**：[p133_admission_proof_windows_test.go](internal/adapters/p133_admission_proof_windows_test.go#L887-L895) 仍写旧的 `without elevation` 概述，函数体内 [L906-L912](internal/adapters/p133_admission_proof_windows_test.go#L906-L912) 已准确说明 P146 R-1 条件化语义；无功能影响。

---

## UNCOVERED
以下残余与未覆盖面均经核实，须由 ⑧ 在报告 §7、ADR-072 与台账中如实、完整登记（不得省略或弱化）：
1. **提升腿实跑缺失**：N-2a（提升无凭据，待 CI `windows-latest` 实测确认）、N-2b（提升+绑定+未绑定备用本地账户）、N-3（含正式 Step 7 写入与 `-Status` 回读）、N-4（二次 `-Set` 替换与首写读回）在本机非提升环境中均未实跑；`TestP133AdmissionProofWindows` 因未 opt-in 分类 SKIP，待用户在提升会话按 [run-elevated.ps1](docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/run-elevated.ps1) 执行。
2. **原生故障注入未覆盖**：`CredEnumerateW` API 失败分支及 `Add-Type` 加载失败分支仅做静态 fail-closed 审查，无独立故障注入用例。
3. **信任边界既定残余（案 A 范围）**：① 同用户进程可预植入同名 Generic 凭据（非提升被 Gate 1 拒；提升操作员受信为 P133 既定残余）；② 生产 Go 读取面零改动，不防御同用户绕过 setter 直接写 `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json`；③ `-Clear` 仍无提升门（P133 既定，受 OS 文件权限约束）；④ `CredEnumerateW` 底层堆载入 Generic blob 且 `CredFree` 未清零（XR-1）。
4. **文档勘误与不可达防御分支**：① 停点 1 聊天消息 `type=2` 笔误与 SDK `wincred.h` `CRED_TYPE_GENERIC=1` 勘误；② 写门内两条 witness 交叉核对分支在既有 8 布尔全真校验后为防御性不可达代码；③ R-8 键名对齐维持登记销项 + 前瞻注记（新预检对齐 `COPILOT_MODEL` 或双键并探），`runRoot` 维持不校验登记；④ 冻结 `tmp/P135-S2-REAL-DISPATCH-PILOT/` 对本地 `gofmt -l .` 与 `GOOS=linux go vet ./...` 的字面影响。
5. **待 ⑧/⑨ 完成项**：报告对双语定稿与镜像、证据包最终 `MANIFEST`/`SHA256SUMS`、ADR-072/台账/DEV_PLAN 完成态回写、r3 终态全量 ⑨ 机械验证（含 SELFTEST 849/849 与三作用域 gate）。

---

## 可证伪性说明
- **当前已可证伪（本机非提升）**：删除 Gate 1 或破坏既有前置校验顺序，N-1 精确拒绝断言（[p133RequireSetRefusal](internal/adapters/p133_admission_proof_windows_test.go#L443-L461)、[p133RequireSetRefusalPreservesState](internal/adapters/p133_admission_proof_windows_test.go#L466-L488)）或既有 `refusal-proof` 逐字断言（[p133RequireRefusalProofError](internal/adapters/p133_admission_proof_windows_test.go#L828-L835)）会直接变红。
- **须提升/特定环境才可证伪**：删除 Gate 2 或用户名 `OrdinalIgnoreCase` 校验，需实际命中 N-2a（提升无凭据）或 N-2b（提升+绑定+未跳过备用账户）才会变红；删除 `LegacyGeneric:target=` 前缀归一，仅在目标名实际带该前缀的提升环境才可令 N-3/N-4 变红；删除 M-2 门禁仅在 N-2b/N-4 失败时才可证伪；删除 M-3 首写读回仅在首写静默未落盘时才可证伪；N-4 证明替换结果与零临时残留，不等同于验证掉电/崩溃原子性；删除两条防御性 witness 复检不会单独触发任何现有断言变红。
- **推翻本 `PASS` 结论的条件**：⑨ 在 r3 终态重跑任一机械门禁/测试/完整性校验失败；或 CI `windows-latest` / 用户提升会话实跑中，N-2a、N-2b、N-3、N-4 或正式 Step 7 任一命名断言失败（验收须核对命名子测试日志，不得以包级 `ok` 替代）。
