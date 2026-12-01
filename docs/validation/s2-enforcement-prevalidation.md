# P106 `S2-ENFORCEMENT-PREVALIDATION` 验证报告（评估类 · M 档）

> 切片：`S2-ENFORCEMENT-PREVALIDATION`（P106）。日期：2026-12-01。分级：`[SLICE]` · M 档。主控：DeepSeek V4.1 Flash（High 档）。状态：评估完成（⑧a 初稿；未提交）。

## 1. 结论摘要

- 六项前置逐项结论：① enforcement 真实接入 = `blocked`（H-1）；② 安全整改闭环、F1–F8 闭合 = `pass`；③ ADR-047 = `COMPENSATED` 维持 = `pass`；④ 门表零改动 = `pass`；⑤ 试点收尾与双轨③ 合并判定 = `blocked`（H-3）；⑥ evidence 形态 = `blocked + note`。
- OB-59 契约侧方案：推荐 **C（维持 fail-closed 至 S2）为落点、A（探针侧注入报告）为交接方案、B（消费侧口径调整）排除**；**只设计不实施**，`CONTRACTS{,_EN}.md`、`schemas/` 与契约 fixtures 零改动。
- 锚点校准：方案书存在四处实质漂移——试点选择标准 `1080 → 1082`、`CHECKLIST_v87` 的 S-G8 状态行 `145 → 142`、`tools/agent-stub/main.go` 四处写入点段偏移、OB-154 所在位置 `1186 → 1281`；本报告正文一律采用校准值，漂移事实如实登记。

## 2. 目标与范围

回答 P104 报告 §4 六项前置中「S1 侧可核对、S2 域留待重评」的部分，并产出 OB-59 CLI 契约缺口的契约侧方案（三方向对比 + 推荐 + 可证伪断言设计）。

范围限于 `docs/`：准则对、台账对、本报告对与证据包。不触 `internal/**`、`tools/gates/**`、`schemas/`、契约 fixtures、workflows 与 `s1-exit{,_EN}.md` 门表（S-G1…S-G8 零改动）；不做真实 CLI 装配（ADR-045 域）；不新增 ADR；不 commit / push。

## 3. 六项前置逐项复核

| # | 前置项 | 结论 | 域 | 解锁条件 |
|---|---|---|---|---|
| 1 | enforcement 真实接入 | `blocked` | S2 | H-1 |
| 2 | 安全整改闭环、F1–F8 闭合 | `pass` | S1 复核 | — |
| 3 | ADR-047 = `COMPENSATED` 维持 | `pass` | S1 复核 | — |
| 4 | 门表零改动 | `pass` | S1 执行 | — |
| 5 | 试点收尾与双轨③ 合并判定 | `blocked` | S2 | H-3 |
| 6 | evidence 形态 | `blocked + note` | S2（形态模板 S1 可执行） | 由 S2 前重评自产（受 H-1 与 H-3 双重阻断，见 §9） |

**第 1 项（`blocked` · H-1）**：ADR-044 已裁 `Sandbox` 接口由 S2 提前到 S1（`docs/ADR_REGISTER.md:55`），附条件 (a) 接口与调用点同片落地、(b) 死代码禁令处置先于或同片、(c) 实施报告明写「B 段不解锁 S-G1/S-G8」；P73 `T027B-ADMISSION` 闭环（`docs/t027/CHECKLIST_v87.md:85`）。ADR-045 裁「真实 CLI 端到端暂不可起跑；S-G8 保持 blocked 直到 S2 enforcement 接入」（`ADR_REGISTER.md:56`），S-G8 状态行在 `CHECKLIST_v87.md:142`。**H-1 解锁**：S2 enforcement 真实接入与真实候选装配完成后，方可重评 S-G1、解锁 S-G8。

**第 2 项（`pass`）**：终态主锚 = `CHECKLIST_v87.md:131` 的「安全整改 F1–F8 全部收口」与 `:150` 的「ADR-047 回退条款不再阻断」。P79 / P83 / P84 / P86 / P85 阶段行（`:94`–`:98`）只作溯源；其中「部分闭合」是阶段时点结论，不得读作终态。

**第 3 项（`pass`）**：`ADR_REGISTER.md:58` 状态列维持 `COMPENSATED`（裁决人 = 用户；日期 = 2026-11-20；理由 = 补偿义务已履行），补偿义务由 P79 履行并归档报告。本片不改该文件。

**第 4 项（`pass`）**：门表锚 = `docs/validation/s1-exit.md:48` 下九行（`:52`–`:60`）；P71 适用性说明在 `:62` 钉定行名、行数与状态判定全部不变。本片以 ⑨ 的 diff 路径集机械证明零触。

**第 5 项（`blocked` · H-3）**：试点选择标准在 `docs/DELIVERY_DIRECTIVE.md:1082`，顺延配套② 在 `:1100`，§12.2 双轨优先规则③ 在 `:1108`，DR-FIX 复评 3/5 不达标按双轨③ 合并（`:1133`）；OB-59 条目的 D-1 裁定注记在 `:1186`。**H-3 解锁**：须有独立业务行为变更片以 `[PILOT]` 起跑且指标全达标，复评并入同一次判定。本片为 docs-only，自身不得作试点。

**第 6 项（`blocked + note`）**：形态模板由 P104 / P105 证据包钉定（`MANIFEST.md` + `SHA256SUMS.txt` + 报告对 + 三作用域读数）；重评证据本体只能由 S2 前重评自产 ⇒ S2 域。note = 本片自身按同形态交付，作为「形态持续可用」的活证据。

## 4. OB-59 契约侧方案

### 4.1 事实基线

契约 A6 段（`docs/CONTRACTS.md:263`）已含恒定写入口径（无子进程写 0 字节空文件、有子进程写一行一 pid、写前中断或写失败则报告可缺失并 fail-closed）、三态语义与互推禁令（缺失 ≠ 空），以及「文件名是 pinned stub 约定、接入真实 CLI 候选时必须重新评估文件名，恒定写与空文件语义不变」。

写侧现状：`tools/agent-stub/main.go:144-146`（`execute()` 内恒定写调用点）、`:183-187`（`Start()` 失败写空报告并返回 5）、`:189-194`（pid 列表写失败杀子进程、返回 6、留缺失报告）、`:268-272`（`writeEmptyChildPIDReport()` 写失败 exit 11）。P46 `CONTRACTS-QUOTA-ALIGN` 已闭合该侧（`docs/validation/contracts-quota-align.md:52-55`），路径 D `internal/adapters/ai_probe_copilot.go` 零改动（`:57`）。

消费侧四读者三态一致（OB-110 已收口）：`internal/adapters/agent_runner_run.go:319`（`readAgentRunnerChildPIDs` 三值返回）、`:261`（`agentRunnerVerifyTreeGoneWith` 缺失立即返回不轮询）、`internal/adapters/agent_runner_evidence.go:36/:79/:163-164/:351/:359/:369-371`；harness 镜像 `tools/b4-e2e/ports.go:367/:511`、`postflight.go:222`、`runmap.go:90`。

残余缺口：生产路径（`agent_runner_run.go:44-56` 的 `AgentRunnerPinnedCLIRun.Run` 编排 + `internal/console/runtime_agent.go:1350` 的生产镜像）没有写报告入口，写入义务名义上仍在候选 CLI 自身 ⇒ 真实候选不写报告时，生产正向链判 `uncertain`。

### 4.2 三方向对比

| 方向 | 改动面 | 可证伪断言设计 | 风险 | 结论 |
|---|---|---|---|---|
| A 探针侧注入报告 | 写入点 = `agent_runner_run.go` 的 `Run` 编排内（等待 / 采集前）；消费侧四读者与 harness 零改动；契约文本零改动 | A-pos：生产路径不派生任何子进程时，证据目录内存在 0 字节 `stub-child.pid`（exists + size 0），树验证返回真——现码必红（缺失 ⇒ `present=false` ⇒ 树验证假），实施后转绿；A-neg1：写失败或写前中断 ⇒ 报告缺失 ⇒ 仍 fail-closed 判 `uncertain`；A-neg2：空报告不得读作「从未写」（三态回归） | 只覆盖 prfrail 直接派生的子进程，下级进程不在可注入面；写入方由候选 CLI 换手为 prfrail 可能触及 A6 写入方语义（须协议先行）；S1 内无真实流量 ⇒ 无调用者的写路径 | 设计采纳、实施后置 |
| B 消费侧口径调整 | 改 A6 三态语义与互推禁令，并同步四读者与 harness | 契约未改前无法定义可证伪断言；若直接放宽「缺失 ⇒ 无子进程」，A-neg1 立即失败 | High：撤销 OB-110 的四读者一致性、弱化 fail-closed、与 ADR-046 的阻断强度保持要求冲突 | 不推荐（仅评估结论入报告，留 S2） |
| C 维持 fail-closed 至 S2 | 零改动：契约、写侧、消费侧、harness 全部不动 | C-pos：现有三态测试与读者一致性回归持续全绿；C-neg：生产侧无写入口的事实持续成立并留痕 | 中低：S2 接入时若仍未实施 A，首次真实运行存在「恒定写由谁履行」的空白窗 | **采纳为落点** |

### 4.3 三态形态与写入义务（真实 CLI 路径）

| 方向 | missing（报告不存在） | empty（0 字节） | non-empty（pid 列表） | 写入义务归属 |
|---|---|---|---|---|
| A | 证据缺口 ⇒ fail-closed `uncertain`，不得与 empty 互推 | 确实无子进程 | 按行解析 pid（prfrail 注入其直接派生子进程） | prfrail 探针 / 适配器侧（写失败即缺失） |
| B | 被重新定义为「无子进程」或新增降级态 | 同左弱化 | 同左 | 契约改写后由新口径定义（本片不设计） |
| C | 证据缺口 ⇒ fail-closed `uncertain` | 确实无子进程（仅离线 stub 路径可证） | 按行解析（仅离线 stub 路径可证） | 维持 A6 现文：名义在候选 CLI，prfrail 生产侧无写入口 |

### 4.4 推荐与实施后置边界

推荐 = **C 落点 + A 交接、B 排除**。依据：① 本片 docs-only、只设计不实施；② 生产路径处于 ADR-045 阻断域、S1 无真实流量，S1 内实施 A 属无调用者的写路径（与死代码禁令同型冲突）；③ B 触契约语义、撤销 OB-110 一致性、弱化 fail-closed，与 ADR-046 冲突；④ A 的写入方换手须由实现片先做契约覆盖核查（§1.4 协议先行）。

**双重声明**：㈠ 本片**只设计不实施**，不产生任何实现代码；㈡ A 的实施**另立实现片并重新过 §1.6 分级**，本片不触碰 `CONTRACTS{,_EN}.md`、`schemas/` 与契约 fixtures（由 ⑨ 的 diff 路径集机械证明）。

## 5. 风险与机械核对清单

| 风险 | 等级 | 缓解 |
|---|---|---|
| R-1 口径错位（阶段行读作终态） | Medium | 终态以 `CHECKLIST_v87.md:131/:150` 为主锚；阶段行仅溯源；③ 逐项复验 |
| R-2 A 被读作已授权实施 | Medium | 第 4.4 节双重声明 + freedom-list F-3 / F-6 |
| R-3 门表被连带触碰 | Medium | ⑨ 专项：diff 路径集中 `s1-exit{,_EN}.md` 零出现 |
| R-4 新 CJK 字与数字加量词误报 | Medium | 落稿前预检；命中即改写规避，不扩白名单 |
| R-5 双语六形状 / numstat 不对称 | Medium | 每轮落稿后复跑镜像比对 |

机械核对清单：双语六形状全等；numstat 逐对相等；边界零触白名单；门表零改动专项；G4b `unknown=[]`；`SELFTEST` 820/820 不变；三作用域 `TOTAL_FAIL=0`；OB-155 登记位与四要素核对。

## 6. 审查与扫描记录

| 环 | 载体 / 模型 | 轮次 | 结论 | 处置 |
|---|---|---|---|---|
| ⑤ r1 | `deep-reasoner` / `DeepSeek V4 Pro (deepseek)` | 1/2 | `PRE-REVIEW: PASS` | 1 Low（⑨ 时态措辞）+ 3 Info；Low 与其中 1 条 Info 已改，另 2 条 Info 如实登记 |
| ⑥ r1 | `independent-reviewer` / `MAI Code 2 Flash (copilot)` | 1/3 | `INDEPENDENT SCAN: FINDINGS` | 2 Medium：`SHA256SUMS.txt` 哈希漂移、台账 P106 段时态滞后；均已同轮整改 |
| ⑥ r2 | 同上 | 2/3 | `INDEPENDENT SCAN: PASS` | 0 发现（复核轮） |
| ⑦ r1 | `independent-reviewer` / `GPT-5.3-Codex (copilot)` | 1/3 | `FINAL REVIEW: PASS` | 0 发现；无 Medium+ ⇒ 复审额度未动用 |

- ⑤ 与 ⑥ 的逐字原文归档于 `04-reviews/05-prereview-r1.md`、`06-scan-r1.md`、`06-scan-r2.md` 与 `07-final-r1.md`（§13.1.13）。
- ⑦ 载体说明：停点后首轮连续 3 次网络失败，主控按「不得静默降级」纪律停下请示；用户 2026-12-01 裁定先重试 2 次，**第 1 次重试即成功**，故未切换备选载体、无需 OB-37 登记，额度和档位仍为常规档。

```sixstage
## Section A
INDEPENDENT SCAN: PASS

已复核 P106 报告、证据包、准则双语变更行及台账 P106 双语段。逐项重算磁盘 SHA-256，并对集合与双语措辞做人工核对；未修改文件或执行 Git 写操作。

## Section B
| # | 等级 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| — | — | — | 无发现 | — |

## Section C
1. 五个载荷的现行 SHA 均与 `SHA256SUMS.txt` 相符；`MANIFEST.md`、哈希清单和实际载荷集合均为五项，三者无多项、漏项或错项。
2. P106 双语账本的状态均已写明「停点 1 已裁定」，现状缺口均不再声称裁定待决；CN / EN 语义一致。
3. 准则头部 v1.91、§0.3 v1.91 行、§12.4 OB-155 行及 OB-59 注记的 CN / EN 表述未发现新增漂移。§0.3 的「停点 1 待裁定」属于步骤 0 时点登记，不与现行账本状态冲突。
4. EN 报告未落盘符合本阶段预期，不计缺陷。

## Section D
本轮严格只读，未修改文档、未运行门禁写操作、未 commit / push。证据中的起跑消息及早期输入清单保留步骤 0 时态记录，不能据此推断为现行裁定状态。

## Section E
未重跑 CI 或执行提交后门禁，也未验证运行时和真实候选装配；本轮结论限于指定文档、证据包和磁盘字节核对。

INDEPENDENT SCAN: PASS
```

## 7. 机械读数与门禁

- `SELFTEST`：`PASS 820/820`（本片不改 `tools/gates/**`）。
- 三作用域（`--all --skip-base`）：`ci` = `TOTAL_FAIL=0`；`tree` = `TOTAL_FAIL=1`（唯一 FAIL 为 `G7-b`）、`index` = `TOTAL_FAIL=1`（唯一 FAIL 为 `G5(f)`）；两者均为「未暂存」的预期中态。
- 双语六形状：报告对由 ⑧a 产出后逐项核对（行数、标题行号序列、粗体数、管道数、空行数、反引号数）；准则对与台账对在 ③ 已核对对称（准则对 `+4/-2` 对 `+4/-2`、台账对 `+22/-0` 对 `+22/-0`）。
- numstat 对称：每对 CN / EN 文件增删行逐对相等（⑨ 复核）。
- 边界零触：改动路径集限定为四份准则 / 台账文件、本报告对与 P106 证据包；`s1-exit{,_EN}.md`、`CONTRACTS{,_EN}.md`、`schemas/`、契约 fixtures、`tools/gates/**`、`internal/**`、`ci.yml`、workflows、`DEV_PLAN{,_EN}.md`、`ADR_REGISTER{,_EN}.md`、白名单文件零出现。
- 暂存与门禁收敛：按用户执行补充 3，暂存留在授权提交；授权后精确暂存 17 项，`--scope=index` 与 `--scope=tree` 均 `TOTAL_FAIL=0`（`G7-b` / `G5(f)` 转绿）。
- 提交与 CI：主提交 `c2dda35`（17 条路径，+914/−4）；CI run `46688760759` 双腿 success，硬证据 = 两腿 `SELFTEST: PASS 820/820` + `GATE REPORT scope=ci changed=17` + `TOTAL_FAIL=0`。

## 8. 偏离与计量

- R = 0、D = 0；探针 0；批量辅助（GLM）0 次（起跑消息对本片不设下限，如实登记）；盲审未抽。
- 锚点漂移登记：方案书四处行号与磁盘不符（1080→1082、145→142、agent-stub 四处写入点段偏移（136-141→144-146、179-183→183-187、187-192→189-194、260-268→268-272）、1186→1281），属 ① 读盘时的行号取位偏差，非规则或结论缺陷；② 落稿一律采用校准值，③ 复核全表。
- ⑦ 载体异常：停点后首轮 3 次网络失败（网络失败不计审查轮次），经用户裁定「先重试 2 次」，第 1 次重试成功 ⇒ 未触发备选载体、未产生 OB-37 登记、无额度消耗。
- 派单表机械读取：本会话 debug 日志未取到 `transcript.arguments.agentName` ⇒ ⑩ 回执按 §13.2.2 显式标注「未机械校验」并作为已知事实登记。

## 9. 下一步

S2 前重评仍受 H-1 与 H-3 双重阻断：前者待 enforcement 真实接入与候选装配，后者待 `[PILOT]` 片达标收尾并执行双轨③ 合并判定。OB-59 以 C 为落点交接；A 方案交独立实现片，实施时机与 S2 enforcement 接入同窗，或由用户点名提前。

```artifacts
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/00-briefing.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/01-arch/01-arch-design.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/02-stop1-candidates.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/04-reviews/05-prereview-r1.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/04-reviews/06-scan-r1.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/04-reviews/06-scan-r2.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/04-reviews/07-final-r1.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/freedom-list.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/input-list.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/MANIFEST.md	repo
docs/validation/evidence/P106-S2-ENFORCEMENT-PREVALIDATION/SHA256SUMS.txt	repo
docs/validation/s2-enforcement-prevalidation.md	repo
docs/validation/s2-enforcement-prevalidation_EN.md	repo
```
