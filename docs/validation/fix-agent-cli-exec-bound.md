# P113 报告：`FIX-AGENT-CLI-EXEC-BOUND`（可执行体绑定上限修复 · 停于 ⑩ 不提交）

- 切片：`FIX-AGENT-CLI-EXEC-BOUND`（P113）· 分级 `[SLICE]` · 规模 M · 中高风险（安全语义 / 机器状态 / 探针路径）
- 日期：2026-12-05 · 主控起跑 = `DeepSeek V4 Pro (deepseek)` Max · ⑧a 载体 = `DeepSeek V4.1 Flash (deepseek)` High
- 基线：HEAD = origin = `b95b4be` · 准则 v1.95 未升版 · 探针 0 · GLM 0

## 1 结论

- 修复完成：`CopilotCLIExecutableMaxBytes`（`internal/adapters/ai_probe_copilot_executor.go`，导出）与 `managedExecutableMaxBytes`（`internal/guard/executable_binding.go`）由 `64 << 20` 提至 `256 << 20`（268435456 字节）；真实 pinned CLI 的 144,796,448 字节重新进入准入范围。
- 同步面：`ai_install_proof.go:431` 与两枚 P83 测试的常量引用随改名切换；`internal/console/ai_test.go` 的超限断言改用 `adapters.CopilotCLIExecutableMaxBytes + 1`，常量再漂移会让该子测试直接变红。
- 回归：新增两包双向测试——上限 ±1、恰处边界、字面量哨兵、打开期拒绝文案与句柄 nil、Windows rename 句柄释放控制。
- **fail-closed 与防 DoS 语义逐字保留**：`allowTruncation=false`、`size > bound` 打开期拒绝、摘要覆盖整对象；上限提高只放宽“哪些对象可参与身份证明”。
- **契约零改动**：`docs/CONTRACTS{,_EN}.md` 与 `schemas/**` 零触碰；P112 结构性阻断解除，可从 C1 复跑。
- 审查链 ①②③⑤⑥⑦ 与 Neon 交叉复核全部收口；R = 0、D = 0、漂移计数 0。

## 2 范围与边界

- 代码面：`internal/adapters/ai_probe_copilot_executor.go`、`internal/adapters/ai_install_proof.go`、`internal/guard/executable_binding.go`、`internal/console/ai_test.go`、两枚 P83 测试与两枚新增 P113 测试。
- 文档面：`docs/t027/REMAINING_SLICES{,_EN}.md` 的 P113 段、本报告对与证据包 `docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/`；`.go` 与报告对合计 = 8 个代码文件 + 2 个文档文件（清单见 §11）。
- 未触：`docs/CONTRACTS{,_EN}.md`、`schemas/**`、`tools/gates/**`、准则 v1.95、门表、CHECKLIST、P112 挂起 27 件。
- 编码与行尾：本报告对 = UTF-8 with BOM + LF；`.go` = UTF-8 without BOM + LF（G4a PASS）。

## 3 实现摘要

- 上限取值（停点 1 A）：固定 256 MiB，覆盖 144 MiB 真实镜像并留约 1.85 倍余量；不引入参数化分支，避免新的可配置面。
- 导出常量：`CopilotCLIExecutableMaxBytes` 取代包内 `copilotCLIExecutableMaxBytes`，使 console 的超限断言能引用同一上限而不是复制字面量。
- 守卫侧：`managedExecutableMaxBytes` 同步提至 256 MiB，守卫注释写明“只放宽准入对象、拒绝与不截断语义不变”。
- 新增测试（adapters）：`TestP113ExecBoundConstantsArePinned`、`TestP113ExecBoundAdmitsAtCap`（上限减一 / 恰处上限）、`TestP113ExecBoundRefusesOverCap`。
- 新增测试（guard）：`TestP113GuardExecBoundConstantIsPinned`、`TestP113GuardAdmitsAtCap`、`TestP113GuardRefusesOverCap`（含打开期文案与句柄 nil 断言，Windows 下追加 rename 控制）。
- 事实性说明：字面量哨兵是对“漂移”的唯一可证伪点——双向边界测试的尺寸与上限同源，常量漂移时仍为绿。

## 4 审查链与停点

| 步骤 | 角色载体 | 模型 | 轮次 | 结果 |
|---|---|---|---|---|
| ① 修复方案书 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` UI Max | 1 | `DESIGN: DONE` |
| 停点 1 | 用户 | — | — | 2026-12-05 裁定 a–e 整批采纳（A 固定 256 MiB + 导出常量 + 盲审不抽 + 防漂移条款） |
| ② 实现 | `prfrail-implementer` | `DeepSeek V4.1 Flash (deepseek)` | 4 | 主轮 + 修复轮 1（⑥ 三发现）+ 修复轮 2（⑦ r1 四发现）+ 注释修复轮 |
| ③ 核对 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 1 | 7 项全 PASS，变异抽查已还原 |
| ⑤ 预审 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1 | `PRE-REVIEW: PASS`（无 Medium+；Info/Low 若干） |
| ⑥ 独立扫描 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | 3 | r1 `FINDINGS` → r2 `PASS` → r3 合规重发 `PASS` |
| ⑦ 终审 | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 4 | r1 `FINDINGS` → r2/r3 `PARTIAL` → r4 `FINDINGS`（M3.2 未闭，额度用尽升级用户） |
| ⑦ Neon | `independent-reviewer` | `Gemini 4 Neon (copilot)` Extra High | 1 | 授权例外 1 读：M3.1/M3.2/M3.3 全闭合（`CROSS-CHECK: PASS`），补记 Low-CC1 / Low-CC2 |

- 停点 1 五项候选 a–e 全部落入裁定：上限方案、同步面、契约先行判定、规模与 ⑦ 档位、防漂移条款。
- ② 每轮变异自检均走「红 → 还原 → 复绿」；③ 七项 PASS 覆盖常量、双向边界、拒绝文案、句柄与 rename。
- ⑦ 四读：r1 报 M1/M2/M3（Medium）与 L1/L2/L3（Low）+ I1（Info）；r2、r3 为 `PARTIAL`；r4 判 M3.2 未闭并触发停止条件⑤（额度用尽）。
- 用户裁定（2026-12-05）：⑥ 第 3 次合规重发（§7.5 额度内，零例外）与 Neon 补 1 读（§7.8.3 用户授权行例外，四要素 = 裁决人用户 / 日期 2026-12-05 / 理由 Neon 必配义务 / 依据裁定二.2.b）一并授权。
- 该例外**不得作先例**；同类计数 = ⑦ 额度例外第 4 例（§7.5 修订义务仍待用户排期，OB-157 触发）。
- 防漂移（停点 1 e）：②③⑤⑥ 与 Sol 四读、Neon 一致判「不触发」——digest / FileID 比对、`requireSameExecutableFile` 与停机机制逐字未动。
- 盲审 = 不抽：P112 已裁定抽 1 次并随其复跑履行；本片改字节上限而非判定逻辑，① 判定未命中 §7.7 触发词。
- ⑥ 第 3 轮结论行与五段标题按序转录如下，正文由主控在 ⑧b 从归档补入，本稿不代拟。

```sixstage
## Section A
INDEPENDENT SCAN: PASS
审查对象：P113 最终形态，6 个改动文件与 2 个新测试。

## Section B
无 Medium+ 发现

## Section C
- 两个常量均锁定为 `256 << 20`（256 MiB）；同步面均已切到新常量。
- 越界哨兵覆盖恰好上限、上限减一字节及上限加一字节。
- fail-closed、拒绝截断及无句柄泄漏保持成立。
- P83 两向回归中只有常量引用同步，无身份判定逻辑改动。

## Section D
- `05-snapshot/` 六件快照齐全。
- 快照记录 8 文件 SHA-256 独立复算，`mismatch_total=0`。
- 定向回归 `go test -run 'TestP113|TestP83' ./internal/adapters ./internal/console ./internal/guard` 全绿。
- P113 新测试与快照中的聚焦测试均通过。

## Section E
结论范围与上一轮 PASS 一致：256 MiB 常量、同步面、哨兵、两向回归及 fail-closed 均成立。

INDEPENDENT SCAN: PASS
```

> 注记：围栏内为 ⑥ 第 3 轮原文（逐字归档件 `04-reviews/06-independent-scan-r3.md`）；本稿未改动任何字样。

## 5 偏离与登记

- 偏离 a（② 两条 Minimal）：守卫拒绝测试补「byte bound」文案断言与小图对照 = 断言形态增强；题面要求的字面变异不可行，改为两条真可证伪变异。
- 偏离 b（归档纪律）：⑦ r2/r3/r4 回执未即时落盘（§13.1.13），已补落逐字归档并如实登记；本片派单模型无漂移（漂移计数 0）。
- 偏离 c（门禁中态）：④ tree 作用域 G8-a 中态红——两证据包 MANIFEST 未建；由 ⑨ 建 MANIFEST + SHA256SUMS 收口。
- 偏离 d（额度例外）：Neon 补 1 读见 §4 用户裁定与证据件 `04-ruling-7-stop-neon.md`。
- 计数：**R = 0、D = 0**；无中途中止。

## 6 契约与安全

- 契约面：`docs/CONTRACTS{,_EN}.md` 与 `schemas/**` 零改动；协议先行判定（停点 1 c）结论为 §1.4 不触发。
- 契约口径句（⑦ L3）：不改变协议约束，但改变部分输入的可观察准入结果。
- EN 同位：`The protocol constraints are unchanged, but the observable admission outcome changes for some inputs.`
- I1 勘误（③ 原件保留、报告附注）：③ 原件「`requireSameExecutableFile` 零 diff」表述欠准；实际 = 判定逻辑零变化，绑定调用实参随常量改名。
- EN 勘误同位：`The comparison logic is unchanged; the bounded-open call now uses the exported limit constant.`
- 安全语义保留：打开期 `size > bound` 拒绝、`allowTruncation=false` 永不降级为前缀摘要、摘要覆盖整对象；拒绝路径不返回句柄。

## 7 低风险与观察

- Low-CC1（Linux 安装源校验）：`bound.ReadAll()` 把整文件读入内存；上限提至 256 MiB 后，144.8 MiB CLI 的峰值约 280–320 MiB。fail-closed 不变；建议 P112 Linux VM 实测关注内存余量，必要时另立切片改 ELF 头定界读。
- Low-CC2（审阅深度）：⑥ r3 的 Section D/E 偏薄，由 Sol 四读与 Neon 交叉复核补偿。
- 错误文本数字变化：67108864 → 268435456，错误分类闭集不变。
- 测试耗时上升：adapters 约 45–77 s、guard 约 8–16 s；稀疏流读，无内存物化。

## 8 机械读数

- 三作用域（`--all --skip-base`，⑨ 实读）：tree / index / ci 均 `TOTAL_FAIL=0`。
- SELFTEST：`PASS 820/820`（不变；本片未触 `tools/gates/**`）。
- base：`go build ./...` / `go vet ./...` / `go test -count=1 ./...` 全绿（15 包 ok、0 FAIL）。
- 双语六形状与 numstat：台账对 +46/-0 对 +46/-0、报告对 +194/-0 对 +194/-0，逐行形状全等。
- G4a OK（变更集 67 项、证据树排除 55 项）；G4b `newCjk=474 unknown=[]`（零白名单追加）。
- G6 全 PASS；G7-b 工件行 134 条 OK；G7-f 2 个 sixstage 围栏完整；G8-a 55 路径 OK；G8-b 2 包自洽（P112 挂起包 + 本片包）。
- 三作用域 `--all --skip-base` 读数、SELFTEST 值、G4b 新字读数、numstat 对称与六形状，均由 ⑨ 实读回填；本稿不预填数字。

## 9 提交与 CI

- 主提交 `dac8a33`（`feat: raise the agent executable binding cap to 256 MiB (P113)`，67 件 +3807/-14）已推 `origin/main`（SSH，`b95b4be..dac8a33`；未推 gitee）。
- CI run `47497447057`（head `dac8a33`，attempt 1）：conclusion `success`；`Go ubuntu-latest` => success、`Go windows-latest` => success；dispatch 专用三作业常态 skipped。
- 双腿 `Gates` 实测：`SELFTEST: PASS 820/820`、`GATE REPORT scope=ci changed=67`、`TOTAL_FAIL=0`。
- 包级 `ok`：ubuntu `Test` 15 ok + `Race` 6 ok；windows `Test` 15 ok；`FAIL` 0（目标包 `internal/adapters` 与 `internal/guard` 两腿均实际执行并 ok）。

## 10 下一步建议

- P112 从 C1 复跑：a–e 原裁定、盲审抽 1、8 次付费 / 190 premium 沿用。
- 次级阻断 = 管理员只读安装目录，需用户按需准备。
- §7.5 修订片义务（OB-157 触发）仍待用户排期。

## 11 变更清单（artifacts）

```artifacts
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/fix-agent-cli-exec-bound.md	repo
docs/validation/fix-agent-cli-exec-bound_EN.md	repo
internal/adapters/ai_install_proof.go	repo
internal/adapters/ai_probe_copilot_executor.go	repo
internal/adapters/p83_fixround5_tester_test.go	repo
internal/adapters/p83_fixround6_tester_test.go	repo
internal/adapters/p113_exec_bound_tester_test.go	repo
internal/console/ai_test.go	repo
internal/guard/executable_binding.go	repo
internal/guard/p113_exec_bound_tester_test.go	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/00-briefing.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/input-list.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/freedom-list.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/01-arch/01-arch-design.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/02-stop1-candidates.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/03-ruling.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-ruling-7-stop-neon.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/02-impl/02-implementer-receipt.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/03-checks/03-tester-receipt.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/07-final-review-r1.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/07-final-review-r2.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/07-final-review-r3.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/07-final-review-r4.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/07-neon-cross-check.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/05-snapshot/01-final-diff.txt	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/05-snapshot/02-mech-readings.txt	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/05-snapshot/03-tests.txt	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/05-snapshot/04-change-list.txt	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/05-snapshot/05-p112-baseline.txt	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/05-snapshot/06-hash-recheck.txt	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/MANIFEST.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/SHA256SUMS.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/MANIFEST.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/SHA256SUMS.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/00-briefing.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/01-arch/01-arch-design.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-stop1-candidates.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-vm/00-step0/00-step0-transcript.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-vm/00-step0/01-probe-scripts.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-vm/02-execution-notes.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-vm/02-probe-ledger.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-vm/03-carrier-drift-impact.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-vm/04-blocked-2-adjudication.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-vm/replay.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-step0/00-step0.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-step0/01-pinned-cli-identity.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-step0/02-install-source-verifier.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-step0/03-acl-capability-probe.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-step0/04-cli-flags.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-execution-notes.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1/01-stdout.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1/02-stderr.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1/03-out-record-absent.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c2/00-credential-probe.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/chain-host.json	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/replay.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/03-ruling.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-ruling-blocked.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/freedom-list.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/input-list.md	repo
```

SLICE: READY_FOR_REVIEW
