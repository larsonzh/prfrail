# P119 ④ 回执转录 · 06-scan-r1.md（⑥ 独立扫描第 1 读 · MAI Code 2 Flash · INDEPENDENT SCAN: FINDINGS）

## Section A
范围：只读核对六项落地、G7-g 实现、绕过形态、双语镜像、变异针与夹具充分性。

证据来源：读取主控落盘的 `impl-diff.txt`、`impl-stat.txt`、`porcelain.txt`、`gate-tree.txt`、`selftest.txt`、方案书、③ 测试报告、准则正文及判据源码。

## Section B
| # | Severity | 证据锚点 | 逐字引文 | 判定 |
|---|---|---|---|---|
| 1 | High | `tools/gates/lib/criteria/g7.js` L1039 / L1115 | `const DISPATCH_SKIP_RE = /^-\s*③\s*(?:豁免|exempt)\s*[：:]\s*\S/;`；`if (skip) { skipped++; continue; }` | 豁免仅检查理由非空，不核验理由是否载明 §13.1.9 基础；任意 `- ③ 豁免：任意理由` 均可放行。与 `docs/DELIVERY_DIRECTIVE.md` L774 逐字要求不一致。 |
| 2 | Medium | `tools/gates/lib/criteria/g7.js` L1072 / L1082 | `const rows = []`；`stripCellMarkers(r.cells[0])...stripCellMarkers(r.cells[1]) === DISPATCH_CARRIER` | 未检查表头、列数及五列形态；缺省头的两列表仍可能命中。与准则的五列形态冲突。 |
| 3 | Medium | `tools/gates/lib/criteria/g7.js` L1056 | `let start = -1`；实现只定位第一个派单表小节；源码无围栏与缩进型 Markdown 区块状态机 | 可被围栏内示例表、首表与后表组合绕过；多派单表形态未被全篇覆盖。 |
| 4 | Medium | `tools/gates/selftest.js` L720 / L8550 | `G7G_CARRIER_EQ`；`G7G_SKIP_BRANCH`；T180-T186 仅变异两处守卫 | 正反例覆盖核心载体与豁免分支，但未锁定五列形态、围栏、首表/多表及豁免依据语义。 |
| 5 | Medium | `docs/DEV_PLAN.md` L222 / `docs/t027/REMAINING_SLICES.md` L3014 / L3038 | P1.9 声明"切片段在剩余切片台账指回本任务编号（P1.9）"，现有 P115/P116 条目未见 `Plan:P1.9` | 双向任务/切片指针未落地，违反 §1.8.2 的切片反向指向口径。 |
| 6 | Low | `docs/DELIVERY_DIRECTIVE.md` L144 | `SELFTEST 820→N（N 按实现后实跑定值）` | 实读已知为 836/836，但双语变更日志仍保留未定值 `N`，审计形态不完整。 |

## Section C
主要假设：G7-g 的单数"派单表小节"应覆盖报告全文中的全部真实派单表；五列形态应有表头与列数校验；豁免理由应具备 §13.1.9 基础。双语新增段落未发现逐段语义漂移。

## Section D
落盘变更集为 8 文件、510 增/39 删；读取门禁读数为树作用域 `TOTAL_FAIL=0`、全量自测 `836/836`。准则、实现和双语文本未发现越出指定文件范围的 CONTRACTS / §5.2 / S-G / sessbridge 改动证据。

## Section E
无法验证：P119 的实际 transcript、机械读取 stdout 与 ①②③⑧⑤⑥⑦ 正文逐字落盘；P115–P118 数值例外的底层报告原文；G7-g 在真实 index/range/ci 作用域的端到端读数；改动范围声明对应的前后 hunk 与 SHA256 摘要；P119 是否具备完整证据包归档。

INDEPENDENT SCAN: FINDINGS
