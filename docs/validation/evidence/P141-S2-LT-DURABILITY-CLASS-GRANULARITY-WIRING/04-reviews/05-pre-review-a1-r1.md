# P141 门 A1 ⑤ 预审报告（r1）

- 角色：⑤ 预审（deep-reasoner · 1+1 第一读）；只读审查，未修改任何文件、未提交。
- 基线：`HEAD = fd66f086`（起跑 HEAD）；审查对象 = `docs/CONTRACTS.md`、`docs/CONTRACTS_EN.md` 相对 HEAD 的 diff。
- 独立实测：`git diff --numstat` 实跑 = CN `2 2`、EN `2 2`；四处追加行 `prefixIntact=true`；行数 417/417、409/409；BOM=true、CR=0、末字节 LF；EN :257 段尾锚点句磁盘原文 = `postflight acceptance is out of scope for this protocol.`（裁定 b 修正落实）。

## 一、逐项核验表

| # | 预审重点 | 结论 | 核验证据（本读独立复算） |
|---|---|---|---|
| 1 | 裁定 b/d 严格遵循（EN 锚点、形态 A、最小扩展） | **PASS** | EN 追加锚点=磁盘原文 `postflight acceptance is out of scope for this protocol.`（includes=true，追加于其后）；修订面仅 2 契约文件 × 4 处行尾追加、numstat `+2/-2` 对称、行数零变化 ⇒ 形态 A 最小扩展成立；与 §8 草案逐字对照见 #3 |
| 2 | P140 五名闭集句 / R2 兜底句 / 附件 C 注记逐字未动；仅行尾追加 | **PASS** | 独立哈希比对 HEAD vs 工作区：CN `:245` `same=true`、EN `:239` `same=true`（五名闭集 + R2 兜底句所在整行零变化）；CN `:310`、EN `:298`（附件 C 表头注记）`same=true`；四处追加行均为 `prefixIntact=true`（既有字符零改动） |
| 3 | CN/EN 逐句等价（句数/限定词/fail-closed 方向/不宣称） | **PASS** | 句数 3:3（launch 侧 1:1、terminal 侧 2:2），逐分句对应：恒拒=keeps refusing、不解除=lifts neither、不宣称身份已证=nor any claim that the launch identity is proven；两侧均不宣称 identity/closure proven、不宣称 S-G1/S-G8 解锁、不宣称平台级升级；与 §8 草案逐字一致，仅 CN 追加 1/EN 追加 1 少「本节」/「of this section」（见 F-⑤1） |
| 4 | 契约语义充分性（launch/terminal 耦合闭合、关键不变式、悬空引用） | **PASS**（附 Info 两条） | 见下方逐条 |
| 5 | F-1（「本节」删词）定性 | **Low 可接受** | 见 F-⑤1 |
| 6 | 安全信任边界 / 准则 / 门表 | **PASS（未触及）** | 变更集仅契约两文件行尾追加；无 SECURITY 信任边界、准则、门表、`schemas/`、`tools/gates/**`、P136/P139 冻结件、sessbridge 改动；无越界宣称 |

**契约语义充分性逐条（#4 展开）**

- **launch 侧闭合 P140 R1 / Neon N-2**：四要素全部落文——①「launch-intent 可发布并允许 spawn」且不以 identity 已证为前提 ✓；②「`launch-identity` 独立门控、在取得各自证据覆盖前恒拒」「不解除……拒绝、不宣称 launch 身份已证」✓；③ 失败路径「维持既有回收纪律（停止并回收、不重发 intent、不盲目 relaunch）」✓；④「launch 身份未证缺口如实记录」✓。
- **terminal 侧闭合 Neon N-2**：四要素全部落文——①「`terminal-closure` 独立门控、在取得各自证据覆盖前恒拒」✓；② 三门 +「不得记录无法闭合的结算」不变式「按各记录类自身等级判定」✓；③「terminal-intent proven 不解除 terminal-closure 的拒绝」✓；④「不允许结算无法闭合的终局」✓。
- **「pre-settlement 必须 closure proven 才能结算」**：可由文字推出，无需明确回填。追加句「结算前终端侧任一待写记录类（`terminal-intent`、`terminal-closure`）或 R/C 记录类未证**即按相应拒绝执行**」的指代链闭合于同段既有句「发布器必须在任何结算之前拒绝新的终局发布（不写意图、不结算、不发布 C、不写 closure）」⇒ closure 未证 ⇒ pre-settlement 拒绝 ⇒ 不结算。语义充分（F-⑤2 提示确认指代链）。
- **与实现一致性 / 悬空引用**：追加句与方案书 §3.2 三门映射（TerminalIntent→TerminalClosure→R/C、intent∧closure∧R/C、恢复三序）方向一致；无悬空符号引用；「不得记录无法闭合的结算」首次以命名不变式进入契约，属定义式使用（F-⑤3）。
- **与 P140 覆盖边界句不矛盾**：CN `:245` 行内既有句「`launch-identity`、`terminal-closure`……不在本覆盖范围，须各自证据覆盖，其发布门维持独立门控、不受 L/T 槽证据联动」与追加句「独立门控、在取得各自证据覆盖前恒拒」同向强化，无矛盾；附件 C 注记「恒拒绝直至各自证据覆盖」与追加措辞一致。

## 二、发现表

| 编号 | 级别 | 位置 | 说明 | 建议 |
|---|---|---|---|---|
| F-⑤1 | Low | `docs/CONTRACTS.md:257`、`docs/CONTRACTS_EN.md:251`（launch 侧追加） | 落盘「维持既有回收纪律」/「keeps the existing reclaim discipline」相对 §8 已裁定草案少「本节」/「of this section」；CN/EN 对称删除、无漂移；括号内纪律要素逐字保留、该段主题即 launch 回执段，指代无歧义 ⇒ 编辑性偏差，不改变语义 | 认可 ③ 的 Low 判定：二选一（回填并重算哈希 / 按编辑性偏差在 ②a 回执与修订记录补记），主控拟接受+登记即闭合；不阻断 A1 |
| F-⑤2 | Info | `docs/CONTRACTS.md:263`、`docs/CONTRACTS_EN.md:257`（terminal 侧追加） | 「按相应拒绝执行」为指代式措辞，pre-settlement 拒绝完整语义（不写意图、不结算、不发布 C、不写 closure）依赖同段既有句；closure 未证 ⇒ 不结算的推出链完整但未逐字重述 | ②b 回执确认指代链映射至三门实现顺序（TerminalIntent→TerminalClosure→R/C），无需改契约 |
| F-⑤3 | Info | 同上 | 「不得记录无法闭合的结算」作为命名不变式首次进入契约文本（此前仅方案书/实现侧使用该名）；追加句内定义式使用、无悬空引用 | ②b 接线保持实现与契约同名，避免名实漂移 |
| F-⑤4 | Info | `docs/CONTRACTS_EN.md:251` | EN 追加 1 未带 "dispatch's"；与 §8 草案一致，该段主题即 dispatch，无歧义（承 ③ F-4） | 无需动作 |

- 发现统计：Critical 0 / High 0 / Medium 0 / Low 1（F-⑤1，编辑性，不触发停报）/ Info 3。

## 三、结论

门 A1 放行条件（三审无未闭合 Medium+）在本读成立：⑤ 实测 Medium+ = 0，不触发停报。Low F-1 为编辑性偏差（CN/EN 对称、语义不变），须由主控以登记或回填闭合后随 ②a 回执带出，不阻断 A1；Info 三条供 ②b 接线与回执确认。

PRE-REVIEW: PASS WITH FIXES
