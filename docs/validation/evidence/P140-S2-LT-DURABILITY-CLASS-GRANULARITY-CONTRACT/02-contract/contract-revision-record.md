# P140 契约修订记录（`docs/CONTRACTS{,_EN}.md`）

- 切片：`S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT`（P140）· 日期：2026-12-26 · 性质：协议修订类 docs-only
- 依据：用户停点 1 裁定（`02-stop1/02-stop1-ruling.md`，G1）+ ① 方案书 `01-plan/01-proposal-r1.md` 第六章 / 第七章草案
- 修订对象：`docs/CONTRACTS.md` 与 `docs/CONTRACTS_EN.md`；锚点以原文首句/尾句定位

## 1 文件级读数

| 文件 | 改前 SHA256 | 改后 SHA256 | numstat |
|---|---|---|---|
| `docs/CONTRACTS.md` | `767a9468a91fa8a2ffb423345f345f5047b6a0d21c97b4fa07c78cf7df653190` | `0ae2baea5e58bedc8e88344947d65ef5508b57dd06769a9402156a8e2762b6ea` | `+2 / -2` |
| `docs/CONTRACTS_EN.md` | `4086c159fde65367558f34e8a84d0c7f20335655e0e178431a8d13cb1e96ad63` | `2e4f6ac2205f3f510a23470c76895b7bfe61b8d361b3e78be29d6215c8c424ad` | `+2 / -2` |

- 完整差异：`02-contract/contracts.diff`（`git diff HEAD` 无损生成）。
- 编码：UTF-8 with BOM + LF（两文件均通过 G4a）。
- 行级锚点：CN `:245`（记录类覆盖边界句）与 `:310`（附件 C 表头注记）；EN `:239`（对应覆盖边界句）与 `:298`（附件 C 表头注记）。（仅定位提示，以原文锚点为准）
- 哈希口径：上表「改后 SHA256」为 ⑦ r1 / Neon 整改后的定稿读数；初版改后 SHA256 为 CN `28a31bd4…` / EN `f1777697…`，整改内容见 §5。

## 2 两处修订（照 ① 方案书第六章 / 第七章草案 + 停点 1 裁定执行）

| 编号 | 改动要点 | CN 锚点 | EN 锚点 |
|---|---|---|---|
| 1 | 记录类覆盖边界句（括号内容整体替换）：记录类闭集五名（`request-completion` / `launch-intent` / `launch-identity` / `terminal-intent` / `terminal-closure`）；C6 槽机制证据覆盖的记录类 = `request-completion`、`launch-intent`、`terminal-intent`；记录类互不外推 + 非槽路径观测不得折抵槽取证；按记录类分别判定；`launch-identity` / `terminal-closure` 不在覆盖、须各自证据、其发布门维持独立门控、不受 L/T 槽证据联动；升级前置清单不将未覆盖记录类列入升级后拒绝取值；R2 兜底句：生产接线落地前解析器枚举与门控维持现状逐字不变，生产 L/T 恒 `unproven` | 发布耐久升级段「（记录类覆盖边界：…升级前置清单不将未覆盖记录类列入升级后拒绝取值）」整体替换 | Publication-durability "(record-class coverage boundary: ...)" whole replacement |
| 2 | 附件 C 表头注记追加适用对象句：本表适用对象 = R/C 槽、`launch-intent` 槽（L 槽）与 `terminal-intent` 槽（T 槽）的发布门；`launch-identity` 与 `terminal-closure` 不适用本表（其门控维持独立、恒拒绝直至各自证据覆盖）；既有「本表对 L/T 槽逐切点适用（允许集不变）；L 槽轮、T 槽轮、R/C 槽轮各自独立复算，禁止跨记录类混算。」句逐字守恒 | 「禁止跨记录类混算。」之后追加 | "cross-record-class mixing is forbidden." 之后追加 |

## 3 守恒声明

未列出既有句逐字守恒，包括但不限于：三要件本体句（(a)(b)(c)）、三态口径（`proven` / `disproven` / `unresolved`）、平台级 `unproven` 默认、升级解锁边界句（含「launch-intent 可发布并允许 spawn」段——停点 1 裁定 R1 守恒）、B3b 分级句、C6 段既有句（接缝范围 / 预建生命周期 / 槽容器格式 / 激活语义 / A7 偏离 / prebuild-set 降级句）、launch 回执段与终局发布段既有句（含「identity 缺失表示 launch 身份未证」「无 terminal-intent 的 C 是孤儿」）、附件 C 表体与规则句；P139 结论既有句（H-1-A、三要件满足、生产 L/T 恒 `unproven`、P135 阻断维持、identity/closure 未覆盖）。

本修订只做契约层落地（记录类粒度五名 + 附件 C 表头注记 + 覆盖边界句）；不宣称任何等级升级或门解锁，不改门表，不改准则 v1.99，不改 schema / fixtures（157），零生产代码、零解析器改动。

## 4 机械核验（② 执行时点；后续审查整改以追加节登记）

- 已核对：新覆盖边界句全句与附件 C 新句在 CN/EN 两侧各出现恰 1 次；旧括注（「经本修订扩展后，C6 槽机制证据覆盖 R/C 槽记录类与 L/T（launch-intent、terminal-intent）槽记录类」）已清零。
- `git diff --numstat`：CN `+2/-2`、EN `+2/-2`（对称）。
- 停点 1 连带项登记：R1 P141 候选登记追加 + 报告 §8 承接项（⑧ 落地）；R2 兜底句与 P139 结论一致性待 ③⑤⑥⑦ 核；R3 B7 钉住测试零 diff；R4 ③ G7-g 逐锚核。
- 后续 ③ / ⑤ / ⑥ / 盲审 / ⑦ 记录见 `03-verify/`、`04-reviews/`、`05-gates/`。

## 5 审查整改（⑦ r1 Sol / Neon 交叉 / ③ F-2）

- ⑦ r1 Sol（`FINAL REVIEW: FINDINGS`，Medium 1 / Low 2）：
  - **M-1**（ADR-066 把「独立门控」写成无条件恒拒、且用「前三个槽类」表意）：ADR-066 CN/EN 改为明列 C6 覆盖三名（`request-completion`、`launch-intent`、`terminal-intent`），并补「`launch-identity` 与 `terminal-closure` 独立门控、恒拒直至各自证据覆盖」；含 ADR 内 P141 承接项补 terminal 侧对称耦合注记。
  - **L-1** 与 Neon **N-5**（三处 EN 登记 `no table copy` 误译）：ADR_EN / DEV_PLAN_EN / REMAINING_SLICES_EN 的 P140 措辞统一为 `table body unchanged`；历史 P137 / ADR-064 既有文本不改。
  - **L-2**（EN 提前把 ⑩ 写成已到达）：REMAINING_SLICES_EN 状态行与 DEV_PLAN_EN P140 行的 `stopped at ⑩` 改为 `will stop at ⑩`。
- ⑦ 交叉 Neon（`CROSS-REVIEW: FINDINGS`，Medium 3 / Low 4 / Info 1）：
  - **N-1**（CONTRACTS_EN R2 兜底句 `parser enumeration and gating keep their current wording verbatim` 与 CN 不等价）：改为 `the resolver enumeration and gating keep their current implementation unchanged`。
  - **N-2**（P141 契约义务漏 terminal 侧对称耦合）：台账 P141 候选登记 CN/EN 追加「P141 亦须契约化 terminal-intent（C6 覆盖）与 terminal-closure（独立门控、恒拒直至各自证据覆盖）在 AgentRunnerTerminalPublisher（pre-settlement 门、完整链无写重放门、不完整链恢复门，及不得记录无法闭合的结算不变式）上的耦合」；ADR-066 补注；报告 §8 登记为 P141 承接项。
  - **N-3**（五名闭集与「及其它记录类」同句张力 + owner/prebuild-set 误读风险）：CONTRACTS CN/EN 最小限定为「`launch-identity`、`terminal-closure` 以及未来经协议修订新增的其它记录类」/ "`launch-identity`, `terminal-closure` and any other record class added by future protocol amendment"。
  - **N-4**（CONTRACTS_EN 附件 C 注记主宾倒置）：改为 `this table does not apply to `launch-identity` or `terminal-closure` (…)`。
  - **N-6**（ADR-066 ② 未触发句重复且终态过早）：删除第二列重复句，第四列改「截至本轮未触发 / not triggered as of this round」。
  - **N-7**（修订记录行锚点漏 EN）：§1 已补 CN/EN 双侧行锚点。
  - **N-8**（Info：⑥ 预检 `changed=26` 与证据件时点差）：⑨ 全量重跑三作用域门禁并重建 MANIFEST/SHA256SUMS，报告不沿用 ⑥ 预检读数。
- ③ **F-2**（EN `never lifted by` 较 CN「不受…联动」略窄）：同句改为 `are not coupled to L/T slot evidence`，与 CN 等价。
- 整改后 numstat 维持 CN/EN 各 `+2/-2`（改动行号仍为 CN `:245`/`:310`、EN `:239`/`:298`）；本文件 §1 的改后 SHA256 与 `contracts.diff` 已按整改后磁盘内容重算。整改待 ⑦ r2 复审。
