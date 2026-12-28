# P145 ④ 集成最终态补记（fix1–fix4 后）

> 说明：`summary.md` 与 `build.txt`/`vet*.txt`/`gofmt.txt`/`test-all.txt`/`protected-paths.txt`/`encoding.txt` 已按 **fix4 后最终代码状态**刷新（覆盖了 ④ 首跑读数）；本文件记录最终态读数与变更来源。

## 最终态命令结果（2026-12-28，fix4 后）

| 检查 | 命令 | 退出码 | 结果 |
|---|---|---|---|
| 格式 | `gofmt -l internal/tickets internal/adapters internal/console` | 0 | 空（`gofmt.txt`） |
| 编译 | `go build ./...` | 0 | 无输出（`build.txt`） |
| 静态检查 | `go vet ./...` | 0 | 无输出（`vet.txt`） |
| c6slot 面包 | `go vet -tags c6slot ./internal/console ./internal/adapters` | 0 | 无输出（`vet-c6slot.txt`） |
| Linux 交叉 | `GOOS=linux go vet ./internal/...` | 0 | 无输出（`vet-linux.txt`） |
| 全量测试 | `go test -count=1 ./...` | 0 | 15 个 `ok`、0 个 `FAIL`（adapters 353.821s / console 43.684s / tickets 11.399s；`test-all.txt`） |
| 保护面 | `git diff --stat HEAD -- <冻结 8 件> schemas testdata tools cmd .github` | 0 | 空（`protected-paths.txt`） |
| 编码 | node 变更/新增文件核验 | 0 | `scanned=49 violations=0`（`encoding.txt`）、`FAIL=0` |

## 变更来源（fix1–fix4）

- fix1（③ r1 F-1 Medium）：`CLI.observeAgentRunnerOptions` test-only 观察钩子 + console 接线断言（闭合假绿）。
- fix2（⑥ r1 F-1 Medium）：`OpenDurableCostLedgerAt` 锁内改走 exists-only `openExistingLocked`，绝不进 `bootstrap` 创建分支/不写 `.init`。
- fix3（⑥ r2 finding 2 Medium）：绝对路径归一、`Lstat` 终名 symlink 拒绝、regular-file 拒绝、`EvalSymlinks` 锁路径归一；新增相对路径/符号链接/父目录别名/FIFO 测试。
- fix4（⑥ r3 finding 1–3）：新增 `ReadDurableCostLedgerAt`（安全读取入口，CLI 改用）+ 平台 open helper（`O_NOFOLLOW|O_NONBLOCK` / Windows `os.Open`）+ 平台 hardlink-count helper（拒绝硬链接别名）；读写/锁统一 resolved realpath；T13 更新 + hardlink/read 测试。
- ⑥ r2 finding 1（HIGH，读侧 admission/dispatcher/reconfirmer / durable 确认前缀）未改：属已裁候选 A 范围外（见 `04-reviews/07-input-package.md` §处置，交 ⑦ 裁定）。
