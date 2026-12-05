# P113 FIX-AGENT-CLI-EXEC-BOUND · ⑥ 独立扫描 r1（04-reviews · 归档 · 2026-12-05）

> 载体 = `independent-reviewer` + `MAI Code 2 Flash (copilot)`。额度 ≤3，本轮 = 第 1 次。结论 = FINDINGS（1 High + 1 Medium + 1 Low），第 2 轮 CLOSED 见 `06-independent-scan-r2.md`。

## Section A
- 扫描范围：方案书 §3 的验收基准；审查对象为 8 个 `.go` 文件。
- 已核对：6 个已跟踪改动文件、2 个新增测试文件；P112/P113 证据件、台账和剩余切片文档不计入代码范围。
- 已复跑：`go test -count=1 ./internal/adapters/ ./internal/guard/ ./internal/console/`，三包均 `ok`。

## Section B
- **High**：常量漂移哨兵缺失。±1 测试同时使用待测常量作为文件尺寸和绑定上限，常量降到 128 MiB 后两向测试仍可全绿。[adapters 测试:43](internal/adapters/p113_exec_bound_tester_test.go#L43) / [adapters 测试:62](internal/adapters/p113_exec_bound_tester_test.go#L62) / [guard 测试:63](internal/guard/p113_exec_bound_tester_test.go#L63) / [guard 测试:97](internal/guard/p113_exec_bound_tester_test.go#L97)
- **Medium**：Linux 句柄释放控制是假阳性面。测试同时标记 `windows || linux`，但 Linux 的 `Rename` 不受开放句柄阻止，因此漏关句柄仍可能在 Linux 下通过。[build tag:1](internal/guard/p113_exec_bound_tester_test.go#L1) / [重命名控制:105](internal/guard/p113_exec_bound_tester_test.go#L105)
- **Low**：「at cap」测试实际只覆盖 `cap-1`，未覆盖精确 256 MiB 和实现中的 `>=` 变异。[adapters 正向边界:40](internal/adapters/p113_exec_bound_tester_test.go#L40) / [guard 正向边界:60](internal/guard/p113_exec_bound_tester_test.go#L60)

## Section C
- 两常量均改为 `256 << 20`：探针侧 [ai_probe:29](internal/adapters/ai_probe_copilot_executor.go#L29)，守卫侧 [guard:35](internal/guard/executable_binding.go#L35)。
- 导出改名引用同步完成；`ai_test` 的溢出值引用导出常量：[ai_test:493](internal/console/ai_test.go#L493)。
- 当前实现未改动 `allowTruncation=false` 或摘要完整对象语义；守卫仍传 `false`：[guard:73](internal/guard/executable_binding.go#L73)。探针侧仅替换打开常量名：[probe:66](internal/adapters/ai_probe_copilot_executor.go#L66)，未改 `FileID/digest` 比对逻辑。
- 防漂移条款 e：**不触发盲审重议**。差异未触及身份判定、digest/FileID 比对或停机机制；只触及数字上限与测试/导出引用。

## Section D
- 可证伪性审计：现有 ±1 测试不能证伪常量仍为 256；需固定哨兵 `256 << 20`，再分别验证常量与固定边界。
- Linux 路径可证伪方式：平台分开断言句柄释放，或使用可检测文件系统句柄状态的机制。
- 精确 cap 可证伪方式：增加 `size=256<<20` 正向用例。
- 动态超限断言不能独立证明默认上限：[ai_test:493](internal/console/ai_test.go#L493)。

## Section E
- 未完全可验证：逐文件 gofmt/BOM/LF 的可见片段在终端回显中被截断，未能逐项保留为最终证据。
- 未运行真实 pinned CLI 候选；仅复跑目标包测试。
- 发现可由固定常量哨兵、Linux 句柄释放控制修复及精确 cap 用例推翻本轮 findings；实现回退到两个常量不等于 256<<20 或触及身份判定将推翻当前 PASS/非触发结论。

INDEPENDENT SCAN: FINDINGS
