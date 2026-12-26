# P141 ⑦ 终审复审报告（r2）

**M-1 未闭合。** 当前 c6slot 身份拒绝用例实跑通过，但它会用被测的 L 耐久值选择测试分支；若 L 回退为未证，该用例仍可能通过，却没有执行身份拒绝臂。未发现 fix2 引入新的生产行为回归。

| 编号 | 级别 | 位置 | 说明 | 建议 |
|---|---|---|---|---|
| H-1 | High | [CN 契约](docs/CONTRACTS.md#L263)、[EN 契约](docs/CONTRACTS_EN.md#L257)、[publisher 恢复门](internal/adapters/agent_runner_terminal_publisher.go#L317) | **CLOSED**。双语三分支与实现一致，匹配 C 的既有恢复用例通过。fix2 未改 publisher。 | 无。 |
| M-1 | Medium | [c6slot 探针](internal/console/runtime_agent_e2e_test.go#L576)、[拒绝用例](internal/console/runtime_agent_e2e_test.go#L881) | **OPEN**。若 c6slot 仍能提交 R、但 L 未证，探针返回 false，测试转入允许「R 已提交、L 未提交」的旧分支，仍可 PASS。实际身份臂只执行一次，单个 L 文件不能独立证明未重发或未 relaunch。 | 按构建选择测试臂，c6slot 激活失败即失败；同时断言底层耐久 sentinel，并用启动计数或重入检查钉住不重发、不 relaunch。 |
| M-2 | Medium | [真 c6slot 三臂](internal/adapters/agent_runner_terminal_publisher_p141_c6slot_windows_test.go#L102)、[T+C 臂](internal/adapters/agent_runner_terminal_publisher_p141_c6slot_windows_test.go#L201) | **CLOSED**。真实 `PrebuildReplaySlots` 激活，无手工提级；T+C 实写 C 并确认 `terminal-receipt-present`。两条新拒绝串逐字匹配，三臂均保留 outstanding reservation、账本计数与槽字节，文件树快照不变，无 closure。实现确认未调用 `Settle`；测试直接断言的是未入账，不是零调用。旧手工提级负例仍是独立单测。 | 非阻断：可复用 `beforeSettle`，让三臂也能捕获未入账的调用。 |
| L-1 | Low | [P139 注释](internal/adapters/agent_runner_replay_store_c6_evidence.go#L49)、[追溯测试](internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go#L596) | **CLOSED**。净载荷 `632/2312 B`，含 `16 B` 槽头后的总长 `648/2328 B`。`NOT power loss` 等断言限于 P139 注释块，P134 不可代偿且逐字未动。 | 无。 |
| L-2 | Low | [五类闭集](internal/adapters/agent_runner_replay_store.go#L47)、[证据表头](internal/adapters/agent_runner_replay_store_c6_evidence.go#L5)、[H-1-A 注释](internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go#L11) | **CLOSED**。三处已区分三类覆盖、Unix resolver 与 Unix store，以及 Windows 生产门与测试提级。冻结 native rig 无改动。 | 无。 |
| L-3 | Low | [resolver 矩阵](internal/adapters/agent_runner_publication_durability_windows_test.go#L67) | **CLOSED**。同平台、同前提下，T 或 R/C 反例均不否决 L 正证据；两种构建实跑通过。 | 无。 |

**新增观察**：两份派工回执 [⑥ r3](docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/06-independent-scan-a2-r3.json) 和 [⑦ r2](docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-final-review-sol-r2.json) 各有 8 个 CRLF。均无 BOM、可严格解析；属于证据行尾违规，不是 fix2 生产回归。纳入交付前须转为 LF。

**行为与契约**
- 新发布在写 T、结算前要求 T、closure、R/C 全 `proven`。不完整链始终要求 T 和 closure `proven`；仅缺 C 时另要求 R/C `proven`。已有匹配 C 时，R/C 未证仍可幂等结算并补 closure，但不能绕过 closure 门。完整链须先验证绑定，三类全 `proven` 才调用幂等结算，否则无写重放。
- 两份契约各 `+2/-2`。P140 五名闭集、R2、附件 C、终局原有前文及 launch 后缀逐字守恒。当前 SHA256：CN `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d`；EN `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`。均 BOM + LF；[契约补丁](docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-contract/contracts.diff) 与磁盘 diff 一致、无 BOM + LF；[修订记录](docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-contract/contract-revision-record.md#L38) 的旧、新哈希已独立核实。
- 默认 Windows 保留原耐久 sentinel 和零 spawn 断言。c6slot 实跑臂确认 R/L 已提交、spawn 后身份发布拒绝且回收报告为 `stopped`，无 replay identity、C 或 closure。[撤权用例](internal/console/p83_security_findings_test.go#L299) 两种构建均执行并通过，无已提交 L；E2E 允许 admission 或 reconfirmation 拒绝，后者的时序由独立测试钉住。离线 stub 只替换 c6slot 未显式指定的 executable，相关负例原拒绝判据均通过。

**独立读数**
- `git status --porcelain`：HEAD `fd66f08`，31 个已跟踪改动、41 个未跟踪文件、暂存 0；`sessbridge` 干净。`git diff --stat HEAD`：`+1461/-325`，已跟踪 diff `233605 B`，与 fix2 快照一致。`git diff --check` 通过，冻结范围无变化；本轮未编辑、暂存、提交或推送。
- `gofmt -l internal/adapters internal/console` 无输出；`go build ./...`、`go vet ./...`、`GOOS=linux go vet ./internal/adapters ./internal/console` 均通过。
- `go test -count=1 -v -run …`：默认与 c6slot 的 console 九个目标用例各 **8 PASS / 1 SKIP**。唯一跳过为全链正例：默认构建在 R 前拒绝，c6slot 在身份发布处拒绝且 closure 未证。两种 adapters 聚焦均通过，含 resolver、匹配/不匹配 C 恢复与只读重放；c6slot 真三臂及两项追溯均 PASS。
- `go test -tags 'c6slot,<native>' -count=1 -run '^$' ./internal/adapters`：`p134native`、`p136native`、`p139native` 分别编译通过；未执行 native 取证矩阵或 Linux 运行测试。

FINAL REVIEW: FINDINGS
