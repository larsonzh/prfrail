# P145 ④ 集成与门禁摘要

- 切片：P145 `S2-COST-LEDGER-PERSISTENCE`；日期：2026-12-28；阶段：④ 集成（主控执行）。
- 基线：HEAD = `7ce641b`（未变）；工作区 = 步骤 0 + 停点 1 裁定 + ADR-071 + ② 实现/fix1..fix5 + ③ 报告/回执 + ⑤ 预审 + ⑥ 三次扫描 + ⑦ r1 报告 + 04-integration 日志（fix5 后刷新，详见 `fix5-final-state.md`）。
- 说明：`GOOS=linux go vet` 的对向覆盖范围为 `./internal/...`（`./...` 含 `tmp/P135-S2-REAL-DISPATCH-PILOT/probe` 的 Windows-only `syscall.NewLazyDLL`，属冻结工作集，非本片改动；单独记录于 `vet-linux.txt`）。

## 命令与结果

| 检查 | 命令 | 退出码 | 结果 / 证据 |
|---|---|---|---|
| 格式 | `gofmt -l .` | 0 | 原始输出仅列 2 个范围外 P135 临时文件（`gofmt.txt`）；本片文件为空（`gofmt-slice.txt`） |
| 编译 | `go build ./...` | 0 | 无输出（`build.txt`） |
| 静态检查 | `go vet ./...` | 0 | 无输出（`vet.txt`） |
| c6slot 面包 | `go vet -tags c6slot ./internal/console ./internal/adapters` | 0 | 无输出（`vet-c6slot.txt`） |
| Linux 交叉 | `GOOS=linux go vet ./internal/...` | 0 | 无输出（`vet-linux.txt`） |
| 全量测试 | `go test -count=1 ./...` | 0 | 15 个 `ok`、0 个 `FAIL`（adapters 350.613s / console 38.852s / tickets 7.773s；`test-all.txt`） |
| 契约测试 | `npm --prefix tools/contracts test` | 0 | tests 4 / pass 4 / fail 0（fixtureCount 157 断言通过；`contracts.txt`） |
| 保护面 | `git diff --stat HEAD -- <冻结 8 件> schemas testdata tools cmd .github` | 0 | 空（`protected-paths.txt`） |
| 编码 | node 变更/新增文件核验（BOM/LF 规则） | 0 | 原始尾行见 `encoding.txt`（⑧b 定稿按最终字节重算） |

## 事实包

- ③ r1：`VERIFY: FINDINGS`（F-1 Medium 覆盖缺口 + F-2 Low 收窄）；report 见 `03-verify/tester-report-r1.md`。
- ② fix1：闭合 F-1（`CLI.observeAgentRunnerOptions` test-only 钩子 + console 断言）；F-2 Low 不改生产类型，仅登记收窄。
- ③ r2：`VERIFY: PASS`（F-1 闭合，独立 `-overlay` 变异复现红点；无新增 Medium+）；report 见 `03-verify/tester-report-r2.md`。
- 偏离登记：D-1 = ③ r2 清理时误删 `tmp/P145-S2-COST-LEDGER-PERSISTENCE/`（回执/脚本已由主控重建；证据包未受影响）；A-1 = 主控保存 r1 时短暂覆盖并当日恢复（详见 `tmp/P145-S2-COST-LEDGER-PERSISTENCE/deviation-log.md`，最终并入报告）。

## 后续阶段补记（fix5–fix8 后）

- ⑤ 预审 r1：`PASS`（0 Medium+）。⑥ 独立扫描 r1/r2/r3：3/3 额度用尽，均 `FINDINGS`；发现由 fix2/fix3/fix4/fix5 闭合；r2 finding 1 经 ⑦ r1 裁定为范围外后续片观察。
- ⑦ Sol 主读：r1 `FINAL REVIEW: FINDINGS`（H-1、M-1..M-4、L-1）→ fix5；r2 `RE-REVIEW: FINDINGS`（M-1/M-2/M-3/M-4/L-1 CLOSED；H-1 PARTIAL + 1 Low）→ fix6；r3 `RE-REVIEW: FINDINGS`（Low CLOSED；H-1 残余 High + 8.3 Medium + 同句柄 Low）→ ⑦ 复审额度 2/2 用尽，触发 ② 升级条款（`DeepSeek V4 Pro`，ADR-071 双语登记、下不为例）→ fix7（句柄身份固定、规范终名共享锁、同句柄采样测试）。
- ⑦ Neon 交叉 1：`CROSS-REVIEW: FINDINGS`（XR-01 Medium + XR-02 Low + XR-03 Low + XR-04 Info）→ fix8（测试预期规范化 + 短祖先场景测试 + Windows helper 包级 LazyProc/Find/有界缓冲；② 回退 Flash）→ XR-01/XR-02/XR-03 闭合，XR-04 于 ⑧a/⑨/⑧b 收口（见 `04-reviews/07-neon-findings-disposition.md` 与 `04-integration/fix8-final-state.md`）。
- fix8 后机械复核全通过：`gofmt.txt`（仅列 2 个范围外 P135 临时文件）/ `gofmt-slice.txt`（空）/ `build.txt` / `vet.txt` / `vet-c6slot.txt` / `vet-linux.txt` / `test-all.txt`（15 ok / 0 FAIL）/ `test-p145-verbose.txt`（PASS 41 / SKIP 4 / FAIL 0，含 console 2 条与 Windows 8.3 两例）/ `contracts.txt` / `protected-paths.txt` / `encoding.txt` / `hash-baseline-check.txt`。
