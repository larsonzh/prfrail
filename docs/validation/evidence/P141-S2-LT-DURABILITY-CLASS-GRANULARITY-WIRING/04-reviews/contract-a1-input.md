# P141 门 A1 契约修订审查输入包（仅契约 diff）

- 阶段：门 A1（②a 之后、②b 接线之前）；仅审契约修订 diff，不涉任何代码。
- 裁定依据：`02-stop1/02-stop1-ruling.md`（用户 2026-12-26：b 采纳门控与串；d 采纳形态 A 单片内协议先行 + 分段子门；EN 锚点修正为磁盘原文 `postflight acceptance is out of scope for this protocol.`）。
- 方案书：`01-plan/01-proposal-r1.md` §8（修订草案全文 CN/EN）。
- 完整差异：`02-contract/contracts.diff`（4 hunk：CN 257 / 263；EN 251 / 257）。
- 修订记录：`02-contract/contract-revision-record.md`。
- 文件哈希（改后）：`docs/CONTRACTS.md` `157e03372671602acfa3b68e8361b6ff68bebd9c5c19d8ebb7c5fe070ce263d1`；`docs/CONTRACTS_EN.md` `c12d31f5c41e4ddba303088be57f157ff929630013eea2696e4fd1f5ca43892f`。

## 审查要点（门 A1 放行条件：三审无未闭合 Medium+）

1. 四处插入位与文本逐字正确：CN `:257` 行尾、CN `:263` 行尾、EN `:251` 行尾、EN `:257` 行尾（锚点句 `postflight acceptance is out of scope for this protocol.`）。
2. 既有文本逐字未变（尤其 P140 五名闭集句 CN `:245` / EN `:239`、R2 兜底句、附件 C 表头注记 CN `:310` / EN `:298`）；只允许行尾追加。
3. CN/EN 逐句等价、`+2/-2` numstat 对称、BOM+LF、无新增未知 CJK（G4b `unknown=[]`）。
4. 耦合契约语义：（launch 侧）`launch-intent` proven 允许发布并 spawn，不以 `launch-identity` 已证为前提，identity 独立门控恒拒、不联动、不宣称身份已证、失败路径不重发 intent/不盲目 relaunch；（terminal 侧）terminal-intent 与 terminal-closure 独立门控，publisher 三门与「不得记录无法闭合的结算」按记录类自身等级判定，terminal-intent proven 不解除 terminal-closure 拒绝、不允许结算无法闭合的终局。
5. 零其它文件改动：本阶段变更集仅 `docs/CONTRACTS.md` 与 `docs/CONTRACTS_EN.md`（另有本片登记文档与证据包，属登记/证据面，不在契约 diff 审查对象内）。
