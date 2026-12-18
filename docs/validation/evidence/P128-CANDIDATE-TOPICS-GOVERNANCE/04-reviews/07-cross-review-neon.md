以下为切片 P128 `CANDIDATE-TOPICS-GOVERNANCE` 的 ⑦ 独立交叉复核结果（只读；未修改任何文件）。

### 发现清单

#### Medium（3 项）

1. **Medium｜`C.0bi` 块内的效力声明与「不复述」声明自相矛盾，且使 §3.2 所指「例举闭集」的规范效力悬空**
   - 位置：[docs/DELIVERY_DIRECTIVE.md:425](docs/DELIVERY_DIRECTIVE.md#L425)、[docs/DELIVERY_DIRECTIVE.md:2707](docs/DELIVERY_DIRECTIVE.md#L2707)、[docs/DELIVERY_DIRECTIVE.md:2718](docs/DELIVERY_DIRECTIVE.md#L2718)、[docs/DELIVERY_DIRECTIVE.md:2720-2729](docs/DELIVERY_DIRECTIVE.md#L2720-L2729)；英文镜像同位：[docs/DELIVERY_DIRECTIVE_EN.md:425](docs/DELIVERY_DIRECTIVE_EN.md#L425)、[docs/DELIVERY_DIRECTIVE_EN.md:2707](docs/DELIVERY_DIRECTIVE_EN.md#L2707)、[docs/DELIVERY_DIRECTIVE_EN.md:2718](docs/DELIVERY_DIRECTIVE_EN.md#L2718)、[docs/DELIVERY_DIRECTIVE_EN.md:2720-2729](docs/DELIVERY_DIRECTIVE_EN.md#L2720-L2729)。
   - 事实：全篇 60+ 个 `C.0*` 块中，唯有 `C.0bi` 内嵌了被准则正文 §3.2 引用的第二张运作表（`例举闭集见附录 C.0bi`）。但 `C.0bi` 块首仍挂无作用域限定的整块声明 `> **仅为留痕，无正文效力。**`（EN：`> **Record only; no normative force.**`），元信息表末行又声明 `本块只做指针；条款正文以准则 §3.2 为准，本块不复述`（EN：`this block is a pointer only; the clause text lives in directive §3.2 and is not restated here`）；紧接其后的 `:2720–2729` 既包含 §3.2 未列的具体处置口径（如 `stdout 结果可入报告（注明时点，§11.3 粘贴读数时点口径）`、`派单表机械读取脚本（§11.3）`、`判据本体变更另按 §6.3 与治理片纪律`），又在 `:2727` 与 `:2729` 两度复述 §3.2 的原样补丁与编排/附录 C 例外句。结果是整块「无正文效力」与 §3.2 引用「例举闭集」直接抵触，后续主控或审查方对例举闭集是否具约束力存在字面歧义。
   - 最小修复：保留例举闭集位于 `C.0bi`（遵守 [docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-stop1/02-stop1-ruling.md:5](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-stop1/02-stop1-ruling.md#L5)），在双语 `:2707` 与 `:2718` 明确拆分作用域——上表（切片留痕）仅为留痕、无正文效力；下表为 §3.2 引用的分类示例闭集附表（承接示例与分流，不独立增设规则语义），并消解 `:2718`「本块不复述」与 `:2729` 表注的字面抵触（保持双语六形状对称）。

2. **Medium｜§3.2 新条款将「三分类判定」挂接至 §1.7.3 三支，与 §3.2 自身硬边界发生轴线冲突**
   - 位置：[docs/DELIVERY_DIRECTIVE.md:425](docs/DELIVERY_DIRECTIVE.md#L425)、[docs/DELIVERY_DIRECTIVE_EN.md:425](docs/DELIVERY_DIRECTIVE_EN.md#L425)；对照 [docs/DELIVERY_DIRECTIVE.md:279](docs/DELIVERY_DIRECTIVE.md#L279) 与 [docs/DELIVERY_DIRECTIVE.md:420](docs/DELIVERY_DIRECTIVE.md#L420)。
   - 事实：[docs/DELIVERY_DIRECTIVE.md:425](docs/DELIVERY_DIRECTIVE.md#L425) 写 `判定按 §1.7.3 三支`（[docs/DELIVERY_DIRECTIVE_EN.md:425](docs/DELIVERY_DIRECTIVE_EN.md#L425) 更是直写 `Classification follows the three-branch test of §1.7.3`）。而 [§1.7.3](docs/DELIVERY_DIRECTIVE.md#L279) 三支区分的是「片内自主执行（错了要改**代码** ⇒ 属执行自由度）vs 升级用户裁决（错了要改契约/方向/范围/预算/授权 ⇒ 升级边界）」，**不是**「主控工具类 vs 派子代理（语义创作类/入库脚本类）」。反例：主控用临时脚本改写 Go 测试或编写 `tools/` 下入库脚本，若机械套用 §1.7.3 第一支「错了要改代码 ⇒ 属执行自由度」，即与 §3.2 同一句中的 ②/③（不得原创、走 ②）及 `:420`「不写生产代码、测试代码」直接矛盾。
   - 最小修复：在双语 `:425` 明确拆分两轴——「三类归属以上述『是否新增/改写产品语义』与『是否入库』口径判定；涉及是否需向用户升级裁决时按 §1.7.3 三支，边界模糊时按 §1.7.2 歧义项停下升级」。

3. **Medium｜`freedom-list.md` 仍将已被停点 1 否决的 `DEV_PLAN P1.9 P128 entry` 列为已批准自由度，构成 §1.7.3 回写冲突隐患**
   - 位置：[docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/freedom-list.md:6](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/freedom-list.md#L6)（另见 [L8](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/freedom-list.md#L8)、[L14-L15](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/freedom-list.md#L14-L15)、[L18](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/freedom-list.md#L18)）；对照 [docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-stop1/02-stop1-ruling.md:23](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-stop1/02-stop1-ruling.md#L23) 与 [docs/DELIVERY_DIRECTIVE.md:281](docs/DELIVERY_DIRECTIVE.md#L281)。
   - 事实：`F-2` 行仍写 `DEV_PLAN P1.9 P128 entry | doc sync (§13.1.18) | start-up message`（且 `F-4`/`F-10`/`F-11`/`F-14` 停留在停点 1 之前的条件态）。台账中的同类残留已在 ⑥ r1 被判 Medium 并于 r2 修正，但本件位于 ⑦ 规范输入包内；依 [§1.7.3](docs/DELIVERY_DIRECTIVE.md#L281) ⑧b 定稿须将该清单回写进验证报告且「二者内容必须一致」。若保持原状，⑧a/⑧b 要么把已被停点 1 否决的 `DEV_PLAN P1.9` 写入报告、与停点 1 裁定冲突，要么私自改写报告侧内容、破坏 §1.7.3 一致性。（磁盘核验确认 `docs/DEV_PLAN{,_EN}.md` 本身零改动。）
   - 最小修复：将 `F-2` 同步为「按停点 1 裁定及 §1.8.2/§11.2 不登记 `DEV_PLAN` P1.9，冲突入报告」（并将 `F-4`/`F-10`/`F-11`/`F-14` 同步至停点 1 锁定终态），重算 `MANIFEST.md` 与 `SHA256SUMS.txt`。

#### Low（4 项）

1. **Low｜`ob161-receipt-artifact-assessment.md` 的「当前审计时点」滞后于同包 `receipt-audit.txt`**
   - 位置：[docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/ob161-receipt-artifact-assessment.md:20-21](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/ob161-receipt-artifact-assessment.md#L20-L21) 与 [L23](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/03-eval/ob161-receipt-artifact-assessment.md#L23)；对照 [docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/05-gates/receipt-audit.txt:3-4](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/05-gates/receipt-audit.txt#L3-L4)。
   - 事实：评估文称「当前审计时点」P128 为 `10` 件 / `retryOf` 非空 `3` 件、三片合计 `64` / `32` 并指向 `05-gates/receipt-audit.txt` 当前读数；而 `receipt-audit.txt`（`03:15:28`）与 `06-dispatch-receipts/` 已含 ⑦ r3 回执，实为 `11` / `4`（三片合计 `65` / `33`）。因原文已明写「最终以 ⑧a 归档前重算为准」，定为 Low；⑧a 归档前须与最终 `receipt-audit.txt`（含本轮交叉复核及 ⑧a 回执）同步对齐。

2. **Low｜英文准则两处引用 §1.7.2 歧义项未逐字照录 `:268` 原文且混用 `execution latitude`**
   - 位置：[docs/DELIVERY_DIRECTIVE_EN.md:425](docs/DELIVERY_DIRECTIVE_EN.md#L425)、[docs/DELIVERY_DIRECTIVE_EN.md:2727](docs/DELIVERY_DIRECTIVE_EN.md#L2727)；对照 [docs/DELIVERY_DIRECTIVE_EN.md:268](docs/DELIVERY_DIRECTIVE_EN.md#L268)。
   - 事实：中文两处均逐字引用 [docs/DELIVERY_DIRECTIVE.md:268](docs/DELIVERY_DIRECTIVE.md#L268) 的 `判定“这是扩范围还是执行自由度”有歧义时`；英文 `:268` 原文为 `ambiguity in deciding "is this scope expansion or execution freedom"`，但 `:425` 与 `:2727` 改写为 `"when judging whether this is scope expansion or execution latitude is ambiguous"`。建议与 `:268` 逐字对齐并统一用 `execution freedom`。

3. **Low｜§3.2 新段与 `C.0bi` 表注括注既有编排工件例外时仅列 4/6 项且缺「等」字**
   - 位置：[docs/DELIVERY_DIRECTIVE.md:425](docs/DELIVERY_DIRECTIVE.md#L425)、[docs/DELIVERY_DIRECTIVE.md:2729](docs/DELIVERY_DIRECTIVE.md#L2729)；英文镜像同位：[docs/DELIVERY_DIRECTIVE_EN.md:425](docs/DELIVERY_DIRECTIVE_EN.md#L425)、[docs/DELIVERY_DIRECTIVE_EN.md:2729](docs/DELIVERY_DIRECTIVE_EN.md#L2729)；对照 [docs/DELIVERY_DIRECTIVE.md:422](docs/DELIVERY_DIRECTIVE.md#L422)。
   - 事实：`:422` 列举 6 类编排工件，`:425` 与 `:2729` 括注仅列 4 类（未含「异常与兜底记录」「台账与状态标记回写」）且未加 `等` / `etc.`。建议补 `等` / `, etc.` 以免被误读为缩窄 `:422`。

4. **Low｜`directive-revision-record.md` 的一处改写引文滞后于终稿**
   - 位置：[docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/directive-revision-record.md:33](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/directive-revision-record.md#L33)（另见 [L21](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/directive-revision-record.md#L21)）。
   - 事实：`:33` 记 EN OB-164 改写为 `actual charge in this slice = 496.4 credits`，而 r1 整改后 [docs/DELIVERY_DIRECTIVE_EN.md:1314](docs/DELIVERY_DIRECTIVE_EN.md#L1314) 实际文本为 `actual charge = 496.4 credits (source = user UI reading)`；`:21` 的 R-3 摘要亦未补写 r2 新增的补丁机械集成句（`:34` 尾条已提及）。改前/改后 SHA-256、字节数、六形状及 `directive-changes.diff` 均准确无误。

---

### 核对通过项（只读独立复算确认）

- **⑦ r1/r2 原有发现闭合核验**：
  - r1 全部 6 Medium + 3 Low 与 r2 全部 1 Medium + 2 Low 均已真实落地闭合（其中 OB-164 [docs/DELIVERY_DIRECTIVE.md:1314](docs/DELIVERY_DIRECTIVE.md#L1314) 已去除无依据的「不占 Copilot 预算」且单列 UI 单价与 496.4 credits；盲审 [docs/DELIVERY_DIRECTIVE.md:1331](docs/DELIVERY_DIRECTIVE.md#L1331) 经独立回查 P119–P127 各片报告/台账/起跑件确认 P120/P121/P123–P127 七次均为身份语义必抽、近四片 P124–P127 比例候选为 0、非必抽窗口 P119/P122/P128 第 3 片未满 4 ⇒ 不抽成立；① 额度例外 [docs/DELIVERY_DIRECTIVE.md:1346](docs/DELIVERY_DIRECTIVE.md#L1346) 为同类第 2 例且 §2.2 表外临时授权自 v1.72 起亦为第 2 例，均未达 §1.7.4 ⑤ 阈值 3；台账 [docs/t027/REMAINING_SLICES.md:3290](docs/t027/REMAINING_SLICES.md#L3290) 与 [docs/t027/REMAINING_SLICES_EN.md:3277](docs/t027/REMAINING_SLICES_EN.md#L3277) 已修正为主案 1 读 + 对照 1 读；`04-reviews/` 已补齐两份 ① 最终消息正文；原样落盘可追溯子代理补丁保留机械集成豁免；`flash-1214-1-5-comparison.md:26` 与 `step0-baseline.md:37-41` 均已闭合）。
- **双语对称与证据一致性**：
  - [docs/DELIVERY_DIRECTIVE.md](docs/DELIVERY_DIRECTIVE.md) 与 [docs/DELIVERY_DIRECTIVE_EN.md](docs/DELIVERY_DIRECTIVE_EN.md)：`numstat` 对称 `+33/-1`；六形状全等（2797 行、163 标题行号/层级序列 0 差异、`**` 6728、`|` 4852、空行 633、反引号 7720）；BOM+LF 合规；[directive-changes.diff](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/directive-changes.diff)（38,445 B）与 `git diff HEAD` 逐字节一致；[pre-change-sha256.txt](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/pre-change-sha256.txt) 与 [directive-revision-record.md](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/02-directive/directive-revision-record.md) 改前/改后 SHA-256 及字节数全数吻合。
  - [docs/t027/REMAINING_SLICES.md](docs/t027/REMAINING_SLICES.md) 与 [docs/t027/REMAINING_SLICES_EN.md](docs/t027/REMAINING_SLICES_EN.md)：`numstat` 对称 `+17/-0`，BOM+LF 合规，P128 段双语逐行对齐。
  - 证据包 [MANIFEST.md](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/MANIFEST.md) 与 [SHA256SUMS.txt](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/SHA256SUMS.txt)：44/44 载荷件路径、字节、SHA-256 及编码（`.md` BOM+LF，`.json`/`.txt`/`.diff` 无 BOM+LF）零违例；11 件 P128 回执 JSON（及 P126=22、P127=32）六键齐全，与 [receipt-audit.txt](docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/05-gates/receipt-audit.txt) 实算一致。
  - 内存只读复跑全部静态门禁判据（G1-a/b、G2、G3(a)/(b)、G4a、G4b `unknown=[]`、G5-a..d、G6-1..8、G7、G8-a..d、G9、R2.5，未写缓存）：`TOTAL_FAIL=0`。
- **范围边界**：`prfrail` 工作区仅含准则对、台账对 4 个已改文件及 P128 证据包目录；`sessbridge` 干净；白名单、门表、CONTRACTS、schemas/fixtures（157）、`tools/gates/**`、`DEV_PLAN{,_EN}.md`、历史报告/快照及生产代码均零改动；议题②③④未输出白名单结论。⑧a 报告尚未生成属流程时序，未计发现。

CROSS-REVIEW: FINDINGS
