# P140 报告：S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT（L/T 记录类粒度/覆盖句协议修订 · 协议修订类 docs-only · 停于 ⑩ 报授权）

- 切片：`S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT`（P140；来源 = 台账 P139 段 P140 候选登记（2026-12-25 送达）+ v118 快照 §四/§六「下一项 = 待用户点名新方向」+ 用户 2026-12-25 点名）· 分级 `[SLICE]` · 协议修订类 docs-only · 规模 M · 中高风险（触契约语义——记录类粒度与覆盖边界；⑦ 深水轮）
- 日期：2026-12-26 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `886a206` · 准则 v1.99（未升版）· SELFTEST 849/849 · 步骤 0 三作用域 `TOTAL_FAIL=0`（index 0 / tree 0 / ci 2）
- 角色链：① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 读（单案不双打）· ② 不派（主控执行修订）· ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 1 次（G7-g）· ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 次（余 1）· ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` 1 次（额度 ≤3，余 2）· 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1 次（另计 +1）· ⑦ 主读 `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档 2 读（M 档 1+2，余 1）· ⑦ 交叉 `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 次（独立输入包）· ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM 批量辅助 `deep-reasoner` + `GLM-5.3-Flash (glm)` batch1 / batch2 / batch3 均实派 · 探针 0
- 边界：零生产代码、零解析器接线、零门表改动、零准则规则正文改动（v1.99）、零 schemas / fixtures（157）改动、零 `tools/gates/**` 判据本体改动、零冻结报告对/证据包改动；不宣称 S-G1 / S-G8 解锁、不宣称 Windows 平台等级升级；停于 ⑩ 报授权，未提交（仅 origin SSH、绝不 gitee）

> 全文口径总注：本报告全部结论为事实记录或用户裁定转录；行号锚仅作定位提示，以磁盘原文为准；L/T 仍恒 `unproven`（P139 结论维持），本片只完成契约层协议先行修订，不宣称任何等级升级或门解锁。

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 切片性质 | 协议修订类 docs-only（`[SLICE]`）；M 中高风险；CONTRACTS 两处修订（记录类覆盖边界句整体替换 + 附件 C 表头注记追加适用对象句）+ ⑦/Neon 整改；G1 粒度拆分五名闭集；零生产代码、零解析器接线 |
| 停点 1 | 用户 2026-12-26 真实裁定：G1 采纳（五名闭集 + C6 覆盖三名 + `launch-identity` / `terminal-closure` 独立门控、恒拒直至各自证据覆盖）+ 附件 C 表头注记扩展适用（不改表体、不新增附件）；G2 / G3a / G3b / G3c 否决；R1–R4、b、c、d、e 落地；ADR-066 已登记 |
| 契约修订 | CN/EN 各 `+2/-2` 对称；改后 SHA256 CN `0ae2baea5e58bedc8e88344947d65ef5508b57dd06769a9402156a8e2762b6ea`、EN `2e4f6ac2205f3f510a23470c76895b7bfe61b8d361b3e78be29d6215c8c424ad`；两处修订落于 CN `:245` / `:310`、EN `:239` / `:298`；守恒句逐字未改；零生产代码 |
| P139 结论 | 逐字不变：H-1-A 仅取证暂不接线、三要件满足、生产 L/T 恒 `unproven`、P135 提升腿阻断维持、`launch-identity` / `terminal-closure` 未覆盖；不宣称 S-G1 / S-G8 解锁、不宣称平台等级升级、门表零改动 |
| 审查链 | ③ 1 次（首行 `TEST: PASS WITH FINDINGS`、末行 `TEST: DONE`，Low 3，均闭合或记录）· ⑤ 1 次（`PRE-REVIEW: PASS`，Medium+ 0，Low 2、Info 2；确认裁定 b 覆盖成立）· ⑥ 1 次（`INDEPENDENT SCAN: PASS`，Low 2 同型，已闭合）· 盲审 1 次（`BLIND REVIEW: PASS`，0 发现）· ⑦ Sol 2 读（r1 `FINAL REVIEW: FINDINGS`，Medium 1 + Low 2 → r2 `RE-REVIEW: PASS`，Medium+ 0，全部闭合）· Neon 1 次（`CROSS-REVIEW: FINDINGS`，Medium 3 / Low 4 / Info 1，全部闭合或承 ⑨）· GLM batch1 PASS（G1-1 Low 记录态、G1-2 Info）· GLM batch2 MIRROR PASS（0 发现）· GLM batch3 FINDINGS（G3-1 Medium 编码，⑧b 修复闭合；G3-2 / G3-3 / G3-4 Info） |
| 门禁 | ⑨ 全量复验通过：`gofmt` / `go build ./...` / `go vet ./...` / `GOOS=linux go vet ./...` / `go test -count=1 ./...` 均 exit 0（15 包 `ok`）；npm contracts tests 4 / pass 4 / fail 0（fixtures 157 未改）；`SELFTEST: PASS 849/849`；tree / index / ci 三作用域 `TOTAL_FAIL=0`；G3(a) 对称、G4a OK、G4b `unknown=[]`、G6-4 PASS、G7-a…G7-g / G8-a / G8-b / G9 PASS；日志 `05-gates/` |
| 收口 | 停于 ⑩ 报授权，未提交（主提交 + §11.2 回填（如发生），仅 origin SSH、绝不 gitee）；⑧c 已清临时件闭集；报告对 / 台账 / DEV_PLAN / MANIFEST + SHA256SUMS 定稿；本轮未执行提交与推送 |
| 计量 | 探针 0；R = 0、D = 0；无额度例外；① 1/2 · ② 不派 · ③ 1 · ⑤ 1/2 · ⑥ 1/3 · 盲审 1（另计 +1）· ⑦ Sol 2/3 · ⑦ Neon 1 · GLM batch1 / batch2 / batch3 均实派 · ⑧ 实派（a / b） |

## 2 停点 1 裁定（用户 2026-12-26）

- 性质：用户真实裁定；转录 `docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/02-stop1/02-stop1-ruling.md`。
- 机制选型：G1 粒度拆分（记录类闭集五名：`request-completion` / `launch-intent` / `launch-identity` / `terminal-intent` / `terminal-closure`；C6 槽机制证据覆盖 = `request-completion`、`launch-intent`、`terminal-intent`；`launch-identity` 与 `terminal-closure` 独立门控、恒拒直至各自证据覆盖）+ 附件 C 表头注记扩展适用（不改表体、不新增附件）；G2 否决（补丁式映射、P141 仍须门控分离 = 二次修订）；G3a 否决（不消解 H-1）；G3b 否决（无 identity/closure 证据且推翻 P137 禁迁裁定）；G3c 否决（= G2 接线形态）。
- R1：解锁边界句维持守恒（本片不改）；spawn/identity 耦合 = P141 契约义务——⑧ 已在台账 P141 候选登记追加「P141 须契约化 launch-intent 允许 spawn 与 launch-identity 未证之间的耦合（identity 发布门独立、恒拒直至各自证据覆盖）」，并在报告 §8 登记为 P141 承接项；「经本修订扩展后」沿用现行措辞；R2 兜底句随修订落地且与 P139 结论逐字一致（生产 L/T 恒 `unproven`、P135 阻断维持）；R3 B7 两件钉住测试随 P141 改钉，本片零 diff；R4 ③ G7-g 逐锚核五名闭集与 CN/EN 逐句等价。
- b 采纳：守恒句逐字不动；「其发布门维持独立门控」句与现实现「同门控」的窗口由 R2 兜底句覆盖，⑤ 预审确认覆盖成立，报告 §8 记该句为 P141 实现义务；c 采纳：ADR-066 必登记（本片立项 + 停点 1 裁定 G1；② 升级条款如触发时并登记），其余按候选清单执行；d 确认（Windows 本机、不开 VM / 代理、探针 0）；e 确认（⑦ 锁定 Sol Max 深度档 M 档 1+2 + Neon Extra High 交叉 1 同环；② 默认不派 + 升级条款须 ADR-066；①⑤ 1+1；③ Flash ≥1；⑥ MAI ≤3；盲审必抽 1；GLM ×3 实派；全档不得加轮）。
- 登记：ADR-066 已落 `docs/ADR_REGISTER{,_EN}.md`（ADR max 65→66；含 G1 裁定、G2/G3a/G3b/G3c 否决理由、P141 launch/terminal 双侧耦合注记、② 临时升级条款截至本轮未触发）。

## 3 变更概要

### 3.1 契约对 `docs/CONTRACTS{,_EN}.md`

| 文件 | 改前 SHA256 | 改后 SHA256 | numstat |
|---|---|---|---|
| `docs/CONTRACTS.md` | `767a9468a91fa8a2ffb423345f345f5047b6a0d21c97b4fa07c78cf7df653190` | `0ae2baea5e58bedc8e88344947d65ef5508b57dd06769a9402156a8e2762b6ea` | `+2 / -2` |
| `docs/CONTRACTS_EN.md` | `4086c159fde65367558f34e8a84d0c7f20335655e0e178431a8d13cb1e96ad63` | `2e4f6ac2205f3f510a23470c76895b7bfe61b8d361b3e78be29d6215c8c424ad` | `+2 / -2` |

- 锚点镜像：CN `:245`（记录类覆盖边界句）与 `:310`（附件 C 表头注记）；EN `:239`（对应覆盖边界句）与 `:298`（附件 C 表头注记）；行号锚仅作定位提示，以磁盘原文为准。
- 修订 1（记录类覆盖边界句整体替换）：记录类闭集五名（`request-completion` / `launch-intent` / `launch-identity` / `terminal-intent` / `terminal-closure`）；C6 槽机制证据覆盖的记录类 = `request-completion`、`launch-intent`、`terminal-intent`；记录类互不外推、非槽路径观测不得折抵槽取证；按记录类分别判定；`launch-identity` / `terminal-closure` 以及未来经协议修订新增的其它记录类不在覆盖、须各自证据覆盖、其发布门维持独立门控、不受 L/T 槽证据联动；升级前置清单不将未覆盖记录类列入升级后拒绝取值；R2 兜底句：生产接线落地前解析器枚举与门控维持现状逐字不变，生产 L/T 恒 `unproven`。
- 修订 2（附件 C 表头注记追加适用对象句）：本表适用对象 = R/C 槽、`launch-intent` 槽（L 槽）与 `terminal-intent` 槽（T 槽）的发布门；`launch-identity` 与 `terminal-closure` 不适用本表（其门控维持独立、恒拒绝直至各自证据覆盖）；既有「本表对 L/T 槽逐切点适用（允许集不变）；L 槽轮、T 槽轮、R/C 槽轮各自独立复算，禁止跨记录类混算。」句逐字守恒；表体未改、未新增附件。
- ⑦/Neon 整改后定稿读数：`git diff --numstat` CN/EN 各 `+2 / -2`；改后 SHA256 与修订记录/差异件一致（CN `0ae2baea…`、EN `2e4f6ac2…`）；⑦ r2 整改时点 tree 预检 `changed=36`、`TOTAL_FAIL=0`、G4b `newCjk=513 unknown=[]`（过程读数，不替代 ⑨）；③ F-2、⑦ Sol r1 M-1 / L-1 / L-2、Neon N-1…N-7 均闭合，N-8 承 ⑨。
- 守恒句（零改动）：三要件本体句（(a)(b)(c)）、三态口径（`proven` / `disproven` / `unresolved`）、平台级 `unproven` 默认、升级解锁边界句（含「launch-intent 可发布并允许 spawn」段）、B3b 分级句、C6 既有句、launch 回执段与终局发布段既有句（含「identity 缺失表示 launch 身份未证」「无 terminal-intent 的 C 是孤儿」）、附件 C 表体与规则句、P139 结论既有句。
- 完整差异：`docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/02-contract/contracts.diff`。

### 3.2 文档同步与登记

- `docs/ADR_REGISTER{,_EN}.md`：ADR-066（P140 立项 + 停点 1 裁定 G1；明列五名 / C6 覆盖三名 / identity 与 closure 独立门控、恒拒直至各自证据覆盖；P141 launch/terminal 双侧耦合注记；② 临时升级条款截至本轮未触发；ADR max 65→66）。
- `docs/t027/REMAINING_SLICES{,_EN}.md`：P140 段（状态行、停点 1 裁定段）+ P141 接线片候选登记（launch 侧 spawn/identity 耦合 + terminal 侧对称耦合；不启动）；CN/EN 各 `+28 / -0`。
- `docs/DEV_PLAN{,_EN}.md`：P1.9 追加 P140 条目（停点 1 已裁定 G1、附件 C 不改表体、零生产代码、停于 ⑩ 报授权）；CN/EN 各 `+1 / -0`。
- 证据包 `docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/`：合计 51 件：步骤 0 件、方案书、停点 1 候选/裁定、契约修订记录/差异、③ 报告、审查件、`05-gates/` 复验日志 10 件、`06-glm/batch1.md`…`batch3.md`、`06-dispatch-receipts/` 回执 13 件、`MANIFEST.md` 与 `SHA256SUMS.txt`（⑧b 重建并校验）。
- 报告对 `docs/validation/p140-s2-lt-durability-class-granularity-contract{,_EN}.md`：⑧b 定稿；`tools/gates/cjk-newwords.txt` 未改（白名单 65 未扩；G4b `unknown=[]`）。

### 3.3 显式零改动清单

- 准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.99 未升版）；门表 `docs/validation/s1-exit{,_EN}.md`（不宣称 S-G1 / S-G8 解锁）。
- `schemas/` 与 fixtures（157，零改动）；`tools/gates/**` 判据本体；生产代码 `internal/**`（解析器接线另立 P141，本片零改动）。
- v118 及更早快照；P125–P139 报告对与证据包（冻结不追改；含 P136 rig 与 P139 证据）；B7 两件钉住测试 `internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go`、`internal/adapters/agent_runner_publication_durability_p136_windows_test.go`（零 diff）。
- README / INSTALLATION / OPERATIONS、`DOCUMENTATION_PLAN{,_EN}.md`、`S1_SUPPORT_MATRIX{,_EN}.md`、`S1_RELEASE_NOTES{,_EN}.md`、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT/`（工作集只读复用）。

## 4 执行流水线

- 步骤链：0 → ① 修订方案书 → 停点 1（用户裁定）→ ② 契约修订（主控执行、⑧ 把关）→ ③ 契约事实核对 → ④ → ⑤ 1+1 → ⑥ → 盲审 → ⑦（Sol Max 深度档 1+2 + Neon Extra High 交叉 1 同环）→ ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存不提交）。
- ② 默认不派（docs-only 先例）；② 临时升级条款仅当 ⑦ 复审额度用尽且残余问题缺口较大且裁定需派时触发，须 ADR-066 登记、不得作先例；截至本轮未触发。
- 环境：Windows 本机；docs-only；不开 Ubuntu VM、不开网络代理（`GOOS=linux go vet` 对向覆盖编译面，CI ubuntu 腿补真实测试）；探针 0；提升腿由用户执行，本片不代执行。
- 计量基线：R = 0、D = 0；探针 0；GLM batch1 / batch2 / batch3 均实派。

## 5 证据包与校验

- 证据根：`docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/`；合计 51 件，含 `00-briefing.md`、`input-list.md`、`freedom-list.md`、`00-step0/`（基线摘要与三作用域/SELFTEST 日志）、`01-plan/01-proposal-r1.md`、`02-stop1/`（候选与裁定）、`02-contract/`（修订记录与 `contracts.diff`）、`03-verify/tester-report.md`、`04-reviews/`（⑤⑥盲审⑦ Neon 与 r2 整改、输入包/差异）、`05-gates/`（⑨ 全量复验日志 10 件）、`06-dispatch-receipts/`（回执 13 件）、`06-glm/batch1.md`…`batch3.md`、`MANIFEST.md` 与 `SHA256SUMS.txt`。
- 输入包：`04-reviews/06-input-package.md`（⑥ 只读材料与主控落盘读数）与 `04-reviews/06-input-changes.diff`（8 个已跟踪文档完整差异）；全部输入只读，P136 / P139 冻结件未改。
- 报告对与证据包校验：⑧b 已重建并校验 `MANIFEST.md` 与 `SHA256SUMS.txt`（条目集合一致；G8-a / G8-b PASS）；`05-gates/` 由 ⑨ 全量复验生成。
- 回执：`06-dispatch-receipts/` 逐次落盘（OB-161 六字段 `role` / `model` / `stage` / `startedAt` / `reason` / `retryOf`）；合计 13 件，均含精确 `startedAt`；`06-glm-batch3.json` 与 `08-docs-b.json` 已落盘。

## 6 审查链

| 环节 | 载体 / 模型 | 轮次 | 结论 |
|---|---|---|---|
| ① 修订方案书 | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | 方案书完成（G1 推荐；五名闭集 / C6 覆盖三名 / 附件 C 扩展；三要件映射与修订草案全文） |
| ③ 契约事实核对 | `prfrail-tester` · `DeepSeek V4.1 Flash (deepseek)` | 1 | 正式结论 `TEST: DONE`（首行 `TEST: PASS WITH FINDINGS`）；实质 Low 3（F-1 / F-2 / F-3），Medium+ 0，均闭合或记录 |
| ⑤ 预审 | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | `PRE-REVIEW: PASS`；Medium+ 0；Low 2（L-1 / L-2）+ Info 2；确认裁定 b 覆盖成立（「其发布门维持独立门控」为 P141 实现义务） |
| ⑥ 独立扫描 | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: PASS`；Low 2（与 ③ F-2 / F-3 同型，已随整改闭合）；逐字转录见下 |
| 盲审 | `independent-reviewer` · `GPT-5.3-Codex (copilot)` 常规档 | 1 | `BLIND REVIEW: PASS`；0 发现（Critical / High / Medium / Low 均为无，Info 1 受控过渡态） |
| ⑦ 主读 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max 深度档 | 2 | r1 `FINAL REVIEW: FINDINGS`（Medium 1 M-1 + Low 2 L-1 / L-2）→ r2 `RE-REVIEW: PASS`（Medium+ 0；全部闭合，含 N-1…N-7 与 ③ F-2；N-8 承 ⑨） |
| ⑦ 交叉 | `independent-reviewer` · `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: FINDINGS`（Medium 3 N-1 / N-2 / N-3；Low 4 N-4…N-7；Info 1 N-8；全部闭合或承 ⑨） |
| GLM batch1 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | PASS；G1-1 Low（`01-proposal-r1.md` 无 `DESIGN: DONE` 尾行，记录态、不改 ① 原件）；G1-2 Info（⑨ 全量重跑） |
| GLM batch2 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | MIRROR PASS；0 发现（报告对 CN/EN 镜像与六形状、sixstage 围栏一致） |
| GLM batch3 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | FINDINGS；G3-1 Medium（`06-glm/batch1.md`、`batch2.md` 无 BOM + CRLF；⑧b 转码 BOM + LF 闭合）；G3-2 / G3-3 / G3-4 Info |
| ⑧ 文档 | `prfrail-documenter` · `DeepSeek V4.1 Flash (deepseek)` | 2 | ⑧a 报告对初稿；⑧b 定稿回填、台账 / DEV_PLAN 完成态同步与收尾 |

### ⑥ r1 逐字转录（sixstage 围栏，原文不改写）

```sixstage
## Section A

INDEPENDENT SCAN: PASS

## Section B

LOW | docs/CONTRACTS.md:245 ; docs/CONTRACTS_EN.md:239 | “不受 L/T 槽证据联动” / "never lifted by L/T slot evidence" | 后续修订统一成同一等价措辞。
LOW | docs/CONTRACTS.md:245 ; docs/CONTRACTS_EN.md:239 | “记录类闭集 = 五名”与“及其它记录类不在本覆盖范围” / "and other record classes" | 明确“其它”仅作未来兜底，或删除使闭集字面严格一致。

## Section C

1. G1 五名闭集逐字落地：docs/CONTRACTS.md:245、docs/CONTRACTS_EN.md:239 含同一闭集；C6 仅覆盖 `request-completion`、`launch-intent`、`terminal-intent`，`launch-identity` 与 `terminal-closure` 独立门控、恒拒。
2. 附件 C 表头仅追加适用对象：docs/CONTRACTS.md:310、docs/CONTRACTS_EN.md:298；表体及既有规则句未在差异中。
3. 守恒核对成立：只变两处，三要件、三态、解锁句、spawn 句、B3b、C6、launch 回执、终局发布及附件 C 表体均保留；P139 的生产 L/T `unproven`、P135 阻断和 identity/closure 未覆盖口径一致。
4. CN/EN numstat 对称：CONTRACTS 两侧均 `+2/-2`；台账、ADR、DEV_PLAN 的双语行数分别均对称。
5. 台账、ADR-066、DEV_PLAN 与 P141 值一致：docs/t027/REMAINING_SLICES.md:3650、docs/ADR_REGISTER.md:77、docs/DEV_PLAN.md:245 已载入停点裁定和 P141 待接线义务。
6. 越界核对：04-reviews/06-input-changes.diff 仅含 8 个文档；准则、门表、schemas/fixtures、tools/gates、internal、P136/P139 冻结证据与 B7 测试均无改动。
7. R2 能覆盖当前三值枚举和共享门控窗口：internal/adapters/agent_runner_replay_store.go:51、agent_runner_replay_store_launches.go:87、agent_runner_replay_store_terminals.go:86；P141 前恒拒、P141 后须拆粒度和分门控。

## Section D

- 删除 R2 兜底句：③ G7-g 的过渡一致性检查会红；P136/P134 的 launch、terminal、R/C 不外推断言不会红。
- 删除独立门控句：镜像等价和覆盖边界锚点会红；现有 B7 测试不会红，因为它们不要求五名枚举拆分。
- 删除 C6 前三名覆盖句：G7-g/逐锚检查会红；P134 正好只断言 R/C 证据入口仍会绿。
- 删除五名闭集句：逐锚闭集核验会红；现有三值解析器测试不会红。
- 删除附件 C identity/closure 注记：表头锚点核验会红；附件 C 表体和现有 C6 测试不会红。
- 删除 P141 候选义务：台账追溯/G7-g 会红；现有实现和测试不会红。
- 改写 P139 P135/生产 L/T 守恒结论：冻结报告对齐检查会红；现有 P134/P136 断言仍可能绿。

未覆盖不变量：identity/closure 各自证据、解析器实际拆成五名、独立门控落地、P141 B7 改钉及 spawn/identity 耦合的运行时行为。

## Section E

无法验证：P141 接线后的真实门控行为、未来 P141 测试和未来 CI；本扫描未运行门禁或测试，也未把现有报告读数当作亲执行证据。证据件数报告存在时点差异，不改变修改面结论。

以下任一成立会推翻 PASS：五名闭集或 C6 前三名落错、守恒句或表体被改、CN/EN 不等价、numstat 不对称、R2 或 P141义务缺失、受保护路径出现 diff、P139/P135结论被改。

未发现凭据、IP、用户名、主机名或 SSH 路径；输入中的本地工作区绝对路径不构成敏感项。

INDEPENDENT SCAN: PASS
```

## 7 发现与处置

| 编号 | 来源 | 级别 | 处置 |
|---|---|---|---|
| F-1 | ③ | Low | 状态滞后（台账/DEV_PLAN 仍写待裁定）；主控已同步状态行与 DEV_PLAN，⑤ 复核闭合 |
| F-2 | ③ | Low | EN `never lifted by` 较 CN「不受…联动」略窄；随 N-3/整改统一为 `are not coupled to L/T slot evidence`，⑦ r2 闭合 |
| F-3 | ③ | Low | 「记录类闭集」与「及其它记录类」张力；随 N-3 限定为「以及未来经协议修订新增的其它记录类」，⑦ r2 闭合 |
| L-1 | ⑤ | Low | 与 ③ F-2 同型（措辞粒度）；随 N-3/整改闭合 |
| L-2 | ⑤ | Low | 与 ③ F-3 同型（防御性措辞）；随 N-3 限定闭合 |
| I-1 | ⑤ | Info | G4b `changed=25` vs 23 差值为审查临时脚本；脚本已清，无需处置 |
| I-2 | ⑤ | Info | fixtures（157）为历史冻结口径；`schemas/` + `testdata/` 本片零 diff，无需处置 |
| ⑥-L1 | ⑥ | Low | 与 ③ F-2 同型；随 N-3/整改闭合 |
| ⑥-L2 | ⑥ | Low | 与 ③ F-3 同型；随 N-3 限定闭合 |
| M-1 | ⑦ Sol r1 | Medium | ADR-066 漏「直至各自证据覆盖」且用「前三个槽类」；已改为明列 C6 覆盖三名 + identity/closure 独立门控恒拒直至各自证据覆盖；r2 闭合 |
| L-1 | ⑦ Sol r1 | Low | 三处 EN 登记 `no table copy` 误译；已改为 `table body unchanged`；r2 闭合 |
| L-2 | ⑦ Sol r1 | Low | EN 登记将 ⑩ 提前写成已到达；已改为 `will stop at ⑩`；r2 闭合 |
| N-1 | ⑦ Neon | Medium | CONTRACTS_EN R2 兜底句 `parser enumeration and gating keep their current wording verbatim` 语义漂移；已改为 `resolver enumeration and gating keep their current implementation unchanged`；r2 闭合 |
| N-2 | ⑦ Neon | Medium | P141 契约义务漏 terminal 侧对称耦合；台账 P141 候选登记 CN/EN 追加 + ADR-066 补注 + 报告 §8 承接；r2 闭合 |
| N-3 | ⑦ Neon | Medium | 五名闭集与「及其它记录类」同句张力 + ownership/prebuild-set 误读风险；已最小限定为「以及未来经协议修订新增的其它记录类」；r2 闭合 |
| N-4 | ⑦ Neon | Low | CONTRACTS_EN 附件 C 注记适用对象倒置；已改为 `this table does not apply to`；r2 闭合 |
| N-5 | ⑦ Neon | Low | 三处 EN `no table copy` 同 Sol L-1；已修；r2 闭合 |
| N-6 | ⑦ Neon | Low | ADR-066 ② 条款重复且终态过早；已删重复句并改「截至本轮未触发」；r2 闭合 |
| N-7 | ⑦ Neon | Low | 修订记录行锚点漏 EN；已补 CN/EN 双侧锚点；r2 闭合 |
| N-8 | ⑦ Neon | Info | ⑥ 预检 `changed=26` 与证据件时点差；转 ⑨ 全量复跑并重建清单与校验和，报告不沿用中间读数；已随 ⑨ 复验闭合 |
| G1-1 | GLM batch1 | Low | `01-proposal-r1.md` 无 `DESIGN: DONE` 尾行；记录态，不改 ① 原件 |
| G1-2 | GLM batch1 | Info | ⑨ 全量重跑 + 重建清单与校验和；已随 ⑨ 复验闭合 |
| b-确认 | ⑤ | 确认 | 裁定 b 的「独立门控句 vs 现实现同门控」窗口由 R2 兜底句覆盖——⑤ 确认覆盖成立；报告 §8 记该句为 P141 实现义务 |
| G3-1 | GLM batch3 | Medium | `06-glm/batch1.md` / `batch2.md` 无 BOM + CRLF；⑧b 仅做编码归一（BOM + LF、内容逐字不变）并复核闭合 |
| G3-2 | GLM batch3 | Info | 报告 ⑧a 时点差（件数 / 回执 / GLM 口径 / artifacts 44 条）；⑧b 定稿统一刷新（§5 / §11 / §13 / §14）闭合 |
| G3-3 | GLM batch3 | Info | gofmt 日志含 `tmp/P135-S2-REAL-DISPATCH-PILOT/gen/main.go` 单条（P135 工作集只读复用；exit 0）；如实登记 |
| G3-4 | GLM batch3 | Info | sixstage 围栏与 `06-independent-scan-r1.md` 按 BOM 归一逐字节一致；无需处置 |

- 残余开放风险（交 P141 / 后续片）：`launch-identity` / `terminal-closure` 未覆盖、无各自证据；生产 L/T 恒 `unproven`；契约独立门控与现实现同门控的窗口由 R2 兜底句覆盖（P141 实现义务与 B7 改钉）；N-8 / G1-2 已随 ⑨ 复验闭合。

## 8 偏离 / 额度例外 / ⑨ 自检

1. 偏离：R = 0、D = 0（截至本稿无偏离与临时件违规）；技术性一致性修订（N-1…N-7、M-1、L-1、L-2、③ F-2）均逐处披露，交 ⑦ r2 复核闭合；无额度例外。
2. 额度例外：无；② 临时升级条款仅按预授权条件触发，截至本轮未触发，不记 ADR 例外。
3. ⑨ 自检：通过。tree / index / ci 三作用域 `TOTAL_FAIL=0`；`SELFTEST: PASS 849/849`；gofmt / go build ./... / go vet ./... / GOOS=linux go vet ./... / go test -count=1 ./... 均 exit 0（15 包 `ok`）；npm contracts tests 4 / pass 4 / fail 0（fixtures 157 未改）；G4b `unknown=[]`；报告对镜像 0 mismatch；证据包 `MANIFEST.md` / `SHA256SUMS.txt` 自洽（G8-a / G8-b PASS）；⑧c 清理后无残留。
4. P141 承接 a：`launch-intent` 允许 spawn 与 `launch-identity` 未证之间的耦合契约化（identity 发布门独立、恒拒直至各自证据覆盖）；P141 只登记、不启动。
5. P141 承接 b：`terminal-intent`（C6 覆盖）与 `terminal-closure`（独立门控、恒拒直至各自证据覆盖）在 `AgentRunnerTerminalPublisher`（pre-settlement 门、完整链无写重放门、不完整链恢复门、不得记录无法闭合的结算不变式）上的对称耦合契约化。
6. P141 承接 c：「其发布门维持独立门控」句为 P141 实现义务；其与现实现「同门控」的窗口由 R2 兜底句覆盖（⑤ 预审确认覆盖成立）。
7. P141 承接 d：B7 两件钉住测试（`internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go`、`internal/adapters/agent_runner_publication_durability_p136_windows_test.go`）随 P141 改钉；本片零 diff。
8. P79 型安全评审：不触发。本片为协议修订类 docs-only，零生产代码、零运行时行为、零权限 / ACL / 信任边界 / 秘密供给面改动，不触安全信任边界 ⇒ 不需 P79 型评审，不报停报。
9. P139 结论逐字不变：H-1-A 仅取证暂不接线、三要件满足、生产 L/T 恒 `unproven`、P135 提升腿维持阻断、`launch-identity` / `terminal-closure` 未覆盖；P139 报告对与证据包冻结未改。
10. 零生产代码声明：零 `internal/**` / 解析器改动；零准则（v1.99）/ 门表 / schemas / fixtures（157）/ `tools/gates/**` 改动；不宣称 S-G1 / S-G8 解锁、不宣称 Windows 平台等级升级。
11. 报告对自检：CN/EN 行数、每行反引号数 / 竖线数 / 加粗数与行首结构逐行一致；编码 UTF-8 with BOM + LF（由 ⑧a 自检，⑧b 定稿复核）。

## 9 门禁结果

| 项 | 判据 / 内容 | 读数（时点） |
|---|---|---|
| 本地验证 | `gofmt` / `go build ./...` / `go vet ./...` / `GOOS=linux go vet ./...` / `go test -count=1 ./...`（docs-only 仍全量执行） | 均 exit 0；15 包 `ok`（`internal/adapters` 296.979s）；日志 `05-gates/{gofmt,build,vet,vet-linux,test-default-all}-final.txt` |
| gofmt | 仓库 Go 文件空输出 | 仓库 Go 文件无输出（日志仅含 P135 工作集 `tmp/P135-S2-REAL-DISPATCH-PILOT/gen/main.go` 单条，非本片改动，exit 0）；日志 `05-gates/gofmt-final.txt` |
| go build | exit 0 | exit 0；日志 `05-gates/build-final.txt` |
| go vet | exit 0 | exit 0；日志 `05-gates/vet-final.txt` |
| linux vet | `GOOS=linux go vet ./...` exit 0（对向覆盖编译面） | `GOOS=linux go vet ./...` exit 0（对向覆盖编译面）；日志 `05-gates/vet-linux-final.txt` |
| go test | exit 0，全包 `ok` | exit 0；15 包 `ok`、6 包 `[no test files]`、FAIL 0；日志 `05-gates/test-default-all-final.txt` |
| npm contracts（157） | `node --test tools/contracts/contracts.test.js`（fixtures 157 未改） | tests 4 / pass 4 / fail 0；`fixtureCount` 157 未改（`schemas/` 与 `testdata/` 零 diff）；日志 `05-gates/contracts-final.txt` |
| gate selftest | `SELFTEST: PASS 849/849` 起（基线 849/849） | `SELFTEST: PASS 849/849`（基线 849/849）；日志 `05-gates/selftest-final.txt` |
| 步骤 0 基线 | 三作用域 `TOTAL_FAIL=0`（index 0 / tree 0 / ci 2） | 三作用域 `TOTAL_FAIL=0`（index changed=0 / tree changed=0 / ci changed=2，HEAD 干净 detached worktree）；日志 `00-step0/gate-baseline-{index,tree,ci}.txt` |
| tree 门禁 | 三作用域最终门禁（tree） | `TOTAL_FAIL=0`（changed=61）；G3(a) 对称、G4a OK、G4b `unknown=[]`、G6-4 PASS、G7-a…G7-g PASS、G8-a/G8-b PASS、G9 PASS；日志 `05-gates/gate-final-tree.txt` |
| index 门禁 | 三作用域最终门禁（index） | `TOTAL_FAIL=0`（changed=61，⑩ 前暂存态）；同项判据 PASS；日志 `05-gates/gate-final-index.txt` |
| ci 门禁 | 三作用域最终门禁（ci） | `TOTAL_FAIL=0`（changed=2，基线既有）；日志 `05-gates/gate-final-ci.txt`；CI 双腿读数于授权推送后回填（§12） |
| 双语六形状 / numstat / G4b | 报告对镜像；四对文档 numstat 对称；`G4b unknown=[]`；编码 BOM + LF | 报告对镜像 0 mismatch；四对跟踪文档 numstat 对称；`G4b unknown=[]`（白名单 65 未扩）；编码 BOM + LF |

- 注：表内读数为 ⑧b 按 ⑨ 复验日志（`05-gates/`）回填的定稿读数；中间时点读数（⑦ r2 整改 `changed=36`、`newCjk=513`）不替代最终验收；`gate-final-tree.txt` / `gate-final-index.txt` / `gate-final-ci.txt` 为 ⑩ 暂存态最终门禁读数。

## 10 ⑧c 收尾

- ⑧c 收尾已执行：`git worktree remove --force tmp/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/baseline-wt` + `git worktree prune`；`tmp/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/` 整目录清除；保留 `tmp/P135-S2-REAL-DISPATCH-PILOT/` 与 `tmp/gates-cache/`；清理后二次回读确认 tmp 顶层仅 `.gitkeep`、`gates-cache`、`P135-S2-REAL-DISPATCH-PILOT/`，`git worktree list` 仅主工作树。

## 11 计量

- 探针 0；R = 0、D = 0；无额度例外；环境：Windows 本机、无 VM、无代理、无提升腿。
- 审查额度：① 1/2（1+1，余 1）· ② 不派（主控执行修订；升级条款截至本轮未触发）· ③ 1 · ⑤ 1/2（r1 PASS，余 1）· ⑥ 1/3 · 盲审 1（另计 +1）· ⑦ Sol 2/3（M 档 1+2，余 1；r1 `FINAL REVIEW: FINDINGS` → r2 `RE-REVIEW: PASS`）· ⑦ Neon 1 · GLM batch1 / batch2 / batch3 均实派 · ⑧ 实派（a / b）。
- 派单回执：`06-dispatch-receipts/` 逐次落盘（OB-161 六字段；合计 13 件均含精确 `startedAt`；`06-glm-batch3.json` 与 `08-docs-b.json` 已落盘）。
- 提交授权：停于 ⑩ 报「2 commit + 2 push」同轮授权（主提交 + §11.2 回填（如发生），仅 origin SSH、绝不 gitee）；本片未执行提交与推送。

## 12 提交与 CI（§12 回填槽）

| 槽位 | 内容 |
|---|---|
| 提交 / 推送 | 用户同轮授权 2 commit + 2 push（主提交 + §11.2 回填）；主提交 push：`886a206..286ce37 main -> main`，仅 origin（SSH），绝不 gitee |
| 提交号 | `286ce37`（提交信息 `docs: P140 L/T record-class granularity and coverage boundary contract amendment (S2)`，暂存集 61 项）；§11.2 回填提交：`docs: P140 closeout backfill CI evidence (§11.2)`（docs-only，hash 与回填 CI run 见 ⑩ 终态回执） |
| CI run 号 | `51845424351`（head `286ce37`，https://github.com/larsonzh/prfrail/actions/runs/51845424351） |
| CI 结论 | **success**：Go ubuntu-latest / Go windows-latest 双腿 success（Candidate build / Candidate probe / Bootstrap and release evidence 三腿 skipped 属预期）；两腿 `GATE REPORT scope=ci changed=61`、`TOTAL_FAIL=0`；两腿 `SELFTEST: PASS 849/849`；包级 `ok` 证据：ubuntu `internal/adapters 15.780s`、windows `internal/adapters 105.111s`；ubuntu **Race 腿** success（6 包 `ok`：adapters 106.890s / chain 2.496s / console 28.206s / gates 4.351s / guard 4.939s / tickets 5.723s）；windows Race 与 Contract fixtures 腿 skipped 属预期 |
| §11.2 回填 | docs-only 回填提交（提交信息 `docs: P140 closeout backfill CI evidence (§11.2)`），仅 origin；回填提交 CI 只作观察记录、不再新增提交 |
| §11.2 回写核对 | 报告对：已回写（§12 表全量填实）；台账 P140 段：已补注（主提交 hash + CI run + 双腿读数）；DEV_PLAN：不适用；ADR：不适用 |

## 13 派单记录（五列）

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 修订方案书 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | 方案书完成（G1 推荐） | `06-dispatch-receipts/01-design.json` |
| ② 契约修订 | 主控（不派） | `DeepSeek V4.1 Flash (deepseek)` | CONTRACTS 两处修订 + 登记同步按裁定执行；② 升级条款未触发 | — |
| ③ 契约事实核对 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE`（首行 `TEST: PASS WITH FINDINGS`；Low 3） | `06-dispatch-receipts/03-verify-r1.json` |
| ⑤ 预审 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS`（Medium+ 0；Low 2 / Info 2） | `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑥ 独立扫描 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS`（Low 2） | `06-dispatch-receipts/06-independent-scan-r1.json` |
| 盲审 | independent-reviewer | `GPT-5.3-Codex (copilot)` 常规档 | `BLIND REVIEW: PASS`（0 发现） | `06-dispatch-receipts/07-blind-review.json` |
| ⑦ 主读 r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `FINAL REVIEW: FINDINGS`（Medium 1 + Low 2） | `06-dispatch-receipts/07-final-review-sol-r1.json` |
| ⑦ 主读 r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max 深度档 | `RE-REVIEW: PASS`（Medium+ 0；全部闭合） | `06-dispatch-receipts/07-re-review-sol-r2.json` |
| ⑦ 交叉 | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS`（Medium 3 / Low 4 / Info 1；闭合或承 ⑨） | `06-dispatch-receipts/07-cross-review-neon.json` |
| GLM batch1 | deep-reasoner | `GLM-5.3-Flash (glm)` | PASS；G1-1 Low（记录态，不改 ① 原件）/ G1-2 Info | `06-dispatch-receipts/06-glm-batch1.json` |
| GLM batch2 | deep-reasoner | `GLM-5.3-Flash (glm)` | MIRROR PASS（0 发现） | `06-dispatch-receipts/06-glm-batch2.json` |
| GLM batch3 | deep-reasoner | `GLM-5.3-Flash (glm)` | FINDINGS（G3-1 Medium 编码已修；G3-2 / G3-3 / G3-4 Info） | `06-dispatch-receipts/06-glm-batch3.json` |
| ⑧ 文档 | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧a 报告对初稿（本对）；⑧b 定稿回填、台账 / DEV_PLAN 完成态同步 | `06-dispatch-receipts/08-docs-a.json` / `06-dispatch-receipts/08-docs-b.json` |

> ⑩ 回执机械读取 transcript 并附 stdout 原文；本片停于 ⑩ 报授权（2 commit + 2 push 同轮授权：主提交 + §11.2 回填（如发生），仅 origin SSH，绝不 gitee）。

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
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/00-briefing.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/00-step0/baseline-summary.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/00-step0/gate-baseline-ci.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/02-contract/contract-revision-record.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/02-contract/contracts.diff	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/03-verify/tester-report.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/06-input-changes.diff	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/06-input-package.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/07-r2-remediation.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/04-reviews/07-re-review-sol-r2.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/build-final.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/contracts-final.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/gofmt-final.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/selftest-final.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/test-default-all-final.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/vet-final.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/05-gates/vet-linux-final.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/03-verify-r1.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/07-re-review-sol-r2.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-glm/batch1.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-glm/batch2.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/06-glm/batch3.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/MANIFEST.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/SHA256SUMS.txt	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/freedom-list.md	repo
docs/validation/evidence/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/input-list.md	repo
docs/validation/p140-s2-lt-durability-class-granularity-contract.md	repo
docs/validation/p140-s2-lt-durability-class-granularity-contract_EN.md	repo
```

> 本稿为 ⑧b 定稿；artifacts 合计 61 条（8 件跟踪文档对 + 报告对 2 件 + 证据包 51 件），由主控按最终清单机械重写；本轮未执行提交与推送。
