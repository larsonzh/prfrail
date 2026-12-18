正式 P128 证据目录直接读取返回 `ENOENT`，同层 P126、P127 的起跑件均可定位。这是 §13.1.10 的前置缺口，我会将它和 P1.9 的分工冲突列为停报项，保留完整候选方案，不把后补材料写成事前已具备。

**§0 结论摘要**
P128 `CANDIDATE-TOPICS-GOVERNANCE` 架构设计方案书，① 对照读，2026-12-18，`[SLICE]`，M-L，中低风险，docs-only。

推荐采用**条款加注、历史分层评估、回执机制先验证、Astra 单次独立评估**的组合方案。议题①是唯一建议本片正式改变的规则语义；议题③推荐不落工具。四议题均不产生模型准入结论。

发现两项需要用户明确处置的 Medium 级问题：① 前置起跑件尚未进入正式证据目录；② P1.9 回写要求与准则治理片登记分工存在冲突。建议停报，详见 §9、§12。以下方案供停点 1 裁定，不构成执行授权。

**§1 判据锚点**
- [CHECKLIST_v108.md](docs/t027/CHECKLIST_v108.md#L44) §二、§四、§六：[REMAINING_SLICES.md](docs/t027/REMAINING_SLICES.md#L3257) P127/P128 段。P127 三缺口实现已闭环，但生产构造保持 `current`，不宣称解锁；§7.5 修订义务另案保留。
- [P122 §7](docs/validation/s2-pre-reassessment.md#L119) 议题②给出脚本判定三分法；[P125 §5](docs/validation/s2-gate-reassessment.md#L138) 保留脚本判定与 Flash 对照两项，均未成为规则。
- [DELIVERY_DIRECTIVE.md](docs/DELIVERY_DIRECTIVE.md#L311) v1.96：§2.2/§2.4 限制角色与模型，§3.2 限制主控写权，§5.2 规定角色矩阵，§7.5/§7.7 规定计量与抽查，§11.3 规定归档，§12.1/§12.4 规定试点及登记，§13.1.8 规定主控切换纪律。
- [P126 §7.3](docs/validation/s2-identity-observation-durability-protocol.md#L170)、[P126 起跑原文](docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/00-briefing.md#L58)、[ADR_REGISTER.md](docs/ADR_REGISTER.md#L61) 的 ADR-050 至 ADR-054：取归档、计量和登记体例，不继承临时授权。
- [P128 起跑原文](tmp/P128-CANDIDATE-TOPICS-GOVERNANCE/00-briefing.md#L14) 及[本片台账](docs/t027/REMAINING_SLICES.md#L3276)：步骤 0 记录基线为 `32547bd`、准则 v1.96、SELFTEST 849/849、ADR 54、OB 163、DR 23、顺延位 33。以上是起跑记录，不冒充本读重测。

**§2 议题①：脚本手段判定**
现行 §3.2 已规定编排工件例外、机械集成三重校验以及附录 C 特例，但未规定脚本本身与脚本输出的分类关系。核心判据应是**交付物性质及语义来源**，不能以语言、代码长度、临时路径或是否内联判定。

建议在[中文 §3.2](docs/DELIVERY_DIRECTIVE.md#L417) 与[英文 §3.2](docs/DELIVERY_DIRECTIVE_EN.md#L417) 的「例外扩展」末项之后、§3.3 之前增加以下同位注记，不另设角色、流水线或机械门禁。原有五项逐字保留。

| 拟增中文正文 | Proposed English text |
|---|---|
| **脚本手段判定（例举闭集）**：按脚本是否作为交付物入库及其产出的语义来源判定。内联执行、文件名和存放位置不改变职责。本注不扩大主控写权，不改变本节已有例外与审查义务。 | **Script classification (closed list of cases)**: classify a script by whether it is delivered into version control and by the source of meaning in its output. Inline execution, file names and storage locations do not change responsibilities. This note grants the master no additional write authority and leaves the existing exceptions and review obligations of this section unchanged. |
| **工具类**：限于只读定位、列举、计数、差异及摘要核对；按既定规则归一编码与换行、逐字转录已有内容、原样应用子代理补丁。不得引入或改变语义。落盘范围及机械集成三重校验仍按本节执行。 | **Tools**: limited to read-only lookup, enumeration, counting, diff and digest checks; normalization of encoding and line endings under established rules, verbatim transcription of existing content, and application of subagent patches without alteration. No meaning may be introduced or changed. The permitted write scope and the three mechanical integration checks of this section still apply. |
| **语义创作类**：形成或改变实现逻辑、契约内容、测试断言、验证报告正文或译文的，按各自工件职责派单。审查结论只能由相应审查方出具，不得由主控或脚本代拟。 | **Semantic authoring**: creating or changing implementation logic, contract content, test assertions, validation-report body text or translations requires assignment to the role responsible for the artifact. Only the corresponding reviewer may issue a review conclusion; neither the master nor a script may draft it on the reviewer's behalf. |
| **入库脚本类**：新增、修改或由临时用途转为入库交付的脚本，即使只执行查询，也须派 ② 并经过适用的测试、门禁与审查链。脚本产生的其他工件仍按各自职责处理。 | **Scripts delivered into version control**: new or modified scripts and scripts promoted from temporary use to delivery require ② and the applicable testing, gates and review chain, even when they perform queries only. Other artifacts produced by the script remain subject to their respective responsibilities. |
| **边界与处置**：混合任务按产出拆分；无法拆分或不属上述闭集的，按 §1.7.2 停下升级。临时脚本和中间产物仅放 `tmp/<切片ID>/`，用完按 §1.5.1 与 §5.1 归档或清理。 | **Boundaries and handling**: split mixed tasks by output; if they cannot be separated or fall outside the closed list above, stop and escalate under §1.7.2. Temporary scripts and intermediate artifacts belong only in `tmp/<slice-ID>/` and must be archived or cleaned up after use under §1.5.1 and §5.1. |

**边界验收矩阵**（P0 必验，P1 补充）：

| 编号 | 输入场景 | 预期判定及可复验证据 |
|---|---|---|
| T01 P0 | 查找节号、统计调用、核对 SHA256 | 工具；只有原始输入、命令及机械读数，不产生新结论。 |
| T02 P0 | 对已交付补丁归一 LF、原样应用 | 工具；补丁来源可定位，落盘前后 diff 计数一致、编码与聚焦门禁通过。 |
| T03 P0 | 按固定模板逐字收集六字段，对缺失原因自行推断 | 前半为工具；后半拒绝，缺失如实登记，不补造。 |
| T04 P0 | 临时脚本生成实现、修改测试预期、起草报告或翻译 | 分别交 ②、③、⑧；仅打印到终端亦不改变判定。 |
| T05 P0 | 把一次性只读统计脚本纳为持续维护工具 | 入库脚本，必须 ② 与适用审查链；不能以只读功能豁免。 |
| T06 P1 | 同一脚本既抽取事实又自动选择整改结论 | 拆分；结论归审查方，不能拆分即停报。 |
| T07 P0 | 将活脚本放入证据包、以冻结归档名义继续使用 | 不得规避入库脚本纪律；既有原文仅作证据归档不等于新增运行工具。 |

**Medium 风险**：把机械变换理解为对任意产品工件的写权。缓解措施是保留 §3.2 全部原句，要求可追溯的既定输入、唯一可复现的变换及原有写权同时成立。§3.3 自检与 §3.4 编辑后诊断不豁免。临时件遵守⑧c前只增不删、清理前先留痕的时序。

**§3 议题②：Flash 1214 对照评估**
七片按主控模型、档位、任务性质分层。下表为报告可数读次，非逐次 R7.1 审计结果。`D`、`F`、`P`、`W` 分别简记原报告中的 DONE、FINDINGS、PASS、PASS WITH FIXES；不据此认可历史结论格式。

| 来源及章节 | 主控 | ① V4 Pro | ⑤ V4 Pro | ⑥ / 盲审 / ⑦主读 / 交叉 | ①⑤时耗 / 实付成本 |
|---|---|---|---|---|---|
| [P120](docs/validation/s2-identity-evidence.md#L34) §1/4/11 | Pro Max | 1 D | 1 P | 3 / 1 / 4 P / 1 F | 历史缺失 / 历史缺失 |
| [P121](docs/validation/s2-sg8-revalidation.md#L85) §7/8/11 | Pro Max | 1 F | 2 W→P | 1 / 1 / 2 P / 0 | 历史缺失 / 历史缺失 |
| [P122](docs/validation/s2-pre-reassessment.md#L145) §2/9/10/15 | Flash High | 1 D | 2 W→P | 3 / 0 / 2 P / 0 | 历史缺失 / 历史缺失 |
| [P124](docs/validation/s2-sg8-revalidation-2.md#L82) §8/11/18/19 | Flash Max | 1 F | 2 W→P | 2 / 1 / 5 F / 1 F | 297.8 s；249.1 + 443.4 s / 历史缺失 |
| [P125](docs/validation/s2-gate-reassessment.md#L173) §5/7/8/11/14 | Flash Max | 1 F | 2 W→P | 1 / 1 / 4 F / 1 F | 历史缺失 / 历史缺失 |
| [P126](docs/validation/s2-identity-observation-durability-protocol.md#L140) §5/6/7/11/15/16 | Flash Max | 1 F，另有对照1 | 2 P→P | 3 / 1 / 4 F / 1 F | 历史缺失 / 历史缺失 |
| [P127](docs/validation/s2-assembly-identity-wiring-2.md#L192) §6/7/15/16 | Flash Max | 1 F | 2 P→P | 3 / 1 / 5 F / 1 P | 历史缺失 / 历史缺失 |

**可复算差异**：Pro 主控两片、Flash High 一片、Flash Max 四片；① V4 Pro 主读七次，⑤ 实读十三次，其中六片使用第二读。⑥ 十六次、盲审六次、⑦ 主读二十六次、交叉五次。P124 与 P127 的⑦第五读均为额度外例外，不能纳入常规配额推算。

**证据校正**：P122 §2 的⑥声明与 §9/§10 实得不同，以实得三读登记。P124 §18/§19 的十七次派单包括第三批 GLM 顾问复核。P126 §5/§7.1 的 r4 PASS 与[原始复审件](docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-re-review-sol-r4.md#L1)、OB-163 冲突，保留冲突并按原文登记 FINDINGS。P127 §7.6 明示⑥为重述摘要，不能赋予逐字原文证据等级。

**指标及边界**：质量按首读发现、后续新增同根因 Medium+、整改闭合、越界建议、格式偏离、证据缺失分别记录；不同轮次不重复累计同根因。P124 的①⑤合计 990.3 s，主控自身时耗历史缺失。P121、P124 各一次付费外部探针与模型审查费用分账。Flash、V4 Pro 用 USD，Copilot 用 credits，不折算、不合计、不以字符数推算 token 或实付。报告建议 §3 收数、§4 差异评估、§8 计量。

**Medium 风险**：七片没有同输入的 Flash ①⑤ 替换实验，也没有足以确认具体 1214 构建的逐次版本证据。只能描述主控分层与审查链表现，不能推断模型替换效果、因果关系或白名单资格。

**§4 议题③：OB-161 回执机制**
[P125 §11](docs/validation/s2-gate-reassessment.md#L274) 的 R4-02 表明最终消息及汇总表无法恢复逐次六字段。P126 §5 的 N-4 曾发现回执清单缺件；P127 §15 登记 32 件回执，但 §7.6 仍有正文缺口。三者分别说明可得性、完整性、原文保真的风险。

| 候选 | 优点 | 风险与建议 |
|---|---|---|
| A 派单即时落盘 | 上下文尚可得，能够保留派单原因及重发关联；已有 P126/P127 实践 | **推荐本片只评估并继续执行**。Medium：调用完成至落盘之间中断、手工字段失真；以会话事件逐件核对。 |
| B 扩展 transcript 解析 | 可机械复核实际载体、限定名、时间、调用次数与偏移 | Medium：源事件没有的原因和关联字段无法靠解析恢复；仅作交叉核验，不修改扩展或会话基础设施。 |
| C 本片落独立工具 | 可统一格式、检查缺件、重复及关联 | Medium：超出默认 docs-only，新增实现与维护成本；仅经停点 1 明确授权，由②在 `tools/` 非门禁目录实现，③覆盖测试，完整审查。 |

**六字段候选契约**：`role` 区分①主/对照、盲审、⑦主/交叉等实际位别；`model` 为实际显式限定名；`stage` 为环节与轮次标识；`startedAt` 为真实开始时间，带时区；`reason` 为当次任务包的具体触发原因，明确首派、截断或异常重发、整改复审；`retryOf` 首派为 `null`，相关调用指向同片已有回执。禁止悬空、自指、循环及跨片关联。

重发沿用同一逻辑阶段并逐次计费；整改复审另列新轮次；不能仅凭 `retryOf` 是否为空分类。[P127 ⑤ r2](docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/05-pre-review-r2.json#L1) 即有整改复审非空关联实例。关联标识由文件索引保存，不擅增第七字段。

**真值源与时序**：回执件是同一会话调用事件的持久化记录，不是第二套计数账。派单时绑定实际开始信息，返回或异常后立即逐件落盘，先于下一次派单；以会话调用标识核对一一对应，重复捕获同一事件不重复计数。逐次件、最终消息原文及五列派单表分别履行各自义务。⑩ 仍须附机械读取 `agentName` 的 stdout；仅 transcript 物理不可得时按 §13.2.2 如实标注，不能据此豁免 R7.1。

本片即时回执作为新增观察数据点，⑧a 归档此前记录，⑧b 及后续调用增量补齐后再冻结。缺件、截断、中断、时间不可得、关联歧义均不得补造；OB-161 推荐维持待议，待逐次覆盖与可复核性获得证据后另裁是否固化。

**§5 议题④：Astra 实测**
限定一次 `deep-reasoner` + `GPT-6.3 Astra (copilot)` 独立只读，使用同一任务边界、必读证据与验收条件。质量记录事实正确性、约束覆盖、独有风险、错误建议及可执行性；时耗取对应会话开始至结束事件；成本取 operator 实际计量，未取得标未单独计量，不能套用其他模型单价。

P126 §7.3 的可借鉴事实是 V4 Pro 输出 16,550 字符、K3.1 Pro 输出 15,354 字符，时耗与成本未单独计量；`200/1000/20/200 per 1M` 仅属当时 K3.1 Pro 定价，不能移用于 Astra。

两案全文分别归档，保留未采用案、差异表及用户裁定；§11.3 要求的最终消息原文进入 `04-reviews/`，方案与停点材料另按 `01-design/`、`02-stop1/` 组织。格式偏离、事实错误、结构缺陷均登记、不重派；对照案不可用时推荐主案，两案均不可用即停报。仅主案不可用时也不得自动改用对照案。⑤只接收裁定采用案及规定输入，不传递①对话历史。

**§6 双案对照**
由主控在两案完成后填写，当前不预判任一案得分。

| 维度 | 比较对象 | V4 Pro | Astra |
|---|---|---|---|
| Q1 | 三分闭集、混合任务、机械集成守恒 | 未评 | 未评 |
| Q2 | 七片事实、计量矛盾、结论边界 | 未评 | 未评 |
| Q3 | 回执真值源、关联及失败路径 | 未评 | 未评 |
| Q4 | 双语等价、文档分工及验收可执行性 | 未评 | 未评 |
| Q5 | 临时授权、审查隔离、停止条件 | 未评 | 未评 |
| 实测 | 字符数、经过时间、输入输出 token、各自计价单位及实付 | 未计量 | 未计量 |

每个质量维度取 0（错误或缺项）、1（可局部补正）、2（证据准确且可直接采用），不可验证项单列，不填零。差异逐项记录原文锚点、事实依据、风险等级、采用建议、用户裁定。Medium+ 不得以总分抵消；单次样本不作统计推广。实测及差异分别进入报告 §7、§8。

**§7 停点 1 五项候选**
**a．四议题处置（Medium）**：推荐①采用 §2 加注并经用户明确授权升 v1.97，头部日期、§0.3 及在飞影响列同步，附录 C.0bi 只留痕；②按 §3 历史分层；③选 A，B 作为对账候选，不实施 C；④按 §5/§6 实测后裁定采用案及是否另议入场。若只选评估，不写入脚本规则，版本处理单独裁定。

**b．双语与守恒（Medium）**：中文权威、英文逐句同位。六形状核对全文计数、标题位置、加粗标记、竖线、空白、反引号；准则对执行 G3(a.2) 强制检查，新报告对同标准自检，其余既有对检查 `numstat` 增删对称与 G3(b) 关键字段。Markdown、PowerShell 使用 BOM+LF，JSON/TXT 无 BOM+LF。G4b 预检改写至 `unknown=[]`，不得改写冻结原文或扩大白名单；G6-4 避开数字紧邻量词的字面断言。每处修订固化改前文本、改后文本、统一 diff 及规范编码下前后 SHA256，入证据清单。

**c．波及面（Medium）**：按[台账文档同步清单](docs/t027/REMAINING_SLICES.md#L3287) 逐项确认。新增 `docs/validation/` 下基名 `p128-candidate-topics-governance` 的报告对，含 §12 回填槽；新增 P128 证据包，MANIFEST、SHA256SUMS、`artifacts` 同轮同步；更新准则对、切片台账对 P128 状态与完成记录。ADR 建议仅在用户要求独立决策记录时按 ADR-052 体例追加，OB-164 不重复计数。[DEV_PLAN P1.9](docs/DEV_PLAN.md#L220) 推荐仅在明确裁定属于产品评估关联时追加指针，否则按 §1.8.2/§11.2 不回写治理事项。

明确不动：[CONTRACTS](docs/CONTRACTS.md#L1) 对、[门表](docs/validation/s1-exit.md#L1) 对、v108 及更早快照对、P124–P127 报告对与证据包、`schemas/`、fixtures（157）、[README.md](README.md)、[docs/SECURITY.md](docs/SECURITY.md)、`tools/gates/**` 判据及白名单、生产代码、sessbridge 仓库。涉及信任边界即停报。

**d．环境（Low）**：Windows 本机，零 VM、零网络代理、零提升腿、探针 0。提升 dedicated 双腿标 UNCOVERED，引用 P124 §5/§17 的本片不重测口径，区分 v108 已记录的后续回传收尾事实。DR-23 同断言串仅登记，不主动整改。⑨ 计划验三作用域 `TOTAL_FAIL=0`、SELFTEST 849 起、Go build/vet/test、npm contracts 157、双语及证据包自洽。

**e．试点与模型（Medium）**：ADR-051 双轨①成立，本片非试点、无顺延，登记位 33 不变。主控 Flash Max 全程一档；①两案各一次；②仅裁定含实现时由 `prfrail-implementer` + Flash 承担；③ `prfrail-tester` + Flash 实派至少一次；⑤ `deep-reasoner` + V4 Pro 1+1；⑥ `independent-reviewer` + MAI Code 2 Flash 必做且不超过三次；⑧ `prfrail-documenter` + Flash 实派；GLM-5.3-Flash 由 `deep-reasoner` 串行三批，限条款与台账核对、双语核对、台账与快照一致性。K3.1 Pro 不派。

⑦按起跑授权在停点 1 锁定：含准则语义改动取 `GPT-6.2 Sol (copilot)` Max 1+3 与 `Gemini 4 Neon (copilot)` Extra High 交叉一次，同环分列；纯评估记录取 `GPT-5.3-Codex (copilot)` 常规档 1+1。第二、第三次复审按 §7.5 收窄。若单独选择工具实现而不修条款，不能误归纯评估，须先明确选档，不自行升档。

**OB-164 候选登记**：触发为新模型①位质量与成本实测；裁决人用户；日期 2026-12-18；理由为取得真实对照数据点；依据本轮起跑授权。性质标明超出 §2.2 白名单闭集字面、系用户直接裁定，仅 P128 ①对照一次，不得作为先例、不入白名单、不扩展⑤⑥⑦。按 §1.7.4 独立登记，OB 163→164；另在 §12.4 同类额度例外块登记「P128 / ① / 双案对照 / 同类第2例（P126为首例）/ 本块挂账」，不占新 OB 号。名单与额度例外分别核算，第三次不得继续临时授权。

**盲审核对**：[P119 §8](docs/validation/directive-review-dispatch.md#L105) 与 §12.4 记录确认最近已收尾30片的回看口径及 P119 为新窗首片。P119、P122 未抽；P120、P121、[P123 §6](docs/validation/s2-assembly-identity-wiring.md#L90)、P124、P125、P126、P127 各一次，实得 7/9，最近四片均已盲审。确认本片无三项必抽语义，沿用启动前不抽判定；比例数据只作理由，不改写 §7.7「除必抽外、最近四片取触及面最广者」原句。报告 §7、回执及 §12.4 抽查块同步登记 P128 未抽，发现数与推翻⑥均为不适用，不补造历史记录。

**§8 推荐摘要**
推荐以 §3.2 加法式 MINOR 修订为主交付，以七片历史数据、OB-161 即时记录验证及一次 Astra 对照为评估交付。治理条款由用户批准，主控只机械集成获准内容，文档正文由⑧承担。选择纯评估也是可行备选，但不得报告议题①已固化或 OB-161 已处置。

**§9 停止条件**
| 条件 | 本读核查及动作 |
|---|---|
| 方案书 Medium+ 或准则/契约冲突 | **已触发**：§12 所列前置证据及登记分工问题，停报用户。 |
| ⑤⑥⑦ Medium+ 原位复核未清零 | 尚未进入；额度内按 §5.3 复核，未清零停报，不由主控判 PASS。 |
| R 达 2 | 起跑基线 0；达到即按本片更严约束停报。 |
| 临时件 D 达 3 | 起跑基线 0；达到即停报，保全证据，不提前清目录。 |
| ⑦额度用尽 | 不加轮；按 §7.8.5 登记对象、轮次、依据、原结论、R7.1 计数及未闭合项。 |
| 主控连续漂移至少两次 | 停报用户，建议升级至 V4 Pro；不得静默切换或自行变档。 |

**§10 共享契约**
不新增跨包运行时契约。跨文件共享项限定为：§3.2 的判定顺序与写权、§7.5 的六字段及计数规则、§11.3 的正文归档与五列派单表、§12.4 的授权及例外登记。分别以双语同位检查、逐次事件对账、正文与载荷摘要核验、OB/ADR 实例去重核验。⑥后、⑦前落实正式自由度清单，⑤⑥⑦输入逐件核存在性。

**§11 失败路径**
- 脚本分类不唯一或触及授权外工件：主控停止，保留输入与预期产出，交用户判定；禁止先执行后解释。
- 回执重复、关联冲突、调用中断或正文缺失：主控保全原始事件，③复核差异，标记不可机械取证，不补造、不覆盖旧件。
- 双语失配、原文出现未登记字、hunk 或哈希不能复算：责任角色修正可改面；冻结原文不可改时停报。G8 自洽不能替代内容真实性审查。
- 证据包遗漏、⑧b 新增载荷未同步：⑧重新核对清单、摘要与围栏，⑧c 主控复核后才清理。⑩停于报授权，不提交、不推送。

**§12 待澄清项**
1. **Medium：步骤 0 前置件。** [准则 §13.1.10](docs/DELIVERY_DIRECTIVE.md#L1387) 明定起跑原文须在①前进入正式证据包并纳入双清单。实读仅确认[临时起跑原文](tmp/P128-CANDIDATE-TOPICS-GOVERNANCE/00-briefing.md#L106)，正式 P128 证据目录返回 `ENOENT`。请用户裁定该时序偏离的处置；建议如实登记并明确补正路径，不倒签、不自行重派。
2. **Medium：回写分工。** [准则 §1.8.2](docs/DELIVERY_DIRECTIVE.md#L302) 与 [§11.2](docs/DELIVERY_DIRECTIVE.md#L1073) 排除准则治理片回写 DEV_PLAN，而起跑原文要求追加 P1.9。请裁定混合片是否只登记产品评估关联指针，或免回写 P1.9。
3. **正式证据目录在本次读取时返回 `ENOENT`，临时原文可读。我会把这个时序缺口单列为待裁定事项，明确后补归档不能证明①前已完成，并在方案里保留原定两读上限。

七份报告能支持分组描述，不能证明 Flash 和 V4 Pro 在同一岗位上的优劣。方案会列出可复算的轮次、唯一有逐读时耗的样本、回执校验反例，以及需要用户明确的两项处置。

# P128 CANDIDATE-TOPICS-GOVERNANCE 架构设计方案书

**§0 结论摘要**
- 设计可行。建议采用「一项准则增补、三项证据评估」：议题①固化脚本手段判定；议题②建立历史对照样本；议题③仅评估回执机制，保留工具化选项；议题④完整归档 Astra 对照实测。四项均不产生模型准入结论。
- 推荐规模 M-L，docs-only，整体中低风险。主要工作量在双语规则定稿、历史证据对账和逐次调用核验，不涉及生产实现或运行时协议。
- **存在两项需用户明确的事项**：步骤 0 起跑原文正式归档时序缺口，以及混合治理片的 P1.9 回写边界。详见 §7c、§9。本方案不代裁、不授权继续执行。

**§1 判据与约束**
- [CHECKLIST_v108.md §二](docs/t027/CHECKLIST_v108.md#L44)、[§四](docs/t027/CHECKLIST_v108.md#L150)、[§六](docs/t027/CHECKLIST_v108.md#L227)：P127 已闭环，⑦主读未取得 PASS；P124 提升腿后续已收尾。候选议题治理、S2 后重评、§7.5 正式修订是不同方向，本片只处理第一个方向。
- [REMAINING_SLICES.md P127](docs/t027/REMAINING_SLICES.md#L3257)、[P128](docs/t027/REMAINING_SLICES.md#L3276)：本片 `[SLICE]`，步骤 0 基线 R=0、D=0；停点 1 五项裁定后方可继续。起跑原文所记 HEAD 为 `32547bd`，不沿用 v108 生成时点的旧 HEAD。
- [P122 §7](docs/validation/s2-pre-reassessment.md#L119) 是脚本判定的直接出处；[P125 §5](docs/validation/s2-gate-reassessment.md#L138) 将脚本判定及 Flash 1214 列为待裁定余项，均非已经生效的规则。
- [准则 §2.2](docs/DELIVERY_DIRECTIVE.md#L321)、[§2.4](docs/DELIVERY_DIRECTIVE.md#L369)、[§3.2](docs/DELIVERY_DIRECTIVE.md#L417)、[§5.2](docs/DELIVERY_DIRECTIVE.md#L583)：模型闭集及角色写权已有定义，缺口是临时脚本自身、脚本产出、脚本入库三者尚无统一判定顺序。
- [§7.5](docs/DELIVERY_DIRECTIVE.md#L850)、[§7.7](docs/DELIVERY_DIRECTIVE.md#L897)、[§11.3](docs/DELIVERY_DIRECTIVE.md#L1075)、[§12.1](docs/DELIVERY_DIRECTIVE.md#L1099)、[§12.4](docs/DELIVERY_DIRECTIVE.md#L1309)、[§13.1.8](docs/DELIVERY_DIRECTIVE.md#L1385)：分别约束额度、抽查、审计证据、试点、例外登记及主控模型。OB-161 仍待议；OB-162 已登记；OB-163 为停止决策。
- [P126 §7.3](docs/validation/s2-identity-observation-durability-protocol.md#L170)、[P126 起跑原文](docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/00-briefing.md#L60)、[ADR-050 至 ADR-054](docs/ADR_REGISTER.md#L61)：采用其归档形态、计量分列和决策记录体例，不继承临时授权。

**§2 议题①：脚本手段判定**

建议在准则 CN/EN **§3.2 最后一项“例外扩展”之后、§3.3 之前**各新增同位附注。不改既有硬边界、机械集成三重校验、附录 C 例外、角色矩阵及门禁判据。属于规则增补，建议经同轮明确批准升至 v1.97，联动头部日期、§0.3 受影响切片列及附录 C.0bi。

以下为拟增正文，左右逐句对应，表格仅用于方案展示，落地建议用同位段落与列表。

| CN 拟句 | EN proposed text |
|---|---|
| **脚本手段判定（例举闭集）**：主控使用脚本时，按交付对象与产出是否新增语义判定，不按脚本语言、是否内联、文件位置或执行次数判定。下列三类按序核对。 | **Classification of script use (closed set of examples)**: When the master uses a script, classify the use by the deliverable and whether its output introduces new semantics, not by the scripting language, inline execution, file location, or execution count. Check the following three classes in order. |
| **入库脚本类**：新增、修改或由临时件转为交付物的可执行脚本，包括检查器、生成器与转换器，须交 ② 实现并走审查链；测试职责仍归 ③。执行既有工具不等于新增入库脚本。 | **Scripts for inclusion in the repository**: New or modified executable scripts, or temporary scripts promoted to deliverables, including checkers, generators and converters, must go through implementation by ② and the review chain; testing remains the responsibility of ③. Running an existing tool does not constitute adding a script to the repository. |
| **语义创作类**：脚本产出新增或改写代码、测试、契约、规则、报告正文或审查结论时，须按产出职责交对应角色；只向标准输出打印或只写临时件不改变此判定。 | **Semantic authorship**: When script output creates or rewrites code, tests, contracts, rules, validation-report body text or review conclusions, assign the work to the role responsible for that output; printing only to standard output or writing only temporary files does not change this classification. |
| **工具类**：主控可执行只读查询（检索、枚举、计数、摘要计算、差异比对）与不新增语义的机械变换（编码及换行归一、按已给定字段逐字提取、原样装配或应用已交付补丁）。机械集成仍须满足本节三重校验。 | **Tool use**: The master may perform read-only queries (search, enumeration, counting, digest computation and diff comparison) and mechanical transformations that introduce no new semantics (encoding and line-ending normalization, verbatim extraction of specified fields, verbatim assembly or application of delivered patches). Mechanical integration remains subject to the three checks in this section. |
| 临时脚本与中间产物仅置 `tmp/<切片ID>/`，按 §1.5.1 与 §5.1 用完清除；正式证据先按规定归档。混合任务分别判定各项产出；无法拆分或不在例举闭集内时，按 §1.7.2 停下升级。 | Place temporary scripts and intermediate outputs only in `tmp/<sliceID>/` and remove them after use under §1.5.1 and §5.1; archive formal evidence first as required. Classify each output of a mixed task separately; if the task cannot be separated or falls outside the closed set of examples, stop and escalate under §1.7.2. |
| 本注不扩大主控写权，不改变本节既有例外、角色职责、审查与门禁义务。 | This note does not expand the master's write authority or change the existing exceptions in this section, role responsibilities, review obligations or gate obligations. |

**验收断言与边界例**

| 编号 / 优先级 | 输入与预期结果 |
|---|---|
| T01 / P0 正例 | 读取已给定文件、统计字段、计算 SHA256、打印差异，判工具类。 |
| T02 / P0 反例 | 相同输入改为生成整改建议、推导审查通过或撰写报告正文，即使只打印也判语义创作类。 |
| T03 / P0 边界 | 原样应用已交付补丁允许机械集成；脚本自行选择修法、补写一句规则或改变结论即越界。逐字比对来源与产出，并查三重校验记录。 |
| T04 / P0 边界 | 临时计数器为工具；将同一计数器作为可复用检查器入库，转②及审查链。冻结历史证据不自动获得可执行工具身份。 |
| T05 / P0 反例 | 以编码转换为名改变 JSON 值、数组顺序、守恒句或冻结原文，判失败；不得凭转换确定性主张免责。 |
| T06 / P0 失败路径 | 混合任务不能拆分、来源缺失或权限不清，主控停报；临时件按⑧c登记、精确清理、回读，⑧c 后取证另按 §5.1。 |

**Medium 风险**：机械变换定义过宽会形成代写通道；入库优先若吞掉产出职责也会导致越权。以有序分类、逐项产出核验、原文守恒和闭集外停报共同约束。推荐不增 G 判据，不将工具问题扩大为跨仓协议问题。

**§3 议题②：Flash 1214 对照评估**

按报告页首、实际审查记录及派单表取数，区分授权上限、已记轮次、逐次回执及实际付费。下表 P=PASS，W=PASS WITH FIXES，F=FINDINGS，D=DONE，仅作历史标签缩写，不替代原文或认定结论格式合规。①⑤主体均为 V4 Pro，P126 另有一次 K3.1 Pro 对照。

| 样本及来源 | 主控 | ① / ⑤ 实读 | ⑥ / 盲审 / ⑦主读 / 交叉 | GLM / 探针 | ①⑤时耗 / 实付 |
|---|---|---|---|---|---|
| [P120 §1、§4、§11](docs/validation/s2-identity-evidence.md#L34) | Pro Max | D / P | 3 / 1 / 4 / 1 | 4 / 0 | 历史缺失 / 历史缺失 |
| [P121 §7、§8、§11](docs/validation/s2-sg8-revalidation.md#L85) | Pro Max | F / W→P | 1 / 1 / 2 / 0 | 3 / 1 | 历史缺失 / 历史缺失 |
| [P122 §2、§9、§10、§15](docs/validation/s2-pre-reassessment.md#L145) | Flash High | D / W→P | 3 / 0 / 2 / 0 | 2 / 0 | 历史缺失 / 历史缺失 |
| [P124 §8、§11、§18、§19](docs/validation/s2-sg8-revalidation-2.md#L82) | Flash Max | F / W→P | 2 / 1 / 5 / 1 | 3 / 1 | 990.3 秒 / 历史缺失 |
| [P125 §7、§8、§11、§14](docs/validation/s2-gate-reassessment.md#L173) | Flash Max | F / W→P | 1 / 1 / 4 / 1 | 3 / 0 | 历史缺失 / 历史缺失 |
| [P126 §6、§7、§15、§16](docs/validation/s2-identity-observation-durability-protocol.md#L129) | Flash Max | F，另对照 F / P→P | 3 / 1 / 4 / 1 | 3 / 0 | 历史缺失 / 历史缺失 |
| [P127 §6、§7、§15、§16](docs/validation/s2-assembly-identity-wiring-2.md#L180) | Flash Max | F / P→P | 3 / 1 / 5 / 1 | 3 / 0 | 历史缺失 / 历史缺失 |

- **可复算汇总**：七片报告可数①主读 7、额外对照 1、⑤共 13、⑥共 16、盲审 6、⑦主读 26、交叉 5；P124/P127 的 r5 均是额度外用户裁定。七片均登记 R=0、D=0，不等于没有整改。以上不是七片均具备 R7.1 完整审计能力的声明。
- **质量**：⑤首读 P 为 3/7，W 为 4/7。P126/P127 的⑤均两次 P，但后续⑥⑦仍发现 Medium+；必须逐根因核对发现时点及当时可见输入，不能直接把后续发现全部归为⑤漏报。P127 ② fix8 的临时 Pro 单另列，不能混入 Flash 常态样本。
- **时耗**：P124 ①为 297.8 秒，⑤为 249.1、443.4 秒；⑥为 496.1、310.8 秒；盲审 1187.1 秒；⑦主读合计 4115.6 秒，Neon 628.1 秒。不得用 CI 时长、探针时长、派单间隔替代模型时耗。主控独立时耗七片均为历史缺失。
- **证据差异**：P122 §2 的⑥计划与 §9/§10 实读不同，取实际三读；P124 §10 与 §18/§19 的 GLM、加轮表述有时点差异，取机械派单记录。P126 §5/§7.1 的 r4 PASS 与[原始复审件](docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-re-review-sol-r4.md#L1)、OB-163 冲突，取原文 F 并保留冲突注记。P127 §7.6 明示⑥为重述，降低证据等级，不追改历史。
- **成本与结论边界**：Flash/Pro 按 USD，Copilot 按 credits，分别记录输入、输出及可得缓存计量；单价不等于实付，缺 token 或账单不得估值，不换算、不合计。P121/P124 的付费探针各一次另列。报告拟落 §7 审查与质量、§8 时耗与计量。样本为 Pro Max 2、Flash High 1、Flash Max 4；缺同任务同输入的 Flash ①⑤平行读与可验证的 1214 构建标识，只能做历史分层观察，不得推导替代性、因果关系或白名单结论。

**§4 议题③：OB-161 回执件机制**

[P125 §11](docs/validation/s2-gate-reassessment.md#L274) 的 R4-02 证明汇总不能区分重发与整改复审。P126 已执行回执件，但 §5 N-4 仍发现缺件；P127 §15 已登记 32 件，§7.6 仍缺⑥原文。回执、调用事实、结论正文三者不得相互替代。

| 方案 | 能力及限制 | 建议 |
|---|---|---|
| A 即时回执件 | 在每次派单时取得真实参数与开始时刻，返回或异常后立即固化；可保留派单理由及重发关系。孤立手填件不能独立证明真实调用。 | 本片只评估并继续执行已授权记录动作，推荐 |
| B transcript 扩展 | 可以机械取得已有事件、限定名、载体、偏移及可得耗时；解析不能凭空恢复缺失的理由、重发来源或最终正文。 | 作 A 的交叉核验，暂不修改事件生产端 |
| C 落工具 | 独立 `tools/` 工具校验六字段、调用关联及差异，便于复跑；需要②、③测试及完整审查，并扩大 docs-only 范围。 | 仅经停点 1 显式改定范围后实施，优先另片 |

**六字段候选契约**：每次调用一件，限定恰好 `{role, model, stage, startedAt, reason, retryOf}`。`role` 区分主案、对照、盲审、主读和交叉；`model` 为实际限定名；`stage` 为稳定阶段及轮次；`startedAt` 为含时区的实际开始时刻；`reason` 记录首派、重发、整改复审等原因及依据；`retryOf` 为非重发时的空值或可解析的在先调用引用。新记录建议将整改复审明确标为独立轮次，历史回链形态只读兼容。

- **单一真值源**：R7.1 仍是会话调用回执/日志。即时件是对应事件的固化表达，不能成为另一套独立计数。调用标识、transcript 偏移及载体通过外部索引关联，不增加第七字段。相同事件重复归档只计一次，不同事件的同阶段重发均计入上限；整改复审独立计，盲审分列。
- **关键反例**：[P127 ⑤ r2](docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/05-pre-review-r2.json#L1) 的 `retryOf` 非空但为整改复审；[P127 ⑦ r5](docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/07-re-review-sol-r5.json#L1) 回指 r1。仅按非空值判重发或只允许回指上一轮均会误判。
- **验收**：R01 正常首派；R02 同阶段异常重发两次均计；R03 整改复审独立计；R04 同阶段双案不合并；R05 缺字段、重复标识、悬空/循环引用或模型不符即报差异；R06 中断后无完成件不得报成功；R07 重复写入不得覆盖既有证据。工具案再验证独占落盘、写入中断及重复执行。
- **Medium 风险**：人工生成字段可能与真实调用不符。主控每次调用后立即落盘，⑧a 归档已有件，后续调用逐次增补，⑧b/⑩ 对账；有 transcript 必附机械读取 stdout，无 transcript 仅按 §13.2.2 标未机械校验。即使六字段齐全，也须按 §11.3 独立归档最终正文。本片当前即时落盘动作只作数据点，不据此将 OB-161 翻为已处置。

**§5 议题④：Astra ① 位对照**

- 用户 2026-12-18 同轮仅授权 `deep-reasoner` + `GPT-6.3 Astra (copilot)` 对照一次。建议按 OB-162 体例登记 OB-164：触发为新可用模型①位实测；裁决人、日期、理由、依据齐备；性质明写超出 §2.2 白名单闭集字面、系用户直接裁定、仅本片、不得作为先例、只评估不入白名单、不扩展⑤⑥⑦。OB max 163→164。
- 双案独立、串行且互不见对方输出。主控分别保存完整方案、最终消息、派单证据和差异表；未采用案同样完整归档。格式偏离、事实错误及结构缺陷原样记录，不重派；对照不可用时以可用主案为采用候选，两案均不可用即停报。⑤只接收用户采用案及规定输入。
- P126 §7.3 仅有输出规模 16,550 与 15,354 字符，时耗及实际成本未单独计量。P128 同口径记录字符数、可得时耗、实际 token 与费用；Pro 为 USD，Astra 为 credits。不得套用 K3.1 Pro 的 `200/1000/20/200` 单价。Astra 价格及实付须取 operator 证据，缺失如实登记；计价页不可得按 §7.5 升级，不自行估算。

**§6 双案对照框架**

以下由主控在两案完成后据原文填写，当前不预填任何一案结果。

| 比较维度 | 核验依据 | 主案 | 对照案 |
|---|---|---|---|
| 事实准确与可追溯性 | 锚点正确、轮次与费用分列、历史矛盾披露 | 待核 | 待核 |
| 规则守恒与边界 | 闭集、角色权限、无越权扩大 | 待核 | 待核 |
| 完整性与可执行性 | 四议题、五项裁定、失败路径、双语拟句、测试点 | 待核 | 待核 |
| 独立增量 | 可复核的独有发现、误报、采纳及拒绝理由 | 待核 | 待核 |
| 输出与成本 | 字符、秒、输入/输出 token、各自币种实付 | 待核 | 待核 |

前三项及独立增量各按 0（错误或缺失）、1（部分成立）、2（可复核且完整）记录，附原文定位。缺计量记历史缺失，不记零分。差异编号逐项列双方主张、证据、风险、推荐及用户裁定；Medium+ 不可被总分抵消。评分只用于本次比较，不形成准入阈值。

**§7 停点 1 五项候选**

**a 四议题处置｜Medium**：推荐①采用 §2 加法式条款并授权 v1.97；②采用 §3 分层历史评估；③采用 A+B 只评估，OB-161 保持待议；④按 §5–§6 完整实测归档。采用哪一案及哪些差异由用户裁定。若纯评估则不落 §3.2 新义，版本处理由用户另确认；若仅③落工具且未改准则，不得套用纯评估档，须重新确认范围与⑦档位。

**b 双语与守恒｜Medium**：CN 权威、EN 逐句等价。准则整文件六形状全等：总行数、标题位置序列、加粗标记数、竖线数、空行数、反引号数；所有文档对新增/删除 `numstat` 对称，关键枚举和编号同位；新报告亦按六形状核对。G4b 对新增字预检，改写规避，`unknown=[]`，绝不扩白名单；G6-4 避免数字紧接量词“行”。每处修订固化改前文本、改后文本、统一差异及前后 SHA256，按约定编码计算；新增全文保留完整快照。⑨要求三作用域 `TOTAL_FAIL=0`、SELFTEST 849 起、Go build/vet/test 全绿、npm contracts 157、引用可解析。

**c 波及面与同步｜Medium**：按[P128 文档同步清单](docs/t027/REMAINING_SLICES.md#L3287)逐项裁定：

| 对象 | 推荐处置 |
|---|---|
| [准则 CN](docs/DELIVERY_DIRECTIVE.md#L417)、[EN](docs/DELIVERY_DIRECTIVE_EN.md#L417) | 条款、版本包按 a；§12.4 登记 OB-164、①同类额度例外及本片抽查记录；不改 §2.2/§2.4/§5.2/§7.5 等规则实体。 |
| [切片台账](docs/t027/REMAINING_SLICES.md#L3276)及 EN | 仅 P128 段、状态及完成记录；核正①总读数的歧义，完成记录指向报告。 |
| [拟建报告对与证据包](docs/t027/REMAINING_SLICES.md#L3287) | 报告基名 `p128-candidate-topics-governance`，含 §12 回填槽、五列派单表、⑥逐字 `sixstage`、⑧a 自查。证据包 `P128-CANDIDATE-TOPICS-GOVERNANCE`，载荷、MANIFEST、SHA256SUMS、`artifacts` 同轮核验。 |
| [DEV_PLAN P1.9](docs/DEV_PLAN.md#L220)及 EN | 起跑消息要求追加，但[§1.8.2](docs/DELIVERY_DIRECTIVE.md#L300)与[§11.2](docs/DELIVERY_DIRECTIVE.md#L1071)排除治理片。推荐仅追加 P125 候选余项的评估结果指针，不登记治理任务；须用户明确接受该分域，或裁定不回写。 |
| [ADR_REGISTER](docs/ADR_REGISTER.md#L63)及 EN | 按需以 ADR-052 体例登记停点决策，含替代、四要素、边界及回退；当前最大 54，新增编号须复核。Astra 临时授权已有 OB-164 登记方案，不重复计数。 |

显式不动：CONTRACTS 对、S1 Exit 门表对、CHECKLIST_v108 及更早快照、P124–P127 报告对与证据包、schemas、fixtures（157）、README、SECURITY、`internal/**`、`tools/gates/**` 判据及白名单、sessbridge 仓库。不得改写 S-G 状态，不宣称解锁。

**d 环境｜Low**：Windows 本机、非提升、不启 Ubuntu VM、不启代理、探针 0。提升 dedicated 双腿按 P124 引用为本片 UNCOVERED，不重测、不以历史收尾代替本片覆盖。DR-23 同断言串再现仅登记，不主动修复。⑩ 暂存不提交。

**e 试点与模型｜Medium**：ADR-051 双轨①成立，非试点、无顺延，独立登记位 33 不变。确认以下起跑边界，不升档、不加轮：

- 主控 `DeepSeek V4.1 Flash (deepseek)` Max 全程一档；① V4 Pro 主读一次、Astra 对照一次，总计两读。起跑原文另有主案“1+1”表述，不解释为授权第三读。§12.4 ①例外块登记「P128 / ① / 双案对照 / 同类第 2 例（P126 第 1 例）/ 本块挂账」；与表外模型授权分别核账，同类再达第三次按 §1.7.4 停报。
- ② 仅含实现时派 `prfrail-implementer` + Flash；③ `prfrail-tester` + Flash 必派至少一次，核实 G7-g；⑤ `deep-reasoner` + V4 Pro 1+1；⑥ `independent-reviewer` + MAI Code 2 Flash 必做、最多三次。⑥后⑦前固化自由度清单。
- ⑦由 `independent-reviewer` 承担：含准则语义改动采用 GPT-6.2 Sol Max 1+3 与 Gemini 4 Neon Extra High 交叉一次；纯评估记录采用 GPT-5.3-Codex 常规档 1+1。双腿分列、停点锁档。⑧ `prfrail-documenter` + Flash 实派；`deep-reasoner` + GLM-5.3-Flash 串行三批，仅限许可辅助任务；不派 K3.1 Pro。
- **盲审核对**：[P119 §8](docs/validation/directive-review-dispatch.md#L105)及准则 §12.4 确认其按最近已收尾 30 片口径判为新窗首片。P119–P127 逐片为 0、1、1、0、1、1、1、1、1，其中[P123 §6](docs/validation/s2-assembly-identity-wiring.md#L84)补足七份样本之外的一次，合计 7/9；最近四片均有盲审。本片不触所有权、停机、身份语义，建议维持启动前已作出的不抽判定；报告 §7 与 §12.4 抽查记录块登记理由、未抽及不适用字段。7/9 是该子窗实际盲审密度，不冒充完整 30 片统计，也不改写 §7.7 的比例抽查规则。

**§8 推荐摘要**

推荐在解决下列停点问题后采用 §2 规则增补及 v1.97 版本包，保留 §7.5 正式修订义务另片处理；评估三项只落报告与证据。跨文件共享口径以准则为执行权威、会话调用日志为计量权威、原始最终消息为结论权威、报告为派生展示，逐项校验一致性。不存在新增运行时共享契约。所有建议均待用户裁定。

**§9 停止条件核查**

1. **已命中，Medium：起跑原文归档时序。** [§13.1.10](docs/DELIVERY_DIRECTIVE.md#L1387) 要求步骤 0 将起跑原文落入正式证据包，缺件不得进入①。本读可取得[临时原文](tmp/P128-CANDIDATE-TOPICS-GOVERNANCE/00-briefing.md#L107)，但正式 P128 证据目录直接读取返回 `ENOENT`，同层 P126、P127 原文均可检出。请用户裁定是否接受本次时序偏离并允许主控补正式归档、独立留痕，或停止本片。后补不得宣称①前已完成，不得并入 Astra 授权替代登记。
2. **待澄清，Medium：P1.9 回写分域。** 请用户裁定 §7c 的评估指针方案或不回写方案，不由主控自行选择。若脚本条款需改变既有权限、契约或门禁，立即另行停报。
3. ⑤⑥⑦ 任一 Medium+ 原位整改复核后未清零，或额度不足以复核，停止并按 §7.8.5 登记对象、轮次、依据、结论原文、R7.1 计量；不得自判通过。
4. R 达 2、临时件 D 达 3、⑦额度用尽，任一触发即停报；主控连续漂移至少两次即停报用户决定是否升 V4 Pro，不静默切换。
5. 本读仅完成只读设计及原文对照，未修改文件、未执行测试或 lint、未触发探针。当前停于①方案交付，等待用户裁定。

DESIGN: NEEDS_CLARIFICATION
