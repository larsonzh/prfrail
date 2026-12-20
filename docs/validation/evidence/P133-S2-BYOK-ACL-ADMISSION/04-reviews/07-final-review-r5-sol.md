# P133 ⑦ narrowed re-review r5 (Sol, user ruling A″ last extra round) — terminal record

- Model: `GPT-6.2 Sol (copilot)`, read-only, narrowed to r4 five findings closure + class-sweep coverage.
- Input: `08-final-input-r5.md`, `08-fix-diff-r4-to-r5.patch`.
- Conclusion: `RE-REVIEW: FINDINGS` (0 High, 3 Medium, 1 Low, plus 1 new-category residual registered only).

## Verbatim output

**结论：有发现。** r4 的五处原报点均已修复，但 Medium 3 的逐入口所有权检查仍有遗漏，类 B 的 Go 路径断言也未扫净。本次为 A″ 最后一次追加授权，不得作先例，不发起新轮。

1. **Medium 1a：已核查、非问题。** [父目录缺失即拒绝](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1482)，回归同时断言[父目录和状态文件均未创建](internal/adapters/p133_admission_proof_windows_test.go#L1191)。
2. **Medium 1b：已核查、非问题。** [原子替换前](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L1506)对同一 `$stateBytes` 检查 `1..262144` 字节、无 BOM、严格 UTF-8、严格 JSON 含重复键拒绝，并执行 `Assert-P133AdmissionProof`；替换后仍读回。
3. **Medium 2：已核查、非问题。** PS 路径键、最终路径、链循环、canonical 根路径及 artifact/anchor 比较均显式使用 `Ordinal`；SID 保留 `OrdinalIgnoreCase` 合理。PS 与 Go 均有 `É` 和 `E` 加组合重音判不等的用例。
4. **Medium 3：全入口判据未闭合。** marker 写失败已改为保留并失败；正常 revert（含最终 ACL 恢复）、失败 revert、seal/reset、apply 和两条删除路径均有守卫。但以下三个点仍属同类遗漏。
5. **Low 6：已核查、非问题。** [回归](internal/adapters/p133_admission_proof_windows_test.go#L1353)按捕获 A、同路径覆写 B、用 A 写 witness、调用 `-Set` 的顺序执行，并断言 `proofSha256` 拒绝且不落状态。

**Medium 3 同类遗漏**
- **Medium** [p133_admission_proof_windows_test.go:1887](internal/adapters/p133_admission_proof_windows_test.go#L1887)：`if err := os.MkdirAll(dir, 0o755); err != nil {`。初始化目录及 [artifact](internal/adapters/p133_admission_proof_windows_test.go#L1891)、[anchor](internal/adapters/p133_admission_proof_windows_test.go#L1894) 写入均未查 marker。最小修复：每次修改前调用 `requireOwnedTree`。
- **Medium** [p133_admission_proof_windows_test.go:2163](internal/adapters/p133_admission_proof_windows_test.go#L2163)：`identityTestRunICACLS(t, policyDirectory, "/grant", "*"+shape.userSID+":(OI)(CI)M")`。Leg 1 的四次调用各启动一个进程，但只在第一条前查 marker；若期间所有权改变，后三条不会停。最小修复：把守卫放进逐次调用的包装函数。
- **Medium** [p133_admission_proof_windows_test.go:1809](internal/adapters/p133_admission_proof_windows_test.go#L1809)：`if err := os.WriteFile(markerPath, []byte(markerContent), 0o600); err != nil {`。独占创建目录不等于独占创建 marker；若写入时已有不同 marker，这里会覆盖它，使后续核验失去意义。最小修复：用 `O_CREATE|O_EXCL|O_WRONLY` 认领，创建、写入或关闭失败均保留现场。

**类扫覆盖**
- **A：成立。** 读取先校验实际句柄；创建和替换相对已校验父句柄；删除绑定目标句柄。未见遗漏的按路径写删入口。
- **B：不完整，Low（测试侧）。** [p133_admission_proof_windows_test.go:1265](internal/adapters/p133_admission_proof_windows_test.go#L1265) 的 `!strings.EqualFold(filepath.Clean(gotPath), filepath.Clean(expectedStatusPath))` 与 [2348 的同类断言](internal/adapters/p133_admission_proof_windows_test.go#L2348) 会接受非 ASCII 大小写差异。最小修复：清理路径后按 ASCII 折叠，再精确比较。另有一处[注释](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L490)误称 `PowerShell -ceq is ordinal too`，应删去该说法；不影响当前运行时。
- **C：不完整。** 漏点是初始化写入、分次 ACL 注入和 marker 首次认领，见上。
- **D：成立。** 回归与真实流程共用摘要捕获和 witness 写入辅助函数，真实 Step 7 消费 Step 3 已捕获的摘要。

**全新类别残余，仅登记：** [暂存句柄](tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1#L297)允许共享写。若另有具备写权限的进程，缓冲区预校验不约束其并发写入。这是暂存内容的并发隔离问题，不是 r4 的序列化超限或句柄绑定遗漏。

输入包记录 Windows 契约测试通过，真实提权 ACL 用例未 opt-in、为 `SKIP`。本次仅做只读核查，未执行命令或修改文件。

RE-REVIEW: FINDINGS

## Disposition (user ruling A″ dual-track B closeout)

- r5 remains Medium+ => per user ruling A″ item 4, closeout path B: register residuals item by item (report §7/§11 explicit list + r5 FINDINGS status truthfully recorded), no pass claim / no unlock claim; then proceed with ⑧a → ⑨ → ⑧b → ⑧c → ⑩ under the same previously-authorized flow.
- No extra round; no unreviewed post-r5 code changes; r5 findings are residuals, not fixed in this slice.
- ⑥ r3 HIGH remains RESIDUAL per user ruling A′.
- Elevated ACL/admission proof leg and BYOK secret leg remain user-executed / UNCOVERED; formal admission state absent; ② production false.

`RE-REVIEW: FINDINGS`
