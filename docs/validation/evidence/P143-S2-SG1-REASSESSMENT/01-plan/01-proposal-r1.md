# P143 · S2-SG1-REASSESSMENT · ① 重估方案书（S-G1 逐因子重估）

> 本方案书为 ① 位只读产出（deep-reasoner · DeepSeek V4 Pro）；全文所有判定句均为**建议、待用户停点 1 裁定、不构成门表更新**；行号仅作定位提示、以磁盘原文为准；不运行任何构建/测试/探针（探针 0）。

## 1 结论摘要

| 项 | 建议结论（均为建议、待用户裁定、不构成门表更新） |
|---|---|
| 一句话结论 | **建议：S-G1 维持「不通过」**（建议、待用户裁定、不构成门表更新）；**不附加 PARTIAL 类中间状态词**（ADR-046 先例口径） |
| 判定路径 | S-G1 判据「CLI 可真实启动经准入的 AI 候选并计费」按 Q2=(a) 判据字面逐因子复评；三因子（真实启动 / 准入证据 / 计费记录）经 P142 新事实重读后**均不成立**（fail-closed 归因、不冒充通过） |
| 触发条件 | P122 §4 重评触发条件：前置已满足，但真实 dispatch 三事件缺一（launch-intent→identity 未达成）+ 无 completed + 无计费记录 ⇒ **触发条件未完全发生 ⇒ 不进入可重评面** |
| 门表处置 | `docs/validation/s1-exit{,_EN}.md` **零改动** + diff 为空机械证据（不宣称门表更新、不宣称解锁） |
| 边界 | 不宣称 S-G1/S-G8 解锁；**S-G8 不在本片**（P142 已收口：判定式 false、推翻条件④ 首命中、维持 blocked）；不自行判（§1.7.5） |

**风险标注**：① 三因子分解口径的唯一权威 = P125 §3（本片沿用、不新增维度）；若用户对口径另有裁定须同轮指明。② 本片只读消费 P142 事实，不复算 S-G8 判定式——任何把 S-G8 的 P1/P2/P3 结论直接当作 S-G1 结论的写法均属口径错误，已在下文显式隔离。

## 2 判据与口径

- **S-G1 判据句** =「CLI 可真实启动经准入的 AI 候选并计费」；主锚 = `docs/t027/CHECKLIST_v105.md` §四 层 1 行（行号 159）；v120 快照门行现状照录 = `docs/t027/CHECKLIST_v120.md`（行号 253，含「P125 建议维持『不通过』（建议态，不构成门表更新）；P126 协议先行修订（不宣称解锁）；P127 三缺口实现（不宣称解锁）」标注）。
- **状态 = 不通过（Q2=(a) 判据字面）**；依据 = P76 §4、ADR-046：
  - P76 `docs/validation/s1-exit-closeout-assessment.md` §4（行号 44）：口径 = (a) 判据字面——门级判定严格按 p57 §4.2 判据字面，AT 层成就不自动折算为门级通过；S-G1 = 不通过（真实候选腿不可达事实链）。
  - ADR-046（`docs/ADR_REGISTER.md` 行号 57）：**否决 (b) S-G1 折中 PARTIAL**（会把核心链阻断弱化为局部门语义，与 G-I 依据冲突）；硬边界 = `s1-exit.md` 行号 52 未修正前不得宣告、S-G8 保持 blocked。
- **门表行**：`docs/validation/s1-exit.md` 行号 52 =「核心任务链与 fail-close 场景 | BLOCKED」；门表不引入 S-G 编号体系（S-G1…S-G8 编号定义于 p57 §4.2），本片仅以该文件作为零改动范围与字样出处（只读）。
- **风险标注**：s1-exit.md 门表中另有历史 PARTIAL 状态行（安装包教程 / 演练 / 支持矩阵域，行号 56 起），与 S-G1 判定域**无映射关系**；本片不引用、不复制、不改写，防误读；ADR-046 的「不附加 PARTIAL 类中间状态词」只约束 S-G1 判定句本身。

## 3 S-G1 因子逐项现状表（三因子 · 照 P125 §3 口径）

> 明确隔离：下表三因子属 **S-G1 判据句分解**（P125 §3.2 口径）；P142 §3 的 P1/P2/P3 属 **S-G8 判定式**因子，仅作为事实读数引用，不直接代入。

| 因子 | P125 §3.2 原口径 | P142 新事实读数 | 当前因子判定 | 证据锚 |
|---|---|---|---|---|
| **真实启动** | 不成立——P2 真实 dispatch 面不可达（Step 6b 冻结先于 Step 8、observeDomain current wrapper、生产无选择面、permit 0、无 run 目录） | 真实 dispatch **前半达成**：permit 认领 ✓、R 发布（payloadLen 1125）、launch-intent 落盘（payloadLen 815）、dedicated spawn 成功（子进程运行）；**后半未达成**：launch-intent→identity 未达成（launch-identity 发布被拒、恒 unproven fail-closed）、无 `identity.*` / `terminal-closure.*`、state-events 终态 FAILED、终局串 = `AgentRunner launch identity unproven: AgentRunner replay store publication durability unproven: process identity publication: spawned process reclaimed (stopped)`、无 completed | **不成立**（启动链止于 launch-identity 拒绝与进程回收，未产生完整 run 闭环；前半达成不折算为成立，fail-closed 归因） | P142 §3.1 P2 行（行号 45 起）、§3.4 ③ 行（行号 75 起）；证据包 `docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/final-error.json`、`run-root/state-events.jsonl`、`run-root/launch-intent.slot`、`slot-payloadlen-reconciliation.md`；tmp 工作集 `tmp/P135-S2-REAL-DISPATCH-PILOT/03-real-dispatch-transcript-rerun-20261226.txt`（只读） |
| **准入证据（经准入的 AI 候选）** | 不成立——无真实 argv 与矩阵对照对象（七项口径 ⑥ 结构性不可执行）；`ai check` 可用性记录不替代 run 级准入证据；窄替代只登记不判通过 | ⑥ = **部分、不判通过**（③ 统一裁定：对比门在真实 argv 上运行并放行；记录源为 gen 离线声明、不构成真实矩阵对照，不改 P3 = 假）；C2 为生产装配路径对离线 `agent-stub.exe` 的真实派发，**非真实 host-auth 候选端到端**；真实 host-auth 候选未验 | **不成立**（无 run 级矩阵对照准入记录；可用性记录不替代 run 级契约） | P142 §3.4 ⑥ 行、§1 ③ 复核行、§5.1 披露；P124 §4 ⑥ 行（行号 40 起）；P142 证据包 `03-p135-elevated/inputs/` 与 `04-reviews/` 对应件 |
| **计费记录** | 不成立——无 `usage.json`、无 R/C 结算记录（七项口径 ⑤ 结构性不可执行）；`ai check` 计量不替代 run 级契约 | `usage.json` 严格解码 `{"calls":2,"tokens":123,"durationMs":5}` ✓（存在）；`cost-ledger.json` `settledAmountMicros=0` / `unknownReservedAmountMicros=1000`、无 R/C 摘要结算条目（⑤ = **部分、不判通过**）；终局未结算 | **不成立**（结算记录缺失、settled 为 0；usage 存在不构成计费记录，按判据字面不折算局部成就） | P142 §3.4 ⑤ 行、§1 结论摘要「终局未结算」；证据包 `run-root/runs/usage.json`、`run-root/cost-ledger.json` |

**三因子合取**：均不成立 ⇒ 判据句「CLI 可真实启动经准入的 AI 候选并计费」不满足 ⇒ **建议维持「不通过」**（建议、待用户裁定、不构成门表更新）。

**风险标注**：① 「真实启动」的成立口径以判据句字面 + P125 §3.2 原有归因为准；P142 前半达成事实为新增读数，但**不构成「成立」**，防止「部分成立」类状态词回流（ADR-046）。② P142 转录件有四处已披露瑕疵与 rerun6 残留（§5.1、slot-payloadlen-reconciliation.md），本片引用一律以磁盘槽位表与终局 JSON 为准。

## 4 P122 §4 重评触发条件逐条核查表

> 原文（P122 §4，行号 64/65）：触发条件 =「装配身份接线片落地，S-G8 再次复验出现真实 dispatch（permit 认领、R 发布、launch-intent→identity），并出现 completed 与计费记录时，S-G1 进入可重评面」；重评所需证据 =「P3 七项口径全部可执行且通过，含正向 run 端到端 completed 与六事实、计量解码、矩阵对照、三负例；`ai check` 的可用性记录不替代 run 级契约」。

| 条 | 内容 | 现状读数 | 判定 | 证据锚 |
|---|---|---|---|---|
| 前置 | 装配身份接线片落地（P123/P127 在库） | P123 全链身份透传（c0c9014）+ P127 三缺口实现（Gap 1 选择面门禁+管道 / Gap 2 Step 6b 身份感知观测接入 / Gap 3 耐久证据驱动解析）均已闭环入库 | **已满足** | P127 §3.1（行号 69）；P123 事实包（v120 快照 §三） |
| 事件 1 | permit 认领 | P142 真实 dispatch：permit claimed | **已满足** | P142 §3.1 P2 行；`03-p135-elevated/03-transcript-20261226.txt` |
| 事件 2 | R 发布 | R payloadLen 1125（槽位表实测） | **已满足** | P142 §3.1 P2 行；`03-p135-elevated/slot-payloadlen-reconciliation.md` |
| 事件 3 | launch-intent→identity | launch-identity 发布被拒、恒 unproven fail-closed；终局串 `spawned process reclaimed (stopped)` | **未满足** | P142 §3.1 P2 行、§3.4 ③ 行；`03-p135-elevated/final-error.json` |
| 结果 1 | completed | 无 completed、无 postflight；state-events 终态 FAILED | **未满足** | P142 §3.4 ③ 行；`03-p135-elevated/run-root/state-events.jsonl` |
| 结果 2 | 计费记录 | `settledAmountMicros=0`、无 R/C 结算条目；终局未结算 | **未满足** | P142 §3.4 ⑤ 行；`03-p135-elevated/run-root/cost-ledger.json` |
| 证据口径 | P3 七项全部可执行且通过（重评所需证据） | ① 通过（仅可用性面）、② R-1 不可执行、③ 未通过（fail-closed）、④ 未执行（部分观测）、⑤ 部分、⑥ 部分、⑦ 未执行 ⇒ **无一可判整体通过** | **未满足** | P142 §3.4 七项表（行号 75 起）；P124 §4 承继 |

**总判定**：前置已满足，但事件 3 / completed / 计费记录未满足、重评所需证据未满足 ⇒ **触发条件未完全发生 ⇒ 不进入可重评面 ⇒ 建议维持「不通过」**（建议、待用户裁定、不构成门表更新）。

**风险标注**：事件 1/2 的「已满足」只表示该事件曾发生、不改变任何因子判定；触发条件为合取口径（缺一即未完全发生），本片不做任何「部分触发」表述（同 ADR-046 口径）。

## 5 结论形态与边界

**建议措辞（逐字建议，供停点 1 采）**：

> **建议：S-G1 维持「不通过」**（建议、待用户裁定、不构成门表更新）。依据链 = Q2=(a) 判据字面（P76 §4、ADR-046）+ P142 新事实逐因子复评（三因子均不成立、fail-closed 归因）+ P122 §4 重评触发条件未完全发生（launch-intent→identity 未达成、无 completed、无计费记录）⇒ 不进入可重评面。本片不附加 PARTIAL 类中间状态词；不构成门表更新；不宣称 S-G1/S-G8 解锁。

边界逐条：

1. **建议态**：全部判定句为建议、待用户裁定、不构成门表更新（P125 §3 同款口径）。
2. **不附加 PARTIAL 类中间状态词**：ADR-046 已否决折中口径；即便出现「前半达成」类事实，也不写作中间状态（因子表已按成立/不成立二分如实落定）。
3. **门表零改动**：s1-exit{,_EN}.md 零改动 + diff 为空机械证据（§7）。
4. **不宣称 S-G1/S-G8 解锁**；S-G8 不在本片（P142 已收口、维持 blocked）；本片不复算 S-G8 判定式。
5. **不自行判**：§1.7.5 停点代裁禁令（P131 D-1 教训）；采纳权在用户停点 1。

**风险标注**：若停点 1 用户要求改写建议措辞或追加口径，须整句替换并重过 ⑤/⑦，不得在建议句上叠加中间状态词。

## 6 证据锚引用清单

| 类 | 路径 / 行号提示 |
|---|---|
| P142 报告 | `docs/validation/p142-s2-sg8-revalidation-3{,_EN}.md`：§1（行号 11）、§3.1（行号 45）、§3.2（行号 55）、§3.3（行号 64）、§3.4（行号 75）、§4.1（行号 91）、§4.5（行号 119）、§5.1（行号 135）、§7（行号 250） |
| P142 证据包 | `docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/`：`03-transcript-20261226.txt`、`final-error.json`、`slot-payloadlen-reconciliation.md`、`run-root/{cost-ledger.json,state-events.jsonl,launch-intent.slot}`、`run-root/runs/{usage.json,stub.pid,stub-child.pid}` |
| P135 事实包 | `tmp/P135-S2-REAL-DISPATCH-PILOT/`（`03-real-dispatch-transcript-rerun-20261226.txt`、`real-tree/`；不入库、只读引用、不重跑） |
| P125 §3 | `docs/validation/s2-gate-reassessment{,_EN}.md`：§3（行号 40）、§3.1（行号 44）、§3.2（行号 54）、§3.3（行号 62）、§3.4（行号 68）、§6 门表零改动证明（行号 148，本片机械证据体例参照） |
| P122 §4 | `docs/validation/s2-pre-reassessment{,_EN}.md` §4（行号 59；触发条件行号 64、所需证据行号 65） |
| P124 §3/§4 | `docs/validation/s2-sg8-revalidation-2{,_EN}.md`：§3（行号 32）、§4（行号 40）、§5（行号 54）、§6（行号 65）、§7（行号 74） |
| P127 | `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md` §3.1 三缺口实现（行号 69） |
| P140 / P141 | `docs/validation/p140-s2-lt-durability-class-granularity-contract{,_EN}.md` §3（行号 32）；`docs/validation/p141-s2-lt-durability-class-granularity-wiring{,_EN}.md` §3.2（行号 52）、§3.4（行号 95）——L/T intent proven（c6slot 构建、仅 windows × 前提 P）、identity/closure 恒 unproven |
| ADR-046 | `docs/ADR_REGISTER{,_EN}.md` 行号 57（P76 收口口径：Q2=(a)、否决 PARTIAL 折中） |
| 门表行 | `docs/validation/s1-exit.md` 行号 52（BLOCKED 行）；`s1-exit_EN.md` 同位镜像 |
| v105 主锚 | `docs/t027/CHECKLIST_v105.md` §四 层 1 行（行号 159）；v120 门行现状（行号 253） |
| P143 基线 | `docs/validation/evidence/P143-S2-SG1-REASSESSMENT/00-step0/baseline-summary.md`（HEAD `84a9594`、门表 SHA256、三作用域基线） |

## 7 门表零改动机械证据计划

- **基线 SHA256（步骤 0 已落盘）**：CN `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc` / EN `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a`（与 P142 零改动参照同值）。
- **⑨ 复读三件**：① `git diff`（工作区 vs HEAD）对该两文件为空；② SHA256 重算与基线恒等；③ ⑩ 前终态回读 porcelain 第一列变更集不含该两路径。
- **体例**：照 P125 §6「门表零改动证明」（五件机械证据）执行并落盘证据件。
- **边界**：不宣称门表更新、不宣称解锁；两文件为本片「显式零改动清单」成员（§9）。

**风险标注**：本机存在「编辑器脏缓冲二次落盘」历史教训（已入记忆）——⑨ 复读以**磁盘**读数（终端重算 SHA256）为准，若磁盘与视图不一致立即停报。

## 8 双语等价与守恒计划（建议）

- 报告对 `docs/validation/p143-s2-sg1-reassessment{,_EN}.md` 逐句镜像（G3(a.1) 形状全等；CN 为权威、EN 严格同位）。
- numstat 对称：报告对 CN/EN 同值新增；台账 P143 段 CN/EN 对称；DEV_PLAN P1.9 CN/EN 各 +1/-0；ADR_REGISTER CN/EN 各 +1/-0。
- **G6-4 规避**：全部机械读数不写「数字 + 行」形态（统一写「该记录」「行号 N」）；计数类写「509 条」形态。
- **G4b 规避**：成稿前按同一语料（HEAD 全部 `.md` ∪ `tools/gates/cjk-newwords.txt`）预检，unknown 即停报、**不扩白名单**；`cjk-newwords.txt` 登记仅按需且过登记门槛。
- 证据包 `MANIFEST.md` + `SHA256SUMS.txt` 同轮生成、条目集合相等。
- ⑨ 双语六形状 + numstat 对称 + G4b `unknown=[]` 全绿为门禁收口条件。

**风险标注**：报告对镜像只覆盖形状与逐句等价，语义漂移（节号错位、口径单侧改写）由 ③/⑤/⑦ 人工核验（历史 V1.12 教训）。

## 9 波及面与文档同步清单（建议 · 照起跑消息 §七）

**必改（逐项覆盖）**：

1. 报告对 `docs/validation/p143-s2-sg1-reassessment{,_EN}.md`（含 §12 回填槽）；
2. 证据包 `docs/validation/evidence/P143-S2-SG1-REASSESSMENT/`（MANIFEST + SHA256SUMS 同轮）；
3. 台账 `docs/t027/REMAINING_SLICES{,_EN}.md` P143 段（候选转正 + 状态行 + 完成记录；**不重复新增段**——P125 先例：仅更新状态行与完成记录）；
4. `docs/DEV_PLAN{,_EN}.md` P1.9 追加 P143 条目（§1.8.2）；
5. **ADR-069 必登记**（`docs/ADR_REGISTER{,_EN}.md` 各 +1/-0：本片立项 + 停点 1 裁定 + ② 升级条款如触发；比照 ADR-064/066/067/068 体例）；
6. `tools/gates/cjk-newwords.txt` 按需（unknown 即停报、不扩白名单）。

**显式零改动清单（逐件对证）**：准则（v1.99，零规则正文与版本改动）、门表 `docs/validation/s1-exit{,_EN}.md`、`docs/CONTRACTS{,_EN}.md`、`docs/INSTALLATION{,_EN}.md`、schemas 与 fixtures（157）、`tools/gates/**` 判据本体、生产代码 `internal/**`、v120 及更早快照（冻结）、P125–P142 报告对与证据包（冻结不追改）、README / OPERATIONS / ARCHITECTURE / BUSINESS_WORKFLOWS / SECURITY / DOCUMENTATION_PLAN / S1_SUPPORT_MATRIX / RELEASE_NOTES、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT/`（只读复用）、`.github`。

**执行后流水线（⑩ 口径）**：裁定后按 ②→③→④→⑤→⑥→盲审→⑦→⑧a→⑨→⑧b→⑧c→⑩ 无人值守；⑩ 报「N commit + N push」授权（主提交 + §11.2 回填如发生；回填范围含台账完成记录注记——P139/P140 教训），**仅 origin SSH、绝不 gitee**；⑧b 收尾提交与 ⑨ 证据登记打包进同一次授权（历史授权粒度教训）。

**风险标注**：ADR-069 遗漏即结构缺陷（G7 域外、由 ⑦ 人工复核兜底）；台账 P143 段若误增新段会造成行数对称漂移。

## 10 环境确认（建议）

- Windows 本机；**不开 Ubuntu VM、不开网络代理**；`GOOS=linux go vet`（+ build）对向覆盖编译面；CI ubuntu 腿（含 Race 腿）补真实测试。
- **探针 0**；**无新提升腿**（P135 证据只读引用、不重跑、不代执行）。
- ⑨ = 三作用域 `TOTAL_FAIL=0` + SELFTEST 849 起 + gofmt/build/vet/linux vet/`go test ./...` + `go test -tags c6slot` + npm contracts（157）+ 双语六形状 + numstat 对称 + G4b `unknown=[]`。

**风险标注**：本片无真实 Linux 运行证据（承继 P124 §5 ④ 平台等价口径、无跨主机等价声称）；CI 提交前无真实两腿证据（⑩ 授权后才可观测）。

## 11 轮次确认（建议）

| 位 | 安排 |
|---|---|
| ② | **默认不派**（零实现 docs-only，P125/P131 先例）；仅当停点 1 裁定含实现或升级条款触发时派；升级须 ADR-069 登记、下不为例、不得作先例 |
| ③ | Flash **必派 ≥1**（G7-g；S-G1 因子/门表/台账事实核对） |
| ⑤ | V4 Pro 1+1 |
| ⑥ | MAI Code 2 Flash **≤3 必做** |
| 盲审 | **必抽 1**（触「身份」触发词——launch-identity 未达成的判定语义；⑦ 前、不附清单、另计 +1、Codex 常规档；不推进窗口） |
| ⑦ | 案 B（见 §12）：Sol Max M 档 1+2 + Neon Extra High 交叉 1 同环 |
| ⑧ | prfrail-documenter + Flash **实派** |
| GLM | `GLM-5.3-Flash (glm)` **×3 实派**（batch1 因子/门表/台账事实核对、batch2 报告对双语镜像比对、batch3 台账/DEV_PLAN/ADR 一致性；未派如实登记） |
| 探针 | 0 |
| 总则 | **全档不得加轮**；① 本方案书为 1 次（1+1 余 1 供停点整改后复核） |

**风险标注**：全档不加轮 ⇒ 若审查链连续 FINDINGS 触及额度，正确动作 = 停下升级（§7.8），不得自行加轮；⑥ MAI 额度不足即停止按 §7.2 口径如实登记。

## 12 ⑦ 锁定复核（建议）

- **预设案 B**（起跑消息已锁定；用户可同轮另裁）：⑦ 主读 = `independent-reviewer` + `GPT-6.2 Sol (copilot)` **Max**，**M 档 1+2**（1 终审 + 2 复审；第 2 次复审收窄输入——修复 diff + 前轮发现 + 机械读数）；⑦ 交叉 = `independent-reviewer` + `Gemini 4 Neon (copilot)` **Extra High** 交叉 1（§5.2 组合条款、双腿同环排期）。
- **选档依据**（§5.2 深度档判据）：触 S-G1 门禁判据验证语义 + 真实候选类判定 ⇒ 深度档；适用域排除句 = Codex/Carbon 不得单独承担深水轮 ⇒ Sol Max 主读 + Neon 必配交叉复核。
- **额度合规口径**：§7.5 M 档行字面 =「1（终审）+ 2（复审）」⇒ 本片取 1+2 **字面合规、非降档、不按 OB-37 登记**。
- **如实标注（必须写入报告与 ADR-069）**：历次同类片 P125 / P131 / P141 按高风险行 1+3 / 1+4 执行；本片经用户 2026-12-27 裁定按 M 档行 1+2（预算背景 = 本月 Copilot Max 已用 99%）、**不得作先例**；用户可同轮另裁（另裁为高风险行 1+4 时成本相应上升）。

**风险标注**：§7.5 分档判定规则「同时命中多行时取复审次数最多的一行」在字面上会使中高风险片命中高风险行；本片取 M 档行是用户同轮预设（承继 ADR-068 口径修正的同一读法），**该读法本身不得作为先例**，且如实标注义务不可省略（盲审 Medium-1 历史教训：台账/ADR 口径必须单侧统一）。

## 13 停点 1 五项候选（推荐 + 风险标注；不得自行裁定）

| 候选 | 推荐 | 风险标注 |
|---|---|---|
| **a 重估方案书** | **推荐采纳**：S-G1 维持「不通过」建议（建议态、不构成门表更新、不附加 PARTIAL 类词、不自行判）；三因子表 + 触发条件核查表 + 结论形态照本方案书 §1–§5 | 三因子分解口径唯一权威 = P125 §3；若用户希望调整口径或拆分因子须同轮指明；「前半达成」事实不得被改写为任何中间状态词 |
| **b 双语等价与守恒计划** | **推荐采纳**（§8） | G3(a.1) 镜像 / numstat 对称 / G6-4 / G4b 为全程机械义务，任一 unknown 即停报；语义漂移由 ③/⑤/⑦ 人工兜底 |
| **c 波及面与文档同步清单** | **推荐采纳**（§9） | ADR-069 遗漏 = 结构缺陷；台账不重复新增段；CONTRACTS / 门表 / 准则零改动须 ⑨ 机械核对 |
| **d 环境确认** | **推荐确认**（§10） | 无提交前 CI 证据、Linux 仅编译面（承继口径）；探针 0 不得以任何理由突破 |
| **e 轮次确认** | **推荐确认**（§11/§12） | ⑦ M 档 1+2 取档的历史对照（1+3/1+4）须如实标注、不得作先例；全档不加轮 ⇒ 额度用尽即停下升级；② 升级条款仅当触发且须 ADR-069 |

**风险标注（整体）**：停点 1 为真实停点（§1.7.5），本方案书只供裁定、不代裁；裁定后无人值守执行至 ⑩ 报授权、不提交不推送。

## 14 停止条件核对与残余风险

**停止条件逐条核对（起跑消息七条；任一命中 ⇒ 停下报终态）**：

| # | 条件 | 本片核对 |
|---|---|---|
| ① | 方案/实施出现 Medium+ 风险或触及准则/门表改动需求 | 本方案书零改动需求（只读建议）；审查链报 Medium+ 即停报转处置 |
| ② | ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零 | 按 §5.3 原位重跑纪律执行 |
| ③ | R 达 2 | 停止 |
| ④ | 临时件 D 达 3 | 停止（临时件仅 `tmp/P143-S2-SG1-REASSESSMENT/`） |
| ⑤ | ⑦ 额度用尽 | 例外 = 本消息预授权 ② 升级条款（须 ADR-069）；其余情形停下升级 |
| ⑥ | 主控连续漂移 ≥2 次 | 停报用户升 V4 Pro |
| ⑦ | 因子现状与证据锚断裂（如 P142 读数与磁盘不符） | ③ 逐锚核对即本条的常设防御；断裂即停报 |

**残余风险（如实列）**：

1. 三因子分解与判据句字面之间的映射为建议性口径（P125 §3 承继），最终以停点 1 裁定为准。
2. P142 转录件四处瑕疵与 rerun6 残留已披露；引用以磁盘槽位表与终局 JSON 为准，不以转录件叙述为准。
3. ⑥ 统一裁定 = 部分（矩阵对照非真实对照）承继，不改 P3 = 假；本片不重开该口径。
4. 「计费记录」判定依赖 Q2=(a) 判据字面不折算口径（usage 存在但 settled 为 0 ⇒ 不成立）；若用户希望放宽须另裁，本片不改。
5. 门表历史 PARTIAL 状态行与 S-G1 判定域无映射；本片不引用不复制，仍有被误读的残余可能（已由 ③ 核对覆盖）。
6. 触发条件未来若达成，重评面入口与所需证据按 P122 §4 + P125 §3.4 口径执行；本片不预判、不预告解锁路径。
7. 行号锚漂移风险：全部行号仅定位提示，⑨/③ 以磁盘原文为准。
8. G4b / G6-4 风险：成稿须过 G4b `unknown=[]` 与 G6-4 规避（「数字 + 行」形态清零），本方案书正文即为草案参照。

—— ① 位方案书完。全部为建议、待用户停点 1 裁定；本片零文件改动、零构建/测试/探针执行。
