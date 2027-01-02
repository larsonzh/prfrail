**总体结论：P149 ⑦ r1 不通过。** 50 轮正例的原始读数相互吻合，但尚不能接受证据级 `proven`：每轮缺少契约要求的槽创建原语令牌，PowerShell 复算也没有独立锚定本片的固定载荷。以下是只读审查结论，不是对槽耐久性的证伪。

**安全**  
所给 diff、numstat 与 tree 门禁记录未显示生产代码、CONTRACTS、准则、门表、schemas、fixtures 或门禁判据改动。`c6slot` 生产证据仍为三条，默认构建为空，identity/closure 仍为 `unproven`。证据仅限 Windows 本机固定 NTFS 上的进程 kill，页缓存保留，非断电；每格 N=5，独立同分布假设下单格 0/5 的 95% 单侧上界约 45.1%，不跨格或跨类外推。未据此认定 S-G1/S-G8 解锁或平台等级升级。直接运行的 native 入口还有路径及非覆盖缺口，见下。

**架构一致性**  
构建标签和四脚本分工符合 K-1-A：生产四槽加 rig 预建两槽，未接生产解析器或扩展生产预建集合。槽头为零时，有未提交载荷尾部也仍为 `absent`；非零头通过长度、解码和绑定后才是 `dispatched-unknown`。头写及两次 flush 的令牌在实际操作成功后追加。§C.2 的**数值退出码**一致：仅无失败的 `proven` 退出 0；但 `unresolved` 的打印行为不完全一致。

**完整性**  
原始 premise 有 19 个字段，两类载荷读数为 390 B、519 B。50 条 plan、cut 和 journal 的轮次顺序、PID 和已记录的 marker 摘要对得上；每类 15 `absent`、10 `dispatched-unknown`，负对照 10/10、正对照 5/5。PS 5.1 与 pwsh 7.7.1 的归档复算均报 50 条 journal 绑定、0 corruption、0 orphan；复算在比较存档 verdict 前完成。归档代码固定 159 件，排除 `store/`，发布前逐件核对大小和 SHA-256，并以非覆盖移动发布。

**测试反例**  
两端原始自测均为 `109/109`。缺 `run.log` 的 Low 项已闭合：负例同时断言退出 1、无目标目录、无 staging 残留。文件重解析点有静态守卫，但两端动态用例均 `SKIP`。Go 源码有缺预建集、缺生产槽及缺任一合同槽的拒绝用例，也有第二次 flush 失败的降级用例；现有反例未覆盖下面列出的组合和入口差异。

**发现清单**

HIGH | [agent_runner_native_p149_windows_test.go:1519](internal/adapters/agent_runner_native_p149_windows_test.go#L1519) | 「每轮记录机制令牌（槽创建原语、flush 调用位置与次数、头提交写）」([CONTRACTS.md:247](docs/CONTRACTS.md#L247)) | 50 个 marker 均没有创建令牌；`slot-created` trace 只表示写入器确认空槽已存在。仅在目标槽创建原语成功返回后记录令牌，由两端复算器校验，并用新目录重新取证；不要从现有 trace 补造令牌。

MEDIUM | [Get-P149Verdict.ps1:1008](tools/p149-rig/Get-P149Verdict.ps1#L1008) | 「`launchIdentityIntentRecordHash` / `terminalClosureIntentRecordHash` / `terminalClosureCompletionHash` 与固定播种记录一致。」 | PS 的期望值取自同包 fixture；[正例](tools/p149-rig/Test-P149Rig.ps1#L185)甚至用占位 `recordHash` 获得 `proven`。用包外可信基线固定两类载荷摘要和三个记录摘要；补测包内字段彼此一致但偏离基线时必须拒绝。

MEDIUM | [agent_runner_native_p149_windows_test.go:4346](internal/adapters/agent_runner_native_p149_windows_test.go#L4346) | 「路径安全、非覆盖、reparse 拒绝、失败闭锁」 | 直接运行的 native 入口只拒绝部分旧工件，允许复用非空 `payload`，而写入会截断同名文件。对直接入口也做组件级重解析点检查和输出目录检查，证据及 `run.log` 使用独占创建；补测拒绝时原件不变。

MEDIUM | [agent_runner_native_p149_windows_test.go:2540](internal/adapters/agent_runner_native_p149_windows_test.go#L2540)、[Get-P149Verdict.ps1:1944](tools/p149-rig/Get-P149Verdict.ps1#L1944) | 「结构有效类存在可归属反例 ⇒ `disproven`；任一 corruption 覆盖全部 ⇒ `unresolved`（fail-closed）」 | 已提交轮的前置布尔字段为 `null` 时，Go 用零值计 orphan，PS 只报结构错；两端又都让一类的真 orphan 压掉另一类有效反例。保留字段解码有效性，orphan 只使本类失效且阻止全局 `proven`，保留 corruption 的全局优先级。补两类混合负例。

MEDIUM | [agent_runner_native_p149_windows_test.go:446](internal/adapters/agent_runner_native_p149_windows_test.go#L446) | 「`ConvertFrom-Json` 重复键限制与 PS 版本支持矩阵在脚本头登记（Go `evidence.Canonicalize` 为严格权威）。」 | Go 对 premise、round、marker 和 journal 先解成 map，同名键可被末值覆盖；提交载荷的严格校验不覆盖这些元数据。先严格校验原始 JSON，再做类型和键集检查；补测重复的 `powerLossCovered` 字段不能被后值掩盖。

MEDIUM | [Invoke-P149Matrix.ps1:208](tools/p149-rig/Invoke-P149Matrix.ps1#L208) | 「校验输出目录。」 | 合法但不匹配测试的 `-TestName` 可让 Go 退出 0，驱动只留下 `run.log` 也返回 0。返回成功前核验本次矩阵确已产出，补零匹配负例。

LOW | [Get-P149Verdict.ps1:2225](tools/p149-rig/Get-P149Verdict.ps1#L2225) | 「仅 `proven` 且无失败 exit 0，`unresolved` / `disproven` 打印判定并 exit 1」 | 已复算出 `unresolved` 的缺机制令牌样本先被通用失败分支截断，只打印 `VERDICT: FAIL`。保留失败诊断和退出 1，同时区分「已复算为 `unresolved`」与「输入不足、无法复算」，补双 shell 输出断言。

LOW | [agent_runner_native_p149_windows_test.go:4173](internal/adapters/agent_runner_native_p149_windows_test.go#L4173) | 「运行于 helper 进程内，生产恒 nil。」 | 当前降级臂在测试进程直接调用槽写入器和类判定函数。把同一 flush 失败注入放进独立 helper，并断言缺令牌轮不能通过证据复算。

**可证伪性与无法验证部分**  
现有装置能区分未提交与已提交，也能把「头提交有完整 trace 和令牌、重开却为空」判作反例；上述缺口影响的是哪些证据有资格进入该判定。只读核对确认了归档的 50 个轮目录、100 份 marker/round 文本及抽样的 `store/` 排除，未重新计算 159 件摘要或 journal 链。现有记录也不足以证实 `Invoke-P149Matrix` 在两个 shell 各完成一套真实矩阵、空 build/vet/gofmt 日志对应的退出码，或后续 ⑧/⑨ 的正式归档与门禁。未执行命令，未修改任何文件。

FINAL REVIEW: FINDINGS
