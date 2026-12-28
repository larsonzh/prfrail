FINAL REVIEW: FINDINGS

**结论摘要**
**1 项 Medium，阻止进入 ⑧：按停点裁定采用的冻结提升入口，即使通过，也不会执行 N-2b 或 N-4。** 这是选测缺口，不是本机非提升导致的 UNCOVERED。案 A 的 setter 双门、既有拒绝串和代码改动边界符合裁定；未发现受支持的 `-Set` 路径内有新的放行缺口。本轮只读，未改文件、未重跑测试。

**逐项核对**
- **写入门与拒绝串：符合。** witness、proof、摘要、路径及待写字节校验均先于双门，双门先于原子写。Gate 1 复用 `Test-P116Elevated`，拒绝串与共享库逐字相同；旧拒绝串及其触发校验未改。[写门](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1608) · [共享库](tools/agent-probe/s2-acl/p116-acl-lib.ps1#L113) · [拒绝串比对](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/03-verify/tester-report-r1.md#L48)
- **Gate 2：符合。** `CredEnumerateW` 失败或没有匹配项即拒绝；`CRED_TYPE_GENERIC=1`，只剥一次约定前缀，再对完整目标及用户名分别做 `OrdinalIgnoreCase` 等值比较。不读取凭据秘密，枚举缓冲由 `finally` 中的 `CredFree` 释放。新增拒绝串与裁定逐字一致。[枚举](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L517) · [比较与释放](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L541) · [拒绝出口](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1628)
- **witness 与既有行为：守恒。** 11 字段闭集、8 个显式真值未变；两项事实由对应门独立验证。两条 witness 复检在现有闭集校验后不可达，是防御性断言，不是独立覆盖。原子写仍以核验后的父句柄完成相对创建、刷新及替换；`-Clear`、`-Status` 不经新门。[witness](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1483) · [句柄写入](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L390) · [动作比对](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/03-verify/tester-report-r1.md#L20)
- **测试条件化：四处均在。** 首写、二次替换、两个偏移输入及成功后回读均按裁定保留成功断言，拒绝腿有精确断言。提升无凭据且有合法 SAM fixture 时，执行绑定拒绝，不因无凭据跳过；缺合法 fixture 仍会显式跳过父用例。N-2b 缺备用账户只跳自己的子测试，不影响其后的摘要断言。[分支](internal/adapters/p133_admission_proof_windows_test.go#L887) · [fixture 前提](internal/adapters/p133_admission_proof_windows_test.go#L1354) · [N-2b 隔离](internal/adapters/p133_admission_proof_windows_test.go#L1590)
- **硬边界：未见越界。** 代码 diff 仅 setter 和 Windows 测试。生产键仍是 `COPILOT_MODEL`；R-8 不改生产键。`runRoot` 保留形状校验，不新增存在性校验，C1 仍走原卷探针。Go 读取面未新增来源或文件 ACL 验证，因此不能把 setter 加固表述为对所有状态写入路径的保证。[差异核对](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/03-verify/tester-report-r1.md#L106) · [生产键](internal/adapters/ai_probe_copilot.go#L363) · [卷探针](internal/console/agent_runner_identity_selection.go#L85) · [读取面](internal/console/agent_runner_admission_state_windows.go#L98)

| 断言 | 判定与证据 |
|---|---|
| A-1 | **通过。** N-1 实跑：exit 1、逐字拒绝、不创建状态、sentinel 字节不变。[③覆盖矩阵](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/03-verify/tester-report-r1.md#L131) |
| A-2 | **通过。** refusal-proof 仍先于提权门按原句拒绝，既有失败断言未被替换。[逐字断言](internal/adapters/p133_admission_proof_windows_test.go#L828) · [③实测](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/03-verify/tester-report-r1.md#L49) |
| A-3 | **UNCOVERED。** 正式 Step 7 的 `written=true`、状态回读及主体字段断言保留，未见提升实跑。[Step 7](internal/adapters/p133_admission_proof_windows_test.go#L2595) |
| A-4 | **通过。** 非提升定向契约测试与 witness helper 皆有通过记录。[⑤复跑](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/05-pre-review-r1.md#L5) |
| A-5 | **不满足，M-1。** 正式提升腿未实跑，且指定入口不承载 N-2b/N-4。[方案要求](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/01-plan/01-proposal-r1.md#L156) · [冻结入口](docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/run-elevated.ps1#L22) |
| A-6 | **待 ⑨。** `849/849` 是步骤 0 基线，未见改后 SELFTEST 原始读数。[基线](docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/selftest-baseline.txt#L854) |
| A-7 | **计数及差异守恒有证。** schemas 38、fixtures 17；门表、CONTRACTS、准则 v1.100 双语哈希匹配。schemas/fixtures 的逐文件 SHA256 未见单列。[④完整性](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/integrity.txt#L7) · [计数](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/integrity.txt#L11) |
| A-8 | **冻结已跟踪内容通过。** 报告对和 HEAD 中 125 个证据文件逐字节相同，因此 SHA256 相同；该脚本不查磁盘多出的路径，整包路径集合留 ⑨ 复核。[结果](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/integrity.txt#L8) · [比对方法](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/verify-integrity.js#L30) |
| B-1 | **通过。** setter 是目录内唯一改动资产，共享库 SHA256 与 HEAD 相同。[③边界](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/03-verify/tester-report-r1.md#L107) |
| B-2 | **部分实证。** 全真 witness 非提升仍拒绝；提升绑定反例仍 UNCOVERED。[③矩阵](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/03-verify/tester-report-r1.md#L131) |
| B-3 | **部分通过。** [build](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-build.txt#L2)、[vet](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-vet.txt#L2)、[Linux vet](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-vet-linux.txt#L2)、[全测](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-test-all.txt#L24) 均 exit 0；切片 gofmt 为空，但[全树 gofmt](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/gofmt.txt#L1) 列出两处冻结临时文件，字面断言未满足，不应为此改冻结件。 |
| B-4 | **vet 有原始通过读数；测试有报告级通过。** ⑥记载 c6slot 测试通过，④未附该测试原始日志。[vet](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/go-vet-c6slot.txt#L2) · [⑥复跑](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/06-independent-scan-r1.md#L16) |
| B-5 | **通过。** 生产 Go 读取、身份选择及凭据相关生产文件不在改动集合。[③差异核对](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/03-verify/tester-report-r1.md#L106) |
| B-6 | **部分通过。** tree `TOTAL_FAIL=0`、G4b `unknown=[]`；契约测试中的 157 硬断言通过。改后 index/ci 待 ⑨。[tree](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/gate-tree.txt#L56) · [G4b](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/gate-tree.txt#L14) · [计数断言](tools/contracts/contracts.test.js#L89) · [测试日志](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/contracts.txt#L5) |
| B-7 | **部分实证。** 准则双语 SHA256 匹配，判据本体无 diff；101 项改后 SHA256 清单未见，待 ⑨。[④保护哈希](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/integrity.txt#L5) · [步骤 0 清单](docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/baseline-summary.md#L28) |
| B-8 | **通过。** setter 为 UTF-8 BOM + LF，PowerShell 5.1 Parser 零错误。[⑤编码读数](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/05-pre-review-r1.md#L5) · [Parser](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/ps-parser.txt#L1) |
| B-9 | **待 ⑧/⑨。** ④未检查报告对；双语镜像、numstat、六形状和报告级 G6-4/G4b 尚未验收，属预期。[④报告作用域](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-integration/gate-tree.txt#L20) |
| B-10 | **未见越界，完整守恒待复核。** 已记录的主仓库差异不含历史报告、快照或 `.github`；未见改后 `sessbridge` porcelain 与冻结临时工作集哈希。[差异范围](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/03-verify/tester-report-r1.md#L106) · [B-10](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/01-plan/01-proposal-r1.md#L171) |

**Findings**
- **Critical / High：无。**
- **Medium M-1｜冻结提升入口漏跑 N-2b、N-4；可且必须在 ⑧ 前修。** 冻结 runner 只选 `TestP133AdmissionProofWindows`；N-2b 与 N-4 都在另一顶层测试，即使 Step 7 绿也不能满足 A-5。建议由 ② 在允许修改的 Go 测试文件中复用两项临时状态断言，接到正式 opt-in 提升腿、放在正式安装之前；缺前提时不得计为已覆盖。不改冻结 runner，不改普通 CI 的拒绝腿。[冻结选测](docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/run-elevated.ps1#L22) · [N-2b](internal/adapters/p133_admission_proof_windows_test.go#L1590) · [N-4](internal/adapters/p133_admission_proof_windows_test.go#L1447)
- **Low L-1｜失败诊断可能打印凭据用户名；可在 ⑧ 前一并修。** 新 helper 不读秘密，正常只记布尔值；但凭据用户名进入 proof 后，若 setter 意外返回成功，拒绝断言会打印含主体字段的原始响应。保留断言，过滤用户名和 SID，不转储原始响应或整张结果 map。[测试输入](internal/adapters/p133_admission_proof_windows_test.go#L1355) · [失败诊断](internal/adapters/p133_admission_proof_windows_test.go#L425) · [响应字段](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1642)
- **Info｜③ 的 F-1/F-2 已闭合。** 现行代码有隔离的 `t.Skipf` 和 sentinel 分支 `ok=false` 断言，勿把旧报告当成现场。[⑥复核](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/06-independent-scan-r1.md#L17)

**UNCOVERED**
- **运行证据：** N-2a（提升无凭据）、N-2b、N-3（含正式 Step 7）、N-4 均无真实提升读数。③、⑤、⑥已记录主要缺口；⑤提到 N-2b 钉住拒绝串，只能解读为断言已写，不能记为用户已实跑。亦未见原生枚举故障注入。[③矩阵](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/03-verify/tester-report-r1.md#L127) · [⑤残余](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/05-pre-review-r1.md#L32) · [⑥未覆盖](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/06-independent-scan-r1.md#L28) · [盲审](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-blind-review-r1.md#L13)
- **登记：** ③/⑤已记同用户凭据预植入残余，⑥标其未实测；非提升仍由 Gate 1 拒绝。③有 SDK `1` 对 `2` 勘误，⑤要求登记，⑥核实实现用 `1`。`-Clear` 无提升门是 P133 既有行为，⑤明确登记，仍受 OS 文件权限约束。witness 复检不可达由③/⑤明确、⑥确认无独立反例。⑧须在报告 §7/ADR-072 核实这些限定、R-8 与 `runRoot`，并归档证据、回写台账；ADR 和 DEV_PLAN 目前是登记，不是完成证明。[③残余](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/03-verify/tester-report-r1.md#L12) · [SDK 核对](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/03-verify/tester-report-r1.md#L30) · [⑤ L-1/L-4](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/05-pre-review-r1.md#L45) · [ADR-072](docs/ADR_REGISTER.md#L83) · [DEV_PLAN](docs/DEV_PLAN.md#L250)

**可证伪性审计**
去掉 Gate 1，现有 N-1 的逐字拒绝断言会红；让 Gate 2 接受未绑定主体，需要实际跑到 N-2b 才能变红。删前缀归一也只有在确实覆盖带前缀输入时才可证伪。N-4 验证替换值和无残留，不单独证明故障时的原子性；删除两条冗余 witness 复检不会单独令现有断言变红。**复审以命中命名断言的日志为准，不以包级 `ok` 代替。** [⑥反例审计](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/06-independent-scan-r1.md#L20) · [N-4 断言](internal/adapters/p133_admission_proof_windows_test.go#L1447)
