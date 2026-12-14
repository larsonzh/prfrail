# P122 `S2-PRE-REASSESSMENT` · ③ 测试工程师核对报告（只读核对）

- 环节：③ 事实核对 · 载体 `prfrail-tester` · 模型 `DeepSeek V4.1 Flash (deepseek)`
- 时间：2026-12-11 · 仓库根 `d:\LZProjects\prfrail`
- 基线：HEAD = `a2fd2a5`；工作区态 = 台账对 2 件已修改、报告对 2 件未跟踪、`internal/` 零改动（故代码锚点即提交基线原文）
- 只读声明：未改动 `docs/`、`internal/`、台账与任何既有文件；本文件是本次唯一新增产物
- 核对范围：报告对（CN 权威）、P121 报告、P114 方案书 §4/§5、`CHECKLIST_v102`、`REMAINING_SLICES` P122 段、方案书原件、三处代码锚点

判据说明：下文「实测」均为本机磁盘原文或本机命令原始输出；行号以磁盘为准；探针 0、无网络调用、无 VM、无代理。

## 1 核对表

### 1.1 核对项 1 —— 判定式与 P121 §1/§5 逐字口径

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| 判定式与结论 | `node` 读磁盘逐段文本比对 | 报告 `:11` 为 「`S-G8-unlockable := P1 ∧ P2 ∧ P3` 等于 **false**」；P121 `:9` 同判定式、同结论（false，A 分支裁定口径） | PASS |
| P1 口径 | 同上 | 报告 `:11` 「P1「装配路径真实使用」半面不成立」；P121 `:11` 同字面（含「半面不成立」） | PASS |
| P2 口径 | 同上 | 报告 `:11` 作「P2 dispatch 面不可达」；P121 `:12` 作「P2 dispatch 半面不可达」，而 P121 `:54` 作「P2 真实 dispatch 面：不可达」 | PASS（同义压缩，见 F5） |
| P3 口径 | 同上 | 报告 `:11`「① 通过 / ② R-1 / ③–⑦ 结构性不可执行」与 P121 `:13`（① 通过含 exit=0、ok=true、status=available、requestsUsed=1；② 为 R-1；③–⑦ 结构性不可执行、fail-closed 归因）及 `:55`（七项无一冒充通过）三项逐一对应 | PASS |
| 四反例口径 | 报告 §3 四项对 P121 §4 | 报告 `:45`–`:48` 与 P121 `:46`–`:49` 同名同序：① 守恒（提升腿 PASS、摘要全绿、零 residue）；② 身份回归（非提升 19 PASS / 2 SKIP、提升双绿、绝不回落）；③ S1 同身份对照（name 与 handle 两形态 REFUSED、摘要跨实例不恒等、根因 FileID、ce3-03）；④ 平台等价（Windows 本机面、无跨主机等价声称） | PASS |
| 推翻条件口径 | 报告 §3 四条对 P121 §5 表 | 报告 `:52`–`:55` 与 P121 `:60`–`:63` 判定词一致（① 不适用；②③④ 无触发证据；④ 前提不成立） | PASS |

### 1.2 核对项 2 —— 代码锚点（只读，行号实测）

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| `AgentRunnerProcessConfig` 无身份字段（定位提示 `:41`） | 逐行打印 | `internal/adapters/agent_runner_replay_dispatcher.go:41` = `type AgentRunnerProcessConfig struct {`；`:42`–`:45` 字段为 `Command`、`Args`、`Env`、`Grace`；`:46` = `}`。结构体完整面内零身份字段 | PASS（行号零漂移） |
| `agent_runner_pinned_cli.go:294` 的 `ProcessSpec` 字面量无 `Identity` | 全文件 `ProcessSpec{` 定位 + 字面量体逐行读 | 字面量起于 `:294`（`guard.StartManaged(ctx, guard.ProcessSpec{`），体 `:295`–`:303` 为 `Command`、`Args`、`Dir`、`Env`、`Stdout`、`Stderr`、`OnSpawn`，无 `Identity`；全文件 `Identity` 命中 19 处均不落在该字面量内 | PASS |
| 上述判定可证伪（正向对照） | 反查该字段确实存在且能被同一匹配命中 | `internal/guard/process.go:96` 的 `ProcessSpec` 含 `Identity ProcessIdentitySpec`（`:137`，注释写明 zero value = 操作员当前身份）；`internal/guard/process_identity_windows_test.go:168` 存在 `&ProcessSpec{Identity: ProcessIdentitySpec{` ⇒ 匹配器对 `Identity` 可命中，负结果非匹配器失效所致 | PASS |
| Step 6b 冻结（`:376`）早于 Step 8 引擎（`:465`） | 打印两行原文与相邻上下文 | `:376` = `if err := agentRunnerFreezeRunPolicy(options, tasks, store); err != nil {`（Step 6b 注释起 `:369`）；`:465` = `// Step 8: the engine.`（引擎构造 `chain.New` 在 `:495`）；其间 `:459` 的 `claimPublishLease` 亦在引擎之前 | PASS |
| 报告 §6 注入面 `:1502` 与 `:1505` | 打印原文 | `:1502` = `func agentRunnerRunRequest(record …, process adapters.AgentRunnerProcessConfig, …)`；`:1505` = `Launch: chain.AgentRunnerLaunchRequest{`。与 P114 §5 子片 1 的注入面锚一致 | PASS |

### 1.3 核对项 3 —— P114 方案书引用

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| §4 判定式 | 逐字比对 `01-arch-design.md` | `:64` = 「**判定式**：`S-G8-unlockable := P1 ∧ P2 ∧ P3`」，与报告 `:35` 完全一致 | PASS |
| §4 四反例 | 同上 | `:69` 四反例为 ① 守恒、② 身份回归、③ S1 同身份对照、④ 平台等价；报告 §3 同名同序 | PASS |
| §4 P1/P2 定义 | 语义比对 | P1 见 `:65`（受管身份或受限令牌机制实现于 guard + 装配路径真实使用）；P2 见 `:66`（0 rights 且返回 nil + Step 6b 通过 + 真实 dispatch：permit 认领、R 发布、launch-intent→identity）。报告 `:79`–`:81` 与之一致（P1 略去 StartManaged 括注，保留机制主体） | PASS |
| §5 子片 5 退出判据 | 逐字读 `:82` | 原件退出判据列 = 「重评建议（不自行判）+ 门表零改动证明」；报告未逐字引用该列，但 `:9`「本片只出建议、不自行判」与 §8 门表零改动证明两句同构 | PASS（语义等价、非逐字；见 F6 备注） |
| §5 子片 5 试点标注 | 比对 `:82` | 原件标「评估类，**不可作试点**」；报告 `:27` 引「P114 路线图 L82 评估类不可作试点」，行号与内容均与实测 `:82` 一致 | PASS |
| ADR-051 双轨① | 查 `docs/ADR_REGISTER.md` | `:62` ADR-051 明写「用户 2026-12-03 裁定，双轨① 成立」⇒ 报告 `:27` 引用成立 | PASS |
| S-G1 门级措辞与外源 | 查 `docs/validation/p57-closeout-assessment.md` | `:88` S-G1 = 「CLI 可真实启动经准入的 AI 候选并计费」，状态「不可达 / 未通过」；`:101` 记 P76 Q2=(a) 判据字面 ⇒ 与报告 §4 起句及「依据 = P76 §4 与 ADR-046」一致（ADR-046 见 `ADR_REGISTER.md:57`） | PASS |

注：`docs/validation/s1-exit.md:62` 自述「S-G1…S-G8 编号体系…本文件不引入该编号」，故门级措辞的正确外源是 `p57-closeout-assessment.md` §4.2；报告 §4 未把该编号归因到 `s1-exit.md`，表述无外源错配。

### 1.4 核对项 4 —— §8 门表两文件读数复算

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| `docs/validation/s1-exit.md` SHA256 | node `crypto` 复算 | `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC`，与报告 `:141` 逐字相同 | PASS |
| 同文件字节数 | 同上 | 10221，与报告 `:141` 相同 | PASS |
| 同文件 LF 计数 | 同上 | `\n` 计数 = 76（`split('\n')` 长度 77，因文件以 LF 收尾产生尾空元素）；报告 `:141` 称 77 | FAIL（F1） |
| `docs/validation/s1-exit_EN.md` SHA256 | 同上 | `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A`，与报告 `:142` 相同 | PASS |
| 同文件字节数 | 同上 | 11792，与报告 `:142` 相同 | PASS |
| 同文件 LF 计数 | 同上 | `\n` 计数 = 76；报告 `:142` 称 77 | FAIL（F1，与 CN 同一口径误差） |
| 两文件 diff 为空 | `git diff` 与 `git diff --cached` 带双路径 | 输出长度均为 0，与报告 `:143` 一致 | PASS |
| 两文件编码形态 | 读首字节与 `\r` 计数 | 均 BOM=1、CR=0；未纳入本片变更（`git diff --name-only` 与 numstat 均不含两路径） | PASS |

补充口径证据：`docs/validation/bounddir-residual.md:155` 已登记同一类差异——「各 246 个 LF 行、结尾带 LF；此前回执 247 系 split 尾空元素误差」。按该既有口径，本片 `:141`/`:142` 的 77 属 split 尾空元素读数。

### 1.5 核对项 5 —— §11 机械读数与当前门禁

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| SELFTEST | `node tools/gates/gate.js --selftest` | 末行 `SELFTEST: PASS 849/849`，与报告 `:170` 完全相同 | PASS |
| tree 作用域读数 | `node tools/gates/gate.js --all --skip-base --scope=tree` | 实测 `GATE REPORT scope=tree changed=4`、`TOTAL_FAIL=2`（FAIL 为 `G7-b` 声明工件未暂存 17 条、`G7-f` 两份报告缺 sixstage 围栏）；报告 `:171` 称 `changed=2` 与 `TOTAL_FAIL=0` | FAIL（F2） |
| G3(a) 双语对称 | 同上输出 | 台账对 `+17/-0` 对 `+17/-0` 通过，报告对 `+232/-0` 对 `+232/-0` 通过；与报告 `:172` 的台账读数一致 | PASS |
| G4b | 同上输出 | `newCjk=503 unknown=[]`（whitelist=65）；报告 `:173` 称 `newCjk=239` | FAIL（F2，同一时点差异） |
| G6-4 | 同上输出 | PASS（scanned 498），与报告 `:174` 一致 | PASS |
| G1-a | 同上输出 | PASS，与报告 `:175` 一致 | PASS |

两处门禁红的结构性说明：`G7-b` 仅因报告声明的仓库工件尚未 `git add`（⑧b 暂存后转绿）；`G7-f` 因 ⑥ 逐字转录尚未产生 sixstage 围栏（⑦ 前后落地）。二者均非实现缺陷，但报告现值表述会掩盖其存在，故按发现项登记。

### 1.6 核对项 6 —— CN 与 EN 镜像

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| 行数相等 | 逐行切分后计有效行 | CN 232、EN 232（两侧均以 LF 收尾，`\n` 计数各 232） | PASS |
| 逐行形状（加粗 / 竖线 / 反引号 / 空行 / 标题层级） | 逐行签名比对，逐行失配计数 | CN 与 EN 同为 bold=18、pipes=218、ticks=208、blank=60、headings=17；逐行失配 0（232 行全覆盖） | PASS |
| 标题行号序列 | 提取标题行号数组比对 | 两侧 17 个标题行号序列完全相同 | PASS |
| artifacts 围栏 | 提取围栏块逐字节比对 | 两侧围栏逐字节相同（各 1443 字节，21 条目，围栏起 `:194`、止 `:216`） | PASS |
| 编码形态 | 首字节与 `\r` 计数 | CN 18070 字节、EN 22334 字节；两侧 BOM=1、CR=0、LF=232 | PASS |

说明：本项只核结构镜像与围栏一致性；英文译文与中文的语义等价不在本项范围（属 ⑤/⑦ 职责）。

### 1.7 核对项 7 —— 台账 P122 段字段与报告元数据

| 核对项 | 方法 | 实测 | 结论 |
|---|---|---|---|
| 切片名 | 台账 CN `:3157`、EN `:3144` 对报告 `:3` | 三处均为 `S2-PRE-REASSESSMENT`（P122；P114 路线图子片 5） | PASS |
| 日期 | 台账状态行对报告 `:4` | 均为 2026-12-11 | PASS |
| 模型链 | 台账四要素「代价」对报告 `:5`–`:6` | 台账 CN `:3165` = ⑦ Codex 常规档 1+1 + ①⑤ V4 Pro 1+1 + ⑥ MAI 1 读 + ③ 实派 1 次 + GLM ×2；报告元数据同列表述一致（⑧ 由台账「步骤与产出」行的「② 成文（⑧ 实派）」承担） | PASS |
| 额度 | 报告 §10 对台账代价列 | ⑥ 1 读（额度 3、余 2）、⑦ 1+1、GLM ×2，均与台账一致 | PASS |
| 停点 | 台账四要素边界与步骤行对报告 §13 | 台账「停于 ⑩ 报授权、暂存不提交、不 gitee、零探针」对报告的「停于 ⑩ 报授权（不提交）、2 commit 加 2 push、仅 origin SSH」一致 | PASS |
| 阶段字段时效 | 台账 CN `:3162`、EN `:3149` 对报告 §2 | 台账状态仍写「步骤 0 完成、① 方案书待停点 1 裁定」，而报告 §2 已转录停点 1 五项裁定 | FAIL（F4） |
| 台账路径不含门表件 | 文本检索 P122 段 | §8 第 1 条字面称「台账 P122 段不含 `docs/validation/s1-exit{,_EN}.md`」，实则台账 CN `:3170`／EN `:3157` 该路径以否定式出现 | FAIL（F3） |

## 2 发现表

| file:line | 严重度 | 描述 | 建议修法 |
|---|---|---|---|
| `docs/validation/s2-pre-reassessment.md:141`–`:142`（`_EN` 同位 `:141`–`:142`） | Low | 两门表件的「LF 行数」写作 77；实测 `\n` 计数各为 76。77 系 `split` 尾空元素读数，仓库既有勘误 `bounddir-residual.md:155` 已明确该口径差。SHA256 与字节数两项与磁盘完全一致，故属行数口径错误而非文件差异 | 改为 76，或在同句补「按 `\n` 计数」；EN 侧同步 |
| `docs/validation/s2-pre-reassessment.md:171`、`:173`（`_EN` 同位） | Low | §11 的 tree 读数 `changed=2`／`TOTAL_FAIL=0` 与 G4b `newCjk=239` 均为报告落盘前（步骤 0）快照；报告落盘后实测 `changed=4`、`TOTAL_FAIL=2`、`newCjk=503`。两处红为 `G7-b`（工件未暂存）与 `G7-f`（sixstage 未产生），属本阶段结构性预期 | 为该组读数加时点注记（步骤 0 时点），并显式列出 `G7-b`／`G7-f` 的预期转绿节点（⑧b / ⑦ 转录后）；或 ⑨ 复跑后整组替换为定稿时点读数 |
| `docs/validation/s2-pre-reassessment.md:133`（`_EN` 同位） | Low | §8 第 1 条字面断言「台账 P122 段不含 `docs/validation/s1-exit{,_EN}.md`」与事实不符：台账 P122 段「执行要点」行含该路径字符串（否定式表述）。声明工件清单确实不含该两路径（G5(d) 亦只读围栏） | 改为「`artifacts` 围栏与台账 P122 段的声明工件清单不含该两路径（台账仅在零改动证明句中以否定式提及路径字符串）」 |
| `docs/t027/REMAINING_SLICES.md:3162`（`_EN:3149`） | Low | 台账状态字段仍写「步骤 0 完成、① 方案书待停点 1 裁定」，与报告 §2 已转录的停点 1 裁定及当前阶段不同步 | ⑨ 完成记录回填时一并刷新为当前阶段；不得以该滞后表述进入 ⑩ |
| `docs/validation/s2-pre-reassessment.md:11`（`_EN` 同位） | Info | 「P2 dispatch 面不可达」对 P121 `:12`「P2 dispatch 半面不可达」作同义压缩；P121 `:54` 存在同形表述「P2 真实 dispatch 面：不可达」⇒ 未改口径 | 无需修改；如需最严可在括注并列 P121 `:54` 原句 |
| `docs/validation/s2-pre-reassessment.md:136`（`_EN` 同位） | Info | §8 第 4 条「步骤 0 与 ⑨ 与 ⑧b 两时点…前后相等」中，⑨／⑧b 时点读数尚未发生；当前仅步骤 0 时点可核 | 属前瞻性陈述，非缺陷；⑨／⑧b 按句回填 |

## 3 可证伪性说明（每条核对的翻红条件）

- 核对项 1：若 P121 原文改为「半面成立」或 P3 任一分解项改判，锚句文本断言即失配（脚本对每个锚句做整除相等断言，非人工目视）。
- 核对项 2：若 `agent_runner_pinned_cli.go:294` 字面量出现 `Identity:`，匹配器即命中并翻红；正向对照已在 `guard` 测试 `:168` 证明该匹配器可命中 `Identity`，故 PASS 不是匹配器失效的结果。若 `:376` 与 `:465` 次序互换，两行原文断言失配。
- 核对项 3：若 P114 §4 判定式、四反例名称或次序变更，或 §5 子片 5 行退出判据被改写，比对即失配。
- 核对项 4：SHA256 与字节数为同源强断言，任一字节变化即翻红；LF 计数为独立口径，正是本片翻红之处（76 对 77）。
- 核对项 5：SELFTEST 分母变化、或 tree 作用域 `changed`／`TOTAL_FAIL`／`G4b` 变化，即与 §11 现文失配；本次实测已使 §11 三处读数失配。
- 核对项 6：任一侧增删一行、或某行增减一对 `**`／一个竖线／一个反引号／一个空行、或标题层级变动，逐行签名失配计数即大于 0。
- 核对项 7：台账任一字段与报告元数据不等即失配；本片两处失配（阶段字段、§8 第 1 条字面）已登记。

## 4 未验证与限制

- 「permit 认领 0、无 run 目录」为 P121 时点事实；本环境仅能确认本片目录下无 run 产物（`tmp/P122-S2-PRE-REASSESSMENT/` 无 run 子目录），无法独立复证 P121 的 permit 计数。
- §8 第 4 条的 ⑨ 与 ⑧b 时点读数尚未发生，本报告只核步骤 0 时点。
- 报告 §5 门表依据链中的 `P108 未改`、`P110 与 P111 未改` 等历史结论未逐片复核（超出本次核对项清单）。
- 英文译文与中文的语义等价未评估（本报告只核结构镜像与围栏一致性）。
- 本核对未运行 `go test`／`go build`：本片零代码改动（`internal/` 与 `go.mod` 无差异），无新增测试面可执行。

## 5 原始读数附录

### 5.1 代码锚点

```text
internal/adapters/agent_runner_replay_dispatcher.go
41: type AgentRunnerProcessConfig struct {
42:     Command string
43:     Args    []string
44:     Env     []string
45:     Grace   time.Duration
46: }

internal/adapters/agent_runner_pinned_cli.go
294: process, err := guard.StartManaged(ctx, guard.ProcessSpec{
295:     Command: launcher.config.Executable,
296:     Args:    append([]string(nil), args...),
297:     Dir:     launch.Dir,
300:     Env:     append(append([]string(nil), effectiveEnv...), agentRunnerEvidenceDirEnvVar+"="+evidenceDir),
301:     Stdout:  stdout,
302:     Stderr:  stderr,
303:     OnSpawn: onSpawn,
304: })

internal/console/runtime_agent.go
369: // Step 6b (T2 / finding F3): freeze the run's policy before anything can
376: if err := agentRunnerFreezeRunPolicy(options, tasks, store); err != nil {
465: // Step 8: the engine. Every port is the assembly runtime unless the
495: engine, err := chain.New(ctx, chain.Options{
```

### 5.2 门表件复算

```text
docs/validation/s1-exit.md     bytes=10221 sha256=0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC LF=76 CR=0 BOM=1
docs/validation/s1-exit_EN.md  bytes=11792 sha256=6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A LF=76 CR=0 BOM=1
git diff (both paths) = 0 bytes ; git diff --cached (both paths) = 0 bytes
```

### 5.3 报告对形态

```text
docs/validation/s2-pre-reassessment.md     bytes=18070 BOM=1 CR=0 LF=232
docs/validation/s2-pre-reassessment_EN.md  bytes=22334 BOM=1 CR=0 LF=232
CN bold=18 pipes=218 ticks=208 blank=60 headings=17
EN bold=18 pipes=218 ticks=208 blank=60 headings=17
shapeMismatch=0 ; headingLineSeqIdentical=true (17) ; fenceIdentical=true (1443 bytes, 21 entries)
```

### 5.4 门禁

```text
node tools/gates/gate.js --selftest
SELFTEST: PASS 849/849

node tools/gates/gate.js --all --skip-base --scope=tree
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4
PASS  G3(a) symmetry + mirror parity :: docs/t027/REMAINING_SLICES.md +17/-0 vs _EN +17/-0 OK || docs/validation/s2-pre-reassessment.md +232/-0 vs _EN +232/-0 OK
PASS  G4b CJK diff minus whitelist :: newCjk=503 unknown=[] (whitelist=65 whitelist-source=worktree)
FAIL  G7-b artifact path/disposition resolvable :: declared repo artifact not resolvable (not staged in the index), 17 entries
FAIL  G7-f sixstage transcript contract :: both reports name INDEPENDENT SCAN but carry no sixstage fence
PASS  G6-4 expiring literal :: no expiring literal on added lines (scanned 498)
PASS  G1-a table structure :: no doubled bar on added rows
TOTAL_FAIL=2
```

TEST: DONE
