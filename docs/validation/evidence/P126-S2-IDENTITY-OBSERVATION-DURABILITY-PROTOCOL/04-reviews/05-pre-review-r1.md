审查完毕。以下为 P126 `S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL` ⑤ 预审报告（只读核验，未写任何文件）。

# ⑤ 预审报告（采用案 + 已落盘修改）

## 结论摘要

停点 1 裁定与采用案 A1–A5 / B1–B2 / C1 已**逐字完整落盘**；守恒面、双语等价、波及面、编码、③ 整改全部通过。**Critical = 0、High = 0、Medium = 0、Low = 4（另有 Info = 2）**，均不阻塞推进。

## 1 独立核验结果（磁盘原文）

- **落实度**：对 10 个改动行做最长公共前缀/后缀逐行 delta 核验——A1/A3 为「单短语替换」、A2/A4/A5/B2/B1 为「纯段尾追加」（rmLen=0）、C1 为新段+空行；与 ③ 的整文件重建比对（CN/EN 均 byte-equal）结论互证。
- **守恒（字节恒等实测）**：CN `:228` / `:233` / `:247`（原 `:245` C6 判定路径）、EN `:222` / `:227` / `:241`（原 `:239`）六行全部 `true`；`policy-write-guard-identity:1` HEAD=NOW=2（无 `:2`）；既有锚不迁移句、跨版本摘要不等式句、fail-closed 关键句均在公共前缀/后缀区，逐字保留。
- **F-2 四重否定保险**：B1 齐备——前置不满足保持 `unproven`、`unresolved`/`disproven` 按 `unproven` 执行、不豁免 AT-23、B3b 分级不构成整体升级；既有「Windows 平台发布耐久等级仍为 `unproven`」句逐字守恒 ⇒ **不存在「Windows 已 proven / 可豁免 AT-23」误读面**。
- **选择面与 fail-closed**：C1 双前置（Step 6b 接入 + `proven`）同时成立、任一不满足即拒绝且不静默降级 `current`，逻辑成立；A4/A5 与既有「kind 与令牌不一致即 fail-closed」「派生失败绝不回落操作员令牌」「授 mutation right 仍 REFUSED」句一致、无冲突。
- **双语等价**：8 处 CN/EN 成对语义同型，无漏译/增译/术语漂移；B2 EN 引号标题与 EN 标题逐字一致；「附件 C」/`Annex C` 两侧均存在（CN `:310` / EN `:298`）；numstat 严格对称（+7/-5 双侧）；G3-a 六形状修订前后 delta 不变；两文件 BOM=true、CRLF=false。
- **③ 两项 Low 整改到位**：A4 已移至段尾（CN `:235` / EN `:229` 段末）；EN「this domain is declared here;」小写、「the zero value are」已改。
- **波及面**：`git status --porcelain -uall` 仅 4 文件（CONTRACTS 对 + 台账对）；schemas / fixtures / `internal/` / 准则 / ADR / 门表 / cjk-newwords 零改动。台账对为 P126 段步骤 0 登记（+17/-0 对称，主控产出，非 ②）。
- **对照案零引入**：`Kimi`/`K3.1`/`7 槽`/`--identity`/`旗标`/`identity:2`/`anchor field` 等 HEAD↔NOW 计数全等（无锚字段 / 7 槽向量 / 判定单元改造 / CLI 旗标设计）。
- **证据链**：SHA256 三方一致（HEAD `79ae1dce…`/`6b4a6f56…` → ③ 时点 `7618aed3…`/`2072f33f…` → 现行 `ade96b69…`/`4144b6c8…`，与磁盘实测吻合）。

## 2 发现清单（逐条）

- **L-1（Low）** A2 对证失败对象未显式钉死：`docs/CONTRACTS.md:231` / `_EN.md:225` 的 A2 句只写「必须以本域重建并逐字节对证」，未写明「对证不一致即拒绝」。同段既有 fail-closed 句可兜底阅读，且设计案 fail-closed 注记已在案，故为 Low；建议后续实现片落地时补一句「不一致即 fail-closed」（届时需 ⑦/用户确认，不得静默改采用案措辞）。
- **L-2（Low）** C1 的「Step 6b」在契约正文无定义、无出处指针（定义在 `internal/console/runtime_agent.go:373` 注释与 P121–P125 报告；C1 括注只指向 A2 语义句）。`docs/CONTRACTS.md:239`。
- **L-3（Low）** B1 括注「当前契约形态 = C6 槽容器」与「生产实现所采用候选机制」连读有被误读为「生产已采用/已激活 C6」的残余歧义（C6 激活为协议先行后的条件性路径）；「契约形态」限定使其仅为 Low。`docs/CONTRACTS.md:245`。
- **L-4（Low）** A4「（kind 与令牌一致，绑定不一致即 fail-closed）」与既有句部分重复且括号语序可读性差（EN 句更清晰），无语义冲突。`docs/CONTRACTS.md:235`。
- **I-1（Info）** ② 记录 §2 对 B1/B2 段标签用修订前旧行号（`:241`/`:243`，EN `:235`/`:237`），A 类与 C1 用现行号，混用（hunk 头可消歧）；A2 指针「生产选择面边界句」与 C1 标题「生产身份选择面边界」差「身份」二字（仍可解析）。
- **I-2（Info）** ③ 测试报告停留于 Low 整改前状态（§7 仍列 L-1/L-2 为开放项、§3 哈希为整改前值）；② 记录 §6 已登记整改与现行哈希（与磁盘一致）。最终报告对（⑧a）须按整改后状态表述。

以上 Low/Info 均为采用案逐字文本的解释/措辞层提示，**不要求本片改动契约文本**（改动将偏离用户裁定原文，须重新裁定）；建议登记入 P126 报告风险节，交 ⑦/后续实现片处置。

PRE-REVIEW: PASS
