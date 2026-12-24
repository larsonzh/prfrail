# P137 报告：S2-LT-DURABILITY-CONTRACT-AMENDMENT（L/T 发布耐久协议先行修订 · 协议修订类 docs-only · 停于 ⑩ 报授权）

- 切片：`S2-LT-DURABILITY-CONTRACT-AMENDMENT`（P137；来源 = v116 快照 §四/§六「下一项 = 待用户点名新方向」+ P136 停点 1 裁定（机制 D）登记的 P137 候选 + 用户 2026-12-24 点名）· 分级 `[SLICE]` · 协议修订类 docs-only · 规模 M · 中高风险（触契约语义——发布耐久等级与升级条件、C6 接缝范围、附件 C；⑦ 深水轮）
- 日期：2026-12-24 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `78f8354` · 准则 v1.99（未升版）· SELFTEST 849/849 · 步骤 0 三作用域 `TOTAL_FAIL=0`（index 0 / tree 0 / ci 4）
- 角色链：① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 读（单案不双打）· ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 实派 1 次（G7-g）· ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` 2 次（额度 ≤3，剩余 1）· 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1 次 · ⑦ 主读 `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 4 读（1+2 额度内 + 第 4 读用户授权额度例外）· ⑦ 交叉 `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 次（独立输入包）· ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM 批量辅助 `deep-reasoner` + `GLM-5.3-Flash (glm)` 3 次 · 探针 0
- 边界：零生产代码、零解析器接线、零门表改动、零准则规则正文改动（v1.99）、零 schemas / fixtures（157）改动、零 `tools/gates/**` 判据本体改动；不宣称 S-G1 / S-G8 解锁、不宣称平台等级升级；未执行 commit / push（停于 ⑩ 报授权，仅 origin SSH、绝不 gitee）

> 全文口径总注：本报告全部结论为事实记录或用户裁定转录；行号锚仅作定位提示，以磁盘原文为准；L/T 仍恒 unproven（P136 机制 D 维持），本片只完成契约层协议先行修订，不宣称任何等级升级或门解锁。

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 切片性质 | 协议修订类 docs-only（`[SLICE]`）；M 中高风险；CONTRACTS 六处修订 + A-1 一致性修正 + C6 定义句整改 + 按记录类分别判定限定 + Neon N-1…N-6 整改 + r3 N-3 措辞限定；零生产代码、零解析器接线 |
| 停点 1 | 用户 2026-12-24 真实裁定：a = 采纳 S1（槽容器扩展），六处照 `01-proposal-r1.md` 草案执行；b 双语等价与守恒采纳；c 波及面与文档同步采纳（步骤 0 件归位证据包；schemas/fixtures 触及即停报）；d 环境确认；e 轮次确认锁定 |
| 契约修订 | CN/EN 各 `+4/-4` 对称；改后 SHA256 CN `767a9468a91fa8a2ffb423345f345f5047b6a0d21c97b4fa07c78cf7df653190`、EN `4086c159fde65367558f34e8a84d0c7f20335655e0e178431a8d13cb1e96ad63`；守恒句逐字未改 |
| 审查链 | ③ 1 次（正式结论 `TEST: DONE`，实质 7 项 Low）· ⑤ 2 次（r1 `PASS WITH FIXES` → r2 `PASS`）· ⑥ 2 次（两次 Section B 有 Low 却标 `PASS` = 格式偏离，不宣告通过、围栏外登记）· 盲审 1 次（1 Medium + 1 Low）· ⑦ 4 读（r1 `FINDINGS` → r2 `FINDINGS` → r3 `FINDINGS` → r4 `RE-REVIEW: PASS`，第 4 读为额度例外）· Neon 1 次（`CROSS-REVIEW: FINDINGS`，N-1…N-4 Medium、N-5/N-6 Low，全部已修）· GLM 3 次 |
| 门禁 | ⑨ 实测：tree / index / ci 三作用域 `TOTAL_FAIL=0`；`SELFTEST: PASS 849/849`；G3(a) 对称、G4a BOM+LF、G4b `unknown=[]`、G8-a/G8-b 通过；`go build/vet/test` 15 包 ok、npm contracts 4/4、fixtureCount 157 |
| 计量 | 探针 0；R = 0、D = 0；⑥ 格式偏离如实登记、不加轮；⑦ 第 4 读额度例外（同类第 4 例）入 ADR-064 |
| 收口 | 停于 ⑩ 报授权（主提交 + §11.2 回填（如发生），仅 origin SSH）；本片未执行提交或推送；§12 为 §11.2 回填槽（本节暂为声明句） |

## 2 停点 1 裁定（用户 2026-12-24）

- 性质：用户真实裁定；转录 `docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-stop1/02-stop1-ruling.md`。
- a 修订方案书 = 采纳 S1（槽容器扩展），六处改动照 `01-proposal-r1.md` 草案全文执行；连带裁定：迁移范围 = L/T 两项入 C6 槽容器（launch-identity、terminal-closure 及其它 store-local 记录维持禁迁）；空槽口径 = 预建未发布（payloadLen 恒 0）的 L/T 槽恒 absent 不判 corruption；允许集 = 附件 C 表头注记扩展适用（不复制表体）+ 各记录类独立复算、禁止跨类混算；R4 硬口径 = P136 五十轮 plain link 证据不得外推为 L/T 槽证据、L/T 仍恒 unproven 直至各自槽证据满足三要件；新增候选登记（不启动）= P138 接线片 + P139 L/T 槽取证证据片；⑦ 锁定复核维持原授权。
- b 双语等价与守恒计划 = 采纳；c 波及面与文档同步 = 采纳（② 前步骤 0 件归位证据包；schemas 与 fixtures 触及即停报）；d 环境确认 = 确认；e 轮次确认 = 锁定（⑦ 1+2 + Neon 交叉必配；② 默认不派；② 临时升级条款仅按预授权触发且须 ADR 登记、不得作先例；①⑤ V4 Pro 1+1 单案；③ Flash ≥1；⑥ MAI ≤3 必做；盲审必抽 1；GLM ×3；探针 0；预设零额度例外；全档不加轮）。
- 停报裁决（2026-12-24）：授权 ⑦ 第 4 读（额度例外、收窄、一次性）；按 §1.7.4 五要素并入 ADR-064（一次性额度例外、不得作先例、同类例外计数 +1 → §7.5 修订片挂账输入）；主控原位修正 N-3 / N-4 定性 = 合规、不记 D；报告 §7 注记「r3 修正第 4 读通过前为 provisional」。

## 3 变更概要

### 3.1 契约对 `docs/CONTRACTS{,_EN}.md`

| 文件 | 改前 SHA256 | 改后 SHA256 | numstat |
|---|---|---|---|
| `docs/CONTRACTS.md` | `35213e9be1c9bc6392fd39936facc3616ab872916badab48c96b1c267dad7e39` | `767a9468a91fa8a2ffb423345f345f5047b6a0d21c97b4fa07c78cf7df653190` | `+4 / -4` |
| `docs/CONTRACTS_EN.md` | `e37bd9e03998295c9a8422650cbc0a3aabef17eb8efff427d13aff1dd0b49f06` | `4086c159fde65367558f34e8a84d0c7f20335655e0e178431a8d13cb1e96ad63` | `+4 / -4` |

- 锚点镜像：CN `:243` ↔ EN `:237`（A-1 记录类扩展）；`:245` ↔ `:239`（覆盖边界句 + 按记录类分别判定限定 + 三类互不外推）；`:247` ↔ `:241`（C6 定义句、接缝范围、预建全集、槽容器格式、L/T 槽取证映射、Neon N-1…N-6、r3 N-3 措辞）；`:310` ↔ `:298`（附件 C 表头注记与单槽态映射）。
- 六处修订（照 ① 方案书）：接缝范围句（R/C 与 L/T 入槽；禁迁 identity/closure 与其它；停下升级用户裁决落地）；预建全集 L/T 槽与空槽口径；槽容器格式 L/T 槽路径与读取判定；L/T 槽取证映射；记录类覆盖边界句；附件 C 表头注记。
- 追加一致性修正（逐处披露）：A-1（`该平台**仅 R/C 记录文件**` → `该平台**R/C 与 L/T 记录文件**`；⑦ r1 已明确追认）；C6 定义句扩为 R/C 与 L/T（盲审 Medium 整改）；覆盖边界句加「按相关记录类分别判定」限定（⑦ r1 R1-01）；Neon N-1 单槽态映射、N-2 激活前提、N-3 launch/terminal 范围与 terminals 纪律、N-5 措辞、N-6 溯源锚与反外推；r3 N-3 范围限定（`在 launch/terminal 记录中仅 L 与 T 记录走槽内头标志提交（既有 R/C 槽行为不变）`，第 4 读通过前为 provisional）。
- 守恒（零改动）：三要件本体、升级解锁边界既有句、`unresolved` / `disproven` 按 `unproven` 行为执行句、C2 前提 P′ 完整括注纪律、C6 仲裁协议 / 失败重试 / 前置条件 / 平台等级分层 / 非 Windows 零影响句、launch 回执段与终局发布段既有拒绝句、附件 C 表体与规则句。
- 完整差异：`docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contracts.diff`。

### 3.2 文档同步与登记

- `docs/ADR_REGISTER{,_EN}.md`：ADR-064（P137 停点 1 裁定 + ⑦ 第 4 读额度例外五要素；ADR max 63→64）。
- `docs/t027/REMAINING_SLICES{,_EN}.md`：P137 段（全字段 + 停点 1 裁定 + P138/P139 候选 + r3 停报 + 完成记录）；CN/EN 各 `+33/-1`。
- `docs/DEV_PLAN{,_EN}.md`：P1.9 追加 P137 条目；CN/EN 各 `+2/-0`。
- `docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/`：证据包（含 `MANIFEST.md` + `SHA256SUMS.txt`，条目集合一致）。
- `tools/gates/cjk-newwords.txt`：未改（G4b `unknown=[]`，改写规避、不扩白名单）。

## 4 执行流水线

- 步骤链：0 → ① 修订方案书 → 停点 1（用户裁定）→ ② 契约修订（主控执行、⑧ 把关）→ ③ 契约事实核对（实派）→ ④ → ⑤ 1+1 → ⑥ 2 次 → 盲审 1 → ⑦ 4 读（含第 4 读额度例外）→ Neon 交叉 1 → ⑧a → ⑨ → ⑧b → ⑧c → ⑩。
- ② 默认不派（docs-only 先例）；修订执行由主控承担、⑧ 把关。
- 环境：Windows 本机；docs-only；不开 Ubuntu VM、不开网络代理；探针 0；提升腿由用户执行、本片不代执行。
- 计量：R = 0、D = 0；探针 0。

## 5 证据包与校验

- 证据根：`docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/`；含步骤 0 件（00-briefing / freedom-list / input-list）、01-plan / 02-contract / 02-stop1、03-verify、04-reviews（③⑤⑥盲⑦Neon）、05-gates、06-dispatch-receipts（OB-161 六字段）、06-glm、MANIFEST、SHA256SUMS。
- 包自洽：`MANIFEST.md` 条目集合 ≡ `SHA256SUMS.txt` 条目集合；G8-a / G8-b 通过。
- 回执件逐次落盘于 `06-dispatch-receipts/`（OB-161 六字段）；仅 `06-glm-batch2.json` / `06-glm-batch3.json` 仅记日期、已如实登记不补造，其余（含 ⑧a / ⑧b）均具精确 `startedAt`。

## 6 审查链

| 环节 | 载体 / 模型 | 轮次 | 结论 |
|---|---|---|---|
| ① 方案书 | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | 方案书（S1/S2/S3 对照、允许集表形态、三要件映射、修订草案全文） |
| ③ 契约事实核对 | `prfrail-tester` · `DeepSeek V4.1 Flash (deepseek)` | 1 | 正式结论 `TEST: DONE`；实质 7 项 Low（F-1…F-7） |
| ⑤ 预审 | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 2 | r1 `PRE-REVIEW: PASS WITH FIXES`（全 Low/Info）→ r2 `PRE-REVIEW: PASS` |
| ⑥ 独立扫描 | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 2 | r1 / r2 Section B 有 Low 却标 `INDEPENDENT SCAN: PASS` = 格式偏离；不宣告通过、保留原文、围栏外登记、不加轮 |
| 盲审 | `independent-reviewer` · `GPT-5.3-Codex (copilot)` 常规档 | 1 | 1 Medium（C6 定义句）+ 1 Low（A-1 授权归属）；Medium 已整改 |
| ⑦ 主读 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max 深度档 | 4 | r1 `FINAL REVIEW: FINDINGS` → r2 `RE-REVIEW: FINDINGS` → r3 `RE-REVIEW: FINDINGS` → r4 `RE-REVIEW: PASS`（第 4 读额度例外） |
| ⑦ 交叉 | `independent-reviewer` · `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: FINDINGS`（N-1…N-4 Medium、N-5/N-6 Low；全部已修） |
| GLM 批量辅助 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 3 | batch1 中英句级等价 `BILINGUAL:PASS`；batch2 守恒/越界 8 项通过；batch3 文档同步核对通过 |
| ⑧ 文档 | `prfrail-documenter` · `DeepSeek V4.1 Flash (deepseek)` | 2 | ⑧a 只读复核 16 项发现；⑧b 终核 1 项 Major 已闭合 + 定稿 |

### ⑥ r2 逐字转录（sixstage 围栏，原文不改写）

```sixstage
## Section A
INDEPENDENT SCAN: PASS

## Section B
1. I1 已闭合：CN C6 定义已扩展为 R/C 与 L/T，见 [docs/CONTRACTS.md](docs/CONTRACTS.md#L247)；EN 镜像见 [docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L241)。旧 R/C-only 短语清零，盲审 Medium 同点已关闭。
2. I2 仍为 Low：激活语义与 L/T 構段括注分散在 C6 与 launch/terminal 两段，但表达一致，无等级或门判据矛盾，可作为接线片输入。
3. I3 仍为 Low：`prebuild-set.jsonl` 已覆盖持久化、重开核验和丢失降级，但条目字段形态仍依赖后续实现片冻结，不属于当前契约错误。
4. I4 仍为 Low：同目录槽/identity/closure 混存边界已有禁迁句、payloadLen absent 和独立读取口径；精确实现边界仍需 P138 接线。
5. I5 仍为 Low：改动 4/5 的压缩表述与草案语义等价，未发现歧义到可阻断的程度。
盲审 A-1 为 Low治理项，A-1 一致性修正与停点 1 的迁移范围及双语等价目标一致；⑦ 未提供相反裁定时，保留为后续记录，不构成阻断。

## Section C
- 磁盘实际 numstat：CN `+4/-4`、EN `+4/-4`。
- CN/EN 实际 SHA256 与修订记录一致：`e586b813…`、`a26f25fd…`。
- 合同差异仅落于授权锚点；附件 C 表体、三要件本体、守恒规则、门表、准则及判据正文未改。
- 差异面未触及 `v1.99`、门表、`schemas/`、157 fixtures、生产代码或 `tools/gates/**`；剩余文档同步位于 ADR、DEV_PLAN 与 P137 台账。
- C6 已明确禁止 R/C/L/T 证据互推、禁止迁移 identity/closure、L/T 恒 `unproven`，且未宣称等级升级或门解锁。
- EN 附件 C 注记及句号修复已落盘。
- 文件编码为 UTF-8 with BOM、LF；`git diff --check` 无输出。

## Section D
- I2-I5 的实现细节均未进入本契约修订期，仍应由后续接线或取证片完成。
- P136 plain-link 证据未外推为 L/T 槽证据；P138 接线、P139取证及真实断电验证均未在此片发生。
- `launch-identity`、`terminal-closure` 与未覆盖记录类仍保持独立证据要求。

## Section E
本次仅复核磁盘、完整差异、修订记录、停点裁定及既有评审原文，不写文件；I1 已闭合，I2-I5 均保持 Low 干预余量且无新契约内部矛盾或越界。

INDEPENDENT SCAN: PASS
```

> 围栏外登记（按 ⑦ r1 R1-02）：⑥ 两次实派输出均有 Section B 发现而结论行为 `INDEPENDENT SCAN: PASS`，属 §7.2.2 / 附录 B.6 输出契约偏离；保留原文不改写、**⑥ 不宣告通过**、不加轮；有效线索（I2…I5）已移交 P138 输入与开放风险，由 ⑦ 闭环。

## 7 发现与处置

| 编号 | 严重度 | 来源 | 处置 |
|---|---|---|---|
| F-1 | Low | ③ | 改动 4/5 为语义等价压缩；已登记并获 ⑦ 接受（R1-01 前身），不阻断 |
| F-2 | Low | ③ / ⑥ I1 / ⑤ R-3 / 盲审 | C6 定义句未闭环；盲审 Medium 触发原位整改（C6 定义句扩为 R/C 与 L/T）；已闭合 |
| F-3 | Low | ③ / ⑤ R-4 / ⑥ I2 | L/T 协议段激活条件括注；转 P138 输入；另见 Neon N-2 已补激活前提 |
| F-4 | Low | ③ / ⑤ R-5 / ⑥ I3 | prebuild-set 字段形态；转 P138 输入 |
| F-5 | Low | ③ | EN 附件 C 注记缺句号；已修（同句内，不改 numstat） |
| F-6 | Low | ③ / ⑤ R-2 | A-1 授权归属；⑦ r1 明确追认（属裁定 a.1 机械推论） |
| F-7 | Low | ③ / ⑤ R-6 / ⑥ I4 / Neon N-3 | 同目录混存读取边界；转 P138 输入；Neon N-3 已补 terminals 纪律 |
| R-1 | Low | ⑤ r1 | 改动 4/5 压缩；⑦ 接受 |
| R-7 | Info | ⑤ r1 | R4 命名性；报告 §7 已写明 P136 证据不得外推 L/T 槽证据 |
| R-8 | Info | ⑤ r1 | ③ 报告首尾结论线不一致；照录并以闭集末行 `TEST: DONE` 为正式结论 |
| R-9 | Info | ⑤ r1 | L/T 括注定义上下文无歧义；无需整改 |
| I-1…I-5 | Low | ⑥ r1/r2 | I1 已闭合（定义句整改）；I2…I5 转 P138 输入 |
| R1-01 | Medium | ⑦ r1 | 覆盖边界句补「按相关记录类分别判定」限定；r2 已闭合 |
| R1-02 | Medium | ⑦ r1 | ⑥ 格式偏离；围栏外登记、⑥ 不宣告通过、由 ⑦ 闭环；不加轮 |
| R1-03 | Low | ⑦ r1 | ③ 正式结论以闭集 `TEST: DONE` 为准；记录已改措辞 |
| R1-04 | Low | ⑦ r1 | GLM batch2/3 `startedAt` 如实登记不补造（其余回执具精确时刻） |
| R1-05 | Low | ⑦ r1/r2 | F-3 / F-4 / F-7 明确转 P138 输入（修订记录 §5 + 台账 P138 条目）；r3 已闭合 |
| N-1 | Medium | Neon | 附件 C 单槽态映射；已修 |
| N-2 | Medium | Neon | Change 3 激活前提限定；已修 |
| N-3 | Medium | Neon / ⑦ r3 | launch/terminal 范围限定 + terminals 纪律；r3 措辞限定已修；第 4 读 `RE-REVIEW: PASS` |
| N-4 | Medium | Neon / ⑦ r3 | 证据包编码归一（r4 时点 22 份 `.md` 有 BOM + LF、14 份 `.json` 无 BOM + LF；终包各件编码复验合规）；第 4 读 `RE-REVIEW: PASS` |
| N-5 | Low | Neon | 前款指代、`measured payload size`、反引号对齐；已修 |
| N-6 | Low | Neon | 溯源锚（P137，2026-12-24，ADR-064）与三类互不外推；已修 |

- 残余开放风险（交 P138 / 后续片）：C6 定义之外的非槽路径读取边界（Neon N-3 之外的旧句不改写）；旧 `prebuild-set.jsonl` 仅含 2 槽时的兼容演化口径（F-4）；`launch-identity` / `terminal-closure` 独立证据未覆盖；L/T 恒 unproven；物理断电、跨平台、长期耐久不在前提 P。
- 注记（用户停报裁决三）：主控原位修正 N-3 / N-4 属停点 1 e 裁定「修订执行由主控承担、⑧ 把关」，定性合规、不记 D；**r3 修正第 4 读通过前为 provisional**。

## 8 偏离 / 额度例外 / ⑨ 自检

1. 偏离：无（R = 0、D = 0）；技术性一致性修正（A-1、C6 定义句、按记录类分别判定、Neon N-1…N-6、r3 N-3）均逐处披露，交 ⑤⑥⑦ 核并获 ⑦ 追认/闭合。
2. 额度例外：⑦ 第 4 读为 §1.7.4 五要素额度例外，入 ADR-064（同类第 4 例、不得作先例、§7.5 修订片挂账输入）。
3. ⑥ 格式偏离：围栏外登记照录、不宣告通过、不加轮（⑦ R1-02 处置）。
4. 双语自检：CN/EN 逐句等价、`git diff --numstat` 各 `+4/-4`（CONTRACTS）；报告对严格镜像（行数、标题、`**`、`|`、空行、反引号计数一致）；编码 UTF-8 with BOM + LF。
5. ⑨ 读数：三作用域 `TOTAL_FAIL=0`（tree / index changed=63；ci changed=4 为基线既有）；`SELFTEST: PASS 849/849`；G3(a) 对称、G4a BOM+LF、G4b `unknown=[]`、G8-a/G8-b 自洽；`go build/vet/test` 15 包全 ok、contracts 4/4。

## 9 门禁结果

| 项 | 读数（时点） |
|---|---|
| 本地验证 | `go build ./...` / `go vet ./...` / `go test -count=1 ./...` 均 exit 0；15 包全 `ok`（`internal/adapters` 257.408s）；gofmt 仓库 Go 文件空输出；日志 `05-gates/local-validation.txt`、`05-gates/local-test.txt` |
| npm contracts | `node --test tools/contracts/contracts.test.js` exit 0；tests 4 / pass 4 / fail 0；`fixtureCount` 157（未改）；日志 `05-gates/local-contracts.txt` |
| gate selftest | `SELFTEST: PASS 849/849`（`05-gates/selftest-final.txt`） |
| 步骤 0 基线 | 三作用域 `TOTAL_FAIL=0`（index changed=0、tree changed=0、ci changed=4） |
| `tree` 门禁 | `TOTAL_FAIL=0`（changed=63）；G3(a) 对称、G4a OK、G4b `unknown=[]`、G6-4 PASS、G7-a…G7-g PASS、G8-a/G8-b PASS、G9 PASS；日志 `05-gates/gate-final-tree.txt` |
| `index` 门禁 | `TOTAL_FAIL=0`（changed=63，⑩ 前暂存态）；同项判据 PASS；日志 `05-gates/gate-final-index.txt` |
| `ci` 门禁 | `TOTAL_FAIL=0`（changed=4，基线既有）；日志 `05-gates/gate-final-ci.txt`；CI 双腿于授权推送后回填（§12） |

## 10 ⑧c 收尾

- 临时件闭集 = `tmp/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/`；⑧c 已仅清该目录（步骤 0 件已归位证据包）；`tmp/P135-S2-REAL-DISPATCH-PILOT/` 与 `tmp/gates-cache/` 保留。
- ⑧c 清理后已二次回读确认无残留；授权前复查发现 `build-manifest.mjs` 单件编辑器缓冲二次落盘（P70 先例），已删除并二次回读确认 tmp 顶层三件（`.gitkeep`、`gates-cache`、`P135-S2-REAL-DISPATCH-PILOT/`），如实登记、不记 D。

## 11 计量

- 探针 0；R = 0、D = 0；环境：Windows 本机、无 VM、无代理、无提升腿。
- 审查额度：① 1 次（单案不双打）· ③ 1 次 · ⑤ 1+1（2 次）· ⑥ 2/3（两次格式偏离，不宣告通过）· 盲审 1 次（另计 +1）· ⑦ 主读 4 次（1+2 额度内 + 第 4 读额度例外）· ⑦ 交叉 1 次 · GLM 3 次 · ⑧ 实派。
- 派单回执件：`06-dispatch-receipts/` 逐次落盘（OB-161 六字段；GLM batch2/3 精确时刻不可得已如实登记）。
- 提交授权：停于 ⑩ 报「2 commit + 2 push」授权（主提交 + §11.2 回填（如发生），仅 origin SSH，绝不 gitee；本片未执行）。

## 12 提交与 CI（§12 回填槽）

| 槽位 | 内容 |
|---|---|
| 提交 / 推送 | 用户同轮授权 1 次 commit + 1 次 push（主提交）：`78f8354..85fb0a1 main -> main`，仅 origin（SSH），绝不 gitee |
| 提交号 | `85fb0a1`（提交信息 `feat: P137 L/T slot-durability contract amendment (S1)`，暂存集 63 件） |
| CI run 号 | `51542083194`（head `85fb0a1`） |
| CI 结论 | **success**：Go windows-latest / Go ubuntu-latest 双腿 success（Candidate build / Candidate probe / Bootstrap and release evidence 三腿 skipped 属预期）；两腿各 15 包全 `ok`、`FAIL github.com/...` 计数 0；包级 ok 证据：windows `internal/adapters 123.829s`、ubuntu `internal/adapters 16.955s`；两腿 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=63`、`TOTAL_FAIL=0` |
| §11.2 回填 | docs-only 回填提交（提交信息 `docs: P137 closeout backfill CI evidence (§11.2)`），仅 origin；回填提交 CI 只作观察记录、不再新增提交 |
| §11.2 回写核对 | 报告对：已回写（§12 表全量填实 + §10 记 ⑧c 编辑器缓冲二次落盘）；台账 P137 段：已回写（状态行 CI 证据 + 完成记录回填注记）；DEV_PLAN：不适用（P137 条目仅跟踪切片完成，无提交/CI 槽）；ADR：不适用（ADR-064 为立项与停点裁定，无提交/CI 槽） |

## 13 派单记录（五列）

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 修订方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 方案书完成（S1 推荐） | `06-dispatch-receipts/01-design.json` |
| ③ 契约事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | 正式 `TEST: DONE`；实质 7 项 Low | `06-dispatch-receipts/03-verify.json` |
| ⑤ 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | r1 `PRE-REVIEW: PASS WITH FIXES` / r2 `PRE-REVIEW: PASS` | `06-dispatch-receipts/05-pre-review-r1.json` / `06-dispatch-receipts/05-pre-review-r2.json` |
| ⑥ 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | r1 / r2 `INDEPENDENT SCAN: PASS`（格式偏离，不宣告通过） | `06-dispatch-receipts/06-independent-scan-r1.json` / `06-dispatch-receipts/06-independent-scan-r2.json` |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | 1 Medium + 1 Low | `06-dispatch-receipts/07-blind-review.json` |
| ⑦ 主读 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | r1 / r2 / r3 `FINDINGS` / r4 `RE-REVIEW: PASS`（额度例外） | `06-dispatch-receipts/07-final-review-sol-r1.json` / `06-dispatch-receipts/07-re-review-sol-r2.json` / `06-dispatch-receipts/07-re-review-sol-r3.json` / `06-dispatch-receipts/07-re-review-sol-r4.json` |
| ⑦ 交叉 | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS`（N-1…N-6 全部已修） | `06-dispatch-receipts/07-cross-review-neon.json` |
| GLM 批量辅助 | deep-reasoner | `GLM-5.3-Flash (glm)` | batch1–3 完成 | `06-dispatch-receipts/06-glm-batch1.json` / `06-dispatch-receipts/06-glm-batch2.json` / `06-dispatch-receipts/06-glm-batch3.json` |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧a 只读复核（16 项）；⑧b 终核 1 项 Major 已闭合 + 定稿 | `06-dispatch-receipts/08-docs-a.json` / `06-dispatch-receipts/08-docs-b.json` |

> ⑩ 回执机械读取 transcript 并附 stdout 原文；本片停于 ⑩ 报授权（2 commit + 2 push，仅 origin SSH，绝不 gitee）。

## 14 变更清单（artifacts）

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/CONTRACTS.md	repo
docs/CONTRACTS_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/00-briefing.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contract-revision-record.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contracts.diff	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/03-verify/tester-report.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/03-tester-final-message.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/07-re-review-sol-r2.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/07-re-review-sol-r3.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/04-reviews/07-re-review-sol-r4.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/gate-baseline-ci.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/gate-baseline-index.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/gate-baseline-tree.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/local-contracts.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/local-test.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/local-validation.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/selftest-baseline.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/05-gates/selftest-final.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/03-verify.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/07-re-review-sol-r2.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/07-re-review-sol-r3.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/07-re-review-sol-r4.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-glm/batch1.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-glm/batch2.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/06-glm/batch3.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/MANIFEST.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/SHA256SUMS.txt	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/freedom-list.md	repo
docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/input-list.md	repo
docs/validation/p137-s2-lt-durability-contract-amendment.md	repo
docs/validation/p137-s2-lt-durability-contract-amendment_EN.md	repo
```
