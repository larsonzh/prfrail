# P137 契约修订记录（`docs/CONTRACTS{,_EN}.md`）

- 切片：`S2-LT-DURABILITY-CONTRACT-AMENDMENT`（P137）· 日期：2026-12-24 · 性质：协议修订类 docs-only
- 依据：用户停点 1 裁定（`02-stop1/02-stop1-ruling.md`）+ ① 方案书 `01-plan/01-proposal-r1.md` 草案全文
- 修订对象：`docs/CONTRACTS.md` 与 `docs/CONTRACTS_EN.md`；锚点均以原文首句/尾句定位

## 1 文件级读数

| 文件 | 改前 SHA256 | 改后 SHA256 | numstat |
|---|---|---|---|
| `docs/CONTRACTS.md` | `35213e9be1c9bc6392fd39936facc3616ab872916badab48c96b1c267dad7e39` | `767a9468a91fa8a2ffb423345f345f5047b6a0d21c97b4fa07c78cf7df653190` | `+4 / -4` |
| `docs/CONTRACTS_EN.md` | `e37bd9e03998295c9a8422650cbc0a3aabef17eb8efff427d13aff1dd0b49f06` | `4086c159fde65367558f34e8a84d0c7f20335655e0e178431a8d13cb1e96ad63` | `+4 / -4` |

- 完整差异：`02-contract/contracts.diff`（`git diff HEAD` 无损生成）。
- 编码：UTF-8 with BOM + LF（两文件均通过 G4a）。
- 行级锚点（CN / EN 镜像）：`:243` ↔ `:237`（A-1 一致性修正）；`:245` ↔ `:239`（覆盖边界句）；`:247` ↔ `:241`（接缝范围 / 预建全集 / 槽容器格式 / L/T 槽取证映射）；`:310` ↔ `:298`（附件 C 表头注记）。

## 2 六处修订（照 ① 方案书草案全文执行）

| 编号 | 改动要点 | CN 锚点 | EN 锚点 |
|---|---|---|---|
| 1 | C6 接缝范围句：仅 R/C → R/C 与 L/T（launch-intent、terminal-intent）记录采用槽容器；`writeReplayRecordNoReplace` 主路径不动；ownership/launch-identity/terminal-closure 等保持原发布与原读取逐字节不变；显式禁止把 launch-identity、terminal-closure 及其它记录迁入槽容器；若后续评估认为必须迁，停下升级用户裁决；补「本句修订即接缝范围句『停下升级用户裁决』的裁决落地：迁移范围由用户停点 1 裁定为 L/T 两项，裁定之外一律禁迁」 | C6 判定路径「（接缝范围）」句 | C6 Decision Path "(seam scope)" 句 |
| 2 | 预建全集 = 该 requestId 全集的 R/C 槽与 L/T 槽；L/T 槽首次派发前一次性预建、永不重建或替换；预建全集持久化记录与重开核验覆盖 L/T 槽路径（口径同 R/C 槽）；已预建但从未发布（payloadLen 恒 0）的 L/T 槽恒读作 absent、不判 corruption（R2 冻结） | 「调用方必须传全集、不得分批。」之后追加 | "...must not batch it." 之后追加 |
| 3 | L 槽路径 = `launches/intent.<requestId>.jsonl`、T 槽路径 = `terminals/terminal-intent.<requestId>.jsonl`（路径与既有 L/T 记录文件一致；PRSLOT1 容器承载；payload 与既有 L/T 记录内容逐字节一致）；L/T 槽的已发布 / 空槽 / 未提交中间态与核验次序、三时点、仲裁、失败重试沿用 R/C 槽既有句逐项适用；L/T 记录读取方按槽头 payloadLen 判定已发布、不按目录项创建判定 | 「空槽 = 总长 16 且 payloadLen=0。」之后追加 | "empty slot = total length 16 with payloadLen=0." 之后追加 |
| 4 | 「（L/T 槽取证映射）」：注入点 = L/T 槽预建点与各发布阶段；区分力门载荷取该记录类实测口径、两类载荷不得混算；机制令牌逐轮记录槽创建原语、flush 调用位置与次数、头提交写；变异臂必须拒绝「机制未执行的存活」兑现为证据；任一判据缺失即 `unresolved`；L/T 槽取证完成前 L/T 恒 unproven 拒绝维持（launch 回执段与终局发布段既有句不变） | 「（三判据本体与解锁边界沿用既有句，原文不动）。」之后追加 | "follow the existing sentences, unchanged)." 之后追加 |
| 5 | 记录类覆盖边界句：经本修订扩展后，C6 槽机制证据覆盖 R/C 槽记录类与 L/T（launch-intent、terminal-intent）槽记录类；不得由 R/C 证据外推 L/T，亦不得由 L/T 证据外推 R/C；launch-identity、terminal-closure 及其它记录类不在本覆盖范围；升级前置清单不将未覆盖记录类列入升级后拒绝取值 | 发布耐久升级段「（记录类覆盖边界：…）」整句替换 | Publication-durability "(record-class coverage boundary: ...)" 整句替换 |
| 6 | 附件 C 表头注记：本表对 L/T 槽逐切点适用（允许集不变）；L 槽轮、T 槽轮、R/C 槽轮各自独立复算，禁止跨记录类混算（不复制表体） | 「**§7 附件 C：C6 允许集表**」表头行末追加 | "**§7 Annex C: C6 allowed-set table**" 表头行末追加 |

## 3 第七处（A-1 一致性修正，主控执行时发现并披露）

- 发现：`docs/CONTRACTS.md:243`（EN `:237`）既有句「则该平台**仅 R/C 记录文件**的发布可见性以槽内头标志提交为准」与修订 1「R/C 与 L/T 记录采用槽容器」构成同一事实两处描述矛盾（同一口径写两处会漂移）。
- 修正（最小一致性）：CN「该平台**仅 R/C 记录文件**」→「该平台**R/C 与 L/T 记录文件**」；EN「**R/C record files only**」→「**R/C and L/T record files**」。语义仅随裁定 1（迁移范围 = L/T 两项）同步，无新增设计。
- 披露：本处为 ① 方案书「六处」清单遗漏的机械一致性修正；如审查链认为超出停点 1 裁定授权范围，可在审查意见中判不成立并由主控回退 + 停报用户（不自行扩展方案面）。

### 3.1 C6 定义句一致性修正（盲审 Medium 整改）

- 触发：盲审（`04-reviews/07-blind-review.md`）Medium =「同一规范段先把 C6 定义为 R/C、后句才扩到 L/T，定义层不闭环」；⑥ r1 的 P137-I1 与 ⑤ r1 的 R-3 同指该点（均 Low）。
- 修正（最小一致性）：CN「（C6 定义）C6 指每 requestId 的 R/C 记录文件作为槽文件在首次派发前预建：」→「（C6 定义）C6 指每 requestId 的 R/C 与 L/T（launch-intent、terminal-intent）记录文件作为槽文件在首次派发前预建：」；EN 同位镜像。语义仅随裁定 a.1（迁移范围 = L/T 两项）同步；同行改动，`numstat` 仍为 CN/EN 各 `+4/-4`。
- 披露：本处为盲审 Medium 的原位整改（属停点 1 裁定 a.1 的机械推论）；如 ⑦ 认为需回退，可按阻断流程停报用户。

### 3.2 覆盖边界句按记录类分别判定限定（⑦ r1 Medium R1-01 整改）

- 触发：⑦ r1（`FINAL REVIEW: FINDINGS`）Medium = 「C6 定义扩为 R/C 与 L/T 后，分层句『C6 取证完成前』可被读成整组（含 R/C）一并等待 L/T 取证，形成对已满足前置记录类的新增拒绝」。
- 修正（最小限定，仅改覆盖边界括注、不动分层守恒句）：`docs/CONTRACTS.md:245` 增加「C6 取证完成与是否解除拒绝按相关记录类分别判定——某一记录类未取证或未满足前置时仅该记录类保持拒绝，不因此对已满足前置的其它记录类新增拒绝」；EN 同位镜像。其余句逐字守恒；同行改动，`numstat` 仍为 CN/EN 各 `+4/-4`。
- 说明：本整改在 ⑦ r1 后按收窄复审流程执行（⑦ 配额 1+2，r1 后余 2 读；r2 收窄只核本整改 + R1-02…R1-05 处置）。

### 3.3 Neon 交叉 FINDINGS 整改（N-1…N-6）

- 触发：⑦ 交叉复核 `Gemini 4 Neon (copilot)` 返回 `CROSS-REVIEW: FINDINGS`（Medium 4 = N-1…N-4；Low 2 = N-5、N-6；原文 `04-reviews/07-cross-review-neon.md`）。
- 修正（均在已改的四行内，`numstat` 仍为 CN/EN 各 `+4/-4`）：
  - **N-1**：附件 C 表头括注扩为「R 槽、C 槽与 L/T 槽各自适用」，并新增单槽态映射句（`dispatched-unknown` 在 L/T 槽轮次 = 该单槽头已提交 / 单槽已发布态；`absent` = 该单槽未提交或空槽；不与 replay-store 级 R-only `unknown-block` 混同）。
  - **N-2**：Change 3 末句补激活前提限定「槽路径激活后……；未激活 store 与非 Windows 路径维持既有普通记录读取不变」。
  - **N-3**：接缝句补「激活槽路径时仅 L 与 T 记录走槽内头标志提交，launch-identity 与 terminal-closure 仍按普通 no-replace 发布、不迁入槽容器」；Change 3 补「生产构造器对 `terminals/` 适用与 `launches/` 同等的创建或确认、组件级 symlink/reparse 复检与缺失非空即 corruption 纪律」。
  - **N-4**：证据包内全部 `.md` 归一为 UTF-8 with BOM + LF、全部 `.json` 归一为 without BOM + LF（机械变换、无语义改动）。
  - **N-5**：Change 4 「按本句」改为「按前款（逐项取证）」、EN `measured caliber` 改 `measured payload size` 并补 `within one gate`、CN `unproven` 补反引号对齐。
  - **N-6**：Change 1 补溯源锚「（P137，2026-12-24，ADR-064）」；覆盖边界句补「R/C、L、T 三类互不外推，非槽路径观测不得折抵槽取证」。


### 3.4 r3 收窄复审整改（N-3 措辞限定、N-4 编码归一）

- 触发：⑦ r3（`RE-REVIEW: FINDINGS`，1+2 第 3 读）指出 N-3 措辞「仅 L 与 T 记录走槽内头标志提交」按字面排除了既有 R/C 槽；N-4 证据包 4 份文件编码违规（Neon/r2 原文与回执）。
- 修正：CN/EN 接缝句改为「在 launch/terminal 记录中仅 L 与 T 记录走槽内头标志提交（既有 R/C 槽行为不变）」；证据包全部 `.md` 归一为 UTF-8 with BOM + LF、`.json` 归一为 without BOM + LF。`numstat` 仍为 CN/EN 各 `+4/-4`。
- 状态：**已原位修正但未获 ⑦ 复核**（⑦ 1+2 三读用尽，命中停止条件 ⑤）⇒ 按停止条件停报用户，待用户裁定是否授权追加收窄复审；未进入 ⑧a。
## 4 守恒声明

未列出的既有句逐字守恒，包括但不限于：三要件本体句（(a)(b)(c)）、升级解锁边界既有句（除覆盖边界括注）、`unresolved` / `disproven` 按 `unproven` 行为执行句、禁止句式清单、B3b 分级结论句与前提 P′ 括注纪律（`C2` 引用必须带完整括注）、C6 仲裁协议 / 失败重试 / 关系与引用纪律 / 前置条件 / 平台等级分层 / 非 Windows 零影响句、launch 回执段与终局发布段的 unproven 拒绝句、附件 C 表体与规则句。

本修订只做契约层落地（机制裁决 + 允许集表适用性 + 三要件映射 + 覆盖边界句）；**不宣称任何等级升级或门解锁，不改门表，不改准则 v1.99，不改 schema / fixtures（157）**。

## 5 机械核验

- 已核对：六处 + A-1 + C6 定义句 + 按记录类分别判定限定 + Neon N-1…N-6 整改关键词在 CN/EN 两侧各出现恰 1 次；旧句（「仅 R/C 记录采用槽容器」「Only R/C records use the slot container」「仅 R/C 记录文件」「R/C record files only」等）清零。
- `git diff --numstat`：CN `+4/-4`、EN `+4/-4`（对称）。
- ③ G7-g 契约事实核对：原文 `03-verify/tester-report.md` / `04-reviews/03-tester-final-message.md` 逐字照录。按 §4.1 闭集，正式结论行以末行 `TEST: DONE` 为准（首行 `TEST: PASS WITH FINDINGS` 非闭集）；实质核验列 7 项 Low（F-1…F-7）。盲审原文无闭集结论行，按格式偏离如实登记；两者均不因此加轮（⑦ r1 R1-03 处置口径）。
  - F-5（EN 附件 C 注记缺句号）已在 ③ 后由主控按最小标点修正补齐（同句内、不改变 numstat/语义；EN 改后 SHA256 已更新）。
  - F-1（改动 4/5 为语义等价的压缩表述、与草案字面有差）登记为「草案压缩、语义等价」，交 ⑤⑥⑦ 复核。
  - F-2（C6 定义句未闭环）已由盲审 Medium 原位整改（§3.1）；F-3 / F-4 / F-6 / F-7（L/T 协议段激活条件括注、prebuild-set 字段形态、A-1 授权归属、同目录混存读取边界）均为 Low。处置：F-3 / F-4 / F-7 明确转为 P138 接线片输入（已在台账 P137 段的 P138 候选登记行载明）；F-6（A-1）已由 ⑦ r1 明确追认，不回写用户裁定原件；上述亦入报告「开放风险」。
- ⑦ r1 R1-02（⑥ 两轮 Section B 有 Low 而结论行写 `INDEPENDENT SCAN: PASS` = 格式偏离）：按 ⑦ 指示保留原文不改写、不擅自加轮；在报告围栏外登记「两次实派、两次格式偏离、⑥ 不宣告通过」，有效线索移交 ⑦ 闭环。
- ⑦ r1 R1-04（GLM batch2/3 的 `startedAt` 无精确时刻）：如实登记 8/10 精确可核、2/10 不可得；不补造时间戳。
- 后续 G1–G9、⑤⑥⑦ 审查记录见 `03-verify/`、`04-reviews/`、`05-gates/`。
