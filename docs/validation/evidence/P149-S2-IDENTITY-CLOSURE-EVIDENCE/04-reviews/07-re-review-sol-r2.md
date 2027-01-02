**P149 ⑦ 独立复审 r2（2027-01-02）**  
r1 的 8 项原始复现场景均已有对应修复。H-1、M-1、M-2、M-3、M-5、L-2 闭合；M-4 的重复键和 L-1 的缺令牌输出已修复，但复审各发现一处边界缺口。fix3 未见非覆盖语义回退。以下发现不证伪本次 50 轮槽观测，但严格验收缺口须修复后再放行。

**发现清单**  
MEDIUM | [agent_runner_native_p149_windows_test.go:503](internal/adapters/agent_runner_native_p149_windows_test.go#L503) | [方案 §D.1](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/07-final-review-r2/07-proposal.md#L72)：「Go 端对 premise/round/marker/journal 原始 JSON 先以 `evidence.Canonicalize` 做重复键/UTF-8/尾随数据严格校验再解 map（补重复键负例）；」 | `bytes.TrimSpace` 会在严格校验前吞掉垂直制表符等非 JSON 空白。合法 premise 后带 `0x0B` 时，Go 仍可判前提满足。仅剥离已声明兼容的 BOM，把剩余原始字节交给 `Canonicalize`，补非 JSON 尾随空白负例。

LOW | [Get-P149Verdict.ps1:1018](tools/p149-rig/Get-P149Verdict.ps1#L1018) | [方案 §D.6](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/07-final-review-r2/07-proposal.md#L82)：「PS 输出须区分「已复算为 `unresolved`」与「输入不足、无法复算」：前者保留失败诊断与 exit 1 并打印 `VERDICT unresolved`，后者打印 `VERDICT: FAIL (n failures)` 并 exit 1。」 | 缺载荷夹具只置前提不满足，未标记输入不足；该类 10 个已提交槽还会因没有比较基准被误计为 corruption。对缺失或不可解析的夹具走输入不足分支，不把无法比对计为槽损坏，并补双 shell 断言。此路径已经拒绝，不会误放行为 `proven`。

**r1 逐项核验**  
| 项 | 处置 | 独立核验 |
|---|---|---|
| H-1 | 闭合 | [Go helper](internal/adapters/agent_runner_native_p149_windows_test.go#L1533) 仅在目标槽创建原语成功后加令牌；失败即停，不从 trace 补造。Go、PS 与方案的五切点令牌顺序一致。新目录 50/50 marker 逐格吻合；旧目录 50 个 marker 均无新令牌，旧 cut 抽样与 r1 快照一致，无就地补造迹象。 |
| M-1 | 闭合 | [PS 基线](tools/p149-rig/Get-P149Verdict.ps1#L66) 同时锚定夹具与 premise：390/519 B、两份载荷 SHA-256 和三个记录摘要均与现场吻合。[正例](tools/p149-rig/Test-P149Rig.ps1#L46) 使用实际载荷 Base64；包内自洽但偏离基线的负例在两端通过拒绝断言。 |
| M-2 | 闭合 | [直接入口](internal/adapters/agent_runner_native_p149_windows_test.go#L2131) 在写入前检查组件级 reparse 和空目录。证据文件独占创建，marker 原子不替换，journal 独占创建后只追加；[驱动](tools/p149-rig/Invoke-P149Matrix.ps1#L205) 不预建 `matrix`，返回后以 `CreateNew` 写日志。Go 负例检查非空、既有日志、junction 和嵌套路径拒绝时原件不变。 |
| M-3 | 闭合 | [Go](internal/adapters/agent_runner_native_p149_windows_test.go#L2688) 与 [PS](tools/p149-rig/Get-P149Verdict.ps1#L1813) 均只对类型有效的前置字段计 orphan。组合断言覆盖 null 不计 orphan、一类真 orphan 不压另一类有效反例（顶层 `disproven`），以及 corruption 优先得到 `unresolved`。 |
| M-4 | 原缺陷闭合 | premise、round、marker、journal 均走 [严格对象入口](internal/adapters/agent_runner_native_p149_windows_test.go#L514)，同名及嵌套重复键在解 map 前拒绝，已有 premise/round 变异断言。仍有上列非 JSON 空白缺口；PS 重复键限制仍按方案披露。 |
| M-5 | 闭合 | [驱动成功分支](tools/p149-rig/Invoke-P149Matrix.ps1#L221) 核验八件顶层或矩阵产物、恰好 50 个轮目录及逐轮三件套。零匹配负例断言非零退出、缺件诊断与日志留存，两端均通过。 |
| L-1 | 原例闭合 | 缺令牌保留 `FAIL` 诊断、退出 1 并打印 `VERDICT unresolved`；[双 shell 断言](tools/p149-rig/Test-P149Rig.ps1#L1555) 比较了规范化后的输出。缺夹具方向仍有上列 Low。 |
| L-2 | 闭合 | [降级臂](internal/adapters/agent_runner_native_p149_windows_test.go#L4618) 启动独立 helper，第二次 flush 返错，trace 止于头已写，缺 `flush-2-executed`。将实际缺令牌结果注入复算夹具，header-synced 机制计数降为 4，判 `unresolved`。 |

**Fix3 与原始读数**  
- [发布循环](tools/p149-rig/New-P149Evidence.ps1#L318) 最多 10 次尝试、相邻失败间隔 150 ms。每次先查目标，实际移动也不替换；全败抛最后异常，失败分支只尝试清理自建 staging。fix2 首跑 111/115 是一次 `Directory.Move` 访问被拒绝引出的四条失败；即删压力 **6/10 失败**、不删 **0/10 失败**。fix3 即删 **0/10 失败**；另有两端各 10/10 成功、staging 残留 0 的读数。足以支持针对该瞬态的处置，不证明重试耗尽时清理必成功。
- fix3 [退出码记录](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix3-rig-exitcodes.txt) 显示 PS 5.1 与 pwsh 7.7.1 均退出 0、`115/115`。两端文件 symlink 动态用例均 `SKIP`，静态守卫通过。Go 聚焦日志报 `internal/adapters` `ok`；gofmt/build/vet 原始文件无诊断，但未记录退出码。
- 现场 journal `seq=1..50`、轮次及 PID 与 marker 对应。新矩阵及 159 件归档的双 shell 原始复算均报：每类 25/25，15 `absent`、10 `dispatched-unknown`，负对照 10/10、正对照 5/5、机制 5/5，合计 50 条 journal 绑定、0 corruption、0 orphan、`VERDICT proven`。归档源码固定白名单并逐件核大小和摘要，现场抽查轮目录未见 `store/`。

**范围与限制**  
- diff 与行数清单只涉及五个装置实现及本片文档，未见生产、契约、准则、门表、schemas、fixtures 或门禁判据越界。Go 5231 行；四脚本 269/2370/351/1784 行。`tree` 门禁报 `TOTAL_FAIL=0`，双端脚本 BOM/LF 和解析检查通过。D-1 原始读数显示已知 TEMP 三件从 3 降为 0，现场 `.gotmp` 为空；没有后续全域 TEMP 扫描读数。
- 仅接受 Windows 本机固定 NTFS 上、页缓存保留的真实子进程 kill 观测。每格 N=5，独立同分布假设下单格 0/5 的 95% 单侧上界约 45.1%；不跨格、跨类或外推至断电。生产 c6slot 注册仍为三条、默认构建为空；identity/closure 仍 `unproven`，不构成接线、等级升级或 S-G1/S-G8 解锁。
- 本轮只读，未修改、创建或删除文件，未执行命令、测试、构建、commit 或 push。未自行重算全包摘要或旧矩阵逐字节恒等，也不把这批读数当作双 shell 各跑一套真实矩阵或后续 ⑨ 正式门禁的证明。

RE-REVIEW: FINDINGS
