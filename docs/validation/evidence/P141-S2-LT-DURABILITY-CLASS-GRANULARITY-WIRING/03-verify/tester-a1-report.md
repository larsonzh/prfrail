# P141 门 A1 ③ 契约事实核对报告

- 角色：③ 契约事实核对（prfrail-tester，只读审查，未修改任何文件、未提交）。
- 基线：`HEAD = fd66f086c522610cadf79f45942e750e01cc4087`；工作区 `git diff --cached` 为空（无暂存）。
- 审查对象：`docs/CONTRACTS.md`、`docs/CONTRACTS_EN.md` 相对 HEAD 的 diff（`02-contract/contracts.diff` 与实际 `git diff -- docs/CONTRACTS.md docs/CONTRACTS_EN.md` 归一化后逐字一致：`true`）。

## 逐项核对清单

| 编号 | 检查 | 结论 | 证据 |
|---|---|---|---|
| 1 | 四处插入位与文本逐字正确；仅行尾追加、既有字符零改动 | **PASS**（附 Low F-1） | 改后 SHA256：CN `157e0337…63d1`、EN `c12d31f5…892f`（与修订记录、输入包一致）。逐行比对（HEAD vs 工作区）：CN 仅 `:257`（820→1117 字符）、`:263`（1021→1371）变化；EN 仅 `:251`（1626→2277）、`:257`（2514→3378）变化；4 行均 `prefixIntact=true`（改后行以改前行为前缀），其余全部行字节一致；行数 CN 417=417、EN 409=409。插入锚：CN `:257` 尾 `…任何盲目 relaunch。` 后、`:263` 尾 `…postflight 接受不在本协议范围内。` 后；EN `:251` 尾 `…any blind relaunch.` 后、`:257` 尾 `postflight acceptance is out of scope for this protocol.` 后（与磁盘原文锚一致，系裁定 b 修正）。文本对照 §8 草案：CN2/EN2 逐字一致；CN1/EN1 仅少「本节」/「of this section」（见 F-1） |
| 2 | P140 五名闭集句（CN `:245` / EN `:239`）、R2 兜底句、附件 C 表头注记（CN `:310` / EN `:298`）逐字未变 | **PASS** | 改前/改后整行 SHA256 相等：CN `:245` `02153100edcace0a1865643c5ffb1953a44ad825172ade13bb59bee8d1f772d7`；EN `:239` `21ec3586c743b239bfaeeb4b683ad6fa27ce47270db5c1ee402a3df0f507705d`；CN `:310` `b1a25b4e8ab96a2718ce881817772bb8ff5b13a9da4b4e992487e8b49bbe0cda`；EN `:298` `437a3e7492156e877b2f255e4652622388edcdc856311d2f689016cdbbc9bad8`（均 `same=true`）。R2 兜底句位于 CN `:245` / EN `:239` 同句行内，随整行零变化；附件 C 表头注记未改 |
| 3 | CN/EN 逐句等价、numstat 对称、BOM+LF | **PASS** | 句数：追加 1（launch 侧）CN/EN 各 1 句；追加 2（terminal 侧）CN/EN 各 2 句，共 3:3。逐分句对应全部成立。`git diff --numstat`：`docs/CONTRACTS.md 2 2`、`docs/CONTRACTS_EN.md 2 2`。编码：CN BOM=true、doubleBom=false、CR=0、LF=416、末字节 LF；EN BOM=true、doubleBom=false、CR=0、LF=408、末字节 LF |
| 4 | G4b 新 CJK 字预检 | **PASS** | `node tools/gates/gate.js --check=G4b --scope=tree` ⇒ `PASS G4b CJK diff minus whitelist :: newCjk=510 unknown=[] (whitelist=65 whitelist-source=worktree)`；`TOTAL_FAIL=0`。`unknown` 为空，无 Medium 风险 |
| 5 | 契约语义完整性（launch 侧 / terminal 侧）与 P140 闭集/覆盖边界一致性 | **PASS** | launch 侧五要素全部落文；terminal 侧四要素全部落文；与 P140 CN `:245` / EN `:239` 五名闭集句、覆盖边界句、附件 C 表头注记均不矛盾（详见 F-2/F-3） |
| 6 | 变更集核对 | **PASS** | 契约 diff 仅 `docs/CONTRACTS.md`、`docs/CONTRACTS_EN.md` 两文件。其余变更均为片内登记/证据面（ADR-067、DEV_PLAN、台账 P141 段、证据包）。无代码、准则、`tools/gates/**`、schemas/fixtures 改动 |
| 7 | 安全信任边界 / 准则 / 门表 | **PASS**（未触及） | 仅 CONTRACTS 两文件四处行尾追加联；未触及身份认证/秘密/信任锚/权限边界定义，未改准则、门表、schema、`tools/gates/**`；无需停机报 |

## 发现表

| 编号 | 级别 | 位置 | 说明 | 建议 |
|---|---|---|---|---|
| F-1 | Low | `docs/CONTRACTS.md:257`（CN 追加 1）、`docs/CONTRACTS_EN.md:251`（EN 追加 1） | 落盘文本相对 §8 已裁定草案少「本节」/「of this section」：落盘为「维持既有回收纪律」/「keeps the existing reclaim discipline」；CN/EN 一致，括号内纪律要素与语义无实质变化，修订记录按落盘文本记录但未披露该编辑性差异 | 二选一：①按编辑性偏差接受并在 ②a 回执/修订记录补记；②回填「本节」/「of this section」并重算 diff 与哈希。不阻断 A1 |
| F-2 | Info | `docs/CONTRACTS.md:245` / `docs/CONTRACTS_EN.md:239` | R2 时间条件句「生产接线落地前…」在 ②a 后、②b 前仍留契约内；新追加句为条件式规则，未宣称生产 L/T 当前已 proven；②b 后该时间条件自然到期 | 主控知晓即可，无需改动 |
| F-3 | Info | `docs/CONTRACTS.md:257` 既有句「以同样规则发布 `launches/identity…`」 | 既有句「同样规则」按新句解释为发布协议规则；耐久门控由新句明确为独立门控 | ②b 按新句独立门控 |
| F-4 | Info | `docs/CONTRACTS_EN.md:251` | EN1 未带 “dispatch's”，但该段主题即 dispatch，与 §8 草案一致，无歧义 | 无 |

- 发现统计：Critical 0 / High 0 / Medium 0 / Low 1（F-1，不阻断门 A1）/ Info 3。

结论：TEST: PASS WITH FINDINGS（Low F-1 未闭合；不触发停报）

TEST: DONE
