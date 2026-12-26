# P141 ⑦ 终审复审报告（r3）

**M-1 仍阻断。** fix3 能发现运行时激活失败，但仍用生产 L 耐久证据决定是否执行身份拒绝臂。只降级 L 证据、保留 R/C 正证据时，该 console 用例仍可通过而不执行身份拒绝臂。未发现新的生产行为 Medium+ 回归。

| 编号 | 级别 | 位置 | 说明 | 建议 |
|---|---|---|---|---|
| M-1 | Medium | [选臂](internal/console/runtime_agent_e2e_test.go#L863)、[证据 helper](internal/console/agent_runner_p134_durability_common_test.go#L22)、[旧零 spawn 判据](internal/console/runtime_agent_e2e_test.go#L645) | **OPEN，阻断。** 双哨兵与重入检查已补齐，但 L 未证仍可使 c6slot 用例选回旧臂。 | 用互补 Go build tags 提供独立的测试构建标志。c6slot 拒绝用例应在通用 `proven` 跳过判断之前强制执行身份臂。 |
| M-2 | Medium（原） | [三臂测试](internal/adapters/agent_runner_terminal_publisher_p141_c6slot_windows_test.go#L102)、[结算入口](internal/adapters/agent_runner_terminal_publisher.go#L350) | **CLOSED，非阻断加固通过。** 两条拒绝错误串仍逐字匹配，账本计数、未结预留、槽字节、树快照及无 closure 断言均保留。钩子只在被测调用前安装，结算路径同步执行；`beforeSettle` 能捕获不落账的误调用，不会在 fixture 准备时误报。 | 无。 |
| E-1 | Low | [⑥ r3 原发现](docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/06-independent-scan-a2-r3.md#L5) | **CLOSED。** 原两份回执及 fix3 回执均为 UTF-8 无 BOM + LF。 | 无。 |
| E-2（新增） | Low | [⑦ r3 派工回执](docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-final-review-sol-r3.json#L1) | 有 **8 个 CRLF**。JSON 可解析且无 BOM；不阻断代码终审，但全包编码验收未通过。 | 交付前仅将行尾转为 LF。 |

**M-1 独立评析**
- **证据还在，运行时激活失败：会红。** 选臂不再读取本次 store 的激活结果。若 [Prebuild 返回错误](internal/console/runtime_agent.go#L368)，装配在派发前退出；若卷前提不满足、或激活后实际 L 门仍未证，也会在 spawn 前拒绝。三种情形都缺少身份拒绝哨兵，过不了 [身份臂断言](internal/console/runtime_agent_e2e_test.go#L911)。
- **L 的生产证据本身缺失或降级：仍可误过。** [生产 resolver](internal/adapters/agent_runner_replay_store.go#L109) 同时影响测试选臂和 [槽激活后的 L 耐久](internal/adapters/agent_runner_replay_store_c6_enable.go#L108)。只降级 L 时，prebuild 仍可成功，R 先提交，[L 写入门](internal/adapters/agent_runner_replay_store_launches.go#L87) 在 spawn 前返回底层耐久哨兵。旧臂正好接受「R 已提交、L/C/T 未提交」；全链用例仍跳过，且会误报在 R 前拒绝。这是静态反例，未改源码注入故障。独立的 publisher fixture 会抓住 L 未证，但不能替代 console 身份臂的覆盖。
- **重入检查可信，覆盖范围是同一持久化运行。** 换新 one-shot permit 排除了许可门提前拒绝；`ErrInvalidState` 加 `terminal chain state FAILED` 对应 [引擎进入任务循环前的返回点](internal/chain/engine.go#L139)，不是任意错误。结合 R/L 字节不变、C/T 未提交且无 identity/closure，足以钉住当前路径的重入不重发、不 relaunch。文案断言略脆，可改为哨兵加返回的 `ChainState == "FAILED"`。它不独立计数首次调用内的启动，也不检测无痕同字节写入；这是可接受的覆盖边界，不另列阻断项。

**回归与独立读数**
- Windows/amd64，Go `1.27.0`。两条 console 命令的 `-run` 均为 `TestAgentRunnerAssemblyRefusesOnUnprovenDurability|TestAgentRunnerDispatchRereadsRevocationAfterAssembly|TestAgentRunnerAssemblyFullChain`。
- `go test -count=1 -tags c6slot ./internal/console -run "$pattern" -v`：拒绝、撤权 **PASS**；全链按身份和 closure 未证预期 **SKIP**，`4.102s`。
- `go test -count=1 ./internal/console -run "$pattern" -v`：拒绝、撤权 **PASS**；全链按 R 前拒绝预期 **SKIP**，`2.520s`。默认拒绝体和零 spawn 检查与 r2 逐字一致；两个目标用例均无新增 skip。
- `go test -count=1 -tags c6slot ./internal/adapters -run TestP141C6SlotTerminalPublisher -v`：新发布、仅 T 恢复、T+C 恢复 **3/3 PASS**，`1.541s`。
- `gofmt -l internal/adapters internal/console` 无输出；`go build ./...`、`go vet ./...`、`GOOS=linux go vet ./internal/adapters ./internal/console` 均退出 `0`。未执行 Linux 运行测试。
- `git status --porcelain`：HEAD `fd66f08`，已跟踪改动 32、未跟踪 45、暂存 0；`git diff --stat HEAD` 为 `+1532/-325`，`git diff --check` 通过。与 fix2 快照逐文件比对，已跟踪增量仅两份获准 console 测试；p83 补丁逐字节一致，生产代码、冻结 rig 和冻结证据包无额外差异。第三份获准 publisher 测试仍未跟踪，不在旧 diff 快照中。`sessbridge` 工作树干净；本轮未编辑、暂存、提交或推送。
- 编码逐字节核验：P141 证据包 `44` 份文件。`18` 份 JSON 均为有效 UTF-8、无 BOM，仅 E-2 非 LF；`20` 份 Markdown 均为 BOM + LF；`2` 份 diff、`4` 份 txt 和 `25` 份改动的 Go 文件均为无 BOM + LF。

FINAL REVIEW: FINDINGS
