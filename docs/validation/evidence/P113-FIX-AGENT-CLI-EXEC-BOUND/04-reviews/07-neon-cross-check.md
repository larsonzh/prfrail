# P113 FIX-AGENT-CLI-EXEC-BOUND · ⑦ Neon 交叉复核（04-reviews · 逐字归档 · 2026-12-05）

> 载体 = `independent-reviewer` + `Gemini 4 Neon (copilot)`（Extra High）。本读 = 用户 2026-12-05 授权的收窄例外（§7.8.3 用户授权行；四要素见 `04-ruling-7-stop-neon.md`；不得作先例）。

CROSS-CHECK: PASS

### 一、逐项核验结论

| 核验项 | 结论 | 核心证据与锚点 |
|---|---|---|
| M3.1 状态清单 | PASS（已闭合） | 04-change-list.txt 保留 ` M` 前导空格与两列 XY 状态；SNAPSHOT MEMBERS 独立分区并标明非原样 porcelain。实时对账：代码面仍精确为 6 修改 `.go` + 2 新增 `.go`；捕获点后新增未跟踪件均属 P113 归档，无越界改动。 |
| M3.2 ⑥ 合规重发与闭合 | PASS（裁定闭合；附 1 条非阻断 Low） | 06-independent-scan-r3.md 为 ⑥ 第 3/3 次调用（额度内零例外），G7-f 结构合规：五段按序，两处 `INDEPENDENT SCAN: PASS` 位于 Section A 首行与块末，Section B 零 SEVERITY 行。r2 保持原件未动；04-ruling-7-stop-neon.md 裁定二.1 闭合 M3.2 且四要素齐备。⑧a 转录 sixstage 围栏时只取 Section A 至块末，归档头留围栏外。 |
| M3.3 独立哈希复算 | PASS（已闭合） | 06-hash-recheck.txt 已补齐全部 8 个 `.go` 文件的正斜杠路径与 64 位 SHA-256，逐路径核对 02-mech-readings.txt `mismatch_total=0`。 |
| 关键安全面（常量 + fail-closed） | PASS | 两常量锁定 `int64(256 << 20)`；全仓 `internal/` 无残留旧小写标识符或 `64 << 20` / `128 << 20`；两枚字面量哨兵非同义反复。打开期 fail-closed 全路径成立：`OpenBoundFile` / `OpenBoundDirFile` / 守卫 `NewBoundFile(..., false)` 均保持 `allowTruncation=false`，`info.Size() > bound` 打开期关句柄拒绝，`Hash` 有界流读超限拒出摘要。 |
| Sol 四读清单交叉验证 | PASS（无遗漏 Medium+；补记 2 条 Low） | M1/M2/L1/L2 均闭合；L3 与 I1 按裁定二.3 保留原件交 ⑧a 落实。未发现 Sol 遗漏的 Medium+ 项。 |
| 磁盘 SHA-256 独立抽查 | PASS（9/9 一致） | Get-FileHash 独立复算 8 个 `.go` + 1 个 P112 基线件，与快照逐字节一致。 |

### 二、防漂移判定

不触发盲审重议（零身份/所有权判定逻辑触碰）。探针侧仅重命名并上调常量及同步 4 处绑定打开实参；`actualFileID != approvedFileID`、`actualHash != approvedHash`、`VerifyAIInstallSource` 与向守卫透传 `ExecutableDigest`/`ExecutableFileID` 均零改动。守卫侧仅改常量值与注释；`NewBoundFile(..., false)`、同句柄摘要比对与 FileID 比对零改动。P83 回归与 console 测试仅同步导出常量引用。

### 三、交叉验证补充发现（均 Low / 非阻断，供 ⑧a 登记）

1. Low-CC1｜Linux 安装源校验存在整文件读入堆内存的 4× 放大（Sol 四读未覆盖）：`ai_install_proof.go:431` 上限提至 `256 << 20` 后，Linux 经 `ai_install_proof_unix.go:124 → installSourceInterpreterFromBound → bound.ReadAll()`（boundread.go:130 `io.ReadAll`）将整份 ELF 读入 Go 堆（144.8 MiB CLI 峰值约 280–320 MiB；256 MiB 上限峰值约 450–580 MiB）；`TestP113*` 未覆盖该路径。fail-closed 不变，修改超出 P113 最小范围 ⇒ 定 Low（跨片残留风险）；⑧a 登记并提醒 P112 Linux VM 实测关注内存余量，必要时另立切片改 ELF 头定界读。
2. Low-CC2｜⑥ r3 的 Section D/E 内容偏薄（非阻断）：Section D 缺「删守卫反例 + UNCOVERED」；Section E 未列「无法验证部分 / 推翻 PASS 条件」。G7-f 机械面全过、裁定二.1 已闭合 M3.2、⑥ 额度 3/3 已尽 ⇒ 记 Low 并由 ⑦ 终审与本交叉复核补偿，⑧a 如实注记。
3. Info×2：06-hash-recheck.txt 未带 CAPTURE 头行（8/8 与磁盘一致）；两测试辅助注释仍残留 `sparsely` 一词。

CROSS-CHECK: PASS
