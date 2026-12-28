# P145 ④ fix8 后最终状态（Neon XR-01 / XR-02 整改）

- 切片：P145 `S2-COST-LEDGER-PERSISTENCE`；日期：2026-12-28；阶段：④ 集成（fix8 后刷新；主控执行）。
- HEAD：`7ce641b`（未变）；索引：无暂存；冻结 8 件与保护面零改动。
- 本轮处理：⑦ Neon 交叉审查 `CROSS-REVIEW: FINDINGS`（XR-01 Medium、XR-02 Low、XR-03 Low、XR-04 Info）；fix8（② 回退 Flash）闭合 XR-01/XR-02；XR-03 由主控重写 `gen-final-evidence.js` 顺序与头注并刷新；XR-04 于 ⑧a/⑨/⑧b 收口。

## fix8 变更（4 个 P145 文件；无生产语义/接口变更）

| 文件 | 变更 |
|---|---|
| `internal/tickets/durable_cost_ledger_path_test.go` | T1：预期路径经 `filepath.EvalSymlinks(fixture.path)` 规范化后与 `ledger.Path()` 比较，并断言 `filepath.Base` 为账本名 |
| `internal/console/p145_cost_ledger_sink_wiring_test.go` | 两处 `.Path()` 断言（C1/C2）先 `filepath.EvalSymlinks(ledgerPath)` 再比较，避免 CI 8.3 短祖先路径误报 |
| `internal/tickets/durable_cost_ledger_path_windows_test.go` | 8.3 测试改为叶名跳过守卫（`filepath.Base(shortPath)==filepath.Base(longPath)`）、`EvalSymlinks(longPath)` 预期与 `LongLedgerFileName.json` 基名断言；新增 `TestP145DurablePathWindowsShortAncestorSharesCanonicalLock` 覆盖短祖先（`RUNNER~1` 族）场景：短/长拼写同 canonical `Path()` 且目录仅 1 把锁 |
| `internal/tickets/durable_cost_ledger_open_windows.go` | XR-02：包级 `LazyProc`（`durableCostLedgerKernel32` + `procDurableCostLedgerFinalPathName`）、调用前 `.Find()` fail-closed、缓冲区扩容上限 65536 UTF-16 单元；前缀归一逻辑不变 |

## 命令与结果（fix8 后）

| 检查 | 命令 | 退出码 | 结果 / 证据 |
|---|---|---|---|
| 格式（原始） | `gofmt -l .` | 0 | 仅列 2 个范围外 P135 临时文件（`gofmt.txt`） |
| 格式（本片） | `gofmt -l <13 个本片 Go 文件>` | 0 | 无输出（`gofmt-slice.txt`） |
| 编译/静态 | `go build ./...` / `go vet ./...` / `go vet -tags c6slot ./internal/console ./internal/adapters` / `GOOS=linux go vet ./internal/...` | 0 | 均无输出（`build.txt`/`vet.txt`/`vet-c6slot.txt`/`vet-linux.txt`） |
| 全量测试 | `go test -count=1 ./...` | 0 | 15 个 `ok`、0 个 `FAIL`（adapters 328.788s / console 35.442s / tickets 11.525s；`test-all.txt`） |
| P145 逐例（含 console） | `go test -count=1 -v -run=TestP145 ./internal/tickets ./internal/adapters ./internal/console` | 0 | PASS 41 / SKIP 4 / FAIL 0（`test-p145-verbose.txt`；含 console 2 条接线用例与 2 条 Windows 8.3 用例，均实跑 PASS） |
| 契约测试 | `npm --prefix tools/contracts test` | 0 | tests 4 / pass 4 / fail 0（`contracts.txt`） |
| 保护面 | `git diff --stat HEAD -- <保护面清单>` | 0 | 空（`protected-paths.txt`） |
| 基线对照 | 门表/CONTRACTS/准则镜像 + `tools/gates` 101 文件 + schemas 38 + fixtures 17 | 0 | 全部 MATCH（`hash-baseline-check.txt`） |
| 编码 | node 变更/新增文件核验（BOM/LF 规则） | 0 | 原始尾行见 `encoding.txt`（⑧b 定稿按最终字节重算） |

## 变异自证（② overlay，未改真实文件，临时目录已清除）

将新增短祖先测试的断言临时改为旧式字面比较（`got != shortPath`）→ 确定性红：
```
--- FAIL: TestP145DurablePathWindowsShortAncestorSharesCanonicalLock (0.02s)
    durable_cost_ledger_path_windows_test.go:140: shortened-ancestor Path() = "...\LongLedgerDirectoryName\cost-ledger.json", want short "...\TEB78A~1\001\LONGLE~1\cost-ledger.json"
```
该输出证明短祖先（`TEB78A~1`）在旧字面比较下会失败、经 `EvalSymlinks` 对齐后可证伪并由 canonical 绑定消除；CI `windows-latest` 的 `RUNNER~1` 场景由 `test-p145-verbose.txt` 中短祖先用例覆盖（本机实跑 PASS）。

## 说明

- Windows 8.3 两项测试（叶名与短祖先）本机均实跑 PASS（非 skip）；3 个符号链接用例因权限如实 SKIP；Linux FIFO (T14) 为 Linux-only。
- XR-03 修复：`gen-final-evidence.js` 改为最后一步生成 `final-untracked.txt`（覆盖所有先写出的证据文件哈希），阶段头注改为 `pre-⑧a snapshot; refreshed at ⑧b`；⑧b 重算 MANIFEST/SHA256SUMS。
- XR-04 收口：⑧a/⑨/⑧b 更新 DEV_PLAN 状态、台账完成记录、归档回执并重算最终表单。
- 冻结 8 件与保护面零改动；无生产接口/行为语义变更；⑧a 报告对将随后起草。
