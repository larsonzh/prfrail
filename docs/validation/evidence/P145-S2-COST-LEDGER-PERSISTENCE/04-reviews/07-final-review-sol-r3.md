较早的状态页明确标为 fix4 历史快照，不影响本轮 Low 的关闭。最终回执会分别列出已通过的机械证据，以及仍未闭合的 Windows 身份、锁路径和测试证明。

RE-REVIEW: FINDINGS

| 复审项 | 判定 | 证据 |
|---|---|---|
| H-1（残余） | `PARTIAL` | [路径解析](internal/tickets/durable_cost_ledger_path.go#L158)只解析父目录并保留终名。[Windows 打开](internal/tickets/durable_cost_ledger_open_windows.go#L27)使用 `FILE_FLAG_OPEN_REPARSE_POINT` 并拒绝重解析点和目录；旧的按路径查链接数已移除，[Windows](internal/tickets/durable_cost_ledger_links_windows.go#L16)和 [Unix](internal/tickets/durable_cost_ledger_links_unix.go#L16)均从已打开句柄取链接数。[锁前预检](internal/tickets/durable_cost_ledger_path.go#L173)拒绝硬链接后关闭句柄，T15 验证不留 `.lock` 或 `.init`；[锁内首读](internal/tickets/durable_cost_ledger_path.go#L230)在读取和解码前校验实际句柄。但 Windows 的预期身份未固定，终名保留也引入了锁路径分叉。 |
| Low（格式与编码摘要） | `CLOSED` | [全树格式日志](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/gofmt.txt#L1)仅列两个范围外 P135 临时文件，退出 0；[本片格式日志](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/gofmt-slice.txt#L1)只有 `exit=0`。[集成摘要](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/summary.md#L11)和 [fix5 更正](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/fix5-final-state.md#L46)均与原始读数一致，编码引用[原始尾行](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/encoding.txt#L65) `scanned=64 violations=0`。未见 P135 被改动；未独立复核其历史字节。 |

**残余发现**
- **High · H-1：Windows 未固定预检文件身份。** [预检](internal/tickets/durable_cost_ledger_path.go#L143)把 `os.Lstat` 结果传给 [`os.SameFile`](internal/tickets/durable_cost_ledger_path.go#L212)。Windows 常规文件的 `Lstat` 快速路径只保存路径；`SameFile` 在实际读取句柄打开后才按该路径补取预期文件 ID。因此比较通过不能证明读到的是 `Lstat` 当时检查的对象。**关闭路径：**在本次锁内读取的无跟随预检阶段采集稳定文件 ID，再与实际读取句柄的 ID 比较；保留现有账本记录身份校验。
- **Medium · Windows 短文件名可分出第二把锁。** [保留原终名](internal/tickets/durable_cost_ledger_path.go#L165)后直接[派生 `.lock`](internal/tickets/durable_cost_ledger_path.go#L77)。支持 8.3 别名的卷上，同一普通文件的长名和短名都可通过文件身份和链接数检查，却得到不同的锁路径。T13 的同名终分量不覆盖这点。**关闭路径：**无跟随校验后绑定规范终名，或拒绝非规范终名；补验长短名不会各自取得一把锁。
- **Low · 1→2 测试没有复用句柄。** 测试[关闭第一个句柄](internal/tickets/durable_cost_ledger_path_test.go#L1311)，再[打开第二个句柄](internal/tickets/durable_cost_ledger_path_test.go#L1332)。它验证了两个句柄分别读到 1 和 2，不能证明同一打开句柄上的变化。**关闭路径：**用同一未关闭句柄完成两次采样，并修正证据表述。

**复审备注**
- [Windows 逐例日志](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/test-p145-verbose.txt#L58)记录四项硬链接检查均 PASS；[overlay 记录](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/fix6-final-state.md#L36)显示去掉链接数拒绝后三项变红。总计 36 PASS、4 SKIP、0 FAIL：helper 入口预期跳过，T12、T13、T16/symlink 因 Windows 权限跳过。Linux 只有交叉 vet 证据，不算 FIFO 或符号链接实跑。未见新增句柄泄漏或错误包装回归。
- [阶段清单](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/MANIFEST.md#L14)与 [tree 门禁](tmp/P145-S2-COST-LEDGER-PERSISTENCE/gate-fix6-tree.txt#L52)一致：44 个载荷加 2 个元数据文件，`TOTAL_FAIL=0`。[保护面](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/protected-paths.txt#L3)及差异记录支持冻结八件零差异；[索引记录](docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/index-state.txt#L7)显示采集时未暂存。机械证据可交接，但不能替代 H-1 关闭。本轮只读核对，未重跑或写入。
