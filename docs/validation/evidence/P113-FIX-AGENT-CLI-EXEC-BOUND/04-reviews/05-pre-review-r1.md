# P113 FIX-AGENT-CLI-EXEC-BOUND · ⑤ 预审回执（04-reviews · 2026-12-05）

> 载体 = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（operator UI Max）。额度 = 1 终审 + 1 整改后复审（§7.5 预审员行）。本轮 = 终审轮。

## 结论行：`PRE-REVIEW: PASS`（无 Medium+ 发现；无需整改复审轮）

## 复验读数（③ 关键项）

- `go build ./...` exit 0；`go vet ./internal/adapters ./internal/guard ./internal/console` exit 0。
- `TestP113ExecBoundAdmitsAtCap` / `RefusesOverCap` PASS/PASS（0.35s / 0.01s）。
- `TestP113GuardAdmitsAtCap` / `RefusesOverCap` PASS/PASS（0.71s / 0.01s）。
- `TestAICheckRefusesReceiverMismatchWithoutReadingStore` PASS（`receiver-binding-refuses-…` 子测试绿；第二子测试为既有 P85/F4 豁免 SKIP，非本片引入）。
- 三包全量全 ok。

## 逐项核对

1. §3 一致性 ✅：两常量均 `256 << 20`；全仓 `.go` 小写旧名零残留；`ai_test.go:495` 引用导出常量 +1；两包双向回归照 §3.3 落地；F-1 已修（`CONTRACTS.md:222`）；F-2 锚点准确。
2. fail-closed / 防 DoS ✅：`allowTruncation=false` 逐字未动；`size > bound` 拒绝路径未动；摘要覆盖整对象。
3. 防漂移条款（裁定 e）✅：diff 38 行（+24/−14）逐行对账——仅上限数值/可见性/断言/注释；digest 与 FileID 比对逐字未动；`requireSameExecutableFile` 仅常量参数改名；停机机制零触及。**不触发盲审重议。**
4. 回归测试质量 ✅：cap±1 两向齐备；哨兵有证伪力（`ErrBoundArtifactExceedsBound` + `ErrExecutableBinding` + "byte bound" 文本）；小图对照确认文本特异性；稀疏 O(1)；build tag 正确。
5. 范围边界 ✅：CONTRACTS / schemas / gates 零改动；P112 挂起件未触碰；台账 P112 段非本片改写。
6. ② 两条偏离可接受 ✅：守卫测试补 "byte bound" 断言 + 小图对照 = 修复 §3.3 原设计缺口（同哨兵无法区分 bound 拒绝与 digest 拒绝）；属裁定 b 授权口径内（断言形态增强），非 D 级偏离。

## 发现清单（均 Info/Low，无 Medium+）

- [Info] ③ 核对回执未落盘证据目录（现已在 `03-checks/` 归档）。
- [Info] 台账工作区同时携带 P112 段与本片 P113 段；⑩ 暂存须精确 `git add`，勿扫入 P112 段。
- [Info] 台账 CN 两处「断 言」词内空格（`:2947`、`:2970`）；⑨ 前顺手修正。
- [Low] 守卫超限测试的 rename 哨兵在 Linux 腿空转（rename 是目录项操作，不因 fd 未关而失败）——仅 Windows 有证伪力；无假阳性、恒绿；建议注释标明平台差异。§3.3 原设计即此手法，不阻塞。
- [Info] cap 恰处边界（`size == bound`）无直接测试；由 `>` 比较式决定、变异契约已覆盖，不阻塞。
- [Info] 守卫上限提至 256 MiB 扩大所有受管可执行体接受域；方案书 §2.5 已论证、裁定接受，登记备查。

## 风险

- 不触发停止条件；防漂移条款未命中；R/D 维持 0/0。
- 建议 ⑧a 将 [Info] 1 与 [Low] 1 写入报告备注。
