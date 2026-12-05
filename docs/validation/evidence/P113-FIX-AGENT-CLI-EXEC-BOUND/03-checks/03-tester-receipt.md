# P113 FIX-AGENT-CLI-EXEC-BOUND · ③ 独立核对回执（归档 · 2026-12-05）

> 载体 = `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)`（High）。方式 = 只读 + 跑测试（变异抽查临时改新测试文件后已还原）；无生产代码改动、无 git 写操作。

| # | 核对项 | 结论 | 证据锚点 |
|---|---|---|---|
| 1 | 常量值与可见性 | PASS | `ai_probe_copilot_executor.go:34` `CopilotCLIExecutableMaxBytes = int64(256 << 20)`（导出）；`executable_binding.go:38` `managedExecutableMaxBytes = int64(256 << 20)`；MAX=268435456 ✓；全仓 `.go` 小写 `copilotCLIExecutableMaxBytes` 0 命中 |
| 2 | 同步面 | PASS | `ai_install_proof.go:431`；`p83_fixround5_tester_test.go:93,123`；`p83_fixround6_tester_test.go:29`；`console/ai_test.go:495` 引用导出常量 +1（非字面量） |
| 3 | 新回归测试（§3.3 两向） | PASS | adapters `:43-44` 准入 / `:62-63` 超限（哨兵 `ErrBoundArtifactExceedsBound`、`file == nil`）；guard `:1` build tag、`:63` 准入、`:97` 超限（`ErrExecutableBinding` + "byte bound" 文本哨兵 + rename 控制 + 小图对照）；复用 `p83Fix7ExecutableDomain`（定义 `p83_fixround7_tester_test.go:26`） |
| 4 | 防漂移（裁定 e） | PASS | diff 仅常量数值/可见性/断言与注释；`verifyApprovedExecutable` 全文零 diff；`requireSameExecutableFile` 零 diff |
| 5 | 范围边界 | PASS（附观察） | 8 文件全命中；CONTRACTS / schemas / gates 零改动；台账两文件 +44/−0 纯新增（含 P112 段，0 删除行 ⇒ P112 段未触碰） |
| 6 | 测试复跑 | PASS | 三包 ok（adapters 53.644s / guard 9.674s / console 27.176s）；`-run TestP113 -v` 4/4 PASS；`gofmt -l` 空；8 个 `.go` 无 BOM + LF |
| 7 | 变异可信度 | PASS（已抽查已还原） | adapters 入参 +2 ⇒ 红；guard 镜像 ⇒ 红；还原后 SHA256 与备份一致、重跑 ok |

## 防漂移判定

通过，无需盲审重议。身份/所有权判定三条（digest+FileID 比对、FileID→digest 复检、`allowTruncation=false`）逐字未动；改动方向 = 单调放宽接受面，>256 MiB 仍 fail-closed，摘要仍覆盖整对象、无前缀截断路径。

## FAIL / 风险

- FAIL：0；Medium+ 风险：0。
- 低风险观察 3 条：历史文档保留「64 MiB」表述（史实记录）；守卫 "byte bound" 断言依赖错误文案（fail-loud 可接受）；台账两文件 +44 行新增归属在 ⑧/⑩ 明确（P112 收口 or P113 起跑登记）。

TEST: DONE
