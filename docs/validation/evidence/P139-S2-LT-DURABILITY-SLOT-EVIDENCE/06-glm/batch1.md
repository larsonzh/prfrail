# P139 GLM Batch-1 — 最终证据批 机械枚举与数字核对报告

- 审计角色：GLM batch-1 bulk assistant（只读审计，仅写出本文件）
- 审计日期：2026-12-25
- 方法：全部结论由本轮重新计算得出（SHA-256 逐文件重算、`struct` 头解析、JSON 解析、journal 链逐行重哈希），
  不采信既有报告的数字；判据规则以 `internal/adapters/agent_runner_native_p139_windows_test.go`
  （`p139AllowedState` / `p139ExpectedMechanisms` / `p139SlotStageShapeProblem` / `p139ClassifySlotBytes` /
  控制组与 attributable counterexample 定义）为准绳。
- 输入源：
  - `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/fix6-matrix/`（原始运行产出，含 store）
  - `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/fix6-evidence/`（去 store 副本）
  - `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/05-evidence/`（归档副本）
  - `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/`（fix6/final 日志）
- 结论速览：**ENUM PASS / CHECK PASS** — 7 项核对全部与预期一致，未发现任何差异（见 §7）。

## 1. 文件计数与 SHA-256 对比

| 项目 | 计算值 | 预期 | 结果 |
| --- | --- | --- | --- |
| 05-evidence 文件总数 | 157 | 157 | ✅ |
| 05-evidence round 目录数 | 50 | 50 | ✅ |
| 05-evidence store 目录数 | 0 | 0 | ✅ |
| 05-evidence 隐藏/临时残留（`^.`、`~$`、`.tmp`、`.bak`、`.orig`、`$` 前缀） | 0 | 0 | ✅ |
| 05-evidence 顶层条目 | `matrix` / `rounds` / `journal.jsonl` / `premise.json` | 同 | ✅ |
| matrix/ 内文件 | cut.json、plan.json、reconcile.json、run.log、verdict.json | 同 | ✅ |
| 每个 round 目录文件数 | 均为 3（marker.json、round.json、slot.bin）→ 50×3+5+2=157 | 同 | ✅ |
| fix6-matrix 文件总数 | 407（含 50 个 store 目录、250 个 store 文件） | 同 | ✅ |
| fix6-matrix 去除 `rounds/*/store` 后 | 157 个文件，路径集合与归档完全一致（双侧独有均 0） | 同 | ✅ |
| SHA-256：fix6-matrix（excl store） vs 05-evidence | **157/157 逐文件一致** | 157/157 | ✅ |
| fix6-evidence 文件总数 | 157（= 去 store 副本），与归档 SHA-256 **157/157** 一致、路径差异 0 | 同 | ✅ |

## 2. Round 计划

| 项目 | 计算值 | 结果 |
| --- | --- | --- |
| plan.json 条目数 / roundId 唯一性 | 50 / 50 唯一 | ✅ |
| 类分布 | L=25，T=25 | ✅ |
| 每类每 stage 计数（5 stages × 2 classes × N=5） | L、T 均为 [5,5,5,5,5] | ✅ |
| index 取值 | 全部落在 1..5 | ✅ |
| plan roundId ↔ 磁盘 round 目录集合 | 完全相等（对称差 0） | ✅ |
| 50 rounds = 5 stages × N=5 × 2 classes | 成立（25+25） | ✅ |

## 3. Allowed-set 状态分布 / 控制组 / 机制证据

允许集规则（`p139AllowedState`）：`slot-created/slot-written/slot-data-synced → absent`；
`slot-header-written/slot-header-synced → dispatched-unknown`。

实测状态网格（每格恰为 5 个 round 且状态单一）：

| stage | L | T | 允许 |
| --- | --- | --- | --- |
| slot-created | absent=5 | absent=5 | absent |
| slot-written | absent=5 | absent=5 | absent |
| slot-data-synced | absent=5 | absent=5 | absent |
| slot-header-written | dispatched-unknown=5 | dispatched-unknown=5 | dispatched-unknown |
| slot-header-synced | dispatched-unknown=5 | dispatched-unknown=5 | dispatched-unknown |

| 项目 | 计算值 | 预期 | 结果 |
| --- | --- | --- | --- |
| 每类状态汇总 | L：absent 15 / dispatched-unknown 10；T 同 | absent=15、dispatched-unknown=10、corruption=0、void=0 | ✅ |
| corruption / void | 0 / 0 | 0 / 0 | ✅ |
| allowed-set 违例 | 0 | 0 | ✅ |
| 负控制组（规则域=slot-written+slot-data-synced，判据=absent） | L 10/10，T 10/10 | 20/20 合计（每类 10/10） | ✅ |
| 正控制组（规则域=slot-header-synced，判据=dispatched-unknown） | L 5/5，T 5/5 | 10/10 合计（每类 5/5） | ✅ |
| 机制 tokens+trace 证据（trace 恰为前缀、mechanisms 恰等于期望集） | L header-written 5/5、header-synced 5/5；T 同 | 每类 5/5 与 5/5 | ✅ |
| attributable counterexamples | L=0，T=0 | 0 | ✅ |

机制 token 期望集（实测 50 个 marker 全部精确相等）：created/written=`[]`；data-synced=`[flush-1-executed]`；
header-written=`[flush-1-executed, header-write-executed]`；header-synced=`[flush-1-executed, header-write-executed, flush-2-executed]`。

## 4. 前提（premise）与逐 round 形状/载荷

premise.json 实测：schema=`proofrail.p139.premise.v1`；platform=`windows`；
premise 字符串=`windows-local-ntfs-fixed-c6slot-process-kill`；injection=`process-kill`；
powerLossCovered=`false`；roundsPerCell=`5`；buildTags=`[p139native, c6slot]`；
volume：satisfied=true / driveType=`fixed` / filesystem=`NTFS` / local=true。全部符合。✅

冻结载荷（premise 内声明，与冻结值逐字一致）：

| 类 | bytes | SHA-256 | 结果 |
| --- | --- | --- | --- |
| L | 632 | `9cae4ed9e1b9e984d1ad35fc924d14c8630cc8e80bbc7bc1e0159a6e3a15f3e8` | ✅ |
| T | 2312 | `8b9f69fa5166eccbab0fc1db9b833151ce2fd546809b9339dd5bef37d4684541` | ✅ |

逐 round `slot.bin` 形状核验（要求 committed header 的矩阵口径）：

| stage | 实测形状（50/50） | 载荷核验 |
| --- | --- | --- |
| slot-created | 恰 16B，payloadLen=0 | — |
| slot-written / slot-data-synced | payloadLen=0，总长 16+N | 尾部 N 字节 SHA-256 == 冻结值（L 648B、T 2328B） |
| slot-header-written / slot-header-synced | payloadLen=N，总长 16+N | 载荷字节与 SHA-256 == 冻结值；payload JSON 内 `receipt/intent.requestId` 绑定 `request-p139-l/-t` |

形状违例 0、requestId 绑定违例 0；`slotSize`/`slotSha256`/`headerPayloadLen`/`headerMagicOk`
声明值与重算值全部一致（违例 0）。slot 实测总长按 stage 分布：created=[16]；
written/data-synced/header-written/header-synced=[648(L), 2328(T)]。✅

## 5. Journal（journal.jsonl）

| 项目 | 计算值 | 预期 | 结果 |
| --- | --- | --- | --- |
| 行数 | 50（文件以单个 LF 结尾；UTF-8 无 BOM；无 CRLF） | 50 | ✅ |
| seq | 1..50 严格递增 | 同 | ✅ |
| prev 链 | line1.prev=64×'0'；prev(n)=SHA256(第 n-1 行原文)；违例 0 | 链有效 | ✅ |
| 绑定 | 每行 markerSha256/slotSha256/roundSha256（=round.json 文件哈希）+pid+class+stage 与文件逐一相符：50/50 | 50/50 | ✅ |
| PID | 50 个互不相同（与 round.json 的 50 个 PID 一致） | 50 | ✅ |
| killed / exitCode | 50/50 killed=true；exitCode min=1、max=1（无 0） | 全 killed=true、exitCode≠0 | ✅ |
| error/killError/reapError 键 | journal、cut、round.json、marker.json 中均不存在（0 处） | 空 | ✅ |

## 6. Matrix 工件与 verdict 交叉核对

- `matrix/{plan,cut,reconcile,verdict}.json` + `run.log` 全部存在（归档内同名同哈希）。✅
- cut.json：50 条；键集恰为 `{roundId, class, stage, cut, pid, trace, markerSha256}`；
  逐 round 与 round.json/marker.json 绑定核验 50/50。✅
- roundId 集合四方一致：plan ↔ 磁盘目录 ↔ journal ↔ cut（对称差 0 ⇒ computed orphans=0）。✅
- reconcile.json：total=50；L/T rounds=25，states {absent 15, corruption 0, dispatched-unknown 10, void 0}
  —— 与本轮重算逐项一致。✅
- verdict.json（schema `proofrail.p139.verdict.v1`，premise 字符串一致）：

| 字段 | L | T | 结果 |
| --- | --- | --- | --- |
| roundsPlanned / roundsObserved | 25 / 25 | 25 / 25 | ✅ |
| requirementA / B / C | true / true / true | true / true / true | ✅ |
| negativeControls | 10/10 | 10/10 | ✅ |
| positiveControls | 5/5 | 5/5 | ✅ |
| mechanismHeaderWritten / Synced | 5 / 5 | 5 / 5 | ✅ |
| class verdict | proven | proven | ✅ |
| discriminationGate（contract gate） | true | — | ✅ |
| globalChecks | totalRounds=50、journalBindings=50、corruption=0、orphans=0、premiseSatisfied=true | — | ✅ |
| 顶层 verdict | proven | — | ✅ |

重算交叉核对：totalRounds=50（实测 50）、journalBindings=50（实测 50）、corruption=0（形状/绑定/解码违例合计 0）、
orphans=0（四方 ID 集合相等）、premiseSatisfied=true（premise 全字段符合）——全部与 verdict.json 声明一致。✅

- run.log 内容：`ok  github.com/larsonzh/prfrail/internal/adapters  8.227s`（matrix 运行即该测试入口）。
- 04-integration 旁证：`fix6-evidence-verdict-ps51.txt` 输出 `CLASS L/T … neg=10/10 pos=5/5 mech=5/5
  counterexamples=0 verdict=proven`、`GATE … journalBindings=50 … VERDICT proven`，与本轮重算一致（仅作旁证，
  判定不依赖它）。

## 7. 差异与计数不符

未发现任何差异或计数不符。全部读数与预期一致：

- 157 = 50×3 + 5(matrix) + 2(journal+premise)，无隐藏/临时多余文件；
- 157/157 SHA-256（raw excl store ↔ 归档；fix6-evidence ↔ 归档）；
- 50 rounds = L25+T25 = 5×5×2；roundId 四方唯一且集合相等；
- 状态分布 15/10/0/0 每类；控制组 20/20、10/10（合计口径）；机制 5/5+5/5 每类；反例 0；
- 载荷 bytes/SHA 与冻结值逐 round 相符；journal 链与三重 SHA 绑定全部成立；
- verdict/reconcile 全部字段与重算一致。

审计过程中的辅助脚本位于 `tmp/`（gitignore 区），已在审计完成后立即删除；本轮除本文件外未写入任何仓库内容。
