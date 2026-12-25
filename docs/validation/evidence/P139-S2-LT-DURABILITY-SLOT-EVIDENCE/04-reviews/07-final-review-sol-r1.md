FINAL REVIEW: FINDINGS

## 一、审查范围与输入
按 ⑦ r1 输入清单核对了 H-1-A 裁定、双语契约、P137/P138 交接、Go 与四个 PS 脚本、⑤两轮预审、⑥扫描、盲审及关闭记录、派单回执和 ④/fix2 日志。独立读取并复算了 50 轮原始字节、留存四槽、journal 和 157 件归档；用 PS 5.1、pwsh 7.7.1 各复算一次现有归档，并检查 Git 差异、编码与 `gofmt -l`。本轮仅在 `prfrail` 做只读验证，未改文件、未执行 Git 写操作、未访问 `sessbridge`，未重跑长套件。

## 二、逐项结论
1. **契约边界：PASS。** H-1-A 保持仅取证；生产 resolver 和[证据表](internal/adapters/agent_runner_replay_store_c6_evidence.go#L44)零差异，仍恰一条 R/C，生产 L/T 为 `unproven`。P135 提升腿仍阻断，未解锁 S-G1/S-G8。注入为保留页缓存的 `TerminateProcess`，`powerLossCovered=false`。
2. **证据有效性：FAIL。** 实测 50 个互异 PID、50 个退出码 `1`、每类 25 轮、每格 5 轮；逐轮允许集、完整 marker 轨迹、journal 链和类特定 `requestId` 均吻合。负 20/20 为 `absent`、正 10/10 为 `dispatched-unknown`，头长为 0 的未提交尾不算损坏。但这些读数不能替代同载荷对照，也不能补足重开与降级臂的证明缺口。
3. **独立复算器：FAIL。** 两种 shell 均先复算原始证据，再比对 verdict，现有归档均退出 `0`。但必需汇总件可跳过比对，ID 不做精确比较，且 Go 可对结构无效的 journal 写出 `proven`。重复键和 `-DateKind` 属已登记限制，不是上述缺陷。
4. **Native 稳健性：FAIL。** 正常路径确实 kill 后 reap；按目标 L/T 路径过滤，hook 仅在带标签的测试二进制内设置，无 `t.Parallel` 或生产接缝新增。正常路径通过不能覆盖 kill/Wait 失败后的收尾。
5. **测试与闭环：FAIL。** L-1 已按 `proceedOnce`、先 writer 后 reader、最后恢复 `slotFlushFn` 的顺序处理；L-3 未动；M-2 的 schemaVersion `1`、7 字段及旧集合缺槽拒绝维持。盲审批次错位已关闭：`matrix2` 与归档 **157/157 SHA-256 一致**，旧原始批次已不存在。F-4 尚未覆盖真实 publisher。
6. **范围与编码：PASS WITH NOTE。** HEAD 与本地 `origin/main` 均为 `5bd520c`；变更在许可范围内，受保护面零差异，`git diff --check`、Go 格式和四个 PS 脚本编码通过。两份新回执仍有 CRLF。仓内未发现本片临时件越出 `tmp`；其中已有的 [PS 探针文件](tmp/_probe_ps.ps1) 留待 ⑧c 核属。
7. **报告就绪：FAIL。** ④ 的默认 15 包、`c6slot`、P136、裁决规则、contracts 4/4、SELFTEST 849/849 均有日志；不是 ⑨ 最终门禁。本批只能报告已观测事实，不能定稿为「三要件全部满足」。

## 三、发现清单
**Medium+：7 项（Critical 0、High 1、Medium 6）。**

- **F-1 · High｜区分力门没有同载荷对照。** [契约](docs/CONTRACTS.md#L245)要求同一记录级载荷；[驱动](internal/adapters/agent_runner_native_p139_windows_test.go#L1636)从含切点的轮次 ID 派生请求 ID。原始槽体中，L 的两个负对照与正对照分别为 **652、660、664 B**，T 为 **2342、2354、2360 B**；同类正负载荷的字节也不相同。[复算器](tools/p139-rig/Get-P139Verdict.ps1#L1178)只数状态，仍给出 B=true。须按类、按重复编号配对使用相同载荷，独立钉住尺寸与摘要后再取证；本批候选结论为 `unresolved`，不是 `disproven`。
- **F-2 · Medium｜PS 跳过必需交叉核对。** [cut](tools/p139-rig/Get-P139Verdict.ps1#L1249)、[reconcile](tools/p139-rig/Get-P139Verdict.ps1#L1306)、[verdict](tools/p139-rig/Get-P139Verdict.ps1#L1365)均只在解析结果非空时校验；两宿主实测合法 JSON `null` 会得到空值，却不触发读取错误。此外，[载荷绑定](tools/p139-rig/Get-P139Verdict.ps1#L312)与[派生 ID 比对](tools/p139-rig/Get-P139Verdict.ps1#L829)默认忽略大小写，不等同于 Go 精确比较。须拒绝空值及错误形状，并对 ID 做序数精确比较，分别补负例。
- **F-3 · Medium｜Go 可落盘与自身校验矛盾的 `proven`。** [`prev` 断链](internal/adapters/agent_runner_native_p139_windows_test.go#L1074)进入 `problems`，但[顶层 `proven` 分支](internal/adapters/agent_runner_native_p139_windows_test.go#L1119)不要求结构有效；逐轮绑定仍可能计满 50。测试会失败，但[先写 verdict](internal/adapters/agent_runner_native_p139_windows_test.go#L1654)。须让结构有效同时约束类级与顶层裁决，并用断链回归钉住落盘状态。
- **F-4 · Medium｜异常路径可留下 helper。** [`killAndReap`](internal/adapters/agent_runner_native_p139_windows_test.go#L877)丢弃 `Kill` 错误，Wait 超时便返回；[helper](internal/adapters/agent_runner_native_p139_windows_test.go#L658)没有自退上限。无 marker 分支还可能在输出协程未退出时读取同一 `bytes.Buffer`。须保留 kill 错误、确保 helper 有终止保障，未确认 reap 就停止后续轮次，且只在输出收尾后读取诊断。
- **F-5 · Medium｜重开核验可先补建、后记一致。** [取证代码](internal/adapters/agent_runner_native_p139_windows_test.go#L469)在读取原槽前调用 `PrebuildReplaySlots`；[生产预建](internal/adapters/agent_runner_replay_store_c6_enable.go#L154)在集合记录缺失时会进入首次预建分支。当前检查无法区分原四槽幸存和重开补出的空槽。须在 P139 测试内先验原集合和四个槽均存在，缺失即判该轮无效；不改生产的降级语义。
- **F-6 · Medium｜降级臂不能区分「返回成功」与「确实 flush」。** [flush 接缝](internal/adapters/agent_runner_replay_store_c6_windows.go#L637)可不调用系统原语便返回成功，随后仍上报 [`slot-header-synced`](internal/adapters/agent_runner_replay_store_c6_windows.go#L237)。P139 只测了合成轨迹缺项，未证明 C6 要求的「机制未执行但仍可见」会被拒绝。须在测试装置中钉住实际机制令牌，并以降级臂复核；不需要物理断电或生产改动。
- **F-7 · Medium｜F-4 未执行真实终局发布链。** [端到端用例](internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go#L274)只直调 intent/closure，未执行 `PublishTerminal`、结算或发布 C；[真实发布器](internal/adapters/agent_runner_terminal_publisher.go#L260)会拒绝该「有 closure、无 C」的恢复状态。两组并发用例也共用一个 store，受其互斥串行化。须用激活 store 覆盖真实 `intent → settle → C → closure` 和幂等重放，并证明独立 store 实例确实命中槽碰撞。
- **F-8 · Low｜负例日志不能证明拒绝原因。** 两 shell 各 `50/50`，正例通过，26 个负例退出 `1`。R-7 已隔离载荷绑定，R-4 已同步改写轮次与载荷，R-5 也断言 `VERDICT disproven`；但[通用负例](tools/p139-rig/Test-P139Rig.ps1#L523)只断言退出码。为关键负例加预期诊断断言，避免无关失败冒充目标守卫生效。
- **F-9 · Low｜两份回执不符合 LF 硬规则。** [Neon 回执](docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-cross-review-neon.json#L1)和 [Sol r1 回执](docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/06-dispatch-receipts/07-final-review-sol-r1.json#L1)各含 8 个 CR，无 BOM。⑨ 前仅归一换行，保持 JSON 值不变，再重算哈希。

## 四、结论摘要
**暂缓 ⑧a 定稿。** 建议 r2 收窄到 F-1 至 F-7：配对载荷与新原始批次、PS/Go 裁决与定向负例、helper 回收与只验不补建、降级臂及真实 publisher。生产保护面继续零差异。

**⑧a 登记义务：** 写明仅适用于本机固定 NTFS、进程 kill、每格 $N=5$；在独立同分布假设下，单格 0/5 的 95% 单侧丢失率上界约为 45.1%，不得跨格或跨类合并。记录 L 槽实测载荷 `652/660/666/664 B`、T 槽 `2342/2354/2363/2360 B`，不沿用 P136 plain-link 的 `629/2300 B`。明确 `dispatched-unknown` 不等于 `unknown-block`，R/C、L、T 互不外推，保留 P136 R4；登记 F-4/L-1/L-3/M-2 实际状态、ADR-065、P140 未启动、GLM ×3 待派及 ⑥ 输出格式偏离。不得宣称解锁、断电安全、永久或跨前提耐久。

**⑨ 归档义务：** 将最终规范批次归入证据包的 `05-evidence`，重建 MANIFEST/SHA256SUMS 并验证集合、路径与哈希一致；归档最终双 shell 和集成日志，完成三作用域 `TOTAL_FAIL=0`、SELFTEST、构建/vet/回归、contracts 157、双语六形状和 G4b/G8。当前 13 条 SHA 清单及基线门禁不作最终凭据。

FINAL REVIEW: FINDINGS