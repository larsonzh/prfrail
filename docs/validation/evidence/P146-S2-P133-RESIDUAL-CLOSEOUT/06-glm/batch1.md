GLM-BATCH1: PASS

核对依据均为磁盘原文（`git show HEAD` / `git diff` / `Select-String` / SHA256 机械比对）。裁定原文 = `tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/02-stop1/02-stop1-ruling.md`。

## 1. 拒绝串逐字一致性 — PASS

| 项 | 结果 | 证据 |
|---|---|---|
| 提升串三处逐字相等 | PASS | SHA256 同值 `9AB55FB7…024D`：`tools/agent-probe/s2-acl/p116-acl-lib.ps1:115`（Assert-P116Admin）= `Set-P133AdmissionState.ps1:1620` = `:1623` = `internal/adapters/p133_admission_proof_windows_test.go:48`（`p133ElevationRefusal`） |
| 绑定串三处逐字相等（裁定/setter/测试） | PASS | SHA256 同值 `BF26BA9A…FB12`：裁定 `02-stop1-ruling.md:20` = `Set-P133AdmissionState.ps1:1628` = `:1631` = `p133_admission_proof_windows_test.go:49`（`p133CredentialBindingRefusal`） |
| 既有拒绝串守恒 | PASS | setter diff 仅 2 行删除且均为头部注释（`# This script never writes an ACL…credentials.` / `# credentials. It validates…`）；3 个 hunk（`@@1,9` `@@465,105` `@@1606,30`）全部为新增；无任何既有字符串删除/修改 |

## 2. Gate 2 令牌绑定核对（vs 裁定原文） — PASS

| 项 | 结果 | 证据（`Set-P133AdmissionState.ps1`） |
|---|---|---|
| CredEnumerateW 仅枚举、无 CredRead | PASS | `:498` DllImport CredEnumerateW；全文件 grep 无 CredRead 调用；`CredentialBlob` 字段仅存在于结构体布局（`:491-492`），从未被读取/解引用（仅 TargetName/UserName 经 PtrToStringUni，`:559/:564`） |
| CRED_TYPE_GENERIC=1 | PASS | `:515-516` 注释 `wincred.h: CRED_TYPE_GENERIC is 1` + `private const uint CRED_TYPE_GENERIC = 1u;` |
| `LegacyGeneric:target=` 前缀归一（只剥一次、OrdinalIgnoreCase） | PASS | `:576-580` `IsAgentRunnerTarget`：`StartsWith(prefix, OrdinalIgnoreCase)` + `Substring(prefix.Length)` 单次剥除 |
| 目标 `proofrail/agent-runner` OrdinalIgnoreCase 全等 | PASS | `:517` 常量 + `:581` `String.Equals(normalized, AgentRunnerTarget, OrdinalIgnoreCase)`（非逐字等值，符合裁定「不得逐字等值」补充锚） |
| UserName 与 `proof.subjectAccount` OrdinalIgnoreCase 全等 | PASS | `:566` |
| CredFree finally 释放 | PASS | `:568-570` |
| fail-closed 分支 | PASS | `:543-546`（枚举失败/空指针→false）、`:541-543`（空 subjectAccount→false）；调用方 `:1617-1628` 测量 false 或 `witness.managedTokenBound` 非 true → 抛绑定拒绝串（不触碰状态文件） |
| 与裁定逐项对应 | PASS | 裁定 a：Gate 2 受管令牌绑定校验（CredEnumerateW 仅枚举、不读 secret；UserName OrdinalIgnoreCase 相等）+ witness 交叉核对钉；Gate 1 复用 p116-acl-lib Test-P116Elevated（`:1619`）+ 既有提升拒绝串逐字 |

## 3. witness 闭集 — PASS

| 项 | 结果 | 证据 |
|---|---|---|
| 11 字段闭集未变 | PASS | `Set-P133AdmissionState.ps1:1485-1489`：schemaVersion/kind/proofSha256/elevated/managedTokenBound/identityDomainObserved/fourSlotDomainObserved/refusalInjectionsRefused/applyIdempotent/revertZeroDifference/residueZero；`Assert-P133AdmissionWitness`（:1483-1515）不在任何 diff hunk 内 = 与 HEAD 一致 |
| 8 布尔未变 | PASS | `:1501-1504` |
| 写门交叉核对存在且不新增字段 | PASS | `:1622`（`witness.elevated`）、`:1630`（`witness.managedTokenBound`）均引用既有字段；字段表无新增 |

## 4. 测试条件化常量/断言 — PASS

| 项 | 结果 | 证据（`p133_admission_proof_windows_test.go`） |
|---|---|---|
| 首写条件化 | PASS | `:1417 if installAllowed`；成功分支 `:1418-1429`（exit 0/written=true/state 存在）；else `:1430-1440` → `p133RequireSetRefusal(…wantRefusal…)` |
| 二次替换条件化 | PASS | `:1473 if installAllowed`；N-4 成功分支 `:1474-1542`；else `:1543-1546` sentinel 逐字节保持 |
| offset×2 条件化 | PASS | `:1589`（循环 2 例：+14/-14）；成功 `:1590-1605`；else `:1606` → `p133RequireSetRefusal(…wantRefusal…)` |
| 回读随成功分支条件化 | PASS | `:1518-1541`（N-4 成功分支内 -Status 回读 exists/valid/subjectAccount/subjectSid/kind/statePath + `p133EqualLongPath`）；offset 成功分支回读 `:1597-1603`；与方案口径一致 |
| N-1..N-4 断言引用正确常量 | PASS | `:916-919` wantRefusal 派生自 `p133CredentialBindingRefusal`/`p133ElevationRefusal`；`:1440/:1546(preserves)/:1606` 用 wantRefusal；`:1634/:2637` 用 `p133CredentialBindingRefusal` |
| N-2b/N-4 在 Step 7 之前 | PASS | N-2b `:2613`、N-4 `:2640`，Step 7 注释 `:2755` |
| M-2 子测失败阻断 Step 7 | PASS | `:2753-2755` `if !n2bPassed || !n4Passed { t.Fatalf }`；skip（`:2620-2621`）不阻断 |
| M-3 首写读回 | PASS | `:2660-2674`（os.ReadFile + takenAtUtc/identityDomainDigest/fourSlotDomainDigest 落盘核对） |
| L-1 诊断脱敏 | PASS（语义在盘） | `:421-424`、`:439-442`、`:464-465` 注释 + `:457` 失败信息仅输出 `matched=%t, length=%d`、不回显原始输出/结果 map；注：文件内无 "L-1" 字面标签 |

## 5. schema/fixtures 一致性 — PASS

| 项 | 结果 | 证据 |
|---|---|---|
| `schemas/*.json` = 38 | PASS | 实测计数 38 |
| `testdata/contracts/` 递归 = 17 | PASS | 实测计数 17 |
| fixtureCount=157 未改 | PASS | `tools/contracts/contracts.test.js:89` `assert.equal(fixtureCount, 157)`；该文件不在 git status |
| `testdata/contracts/` / `schemas/` / `internal/console/agent_runner_admission_state*.go` 无改动 | PASS | 三者均不在 `git status --porcelain` |

## 6. 边界 — PASS

| 项 | 结果 | 证据 |
|---|---|---|
| 代码改动仅 setter + Go 测试文件 | PASS | 代码文件 numstat：test `494+/87-`、setter `127+/2-`；其余改动为 docs 四对镜像 + REMAINING_SLICES + 未跟踪证据目录（非代码） |
| `p116-acl-lib.ps1` 零改动 | PASS | 不在 git status |
| `schemas/` 零改动 | PASS | 不在 git status |

**FINDINGS：无。** 备注（非缺陷）：① L-1 以语义实现、无字面标签；② 4 处条件化中「回读」按方案口径并入 N-4 成功分支（另新增第 5 处 `:1610` unbound-subject N-2 变体子测，属方案内新增、非漂移）；③ setter 头部注释 2 行删除系配合 Gate 2 措辞更新（“never touches accounts or credentials” 已不再为真），属注释级、不影响任何契约串。