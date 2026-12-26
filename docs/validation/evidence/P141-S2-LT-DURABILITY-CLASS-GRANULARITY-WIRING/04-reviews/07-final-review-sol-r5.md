# P141 ⑦ 终审复审报告（r5）

| 编号 | 级别 | 位置 | 说明 | 建议 |
|---|---|---|---|---|
| N-1 | Medium | [Sol r4 报告](docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-final-review-sol-r4.md#L1)、[Neon 回执](docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-cross-review-neon.json#L1) | **CLOSED**。原报两处均符合 BOM/LF 规则；全量扫描另见 R5-1。 | 无 |
| N-2 | Medium | [terminal 重放](internal/adapters/agent_runner_replay_store_terminals_test.go#L274)、[launch 重放](internal/adapters/agent_runner_launch_receipt_test.go#L180) | **CLOSED**。两用例均在精确 intent 门未证时执行有效重放，首次发布仍被拒绝。 | 无 |
| N-3 | Low | [预建失败](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L383)、[重开恢复](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L745) | **CLOSED**。精确访问器与旧聚合断言一致，注释已区分门状态和重放顺序，原有覆盖未削弱。 | 无 |
| N-4 | Info | [英文契约](docs/CONTRACTS_EN.md#L251) | 双语契约锁定哈希与补丁均未变。 | 不改 |
| N-5 | Info | [Console 用例](internal/console/runtime_agent_e2e_test.go#L227)、[并发读用例](internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go#L369) | fix5 未触及所涉断言，未见回归。 | 不阻断 |

**新增发现**

| 编号 | 级别 | 位置 | 说明 | 建议 |
|---|---|---|---|---|
| R5-1 | Medium | [Sol r5 派工回执](docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-final-review-sol-r5.json#L1) | **OPEN**。磁盘文件为有效 UTF-8、无 BOM，但有 **8 处 CRLF**，全量编码门禁未通过。 | 仅将该回执行尾归一为 LF，再全量复扫。 |

**闭合核对**
- **重放**：terminal 恢复 closure 为 `Proven`，单独降级 terminal-intent，精确重放返回 `Present`、无错误且记录字节不变；已持久化的 `request-two` 首次 intent 写入仍收到耐久哨兵。launch 在首次未证拒绝、恢复后 `FirstLaunch` 的基础上，再降级并断言 `AlreadyLaunched`、无错误。launch 未证用例不单独比较字节；[launch](internal/adapters/agent_runner_replay_store_launches.go#L63) 和 [terminal](internal/adapters/agent_runner_replay_store_terminals.go#L62) 实现均在写门和发布调用前直接返回，c6slot 重开用例另对两条槽位作字节比较。
- **重开与失败**：预建失败的 L/T 两个子用例均验证全部精确门未证、未激活、未发布集合记录。卷前提 P 下重开后，两 intent 已证，identity、closure 和旧聚合仍未证；原有哈希、空槽及重放不改字节断言保留。
- **范围**：用 fix2 快照重建并校验 Git blob，结合 r4 已审的 Console 差异，fix5 增量仅三份允许的测试文件，`+85/-7` 行，文件内容净增 `4,504 B`。未见生产代码、Console 或冻结面新增差异。历史 rig、报告与证据包、准则、门表、Schema 和 fixtures 均零差异；`sessbridge` 状态为空。未发现新的代码 High/Medium 回归。

**独立读数**

Windows/amd64，Go `1.27.0`。默认聚焦为 N-2 两用例，c6slot 聚焦另含 N-3 两用例。

| 命令 | 结果 |
|---|---|
| `go test -count=1 ./internal/adapters -run <默认聚焦> -v` | `0`，2/2 PASS，`1.956s` |
| `go test -count=1 -tags c6slot ./internal/adapters -run <c6slot 聚焦> -v` | `0`，4/4 PASS，预建失败两子用例均通过，`1.909s` |
| `go test -count=1 ./internal/adapters` | `0`，`296.002s` |
| `go test -count=1 -tags c6slot ./internal/adapters` | `0`，`275.676s` |
| `gofmt -l internal/adapters internal/console` | `0`，无输出 |
| `go build ./...`；`go vet ./...`；`GOOS=linux go vet ./internal/adapters ./internal/console` | 均为 `0`；Linux 仅交叉 vet |

- **Git**：HEAD `fd66f08`；`git status --porcelain` 共 86 项，31 已跟踪修改、55 未跟踪、0 暂存。累计 `git diff --stat` 为 31 文件、`+1615/-332` 行，补丁 `245,536 B`；`git diff --check` 退出 `0`。
- **契约 SHA-256**：CN `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d`；EN `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`。契约补丁 `26,784 B`，与冻结快照逐字节一致。
- **编码**：证据包 52 件，Markdown 23/23、JSON 22/23、diff 2/2、txt 4/4 合规；改动或新增 Go 文件 26/26 合规。指定范围 **77/78 合规、1 件违例**；另扫 8 份改动文档均合规，合计 **85/86**。无 BOM 缺失、多余 BOM、孤立 CR 或无效 UTF-8。
- 本轮未修改工作区文件，未暂存、提交或推送。

FINAL REVIEW: FINDINGS
