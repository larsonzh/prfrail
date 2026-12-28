TEST: PASS WITH FINDINGS

## Findings（无阻塞项；均为 Low/Info）

| # | 级别 | 位置 | 证据 | 建议 |
|---|---|---|---|---|
| F-1 | Low | `internal/adapters/p133_admission_proof_windows_test.go:1581-1602`（`t.Logf` 在 :1601） | 提升+已绑定分支中，若找不到备用非操作员本地 SAM 账户，`altOK=false` 时只 `t.Logf`，不断言也不 `Skip` → N-2（绑定存在但 subject 不匹配）断言可静默不跑（假绿风险）。本机实测有 6 个非操作员本地 SAM 账户（RID 500/503/501/1004/1026/504），预计提升会话可执行该断言 | 将该 `else` 改为 `t.Skip`/`t.Skipf`（显式分类标注覆盖缺口），避免静默 PASS |
| F-2 | Low | `internal/adapters/p133_admission_proof_windows_test.go:443-460` | `p133RequireSetRefusalPreservesState` 未断言 `ok=false`（对照 `p133RequireSetRefusal` :423-439 有该断言）；其余 exit=1、error 逐字、sentinel 均断言 | 仅一致性，可补 `ok=false` 断言 |
| F-3 | Info | `internal/adapters/p133_admission_proof_windows_test.go:479-506` | 测试文件仍含 `CredReadW`（:486）与 `CredentialBlob` 清零（:500-501），系 HEAD 既有 `p133CredentialPresent`（`git show HEAD` 同有，本次未改）；本片新增 helper 仅用 `CredEnumerateW`（:369-409）。setter 内无 `CredRead` | grep 审核时勿误判；无需改动 |
| F-4 | Info | `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1:1621-1624, 1629-1632` | `Assert-P133AdmissionWitness`（:1483-1513）已强制 8 布尔为 true，故 witness `elevated`/`managedTokenBound` 复检为防御性不可达分支；交叉核对效果仍成立（witness=true 且实测=true，否则拒绝） | 保留无害 |
| F-5 | Info | `internal/adapters/p133_admission_proof_windows_test.go:1557` | 诊断文案由 `run -Set with an accepted offset proof` 改为 `run -Set with an offset proof`；仅 runErr 文案，非拒绝串/断言 | 知悉即可 |
| F-6 | Info / 残余 | `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1:511-548` | Gate 2 只证明"当前用户凭据库存在 target=proofrail/agent-runner 且 UserName=subjectAccount"；同用户任意进程可用 cmdkey/CredWriteW 预先植入同名凭据（无需提升），且 UAC split token 共享同一凭据库。**非提升调用方仍被 Gate 1 拒绝**；提升者本已受信（P133 既定残余）。详见 §5 | 在报告 §7/台账将"凭据库同用户可预植入"登记为残余；不做代码改动 |

---

## 1. setter Gate 实现核对（磁盘实测）

### 1.1 位置与顺序
- 既有校验全部在 Gate 之前：`Read-P133WitnessDocument` :1565 → `Assert-P133AdmissionProof` :1568 → `proofSha256` 绑定 :1571 → 祖先重解析链 :1578 → 父目录存在 :1584 → 链复核 :1586 → 父目录最终路径 :1587 → 状态路径非常规文件 :1590 → 待写字节重校验 :1607-1608 → **Gate :1618-1632** → `Initialize-P133PathBinding` :1633 → `WriteStateAtomically` :1634。
- `-Clear`/`-Status` 未改：程序化对比 HEAD 与磁盘的 `-Clear` 块（1380 字符）与 `-Status` 块（1831 字符），`-ceq` 比较均 **True**；setter diff 仅 3 个 hunk（旧 :3 注释、旧 :465 插 helper、旧 :1507 插 Gate）。

### 1.2 Gate 1（提升校验）
- :1618 `$elevatedMeasured = Test-P116Elevated`；非提升抛串 :1620（及 witness 复检 :1623）。
- 拒绝串逐字比对：setter :1620/:1623 = `p116-acl-lib.ps1:115`（`Assert-P116Admin`）= 测试常量 `p133_admission_proof_windows_test.go:48`，三处完全一致。
- 运行实证：契约测试日志 `elevated=false` 即 PS 5.1 下 `Test-P116Elevated` 实测返回 false（走 Gate 1 拒绝）。

### 1.3 Gate 2（受管令牌绑定）
- helper `Initialize-P133CredentialBinding` 定义 :477-565（注释 :468 起）。
- `CredEnumerateW` 声明 :501、调用 :517（filter=NULL、flags=0）；仅枚举，**无任何 `CredRead`**；`CredentialBlobSize`/`CredentialBlob` 只出现在结构体布局字段 :491-492（为保持 `UserName` 偏移所必需，未解引用/未读取/未拷贝）。
- `CRED_TYPE_GENERIC` 正确性（独立核实 SDK）：`C:\Program Files (x86)\Windows Kits\10\Include\10.0.26100.0\um\wincred.h:442` `#define CRED_TYPE_GENERIC 1`，:443 `#define CRED_TYPE_DOMAIN_PASSWORD 2`。**② 的勘误正确**（type=2 是 DOMAIN_PASSWORD；代码 :507 用 `1u` 且 :506 注释准确）。同时核对了 `CREDENTIALW` 结构（wincred.h）字段顺序与 C# `CREDENTIAL_RECORD` 一致（FILETIME 拆 Low/High；x64=80 字节/x86=52 字节，对齐一致）。
- targetName：前缀归一 :553-559（`StartsWith("LegacyGeneric:target=", OrdinalIgnoreCase)` 后 `Substring`，只剥一次）；目标等值 `String.Equals(..., "proofrail/agent-runner", OrdinalIgnoreCase)` :558。
- UserName：:541 `String.Equals(userName, subjectAccount, OrdinalIgnoreCase)`。
- `CredFree`：:547 在 `finally` 中释放；枚举失败/无凭据/空指针均 fail-closed 返回 false（:517-519）。
- 新拒绝串：:1628/:1631 = `the admission proof subjectAccount is not bound to the proofrail/agent-runner credential`，与裁定原文及测试常量 :49 逐字一致。
- **PS 5.1 独立探针**（提取 helper 原文在 `powershell.exe` 5.1 下执行，不打印用户名/秘密）：
  ```
  ADD-TYPE-OK
  bound-bare=True bound-upper=True trailing-space=False absent=False empty=False
  EXIT=0
  ```
  （正例用裁定记载账户名；大小写变体 True 证 OrdinalIgnoreCase；尾随空格/不存在/空串 False 证无宽松归一。也证明该 C# 块在 PS 5.1 Add-Type 可编译——非提升测试因 Gate 1 先拒绝而覆盖不到此编译路径。）

### 1.4 witness 交叉核对与 11 字段闭集
- 交叉核对块存在：:1621-1624（elevated）、:1629-1632（managedTokenBound）。
- 闭集 11 字段 :1485-1490 未变（`git diff` 无该区 hunk）。

### 1.5 既有拒绝串逐字守恒
- `git diff HEAD --numstat`：setter **+127 / -2**；2 行删除均为文件头注释（旧 :3-4），**零代码/字符串删除或修改**，既有拒绝串全部原样。
- 既有失败用例触发顺序仍在 Gate 之前：非提升实测中 `p133RequireRefusalProofError` 期望的逐字拒绝串 `a refusal proof is refusal evidence only; it can never be installed as admission state` 断言通过（若 Gate 1 提前，会变成提升拒绝串而变红）。

---

## 2. 测试文件核对

### 2.1 既有失败用例断言与 HEAD 一致性
- 核对方法：`git diff HEAD` 中全部删除行与新增行机械比对。
- 结果：删除的非注释非空行 82 条；**78 条逐字在新增行中原样重现**；8 条未逐字重现，逐条核对均为重构/变量改名/诊断文案：
  1. `accountName, accountSID, ok := ...` → `subjectAccount, subjectSID, subjectOK := ...`（witness hash mismatch fixture 优先取绑定账户，语义不变）
  2. `if !ok {` → `if !subjectOK {`
  3. `SubjectAccount: accountName` → `SubjectAccount: subjectAccount`
  4. `SubjectSid: strings.ToLower(accountSID)` → `...subjectSID`
  5. `code, statusOutput, runErr := p133RunAdmissionStateStatus` → `statusCode, statusOutput, statusErr :=`（:1479）
  6. `if runErr != nil || code != 0` → `statusErr/statusCode`
  7. `t.Fatalf("-Status ... ", code, runErr, ...)` → `statusCode, statusErr`（**文案逐字不变**）
  8. offset runErr 诊断去掉 "accepted"（见 F-5）
- **无任何既有失败用例期望拒绝串被改动**；无新增 `t.Skip`（磁盘 10 处 = HEAD 10 处）；diff hunk 最远旧行 1372，`TestP133AdmissionWitnessForDigestWindows`（新 :837）与 `TestP133AdmissionProofWindows`（新 :1975）未被触碰。

### 2.2 4 处成功子例条件化
- 门判定 :884-891：`elevated := identityTestHasElevatedAdmin(t)`；`boundAccount/boundSID/boundOK := p133CredentialBoundLocalAccountSubject(t)`；`installAllowed := elevated && boundOK`；`wantRefusal` 非提升=提升拒绝串（:889），提升=绑定拒绝串（:887）；日志 :891。
- 条件化落点（`if installAllowed`）：:1388（首次 -Set 成功，N-3）、:1444（二次 -Set 替换 + `-Status` 回读 :1479-1502，N-4）、:1560（±14:00 offset ×2）、:1581（新增：提升+绑定下用 unbound 本地账户测 N-2 绑定拒绝，:1599）。
- 非提升分支：首次 -Set → `p133RequireSetRefusal` :1404（exit 1、error 逐字、ok=false、状态不存在）；二次 -Set → 写 sentinel 后 `p133RequireSetRefusalPreservesState` :1514（exit 1、error 逐字、sentinel 逐字节不变）；offset ×2 → `p133RequireSetRefusal` :1577（exit 1、error 逐字、状态不存在）。
- 提升+无凭据分支：同一断言结构，`wantRefusal = p133CredentialBindingRefusal`，3 处均为精确拒绝、无跳过。
- 实际运行日志：
  ```
  p133_admission_proof_windows_test.go:891: P146 admission write gate: elevated=false credentialBound=true installAllowed=false
  ```
  即本机走**非提升 N-1 分支**并全部断言通过（exit 0）。

### 2.3 新 helper 不泄漏 secret/用户名
- `p133LocalAccountSubjectMatching` :265（参数经环境变量传入 PowerShell，避免拼接注入）、`p133LocalAccountSubjectByName` :331、`p133CredentialUTF16PtrToString` :347、`p133AgentRunnerCredentialUser` :369（只读 `Type`/`TargetName`/`UserName`，不碰 `CredentialBlob`；`:341-366` 注释明确不日志用户名）、`p133CredentialBoundLocalAccountSubject` :411、`p133RequireSetRefusal` :423、`p133RequireSetRefusalPreservesState` :443。
- 所有 `t.Logf`：:891 只打印 3 个 bool；:1601 只打印固定说明。失败信息只含 setter 的单行 JSON（error 串）或断言值，不含凭据内容/secret。

### 2.4 两个未改测试
- `TestP133AdmissionWitnessForDigestWindows` :837 与 `TestP133AdmissionProofWindows` :1975 无 diff hunk；skip 条件原样（:1977 opt-in、:1980 提升、:1991 凭据缺失）。

---

## 3. 独立运行验证（实测）

| 命令 | 结果 |
|---|---|
| `go build ./...` | **exit 0**，6.8s |
| `go vet ./...` | **exit 0**，4.9s |
| `go test ./internal/adapters -run 'TestP133Admission(WitnessForDigestWindows\|StateScriptContractWindows)' -count=1 -v -timeout 20m` | **exit 0**，`ok github.com/larsonzh/prfrail/internal/adapters 287.028s`；顶层 **2 PASS / 0 FAIL / 0 SKIP**；关键日志：`P146 admission write gate: elevated=false credentialBound=true installAllowed=false` |
| `go test ./internal/adapters -run TestP133AdmissionProofWindows -count=1 -v` | **exit 0**；`--- SKIP: TestP133AdmissionProofWindows`（:1977 需 `PROOFRAIL_P133_ELEVATED_ADMISSION=1`，提升腿按设计跳过） |
| `gofmt -l internal/adapters/p133_admission_proof_windows_test.go` | **空输出** |
| 编码 setter | 首字节 `EF BB BF`，CR=0，LF=1727（UTF-8 BOM + LF） |
| 编码 Go 测试 | 首字节 `2F 2F 67`，CR=0，LF=2627（无 BOM + LF） |
| PS 5.1 `Parser::ParseFile`（PSVersion 5.1.26100.9711） | `Set-P133AdmissionState.ps1: parseErrors=0`；`p116-acl-lib.ps1: parseErrors=0` |
| PS 5.1 Gate 2 helper 独立探针 | `ADD-TYPE-OK`；`bound-bare=True bound-upper=True trailing-space=False absent=False empty=False`，exit 0 |

---

## 4. 边界守恒核对

- `git diff --name-only -- tools internal` → 仅：`internal/adapters/p133_admission_proof_windows_test.go`、`tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1`（代码改动仅两个允许文件；其余 6 个 modified 均为 `docs/*.md`，另 `docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/` 为步骤 0 起既有未跟踪目录）。
- `p116-acl-lib.ps1`：diff 0；disk SHA256 `bae55a51ed32ca8a968d906bc1507ba520cfd07caacdedf58390d70f0be29c75` == HEAD。
- `internal/console/**`、`schemas/**`、`testdata/contracts/**`、`tools/gates/**`：`git diff --name-only` 均为 **0**。
- P133 冻结件：`docs/validation/p133-s2-byok-acl-admission.md` SHA256 `ab7c79d5…` == HEAD；`_EN.md` `d16e3b90…` == HEAD；证据目录 `P133-S2-BYOK-ACL-ADMISSION/` 逐文件 `git hash-object` 对比 HEAD 树：**125/125 文件一致，0 缺失，0 差异**。
- `CredRead`/`CredentialBlob`：setter 无 `CredRead`（仅 `CredentialBlob` 结构字段 :491-492）；测试新增行中仅注释/结构字段，新 helper 仅 `CredEnumerateW`（既有 `p133CredentialPresent` 的 `CredReadW` 为 HEAD 原样，见 F-3）。

---

## 5. 残余/风险与对抗性分析

1. **CI「提升但无凭据」分支（`elevated && !boundOK`）**：`wantRefusal = p133CredentialBindingRefusal`；:1404/:1577 `p133RequireSetRefusal` 断言 exit 1 + error 逐字 + ok=false + 状态不存在，:1514 `p133RequireSetRefusalPreservesState` 断言 exit 1 + error 逐字 + sentinel 不变。**是精确拒绝，不跳过、不假绿**（代码层确认；本机无法实测提升条件）。
2. **N-3/N-4 本机未跑**：属实且已如实标注 **UNCOVERED**（本次 gate 日志 `elevated=false credentialBound=true installAllowed=false`；提升腿 `TestP133AdmissionProofWindows` 因无 opt-in SKIP）。需用户在提升会话执行（按停点 1 裁定 d）。
3. **`t.Logf` 备用账户分支假绿风险**：存在（F-1）；本机有 6 个非操作员本地 SAM 账户，提升会话预计可命中断言，但精简镜像可能静默跳过。
4. **Gate 2 对抗性分析**：
   - **前缀/大小写/子串**：仅剥离一次 `LegacyGeneric:target=`（OrdinalIgnoreCase），随后 `String.Equals` 全等（OrdinalIgnoreCase）比对 `proofrail/agent-runner`；`Xproofrail/agent-runner`、`proofrail/agent-runner-x`、双前缀、尾随空格均不匹配；大小写变体按裁定属有意接受。**未发现前缀/大小写绕过**。
   - **UserName 匹配**：精确 OrdinalIgnoreCase（不 trim、不去域前缀）；`pfrail-agent ` / `DOMAIN\pfrail-agent` 均不匹配（PS 探针实证 trailing-space=False）。proof.subjectAccount 还须先通过 `Resolve-P116SubjectSid` + `Get-LocalUser -SID` 本地账户校验且≠操作员，故不能借无效/域账户绕过。
   - **伪造凭据**：任何同用户进程可 `cmdkey /add:proofrail/agent-runner /user:<其他本地账户>` 植入同名 generic 凭据（非提升可做），Gate 2 仅"存在性+UserName 绑定"，无法区分真假凭据；且同用户 UAC 分裂令牌共享同一凭据库。**但非提升调用方仍被 Gate 1（TokenElevation）硬拒**；提升操作员本已受信（P133 既定残余"提升 operator 可自证自写"）。建议作为残余登记（F-6），不改代码。
   - **Gate 1 健壮性**：用 `Test-P116Elevated`（`OpenProcessToken` + `GetTokenInformation(20)`），不受 UAC deny-only Administrators SID 误导；PS 5.1 非提升实测返回 false。

---

## 6. 覆盖矩阵

| 编号 | 断言/测试 | 类型 | 本机实测 |
|---|---|---|---|
| N-1 | 非提升 `-Set` 拒绝：exit 1 + 提升拒绝串逐字 + 状态不存在（:1404/:1577）+ sentinel 不变（:1514） | 反例/伪造防护 | **已执行，PASS**（`elevated=false`） |
| N-2a | 提升+无凭据：exit 1 + 绑定拒绝串逐字 + 状态/sentinel 不变（:1404/:1514/:1577） | 反例 | **不可测（本机非提升）** — 代码核对成立，UNCOVERED |
| N-2b | 提升+已绑定+另一本地账户 subject：绑定拒绝串逐字（:1581-1602） | 反例 | **不可测（本机非提升）** — UNCOVERED；无备用账户时有 F-1 假绿风险 |
| N-3 | 提升+已绑定：首次 `-Set` 成功、written=true、状态存在（:1388-1403） | 正例 | **不可测（本机非提升）** — UNCOVERED |
| N-4 | 提升+已绑定：二次 `-Set` 替换、无 tmp 残留、值=第二 proof、`-Status` 回读（:1444-1502） | 正例/边界 | **不可测（本机非提升）** — UNCOVERED |
| 既有一族 | 全部既有失败用例（refusal-proof/时间/闭集/junction/槽关系等） | 反例/边界/并发 | **已执行，PASS**（exit 0；期望串逐字未改） |
| `TestP133AdmissionWitnessForDigestWindows` | digest 参数钉 + 8 布尔 | 正例 | **已执行，PASS** |
| `TestP133AdmissionProofWindows` 提升腿 | 真实 ACL/凭据/安装 | 正例/端到端 | **本机 SKIP（opt-in+提升），UNCOVERED**（用户提升会话） |

> 本次 ③ 全程只读核对与独立执行，未修改任何产品/测试/文档文件；仓库 `git status --porcelain` 与进入时一致（临时探测文件位于 %TEMP% 且已删除）。

TEST: DONE
