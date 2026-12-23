# P136「S2-LAUNCH-TERMINAL-DURABILITY」预审报告（⑤ · deep-reasoner · 只读）

## 总体结论：通过

实现整体忠实于停点 1 裁定 D 与方案书 §8 重述：生产代码零改动、L/T 恒 unproven、50 轮矩阵 unresolved 口径、P134 rig 护栏全保留。未发现 Medium+ 发现，仅 4 条 Low 记录项。

## 逐条核对

**1. 解析器零改动与反外推守恒 — 符合**
- 生产代码 git diff 为空：仅 `docs/DEV_PLAN{,_EN}.md`、`docs/t027/REMAINING_SLICES{,_EN}.md` 四处文档改动；新增仅 evidence 包、2 个测试文件、`tools/p136-rig/`。
- `agent_runner_replay_store_c6_evidence.go` 不在 diff 中，仍仅 1 条 `{windows,"",R-C}` 条目（grep 核实，:45-51）。
- B7 钉住未动：c6slot `len==1` 钉住（`agent_runner_publication_durability_c6slot_windows_test.go:20`）与默认 `len==0` 钉住均未修改；P136 以独立文件 `agent_runner_publication_durability_p136_windows_test.go`（仅 `windows` 标签 ⇒ 双构建都编译）补 L/T 恒 unproven 负断言（解析器级 + store seam 级 + linux/other-premise 反外推），与 B7 同向、无冲突。

**2. 矩阵 50 轮与复算器口径 — 符合，不漂移**
- 原始证据：50 round 目录、journal 50 行、`verifier/invoke-matrix.exit.txt` = `exitCode=0 rounds=5`；premise cells=10、roundsPerCell=5、rounds=50、probes=0、singleHost、volumeRoot `D:\`/NTFS/fixed、`uncoveredRecordKinds=[launch-identity, terminal-closure]` ✓。
- verdict.json：unresolved、allowedSetOk=true、decisionCellsMechanismOk=false、gate（neg 10/10 lost、pos 10/10 survived）、corruption=0、counterexamples=0、failures=[] ✓。
- `Get-P136Verdict.ps1`：允许集从磁盘 recordState/reopenState **独立重算**（非信任 round.json 字段）；区分力门、6 项全局不变量、journal 链（prefix-hash + prevHash + canonical 重建）、matrix 四件交叉核对、verdict.json 逐字段复核，算法与 P134 同型。
- **「恒 unresolved」不构成伪造缺口**：机制证据恒 false 是裁定 D 的构造性口径（终态要求 `verdict=unresolved && decisionCellsMechanismOk=false` 才 exit 0）；允许集越集 / 反例 / corruption / journal 篡改 / verdict 篡改 / payload 篡改 / marker 路径篡改均独立 FAIL（Test-P134Rig 9 个 negative fixture 全测，含 negative-allowed-set-violation-rejected 与 negative-mechanism-claim-rejected）。

**3. rig 安全护栏（P134 fix7/fix8 口径）— 保留**
- `Invoke-P136Matrix.ps1`：-Out 必须新/空、全路径 reparse point 拒绝、repo root/rig dir/drive root 拒绝、`-Rounds>=5`、verifier 三件原始输出。
- `New-P136Evidence.ps1`：非覆盖发布（含已存在空目录拒绝）、无任何 -Replace 形态（自检断言全 token 移除）、`$args`+UnboundArguments 拒绝一切额外参数/开关、Win32 句柄同一性（volume serial+file index+GetFinalPathNameByHandleW，覆盖 8.3/subst/junction）、staging 逐项核验后 Move 重试、source 逐项存在且零改动。
- `Test-P136Rig.ps1`：正/负 fixture + 静态检查（BOM+LF、可解析、无内联 `$(if...)`）+ archive/matrix 8 个负护栏用例，双 shell（PS5.1/pwsh7）。

**4. 新测试可证伪性 — 成立**
- 删解析器守卫（增填 L/T 条目）⇒ `PublicationDurabilityFor(windows,"",L/T)` 变 proven ⇒ P136 测试与 B7 钉住双红；helper 亦在 prebuild 前/后断言 L/T unproven，会整矩阵红。
- native 矩阵（tag `p136native && windows && c6slot`，CI 默认不跑，仅装置使用）与 B7 无重叠冲突；装置 seam（store 实例内存提升 L/T 耐久）仅子进程内生效、reopen 用新实例重读 unproven，不改变生产门禁语义（P135 提升腿阻断维持：`RecordLaunchReceipt` 生产代码未动）。

## 反例分析（并发 / 崩溃 / 边界）

- **并发**：50 轮严格串行、每轮独立子进程；`replayStorePublishStageHook` 全局变量仅在子进程覆盖，父子进程隔离；`waitCh` 缓冲 1 防 goroutine 泄漏；rig 以 `-run ^TestP136NativeDurabilityMatrix$` 单测运行。**无**。
- **崩溃窗口**：marker 原子写（temp+rename）保证父进程读到完整 marker；kill 后 30s 内确认退出、90s stage 超时兜底 kill；kill/等待失败、时序乱序、exit 未确认均 fail-closed（轮级 error ⇒ 矩阵 FAIL）。残余：exit 超时后 helper 可能残留，但其 5 分钟 sleep 兜底自然退出、不触用户进程（A7/P134 同型装置边界）。**无新增反例**。
- **边界**：-Out 全套护栏、Root/Out 双向包含与同一性拒绝、premise 逐字段（probes=0、singleHost、UNCOVERED 闭集）、目录形状逐项枚举（requests/completions/root 精确条目）、T 类 2300B 载荷如实登记。**无**。

## 偏离项表

| # | 描述 | 对应条款 | 严重度 | 修法 | file:line |
|---|---|---|---|---|---|
| D1 | DEV_PLAN P1.9 的 P136 条目与台账「目标/执行要点」正文仍为 A 口径（「增填 L/T 两条 proven + 解除 P135 阻断」），停点 1 裁定 D 的重述仅以追加段呈现，未回写条目正文 | 停点 1 裁定 a（②④ 重述） | Low | ⑧ 文档阶段将条目目标句改为 D 口径（矩阵 unresolved + 解析器零改动 + 阻断维持）或加「停点 1 裁定后口径见裁定段」指针 | `docs/DEV_PLAN.md:239`、`docs/t027/REMAINING_SLICES.md:3490-3500` |
| D2 | 复算器对 mechanismNote 仅校验「非空 + 与 verdict.json 一致」，不校验语义内容；叙事文本可被一致改写而不触发 FAIL | 裁定 D「定案口径」文本 | Low | 可选：复算器断言 mechanismNote 含 `not a persistence mechanism recognized` 关键词（与 P134 同型，当前不构成漂移） | `tools/p136-rig/Get-P136Verdict.ps1`（premise mechanismNote 检查段） |
| D3 | `Test-P136Rig.ps1` 未覆盖 `Invoke-P136Matrix.ps1` 的 `-Rounds<5` 拒绝护栏（护栏存在于脚本） | 方案书 §3 T9 自检面 | Low | 自检补 1 个 negative fixture | `tools/p136-rig/Invoke-P136Matrix.ps1`（-Rounds 检查）、`Test-P136Rig.ps1` |
| D4 | 04-local 的 `go-test-p136native-adapters.txt`（4.328s）与 verifier 原始 stdout（8.336s）时长不一致、未注明运行参数；roundDir 内 helper-output.txt 不在复算器目录形状检查范围（与 P134 同型） | ④ 读数记录口径 | Low | ⑧ 回写读数参数与两次运行说明 | `04-local/go-test-p136native-adapters.txt` |

## 其他关注点

- 装置 seam 直接赋值 `store.launchPublicationDurability` / `store.terminalPublicationDurability`（`agent_runner_native_p136_windows_test.go` helper 段）依赖包内字段名；若未来生产访问器语义重构（如改为实时解析 evidence 表而非读字段），装置将不再等价于生产路径——属装置与生产门禁的耦合点，P134/A7 同型，本片内无风险。
- premise 记录 `goVersion: go1.27.0`（本机工具链，高于仓库 Go 1.22+ 下限，合法）；矩阵实际墙钟 ~8s，远快于方案书「分钟级」估计，属有利偏差。
- 台账停点 1 裁定段、P137 候选登记（不启动）、ADR-063 预告均与裁定 a 一致。

PRE-REVIEW: PASS
