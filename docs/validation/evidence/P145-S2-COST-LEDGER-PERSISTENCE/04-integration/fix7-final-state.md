# P145 ④ fix7 后最终状态（② V4 Pro 升级整改：r3 残余 H-1 同句柄身份 + 8.3 短名锁 + 同句柄采样）

- 切片：P145 `S2-COST-LEDGER-PERSISTENCE`；日期：2026-12-28；阶段：④ 集成（fix7 后刷新；主控执行）。
- HEAD：`7ce641b`（未变）；索引：无暂存；冻结 8 件与保护面零改动（`protected-paths.txt` 空；`hash-baseline-check.txt` `OVERALL_BASELINE_MATCH=true`）。
- ② 角色升级：⑦ 复审额度 2/2 用尽后 r3 仍余 High + Medium + Low ⇒ 按用户停点 1 裁定第 5 条预授权触发 ② 升级条款（`prfrail-implementer` + `DeepSeek V4 Pro (deepseek)`，下不为例；整改完成即回退 Flash；ADR-071 已双语登记；回执 `02-fix7.json`）。

## fix7 变更（仅本片新增文件；无生产接口变更）

| 文件 | 变更 |
|---|---|
| `internal/tickets/durable_cost_ledger_path.go` | 新增句柄稳定身份 `durableCostLedgerHandleID`（可比较：Windows 卷序列 + 文件索引；Unix Dev + Ino）；`resolveDurableCostLedgerPath` 仅早退拒绝 + 父目录 realpath（不再搬运 `os.FileInfo` 作身份）；`OpenDurableCostLedgerAt` 锁前无跟随预检 → 从预检句柄绑定规范路径供 path/root/lockPath；`ReadDurableCostLedgerAt` 锁内预检句柄校验并捕获身份（普通文件 + 链接数==1）→ 绑定规范路径 → 关闭 → 测试缝 `durableCostLedgerBetweenReadHandlesHook`（生产 nil）→ 读取句柄再校验类型/链接数 → **句柄身份比对**（不匹配 → `ErrInvalidCostLedger ... changed identity while opening`）→ 才 `io.ReadAll`/解码；删除对 `os.SameFile(Lstat…)` 的身份依赖；`openExistingLocked` 仍走加固读取与 `verifyIdentityLocked`/`LoadCostLedger` |
| `internal/tickets/durable_cost_ledger_links_windows.go` | 新增 `durableCostLedgerHandleIdentity`：`GetFileInformationByHandle` → `VolumeSerialNumber` + `FileIndexHigh` + `FileIndexLow` |
| `internal/tickets/durable_cost_ledger_links_unix.go` | 新增 `durableCostLedgerHandleIdentity`：`file.Stat()` fd fstat → `Dev` + `Ino` |
| `internal/tickets/durable_cost_ledger_open_windows.go` | 新增 `durableCostLedgerCanonicalPath`：`kernel32!GetFinalPathNameByHandleW`（增长缓冲循环）取已打开无跟随句柄的规范路径；`\\?\` 前缀剥离、`\\?\UNC\` 归一为 `\\`；失败 fail-closed 包 `ErrInvalidCostLedger` |
| `internal/tickets/durable_cost_ledger_open_unix.go` | 新增 `durableCostLedgerCanonicalPath`：返回已解析父路径 + 终名（句柄已验 regular/无符号链接/单链接） |
| `internal/tickets/durable_cost_ledger_path_test.go` | 重写 `TestP145DurableCostLedgerHandleLinkCountReadsOpenedHandle`（同一未关闭句柄两次采样 1→2 后再拒绝）；新增 `TestP145DurablePathInLockIdentitySwapRejected`（两个句柄间以字节全同副本置换：记录身份相同但句柄身份不同，必须拒绝） |
| `internal/tickets/durable_cost_ledger_path_windows_test.go`（新增） | `TestP145DurablePathWindowsShortNameSharesCanonicalLock`：长名 `LongLedgerFileName.json` 与 `GetShortPathName` 8.3 短名打开同一账本 → 同一 canonical `Path()`、目录内仅 1 个 `.lock`；卷禁用 8.3 时诚实 skip（本机启用，实跑 PASS） |

## 命令与结果（fix7 后）

| 检查 | 命令 | 退出码 | 结果 / 证据 |
|---|---|---|---|
| 格式（原始） | `gofmt -l .` | 0 | 仅列 2 个范围外 P135 临时文件（`gofmt.txt`） |
| 格式（本片） | `gofmt -l <13 个本片 Go 文件>` | 0 | 无输出（`gofmt-slice.txt`） |
| 编译 | `go build ./...` | 0 | 无输出（`build.txt`） |
| 静态检查 | `go vet ./...` | 0 | 无输出（`vet.txt`） |
| c6slot 面包 | `go vet -tags c6slot ./internal/console ./internal/adapters` | 0 | 无输出（`vet-c6slot.txt`） |
| Linux 交叉 | `GOOS=linux go vet ./internal/...` | 0 | 无输出（`vet-linux.txt`） |
| 全量测试 | `go test -count=1 ./...` | 0 | 15 个 `ok`、0 个 `FAIL`（adapters 357.336s / console 39.399s / tickets 11.238s；`test-all.txt`） |
| P145 逐例 | `go test -count=1 -v -run=TestP145 ./internal/tickets ./internal/adapters` | 0 | PASS 38 / SKIP 4 / FAIL 0（`test-p145-verbose.txt`；SKIP = helper 子进程 + Windows 符号链接权限 3 例） |
| 契约测试 | `npm --prefix tools/contracts test` | 0 | tests 4 / pass 4 / fail 0（`contracts.txt`） |
| 保护面 | `git diff --stat HEAD -- <保护面清单>` | 0 | 空（`protected-paths.txt`） |
| 编码 | node 变更/新增文件核验（BOM/LF 规则） | 0 | 原始尾行见 `encoding.txt`（⑧b 定稿按最终字节重算） |
| 基线对照 | 门表/CONTRACTS/准则镜像 + `tools/gates` 101 文件 + schemas 38 + fixtures 17 | 0 | 全部 MATCH（`hash-baseline-check.txt`） |

## 变异验证（② overlay，未改真实文件，临时目录已清除）

- (a) 删除句柄身份比对 → `TestP145DurablePathInLockIdentitySwapRejected` 红：`durable_cost_ledger_path_test.go:1537: in-lock identity swap must be refused`。
- (b) 删除链接数 >1 拒绝 → 四连红：`TestP145DurablePathHardlinkRejected`（:1175）、`TestP145ReadDurableCostLedgerAt/hardlink`（:1280 `got <nil>`）、`TestP145DurableCostLedgerHandleLinkCountReadsOpenedHandle`（:1347）、`TestP145DurablePathInLockHardlinkSubstitutionRejected`（:1456）。

## 说明

- 8.3 短名测试本机实跑 PASS（非 skip）；T12/T13/T16-symlink 因 Windows 权限如实 SKIP，Linux CI 腿补跑；T14 FIFO 为 Linux-only。
- 生产代码无 `os.SameFile`（仅测试断言保留）、无按路径链接数查询；`os.Lstat` 仅用于早退拒绝。
- 冻结件 `readDiskLocked/commitLocked` 按名读写的残留边界不变（注释登记，属范围外）。
- MANIFEST/SHA256SUMS 于 ⑧b 定稿重算。
