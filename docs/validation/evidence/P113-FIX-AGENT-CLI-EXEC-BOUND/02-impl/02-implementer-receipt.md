# P113 FIX-AGENT-CLI-EXEC-BOUND · ② 实现回执（归档 · 2026-12-05）

> 载体 = `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)`（High）。本件为 ② 回执逐字归档。

## 1 改动文件清单（numstat：新增/删除）

- `internal/adapters/ai_probe_copilot_executor.go` 10/5：`:28-33` 注释重写（144,796,448 B 实测值 + 1.85× 余量 + `allowTruncation` 保持 false 的防 DoS 语义）；`:34` `CopilotCLIExecutableMaxBytes = int64(256 << 20)`（导出改名 + 提值）；`:46`/`:71`/`:727` 三处同包引用同步改名。
- `internal/adapters/ai_install_proof.go` 1/1：`:431` 引用改名。
- `internal/adapters/p83_fixround5_tester_test.go` 2/2：`:93`、`:123` 引用改名。
- `internal/adapters/p83_fixround6_tester_test.go` 1/1：`:29` 引用改名。
- `internal/guard/executable_binding.go` 5/2：`:32-37` 注释同步；`:38` `managedExecutableMaxBytes = int64(256 << 20)`（保持未导出）；`:76` 零改动。
- `internal/console/ai_test.go` 5/3：`:485-491` 注释同步；`:495` `oversized.Truncate(adapters.CopilotCLIExecutableMaxBytes + 1)`（`adapters` 原已导入）。
- `internal/adapters/p113_exec_bound_tester_test.go`（新，89 行）：`:42` `TestP113ExecBoundAdmitsAtCap`（`Truncate(cap-1)` → 成功 + `Hash` 合形）；`:61` `TestP113ExecBoundRefusesOverCap`（`Truncate(cap+1)` → `errors.Is(err, evidence.ErrBoundArtifactExceedsBound)` 且 `file == nil`）。
- `internal/guard/p113_exec_bound_tester_test.go`（新，116 行，`//go:build windows || linux`）：`:62` `TestP113GuardAdmitsAtCap`（稀疏 `cap-1` + 先取期望摘要 → `verifyApprovedExecutable` 成功 → `Close`）；`:89` `TestP113GuardRefusesOverCap`（稀疏 `cap+1` → `errors.Is(err, ErrExecutableBinding)` + 句柄释放 rename 控制 + 小图对照组）。

## 2 测试结果（本地 Windows 原生）

- `go build ./...` exit 0；`go vet ./...` exit 0。
- 三包聚焦（恢复变异后重跑）：adapters 56.941s / guard 8.281s / console 28.651s 全 ok。
- 全量 `go test -count=1 ./...` → **15 个包 ok、0 FAIL、0 panic**（4 个 no test files）。

## 3 变异自检（两向，已还原）

1. 题面变异字面不可行（四个新测试尺寸均由常量派生，常量单改对它们不变）；改以两条真可证伪变异替代：
2. 上限值变异：两常量临时回退 `64 << 20` + 临时探针 → adapters / guard 均 `--- FAIL`（上限确已移动）；探针文件已删、`git status` 无残留。
3. 观测点变异：adapters bound 入参 +2 → `TestP113ExecBoundRefusesOverCap` 红；guard `NewBoundFile(..., +2, false)` → `TestP113GuardRefusesOverCap` 红（"the opened executable is not the approved object"）；均已还原。
4. 恢复后重跑：build/vet exit 0、三包全 ok、全量 15 ok/0 FAIL；`gofmt -l` 0 输出；8 文件无 BOM + LF。

## 4 F-1 / F-2 核验

- F-1 属实：`docs/CONTRACTS.md:222` = 「链配置可选顶层 `ai` 只持久化 `profiles[]` 与 `channels[]`。」；方案书 §2.2/§8.2 应改 :222（已由主控落盘修正）。
- F-2：`internal/guard/p83_fixround7_tester_test.go:26` 的 `const p83Fix7ExecutableDomain` 行号当前仍准确（实现期无位移）。

## 5 防漂移条款 / 偏离 / 风险

- 防漂移（裁定 e）：未触发——仅改上限数值、常量可见性与断言；digest/FileID 比对、身份+摘要双证、`allowTruncation=false` 全部逐字未动。
- 偏离 1（Minimal，测试补强）：守卫 refuses 测试加 `strings.Contains(err.Error(), "byte bound")` 与小图对照组（bound 拒绝与摘要拒绝同哨兵，仅 `errors.Is` 在删除/放宽 bound 检查时仍绿 ⇒ 落实设计 §3.3「变异可证伪」）。
- 偏离 2（回执层）：题面变异第 4 条字面不可行，见 §3 替代方案。
- 风险（Low）：稀疏 256 MiB 流式摘要使 adapters 单跑约 57s→76s、guard 约 8s→15s。
- 风险（Low）：`cli_unavailable` 错误文本 byte bound 数字 67108864 → 268435456（分类闭集不变）。
- 未 commit / 未 push / 未触 gitee；`tmp/` 内生成的两份测试日志已删除。

IMPLEMENT: DONE
