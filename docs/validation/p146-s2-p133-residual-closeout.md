# P146 报告：S2-P133-RESIDUAL-CLOSEOUT（P133 残余收口 · 安全域实现 + 收口混合 · M · 中高风险 · 停于 ⑩ 报授权）

- 切片：P146；日期：2026-12-28；类型：安全域实现 + 收口混合；规模：M；风险：中高风险；分级 `[SLICE]`；探针 0。
- 基线：`HEAD = origin/main = b9ad6658c864de887225e1dd1d37ddbb224fb988`（短 `b9ad665`）；准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.100 不变（2026-12-27）。
- 报告对：本件（CN 权威）与 `docs/validation/p146-s2-p133-residual-closeout_EN.md`（EN 镜像，逐行同形）。
- 证据包：`docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/`（`MANIFEST.md` + `SHA256SUMS.txt`；⑧b 定稿重算）。

## 1 结论摘要

- 结论形态：**R-1 案 A 落地**（PS 侧写入门：Gate 1 提升校验 + Gate 2 受管令牌绑定校验 + witness 交叉核对钉；既有拒绝串逐字守恒；4 处非提升成功子例条件化 + 新增 N-1..N-4 伪造防护断言）；R-8 维持并登记销项；`runRoot` 维持不校验并登记；生产 Go 读取面、`p116-acl-lib.ps1`、`schemas/` 零改动。
- 审查链摘要：⑤ r1 `PRE-REVIEW: PASS`；③ r1 `TEST: PASS WITH FINDINGS`（F-1/F-2 由 fix1 闭合，F-6 残余登记）；⑥ r1 `INDEPENDENT SCAN: PASS`（0 发现）；盲审 `BLIND REVIEW: PASS`（0 Medium+）；⑦ Sol r1 `FINAL REVIEW: FINDINGS`（M-1/L-1）→ ② fix2 → r2 `RE-REVIEW: FINDINGS`（M-2/M-3/L-1 尾项）→ ② fix3 → r3 `RE-REVIEW: PASS`；Neon `CROSS-REVIEW: PASS`（0 Medium+；XR-1..XR-3 Low、XI-1..XI-3 Info）；GLM batch1/2/3 均 PASS（`GLM-BATCH1: PASS` / `GLM-BATCH2: PASS` / `GLM-BATCH3: PASS`；batch2 1 Low 已对齐闭合、batch3 1 Low 记录在案）。
- 计费与偏离：R = 0、D = 0（起跑基线，无已登记 R/D）；探针 0；环境 Windows 本机、无 VM、无代理。
- 终态与停点：⑨ 终态复验与 ⑧b 定稿完成；三作用域 `TOTAL_FAIL=0`；停于 ⑩ 报「N commit + N push」同轮授权（主提交 + §11.2 回填 + 台账补记，仅 origin SSH、绝不 gitee）；本阶段未提交未推送。

## 2 停点 1 裁定（用户 2026-12-28）

- a–e 五项**全采**；R-1 = **案 A**（仅 PS 侧写入门）；Gate 2 的 targetName 匹配以 `LegacyGeneric:target=` 前缀归一为**硬锚**（前缀只剥一次 + OrdinalIgnoreCase 匹配 `proofrail/agent-runner`）；新增受管绑定拒绝串 `the admission proof subjectAccount is not bound to the proofrail/agent-runner credential`；witness 交叉核对钉 + 11 字段闭集不变；4 处非提升 `-Set` 成功子例条件化 + 新增 N-1..N-4；生产 Go 读取面 / `p116-acl-lib.ps1` / `schemas/` 零改动。
- R-8 与 runRoot：**R-8 维持并登记销项**（不改冻结件 / 准则 / 生产；落点 ADR-072 + 报告 §7 + 台账 + 前瞻注记）；`runRoot` 维持不校验并登记。
- ⑦ 与盲审：⑦ 预设维持 Sol Max 1 终审 + 2 复审（第 2 次收窄）+ Neon Extra High 交叉 1——**低于 M 档行 1+4 字面**、系用户 2026-12-28 裁定（预算背景 = Copilot Max 已用 99% + 额外 0%）、不得作先例，按 OB-37 元规则由 ADR-072 独立登记；盲审 §7.7 判定 = 命中「身份」触发词 ⇒ **必抽 1**（⑦ 前、不附清单、另计 +1、Codex 常规档）。
- 转录：`docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/02-stop1/02-stop1-ruling.md`。

## 3 实现与落实

- Gate 1：复用 `p116-acl-lib.ps1:94` `Test-P116Elevated`（TokenElevation）；非提升输出既有拒绝串逐字（`P116 requires an elevated administrator token (TokenElevation); run this script from an elevated session`），exit 1，状态不创建、既有状态不改写。
- Gate 2：setter 内新增 `P133.CredentialBinding`（`CredEnumerateW` 仅枚举、不读 secret；`CRED_TYPE_GENERIC=1`——裁定聊天消息 `type=2` 系笔误、SDK `wincred.h` `CRED_TYPE_GENERIC=1`；`LegacyGeneric:target=` 前缀归一只剥一次 + `OrdinalIgnoreCase` 匹配 `proofrail/agent-runner`；`UserName` 与 `proof.subjectAccount` `OrdinalIgnoreCase` 相等）；不满足输出新拒绝串 `the admission proof subjectAccount is not bound to the proofrail/agent-runner credential`。
- witness 交叉核对钉：写门内 `witness.elevated` / `witness.managedTokenBound` 与 Gate 1 / Gate 2 实测事实交叉核对；11 字段闭集与 8 布尔显式真不变；两条复检相对既有闭集校验为防御性不可达分支，保留。
- 测试条件化与 N-1..N-4：`p133_admission_proof_windows_test.go` 4 处非提升 `-Set` 成功子例条件化（首写、二次替换、±14:00 offset ×2、成功后 `-Status` 回读）；N-1 非提升精确拒绝（`p133RequireSetRefusal` / `p133RequireSetRefusalPreservesState`）；N-2a 提升无凭据绑定拒绝；N-2b 提升+绑定+未绑定本地账户；N-3 提升+绑定正向（含正式 Step 7）；N-4 临时状态二次 `-Set` 替换 + 首写读回 + 零临时残留。
- 整改闭合：③ F-1/F-2 由 fix1 闭合；⑦ r1 M-1（冻结提升入口漏跑 N-2b/N-4）与 L-1（失败诊断脱敏）由 fix2 整改；⑦ r2 M-2（子测试失败仍安装正式状态）与 M-3（N-4 未证明二次写入替换）与 L-1 尾项（sentinel 读取错误脱敏）由 fix3 闭合；r3 判 `RE-REVIEW: PASS`。
- 零改动：生产 Go 读取面（`internal/console/agent_runner_admission_state*.go`、`agent_runner_identity_selection.go`）、`p116-acl-lib.ps1`、`schemas/`、`testdata/contracts/` 零 diff；代码改动仅 `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1`（`+127/-2`）与 `internal/adapters/p133_admission_proof_windows_test.go`（`+494/-87`）。
- R-8：维持并登记销项（`COPILOT_MODEL` 生产注入 vs `COPILOT_PROVIDER_MODEL` 冻结预检口径的角色差异、父 env 均被 spawn 白名单隔离、无运行时影响）；前瞻注记：未来新 BYOK 预检证据包对齐 `COPILOT_MODEL` 或双键并探。
- runRoot：维持不校验并登记（C1 卷前提走 kernel32 探针），不新写校验。

## 4 验证与机械读数

- ③ 事实核对：`TEST: PASS WITH FINDINGS`；F-1（N-2b 无备用账户时仅 `t.Logf` 假绿风险）与 F-2（sentinel 拒绝 helper 未断言 `ok=false`）已由 fix1 闭合；F-6（同用户可预植入同名凭据）登记为残余；F-3/F-4/F-5 为 Info 记录。
- ⑤ 预审：`PRE-REVIEW: PASS`（0 Medium+；L-1..L-4 与 I-1..I-6 登记）；⑥ 独立扫描：`INDEPENDENT SCAN: PASS`（0 发现）；盲审：`BLIND REVIEW: PASS`（0 Medium+）。
- ⑦ 链：Sol r1 `FINAL REVIEW: FINDINGS`（M-1/L-1）→ fix2 → r2 `RE-REVIEW: FINDINGS`（M-2/M-3/L-1 尾项）→ fix3 → r3 `RE-REVIEW: PASS`（额度 1 终审 + 2 复审用尽）；Neon `CROSS-REVIEW: PASS`（0 Medium+；XR-1..XR-3 Low、XI-1..XI-3 Info）；GLM batch1/2/3 均 PASS（`GLM-BATCH1: PASS` / `GLM-BATCH2: PASS` / `GLM-BATCH3: PASS`；batch2 1 Low 已对齐闭合、batch3 1 Low 记录在案）。
- ④ 机械读数（fix1 前后中间态，历史注记，已被 ⑨ 终态覆盖）：`gofmt -l .` 仅列冻结 `tmp/P135-S2-REAL-DISPATCH-PILOT` 两文件；`go build ./...` / `go vet ./...` / `go vet -tags c6slot ./internal/console ./internal/adapters` exit 0；`GOOS=linux go vet ./internal/...` exit 0（范围为 `./internal/...`，因冻结 tmp probe）；`tools/contracts npm test` 4/4（fixtureCount 157）；`go test -count=1 ./...` 15 个包 ok / 0 FAIL；gate-tree `changed=21`、`TOTAL_FAIL=0`；integrity：保护面基线 MATCH、P133 冻结文件数 125 差异 0、schemas 38、fixtures 17、编码 violations 0、本片 gofmt 空。
- ⑨ 终态实测读数（r3 磁盘态，落盘 `05-gates/`）：SELFTEST `SELFTEST: PASS 849/849`（90.5s，`selftest-final.txt`）；`gofmt -l .` 仅列冻结 `tmp/P135-S2-REAL-DISPATCH-PILOT/{gen,probe}/main.go`，本片 Go 文件空（`gofmt-final.txt` / `gofmt-slice-final.txt`）；`go build ./...` exit 0（7.3s）、`go vet ./...` exit 0（5.9s）、`GOOS=linux go vet ./internal/...` exit 0（0.8s；对向范围 `./internal/...`，因冻结 tmp probe 在 linux 下 `syscall.NewLazyDLL` 不可编译，`GOOS=linux go vet ./...` 失败边界照实登记）、`go vet -tags c6slot ./internal/console ./internal/adapters` exit 0（0.7s）（`build-final.txt` / `vet-final.txt` / `vet-linux-final.txt` / `vet-c6slot-final.txt`）；`go test -count=1 ./...` exit 0（344.0s）：15 个包 `ok`、0 个 `FAIL`（adapters 337.050s / console 34.750s / tickets 9.272s；`test-default-all-final.txt`）；P133 定向（`go test ./internal/adapters -run 'TestP133Admission(WitnessForDigestWindows|StateScriptContractWindows|ProofWindows)' -count=1 -v -timeout 20m`，464.1s）顶层 PASS 2 / SKIP 1 / FAIL 0（`TestP133AdmissionWitnessForDigestWindows` PASS、`TestP133AdmissionStateScriptContractWindows` PASS 458.91s、`TestP133AdmissionProofWindows` SKIP 为 opt-in 提升腿；日志含 `P146 admission write gate: elevated=false credentialBound=true installAllowed=false`；`test-p133-verbose-final.txt`）；`go test -tags c6slot ./internal/console ./internal/adapters -count=1 -timeout 25m` exit 0（439.2s：console 47.182s ok / adapters 427.259s ok；`test-c6slot-final.txt`）；契约测试 `npm --prefix tools/contracts test` tests 4 / pass 4 / fail 0（fixtureCount 157，`contracts-final.txt`）；编码 `scanned=92 violations=0`（`encoding-final.txt`）；保护面 6 件全 OK、`PROTECTED_BASELINE_MATCH=true`（`protected-paths-final.txt`），`hash-baseline-final.txt`：`tools_gates_baseline=101 current=101 diffs=0`、`TOOLS_GATES_UNCHANGED=true`、zero-change 全 OK、`schemas_json=38`、`testdata_contracts_files=17`；`p133-frozen-final.txt`：报告对 SHA256 恒等（`ab7c79d5...` / `d16e3b90...`）、`P133_EVIDENCE_HEAD_FILES=125 ON_DISK=125 DIFFS=0`；`tmp-p135-final.txt`：`files=72 aggregate_sha256=3709baee...`；报告镜像核对（CN/EN 等行数、标题逐行同位、加粗 / 竖线 / 空行 / 反引号计数相等、`artifacts` 与 `sixstage` 围栏逐字节相同）；PS 5.1 parser `parseErrors=0`（`ps-parser-final.txt`）；回执审计 `18` 份、六字段缺失 0（`dispatch-receipt-audit.txt`）；三作用域终稿 `gate-final-{tree,index,ci}.txt`：tree / index `changed=92`、ci `changed=2`（本地默认 `HEAD^..HEAD`=`a9af82e`），均 `TOTAL_FAIL=0`、G2 0 命中、G4b `unknown=[]`、G6-4 PASS、G7-a..g PASS、G8-a/b/d PASS、G5(d) 92 paths declared、G5(f) index hygiene PASS。
- P133 冻结报告对与证据包：文件数 125、差异 0（SHA256 恒等）。

## 5 边界与零改动证明

- 门表 / CONTRACTS / 准则 v1.100：CN / EN 镜像 SHA256 与 00-step0 基线恒等（`04-integration/integrity.txt` 记录 `PROTECTED_BASELINE_MATCH=true`；门表 `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc` / `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a`，CONTRACTS `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` / `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`，准则 `bb13a76266d238f665449613bba8f6751516b56c8cbc16402e7995722429caf8` / `61a73a6544db18e26ba2fb7c4823cf63d7a3b3eeea22951f7dc1dea64548e556`）。
- schemas 38 / `testdata/contracts` 17 / `tools/gates/**` 判据本体 101 项：零改动（`04-integration/integrity.txt` 记录 `SCHEMAS_JSON=38`、`TESTDATA_CONTRACTS_FILES=17`；`tools/gates/**` 判据本体 SHA256 清单登记于 `00-step0/tools-gates-baseline-sha256.txt`，改后比对见 `hash-baseline-final.txt`：`tools_gates_baseline=101 current=101 diffs=0`、`TOOLS_GATES_UNCHANGED=true`）。
- 代码改动仅 2 文件：`tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1`（`+127/-2`，UTF-8 BOM + LF，PS 5.1 Parser 0 错误）与 `internal/adapters/p133_admission_proof_windows_test.go`（`+494/-87`，无 BOM + LF）；`p116-acl-lib.ps1` SHA256 恒等，diff 0。
- P133 冻结报告对与证据包：文件数 125、差异 0（逐文件 `git hash-object` 对 HEAD 树，`P133_EVIDENCE_FILES=125 DIFFS=0`）。
- 其他零改动：v122 及更早快照、P125–P145 报告对与证据包、`.github`（含 copilot-instructions）、`sessbridge`、`tmp/P135-S2-REAL-DISPATCH-PILOT` 冻结工作集、`docs/CONTRACTS{,_EN}.md`、`docs/INSTALLATION{,_EN}.md`、`docs/OPERATIONS{,_EN}.md`、`docs/SECURITY{,_EN}.md`、`cmd/**`。

## 6 审查链记录

### 6.1 审查链表

| 环节 | 角色 | 载体模型 | 额度 | 结果 |
|---|---|---|---|---|
| ① 方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 1/1 | 方案书完成（推荐案 A） |
| ② 实现 r1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 1 | 案 A 落地：setter 写入门 + 测试条件化 + N-1..N-4 |
| ② fix1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 1 | 闭合 ③ F-1 / F-2 |
| ② fix2 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 1 | 闭合 ⑦ r1 M-1 / L-1 |
| ② fix3 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 1 | 闭合 ⑦ r2 M-2 / M-3 / L-1 尾项 |
| ③ 事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | 1 | `TEST: PASS WITH FINDINGS`（F-1/F-2 由 fix1 闭合，F-6 残余登记） |
| ⑤ 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 1 | `PRE-REVIEW: PASS`（0 Medium+；L-1..L-4 / I-1..I-6） |
| ⑥ 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: PASS`（0 发现） |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` | 必抽 1 | `BLIND REVIEW: PASS`（0 Medium+） |
| ⑦ Sol 终审 r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | 1 | `FINAL REVIEW: FINDINGS`（M-1 / L-1） |
| ⑦ Sol 复审 r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | 1 | `RE-REVIEW: FINDINGS`（M-2 / M-3 / L-1 尾项） |
| ⑦ Sol 复审 r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | 1 | `RE-REVIEW: PASS`（复审额度 2/2 用尽） |
| ⑦ Neon 交叉 | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: PASS`（0 Medium+；XR-1..XR-3 Low、XI-1..XI-3 Info） |
| GLM batch1 | deep-reasoner | `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH1: PASS`（0 findings） |
| GLM batch2 | deep-reasoner | `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH2: PASS`（0 Critical / 0 Medium / 1 Low GLM-1 + 3 Info） |
| GLM batch3 | deep-reasoner | `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH3: PASS`（0 Critical / 0 Medium / 1 Low F-1 + 4 Info） |
| ⑧a 文档初稿与归档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 1 | 报告对初稿 + 证据包归档 |
| ⑧b 文档定稿 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 1 | 报告对定稿 + 台账 / DEV_PLAN / ADR 完成态 + 证据包终稿 |
| ⑨ 终态复验 | 主控（控制员） | — | — | 三作用域 + r3 终态全量 + SELFTEST + 编码 + 基线对照（`05-gates/`） |

### 6.2 ⑥ r1 逐字转录（sixstage 围栏，原文不改写）

以下为 `04-reviews/06-independent-scan-r1.md` 自 `## Section A` 至末行 `INDEPENDENT SCAN: PASS` 的逐字转录（原文不改写）。

```sixstage
## Section A
INDEPENDENT SCAN: PASS
范围：P146 切片磁盘原文、② 实现 diff、⑤ 预审、③ 事实核对、④ 机械读数及指定磁盘现状。

## Section B
(no findings)

## Section C
- 现场 diff 与 [05-code.diff](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/05-code.diff#L1) SHA256 完全一致；代码改动仅 setter 与 Windows 测试文件。
- 写门位于既有校验后、原子写前：[Set-P133AdmissionState.ps1](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1618)，原子写于 [第 1634 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1634)。
- Gate 1 复用 [Test-P116Elevated](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L94)，拒绝串守恒于 [第 113 行](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L113)。
- Gate 2 仅枚举，通用凭据类型为 1、前缀归一和目标/用户名比较均为 OrdinalIgnoreCase，最终由 [CredFree](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L547) 释放：[第 477 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L477)、[第 517 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L517)、[第 527 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L527)、[第 541 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L541)、[第 551 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L551)。
- witness 11 字段闭集未变：[第 1483 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1483)；交叉复核位于 [第 1621 行](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1621)。
- 测试分支及 N-1..N-4 锚点：[p133_admission_proof_windows_test.go](internal/adapters/p133_admission_proof_windows_test.go#L880)、[N-2b 隔离行](internal/adapters/p133_admission_proof_windows_test.go#L1593)、[提升腿 Skip 行](internal/adapters/p133_admission_proof_windows_test.go#L1984)。
- [P116 lib](tools/agent-probe/s2-acl/p116-acl-lib.ps1)、生产读取面、schemas、contracts fixtures、tools/gates、P133 冻结件均无 diff；R-8 键名和 runRoot 均未产生新校验。
- ④ 的 build、vet、Linux vet、contracts、gate-tree、integrity、PS parser 均可读为零失败；重新执行全量 Go 测试、聚焦 P133 测试和 c6slot 测试均通过。
- ③ r1 中 F-1/F-2 的状态已随磁盘修复转变：现行代码使用 [N-2b `t.Skipf`](internal/adapters/p133_admission_proof_windows_test.go#L1593) 和 [sentinel 分支 `ok=false`](internal/adapters/p133_admission_proof_windows_test.go#L452)，不再对应磁盘原文中的旧问题。

## Section D
- 删除 Gate 1：非提升有效 proof/witness 的 N-1 分支会由拒绝变为成功，相关 [精确拒绝断言](internal/adapters/p133_admission_proof_windows_test.go#L423) 会变红。
- 删除 Gate 2：提升但无凭据及不同 subject 的 N-2/N-2b 会红；现有状态不再保留拒绝语义。
- 删除 `LegacyGeneric:target=` 前缀归一：本机目标前缀形态下的提升正向 N-3/N-4 会红。
- 删除 UserName 与 subjectAccount 的 OrdinalIgnoreCase 比较：N-2b 错主体断言会红。
- 删除 witness 债务复核：已有 witness 全 true 校验与 Gate 1/2 合取后可独立捕获部分事实不一致；守卫删除本身无独立断言可单独变红。
- 删除 11 字段闭集校验：缺失、额外字段及未知 witness 字段的既有反例会变红。
- 删除 sentinel 分支的 `ok=false` 断言：带 sentinel 的拒绝可以返回 exit=1、逐字 error 且状态不变，仍漏验错误对象的 ok 字段，不会被该守卫捕获。

## Section E
我无法验证的部分：当前会话为非提升且提升腿未 opt-in，无法实跑提升但无凭据、N-2b、N-3/N-4 的真实提升腿与凭据库分支。
UNCOVERED：N-2/N-2b/N-3/N-4 提升腿、真实 UAC split/凭据预植入以及同用户进程间 TOCTOU 未在本机实跑。
可推翻本结论的条件：提升复跑出现任一精确拒绝串、`ok=false`、状态不变或写入成功断言红；或现场出现未归入差异的生产读取面、冻结件、门表或协议改动。
INDEPENDENT SCAN: PASS
```

## 7 残余、未覆盖与边界登记

### 7.1 发现与处置

| 来源 | 编号 | 级别 | 摘要 | 处置 |
|---|---|---|---|---|
| ③ | F-1 | Low | N-2b 无备用账户时仅 `t.Logf`（假绿风险） | 已闭合（fix1：`t.Skipf` 分类跳过） |
| ③ | F-2 | Low | sentinel 拒绝 helper 未断言 `ok=false` | 已闭合（fix1） |
| ③ | F-3 | Info | 测试文件既有 `CredReadW` 为 HEAD 原样、新增 helper 仅 `CredEnumerateW` | 记录在案 |
| ③ | F-4 | Info | witness 两条复检为防御性不可达分支 | 记录在案 |
| ③ | F-5 | Info | offset 诊断文案去掉 `accepted` | 记录在案 |
| ③ | F-6 | Info/残余 | 同用户可预植入同名 Generic 凭据（非提升仍被 Gate 1 拒） | 记录在案 |
| ⑤ | L-1 | Low | witness 交叉核对为不可达死代码 | 记录在案（保留） |
| ⑤ | L-2 | Low | 提升无凭据分支无现实执行环境（UNCOVERED） | 记录在案 |
| ⑤ | L-3 | Low | Go 探针与 C# `UserName==nil` 边缘表述差异（两侧 fail-closed） | 记录在案 |
| ⑤ | L-4 | Low | `-Clear` 无提升门（P133 既定） | 记录在案 |
| ⑤ | I-1..I-6 | Info | 出口不变 / 编译失败 fail-closed / 弃用 helper / 头注释 / 登记落点 / ③ 原文归档 | 记录在案（I-6 由 ⑧a 归档闭合） |
| ⑦ r1 | M-1 | Medium | 冻结提升入口漏跑 N-2b/N-4 | 已闭合（fix2） |
| ⑦ r1 | L-1 | Low | 失败诊断可能打印凭据用户名 | 已闭合（fix2/fix3） |
| ⑦ r2 | M-2 | Medium | 子测试失败后仍安装正式状态 | 已闭合（fix3） |
| ⑦ r2 | M-3 | Medium | N-4 未证明第二次写入替换已有状态 | 已闭合（fix3） |
| ⑦ r2 | L-1 | Low | sentinel 读取错误仍输出原始 I/O 错误 | 已闭合（fix3） |
| ⑦ Neon | XR-1 | Low | `CredEnumerateW` Win32 堆层载入 Generic blob 且 `CredFree` 不清零（应用层未解引用） | 记录在案（残余，后续可硬化） |
| ⑦ Neon | XR-2 | Low | 裸 target 与带前缀 target 并存时 any-match vs 生产 `CredReadW` exact-match 边界 | 记录在案（残余） |
| ⑦ Neon | XR-3 | Low | ④ 读数滞后于 fix2/fix3；linux vet 范围为 `./internal/...` | 已处置（⑨ 以 r3 终态重跑） |
| ⑦ Neon | XI-1 | Info | ⑤ L-2 对 CI 提权态的预设偏差 | 记录在案（以实际 CI 日志为准） |
| ⑦ Neon | XI-2 | Info | N-4 异常读回诊断格式轻微不对称（仅 `TempDir` 路径） | 记录在案 |
| ⑦ Neon | XI-3 | Info | 契约测试函数头注释微滞后 | 记录在案 |
| GLM batch1 | 备注 | Info | 3 条备注（L-1 无字面标签 / 回读并入 N-4 / setter 头注释 2 行删除） | 记录在案 |
| GLM batch2 | GLM-1 | Low | F-6 级别转录漂移（证据为 Info/残余） | 已闭合（按 ③ 原文对齐为 Info/残余） |
| GLM batch3 | F-1 | Low | `type=2` 笔误出处为裁定聊天消息、转录件未复述 | 记录在案（实质由 ③ `wincred.h` 与实现 `1u` 佐证） |

### 7.2 残余与边界登记

- R-1 残余（案 A 范围）：Gate 1 / Gate 2 闭合非提升与未绑定写入；提升 operator 仍受信（P133 既定）；同用户可预植入同名 Generic 凭据（非提升仍被 Gate 1 拒）；XR-1 `CredEnumerateW` Win32 堆层载入 Generic blob 且 `CredFree` 不清零（应用层未解引用，后续可硬化）；XR-2 裸 target 与带前缀 target 并存时 any-match vs 生产 `CredReadW` exact-match 边界；`-Clear` 无提升门（P133 既定，非本片）；witness 两条复检为防御性不可达；生产 Go 读取面零改动 ⇒ **不防御同用户绕过 setter 直接写状态文件**（不得夸大）。
- UNCOVERED：N-2a（提升无凭据，以 CI 实际日志确认，不预设 CI 必为非提升）、N-2b / N-3（含正式 Step 7）/ N-4 本机非提升未实跑，需用户提升会话按 `docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/run-elevated.ps1` 执行；`CredEnumerateW` / Add-Type 故障注入未覆盖。
- 文档勘误：裁定聊天消息 `type=2` 系笔误（SDK `wincred.h` `CRED_TYPE_GENERIC=1`）；⑤ L-2 CI 提权不确定性（以实际 CI 日志为准）；X-3 ④ 读数滞后（⑨ 重跑覆盖）。
- R-8：维持并登记销项（`COPILOT_MODEL` 生产注入 vs `COPILOT_PROVIDER_MODEL` 冻结预检口径的角色差异、父 env 均被 spawn 白名单隔离、无运行时影响、不改冻结件 / 准则 / 生产；前瞻注记：未来新 BYOK 预检证据包对齐 `COPILOT_MODEL` 或双键并探）；`runRoot` 维持不校验并登记（C1 卷前提走 kernel32 探针）。
- 不扩范围：P133 R-2–R-7 / R-9 / R-10 不在本片；DR-24 观察中（同断言串再现仅如实登记）；`tmp/P135-S2-REAL-DISPATCH-PILOT` 冻结工作集；v122 快照不改（层 3 括注销项留 v123 快照、须用户点名）。

## 8 偏离 / 额度例外 / 计量

- 偏离基线：R = 0、D = 0（起跑基线；无已登记 R/D）；探针 0；环境 Windows 本机、无 VM、无代理。
- 额度例外：⑦ 预设低于 M 档行 1+4 字面（用户 2026-12-28 裁定、预算背景 = Copilot Max 已用 99% + 额外 0%、不得作先例、按 OB-37 元规则 ADR-072 登记）。
- 实际读次：⑦ Sol 3 读（1 终审 + 2 复审）用尽 + Neon 交叉 1；盲审必抽 1（身份触发词）已执行 PASS；⑥ 1 次 PASS；⑤ 1 次 PASS；① 1 次；② r1 + fix1..fix3；③ 1 次；⑧ a/b；GLM ×3（batch1 PASS / batch2 PASS / batch3 PASS；各 Low 已处置/记录）；探针 0；K3.1 不派；② 升级条款未触发。
- 回执：`06-dispatch-receipts/` 18 份（含 `08-docs-b.json`；六字段：role / model / stage / startedAt / reason / retryOf）。

## 9 机械读数与门禁

终态读数（⑨ r3 磁盘态；日志落盘 `05-gates/`）。

| 项 | 判据或内容 | 终态读数 |
|---|---|---|
| 格式 | `gofmt -l .` 原始 / 本片 Go 文件 | 原始仅列冻结 `tmp/P135` 两文件（`gofmt-final.txt`）；本片空（`gofmt-slice-final.txt`） |
| 编译/静态 | `go build ./...` / `go vet ./...` / `GOOS=linux go vet ./internal/...` / `go vet -tags c6slot ./internal/console ./internal/adapters` | 全 exit 0、无输出（`build-final.txt` / `vet-final.txt` / `vet-linux-final.txt` / `vet-c6slot-final.txt`；linux 范围为 `./internal/...`，因冻结 tmp probe 在 linux 下 `syscall.NewLazyDLL` 不可编译，`GOOS=linux go vet ./...` 失败边界照实登记） |
| 全量测试 | `go test -count=1 ./...` | exit 0（344.0s）：15 个 `ok`、0 个 `FAIL`（adapters 337.050s / console 34.750s / tickets 9.272s；`test-default-all-final.txt`） |
| P133 逐例 | `go test ./internal/adapters -run 'TestP133Admission' -count=1 -v -timeout 20m` 三用例（`WitnessForDigestWindows` / `StateScriptContractWindows` / `ProofWindows`） | exit 0（464.1s）：顶层 PASS 2 / SKIP 1 / FAIL 0（`TestP133AdmissionWitnessForDigestWindows` PASS、`TestP133AdmissionStateScriptContractWindows` PASS 458.91s、`TestP133AdmissionProofWindows` SKIP 为 opt-in 提升腿）；日志含 `P146 admission write gate: elevated=false credentialBound=true installAllowed=false`（`test-p133-verbose-final.txt`） |
| c6slot | `go test -tags c6slot ./internal/console ./internal/adapters -count=1 -timeout 25m` | exit 0（439.2s：console 47.182s ok / adapters 427.259s ok；`test-c6slot-final.txt`） |
| 契约测试 | `npm --prefix tools/contracts test` | tests 4 / pass 4 / fail 0（fixtureCount 157；`contracts-final.txt`） |
| 保护面 | 6 件冻结镜像与 `PROTECTED_BASELINE_MATCH` | 6 件全 OK、`PROTECTED_BASELINE_MATCH=true`（`protected-paths-final.txt`） |
| 基线对照 | 门表 / CONTRACTS / 准则镜像 + `tools/gates` 101 路径 + schemas 38 + fixtures 17 + P133 冻结 125 + tmp P135 | `tools_gates_baseline=101 current=101 diffs=0`、`TOOLS_GATES_UNCHANGED=true`、zero-change 全 OK、`schemas_json=38`、`testdata_contracts_files=17`（`hash-baseline-final.txt`）；报告对 SHA256 恒等 `ab7c79d5...` / `d16e3b90...`、`P133_EVIDENCE_HEAD_FILES=125 ON_DISK=125 DIFFS=0`（`p133-frozen-final.txt`）；`files=72 aggregate_sha256=3709baee...`（`tmp-p135-final.txt`） |
| 编码终稿 | 变更/新增文件 BOM + LF 核验 | `scanned=92 violations=0`（`encoding-final.txt`） |
| SELFTEST | `node tools/gates/selftest.js` | `SELFTEST: PASS 849/849`（90.5s；`selftest-final.txt`） |
| tree 门禁 | `node tools/gates/gate.js --all --skip-base --scope=tree` | `TOTAL_FAIL=0`（changed=92；`gate-final-tree.txt`；G2 0 命中、G4b `unknown=[]`、G6-4 PASS、G7-a..g PASS、G8-a/b/d PASS、G5(d) 92 paths declared） |
| 三作用域终稿 | `--all --skip-base` 的 tree / index / ci | tree / index / ci 均 `TOTAL_FAIL=0`（changed=92 / 92 / 2；`gate-final-{tree,index,ci}.txt`；ci 按本地默认 `HEAD^..HEAD`=`a9af82e`；G5(f) index hygiene PASS） |
| 双语守恒 | numstat 对称 + 六形状 + 报告对逐行形状 | 台账 / DEV_PLAN / ADR 对 numstat 对称；报告对等行数、逐行形状 0 失配（`report-mirror-final.txt`） |
| G2/G4b/G6-4 | 禁用占位语 / 新字白名单 / 过期字面 | 全 PASS（G2 0 命中、G4b `unknown=[]`、G6-4 0 命中；`gate-final-tree.txt`） |
| GLM ×3 | batch1 / batch2 / batch3 | `GLM-BATCH1: PASS`（0 findings）；`GLM-BATCH2: PASS`（0 Critical / 0 Medium / 1 Low GLM-1 已对齐闭合 + 3 Info）；`GLM-BATCH3: PASS`（0 Critical / 0 Medium / 1 Low F-1 记录在案 + 4 Info） |
| PS 5.1 parser | `Set-P133AdmissionState.ps1` 语法核验 | `parseErrors=0`（`ps-parser-final.txt`） |
| 回执审计 | `06-dispatch-receipts/` 六字段核验 | 18 份、六字段缺失 0（`dispatch-receipt-audit.txt`） |

## 10 边界零触声明

- 本片不改：门表、准则 v1.100、CONTRACTS、INSTALLATION、OPERATIONS、SECURITY、`schemas/`、`testdata/contracts/`、`tools/gates/**` 判据本体、`.github/**`、`cmd/**`、P133 冻结报告对与证据包、v122 及更早快照、P125–P145 报告对与证据包、`tmp/P135-S2-REAL-DISPATCH-PILOT`、`sessbridge`。
- ⑧a / ⑧b 不改任何代码文件；未 commit / push；不做 gitee；停于 ⑩ 报「N commit + N push」同轮授权（主提交 + §11.2 回填 + 台账补记，仅 origin SSH、绝不 gitee）。
- ⑨ 终态复验与 ⑧b 定稿封包完成；本阶段未提交未推送。

## 11 ⑧a + ⑧b 自查与例外登记

- 成本表机械审计：本报告不写实得成本合计；成本 / 额度条款按预算口径与回执核对（G6-2 无冲突）；R = 0、D = 0。
- ADR-072 登记：已补记 `CRED_TYPE_GENERIC=1` 勘误、残余登记、UNCOVERED（N-2a/N-2b/N-3/N-4 提升腿本机未实跑）、fix2/fix3 与 ⑦ 链（r1 FINDINGS M-1/L-1 → r2 FINDINGS M-2/M-3/L-1 尾项 → r3 `RE-REVIEW: PASS`）、Neon `CROSS-REVIEW: PASS`（含 XR-1..XR-3 Low）、盲审必抽 1 已执行 PASS。
- 先例禁用核对：ADR-072 明示 ⑦ 预设低于 M 档行 1+4 系用户 2026-12-28 裁定、不得作先例；② 升级条款未触发；无其他例外。
- GLM ×3：batch1/2/3 全部 PASS（0 Critical / 0 Medium；batch2 1 Low 已对齐闭合、batch3 1 Low 记录在案；Info 合计 7 条均记录）。
- 双语镜像自检：⑧b 定稿后复核保持；CN/EN 行数相等、标题逐行同位、加粗计数相等、竖线计数相等、空行数相等、反引号计数相等；`artifacts` 围栏逐字节相同；`sixstage` 围栏与 `04-reviews/06-independent-scan-r1.md` 原文逐字一致。
- 证据包：`MANIFEST.md` 与 `SHA256SUMS.txt` 已按 ⑧b 定稿字节重算（载荷 80 项，另含 MANIFEST 与校验件两元数据）；主控在 ⑨ 门禁终稿日志最终字节后再次重算。
- 禁改核对：⑧a、⑧b 未改代码文件；未扩 G4b 白名单；未改 `tools/gates/cjk-newwords.txt`。
- ⑨ 终态复验与 ⑧b 封包：r3 磁盘态三作用域 tree / index / ci 均 `TOTAL_FAIL=0`（tree / index changed=92、ci changed=2），SELFTEST 849/849，编码 `scanned=92 violations=0`，保护面与基线对照全 MATCH；`artifacts` 围栏 92 条路径与暂存集双向零差；`MANIFEST.md` / `SHA256SUMS.txt` 按当前字节自洽（payload 80）。
- 转录勘误记录：裁定转录件 `02-stop1-ruling.md` 未复述 `type=2` 勘误出处，实质由 ③ `wincred.h` 与实现 `1u` 佐证（记录在案）。

## 12 提交与 CI

| 槽位 | 内容 |
|---|---|
| 提交 / 推送 | 用户同轮授权最多 3 commit + 3 push（本次实际 2 commit + 2 push：主提交 + §11.2 回填）；主提交 push：`b9ad665..006ec4a main -> main`，仅 origin（SSH），绝不 gitee |
| 提交号 | `006ec4a`（`006ec4ab934ec60b12207ceb68706b4a2373b086`；提交信息 `feat: harden P133 admission proof write gate and close residuals (P146)`，暂存集 92 项）；§11.2 回填提交：`docs: backfill P146 report section 12 and ledger closeout`（docs-only；hash 与回填 CI run 见 ⑩ 终态回执） |
| CI run 号 | `52373251490`（head `006ec4a`，https://github.com/larsonzh/prfrail/actions/runs/52373251490） |
| CI 结论 | **success**：Go ubuntu-latest / Go windows-latest 双腿 success（Candidate build / Candidate probe / Bootstrap and release evidence 三腿 skipped 属预期）；两腿 `GATE REPORT scope=ci changed=92`、`TOTAL_FAIL=0`；两腿 `SELFTEST: PASS 849/849`；两腿各 15 包 `ok`；包级 `ok` 证据：ubuntu Test `internal/adapters 15.650s`、windows Test `internal/adapters 131.693s`（P133 定向断言在 `internal/adapters` 包内执行；CI `go test -count=1 ./...` 未启用 `-v`，日志无逐例输出，N-2a 无法由实际 CI 日志定性、维持 UNCOVERED，不预设 CI 非提升）；ubuntu Race 腿 success（`internal/adapters 106.336s` / `internal/console 28.371s` / `internal/tickets 8.655s`）；ubuntu Contract fixtures 腿 success（4/4 pass）；windows 侧 Race 与 Contract fixtures 步骤按 `runner.os == 'Linux'` 条件不执行属预期 |
| §11.2 回填 | docs-only 回填提交（提交信息 `docs: backfill P146 report section 12 and ledger closeout`），仅 origin；回填提交 CI 只作观察记录、不再新增提交 |
| §11.2 回写核对 | 报告对：已回写（§12 表全量填实；no-tail 行数对称）；台账 P146 段：已补注（主提交 hash + CI run + 双腿读数 + N-2a 以实际 CI 日志定性为维持 UNCOVERED）；证据包：`MANIFEST.md` / `SHA256SUMS.txt` 同轮重算；DEV_PLAN：P146 完成行已补注；ADR：ADR-072 含 GLM ×3 与 ⑧b 定稿已登记 |

## 13 派单记录

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 方案书完成（推荐案 A） | `06-dispatch-receipts/01-design.json` |
| ② 实现 r1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 案 A 落地 | `06-dispatch-receipts/02-implement.json` |
| ② fix1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 闭合 ③ F-1 / F-2 | `06-dispatch-receipts/02-fix1.json` |
| ② fix2 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 闭合 ⑦ r1 M-1 / L-1 | `06-dispatch-receipts/02-fix2.json` |
| ② fix3 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | 闭合 ⑦ r2 M-2 / M-3 / L-1 尾项 | `06-dispatch-receipts/02-fix3.json` |
| ③ 事实核对 r1 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | `06-dispatch-receipts/03-verify-r1.json` |
| ⑤ 预审 r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS` | `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑥ 独立扫描 r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS`（0 发现） | `06-dispatch-receipts/06-independent-scan-r1.json` |
| 盲审 r1 | independent-reviewer | `GPT-5.3-Codex (copilot)` | `BLIND REVIEW: PASS`（0 Medium+） | `06-dispatch-receipts/07-blind-review-r1.json` |
| ⑦ Sol 终审 r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` | `FINAL REVIEW: FINDINGS`（M-1 / L-1） | `06-dispatch-receipts/07-final-review-sol-r1.json` |
| ⑦ Sol 复审 r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` | `RE-REVIEW: FINDINGS`（M-2 / M-3 / L-1 尾项） | `06-dispatch-receipts/07-final-review-sol-r2.json` |
| ⑦ Sol 复审 r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` | `RE-REVIEW: PASS`（额度用尽） | `06-dispatch-receipts/07-final-review-sol-r3.json` |
| ⑦ Neon 交叉 | independent-reviewer | `Gemini 4 Neon (copilot)` | `CROSS-REVIEW: PASS`（0 Medium+） | `06-dispatch-receipts/07-cross-review-neon.json` |
| GLM batch1 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH1: PASS` | `06-dispatch-receipts/06-glm-batch1.json` |
| GLM batch2 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH2: PASS`（0 Critical / 0 Medium / 1 Low + 3 Info） | `06-dispatch-receipts/06-glm-batch2.json` |
| GLM batch3 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH3: PASS`（0 Critical / 0 Medium / 1 Low + 4 Info） | `06-dispatch-receipts/06-glm-batch3.json` |
| ⑧a 文档初稿与归档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 报告对初稿 + 证据包归档 | `06-dispatch-receipts/08-docs-a.json` |
| ⑧b 文档定稿 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | 报告对定稿 + 台账 / DEV_PLAN / ADR 完成态 + 证据包终稿 | `06-dispatch-receipts/08-docs-b.json` |

## 14 变更清单（artifacts）

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-briefing.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/baseline-summary.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/counts-baseline.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/gate-baseline-ci.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/protected-baseline-sha256.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/tools-gates-baseline-sha256.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/03-verify/tester-report-r1.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/contracts.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/gate-tree.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-build.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-test-all.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-vet-c6slot.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-vet-linux.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-vet.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/gofmt.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/integrity.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/ps-parser.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/run-integration.js	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/05-code.diff	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/06-code-r2.diff	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-blind-review-r1.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-code-r3.diff	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-final-review-sol-r2.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-final-review-sol-r3.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-input-package.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/08-cross-review-neon.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/build-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/contracts-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/dispatch-receipt-audit.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/encoding-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/gofmt-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/gofmt-slice-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/hash-baseline-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/p133-frozen-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/protected-paths-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/ps-parser-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/report-mirror-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/selftest-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/test-c6slot-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/test-default-all-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/test-p133-verbose-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/tmp-p135-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/vet-c6slot-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/vet-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/vet-linux-final.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/02-fix1.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/02-fix2.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/02-fix3.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/02-implement.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/03-verify-r1.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/07-blind-review-r1.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/07-final-review-sol-r2.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/07-final-review-sol-r3.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-glm/batch1.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-glm/batch2.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/06-glm/batch3.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/MANIFEST.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/SHA256SUMS.txt	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/freedom-list.md	repo
docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/input-list.md	repo
docs/validation/p146-s2-p133-residual-closeout.md	repo
docs/validation/p146-s2-p133-residual-closeout_EN.md	repo
internal/adapters/p133_admission_proof_windows_test.go	repo
tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1	repo
```
