RE-REVIEW: FINDINGS

| 首轮发现 | 判定 | 关闭证据 |
|---|---|---|
| H-1 | PARTIAL | [锁内首读](internal/tickets/durable_cost_ledger_path.go#L175)已改走 `ReadDurableCostLedgerAt`，不回退到 `readDiskLocked`。缺失或非法读取返回 `ErrInvalidCostLedger`，不写 `.init`、不重写账本、不返回已确认实例。[Windows 数据句柄](internal/tickets/durable_cost_ledger_open_windows.go#L21)拒绝终名重解析点和目录，但链接数仍未在该句柄上复核。 |
| M-1 | CLOSED | [公开入口测试](internal/tickets/durable_cost_ledger_path_test.go#L1275)在预检后删账本，断言拒绝、无句柄、无重建、无 `.init`。接回 `bootstrap` 会触发 `.init` 断言，主控记录了变异红灯。钩子生产为 `nil`，仅两个串行测试赋值并恢复。 |
| M-2 | CLOSED | [P3](internal/adapters/agent_runner_terminal_publisher_test.go#L1434)在屏障故障仍激活时再次阻断，校验四层错误链，无 C 或 closure，结算仍为 1，解除后收敛。[P4](internal/adapters/agent_runner_terminal_publisher_test.go#L1522)以 `faultCalls > 0` 证明重新确认，故障时保留 closure、结算仍为 1，解除后返回相同 closure 哈希。Fix5 未改 P1/P2/P5。 |
| M-3 | CLOSED | [方案 r1](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/01-plan/01-proposal-r1.md#L270)与[方案 r2](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/01-plan/01-proposal-r2.md#L52)均明确作废旧触发句，与[停点裁定](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/02-stop1/02-stop1-ruling.md#L25)及 [ADR-071](docs/ADR_REGISTER.md#L82)一致，未见裁定改动。 |
| M-4 | CLOSED | 完整 [tracked diff](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/final-diff.txt#L2)、[新增源码 diff](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/final-untracked-diff.txt)、[未跟踪清单](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/final-untracked.txt#L65)和[索引记录](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/index-state.txt#L13)齐备；采集时未暂存。[基线对照](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/hash-baseline-check.txt#L22)确认镜像、`tools/gates` 101 项、schema 38 件及 fixture 17 件匹配。 |
| L-1 | CLOSED | [P5](internal/adapters/agent_runner_terminal_publisher_test.go#L1555)仅覆盖零值 ack 拒收，[已登记覆盖边界](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/fix5-final-state.md#L38)，未扩大生产接口。 |

**残余发现**
- **High · H-1：锁内首读尚未在同一个句柄上完成全部校验。** [链接数在打开前检查](internal/tickets/durable_cost_ledger_path.go#L147)，[实际读取句柄](internal/tickets/durable_cost_ledger_path.go#L102)只检查类型和 `SameFile`；同一文件的链接数变化不会被 `SameFile` 识别。Windows 的[链接数预查](internal/tickets/durable_cost_ledger_links_windows.go#L17)仍经普通 `os.Open`，所以后续数据句柄的重解析点检查不能证明整个首读过程不跟随终名。**关闭路径：**仅在本片新增入口修正：只解析父路径，保留终名供无跟随打开；在实际读取的同一平台句柄上校验类型、身份和链接数，再解码。补验该边界并留存逐例日志，无需改冻结件。
- **Low · 证据摘要与原始日志不符。** [格式日志](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/gofmt.txt#L1)列出两个范围外的 P135 临时文件，并非无输出；[编码日志](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/encoding.txt#L60)是 `scanned=59 violations=0`，不是 52。定稿时按原始读数更正两处摘要，无需改 P135 文件。

**Review notes / residual risks**
- [硬链接用例](internal/tickets/durable_cost_ledger_path_test.go#L1319)不依赖调度，能将恢复普通 `readDiskLocked` 的变异打红。但它在平台不支持硬链接时会跳过；现有材料记录了变异命中，未留正常态逐例 PASS。Windows 符号链接子例也可能因权限跳过，不能用包级 `ok` 证明执行。
- 落盘差异及保护面记录显示冻结八件、报告读取路径、`schemas/`、`tools/gates/` 和 CONTRACTS/DIRECTIVE 双语均无差异。未见独立于 H-1 的其他 Medium+ 问题；未重开⑥范围外观察。
- [阶段清单](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/MANIFEST.md#L9)与[树门禁](tmp/P145-S2-COST-LEDGER-PERSISTENCE/gate-fix5-tree.txt#L40)一致：39 个载荷加 2 个元数据文件，G8 通过，`TOTAL_FAIL=0`，可作本轮交接快照，⑧b 仍须重算。主控日志记录构建及 vet 通过、Go 测试 15 个包通过、契约 4/4；本轮仅只读核对，未执行命令或改动文件。
