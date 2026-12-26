# P141 ②a 契约修订记录（耦合契约小额修订 · 协议先行）

- 裁定依据：`02-stop1/02-stop1-ruling.md`（用户 2026-12-26 真实裁定：a–e 全采；d = 形态 A 单片内协议先行 + 分段子门；b = EN 锚点按磁盘原文修正为 `postflight acceptance is out of scope for this protocol.`）。
- 修订依据草案：`01-plan/01-proposal-r1.md` §8（修订草案全文 CN/EN）。
- 修订执行：②a `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)`（回执 `06-dispatch-receipts/02a-contract.json`）。
- 输入快照（改前）：`docs/CONTRACTS.md` SHA256 `0ae2baea5e58bedc8e88344947d65ef5508b57dd06769a9402156a8e2762b6ea`；`docs/CONTRACTS_EN.md` SHA256 `2e4f6ac2205f3f510a23470c76895b7bfe61b8d361b3e78be29d6215c8c424ad`（与 P140 改后哈希一致）。

## 1 修改面与 numstat

| 文件 | 改前 SHA256 | 改后 SHA256 | numstat | 改动锚点 |
|---|---|---|---|---|
| `docs/CONTRACTS.md` | `0ae2baea…` | `157e03372671602acfa3b68e8361b6ff68bebd9c5c19d8ebb7c5fe070ce263d1` | `+2 / -2` | 第 257 行（launch 回执段行尾追加）；第 263 行（终局发布段行尾追加） |
| `docs/CONTRACTS_EN.md` | `2e4f6ac2…` | `c12d31f5c41e4ddba303088be57f157ff929630013eea2696e4fd1f5ca43892f` | `+2 / -2` | 第 251 行（launch receipt 段行尾追加）；第 257 行（terminal publication 段行尾追加，锚点句 `postflight acceptance is out of scope for this protocol.`） |

- 完整差异：`02-contract/contracts.diff`（4 hunk：CN `:257` / `:263`；EN `:251` / `:257`）。
- 编码：两文件均为 UTF-8 with BOM + LF（BOM=1、双 BOM=0、CR=0）；既有内容逐字未动（仅行尾追加）。

## 2 追加文本摘要

- **CN 追加 1（launch 侧，:257 行尾）**：按记录类分别生效：`launch-intent` proven 仅解除该记录类 pre-write 拒绝并可发布与允许 spawn；`launch-identity` 独立门控、在各自证据覆盖前恒拒，不因 launch-intent proven 联动、不宣称身份已证；spawn 后 identity 发布失败路径维持既有回收纪律（停止并回收、不重发 intent、不盲目 relaunch），身份未证缺口如实记录。
- **CN 追加 2（terminal 侧，:263 行尾）**：按记录类分别生效：`terminal-intent` proven 仅解除该记录类 pre-write 拒绝；`terminal-closure` 独立门控、在各自证据覆盖前恒拒；`AgentRunnerTerminalPublisher` 三道门（pre-settlement、完整链无写重放、不完整链恢复）与「不得记录无法闭合的结算」不变式按各记录类自身等级判定——结算前任一待写记录类或 R/C 未证即按相应拒绝执行，terminal-intent proven 不解除 terminal-closure 拒绝、不允许结算无法闭合的终局。
- **EN 追加 1 / 追加 2**：与 CN 逐句等价（launch 侧 1 句拆合语义；terminal 侧 2 句；锚点句按磁盘原文 `postflight acceptance is out of scope for this protocol.`）。

## 3 守恒核对（协议先行硬边界）

- P140 五名闭集句（CN `:245` / EN `:239`）：整行 SHA256 改前=改后一致（CN `02153100edcace0a1865643c5ffb1953a44ad825172ade13bb59bee8d1f772d7`；EN `21ec3586c743b239bfaeeb4b683ad6fa27ce47270db5c1ee402a3df0f507705d`）。
- R2 兜底句「生产接线落地前，解析器枚举与门控维持现状逐字不变，生产 L/T 恒 `unproven`」：随五名闭集句所在行逐字未动（其时间条件因本片接线自然到期，不改措辞）。
- 附件 C 表头注记（CN `:310` / EN `:298`）：未改。
- 零其它文件改动（②a 仅 2 个 CONTRACTS 文件；无代码改动、无判据改动）。

## 4 门 A1 三审结果与 Low F-1 闭合（主控登记）

- ③ 契约事实核对（`prfrail-tester` + Flash）：`TEST: PASS WITH FINDINGS` → 末行 `TEST: DONE`；Medium+ 0；Low F-1（落盘文本相对 §8 草案少「本节」/「of this section」；CN/EN 对称、括号内纪律要素逐字保留、语义不变）。
- ⑤ 预审 r1（`deep-reasoner` + V4 Pro）：`PRE-REVIEW: PASS WITH FIXES`；Medium+ 0；Low F-⑤1 与 ③ F-1 同型；Info 3 条（指代链/命名不变式/EN 无 dispatch's 均无实质风险）。
- ⑥ 独立扫描 r1（`independent-reviewer` + MAI Code 2 Flash）：`INDEPENDENT SCAN: FINDINGS`；唯一发现为同型 Low，正文确认不阻断门 A1 Medium+ 条件；变更集与守恒核验 PASS。
- **门 A1 放行判定**：三审 Medium+ 均 0、未触发停报；Low F-1 由主控裁定**接受落盘文本**（保留「既有回收纪律」/「keeps the existing reclaim discipline」：避免对 CONTRACTS 该节不存在的「本节回收纪律」作不实段内指代；语义与 §8 草案括注要素等价，CN/EN 对称）并在本记录登记闭合；不触 ②a 回填、不改变契约文件哈希（CN `157e0337…` / EN `c12d31f5…`）。故门 A1 通过，允许进入 ②b 接线。

## 5 H-1 终局措辞修正（⑦ Sol r1 High 处置）

- 来源：⑦ Sol r1 终审 H-1（High）——P141 追加句把「R/C 未证」写成结算前无条件拒绝，与停点 1 已裁定并沿用既有测试 `agent_runner_terminal_publisher_test.go:576` 钉住的恢复规则不一致。
- 修改面：仅 `docs/CONTRACTS.md:263` 与 `docs/CONTRACTS_EN.md:257` 的终局发布段追加句**后半后缀**（保留前一整句「等级升级按记录类分别生效：……在取得各自证据覆盖前恒拒。」/「A tier upgrade takes effect per record class: ……until its own evidence covers it.」逐字不动）；保持同一行、不增删行；同文件 launch 侧追加句、P140 五名闭集句、R2 兜底句、附件 C 等其它内容逐字不动。
- 哈希（改前 → 改后）：
  - `docs/CONTRACTS.md`：`157e03372671602acfa3b68e8361b6ff68bebd9c5c19d8ebb7c5fe070ce263d1` → `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d`（旧前缀 `157e0337…`）。
  - `docs/CONTRACTS_EN.md`：`c12d31f5c41e4ddba303088be57f157ff929630013eea2696e4fd1f5ca43892f` → `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`（旧前缀 `c12d31f5…`）。
  - `git diff --numstat`：CN `+2 / -2`、EN `+2 / -2`，与 ②a 初始记录一致（对称未变）。
- 新终局措辞与停点 1 规则逐字对齐：
  - 新终局发布：结算前要求 `terminal-intent`、`terminal-closure` 与 R/C（C）记录类全部 `proven`，任一未证即按相应拒绝执行；
  - 不完整链恢复：结算前要求 `terminal-intent` 与 `terminal-closure` 均 `proven`，并仅在 C 尚未发布时还要求 R/C 记录类 `proven`（C 已存在且绑定匹配时，R/C 未证仍允许该次恢复结算一次并补写 closure，但不得跳过 `terminal-closure` 门）；
  - 完整链：仅在终端两类与 R/C 均 `proven` 时才可调用（幂等）结算，任一未证即只作无写重放、不调用结算；
  - 尾句不变：terminal-intent proven 不解除 terminal-closure 的拒绝、不允许结算无法闭合的终局。
- 编码：两文件均为 UTF-8 with BOM + LF（BOM=1、CR=0）。
- 证据同步：`02-contract/contracts.diff` 已按新 `git diff -- docs/CONTRACTS.md docs/CONTRACTS_EN.md` 重新落盘（UTF-8 without BOM + LF，node 捕获、CRLF 归一为 LF）。
- 生产行为零改动：`internal/adapters` 生产 .go 未因 H-1 改动（`agent_runner_terminal_publisher.go` 保持零 diff）；恢复规则以既有测试 `agent_runner_terminal_publisher_test.go:576` 为准且通过。
- 复审状态：待 ⑥ r3 / ⑦ r2 复审确认 H-1 闭合。
