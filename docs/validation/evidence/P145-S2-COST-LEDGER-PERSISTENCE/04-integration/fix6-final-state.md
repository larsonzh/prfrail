# P145 ④ fix6 后最终状态（⑦ r2 残余 H-1 整改）

- 切片：P145 `S2-COST-LEDGER-PERSISTENCE`；日期：2026-12-28；阶段：④ 集成（fix6 后刷新；主控执行）。
- HEAD：`7ce641b`（未变）；索引：无暂存（`index-state.txt`）；冻结文件零改动（`protected-paths.txt` / `hash-baseline-check.txt`）。
- ⑦ r2 残余：**High H-1**（同句柄完整校验）+ **Low**（gofmt/encoding 摘要口径）——均已闭合。

## fix6 变更（② 实现，仅本片新增文件）

| 文件 | 变更 |
|---|---|
| `internal/tickets/durable_cost_ledger_path.go` | `resolveDurableCostLedgerPath` 只对父目录 `EvalSymlinks`、保留终名供无跟随打开；新增 `precheckDurableCostLedgerHandle`（锁前无跟随打开句柄校验后关闭，硬链接/符号链接/非普通文件拒绝不产生 `.lock`/`.init`）与 `verifyDurableCostLedgerHandle`（`file.Stat()` 普通文件 → `durableCostLedgerHandleLinkCount` 拒绝 0/>1 链接 → `os.SameFile`）；`ReadDurableCostLedgerAt` 在 `io.ReadAll` 前对实际读取句柄调用同函数；`openExistingLocked` 仍走加固读取 |
| `internal/tickets/durable_cost_ledger_links_windows.go` | 删除按路径 `os.Open` 的 `durableCostLedgerLinkCount`；新增 `durableCostLedgerHandleLinkCount(file *os.File)`：只用 `syscall.GetFileInformationByHandle(syscall.Handle(file.Fd()))` 的 `NumberOfLinks` |
| `internal/tickets/durable_cost_ledger_links_unix.go` | 同上，改为 `file.Stat()`（fd fstat）取 `*syscall.Stat_t.Nlink` |
| `internal/tickets/durable_cost_ledger_path_test.go` | `TestP145ReadDurableCostLedgerAt` 增 `hardlink` 子例；新增 `TestP145DurableCostLedgerHandleLinkCountReadsOpenedHandle`（同一打开句柄链接数 1→2；`ReadDurableCostLedgerAt` 以 "hard links" 拒绝；字节不变；无 `.lock`/`.init`） |

- 无生产接口变更；未改冻结 8 件、`internal/console/*`、`internal/adapters/*`、schemas、fixtures、docs、CONTRACTS、tools。
- 同句柄判定链：父目录 realpath + 原终名 → 无跟随打开（Windows `FILE_FLAG_OPEN_REPARSE_POINT` 且句柄属性拒绝 `FILE_ATTRIBUTE_REPARSE_POINT`/`FILE_ATTRIBUTE_DIRECTORY`；Unix `O_NOFOLLOW|O_NONBLOCK|O_CLOEXEC`）→ 同句柄`类型/链接数=1/SameFile` → 读取/解码。

## 命令与结果（fix6 后）

| 检查 | 命令 | 退出码 | 结果 / 证据 |
|---|---|---|---|
| 格式（原始） | `gofmt -l .` | 0 | 仅列 2 个范围外 P135 临时文件（`tmp/P135-S2-REAL-DISPATCH-PILOT/{gen,probe}/main.go`）；`gofmt.txt` |
| 格式（本片） | `gofmt -l <12 个本片 Go 文件>` | 0 | 无输出（`gofmt-slice.txt`） |
| 编译 | `go build ./...` | 0 | 无输出（`build.txt`） |
| 静态检查 | `go vet ./...` | 0 | 无输出（`vet.txt`） |
| c6slot 面包 | `go vet -tags c6slot ./internal/console ./internal/adapters` | 0 | 无输出（`vet-c6slot.txt`） |
| Linux 交叉 | `GOOS=linux go vet ./internal/...` | 0 | 无输出（`vet-linux.txt`） |
| 全量测试 | `go test -count=1 ./...` | 0 | 15 个 `ok`、0 个 `FAIL`（adapters 364.285s / console 39.591s / tickets 7.822s；`test-all.txt`） |
| P145 逐例 | `go test -count=1 -v -run=TestP145 ./internal/tickets ./internal/adapters` | 0 | PASS 36 / SKIP 4 / FAIL 0（`test-p145-verbose.txt`；SKIP = helper 子进程 + Windows 符号链接权限 3 例） |
| 契约测试 | `npm --prefix tools/contracts test` | 0 | tests 4 / pass 4 / fail 0（`contracts.txt`） |
| 保护面 | `git diff --stat HEAD -- <保护面清单>` | 0 | 空（`protected-paths.txt`） |
| 编码 | node 变更/新增文件核验（BOM/LF 规则） | 0 | 原始尾行见 `encoding.txt`（⑧b 定稿按最终字节重算） |
| 基线对照 | 门表/CONTRACTS/准则镜像 + `tools/gates` 101 文件 + schemas 38 + fixtures 17 | 0 | 全部 MATCH（`hash-baseline-check.txt`：`OVERALL_BASELINE_MATCH=true`） |

## 变异验证（② overlay，未改真实文件，临时目录已清除）

将 `verifyDurableCostLedgerHandle` 的链接数 0/>1 拒绝变异为空操作后，三个相关测试转红（exit 1）：
```
--- FAIL: TestP145DurablePathHardlinkRejected (0.02s)
    durable_cost_ledger_path_test.go:1175: hard-linked ledger path must be refused by ReadDurableCostLedgerAt
--- FAIL: TestP145DurableCostLedgerHandleLinkCountReadsOpenedHandle (0.01s)
    durable_cost_ledger_path_test.go:1349: hard-linked ledger path must be refused by ReadDurableCostLedgerAt
--- FAIL: TestP145DurablePathInLockHardlinkSubstitutionRejected (0.02s)
    durable_cost_ledger_path_test.go:1458: in-lock hardlink alias must be refused
```

## ⑦ r2 发现关闭矩阵

| r2 发现 | 级别 | 关闭证据 |
|---|---|---|
| H-1（残余；首轮 H-1 判 PARTIAL） | High | fix6 同上：父目录解析 + 保留终名无跟随打开 + 同句柄类型/身份/链接数校验后才读取解码；`TestP145DurableCostLedgerHandleLinkCountReadsOpenedHandle`（句柄链接数 1→2）+ `TestP145ReadDurableCostLedgerAt/hardlink` + T15 + T-H1；overlay 变异三测试红 |
| Low（gofmt/encoding 摘要与原始日志不符） | Low | `gofmt.txt` 保留原始 2 个范围外 P135 文件行；`gofmt-slice.txt` 为本片空输出；`summary.md` 与 `fix5-final-state.md` 已按原始读数更正；编码以 `encoding.txt` 尾行为准（⑧b 重算） |

- 说明：本机无符号链接创建权限，T12/T13/T16-symlink 如实 SKIP；Linux CI 腿覆盖这些子例与 T14 FIFO。`tmp/P135-S2-REAL-DISPATCH-PILOT/` 只读未动。
