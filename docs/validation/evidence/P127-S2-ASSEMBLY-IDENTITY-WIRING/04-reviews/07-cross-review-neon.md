CROSS-REVIEW: PASS

（零 High、零 Medium；含 2 项 Low 与 1 项 Info 观测项，均不构成安全绕过、协议违背或生产路径故障。）

## Findings

1. **Low · `managedPolicyUTF16ZText` 的 `VirtualQuery` 边界实为 OS 虚拟内存区而非分配边界，且单测传入 Go 切片在 `checkptr` / Windows `-race` 下致命崩溃**
   - 位置：[internal/adapters/agent_runner_policy_write_guard_windows.go](internal/adapters/agent_runner_policy_write_guard_windows.go#L754-L805)、[internal/adapters/agent_runner_policy_write_guard_local_account_windows_test.go](internal/adapters/agent_runner_policy_write_guard_local_account_windows_test.go#L324-L325)
   - 证据：
     - `managedPolicyUTF16ZBoundedLength` 仅校验 `info.State == MEM_COMMIT`，未校验 `info.Protect`（`MEM_COMMIT` 页仍可能带 `PAGE_NOACCESS` / `PAGE_GUARD`），且 `VirtualQuery` 返回的是整段连续提交虚拟内存区（常达数百 KB–数 MB），并非 `NetUserEnum` 缓冲区真实分配边界（`netapi32.dll` 提供 `NetApiBufferSize(buffer, &byteCount)` 可直接获得精确字节长度）。
     - `TestManagedPolicyUTF16ZTextBoundedReadWindows` 将 13 个 `uint16` 的 Go 切片 `&live[0]` 传入 `managedPolicyUTF16ZText`，导致 `unsafe.Slice(ptr, units)` 构造出跨越多段 Go heap span（实测 `0x250c3` 个 `uint16`，约 303 KB）的切片，违反 Go `unsafe.Slice` 约束。
     - 复现：`go test -v -gcflags="all=-d=checkptr=1" -run "TestManagedPolicy(UTF16Z|LocalAccount)" ./internal/adapters` 在 `TestManagedPolicyUTF16ZTextBoundedReadWindows` 稳定触发 `runtime: pointer ... to unused region of span` / `fatal error: found bad pointer in Go heap`（`-d=checkptr=2` 报 `fatal error: checkptr: unsafe.Slice result straddles multiple allocations`）。
   - 定级理由（Low 而非 Medium）：生产唯一调用点 `managedPolicyMachineSIDFromLocalSAM` 传入的是 `NetUserEnum` 分配的原生 Windows 堆内存（非 Go 堆、可读且 NUL 结尾），实测 `TestManagedPolicyLocalAccountDomainAndSyntheticSIDWindows` 在 `-d=checkptr=2` 下通过；Windows CI 使用 `CGO_ENABLED=0` 且 `-race` 仅在 Linux 腿运行，不影响 M2 域控拦截安全性或默认测试套件。建议后续切片改用 `NetApiBufferSize` 做精确缓冲边界校验（或保留 `VirtualQuery` 时校验 `Protect` 且测试仅使用原生内存）。

2. **Low · 零条目 `TokenRestrictedSids` 缓冲区在 `checkptr=1` 下触发结构体强转跨界报错**
   - 位置：[internal/guard/process_windows.go](internal/guard/process_windows.go#L982)（承袭自基线既有实现 [internal/adapters/agent_runner_policy_write_guard_windows.go](internal/adapters/agent_runner_policy_write_guard_windows.go#L895)）
   - 证据：无限制 SID 的令牌在 `GetTokenInformation(TokenRestrictedSids)` 返回 `size == 8`（仅 4 字节计数 + 4 字节对齐填充），但代码将 8 字节 `[]byte` 强转为 24 字节的 `*managedTokenGroupsHeader` / `*managedPolicyTokenRestrictedSIDs`。复现：`go test -gcflags="all=-d=checkptr=1" ./internal/guard` 在 `TestManagedBorrowedDedicatedLeaseRefusesOperatorTokenWindows` 触发 `fatal error: checkptr: converted pointer straddles multiple allocations`（实际仅读偏移 0..4 的计数且 `unsafe.Slice(..., 0)` 不越界，因此常规构建安全）。建议先读 `uint32` 计数、为 0 时直接返回 `nil, nil`。

3. **Info · `managedPolicyMachineSIDFromLocalSAM` 使用未限定账号名解析首个本地用户**
   - 位置：[internal/adapters/agent_runner_policy_write_guard_windows.go](internal/adapters/agent_runner_policy_write_guard_windows.go#L724-L744)
   - 证据：`NetUserEnum` 取得 `first.Name` 后直接调用 `managedPolicyAccountSIDText(accountName)`，未以 `machineName + "\"` 限定、未校验 `SidTypeUser`，且 `entriesRead == 0` 处未同时判 `buffer == nil`。按 `LookupAccountNameW` 顺序（知名 SID → 本地 SAM → 主域）与后置 `S-1-5-21-` 前缀校验，任何碰撞均表现为 fail-closed（知名 SID 被前缀拒绝；本地 SAM 优先于主域；机器重命名与首个用户同名返回 `SidTypeDomain` 时截取少一段子机构前缀亦无法匹配任何合法用户 SID），不构成绕过。后续可先取 `managedPolicyLocalMachineName()` 再做 `machineName\accountName` 限定并校验 `SidTypeUser`。

## Verified

- **M2 域控边界闭环（主查）**：
  - `PolicyAccountDomainInformation` / `LsaQueryInformationPolicy` 已彻底移出实现代码。
  - [internal/adapters/agent_runner_policy_write_guard_windows.go](internal/adapters/agent_runner_policy_write_guard_windows.go#L593-L691) 中 `managedPolicyLocalAccountDomain` 严格按序执行：① `DsRoleGetPrimaryDomainInformation(NULL, DsRolePrimaryDomainInfoBasic)` 真实调用 `netapi32.dll`（`DSROLE_PRIMARY_DOMAIN_INFO_BASIC` 布局在 amd64/386 均与 `DsRole.h` 对齐，释放 `DsRoleFreeMemory`），白名单仅放行角色 `{0,1,2,3}`，拒绝 BDC/RODC(`4`)、PDC(`5`) 及所有越界/负值/错误，位于 `NetGetJoinInformation` 与 `NetUserEnum` 之前；② `NetGetJoinInformation` 白名单仅放行 `{1,2,3}`，拒绝 `Unknown(0)` 及越界/错误；③ `NetUserEnum`（非 DC 下读本地 SAM）推导 `S-1-5-21-` 机器 SID；④ `GetComputerNameW` 取本地 NetBIOS 名。各错误路径均 fail-closed。
  - [internal/adapters/agent_runner_policy_write_guard_local_account_windows_test.go](internal/adapters/agent_runner_policy_write_guard_local_account_windows_test.go#L172-L384) 覆盖角色枚举、join 状态枚举、DC 门禁早于 SAM 枚举（`samRead == false`）与主域 SID 对照反例。
  - [internal/console/agent_runner_identity_observation_linux.go](internal/console/agent_runner_identity_observation_linux.go#L1-L39) 与 [internal/console/agent_runner_identity_observation_other.go](internal/console/agent_runner_identity_observation_other.go#L1-L29) 未使用形参已规范为 `_`，fail-closed 语义不变，Linux 交叉编译/vet 干净。
- **M1 / M3 / M4 抽查确认闭环**：
  - **M1**：[internal/adapters/agent_runner_terminal_publisher.go](internal/adapters/agent_runner_terminal_publisher.go#L257-L318) 的 `foundClosure` 分支（[L272](internal/adapters/agent_runner_terminal_publisher.go#L272)）与无 closure 的 `TerminalReceiptPresent` 分支（[L307](internal/adapters/agent_runner_terminal_publisher.go#L307)）均在返回证据或调用 `Settle` 前调用只读 [verifyRecoveryCompletionBinding](internal/adapters/agent_runner_replay_store.go#L802-L837) 校验磁盘 C 与 `intent` 摘要及请求绑定；回归测试 [internal/adapters/agent_runner_terminal_publisher_test.go](internal/adapters/agent_runner_terminal_publisher_test.go#L472-L605) 与 [L953-L1006](internal/adapters/agent_runner_terminal_publisher_test.go#L953-L1006) 覆盖两类耐久分支且零账本写入。
  - **M3**：[internal/adapters/agent_runner_policy_write_guard_windows.go](internal/adapters/agent_runner_policy_write_guard_windows.go#L247-L343) 通过 `GetTokenUser` 读取 `userAttributes` 并强制要求调用者自身 SID 携带 `SE_GROUP_USE_FOR_DENY_ONLY`（[L313-L316](internal/adapters/agent_runner_policy_write_guard_windows.go#L313-L316)），同时保留可选组（如标准用户缺少 Administrators）缺席跳过语义；[internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go](internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go#L948-L1035) 同时覆盖纯形状反例与真实受限令牌正例。
  - **M4**：[internal/guard/process.go](internal/guard/process.go#L88-L208) 以指针共享 `managedIdentityLeaseState`（复制安全），`borrowIdentityLeaseHandle` 在 [internal/guard/process_windows.go](internal/guard/process_windows.go#L1109-L1253) 中覆盖 `managedBorrowedLeaseMatchesSpec` 校验至 `CreateProcessAsUserW` 返回，全程传递借用值 `borrowed` 而不再读 `Handle()`，`takeManagedIdentityLeaseHandle` 先置 `closed=true` 拒新借用再经 `sync.Cond` 等待 `borrows == 0` 排空释放，无锁序死锁；并发交错与跨平台单测（[internal/guard/p127_lease_borrow_test.go](internal/guard/p127_lease_borrow_test.go)、[internal/guard/p127_managed_token_lease_windows_test.go](internal/guard/p127_managed_token_lease_windows_test.go#L418-L553)）通过。
- **守恒核验**：
  - `git status --porcelain`（基线 HEAD `86a4905`，40 个工作区路径：27 修改 + 13 新增）：所有禁改路径（`docs/CONTRACTS{,_EN}.md`、`docs/DELIVERY_DIRECTIVE{,_EN}.md`、`docs/validation/s1-exit*`、`docs/t027/CHECKLIST_v107{,_EN}.md`、`schemas/`、`testdata/contracts/`、`README.md`、`SECURITY.md`、`tools/gates/`、`internal/console/cli.go`、`tmp/P124-S2-SG8-REVALIDATION-2/`）均未触动。
  - 生产入口保持 `current`：[ExecuteAgentRunnerRun](internal/console/runtime_agent.go#L203) 在 Step 0 前调用 [agentRunnerValidateIdentitySelection](internal/console/agent_runner_identity_selection.go#L38-L115)，ACL 准入条件恒为 `false` 且耐久未证，非 `current` 零落盘拒绝。
  - Windows 耐久保持 `unproven`：[publicationDurabilityProductionEvidence](internal/adapters/agent_runner_replay_store.go#L80) 为空切片，[internal/adapters/agent_runner_replay_store_windows.go](internal/adapters/agent_runner_replay_store_windows.go#L1-L27) 三类记录全部解析为 `unproven`。
  - 契约 fixtures = 157（[tools/contracts/contracts.test.js](tools/contracts/contracts.test.js#L87) 断言通过）。
- **已执行命令与实测结果**：
  - `gofmt -l .` → 空输出，exit 0
  - `go build ./...` → exit 0
  - `go vet ./...` → exit 0
  - `go test ./... -count=1` → 全部测试包 PASS，exit 0
  - `GOOS=linux go vet ./...` → exit 0
  - `GOOS=linux go build ./...` → exit 0
  - `npm --prefix tools/contracts test` → 4/4 PASS（含 38 schemas / 157 fixtures），exit 0
  - `node tools/gates/gate.js --selftest` → `SELFTEST: PASS 849/849`，exit 0
  - `node tools/gates/gate.js --all --skip-base --scope=tree` → `changed=40`，`TOTAL_FAIL=0`，exit 0
  - 额外诊断：`go test -gcflags="all=-d=checkptr=1"` 验证上述 Low 1 / Low 2 复现与生产原生路径 `-d=checkptr=2` 通过。

## Uncovered

- **真实 AD 域控制器（PDC/BDC/RODC）实机执行**：本机为非 DC Windows 主机，DC 角色值 `4`/`5` 的拦截路径经 API/结构体布局核对与纯接缝测试验证，未在实机域控上运行。
- **提升权限专用本地账号实机测试**：`TestManagedPolicyProofRefusedForDedicatedSubjectWindows`、`TestManagedPolicySubjectValidationDedicatedEmptyAccountLiveTokenWindows` 等需管理员权限与 LSA `SeBatchLogonRight` 的用例在非提升会话下按预期 skip（与 P124/P127 口径一致）。
- **Linux 实机单测与非 Windows/Linux 目标交叉编译**：本次已验证 `GOOS=linux` 的 `vet`/`build`，Linux 实机 `go test -race` 留待 CI Ubuntu 腿覆盖；`!windows && !linux` 目标仅作静态审查未单独交叉编译。