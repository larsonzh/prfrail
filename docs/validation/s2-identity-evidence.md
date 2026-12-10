# 报告：S2-IDENTITY-EVIDENCE（受管身份进冻结锚 · 契约先行 · 停于 ⑩ 不提交）

- 切片：`P120` · 分级 `[SLICE]` · 规模 M · 契约修订 + 条件实现 · 中高风险
- 日期：2026-12-10 · 主控 = `DeepSeek V4 Pro (deepseek)` Max 全程一档

## 1 结论摘要

- 目标达成：身份观测域 `:1` 纳入机器契约，ACL 供给纪律并入叙述，fixtures 新增 11 条，实现面取最小形态。
- 契约先行：`docs/CONTRACTS{,_EN}.md` 先改，代码与测试随后；`schemas/**` 零改动，不立第三域。
- 不解锁 S-G1/S-G8：ADR-044 附条件 (c) 延续，零 S-G 断言改写，探针 0。
- 审查链 ①⑤⑥⑦ 全绿：⑤ r1 PASS，⑥ 三读收 PASS，⑦ 主读四读收 PASS，盲审 1 High 经 ⑦ 判「不成立为缺陷」。
- 计数：R = 0、D = 0；本片停于 ⑩，未 commit、未 push。

## 2 停点 1 裁定转录（用户 2026-12-10）

| 候选 | 裁定内容 |
|---|---|
| a | 取选项 A（加法式新域）：域名 proofrail:agent-runner-policy-write-guard-identity:1\n；四槽域 :2 与跨版本不等式句逐字不动；Shape 段与 C6 段各加加法式引用句；ACL 证据并入叙述不立第三域；不得弱化 :228 平台等价口径；不选 B |
| b | 最小实现面：域常量 + 钉住测试；四槽三半面 / 锚 DTO / guard 零改动；若必须动四槽链则停下报终态 |
| c | 不立新 schema（store-local 不进 wire）；fixtures 新增正例 + 负例 + A-neg 反例；既有 17 fixtures 语义不动 |
| d | 确认非试点、无需顺延登记（ADR-051 双轨① 序列终结）；⑩ 报告如实引 ADR-051 |
| e | 模型与轮次照录确认：①⑤ 1+1；②③⑧ Flash；⑥ ≤3 必做；⑦ Sol Max 1+3 + Neon Extra High 交叉 1；盲审 1；GLM batch4；探针 0；不得中途升档 |
| 纪律重申 | 不改准则 v1.96、不改门表、不改 docs/SECURITY.md、不解锁 S-G1/S-G8；不 commit / push；⑩ 报「2 commit + 2 push」授权（仅 origin SSH，绝不 gitee）；停止条件与起跑消息一致 |

## 3 实现与变更

- 契约四处（CN 与 EN 逐句等价）：新域段（身份观测域 `:1` 与四槽摘要域 `:2` 并存）、ACL 供给叙述段、冻结锚 Shape 加法句、C6 激活语义加法句。
- Go 侧：`internal/adapters/agent_runner_policy_write_guard_domain.go` 新增域常量（既有 `:20` 常量不动）+ 3 个钉住测试函数（新域常量 / kind 与令牌一致绑定 / 非 current 平台拒绝）。
- 计数口径登记：裁定 b 的「1–2 个钉住测试」按测试函数计 = 3，系三事实最小钉住形态，⑦ r2 确认并已在此如实登记。
- 语义层：`tools/contracts/semantic.js` 新增顶层 `identityWriteGuard` 规则，错误串闭集五条；fixtures 新增 11 条（4 正例 7 负例），`fixtureCount` 146→157。
- 既有 146 条 fixtures 逐字节语义不动；新增条目尾部纯追加。
- 生产接线边界：`:1` 域本片仅声明，冻结锚装配与复验仍只走四槽域 `:2`（契约句已明写）。

## 4 审查链记录

| 环节 | 结论 | 轮次与整改 |
|---|---|---|
| ① 架构 | DESIGN: DONE | 1 轮；方案书于停点 1 前交付 |
| GLM batch1–4 | DONE | 4 批；batch4 = MANIFEST 草案 |
| ② 实现 | IMPLEMENT: DONE | 契约 + 代码 + 语义层 + fixtures |
| ③ 测试 | TEST: PASS WITH FINDINGS | 5 条 Info/Low；F4 由 ⑦ r1 整改闭环 |
| ⑤ 预审 r1 | PRE-REVIEW: PASS | 一次性通过；额度用 1/2 |
| ⑥ 独立扫描 r1 | INDEPENDENT SCAN: FINDINGS | 2 条 Low（缺 rights / unix 断言）→ 整改 |
| ⑥ 独立扫描 r2 | INDEPENDENT SCAN: FINDINGS | 1 条 Low（显式 null 绕过）→ 整改 |
| ⑥ 独立扫描 r3 | INDEPENDENT SCAN: PASS | 三读收口；五段逐字见下 |
| 盲审 | BLIND: FINDINGS | 1 High + 1 Medium + 1 Low；High 经 ⑦ 判不成立为缺陷 |
| ⑦ 主读 r1 | FINAL REVIEW: FINDINGS | 4 Medium + 2 Low |
| ⑦ 主读 r2 | RE-REVIEW: FINDINGS | 1 Medium + 1 Low；M1/M2/M4/L5/L6 CLOSED，M3 PARTIAL |
| ⑦ 主读 r3 | RE-REVIEW: FINDINGS | 1 Low（测试注释歧义） |
| ⑦ 主读 r4 | RE-REVIEW: PASS | 收窄读；发现项 NONE |
| ⑦ 交叉 Neon | CROSS-REVIEW: FINDINGS | 3 条 Low 已整改 |

- 整改映射：B-MEDIUM（闭集正例）CLOSED；B-LOW（计数算式）CLOSED；M1 CLOSED；M2 CLOSED；M3 CLOSED（r3 确认）；M4 CLOSED；L5 CLOSED；L6 CLOSED（计数口径见 §3）；Neon 三项 LOW CLOSED。

以下为 ⑥ r3 五段与结论行的逐字转录，围栏外文字不入转录：

```sixstage
## Section A

`INDEPENDENT SCAN: PASS`

## Section B

NONE

## Section C

- LOW-1 已闭环：缺键走 hasOwnProperty 分支并返回；null、数组及其他非对象走单一 domain-mismatch 后返回（semantic.js#L419）。
- null 负例已落地，预期严格为 ["identity-write-guard.domain-mismatch"]（semantic-rules.json#L6469）。
- npm test：4 个测试全部通过，0 失败；fixture 总数断言为 154。
- 全目录深对比：基线 146/工作态 154；既有 146 个缺键 fixture 对象逐项守恒。
- Go 包测试通过；P120 additive-domain 与 Windows mismatch 聚焦测试通过；gofmt 无输出；gates tree TOTAL_FAIL=0、G4b unknown=[]。
- 三件磁盘测试锚点已核对。

## Section D

- 已做变异推理：若以 observation === undefined || observation === null 替代 缺键判断，实际 null 负例在内存变异下返回空错误，无法满足期望。
- 当前实现下，null 负例直接返回 domain-mismatch；缺键路径不产生错误。
- 反例条件：null fixture 获得零错误或额外错误、任一既有 fixture 变化、缺键 fixture 出现语义错误、domain 常量漂移。

## Section E

无法在本 Windows 主机真实执行 build-tag 为 linux 的 Unix 测试；该文件仅完成 磁盘直读与文案断言复核。Windows 和共享 P120 测试已实际执行。

INDEPENDENT SCAN: PASS
```

## 5 变更概要与自由度

- F-1 契约扩法（域 / 向量 / 版本号 / VM 等价句关系）由 ① 推荐、停点 1 裁定，判 in-bounds。
- F-2 实现波及面由 ① 评估、停点 1 裁定，取最小实现面，判 in-bounds。
- F-3 schemas 与 fixtures 波及面由 ① 评估、停点 1 裁定，不立新 schema，判 in-bounds。
- F-4 本片非试点，ADR-051 双轨① 序列终结，判 in-bounds。
- F-5 模型与轮次起跑定死，全程一档 Max，不得中途升档，判 in-bounds。
- F-6 临时件目录 tmp/P120-S2-IDENTITY-EVIDENCE/ 只增不删至 ⑧c，判 in-bounds。
- F-7 不解锁 S-G1/S-G8，探针 0，判 in-bounds。
- F-8 不 commit / push，仅 origin，绝不 gitee，判 in-bounds。
- F-9 审查整改轮次内的最小面保持：整改限于契约措辞、语义层规则、fixtures 与测试注释，未扩实现面，判 in-bounds。

## 6 环境限制与如实声明

- Linux 半面测试本机不可执行：编译面 `GOOS=linux go vet` 通过，执行面由 CI ubuntu 腿覆盖。
- 本机无提升权限：身份相关既有测试按分类 skip，本片三条新测试均实际执行并通过。
- `:1` 域本片仅声明、不产出摘要；生产封存与复验仍仅走四槽域。
- `schemas/` 实测 38（磁盘计数，与 ① 方案书一致）。
- 盲审载体为常规档 Codex；⑦ 主读 Sol Max 与 Neon Extra High 双腿同环。
- IDE 告警登记：P115 件 `internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go:231` 的 `identityTestSealDirectory` 为全包零调用死代码（其余出现均为注释或 `...ForDedicatedSubject` / `...ForManagedSubject` 长名）；用户 2026-12-11 勘查确认为真阳性，本片不触碰该文件，删除列入子片 4 `S2-SG8-REVALIDATION` 必改清单（本片不处理；P117 已登记同一口径）。

## 7 机械读数与门禁

- SELFTEST：`SELFTEST: PASS 849/849`。
- 三作用域（终稿）：tree `changed=39` `TOTAL_FAIL=0`；index `changed=39` `TOTAL_FAIL=0`；ci `changed=4` `TOTAL_FAIL=0`。
- G3(a) 双语对称：契约对 +6/-2、DEV_PLAN 对 +1/-1、台账对 +19/-0、报告对 +204/-0。
- G4b `newCjk=584 unknown=[]`（tree / index 同值）；G7-b 76 条工件行全可解析；G7-f 两处 sixstage 围栏合规；G7-g ③ 派单行两报告均命中；G8-b 证据包自洽 1 包。
- 契约套件：npm 4/4 通过；`fixtureCount=157`（146 条既有 + 11 条新增）。
- Go：`go test ./...` 15 包 ok、FAIL 0；gofmt / build / vet 干净。
- 冻结锚守恒：verify-4 的 `frozen` 六锚全 true；`semanticPin.domainConst` 单行探针未命中系常量双行书写所致，磁盘真值正确（JS 与 Go 域字面量逐字节一致）。
- 编码：39 个暂存文件 G4a 全合规（.md BOM+LF、.go/.js/.json/.txt 无 BOM+LF 零 CR）；报告对 204/204 逐行镜像零失配。

## 8 边界零触声明

- 准则 v1.96、门表 s1-exit、`docs/SECURITY.md`、`schemas/`、README、`CHECKLIST_v100` 及更早、P112–P118 报告与证据包、sessbridge 仓库全部零改动；零 S-G 断言改写。

## 9 回写核对

- 台账 `docs/t027/REMAINING_SLICES{,_EN}.md` P120 段状态：进行中，⑧b 后回填收口。
- `docs/DEV_PLAN.md` P1.9：本片不改条文，仅核对指针。
- 本报告对：⑧b 后回填 CI 与门禁终值。

## 10 变更清单（artifacts）

```artifacts
docs/CONTRACTS.md	repo
docs/CONTRACTS_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
internal/adapters/agent_runner_policy_write_guard_domain.go	repo
internal/adapters/agent_runner_policy_write_guard_identity_domain_test.go	repo
internal/adapters/agent_runner_policy_write_guard_identity_domain_unix_test.go	repo
internal/adapters/agent_runner_policy_write_guard_identity_domain_windows_test.go	repo
testdata/contracts/invalid/semantic-rules.json	repo
testdata/contracts/valid/semantic-scenarios.json	repo
tools/contracts/contracts.test.js	repo
tools/contracts/semantic.js	repo
docs/validation/s2-identity-evidence.md	repo
docs/validation/s2-identity-evidence_EN.md	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/00-briefing.md	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/01-proposal/01-proposal.md	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/02-stop1-ruling.md	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/03-test/03-tester-report.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/05-pre-review-r1.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/06-scan-r1.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/06-scan-r2.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/06-scan-r3.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/06-blind-review.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/07-sol-r1.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/07-sol-r2.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/07-sol-r3.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/07-sol-r4.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/07-neon-cross.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/05-mechanical/gates-selftest.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/05-mechanical/gates-tree11.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/05-mechanical/go-test.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/05-mechanical/npm-test.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/05-mechanical/verify4-out3.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/freedom-list.md	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/input-list.md	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/MANIFEST.md	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/SHA256SUMS.txt	repo
tmp/P120-S2-IDENTITY-EVIDENCE/	local-only
```

- repo 行 = 本片 12 个变更文件 + 报告对两件 + 证据包 23 件；local-only 行 = 临时过程件目录。

## 11 派单记录

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① | deep-reasoner | DeepSeek V4 Pro (deepseek) | DESIGN: DONE | 主控登记 |
| GLM ×4 | glm | GLM（限定名未登记） | batch4 = MANIFEST 草案 | 主控登记 |
| ② | prfrail-implementer | DeepSeek V4.1 Flash (deepseek) | IMPLEMENT: DONE | 主控登记 |
| ③ | prfrail-tester | DeepSeek V4.1 Flash (deepseek) | TEST: PASS WITH FINDINGS | 主控登记 |
| ⑤ | deep-reasoner | DeepSeek V4 Pro (deepseek) | PRE-REVIEW: PASS | 主控登记 |
| ⑥（三读） | independent-reviewer | MAI Code 2 Flash (copilot) | INDEPENDENT SCAN: PASS | 主控登记 |
| 盲审 | independent-reviewer | GPT-5.3-Codex (copilot) | BLIND: FINDINGS | 主控登记 |
| ⑦ 主读（四读） | independent-reviewer | GPT-6.2 Sol (copilot) Max | RE-REVIEW: PASS | 主控登记 |
| ⑦ 交叉 | independent-reviewer | Gemini 4 Neon (copilot) Extra High | CROSS-REVIEW: FINDINGS | 主控登记 |
| ⑧ | prfrail-documenter | DeepSeek V4.1 Flash (deepseek) | DOCS: DONE | 主控登记 |

- 本会话 debug 日志实测：models.json 中 runSubagent / agentName / arguments 命中 0 次，transcript 物理不可得，派单表 agentName 由主控按派单记录登记、未机械校验（§13.2.2 豁免条件成立）。

## 12 提交与 CI

- 主提交 `7b9038c`（feat，39 件）已推 origin（04a0661..7b9038c，SSH，未推 gitee）。
- CI run `48627799775`：attempt 1 ubuntu 腿 `Test` 红（`TestAgentRunnerPinnedCLIChildEnvKeepsTheEvidenceDir` 的 TempDir 清理 flake，登记 DR-22）、windows 腿 success；`gh run rerun --failed` attempt 2 双腿 success。
- attempt 2 双腿硬证据：两腿 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=39`、`TOTAL_FAIL=0`；包级 ok：ubuntu Test 15 + Race 6、windows Test 15，FAIL 0（windows 腿读数取自 attempt 1：其 Test/Gates 首跑即绿、复跑未重跑该腿）。
- 回填提交（本 4 件 docs-only）自身 run 仅观察（§11.2），不再新增提交；回填变更集（4 件）门禁：tree/index `changed=4`、`TOTAL_FAIL=0`、G4b `newCjk=185 unknown=[]`、G3(a) 两对 +4/-2 对称。

SLICE: READY_FOR_REVIEW
