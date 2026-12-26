# P141 ⑦ 终审复审报告（r4）

| 编号 | 级别 | 位置 | 说明 | 建议 |
|---|---|---|---|---|
| M-1 | Medium | [拒绝选臂](internal/console/runtime_agent_e2e_test.go#L872)、[身份哨兵](internal/console/runtime_agent_e2e_test.go#L922) | **CLOSED**。c6slot 由独立编译标志选中身份拒绝臂，先于通用 `proven` 跳过判断；L 证据降级不能再退回零 spawn 分支而误过。 | 无 |
| E-3（新增） | Low | [r4 派工回执](docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-final-review-sol-r4.json#L1) | 有 8 个 CRLF；UTF-8 有效、无 BOM。不阻断代码终审，但证据包编码尚未全绿。 | 归档前仅将行尾转为 LF。 |

未发现新的 High 或 Medium 回归。

**选臂与重入**
- `windows && c6slot` 与 `!windows || !c6slot` 互为否定。只降级 L、保留 R/C 时，[launch-intent 写入门](internal/adapters/agent_runner_replay_store_launches.go#L87) 在 spawn 前拒绝，返回耐久哨兵而非身份哨兵；c6slot 用例仍进身份臂，必因缺少身份哨兵而失败。这是静态反例推演，未改源码注入故障。
- 默认 Windows 仍验证[零 spawn](internal/console/runtime_agent_e2e_test.go#L645)；Unix 默认构建仍走通用 `proven` 判断，拒绝用例跳过、全链用例继续运行。未新增运行时跳过条件；既有 stub 构建失败跳过本次未触发。撤权用例在两种 Windows 构建均实际执行并通过。
- [重入断言](internal/console/runtime_agent_e2e_test.go#L1007)可靠：换新 permit 后，[引擎](internal/chain/engine.go#L139)在任务循环前以 `ErrInvalidState` 拒绝 `FAILED` 链，[错误返回](internal/console/runtime_agent.go#L595)仍[填充 `ChainState`](internal/console/runtime.go#L104)。单一 intent、R/L 字节不变、C/T 未提交、无 identity/closure、无新 spawn/reclaim 的断言均保留，覆盖同一持久化运行的重入不重发、不重启。

**独立读数**
Windows/amd64，Go `1.27.0`。`$pattern` 为 `TestAgentRunnerAssemblyRefusesOnUnprovenDurability|TestAgentRunnerDispatchRereadsRevocationAfterAssembly|TestAgentRunnerAssemblyFullChain`。

| 命令 | 结果 |
|---|---|
| `go test -count=1 -tags c6slot ./internal/console -run $pattern -v` | `0`，`9.398s`；拒绝、撤权 PASS，全链因 identity/closure 未证按预期 SKIP |
| `go test -count=1 ./internal/console -run $pattern -v` | `0`，`2.445s`；拒绝、撤权 PASS，全链因 R 前拒绝按预期 SKIP |
| `go test -count=1 -tags c6slot ./internal/console` | `0`，`25.117s` |
| `go test -count=1 ./internal/console` | `0`，`17.161s` |
| `gofmt -l internal/adapters internal/console` | `0`，无输出 |
| `go build ./...`、`go vet ./...`、`GOOS=linux go vet ./internal/adapters ./internal/console` | 均为 `0`；未实跑 Linux 测试 |

- **编译选文件：** 四组 `go list -json` 均通过。仅 Windows/c6slot 的 `.TestGoFiles` 选中 [true 标志](internal/console/agent_runner_p141_buildflag_c6slot_test.go#L1)；Windows 默认、Linux 默认、Linux/c6slot 均选中 [false 标志](internal/console/agent_runner_p141_buildflag_other_test.go#L1)。每组恰选一份，均未进入 `.GoFiles`。
- **Git 与边界：** HEAD `fd66f08`；`git status --porcelain` 为 31 个已跟踪改动、50 个未跟踪、0 暂存；`git diff --stat HEAD` 为 `+1530/-325`，`git diff --check` 退出 `0`。逐文件对照 fix2 快照，已跟踪差异仅 [console 端到端测试](internal/console/runtime_agent_e2e_test.go)，另新增上述两份标志；p134 测试与 HEAD 无差异，旧 helper 无残留。生产、p83 和已跟踪 publisher 测试补丁一致；既有未跟踪 publisher 用例落盘早于 r3，无前序字节快照可比。P136/P139 冻结路径零差异，双语契约 SHA-256 与 [H-1 修订后记录](docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-contract/contract-revision-record.md#L43)一致。`sessbridge` 干净。
- **编码：** 26 份改动或新增 Go 文件均为 UTF-8 无 BOM + LF。47 份证据中，21 份 Markdown 均有 BOM + LF，2 份 diff、4 份 txt 均无 BOM + LF；20 份 JSON 均为 UTF-8 无 BOM，其中 19 份为 LF，唯一例外为 E-3。r3 回执和 fix4 回执均为 LF，**E-2 已闭合**。

本轮未编辑、暂存、提交或推送。

FINAL REVIEW: PASS
