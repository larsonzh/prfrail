# P101 DIRECTIVE-OB53-OB135-SWEEP · ① 架构方案书

- 角色：① 架构（DeepSeek V4 Pro，M 档治理片）；只读分析，除本文件外不改任何文件、不提交不推送。
- 日期：2026-11-29；全部引文来自磁盘实读，行号为当前 HEAD 实读值。

## 0. 起跑消息行号核验（如实指出偏差）

| 起跑消息 | 实读 | 判定 |
|---|---|---|
| §2.2 :307 / §2.4 :355 / §5.1 :520 / §5.2 :567 / §7.5 :829 | 一致 | ✓ |
| OB-53 :1173 / OB-135 :1255 / OB-148 :1268 / OB-149 :1269 | 一致 | ✓ |
| ai_probe_copilot.go Model 字段 :81；copilotCLIProbeLaunchSpec 调用 :189/:207 | 一致 | ✓ |
| ai_probe_copilot.go「一致性校验 :250」 | 实读为 :248-250（Probe 内 declared 输入一致检查）与 :213-215（frozen 模板等值）两处 | ≈（+0/−2，无实质影响） |
| ai_probe_copilot.go「参数拼装 :326-345」 | 实读 `copilotCLIProbeArgs` :326-344，`--model` 拼装 :335；`copilotCLIProbeLaunchSpec` 本体在 **executor 文件 :350-379** | ≈（跨文件注记） |
| executor「--model 校验 :431-442」 | 实读 `copilotCLIProbeValidateFlagValue` :434、`case "--model"` :436-438 | 偏移 +5 |
| executor「copilotCLIProbeModelToken :477-500」 | 实读 :483-500 | 偏移 +6 |
| ai_preflight_test.go:117 | 一致（`Model:"auto"`，host-auth） | ✓ |

## 1. 候选 a —— OB-53 成本上限重估

**判定：无需再修订数值；OB-53 处置列收口改写（待议 → 已处置）。**

依据（实读）：
- §7.5:849-858 单价表为 2026-10-22 operator UI 实读；§7.5:860「上下文档位计价注记」已由 P98 按 operator UI 实读 **2026-11-28** 修正（Neon 不分档、Carbon 两档不分档、使用口径句）⇒ ⑦ 计价已是最新读数状态。
- §7.5:866 兜底句：计价页不可得 / 无预估真值源 ⇒ 按 §1.7.2 停下升级，**不得自行估算或填写**。本片**无 operator UI 新读数**（起跑消息所给 2026-11-28 读数即 P98 已消费的那次）⇒ 数值一律不动。
- 残余过期面仅一处：§7.5:847「成本梯度提示」行（Flash 0.15/0.6、V4 Pro 0.66/1.98 USD/1M）无日期标注、无 2026 新读数 ⇒ **维持既有条款并明示「无新读数」**，下次取得读数后按 §1.7.2 修订，本片不估数。

修订文本草案（§12.4 OB-53 处置列，逐字可落盘；现象列按 §11.1 不回改）：
`**已处置**（P101，2026-11-29）：成本上限重估子项已由 P98 的 §7.5 上下文档位计价注记（2026-11-28 operator UI 实读）承；§7.5:847 成本梯度提示行无 2026 新读数、维持既有实测值（无新读数，§7.5 兜底句不估数），待下次 operator UI 读数按 §1.7.2 修订；链配置侧 model:"auto" 子项由本片另立处置（见本片报告）。`

边界：不动 §7.5 任何数值与表格；不改 §5.2/§8.2 档位；⑥ 不因本项触发；SELFTEST 总数不变。

## 2. 候选 b —— model:"auto" 禁令三案

出现面盘点（实读）：测试 fixture 5 处——`ai_preflight_test.go:117`、`ai_provider_test.go:13`、`p85_t8a_tester_test.go:676`、`internal/console/config_ai_test.go:50`、`internal/console/runtime_supervised_test.go:1530`；`internal/release/workflow_mutation_test.go:111` 为 `GOTOOLCHAIN=auto`（无关域）。`schemas/`、`examples/` 无 `"auto"`；`schemas/chain.schema.json` 有 4 处 `model`（task :116、codeStep :157/:186/:217，`$ref` 到 `$defs/id`，pattern `^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$` 允许 `auto`）但属**任务定义域**，与 `ai.profiles[].model`（OB-51 ② 确认无 JSON Schema、由 Go 校验 `ai_provider.go:47-53`）不同域。`CONTRACTS.md:268/:283` 的 `auto` 是 SessionBridge 通道域（无关）；`testdata/contracts/invalid/core-config.json:239` 为 task 域 `"default-model"`（非 auto）。代码面：`copilotCLIProbeModelToken`（executor :483-500）仅做字符类校验（auto 合法）；`copilotCLIProbeValidateFlagValue` case "--model"（executor :436-438）逐值校验；`copilotCLIProbeArgs`（ai_probe_copilot.go :326-344，:335 拼装）。

语义要点：host-auth 下 `Model:"auto"` 是 Copilot CLI 自动路由的既有合法用法（ai_preflight_test.go:117 即此形态）；OB-53 关切 = 路由不可预测 ⇒ 无法核查是否间接触黑，违反 R2.2「显式传 model」精神。

| 案 | 改动面（精确落点） | 对既有测试的影响 | ⑥ | SELFTEST | 风险与最小可证伪验证 |
|---|---|---|---|---|---|
| A 纯准则 | §2.4（:355 起）末尾增禁令句 + `{,_EN}` 镜像 | 0（不改 Go 测试；:117 的 auto 仅测试层） | 按 §7.2 三条件可跳；本片涉 §2.4 规则语义，建议仍做 1 次 | 不变（810） | 无 fail-closed，OB-98 已证「过程约束对 Flash 无效」；验证 = G3 镜像对称 + G6-5 引用可解析 |
| B 准则+代码 | 同 A + `copilotCLIProbeValidateFlagValue` case "--model"（executor :436-438）加 `value == "auto" ⇒ ErrAIBYOKConfinement`（**推荐落点**：executor argv 层最小面）；备选更大面 = `ValidateAIProviderProfile`（ai_provider.go:51） | 探针 launch 路径测试受影响（需核验 p85_t8a_tester_test.go:676）；ai_preflight_test.go:117 用 fakeAIChannelProbe **不触 argv** ⇒ 不受；ai_provider_test.go:13 仅在选备选落点时受影响 | **必做**（触 internal/** 语义） | 不变（810，判据未动）；`go test` 新增 2-4 条 | host-auth auto 既有语义被禁，须修订文本明示并经用户裁定；验证 = 变异：删守卫 ⇒ `Test...RejectsAutoModel` 变红 |
| C 准则+代码+契约 | B + `CONTRACTS.md:222`（profile 字段句）追加「`model` 不得为 `auto`」+ `{,_EN}` 镜像；**不触** chain.schema.json（task.model 为另一域，落入即错域）；ai.profiles 无 schema（OB-51 ②）⇒ 无 schema 落点 | 同 B；契约夹具域无 profile auto ⇒ 夹具改动近零 | **必做** | 不变（810） | CONTRACTS 触「契约先行」②a 与 G3 双语对称，审查面加大；收益 = 契约/代码/准则三层一致（OB-52 教训） |

**推荐：C 案（收窄版）**。理由：① OB-53 立项原文即「schema 或代码禁止」——A 案不满足立项语义且无执行层约束；② C 收窄版落点精确、无错域风险（不触 chain.schema.json）；③ 禁令句与代码拒绝同步，杜绝「准则禁、代码透传」的 OB-52 式分歧。边界：不改 task 域 schema；不新增 ai.profiles JSON Schema；禁令域 = profile 配置 + 探针 argv（host-auth 的 auto 同样被禁，语义变化在修订文本中明示）。

§2.4 禁令句草案（逐字，插于 §2.4「白名单闭集」段之后）：
`**链配置 model 禁令**：链配置 \`ai.profiles[].model\` 不得取 \`"auto"\`（自动路由使实际模型不可核查，违反 R2.2 的显式传 model 与白名单闭集可核查性）；\`auto\` 在探针 argv 层由代码 fail-closed 拒绝（internal/adapters/ai_probe_copilot_executor.go）。`

## 3. 候选 c —— OB-135 排除域

两案：
- **放宽案**：§5.1:557 排除句改为「位置合法而仅次序违规」可走特例（新增门槛/豁免子款）。连带性判定：G9 判据**不连带**（G9 守「提交进仓库」静态形态，v1.38 起，§6.3:702 列表；排除域属 §5.1 处置架，两域无耦合）；D 计数口径（特例成立仍计 D）与非自愈档句（:561）不变；但需改 §5.1 正文 + `{,_EN}` 镜像 + 附录 C 新块。
- **不放宽案**：维持 :557 原文，OB-135 处置列翻 `已处置`（附裁定注记：维持排除域、不得作先例），正文零改动（可选在 §5.1 段尾加一句裁定注记）。

**推荐：不放宽**。理由：① v1.56 特例设计意图 =「位置误放 + 同命令建删 + 零残留」三重组合，位置违规是前置条件；「位置合法而仅次序违规」时自愈档次序（自报→读数→自删）物理可达，无需豁免；② P34 已按非自愈档处置、D 计数事实不变，无修复压力；③ P82（v1.71）刚固化同域处置架，放宽将重开该域并稀释位置闭集纪律；收益不抵风险。边界：不动 §5.1 特例五项门槛、G9、D 计数口径。

修订草案（§12.4 OB-135 处置列）：`**已处置**（P101，2026-11-29，裁定不放宽）：排除域维持原文（位置合法而仅次序违规仍不适用特例、按自愈档/非自愈档处置）；该情形自愈档次序物理可达，无放宽必要；属 §5.1 正文裁定维持、不得作为先例。`

## 4. 候选 d —— OB-149 登记文本 + 升版

- OB-149（:1269）行文与 OB-148 同构，四要素齐（裁决人=用户；日期=2026-11-29；理由=治理片改规则语义+无满足试点标准的可起跑对象；依据=P101 起跑消息原文）+ 顺延第 27 次 + 机械核对实况 + 不得作先例 ⇒ **无需微调**。
- 版本判定：当前 v1.85（§0.3 实读）⇒ 本片 **v1.86**；类型 = **MINOR**（§0.2:35-36：规则增补，不改角色集/流水线结构；即便 B/C 案触 internal/** 亦不升 MAJOR）。
- §0.3 新行要素：`v1.86 | 2026-11-29 | **切片 P101 DIRECTIVE-OB53-OB135-SWEEP 落地（治理片 [SLICE]，M 档）**：① §2.4 增链配置 model:"auto" 禁令句；② 代码 fail-closed（executor --model 拒绝 auto）；③ CONTRACTS.md:222 同步一句；④ OB-53 处置列翻已处置（成本重估由 P98 承、成本梯度提示无新读数维持）；⑤ OB-135 裁定不放宽并翻已处置；⑥ 附录 C 增 C.0bg。**不改 §2.2 / §5.2 矩阵 / §7.5 数值 / §6.3 判据本体 / G5-b 闭集 / chain.schema.json；SELFTEST 810 不变。** | P101（本片）`
- 受影响在飞切片列：`P101 DIRECTIVE-OB53-OB135-SWEEP`（本片）；无其它（队列清空、S2 前 blocked，OB-148 已声明）。

## 变更包与验收对（按推荐方案）

**文件清单**：① `docs/DELIVERY_DIRECTIVE.md`：头部 v1.86、§0.3 新行、§2.4 禁令句、§12.4 OB-53/OB-135 处置列（OB-149 已登记不动）、附录 C 新块 C.0bg；② `docs/DELIVERY_DIRECTIVE_EN.md` 逐字镜像；③ `docs/CONTRACTS.md` + `_EN.md`（:222 段一句）；④ `internal/adapters/ai_probe_copilot_executor.go`（case "--model" 拒绝 auto）；⑤ `internal/adapters/ai_probe_copilot_executor_test.go`（拒绝 + 变异断言）；⑥ fixture 核验（预计 p85_t8a_tester_test.go:676 需调整；ai_preflight_test.go:117 不触 argv 不受影响——以实现者核验为准）。

**双语镜像**：指令对 `DELIVERY_DIRECTIVE{,_EN}`、契约对 `CONTRACTS{,_EN}` 逐字镜像；**numstat 对称预期**：两对各自 CN/EN +N/−N 相等（G3(a.1)）。

**⑥ 输入包要点**：完整 diff（准则对 + 契约对 + executor + 测试）、auto 拒绝的变异证明声明、SELFTEST 810/810 读数、go test 读数、错误类（ErrAIBYOKConfinement）不变声明。

**⑦ 输入包要点**：本方案书、⑤/⑥ 清单、完整 diff、§7.5/§5.1 原句摘录、SELFTEST 不变读数、自由度清单（§1.7.3）、派单表机械读取记录。

**SELFTEST 总数**：**不变（810）**——本片不改 `tools/gates/**` 判据本体；新增的 auto 拒绝断言属 `go test ./...` 用例（+2~4 条），非 SELFTEST。
