RE-REVIEW: FINDINGS

## 一、F-1/F-2/F-4 闭合核对

- **F-1（Medium）未闭合：实现修正成立，跨提交回归仍缺。** [槽分类](internal/adapters/agent_runner_replay_store_c6_windows.go#L363)先读 16B 头；零载荷直接返回 `Empty`，非零载荷才核对总长。写者先写载荷、后提交头，且不重写已提交槽，因此已提交头不会再配到提交前的 16B 尺寸。[载荷读取](internal/adapters/agent_runner_replay_store_c6_windows.go#L338)使用同一份头的长度，不再二次 `Stat`。头和载荷走[同一重试函数](internal/adapters/agent_runner_replay_store_c6_windows.go#L414)，锁冲突耗尽透传 `ErrAgentRunnerReplayStoreConvergence`，非 corruption；稳定短头、坏 magic、超界、长度不符和非严格 JSON 的分类及诊断未变。缺口在[跨提交测试](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L890)：首次 flush 时载荷已写完，文件已长大。即使保留锁重试、把分类改回先 `Stat`，该测试仍可通过。应在 L/T 两臂用同步点钉住**持锁但尚未扩容**时读者已进入读取，再放行提交，验证最终载荷。
- **F-2（Medium）未闭合：叶节点拒绝成立，重开实测有缺口，另有 F-6。** [槽打开](internal/adapters/agent_runner_replay_store_c6_windows.go#L459)使用 `OPEN_REPARSE_POINT`，在同一已打开句柄上检查重解析点、目录和设备属性；属性查询失败或类型拒绝都会关句柄并返回 `ErrAgentRunnerReplayRootUnsafePath`。打开失败保留 `*os.PathError` 和 `fs.ErrNotExist` 识别。[首建](internal/adapters/agent_runner_replay_store_c6_enable.go#L229)和[重开](internal/adapters/agent_runner_replay_store_c6_enable.go#L269)均透传 unsafe；首建不会发布集合，两个分支都不会激活失败的新实例；写路径也在加锁和写入前拒绝。目录已覆盖首建、重开和写拒绝。但 [junction 臂](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L1103)只测首建；[重解析点重开臂](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L1070)依赖本机跳过的 `os.Symlink`。不能据此签认 junction 重开已实跑。
- **F-4（Low）闭合。** [拒绝测试](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L558)同时断言 L/T 的哨兵错误、完整错误串和空槽字节不变。[重开测试](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L308)让正式创建接缝一经调用即失败，并断言调用数为零；`os.SameFile` 和字节比较是补充，不再只靠内容相等推断未重建。

## 二、共享原语/R-C 回归与授权边界确认

[R/C 分派](internal/adapters/agent_runner_replay_store.go#L756)在 Windows 已激活 C6 的实例上确实使用同一原语，默认构建仍走普通路径。正常权限下，无竞争的普通空槽、有效已提交槽和稳定坏槽的结果不变。[写路径](internal/adapters/agent_runner_replay_store_c6_windows.go#L158)只消费三元返回的状态与错误，已提交仍返回 `fs.ErrExist`；[写锁等待预算](internal/adapters/agent_runner_replay_store_c6_windows.go#L496)仍为 5 秒，六个阶段 token 及顺序不变。读重试的 5 秒是**每次读取**的预算，不是整次槽读取的总时限。P134 的已激活实例复验失败后降为 `unproven`、保留槽读取的行为未改；L/T 也未提升耐久等级。

**授权边界：** R/C 的竞争读会从误报 corruption 改为等待成功或 convergence，异常叶节点会改报 unsafe。这两项是 r1 指向的定向纠错，但确实改变冻结 R/C 的可观测结果。原[停点裁定](docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/02-stop1/02-stop1-ruling.md#L10)采纳的是[原语零改动方案](docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/01-plan/01-proposal-r1.md#L15)，不能据此宣称已事先授权。应明确登记这两项例外；普通槽 ACL 语义变化不在此边界内。

**验证读数：** 本轮只读核对源码和落盘日志，未重跑命令，也未独立取得当前 `git diff HEAD -- internal/adapters`。磁盘聚焦日志为[默认 4.769s](tmp/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/focused-test-default.txt#L1)、[c6slot 22.269s](tmp/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/focused-test-c6slot.txt#L1)、[console 20.881s](tmp/P138-S2-LT-DURABILITY-SLOT-WIRING/05-gates/focused-test-c6slot-console.txt#L1)，与报送的 `6.721s / 26.019s / 3.501s` 不同。报送的 `gofmt`、build、vet、Linux vet 和 `p136native` 编译结果未独立复验。包级 `ok` 也不能证明子测未跳过；所列 c6slot 过滤式没有选中既有 `TestC6Slot*`。

## 三、新发现

- **F-6（Medium）：备份语义进入普通槽的实际 I/O 句柄。** [打开标志](internal/adapters/agent_runner_replay_store_c6_windows.go#L470)把 `FILE_FLAG_BACKUP_SEMANTICS` 用在最终交给读写的句柄上，而非仅用于属性判别。按 [CreateFileW 的权限语义](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-createfilew#parameters)，令牌已启用相应备份或还原特权时，该标志可能使原本被 DACL 拒绝的普通 R/C 槽成功打开。后续普通文件属性检查不能恢复这一拒绝。这是静态确认的条件性回归，不是本机实测。最小修正是把备份语义限于属性判别；实际 I/O 保持原常规权限打开，并在最终句柄上继续不跟随、核验叶节点。

## 四、结论

暂不进入 ⑧。修复 F-6，补齐扩容前跨提交回归及不依赖符号链接权限的重解析点重开验证，并确认 R/C 错误路径的授权例外。本轮未改文件、未暂存、未提交或推送。

RE-REVIEW: FINDINGS
