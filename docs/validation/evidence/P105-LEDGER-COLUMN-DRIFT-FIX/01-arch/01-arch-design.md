# P105 `LEDGER-COLUMN-DRIFT-FIX` ① 方案书（修形设计）

> 角色：① 架构（只读）。底稿：`docs/validation/evidence/P104-STRATEGIC-READINESS/05-scan/table-cols.csv`；口径权威：`docs/validation/strategic-readiness.md` §2；修形先例：`docs/validation/gates-hygiene.md` §3.2（P100 DR-9）。本方案书只描述修形，不要求改 `tools/gates/**`、判据本体、schema、fixtures。

## 1. 结论与口径

**一句话结论**：把 P104 WP1 漂移清单中活文档部分逐条修形清零；冻结快照命中按 §11.1 一律不修，作为重扫唯一预期残留。

- **修形范围（活文档）**：CSV 可修集条数与文档数由 §2 合计行、§3 逐文件清单给出；修法按 P104 §2 权威口径（A 转义优先，C 归一兜底，B 本片不启用）。
- **排除集**：冻结快照命中（`docs/t027/CHECKLIST_v51{,_EN}`、`v52{,_EN}`、`v53{,_EN}`、`v56{,_EN}` 各一，`CHECKLIST_v63_EN` 七条，共 15 条）；`docs/validation/evidence/**`；`tmp/**`；`schemas/`。
- **实际可修**：直接改动 = 29 条命中行（RC-3 26 + RC-4 2 + RC-5 1）+ 12 条非命中行（RC-1 分隔行 8 + RC-2 块首短格行 2 + RC-2 切块空行 2，后者为删除）+ RC-5 拆行新增 1 行；连带零改动 = 56 条（RC-1 48 + RC-2 8）；冻结不修 = 15 条。
- **CSV `fixOption` 列**为启发式（在连带行上误标），清账以 RC 根因修法为准；已逐行核读，未发现行形状与 RC 归类矛盾（唯一行号偏移见 §6 F-1）。

## 2. RC 处置映射

| 组 | 根因 | 全量 | 冻结内 | 活文档 | 修法 | 验收方式 |
|---|---|---|---|---|---|---|
| RC-1 | 分隔行列数多于表头 ⇒ 块基准被分隔行取代，合规行连带报出 | 55 | 7 | 48 | C：只删分隔行多余的 1 个 `---` 单元格 | 连带 48 条零改动；重扫自然清零 |
| RC-2 | 空行切块致无分隔行、块首短格行成为基准 | 8 | 0 | 8 | C：删切块空行 + 块首短格行补齐至 3 格（双语同改） | 8 条零改动；重扫清零 |
| RC-3 | code span 内裸竖线切裂单元格 | 34 | 8 | 26 | A：裸竖线逐根转义为 `\|` | 逆变换后与改动前逐字节相等 |
| RC-4 | 数据行结构性多列（行末重复格） | 2 | 0 | 2 | C：删行末重复格 | 去管道与空白后逐字节相等 |
| RC-5 | 双竖线同行拼接两条记录 | 1 | 0 | 1 | C：双竖线处补换行拆回两行 | 同上 |
| 合计 | | 100 | 15 | 85 | | |

**9 vs 8 分隔行差异（显式）**：RC-1 根因下共有 9 条分隔行需要修，但活文档侧只有 **8 条**——`directive-carrier-adjust{,_EN}` 第 6、73 行（3 格→2 格）与 `gates-ci-perf{,_EN}` 第 10、20 行（4 格→3 格），各 CN+EN 共 8 条；第 9 条在冻结快照 `CHECKLIST_v63_EN:137`（3 格→2 格），按 §11.1 不修。因此**活文档侧实际改动分隔行数 = 8**，其连带清零面 = 48 条；第 9 条不修 ⇒ 其 7 条连带行成为重扫唯一残留组之一。

## 3. 逐文件修法计划

> 行号 = CSV 口径；`DELIVERY_DIRECTIVE{,_EN}` 因 P105 步骤 0 未提交登记在工作区整体 +1（本表已注明）；② 执行前须按 §7 第 1 项锚点重导行号。B 列修法均为启发式误标，不采用。

**RC-1（4 份，改 8 条分隔行）**

| 文件 | 命中行（CSV） | 修法（C） | 预期改动行 | 连带零改动行 |
|---|---|---|---|---|
| `docs/validation/directive-carrier-adjust.md` | 5,7–13,72,74–79 | 第 6、73 行各删一个分隔单元格（3 格 → 2 格） | 2 | 15 |
| `docs/validation/directive-carrier-adjust_EN.md` | 5,7–13,72,74–79 | 同上 | 2 | 15 |
| `docs/validation/gates-ci-perf.md` | 9,11–13,19,21–24 | 第 10、20 行各删一个分隔单元格（4 格 → 3 格） | 2 | 9 |
| `docs/validation/gates-ci-perf_EN.md` | 9,11–13,19,21–24 | 同上 | 2 | 9 |

**RC-2（2 份，各 2 处行级改动）**

| 文件 | 命中行（CSV） | 修法（C） | 预期改动行 | 连带零改动行 |
|---|---|---|---|---|
| `docs/DELIVERY_DIRECTIVE.md` | 1008–1011 | ① 删块首短格行上方的切块空行（工作区第 1007 行）；② 短格行（CSV 1007=块首，工作区 1008，即「整改完成后」行）在 `环**` 与 `（` 之间插入 ` \| `，2 格→3 格（症状 / 实测括注 / 处置） | 2（删 1 空行 + 改 1 行） | 4 |
| `docs/DELIVERY_DIRECTIVE_EN.md` | 1008–1011 | 同上；锚点 = `stage**` 与 `(measured` 之间插入 ` \| ` | 2 | 4 |

**RC-3（20 份文件，26 条；A 转义）**

| 文件 | 命中行（CSV） | 修法（A：逐根转义裸竖线） | 预期改动行 |
|---|---|---|---|
| `docs/RFC-proofrail-unattended-ai-engineering-product.md` | 1518,1519,1520 | 状态机 code span 内的竖线列表（`BASELINED\|FAILED\|CANCELLED` 一类）逐根转义 | 3 |
| `docs/t027/A6_PRE_ANALYSIS.md` | 28 | `terminals/terminal-intent\|closure` | 1 |
| `docs/t027/B3A_RIG_DESIGN.md` | 128,225,284 | 128：`prevHash \|\| 本记录` 双竖线逐根转义；225/284：`-Mode negative\|positive` | 3 |
| `docs/t027/B3B_DESIGN.md` | 224 | `{{.TestGoFiles}}\|{{.IgnoredGoFiles}}` | 1 |
| `docs/t027/REMAINING_SLICES.md` | 2664 | 「未转义竖线待转义」一句中 code span 内的裸竖线 | 1 |
| `docs/t027/REMAINING_SLICES_EN.md` | 2651 | 同上 | 1 |
| `docs/validation/directive-boundary-clarify.md` | 218 | 首格 `\`\|\`` → `\`\\\|\`` | 1 |
| `docs/validation/directive-boundary-clarify_EN.md` | 218 | 同上 | 1 |
| `docs/validation/directive-g9c.md` | 187 | 同上 | 1 |
| `docs/validation/directive-g9c_EN.md` | 187 | 同上 | 1 |
| `docs/validation/directive-gates-patch.md` | 218 | 同上 | 1 |
| `docs/validation/directive-gates-patch_EN.md` | 218 | 同上 | 1 |
| `docs/validation/ob-triage-assessment.md` | 69,70 | 69：`--scope=<index\|tree\|ci>`；70：`\`\|\` 4580` | 2 |
| `docs/validation/ob-triage-assessment_EN.md` | 69,70 | 同上 | 2 |
| `docs/validation/s0-spikes.md` | 30 | `O_CREATE\|O_EXCL` | 1 |
| `docs/validation/s0-spikes_EN.md` | 30 | 同上 | 1 |
| `docs/validation/strategic-review-2026-11-02.md` | 163 | `\`\|\` 289 / 289` | 1 |
| `docs/validation/strategic-review-2026-11-02_EN.md` | 163 | 同上 | 1 |
| `docs/DELIVERY_DIRECTIVE.md` | 1264（工作区 1265） | OB-138 行 code span `\`\| 完成记录 \| … \|\`` 内 3 根裸竖线 | 1 |
| `docs/DELIVERY_DIRECTIVE_EN.md` | 1264（工作区 1265） | 同上 | 1 |

**RC-4（2 份，各 1 条）**

| 文件 | 命中行（CSV） | 修法（C） | 预期改动行 |
|---|---|---|---|
| `docs/validation/agentrunner-prod-patch.md` | 26 | 删行末重复格 ` \| 执行自由度清单`（5 格→4 格；该文案与第 25 行末格重复） | 1 |
| `docs/validation/agentrunner-prod-patch_EN.md` | 26 | 删行末重复格 ` \| execution freedom list` | 1 |

**RC-5（1 份，1 条）**

| 文件 | 命中行（CSV） | 修法（C） | 预期改动行 |
|---|---|---|---|
| `docs/t027/A6_PILOT_LAUNCH.md` | 269 | `表内加"数据来源"列 \|\| M7` 处把 ` \|\| ` 替换为 ` \|` + LF + `\| `，拆回 M6/M7 两行（各 3 格） | 1 改 + 1 新增 |

清单覆盖 27 份活文档（RC-1 4 份 + RC-2 2 份 + RC-3 20 份 + RC-4 2 份 + RC-5 1 份；`DELIVERY_DIRECTIVE{,_EN}` 同时落在 RC-2 与 RC-3，去重后为 27 份），与底稿清单一致、无漏项。

## 4. 逐字保全规则

- **A（转义）**：允许字节 = 仅在命中行 code span 内的裸 `|` 前插入 `\`；行内其余字节（含分隔 `|`、空白、全部汉字与符号）零改动。禁止改措辞、动单元格边界。
- **C（归一）**：允许字节 = 分隔行删一个 `---` 单元格；插入/删除单个 ` | ` 单元格边界（P100 DR-9 先例：第 4 格置空形态）；删除表内切块空行；` || ` → ` |`+LF+`| ` 拆行。禁止改动任何单元格内文字。
- **B（改写措辞）**：本片最终映射不启用。
- **禁改集**：冻结快照命中文件（`CHECKLIST_v51`–`v56` CN+EN、`CHECKLIST_v63_EN`）任何字节；`docs/validation/evidence/**`、`tmp/**`、`schemas/`；连带 56 行；规则条文与判据本体；`tools/gates/**`。
- **抽查**：`git diff -U0` 的每处 diff 只含上述允许字节变化。A 行做逆变换（`\|`→`|`）后与 `git show HEAD:<path>` 同锚点行逐字节相等；C 行去管道与空白后与改动前逐字节相等（P100 口径）；RC-4 删格须先证明被删文案为同行内重复格。

## 5. 重扫验收口径

- **命令形态**（复用 P104 扫描件，只读磁盘）：`node docs/validation/evidence/P104-STRATEGIC-READINESS/05-scan/scan-table-cols.js --root docs --out tmp/P105-LEDGER-COLUMN-DRIFT-FIX/table-cols.csv --json tmp/P105-LEDGER-COLUMN-DRIFT-FIX/table-cols.json`。**禁用 `--selfcheck`**：该开关断言 OB-138 修复前的 4/7/+3 读数，修后必假红（§6 F-2）。
- **判定**：修形范围内漂移 = 0 等价于——重扫 CSV 的 `file` 列中，不属于冻结清单的行数 = 0；残留行集合 = 冻结 15 条（`CHECKLIST_v51`–`v56` CN+EN 各一 + `CHECKLIST_v63_EN` 136,138–143）。冻结件与排除集（`evidence/**`、`tmp/**`）由扫描件自身排除，不计入判定。
- **因果说明**：RC-1 的 55 条连带行由「块基准被分隔行取代」产生——8 条活文档分隔行修掉后，各块基准回归表头列数，48 条活连带行零改动自然消失；第 9 条分隔行（`CHECKLIST_v63_EN:137`）冻结 ⇒ 其 7 条连带行残留，是重扫唯一预期残留组。RC-2 的 8 条在块首短格行补齐后自然消失；RC-3/4/5 为行内缺陷，改后即消。⇒ 重扫残留 = 恰好 15 条冻结件，0 条活文档。

## 6. 风险与停止条件

设计层 **Medium+ 风险 = 0**。读盘核对发现如下（均为 Low，如实登记，判定依据随附）：

- **F-1 工作区行号偏移（读盘发现）**：工作区带 P105 步骤 0 未提交登记（v1.90/OB-154/P105 台账块，4 文件 `M`），使 `DELIVERY_DIRECTIVE{,_EN}` 全表较 CSV +1（§9.3 命中行 CSV 1008–1011 → 工作区 1009–1012、块首行 → 1008；OB-138 → 1265）；`REMAINING_SLICES{,_EN}` 插入位在命中行之后、无偏移。判定：② 禁止按 CSV 行号硬改，一律先跑 §7 第 1 项锚点重导。
- **F-2 `--selfcheck` 假红**：见 §5，验收禁用该开关。
- **F-3 准则由来注记过期**：DD §6.3 G1-a 由来段「已知既有例外（`A6_PILOT_LAUNCH.md:269`）」在本片修后失去前提。判定：该段为历史由来叙事，按 §11.1 不追溯改写、不动；闭合事实由本片报告登记。
- **F-4 RFC 归属（交停点 1 确认）**：`RFC-proofrail-...` 状态机表 3 行按底稿属活文档、执行 A 转义；该文件为兼容保留建议书，若用户裁定其属历史域，则改判排除、3 条不修（RC-3 相应递减）。
- **F-5 A 转义渲染变化**：A 修法使 code span 显示多出反斜杠（渲染可见），系 P104 权威口径与 P100 先例，非本片新增偏差；若停点 1 裁定某行改 B 措辞，仅替换该行修法。

**与准则冲突点**：无。全部修法满足 G1-a 第 2 条口径（剔除 `\|`；块基准 = 块内首个分隔行、无分隔行取块首行），改后行无 `||`（G1-a 第 1 条），不触碰任何判据本体与规则条文。
**命中的停止条件**：本片真实停点 = **停点 1**（① 之后交用户裁定 a–e）；未获裁定不进入 ②。本次 ① 无 Medium+ 发现，不构成追加停点。

## 7. 机械核对清单（② 后主控 / ③ 可执行）

1. **行号重导**：以锚点 grep（如 `整改完成后未重做前置`、`OB-138`、`|---` 分隔行）复算每处命中行当前行号，与 §3 表一致后再改。
2. **无 `||` 残留**：`git diff -U0 -- '*.md'` 的 `+` 行 grep `^\+\s*\|.*\|\|` 输出为空。
3. **A 行逆变换**：片内脚本对每 A 行 `\|`→`|` 后与 `git show HEAD:<path>` 同锚点行逐字节相等。
4. **C 行去管道空白**：新行去 `|` 与空白后与旧行去 `|` 与空白后逐字节相等（P100 DR-9 口径）；RC-4 先证重复格。
5. **连带零改动**：`git diff -U0` 中不出现 56 条连带行锚点（如 `② 提前清理`、`(a) §2.2 两行对调`、`.github/workflows/ci.yml`、`gofmt -l .`），断言命中 0。
6. **重扫**：§5 命令，残留 = 冻结 15 条、活文档 0 条；重扫 CSV 行数与 §2 合计口径一致。
7. **门禁**：`node tools/gates/gate.js --all --skip-base --scope=<index|tree|ci>` 三作用域 `TOTAL_FAIL=0`；`--selftest` 读数不变。
8. **双语镜像**：CN/EN 六形状（行数 / 标题 / `**` / `|` / 空行 / 反引号）修后全等；numstat 对称。
9. **编码门禁**：改动 `.md` 保持 UTF-8 BOM + LF。
10. **冻结件零改动**：`git diff -- docs/t027/CHECKLIST_v51*.md docs/t027/CHECKLIST_v52*.md docs/t027/CHECKLIST_v53*.md docs/t027/CHECKLIST_v56*.md docs/t027/CHECKLIST_v63_EN.md` 为空。
11. **临时件**：重扫输出仅落 `tmp/P105-LEDGER-COLUMN-DRIFT-FIX/`，不进入暂存集。

DESIGN: DONE