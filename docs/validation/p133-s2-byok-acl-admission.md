# P133 报告：S2-BYOK-ACL-ADMISSION（BYOK/ACL 供给与准入 · 实现类 · 停于 ⑩ 请求提交授权）

- 切片：`S2-BYOK-ACL-ADMISSION`（P133；来源 = v113 快照 §四/§六「主线 A2 起跑点名」+ 用户 2026-12-20 点名）· 分级 [SLICE] · 实现类 · 规模 M · 中高风险（ACL 安全语义 / 凭据 / 机器状态）
- 日期：2026-12-20 至 2026-12-21 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `7b6c7d8` · 准则 v1.99（未升版）· SELFTEST 849/849 · 编辑前实测三作用域 `TOTAL_FAIL=0`（tree / index changed=0、ci changed=2）
- 角色链：①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 必派 · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 必派 ≥1 · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 · 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1（必抽、另计 +1） · ⑦ `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 1+2（另经用户 A′/A″ 裁定各追加 1 次收窄复审 r4/r5，最后一次为 r5）+ `Gemini 4 Neon (copilot)` Extra High 交叉 1 · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` 实派 · GLM 批量辅助 `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3 · 探针 0
- 环境：Windows 本机、非提升会话、不开 Ubuntu VM、不开网络代理、探针 0、无 `proofrail/agent-runner` 凭据、正式准入状态文件不存在
- 边界：零门表改动、零 CONTRACTS 改动、零准则改动（v1.99 不动）、零 schemas / fixtures（157）改动、零 `tools/gates/**` 判据本体改动；不宣称解锁 S-G1/S-G8；不执行 commit / push（停于 ⑩ 请求「2 commit + 2 push」授权，仅 origin SSH、绝不 gitee）

> **全文口径总注**：本报告全部结论为事实记录或用户裁定转录；行号锚仅作定位提示，以磁盘原文为准；未执行项一律 fail-closed 归因，不冒充通过；r5 仍为 `RE-REVIEW: FINDINGS`，按用户 A″ 双轨收尾路径 B 登记残余，不宣称通过、不宣称解锁。

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 切片性质 | 实现类（ACL 供给与准入执行 + BYOK secret 腿供给；零门表 / 契约 / 准则改动）；M 中高风险；`[SLICE]`；非试点、无顺延 |
| 实现落地 | 13 个代码/测试/脚本/台账路径（准入状态 Go 校验与 Windows 读取、C1 门禁接入、PS 状态安装器、提升态 ACL/准入证明测试、台账同步）；新增 `managed_agent_local_account_proof_windows.go` 仅作本地 SAM 账户证明包装，覆盖见 §3.1 / §4 |
| 三段式边界 | ① ACL 供给 → ② 准入证明 → ③ 解除 P127 ②；`agentRunnerManagedProvisioningAdmissionInEffect` 仅在 dedicated 且主体绑定的有效状态存在时为真；③ 仍结构性为假，C1 仍拒 non-current（必要非充分，不宣称解锁） |
| 停点 1 | 用户 2026-12-20 真实裁定：五项全采 + ② 门禁主体绑定追加；A1 提升腿与 BYOK secret 腿执行人 = 用户本人；正式状态与 BYOK 凭据列为声明性持久机器状态 |
| 形式审查 | ⑦ Sol r1–r3 与 Neon r1 报 Medium+；用户裁定 A′ 追加收窄 r4 并登记 ⑥ r3 High 为 RESIDUAL；r4 报 4 Medium + 1 Low；fix12 类级整扫；用户裁定 A″ 追加最后一次 r5 |
| r5 结论 | `RE-REVIEW: FINDINGS`（r4 五项全部闭合；r5 余 3 Medium + 1 Low + 1 新类别残余）；按 A″ 路径 B 逐项登记残余，不再加轮、不做 r5 后未复审代码修改 |
| 未覆盖腿 | 提升态 ACL/准入证明腿与 BYOK secret 腿为 UNCOVERED（用户执行）；本会话 `TestP133AdmissionProofWindows` SKIP；正式准入状态文件不存在；② 生产仍 false |
| 门表处置 | 门表零改动（`docs/validation/s1-exit{,_EN}.md` 只读引用、零改写）；不宣称任何门解锁、不自行判 S-G 门 |
| 收口 | 停于 ⑩ 请求「2 commit + 2 push」授权（主提交 + 准则 §11.2 docs-only 回填提交）；本片未执行提交或推送 |

## 2 停点 1 裁定转录

| 候选 | 裁定（用户 2026-12-20） |
|---|---|
| a 实现方案 | 采纳 ① 方案书整包：复用 `p116-acl-lib.ps1` 唯一 ACL 写入路径、四槽 deny 矩阵、准入证明采集与 `:1` 摘要封存、BYOK 五键供给（secret 腿先行）、② 结构式转真落盘与必要非充分表述；追加 ② 门禁须校验状态 `subjectAccount` / `SID` 与本次非 current 选择 `spec.Account` 一致（不一致 ⇒ false，fail-closed），R7 共用同一校验 |
| BYOK 验收口径 | 不要求父 env 五键 `PRESENT=True`，按 profile + SecretStore 路径验证（`secret status` + `ProofRail/byok/` 计数 >0 + `validate` 通过）；`COPILOT_MODEL` 键名差异登记为发现项，不改生产代码 |
| b / c 文档同步 | 采纳双语等价与守恒计划、波及面清单：报告对 + 证据包 + 台账 + DEV_PLAN P1.9 + ADR 按需；门表零改动声明；零契约 / schema / 准则改动 |
| d 环境 | Windows 本机、不开 VM / 代理、探针 0；A1 提升腿与 BYOK secret 腿执行人 = 用户本人；正式准入状态文件与 BYOK 凭据 / 配置为声明性持久机器状态，⑧c 不清理、报告显式列出；real-tree 在 revert 零差异后删除 |
| e 试点与轮次 | 不挂 `[PILOT]`、非试点无顺延；⑦ 锁定 Sol Max 1+2 + Neon 交叉 1；预算与轮次不变；停点原则不变 |
| 停报边界 | 触及准则 v1.99 / CONTRACTS / schemas / fixtures 157 / `tools/gates/**` 字面即停报 |

## 3 实现方案与落地

### 3.1 准入状态与 C1 门禁接线

- **状态位置与格式**：Windows 固定路径 `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json`；schemaVersion 1、读取上限 256 KiB + 1；字段包含 `schemaVersion` / `takenAtUtc` / `subjectAccount` / `subjectSid` / `kind` / `runRoot` / 双观测域摘要 / 四槽结果 / `tokenBinding` / `refusal`。
- **严格解码**：拒绝 BOM、非 UTF-8、多顶层值、尾部内容与任意嵌套重复键（Unicode SimpleFold 归并，最小 rune 键）；根对象、`tokenBinding`、`slotResults` 元素键集合精确闭集；时间与 Windows 路径按闭集正则校验，路径比较采用 ASCII-only fold + Ordinal。
- **主体绑定**：`subjectSid` 必须为本地账户 SID 且非操作员；`subjectAccount` 经 SID 解析等于 `subjectSid`，本次 `spec.Account` 解析亦须等于同一 SID；`agentRunnerManagedProvisioningAdmissionInEffect` 仅接受 `dedicated` 且无 SID 选项、无畸形账户形状；畸形选择在状态读取前拒绝，零读取。
- **C1 语义保持**：`current` 零值短路且零状态读取；非 current 按 ①→②→③ 固定顺序评估缺失清单；`agentRunnerValidateIdentitySelectionWithPrerequisites` 中 ③ 发布耐久证明仍结构性为假，因此即使 ② 为真也仍拒绝 non-current；不宣称解锁。
- **新增生产包装文件责任与覆盖**：`internal/adapters/managed_agent_local_account_proof_windows.go` 仅导出 `RequireLocalManagedAgentAccountSID`，委托 P127 已评审的 `managedPolicyRequireLocalAccountSID` 做本机 SAM 域本地账户证明，不新增 ACL 写入或状态逻辑；覆盖在 `internal/console/agent_runner_admission_state_windows_test.go`（操作员 SID、伪域 SID、非本地账户拒绝及真实适配器接线，:`899-963`）与提升腿 `p133_admission_proof_windows_test.go:1738`；非 Windows 半面恒 false 并有编译面测试。

### 3.2 PowerShell 状态安装器

- 路径 `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1`；动作 `-Set`（`-ProofPath` + `-WitnessPath` + 可选 `-StatePath`）、`-Clear`、`-Status`；`-WitnessPath` 只与 `-Set` 共用且必填。
- 严格自定义递归 JSON 解析（无 `ConvertFrom-Json`）；有界单流读取与句柄最终路径绑定（ASCII fold + Ordinal）；重复键按作用域 / 大小写 / Unicode SimpleFold 拒绝；时间与路径闭集、四槽关系、主体 SID 与本地用户精确匹配、witness `proofSha256` 绑定与 8 布尔全真校验。
- 句柄绑定写入：`P133.PathBinding` 校验父目录句柄最终路径 / 非重解析点，`NtCreateFile` 相对父句柄创建临时文件，`FlushFileBuffers`，`NtSetInformationFile(FileRenameInformation, ReplaceIfExists=1)` 原子替换；失败按句柄清理；`-Clear` 用 `DeleteVerifiedFile`；父目录缺失直接拒绝且不创建任何目录/文件；替换前对待写字节做同等有界校验；无路径级 `Remove-Item` / `New-Item` / `File.Replace` / `File.Move`。
- 编码：UTF-8 BOM + LF；PS 5.1 与 pwsh 7 解析通过；本会话仅在 `%TEMP%` / 仓库 `tmp/` 临时路径跑契约测试，未安装正式状态。

### 3.3 提升态 ACL/准入证明与用户腿

- `TestP133AdmissionProofWindows` 需显式 opt-in `PROOFRAIL_P133_ELEVATED_ADMISSION=1` 且提升管理员；未 opt-in 或非提升即 SKIP；检查专用凭据 `proofrail/agent-runner` 存在性；创建独占 per-run real tree 与输出目录，逐字 write marker 认领所有权（r5 指出 marker 认领尚未用 `O_EXCL`，登记残余），完成四槽 ACL seal、两次 apply 幂等、`:1`/`:2` 观测、两条拒绝注入、revert 零差异与残留零检查后才在 Step 7 写临时 witness 并调用 `-Set` / `-Status`。
- **UNCOVERED**：本会话非提升、未 opt-in、无专用凭据，提升腿 SKIP；用户按 `docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/README.md` 与 `run-elevated.ps1` 执行。
- **BYOK 五键腿 UNCOVERED**：`COPILOT_PROVIDER_TYPE`、`COPILOT_PROVIDER_BASE_URL`、`COPILOT_PROVIDER_API_KEY`、`COPILOT_PROVIDER_MODEL`、`COPILOT_PROVIDER_WIRE_API`；由用户通过 `prfrail secret set` + `secret status` + `validate` 路径验证，不写秘密值入证据；本片不改生产代码。
- **声明性持久状态**：正式准入状态文件（本会话不存在）与 BYOK 凭据 / 配置（用户执行）为停止点 1 声明保留项，⑧c 不清理并在报告列出；real-tree 在 revert 零差异后删除。
- **R6/A3 边界钉住**：状态文件表示机器级准入证据，不等于 per-run 树供给或运行期租约；不得据 ② 结构式为真推断 run 级或发布耐久已就绪。

## 4 本地验证与机械读数

| 项 | 读数 |
|---|---|
| 格式 / 构建 / 静态检查 | `gofmt -l .` 空；`go build ./...` exit 0；`go vet ./...` exit 0；`GOOS=linux go vet ./...` exit 0 |
| 契约测试 | `go test ./internal/adapters -run TestP133AdmissionStateScriptContractWindows -count=1 -v` PASS（fix12 报告 342.053s；最终聚焦复跑 `-timeout 20m` PASS，`05-gates/04-p133-script-contract-final.txt`，530.81s；含缺失父目录拒绝、precomposed/decomposed 组合字符路径拒绝、句柄绑定覆盖写、witness 摘要时序回归） |
| 提升腿 / witness 单测 | `TestP133AdmissionWitnessForDigestWindows` PASS；`TestP133AdmissionProofWindows` SKIP（未 opt-in、非提升，按设计）；正式状态文件不存在 |
| console 测试 | `go test ./internal/console -count=1` ok（fix12 报告 18.253s；含 C1、主体绑定、严格解码、生产解析链等） |
| 全量测试 | `go test -count=1 ./...` 最终复跑 exit 0（adapters 544.210s / console 49.184s / gates 7.943s，log `05-gates/04-go-test-final-rerun2.txt`）；首轮全量重跑因 adapters 单包默认 10 分钟超时中断（PS 契约测试耗时叠加并发负载）；已知 DR-6 flake 首次全量运行曾命中 gates（adapters / console 均绿，见 §12） |
| 契约 fixtures | `tools/contracts npm test` exit 0，4/4 通过，fixtureCount=157 断言（`05-gates/04-npm-contracts-final.txt`） |
| 正式状态 | `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json` 不存在（`formal_state_exists=false`）；② 生产仍 false |
| 临时件 | 仅 `tmp/P133-S2-BYOK-ACL-ADMISSION/`（⑧c 清理）与 `tmp/gates-cache`；无根残留 |

## 5 门表零改动证明

| 文件 | SHA256 | 字节 | LF 计数 |
|---|---|---|---|
| `docs/validation/s1-exit.md` | `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC` | 10221 | 76 |
| `docs/validation/s1-exit_EN.md` | `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A` | 11792 | 76 |

五件机械证据：① 本片 `artifacts` 清单不含两路径；② `git diff` 与 `git diff --cached` 对两路径输出为空（⑨ 落盘 `05-gates/gate-table-zero-change.txt`）；③ `git diff --name-only` 与 `git diff --numstat` 不含两路径；④ ⑨ 以固定基线重算 SHA256 / 字节 / LF 恒等；⑤ 两路径列入 §10 边界零触清单并在 ⑨ 复读确认。

## 6 审查链记录

| 环节 | 角色 | 载体 / 模型 | 额度 | 结果 |
|---|---|---|---|---|
| ① 架构方案书 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | r1 `DESIGN: DONE`（实现方案书 + 停点 1 五候选） |
| 停点 1 裁定 | 用户 | — | — | 已裁定（2026-12-20，五项全采 + 主体绑定追加；§2） |
| ③ 事实核对 r1 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 必派 ≥1 | `TEST: BLOCKED`（F-1 Medium：restricted 可复用 dedicated 状态；fix2 修复） |
| ③ 事实核对 r2 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 必派 ≥1 | `TEST: DONE`（F-1..F-6 主项闭合；Low L-1..L-3 记录） |
| ③ 事实核对 r3 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 必派 ≥1 | `TEST: DONE`（L-1..L-3 闭合；两条 Low 注记 fix4 处理） |
| ② 实现 | `prfrail-implementer` | `DeepSeek V4.1 Flash (deepseek)` | 必派 | `IMPLEMENT: DONE`（r1 + fix1..fix12；fix12 = A″ 类级整扫） |
| ⑤ 预审 r1 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `PRE-REVIEW: PASS WITH FIXES`（4 Low + 2 Info；L-P1..L-P3 fix5 修复） |
| ⑤ 预审 r2 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | `PRE-REVIEW: PASS`（0 新发现） |
| ⑥ 独立扫描 r1 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 | `INDEPENDENT SCAN: FINDINGS`（1 High + 2 Medium；Medium fix6 修复） |
| ⑥ 独立扫描 r2 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3 | `INDEPENDENT SCAN: PASS`（0 发现；原文见下方围栏） |
| ⑥ 独立扫描 r3 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | ≤3（3/3 用尽） | `INDEPENDENT SCAN: FINDINGS`（1 High：witness/state 来源可被普通调用方伪造；按用户 A′ 登记 RESIDUAL） |
| 盲审 | `independent-reviewer` | `GPT-5.3-Codex (copilot)` 常规档 | 1（另计 +1） | `BLIND REVIEW: FINDINGS`（1 Major 证明-witness 绑定 + 1 Medium PS 重复键口径；fix7 修复） |
| ⑦ 终审 r1 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 1+2 | `FINAL REVIEW: FINDINGS`（3 High + 4 Medium + 1 Low） |
| ⑦ 交叉 r1 Neon | `independent-reviewer` | `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: FINDINGS`（2 High + 5 Medium + 2 Low） |
| ⑦ 复审 r2 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 1+2 | `RE-REVIEW: FINDINGS`（1 High + 5 Medium + 2 Low） |
| ⑦ 复审 r3 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 1+2（用尽） | `RE-REVIEW: FINDINGS`（4 Medium + 3 Low；fix11a/fix11b 修复） |
| ⑦ 复审 r4 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 用户 A′ 额度外 +1 | `RE-REVIEW: FINDINGS`（4 Medium + 1 Low；fix12 类级整扫；r5 验证五项闭合） |
| ⑦ 复审 r5 Sol | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 用户 A″ 最后一次 +1 | `RE-REVIEW: FINDINGS`（r4 五项闭合；3 Medium + 1 Low + 1 新类别残余；路径 B 登记） |
| ⑧ 文档 | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | 实派 | `DOCS: FINDINGS`（缺口已处置：R-4 表格裸竖线、R-5 补 PS 注释、例外草稿措辞、r3 测试报告与部分逐字审查件缺失说明、最终读数锚；见 `04-reviews/08-documenter.md`） |
| GLM 批量辅助 1–3 | `deep-reasoner` | `GLM-5.3-Flash (glm)` | ×3 | batch1 锚点与证据一致性 / batch2 双语镜像 / batch3 台账与 DEV_PLAN 一致性（见 `06-glm/`） |

> ⑥ 独立扫描 r2 正文转录（从 Section A 起，围栏内不改写）：

```sixstage
## Section A
INDEPENDENT SCAN: PASS

## Section B
无发现

## Section C
- 专用账户形状：选择面在 [agent_runner_identity_selection.go:117](internal/console/agent_runner_identity_selection.go#L117)拒绝空白、`\`、`@`；生产入口在 [runtime_agent.go:217](internal/console/runtime_agent.go#L217)于 Step 0 前调用，无落盘。Windows authorizer 在 [agent_runner_admission_state_windows.go:96](internal/console/agent_runner_admission_state_windows.go#L96)重复拒绝并在读取前返回零读。
- 本地 SAM SID：Go validator 在 [agent_runner_admission_state.go:288](internal/console/agent_runner_admission_state.go#L288)要求本地账户证明；Windows 接线复用 P127 [managed_agent_local_account_proof_windows.go:17](internal/adapters/managed_agent_local_account_proof_windows.go#L17)，并由 [agent_runner_policy_write_guard_windows.go:438](internal/adapters/agent_runner_policy_write_guard_windows.go#L438)校验本机 SAM 域 SID。PS setter 在 [Set-P133AdmissionState.ps1:239](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L239)用 `Get-LocalUser -SID` 精确绑定且拒绝操作员 SID。
- r1 输入中的零读、形状、非法状态、伪域 SID 和本地用户测试均与实现相符；`②` 报告的 console/adapters 测试、vet 和 build 读数未暴露反例。
- r1 Major：批准的 trust model 将 elevation、真实派生、`:1`/`:2` 和拒绝注入留给唯一提升测试，setter 保持字段校验和原子安装。提升测试在 [p133_admission_proof_windows_test.go:545](internal/adapters/p133_admission_proof_windows_test.go#L545)派生专用令牌，在 [p133_admission_proof_windows_test.go:845](internal/adapters/p133_admission_proof_windows_test.go#L845)观测两域，并在 [p133_admission_proof_windows_test.go:1095](internal/adapters/p133_admission_proof_windows_test.go#L1095)的 Step 7 后才调用 setter。

## Section D
- 删除专用账户形状守卫会使空白、`\`、`@` 与零落盘断言变红；删除 Windows 零读前置会使状态读次数断言变红。
- 删除本地 SAM proof callback 会使伪域 SID 的纯 validator 与 Windows live-proof 检查变红；删除 PS 的 `Get-LocalUser -SID` 精确匹配会使非本地 SID 测试变红。
- 删除或提前执行 elevated test 的 setter 调用会破坏生产证明时序断言；但 setter 本身不查 elevation 或派生令牌属已声明 trust-model 边界，不计入 SEVERITY。
- `UNCOVERED: 本只读重扫未实际执行 Windows elevation、真实专用账户派生或读取本机 LOCALAPPDATA；该句覆盖实 机证据缺口，不构成代码发现。`

## Section E
无法验证：本轮未运行本机实机提升测试，也未核验实际 `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json` 。若实机发现 malformed dedicated 账户仍到达状态读、伪域 SID 被本地 proof 接受、或 Step 7 在拒绝注入/回滚前调 setter，即可推翻本 PASS。

INDEPENDENT SCAN: PASS
```

## 7 残余、未覆盖与边界登记

| 编号 | 级别 | 位置 / 项 | 事实 | 处置 |
|---|---|---|---|---|
| R-1 | **Residual (⑥ r3 High)** | `Set-P133AdmissionState.ps1` / `p133_admission_proof_windows_test.go` | witness/state 来源可被普通调用方伪造；setter 不独立验证提升或受管令牌绑定 | 记录在案（用户 A′ 裁定 RESIDUAL；operator 为受信执行方；正式状态写入面限提升；② 真不解锁；跨模型分歧保留在更严侧） |
| R-2 | **Medium (r5)** | `p133_admission_proof_windows_test.go:1887` | 初始化目录、artifact、anchor 写入前未调用 `requireOwnedTree` | 记录在案（用户 A″ 路径 B；测试侧提升腿残余；不加轮、不修） |
| R-3 | **Medium (r5)** | `p133_admission_proof_windows_test.go:2163` | Leg 1 四次 ICACLS 注入仅第一条前校验 marker，后续调用未逐次校验 | 记录在案（路径 B 残余；测试侧提升腿） |
| R-4 | **Medium (r5)** | `p133_admission_proof_windows_test.go:1809` | marker 以 `os.WriteFile` 写入，未用 `O_CREATE` 加 `O_EXCL` 认领；非独占目录下可覆盖已有 marker | 记录在案（路径 B 残余；测试侧提升腿） |
| R-5 | **Low (r5)** | `p133_admission_proof_windows_test.go:1265,2348`；`Set-P133AdmissionState.ps1:490` | 两处测试最终路径断言用 `strings.EqualFold`，会接受非 ASCII 大小写差异；PS 注释误称 `-ceq is ordinal too`（不影响运行时） | 记录在案（路径 B 残余；测试侧诊断断言与注释） |
| R-6 | **New category residual (r5)** | `Set-P133AdmissionState.ps1:297` | 临时句柄允许共享写；并发写者可能在缓冲区预校验与写入间修改暂存内容 | 记录在案（路径 B 新类别残余；不再触发新轮；不属于 r4 序列化超限或句柄绑定遗漏） |
| R-7 | **UNCOVERED** | 提升态 ACL/准入证明腿 | 本会话非提升、未 opt-in、无 `proofrail/agent-runner` 凭据 | 记录在案（用户执行；`05-elevated/run-elevated.ps1`；`TestP133AdmissionProofWindows` SKIP） |
| R-8 | **UNCOVERED** | BYOK secret 腿 | 五键由用户通过 `secret set` / `secret status` / `validate` 验证；`COPILOT_MODEL` 键名差异为发现项 | 记录在案（用户执行；本片不改生产代码；秘密值不入库） |
| R-9 | **生产态边界** | 正式准入状态文件 | `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json` 不存在 | 记录在案（② 生产仍 false；行为 fail-closed；不宣称解锁） |
| R-10 | **环境观察** | `internal/gates` 已知 flake `TestGuardExecutorCleansDescendantsAfterParentExit` | 全量测试曾命中该 flake（adapters / console 均绿）；隔离 gates 与定向测试绿 | 观察中（沿用 DR-6 记录，不主动修、不跨切片修；final rerun 见 §9） |

- 明确不宣称：r5 通过、⑦ 清零、⑥ 清零、S-G1/S-G8 解锁、② 生产为真、提升腿 / BYOK 腿已覆盖。
- r4 五项发现由 fix12 闭合（父目录缺失拒绝、写前字节校验、PS Ordinal 比较、清理所有权主体入口、捕获-覆写-见证时序）；闭合结论来自 r5 原文，见 `04-reviews/07-final-review-r5-sol.md`。

## 8 计量与账目

| 项 | 读数 |
|---|---|
| 探针 | **0**（未做真实模型/网络调用；提升腿与 BYOK 腿用户执行） |
| 审查额度（实际） | ①⑤ `DeepSeek V4 Pro` 1+1 · ② Flash 必派（r1 + fix1..fix12） · ③ Flash r1–r3 · ⑥ MAI ≤3（3/3 用尽） · 盲审 Codex 常规 1（另计 +1） · ⑦ Sol Max 1+2（用尽）+ 额度外 r4（A′，新窗第 1 例）+ r5（A″，新窗第 2 例，最后一次） · Neon 交叉 1 · ⑧ Flash 实派 · GLM ×3 |
| 成本审计 | 按 OB-161 连带项，六字段派单回执件逐次落盘于 `06-dispatch-receipts/`（`{role, model, stage, startedAt, reason, retryOf}`）；汇总见 ⑨ `05-gates/receipt-audit.txt` |
| ③ | 实派（G7-g 事实核对；r1–r3） |
| ② | 实派（生产代码 / ACL 脚本必派；r1 + fix1..fix12） |
| R / D | **R = 1、D = 1**（R = 1 = CI 首跑 Windows 腿红后的修复轮，按 §9.2 同一根因合并计 1 次；D-1 = ⑧c 清理遗漏 `tmp/P133-S2-BYOK-ACL-ADMISSION/exception-registration-draft.md` 残留，内容与证据包同名件相同、已删除核对，按 P105 D-1 同型登记；无越界 / 无冻结件改写；DR-6 属观察项，不计 R/D） |
| 环境 | Windows 本机、非提升、无 VM、无代理、无提升腿执行、无正式状态 |
| 试点 / 顺延 | 非试点、无顺延（ADR-051 双轨①；登记位不变） |
| 提交授权 | 停于 ⑩ 请求「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee；本片未执行） |

## 9 机械读数与门禁

| 项 | 读数 |
|---|---|
| SELFTEST | `SELFTEST: PASS 849/849`（步骤 0 实读；⑨ 复跑写入 `05-gates/selftest-final.txt`） |
| 三作用域 | 编辑前基线 `TOTAL_FAIL=0`；⑨ 终态（144 路径暂存集）tree changed=144 / index changed=144 / ci changed=2，均 `TOTAL_FAIL=0`（`05-gates/gate-final-tree.txt` / `gate-final-index.txt` / `gate-final-ci.txt`） |
| 全量测试 | `05-gates/04-go-test-final-rerun2.txt`：`go test -count=1 ./...` exit 0（adapters 544.210s / console 49.184s / gates 7.943s；首轮重跑超时与 DR-6 观察见 §12） |
| G3(a) 双语对称 | 报告对、台账对、ADR 对、DEV_PLAN 对逐行镜像与 numstat 对称（⑨ 复读终值） |
| G4b | `unknown=[]`（改写规避、未扩白名单；⑨ 复读） |
| G7-a/b/c/d/e/f/g | ⑨ 在暂存变更集上复跑确认（含 artifacts 围栏、六阶段围栏、派单表 ③ `prfrail-tester`） |
| G8-a / G8-b | 证据包 `MANIFEST.md` 与 `SHA256SUMS.txt` 同轮生成，⑨ 复算通过 |
| 本地验证 | ⑨ 执行后写入 `05-gates/local-validation.txt` |

## 10 边界零触声明

- **零门表**：`docs/validation/s1-exit{,_EN}.md` 零改动；不宣称任何门解锁。
- **零准则改动**：`docs/DELIVERY_DIRECTIVE{,_EN}.md` 零改动（v1.99 不动）。
- **零契约**：`docs/CONTRACTS{,_EN}.md` 零改动。
- **零 schema**：`schemas/` 与契约 fixtures（157）零改动；`tools/gates/**` 判据本体零改动。
- **零探针 / 零 VM / 零代理**；无提升腿执行；正式状态文件不存在。
- **冻结件零改动**：`docs/t027/CHECKLIST_v113{,_EN}.md` 及更早快照、P124–P132 报告对与证据包。
- **sessbridge 仓库零改动**（多根工作区另一根）。
- 本片临时件范围闭集 = `tmp/P133-S2-BYOK-ACL-ADMISSION/`（⑧c 按闭集清理）；声明性持久状态见 §3.3。

## 11 ⑧a 自查与例外登记

1. **成本表机械审计**：六字段派单回执件逐次落盘于 `06-dispatch-receipts/`；汇总见 `05-gates/receipt-audit.txt`。
2. **「已处置」`file:line`**：ADR-059（P133 停点 1 与供给/准入决策记录）与 ADR-060（⑦ 额度例外 r4/r5 登记）已落盘；无新增 OB / DR。
3. **旧口径 grep**：⑨ 生成 `05-gates/old-phrasing-grep.txt`。
4. **每轮 Info / Low 落入报告**：`04-reviews/findings-index.md`（⑧a 生成）。
5. **先例禁用核对**：本片仅引用决策记录（ADR-044 / 045 / 049 / 051 / 052 / 053 / 054 / 055 / 057 / 058）作事实基线；r4/r5 额度例外按 §1.7.4 五要素 + §7.8.5 五字段登记，明确「不得作先例」，不以其作为其他片授权依据。
6. **r4/r5 额度例外登记（v1.98 归零后新窗口第 1 / 第 2 例，<3 阈值不触发 §7.5 修订片义务）**：① 用户同轮授权（A′ 2026-12-21、A″ 2026-12-21）；② 独立留痕（ADR-060 + 报告 §11 + 证据包 `exception-registration-draft.md`）；③ 性质如实标注（超出 §7.5 M 档 1+2，含规则语义边界，用户直接裁定，仅 P133，A″ 明确最后一次）；④ 不得作先例；⑤ 阈值与计数（窗口新第 1、第 2 例，未达 3）；§7.8.5 五字段：对象 = ⑦ Sol Max 收窄复审 r4/r5；轮次 = 4、5；依据 = §1.7.4 + §7.5 + 用户 A′/A″；结论行 = r4 `RE-REVIEW: FINDINGS` / r5 `RE-REVIEW: FINDINGS`（路径 B 残余登记）；额度账目见 §8。

## 12 异常与兜底记录

| 编号 | 项 | 事实 | 处置 / 证据 | 计入 D / R |
|---|---|---|---|---|
| — | ③ 发现 | r1 `TEST: BLOCKED`（F-1 Medium）→ r2/r3 `TEST: DONE` | fix2 闭合 F-1；Low/审计项按 `03-verify/` 记录 | 0 |
| — | ⑤ 预审 | r1 `PRE-REVIEW: PASS WITH FIXES` → r2 `PRE-REVIEW: PASS` | L-P1..L-P3 fix5 闭合；L-P4/I-1/I-2 保留于残余/边界 | 0 |
| — | ⑥ 独立扫描 | r1 FINDINGS → r2 PASS → r3 FINDINGS（1 High，3/3 用尽） | r1 Medium fix6；r3 High 按用户 A′ 登记 RESIDUAL（R-1）；不加轮 | 0 |
| — | 盲审 / ⑦ r1–r5 | 盲审 Major+Medium → ⑦ Sol/Neon r1 → Sol r2/r3 → A′ r4 → A″ r5 | 各轮 findings 按 `findings-index.md` 修复或登记；r4 五项 fix12 闭合；r5 残余 R-2..R-6 路径 B 登记；无新轮 | 0 |
| — | 已知 DR-6 flake | 全量测试首次命中 `TestGuardExecutorCleansDescendantsAfterParentExit`（gates）；复跑前隔离 gates / 定向测试通过，final rerun 见 §9 | 观察中；不主动修、不跨切片修 | 0 |
| — | 全量重跑超时观察 | 全量重跑首轮因 adapters 包默认 10 分钟超时中断（PS 契约测试耗时叠加并发负载）；隔离 gates / 定向测试通过，空闲复跑 exit 0（§9） | 观察项；未改代码 / 测试（r5 后不引入未复审变更） | 0 |
| — | 用户裁定转录 | A′（2026-12-21）追加 Sol r4 + ⑥ High RESIDUAL；A″（2026-12-21）追加最后一次 Sol r5 + 类级整扫 + 双轨收尾 | 完整转录见对话记录与证据包 `exception-registration-draft.md`；ADR-060 | 0 |
| — | GLM 批量辅助 | batch1 `FINDINGS`（gate-table log 未生成、契约日志读取时在写）；batch2 `FINDINGS`（报告 CN 表行黏连、台账 CN 语义补全）；batch3 `COMPLETE` | 已处置：生成 `gate-table-zero-change.txt`；刷新契约日志；修复 CN 表行与台账 CN 行；见 `06-glm/` | 0 |
| — | ⑧ 文档核对 | `DOCS: FINDINGS`（R-4 表格裸竖线、R-5 漏 PS 注释、例外草稿性质措辞、r3 与部分逐字审查件缺失、契约最终读数锚） | 已处置：报告/草稿修正；补终端摘要件；最终读数锚补入 §4；见 `04-reviews/08-documenter.md` | 0 |
| D-1 | ⑧c 清理遗漏 | `tmp/P133-S2-BYOK-ACL-ADMISSION/exception-registration-draft.md` 残留（SHA256 与证据包同名件相同，已删除）；与 P105 D-1 同型，用户 2026-12-21 裁定登记 | 已清除并回读（tmp 顶层 .gitkeep + gates-cache 两件）；补正回执断言；见报告 §8 / 台账完成记录收口注记 | **D = 1** |
| — | CI 首跑 Windows 腿红修复轮 | run `50692541426` 的 Windows 腿 3 个 8.3 短路径测试失败（ubuntu 腿绿）；修复提交 `ea51b38` 归一化 8.3 短/长路径，run `50697979633` 双腿绿 | 按 §9.2 计 1 次（同一根因合并）；修复 diff 与 ③ 回执见 §13 | **R = 1** |

## 13 提交与 CI（准则 §11.2 回填槽）

- 本片推送均仅 origin（SSH，绝不 gitee）；未对 gitee 做任何动作。
- 主提交（2026-12-21）：`0a33da0`（144 条路径，+38899/-36）已推 origin（SSH，未推 gitee）；CI run `50692541426` 的 `Go ubuntu-latest` 腿 `success`（2m45s），`Go windows-latest` 腿 `failure`（3m14s：3 个 8.3 短路径测试失败，见 §12）。
- 修复提交（2026-12-21）：`ea51b38`（2 条路径，+104/-6，提交信息英文）已推 origin（SSH，未推 gitee）；CI run `50697979633` 双腿 `success`（`Go ubuntu-latest` 2m59s / `Go windows-latest` 4m45s）——两腿 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=2`、`TOTAL_FAIL=0`；包级 ok：ubuntu Test 15 包 + Race 6 包、windows Test 15 包，`FAIL` 0；ubuntu `Contract fixtures` npm test 4/4（fail 0）；条件作业按设计跳过。
- 回填（2026-12-21）：本节由准则 §11.2 docs-only 回填提交补入主提交 / 修复提交 / 两次 CI run 读数；该回填提交自身的 CI run 只作观察记录，不再新增提交。
- R/D 汇总：`R = 1`、`D = 1`（R = 1 = CI 首跑 Windows 腿红后的修复轮，按 §9.2 计 1 次；D = 1 维持 §12 的 D-1 登记行不变）。

## 14 变更清单（artifacts）

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/00-briefing.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/00-step0/gate-ci.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/00-step0/gate-index.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/00-step0/gate-tree-after-ledger.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/00-step0/gate-tree.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/00-step0/selftest.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/00-step0/step0-baseline.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/02-stop1/gate-tree-ruling.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/03-verify/03-tester-report-r1.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/03-verify/03-tester-report-r2.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/03-verify/03-tester-report-r3.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-admission/README.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/06-input-r1.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/06-input-r2.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/06-input-r3.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-blind-diff.patch	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-blind-input.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-cross-review-r1-neon.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-final-review-r1-sol.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-final-review-r2-sol.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-final-review-r3-sol.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-final-review-r4-sol.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/07-final-review-r5-sol.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-documenter.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-diff-r2.patch	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-diff-r3.patch	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-diff.patch	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-input-r2.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-input-r3.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-input-r4.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-input-r5.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-input.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-fix-diff-r2-to-r3.patch	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-fix-diff-r3-to-r4.patch	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-fix-diff-r4-to-r5.patch	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/findings-index.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/review-chain-index.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/review-snapshot-r1.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/04-reviews/review-snapshot-r2.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/README.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/run-elevated.ps1	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-build-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-build.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gates-adapters-combined.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gates-dr-targeted.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gates-dr6-targeted-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gates-isolated-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gates-isolated-rerun-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gates-isolated-rerun.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-go-test-final-rerun.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-go-test-final-rerun2.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-go-test-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-go-test-rerun.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-go-test-rerun2.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-go-test.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gofmt-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-gofmt.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-npm-contracts-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-npm-contracts.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-p133-elevated-skip-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-p133-script-contract-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-vet-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-vet-linux-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-vet-linux.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-vet.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/gate-table-zero-change.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/local-validation.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/old-phrasing-grep.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/receipt-audit.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-gates/selftest-final.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/01-proposal-r1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix10a.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix10b.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix11a.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix11b.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix12.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix2.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix3.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix4.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix5.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix6.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix7.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix8.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-fix9.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/02-implement-r1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/03-verify-r1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/03-verify-r2.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/03-verify-r3.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/06-independent-scan-r3.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/07-blind-review-r1.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/07-cross-review-r1-neon.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/07-final-review-r1-sol.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/07-final-review-r2-sol.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/07-final-review-r3-sol.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/07-final-review-r4-sol.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/07-final-review-r5-sol.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-dispatch-receipts/08-documenter.json	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-glm/glm-batch1.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-glm/glm-batch2.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/06-glm/glm-batch3.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/MANIFEST.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/SHA256SUMS.txt	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/exception-registration-draft.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/freedom-list.md	repo
docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/input-list.md	repo
docs/validation/p133-s2-byok-acl-admission.md	repo
docs/validation/p133-s2-byok-acl-admission_EN.md	repo
internal/adapters/managed_agent_local_account_proof_windows.go	repo
internal/adapters/p133_admission_proof_windows_test.go	repo
internal/console/agent_runner_admission_state.go	repo
internal/console/agent_runner_admission_state_other.go	repo
internal/console/agent_runner_admission_state_other_test.go	repo
internal/console/agent_runner_admission_state_test.go	repo
internal/console/agent_runner_admission_state_windows.go	repo
internal/console/agent_runner_admission_state_windows_test.go	repo
internal/console/agent_runner_identity_selection.go	repo
internal/console/agent_runner_identity_selection_test.go	repo
tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1	repo
```

## 15 派单记录（五列）

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 实现方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `DESIGN: DONE` | 见 `06-dispatch-receipts/01-proposal-r1.json` |
| ② 实现（r1 + fix1..fix12） | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | `IMPLEMENT: DONE` | 见 `06-dispatch-receipts/02-implement-r1.json` 与 `02-implement-fix*.json` |
| ③ 事实核对 r1 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: BLOCKED` | 见 `06-dispatch-receipts/03-verify-r1.json` |
| ③ 事实核对 r2 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` | 见 `06-dispatch-receipts/03-verify-r2.json` |
| ③ 事实核对 r3 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` | 见 `06-dispatch-receipts/03-verify-r3.json` |
| ⑤ 预审 r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES` | 见 `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑤ 预审 r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS` | 见 `06-dispatch-receipts/05-pre-review-r2.json` |
| ⑥ 独立扫描 r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` | 见 `06-dispatch-receipts/06-independent-scan-r1.json` |
| ⑥ 独立扫描 r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` | 见 `06-dispatch-receipts/06-independent-scan-r2.json` |
| ⑥ 独立扫描 r3 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` | 见 `06-dispatch-receipts/06-independent-scan-r3.json` |
| 盲审 r1 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | `BLIND REVIEW: FINDINGS` | 见 `06-dispatch-receipts/07-blind-review-r1.json` |
| ⑦ 终审 r1 Sol | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `FINAL REVIEW: FINDINGS` | 见 `06-dispatch-receipts/07-final-review-r1-sol.json` |
| ⑦ 交叉 r1 Neon | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS` | 见 `06-dispatch-receipts/07-cross-review-r1-neon.json` |
| ⑦ 复审 r2 Sol | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS` | 见 `06-dispatch-receipts/07-final-review-r2-sol.json` |
| ⑦ 复审 r3 Sol | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS` | 见 `06-dispatch-receipts/07-final-review-r3-sol.json` |
| ⑦ 复审 r4 Sol | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS` | 见 `06-dispatch-receipts/07-final-review-r4-sol.json` |
| ⑦ 复审 r5 Sol | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS` | 见 `06-dispatch-receipts/07-final-review-r5-sol.json` |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | `DOCS: FINDINGS`（已处置） | 见 `06-dispatch-receipts/08-documenter.json` |
| GLM 批量辅助 1–3 | deep-reasoner | `GLM-5.3-Flash (glm)` | batch1 `FINDINGS`（已处置）/ batch2 `FINDINGS`（已处置）/ batch3 `COMPLETE` | 见 `06-dispatch-receipts/06-glm-batch1..3.json` |
