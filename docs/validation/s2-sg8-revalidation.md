# P121 报告：`S2-SG8-REVALIDATION`（S-G8 复验 · 判定式 false · S-G8 维持 blocked · 停于 ⑩ 不提交）

- 切片：`S2-SG8-REVALIDATION`（P121；P114 路线图子片 4）· 分级 [SLICE] · 验证复验 + 条件实现（死代码删除必改）· 规模 M · 中高风险
- 日期：2026-12-11 · 主控 = `DeepSeek V4 Pro (deepseek)` Max 全程一档 · ⑧ 载体 = `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin = `9ee38b7` · 准则 v1.96 未升版
- 角色链：①⑤ `DeepSeek V4 Pro (deepseek)` · ②③⑧ `DeepSeek V4.1 Flash (deepseek)` · ⑥ `MAI Code 2 Flash (copilot)` · 盲审与⑦ `GPT-5.3-Codex (copilot)` 常规档 · GLM `GLM-5.3-Flash (glm)` ×3

## 1 结论摘要

- 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = **false**（A 分支裁定口径；停点 1 裁定见 §2）。
- P1「装配路径真实使用」半面不成立：`internal/adapters/agent_runner_pinned_cli.go:294` 的 `ProcessSpec` 字面量无 `Identity`（零值 = current）、`AgentRunnerProcessConfig` 无身份字段（`agent_runner_replay_dispatcher.go:41-46`）、P115 报告 `docs/validation/s2-managed-identity.md:10` 已登记「生产装配仍以 current 调用」。
- P2 dispatch 半面不可达：Step 6b 策略冻结（`internal/console/runtime_agent.go:376`）先于 Step 8 引擎（`:465`），本片 permit 认领 0、无 run 目录。
- P3：① 通过（`exit=0`、`ok=true`、`status=available`、`requestsUsed=1`）；② 为 R-1（BYOK 凭据未供给，禁闭与注入不可执行）；③–⑦ 结构性不可执行（fail-closed 归因）。
- S-G8 **维持 blocked**、门表零改动、本片**不宣称解锁**；退出 = 证据包 + 重评建议交子片 5。
- 推翻条件逐条评估：① 不适用（进程从不启动）；②③④ 无触发证据（§5）。
- 本片停于 ⑩（⑩ 停点已到达），未提交、未推送。

## 2 停点 1 裁定转录（用户 2026-12-11）

| 候选 / 议题 | 裁定内容 |
|---|---|
| a 七项口径逐项执行计划 | 全采；每项落「环境 + 命令形态 + 实测读数 + 判定」四列，未执行项写明结构性归因，不得以「未执行」冒充「通过」 |
| b 四反例计划与口径 | 全采；四反例全量执行（不取方案书 §4 的「至少 3 个」下限） |
| c 探针预算分配 | 全采；总额 20，① 付费 1，② 零探针 |
| d 环境与波及面 | 全采；A 分支（零装配改动）、预检先行处置优先级、BYOK 不供给、提升腿用户本人执行 |
| e 模型与轮次确认 | 全采；全程一档 Max，不得中途改档 |
| 问题 1 分支选择 | **A 分支**：按现状复验（① 可用性 + 四反例全量 + 死代码删除 + ③–⑦ 结构性归因）；B 分支（扩范围接装配身份线）仅作对照、须重估 |
| 问题 2 连通性不可达处置 | 预检先行，优先级 = 等网络 > 临时代理默认不开 > 豁免 ①；不可达即停报用户 |
| 问题 3 BYOK 凭据 | 不供给（维持 R-1；不以可用性替代禁闭结论） |
| 问题 4 提升腿执行 | 用户本人执行，窗口 = 切片执行期 |

## 3 七项口径逐项结果

| 环境 | 命令形态 | 实测读数 | 判定 |
|---|---|---|---|
| ① host-auth `ai check`：Windows 本机直连（不开代理、不开 VM）；预检五件全绿（pinned CLI 命中 DR-1 pin、host-auth 凭据在位、安装目录 admin-owned 只读、`curl -sI` = HTTP 200） | `prfrail-p121.exe ai check --chain chain-host.json --channel agent-runner-cli --copilot "C:\Program Files\prfrail-copilot\copilot.exe" --max-requests 1 --out availability.json --workspace ws --json`（显式模型 `gpt-6-luna`，禁 `auto`） | `EXIT=0`、`ok=true`、`status=available`、`requestsUsed=1`、DURATION_MS=20821、`profileConfigHash=sha256:a718e384…379a67c`（与 P112 C1-r2 一致）、`availability.json` SHA256=352B04FA…B7945 | **通过**（付费 1、剩 19，见 `03-run/probe-ledger.md`） |
| ② secret/BYOK 禁闭与注入：Windows 本机；只读预检，零探针 | `[Environment]::GetEnvironmentVariable(<KEY>,'Process')` 存在性；`cmdkey /list \| Select-String 'ProofRail'` | 五键（`COPILOT_PROVIDER_TYPE/BASE_URL/API_KEY/MODEL/WIRE_API`）全 `PRESENT=False`；`ProofRail` 凭据目标 0 | **R-1 不可执行**（如实登记；不以可用性替代禁闭结论） |
| ③ host-auth `prfrail run` 端到端：不适用——装配 Step 6b 冻结在 dispatch 前 fail-closed（`runtime_agent.go:376` 先于 `:465`），且生产装配传零值 Identity（`agent_runner_pinned_cli.go:294`），观测判定的是操作员令牌 | 不适用（本片未提交 `prfrail run`） | 现网 guard 证据：name 与 handle 两形态均 `REFUSED`，策略目录与其父目录各报 5 项 mutation rights（`03-ce/ce3/ce3-00-guard-precheck.txt`）；摘要 `sha256:fa9d96f1…e41f72` 与 P112 冻结值不恒等，权威根因 = 观测行含对象 FileID（`03-ce/ce3/ce3-03-digest-root-cause.md`）；permit 认领 0（未提交 run、无 run 目录） | **结构性不可执行（fail-closed）**——归因：P112 §3 / P85 T2/F01 / `docs/SECURITY.md` 信任边界 / ① 计划书 F2（装配不接身份）；不写作通过 |
| ④ 三态注入：不适用——三态写入/读取面依赖真实 run 的子进程产物；无 run 即无产物 | 不适用 | 无产物 | **结构性不可执行**（归因同 ③；P112 §2 措辞沿用） |
| ⑤ 计量可核对：不适用——无真实 run 即无 `usage.json`，严格解码与 R/C 结算不可执行；`ai check` 计量记录不替代 run 级契约 | 不适用 | 无产物 | **结构性不可执行**（归因同 ③） |
| ⑥ 矩阵比对：不适用——契约是「执行矩阵等于真实 argv」，真实 argv 只在 dispatch 出现，无对照对象 | 不适用 | 无真实 argv 产物；窄替代（P109 装配单测 + `runtime_agent.go:1505` 注入面）不满足字面契约，只登记、不判通过 | **结构性不可执行**（归因同 ③） |
| ⑦ 否定三例：不适用——超时 / 外部停止 / 日志截断需在途 run | 不适用 | 无产物；KL-4 未观测，替代前提 C6/C7 同样未执行 ⇒ 前提不成立 | **结构性不可执行**（归因同 ③；P112 §2 措辞沿用） |

## 4 四反例结果

- **① 守恒**：提升腿 `TestP116AclRehearsalWindows` PASS 42.67s、无 SKIP（A-neg 面）；`elevated-summary.json` 为 `ok=true` / `guardExit=0` / `residue` 空。「零 dispatch」以结构面固化：`:376` 冻结先于 `:465`，且 permit 认领 0，不虚报为实测 dispatch。
- **② 身份回归**：非提升 19 PASS / 2 SKIP（两者均因非提升而跳过，照录并转入提升包）；提升 A1 两腿 PASS——`TestDeriveManagedIdentityTokenDedicatedSuccessWindows` 0.30s、`TestManagedPolicyProofRefusedForDedicatedSubjectWindows` 0.40s；派生失败即拒绝，绝不回落操作员令牌。
- **③ S1 同身份对照**：name/handle 两形态 REFUSED，各报 5 项 mutation rights；摘要跨实例不恒等——P112 冻结 `sha256:3bc7b850…` 对本片 `fa9d96f1…`。**根因 = 观测行含 FileID ⇒ 跨实例逐字节恒等结构性不可行、同实例确定性已实证**（权威根因件 `03-ce/ce3/ce3-03-digest-root-cause.md`：同实例两次复跑恒等、同路径重建亦不等）；**「跨实例摘要口径修正」列为子片 5 重评候选议题**（本片不改契约与准则）。
- **④ 平台等价**：全部证据件为 Windows 本机面，无 VM、无跨主机等价声称；CI ubuntu 腿仅属提交后（本片未提交）。

## 5 判定式逐项结论

- **P1 装配路径真实使用**：不成立。`agent_runner_pinned_cli.go:294` 的 `ProcessSpec` 字面量无 `Identity`，零值即 current；`AgentRunnerProcessConfig`（`agent_runner_replay_dispatcher.go:41-46`）无身份字段；P115 报告已登记该接线缺口。判定式因此直接为假。
- **P2 真实 dispatch 面**：不可达。Step 6b 冻结 fail-closed 先于引擎启动，permit 认领 0，无 run 目录；「零 dispatch」由结构面与机械核对双重固化。
- **P3 七项验收口径**：① 通过；② 为 R-1；③–⑦ 结构性不可执行。七项无一冒充通过。
- 四反例与判定式对应：① 守恒 ⇐ P2 的零 dispatch 结构面；② 身份回归 ⇐ P3 的「观察主体 / 绝不回落」前提；③ S1 同身份对照 ⇐ P1 的身份线缺口实证；④ 平台等价 ⇐ 全部读数的证据面合法性。

| 推翻条件 | 评估 |
|---|---|
| ① 受管进程仍用操作员令牌 | 不适用：A 分支下受管进程从不启动（Step 6b 冻结处 REFUSED、零 dispatch），不存在「实际运行」的进程 |
| ② 判操作员令牌却返回 nil | 无触发证据：观测入口未达执行面，本片无该路径读数 |
| ③ ACL 供给后仍拒且归因不可复现 | 无触发证据：两形态 REFUSED 且归因恒定（策略目录与父目录各 5 项 mutation rights），同实例两次复跑摘要恒等 |
| ④ Step 6b 通过但七项任一不可执行 | 无触发证据：Step 6b 未通过（冻结处 REFUSED），前提不成立 |

### 候选议题清单（交子片 5 重评，本片不改准则）

- 议题 1：⑤⑥⑦ 整改主体三分类口径（编排件 / 子代理产出件 / 硬边界清单），目标 = 准则 §3.2 / §3.3 精确化固化；本片首次执行，逐件登记见 §7「整改主体登记」。
- 议题 2：主控脚本手段判定——只读查询与机械变换（编码 / 行尾 / 格式化 / 哈希 / 锚点提取 / 台账模板回写）按工具处理、置 `tmp/` 用完清除；产出承载语义内容 ⇒ 派对应角色创作；需入库脚本 ⇒ 走 ② 与审查链。
- 议题 3：反例③ 跨实例摘要口径修正（已登记，照录）——观测行含 FileID ⇒ 跨实例逐字节恒等结构性不可行，同实例确定性已实证；摘要恒等判据宜改为「同一目录实例上的确定性 + 拒因恒同」，或以拒因诊断文本作跨实例对照锚。

## 6 死代码删除

- 对象：`internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go` 的 `identityTestSealDirectory`（P115 件 :231，全包零调用，用户 2026-12-11 勘查确认真阳性）。
- 删除面 = 19（文档注释 4 行 + 函数体 14 + 空行 1）；999 LF → 980 LF；字节 47875 → 46969（−906 B）；零新增、零修改。

| 阶段 | SHA256 | 字节 |
|---|---|---|
| 改前 | `281DDD24B8C3E8DE9A7B27ADE9B7F485015DF01120648A30894FD28BA12EB237` | 47875 |
| 改后 | `9B41DF1C99D40A63129FBDAB596A21A8A9A7E177744052784655FC03DA39A355` | 46969 |

- 固化 hunk 见 `02-impl/deadcode-removal.md` §2（含 `git diff --no-index --unified=4`，`+` 侧为空）。
- 验证：gofmt 输出空、`BUILD_EXIT=0`、`VET_EXIT=0`、`TEST_EXIT=0`（15 包 ok、FAIL 0）、`GOOS=linux` 下 `VET_EXIT=0`；词边界残留计数 0。
- 保留面五对象核对：`identityTestSealDirectoryForDedicatedSubject`（:232）、`identityTestRunICACLS`（:199）、`identityTestCleanupResetACL`（:273）、`identityTestBuiltinAdministratorsSS`（:56）、`identityTestBuiltinSystemSID`（:57）均在且被引用。

## 7 审查链记录

| 环节 | 载体 | 轮次 | 结论 |
|---|---|---|---|
| ⑤ 预审 | `DeepSeek V4 Pro (deepseek)` | r1 + r2 | `PRE-REVIEW: PASS WITH FIXES` → `RE-REVIEW: PASS` |
| ⑥ 独立扫描 | `MAI Code 2 Flash (copilot)` | r1（额度 3 用 1，余 2） | `INDEPENDENT SCAN: PASS`（无发现） |
| 盲审 | `GPT-5.3-Codex (copilot)` 常规档 | r1（另计 +1） | `BLIND: PASS WITH FIXES`（1 条 Low，⑦ r2 覆盖） |
| ⑦ 终审 | `GPT-5.3-Codex (copilot)` 常规档 | r1 + r2（额度 1+2 用 2） | `FINAL REVIEW: PASS WITH FIXES` → `RE-REVIEW: PASS` |

- 整改映射：⑤ r1 F1（Medium，反例③根因携带面不完整）→ CLOSED（seven-items ③ 行补 FileID 权威根因指针与显式措辞）；F2（Low，删除面算术差 1）→ CLOSED（括号 13→14）；F3（Low，ce3-03 锚点微偏）→ CLOSED（改引实测 `:654` / `:807` / `:836` / `:848`）；I1/I2（Info）→ 采纳（探针三要件核对、子片 5 议题措辞）。
- 整改映射（续）：⑦ r1 两条 Low → CLOSED（tester 报告保留原句并加主控覆盖注记指向 ce3-03；ce4 末句更新为提升腿完成并全绿，与 `elevated-summary.json` 读数一致）。
- 整改主体登记（补充纪律 2026-12-11；六列照 `freedom-list.md`「主控亲修登记」逐行抄录）：

| 件 | 产出角色 | 修复性质 | 触发发现 | 等级 | 登记 |
|---|---|---|---|---|---|
| `03-run/seven-items.md` ③ 行 | ③ | 机械纠错（根因指针改 ce3-03 + FileID 行号 + 显式措辞） | ⑤ r1 F1 | Medium | 主控亲修，不追记 D（用户 2026-12-11 裁定） |
| `02-impl/deadcode-removal.md` §1 | ② | 算术纠错（函数体行数 13→14） | ⑤ r1 F2 | Low | 主控亲修 |
| `03-ce/ce3/ce3-03-digest-root-cause.md` | 主控（创作件） | 行号纠错（FileIDAt :807/:836、观测行渲染 :848 起） | ⑤ r1 F3 | Low | 主控亲修（创作主体 = 主控，报告审查链段登记） |
| `03-run/03-tester-report.md` | ③ | 追加主控覆盖注记（原文逐字不动） | ⑦ r1 L1 | Low | 主控亲修 |
| `03-ce/ce4/ce4-platform-check.md` | ③ | 结论句状态同步（提升腿全绿） | ⑦ r1 L2 | Low | 主控亲修 |

- 说明：本片三分类口径 = 编排件主控亲修；子代理产出件 Medium+ 派产出角色、Low/Info 或纯机械纠错主控可亲修并登记 `freedom-list.md`；硬边界清单任何等级派对应子代理（本片生产代码 / 测试代码 / 报告正文零主控亲修）。`03-ce/ce3/ce3-03-digest-root-cause.md` 等主控创作证据件的创作主体 = 主控，机械捕获 + 实读归因，非判断性改写。
- 审查原文逐字归档于证据包 `04-reviews/`；⑥ 五段逐字转录如下（围栏内为原文，围栏外文字不入转录）。

```sixstage
## Section A 范围

`INDEPENDENT SCAN: PASS`

盲隔离扫描实现面、七项口径、四反例、提升证据、账目及判定台账。

## Section B 发现

`(no findings)`

未发现能推翻本片证据包的材料性缺口；CE3 摘要漂移已如实保留，未冒充通过。

## Section C 证据与推理

- [实现文件](internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go)：HEAD→现状精确为 `47875→46969` 字节、仅 `0 添加/19 删除`；SHA 与交付件一致；精确符号残留数为 `0`，保留函数、常量仍存在且被引用。
- 七项：①与 [availability.json](tmp/P121-S2-SG8-REVALIDATION/03-run/availability.json) 对齐，付费 `1`、剩余 `19`；②为 R-1；③–⑦均写结构性不可执行，未替代为 PASS。
- CE1：[提升摘要](tmp/P121-S2-SG8-REVALIDATION/05-elevated/elevated-summary.json) 为 `ok=true`、零 SKIP、零 residue。
- CE2：[非提升结果](tmp/P121-S2-SG8-REVALIDATION/03-ce/ce2/ce2-nonElevated.txt) 为 `19 PASS/2 elevation-SKIP`；提升腿补绿；绝不回落由实现和测试共同证实。
- CE3：摘要包含路径、对象 FileID、DACL 等输入；[实现](internal/adapters/agent_runner_policy_write_guard_windows.go#L654) 与 [观测行](internal/adapters/agent_runner_policy_write_guard_windows.go#L807) 能支撑跨实例不恒等根因；同实例确定性及双形态 REFUSED 已实测。
- CE4 为纯 Windows 本机证据，无跨平台等价声称；P121 台账明确“不宣称解锁”，与判定式一致。

## Section D 可证伪性审计

上述结论可由现状残留、SHA、提升摘要、账目或台账回写逐项反驳。CE3 跨实例漂移是预期证据，若后续证明其拒因或双形态口径并非恒定，才构成判定缺陷。

## Section E 无法验证与推翻条件

未在本轮重新发起付费探针或提升进程；核验依赖原始捕获件。若精确调用残留非零、保留符号失效、提升摘要非绿、账目与可用性不一致，或台账改称解锁，即推翻 PASS。

INDEPENDENT SCAN: PASS
```

## 8 计量与账目

- 探针：总额 20；本片发出 1 次（① host-auth 可用性），付费 1，剩 19；逐次记账见 `03-run/probe-ledger.md`（登记先于执行、结算于执行后）。
- BYOK：零探针（四键 `PRESENT=False` ⇒ R-1）；permit 认领 0；重试 0；无自动重试。
- 偏离：R = 0、D = 0。
- GLM：`deep-reasoner` + `GLM-5.3-Flash (glm)` ×3（batch1 / batch2 / batch3 全 OK；batch3 报 1 处观测级镜像偏差 = CN 执行要点行缺「不得以未执行冒充通过」⇒ 主控已补 CN 行，双语对称保持）。
- 归档复核：主控亲修件逐件列明于证据包 `MANIFEST.md` §4（修复性质 + 触发发现）；`freedom-list.md` 的校验和已同步重算（53/53 全对）。

## 9 机械读数与门禁

- SELFTEST：`SELFTEST: PASS 849/849`。
- 三作用域（⑧b 时点）：tree `changed=62` `TOTAL_FAIL=0`；index `changed=62` `TOTAL_FAIL=0`；ci `changed=4` `TOTAL_FAIL=0`（本地 ci 作用域为 HEAD^1..HEAD 退化口径，权威覆盖由 tree / index 给出，与 P120 同口径）。
- G3(a) 双语对称：报告对 +254/-0 对 +254/-0（六形状全等）；台账对 +19/-0 对 +19/-0；DEV_PLAN 对 +1/-1 对 +1/-1。
- G4b `newCjk=516 unknown=[]`（whitelist=65）；G7-b 124 条工件行全可解析；G7-f 2 处 sixstage 围栏合规；G7-g ③ 派单行命中；G8-a 55 路径 OK；G8-b 1 包自洽（53/53 校验全对）。
- Go：`go build` / `go vet` / `go test ./...` 全绿（15 包 ok）；npm contracts `pass 4 / fail 0`（fixtureCount 157）。
- 编码：62 件 G4a 全合规（.md / .ps1 BOM+LF、.json / .txt / .js / .raw / .go.txt 无 BOM+LF）。
- 报告对 254/254 逐行五形状零失配；artifacts 围栏 62 条目逐字节相同（CN=EN）。

> 读数作用域：G3(a) / G4b 数值随 §9 自身文本回读收敛（写入前 246/506 → 收敛后 254/512）；终值以 gate 输出为准（⑧b 已回读确认）。

## 10 边界零触声明

- 准则 v1.96、门表 s1-exit、`docs/SECURITY.md`、`docs/CONTRACTS{,_EN}.md`、README、`docs/t027/CHECKLIST_v101.md` 及更早、P112–P120 报告与证据包、sessbridge 仓库全部零改动；零 S-G 断言改写。
- 本片唯一代码改动为死代码删除（`internal/adapters` 1 件）；docs 侧仅台账 P121 段、DEV_PLAN P1.9 子片 4 行、本报告对与证据包。

## 11 派单记录

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 架构 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: FINDINGS | ⑩ 回执机械读取后实填 |
| ② 实现 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | IMPLEMENT: DONE | ⑩ 回执机械读取后实填 |
| ③ 测试 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | TEST: PASS WITH FINDINGS | ⑩ 回执机械读取后实填 |
| ⑤ 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PRE-REVIEW: PASS WITH FIXES / RE-REVIEW: PASS | ⑩ 回执机械读取后实填 |
| ⑥ 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN: PASS | ⑩ 回执机械读取后实填 |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` | BLIND: PASS WITH FIXES | ⑩ 回执机械读取后实填 |
| ⑦ 终审 | independent-reviewer | `GPT-5.3-Codex (copilot)` | FINAL REVIEW: PASS WITH FIXES / RE-REVIEW: PASS | ⑩ 回执机械读取后实填 |
| GLM 交叉 | deep-reasoner | `GLM-5.3-Flash (glm)` | ×3 全 OK | ⑩ 回执机械读取后实填 |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | DOCS: DONE（本行） | ⑩ 回执机械读取后实填 |

## 12 提交与 CI

- 主提交 `ea0a7f0`（chore，62 件，+2414/-21）已推 origin（9ee38b7..ea0a7f0，SSH，未推 gitee）；范围 = 死代码删除 1 件 + 报告对 + 证据包 + 台账对 + DEV_PLAN 对。
- CI run `48698015374`（head `ea0a7f0`，attempt 1）双腿 success：两腿 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=62`、`TOTAL_FAIL=0`；包级 ok：ubuntu Test 15 + Race 6、windows Test 15，FAIL 0（windows 腿 Race / Contract fixtures 按 runner.os 常态跳过）；首跑双绿、未触发 §6.4。
- 回填提交 = 本提交（4 件 docs-only：报告对 §12 + 台账对完成记录）；其自身 CI run 按 §11.2 仅观察、不新增提交。

## 13 变更清单（artifacts）

```artifacts
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/00-briefing.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/01-arch/01-arch-design.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/02-impl/deadcode-removal.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-byok/00-byok-credential-recheck.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-byok/00-byok-credential-recheck.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce2/ce2-adapters-leg.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce2/ce2-guard-leg.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce2/ce2-nonElevated.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/01-guard-probe-source.go.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-00-guard-precheck.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-00-guard-precheck.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-00b-guard-precheck-rerun.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-00c-guard-precheck-altpath.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-01-digest-compare.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-02-samelayout.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-02b-sameinstance.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce3/ce3-03-digest-root-cause.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-ce/ce4/ce4-platform-check.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/01-pinned-cli-recheck.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/01-pinned-cli-recheck.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/02-host-auth-credential-recheck.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/02-host-auth-credential-recheck.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/03-install-source-precheck.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/03-install-source-precheck.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/04-admin-install-dir-precheck.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/04-admin-install-dir-precheck.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/05-connectivity-precheck.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/05-connectivity-precheck.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/compose.ps1	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-precheck/precheck.ps1	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/01-stdout.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/01-stdout.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/02-stderr.raw	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/02-stderr.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/03-tester-report.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/ai-install-source-proof.json	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/availability.json	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/chain-host.json	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/probe-ledger.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/03-run/seven-items.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/04-reviews/07-blind-review-01.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/04-reviews/07-final-review-r1.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/04-reviews/07-final-review-r2.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/05-elevated/README.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/05-elevated/elevated-a1-tests.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/05-elevated/elevated-guard-test.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/05-elevated/elevated-summary.json	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/05-elevated/run-elevated.ps1	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/MANIFEST.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/SHA256SUMS.txt	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/freedom-list.md	repo
docs/validation/evidence/P121-S2-SG8-REVALIDATION/input-list.md	repo
docs/validation/s2-sg8-revalidation.md	repo
docs/validation/s2-sg8-revalidation_EN.md	repo
internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go	repo
```

DOCS: DONE
