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