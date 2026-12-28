# P145 ⑦ r3 复审收窄输入包（r2 残余 H-1 + Low 关闭核验）

- 切片：P145 `S2-COST-LEDGER-PERSISTENCE`；日期：2026-12-28；用途：⑦ 第 3 读（最终复审、收窄输入；额度行预设 1 终审 + 2 复审的第 2 次复审）。
- 上一读：`04-reviews/07-final-review-sol-r2.md`（`RE-REVIEW: FINDINGS`：H-1 `PARTIAL` 残余 High + Low 摘要口径；M-1/M-2/M-3/M-4/L-1 `CLOSED`）。
- 复审范围：仅核验 r2 残余 H-1 与 Low 的关闭；r1/r2 已 `CLOSED` 项无需重审。

## r2 残余关闭矩阵

| r2 残余 | 级别 | 整改落地 | 机检证据 |
|---|---|---|---|
| H-1：链接数仅在打开前按路径预查、未在同一读取句柄复核；Windows 链接数预查经 `os.Open` 跟随终名 | High | `durable_cost_ledger_path.go`：`resolveDurableCostLedgerPath` 仅 `EvalSymlinks` 父目录并保留终名；`precheckDurableCostLedgerHandle` 在锁前用无跟随打开句柄完成校验后关闭（硬链接拒绝不产生 `.lock`/`.init`）；`verifyDurableCostLedgerHandle` 在已打开句柄上校验普通文件、`durableCostLedgerHandleLinkCount` 必须为 1、`os.SameFile`，全部先于读取；`ReadDurableCostLedgerAt` 对实际读取句柄调用它后才 `io.ReadAll`；`openExistingLocked` 仍走 `ReadDurableCostLedgerAt`。`durable_cost_ledger_links_windows.go` 删除 `os.Open(path)` 助手，改 `GetFileInformationByHandle(syscall.Handle(file.Fd()))` 的 `NumberOfLinks`；Unix 改 fd fstat 的 `Stat_t.Nlink`。Windows 打开仍 `FILE_FLAG_OPEN_REPARSE_POINT` 且句柄属性拒绝重解析点/目录；Unix 仍 `O_NOFOLLOW\|O_NONBLOCK\|O_CLOEXEC`。 | `04-integration/test-p145-verbose.txt`：PASS 36 / SKIP 4 / FAIL 0，含 `TestP145DurableCostLedgerHandleLinkCountReadsOpenedHandle`（句柄链接数 1→2）、`TestP145ReadDurableCostLedgerAt/hardlink`、T15、T-H1。② overlay 变异（去掉句柄链接数拒绝）三测试红（逐字见 `fix6-final-state.md`）。 |
| Low：摘要与原始日志不符（gofmt 列 2 个范围外 P135 文件；encoding 计数） | Low | `gofmt.txt` 保留原始输出（2 个 P135 临时文件 + exit 0）；新增 `gofmt-slice.txt`（本片 12 个 Go 文件 gofmt 空 + exit 0）；`summary.md` 与 `fix5-final-state.md` 已按原始读数更正；`encoding.txt` 为原始尾行（⑧b 定稿按最终字节重算）；未改 P135 文件。 | `gofmt.txt` / `gofmt-slice.txt` / `summary.md` / `fix5-final-state.md` / `encoding.txt` |

## 机械读数（fix6 后，全部落盘于 `04-integration/`）

- `gofmt -l .`：仅列 2 个范围外 P135 临时文件（`gofmt.txt`）；本片 12 文件 `gofmt -l` 空（`gofmt-slice.txt`）
- `go build ./...`：exit 0（`build.txt`）；`go vet ./...`：exit 0（`vet.txt`）；`go vet -tags c6slot ./internal/console ./internal/adapters`：exit 0（`vet-c6slot.txt`）；`GOOS=linux go vet ./internal/...`：exit 0（`vet-linux.txt`）
- `go test -count=1 ./...`：15 个 `ok`、0 个 `FAIL`（adapters 364.285s / console 39.591s / tickets 7.822s；`test-all.txt`）
- `go test -count=1 -v -run=TestP145 ./internal/tickets ./internal/adapters`：PASS 36 / SKIP 4 / FAIL 0（`test-p145-verbose.txt`）
- `npm --prefix tools/contracts test`：tests 4 / pass 4 / fail 0（`contracts.txt`）
- 保护面：`protected-paths.txt` 空；`hash-baseline-check.txt` 尾行 `OVERALL_BASELINE_MATCH=true`；冻结 8 件零改动
- 编码：原始尾行见 `encoding.txt`（⑧b 定稿重算）
- 最终差异/未跟踪/索引：`final-diff.txt`、`final-untracked.txt`、`final-untracked-diff.txt`、`index-state.txt`（无暂存）

## 补充说明

- r1 的 H-1 首次 `PARTIAL` 项现已按 r2 关闭路径（父路径解析保留终名 + 同一读取句柄类型/身份/链接数）整体整改；无其他代码改动，冻结件零改动。
- SKIP 项如实登记：helper 子进程用例（正常）、Windows 符号链接权限 3 例（T12/T13/T16-symlink）；Linux CI 腿补跑。T13/FIFO Linux-only 子例不宣称本机通过。
- MANIFEST/SHA256SUMS 为阶段登记（⑧b 定稿重算）；tree 门禁见 `tmp/P145-S2-COST-LEDGER-PERSISTENCE/gate-fix6-tree.txt`（`TOTAL_FAIL=0`）。
- 请仅就 r2 残余 H-1（及 Low 更正）给出 `RE-REVIEW: PASS` 或 `RE-REVIEW: FINDINGS`（附精确关闭路径）；不重开已 `CLOSED` 项与范围外观察。
