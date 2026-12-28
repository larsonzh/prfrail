三处整改都与 r3 diff 对得上，正式安装门禁也确实在创建 witness 之前。② 的验证日志未进入提权安装路径，我会在结论中把这一点与静态复审判定分开。

RE-REVIEW: PASS

**M-2 / M-3 / L-1 闭合判定**
- **M-2 CLOSED**：[N-2b:2613](internal/adapters/p133_admission_proof_windows_test.go#L2613) 和 [N-4:2640](internal/adapters/p133_admission_proof_windows_test.go#L2640) 均保存 `t.Run` 的返回值。无备用账户时，[N-2b 的 `Skipf`:2621](internal/adapters/p133_admission_proof_windows_test.go#L2621) 不记失败，`t.Run` 返回 `true`，不阻断 N-4，也不会单独阻断 Step 7。任一子测试失败，[父测试门禁:2751](internal/adapters/p133_admission_proof_windows_test.go#L2751) 即终止执行，早于[写正式 witness:2766](internal/adapters/p133_admission_proof_windows_test.go#L2766)和[正式 `-Set`:2768](internal/adapters/p133_admission_proof_windows_test.go#L2768)。
- **M-3 CLOSED**：[首写读回:2663](internal/adapters/p133_admission_proof_windows_test.go#L2663) 不只依赖 `written=true`：它从临时文件读取并解码，核对首份 proof 的时间戳和两个域摘要。读回或核对失败会在[第二次 `-Set`:2695](internal/adapters/p133_admission_proof_windows_test.go#L2695) 前终止，因此第二次调用不能靠首次创建文件而通过。写后[对第二份 proof 的核对:2721](internal/adapters/p133_admission_proof_windows_test.go#L2721)仍保留。
- **L-1 CLOSED**：[读取失败:483](internal/adapters/p133_admission_proof_windows_test.go#L483)仍使测试失败，但只输出固定诊断，不打印原始 I/O 错误或路径；[sentinel 字节比对:485](internal/adapters/p133_admission_proof_windows_test.go#L485)保留。

**剩余发现**
收窄范围内无剩余发现，无 Medium+。

**额度与说明**
本轮为第 2 次复审，额度已用尽。只读核对了 [tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-code-r3.diff](tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/04-reviews/07-code-r3.diff) 与相关源码，未修改文件；指定路径未找到 r2 报告，按委托中的判据复核。

② 自报 `gofmt -l` 无输出，`go build ./...`、`go vet ./...` 均退出 0，定向测试 39 PASS、1 SKIP、0 FAIL。本轮未重跑；`ProofWindows` 被跳过且日志显示 `installAllowed=false`，因此本结论不代表正式提权安装路径已实机验证。