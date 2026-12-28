RE-REVIEW: FINDINGS

**M-1 / L-1 闭合判定**
- **M-1：选测缺口已 CLOSED，完整验收仍被下述两项 Medium 阻塞。** [冻结 runner](docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/run-elevated.ps1#L22) 选中的父测试现在会在 Step 7 前运行 [N-2b](internal/adapters/p133_admission_proof_windows_test.go#L2613) 和 [N-4](internal/adapters/p133_admission_proof_windows_test.go#L2640)。N-2b 选取非操作员、非绑定主体的本地 SAM 账户，仅替换主体字段和时间戳，并按新 proof 字节生成匹配的 witness。无备用账户时，[`t.Skipf`](internal/adapters/p133_admission_proof_windows_test.go#L2621) 只跳过该子测试，不中止 N-4 或 Step 7。两项子测均显式传临时 `-StatePath`，不直接触碰正式状态；N-4 仅读取 `outDir` 里的原 proof，不新增清单项。
- **L-1：未完全 CLOSED（Low）。** [无回显解码](internal/adapters/p133_admission_proof_windows_test.go#L423) 不再转储原始响应、结果对象或 setter 的错误文本。[两个拒绝 helper](internal/adapters/p133_admission_proof_windows_test.go#L443) 均保留 exit 1、逐字 `error`、布尔 `ok=false`，以及状态不存在或 sentinel 逐字节不变的断言。但 [sentinel 读取失败](internal/adapters/p133_admission_proof_windows_test.go#L483) 仍用 `%v` 输出原始 I/O 错误，可能带用户目录路径。建议改为固定诊断，保留读取失败即失败的断言。

**新发现**
- **Medium M-2：子测试失败后仍会安装正式状态。** 两次 `t.Run` 的返回值都未检查；子测试的 `Fatal` 会让父测试最终报红，但不会停止父函数。代码仍会进入 [Step 7](internal/adapters/p133_admission_proof_windows_test.go#L2727)，并在 [正式 `-Set`](internal/adapters/p133_admission_proof_windows_test.go#L2740) 写入持久状态。应在两个子测试都结束后、创建正式 witness 前检查失败状态；真实失败阻止安装，`SKIP` 仍允许后续执行。无需改冻结 runner 或 Step 7 原有断言。
- **Medium M-3：N-4 未证明第二次写入替换了已有状态。** [首写](internal/adapters/p133_admission_proof_windows_test.go#L2657) 只验 exit 0 和 `written=true`；直到[第二次写完](internal/adapters/p133_admission_proof_windows_test.go#L2691) 才读盘。若首写误报成功但未落盘、第二次实际是首次创建，本例仍能通过。建议在第二次 `-Set` 前读回临时状态并核对第一份 proof，保留现有第二份值、临时文件零残留及 `-Status` 断言。

**UNCOVERED**
N-2a、N-2b、N-3（含正式 Step 7）和 N-4 均无真实提升读数。N-2a 需另走提升无凭据的契约测试分支；N-2b 的 `SKIP` 不能算覆盖。② fix2 自报格式、编码、build、vet 和非提升定向测试通过，正式父测试因未 opt-in 跳过。对照 [r2 diff](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/06-code-r2.diff#L1)，未见其他 Medium+、冻结件改动或普通 CI 拒绝路径变化。本轮只读，未修改文件，未重跑测试。

**可证伪性说明**
N-2b 命中时，误放行、非逐字拒绝、错误的 `ok` 或意外建档都会使断言失败。N-4 已能检出第二次写入失败、仍保留第一份值、临时文件残留或状态回读无效；补齐首写读回后，才能独立证明发生了替换，仍不等同于验证崩溃原子性。提升验收应看命名子测试和正式 Step 7 的结果，不以包级 `ok` 代替。