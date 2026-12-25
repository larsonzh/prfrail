**只读声明**：本轮未创建/修改/删除任何文件，未执行 git 写操作，未触碰 `d:\LZProjects\sessbridge`；仅做只读检查与一次极短纯单测（`TestP139VerdictStateRules`，0.00s PASS）。

## 1. r1 发现处置表

| R-x | r1 严重度 | fix2 证据/行位/实测读数 | 状态 |
|---|---|---|---|
| R-1 | Low | 字节复扫证据包全部 26 件：`04-reviews/*.md` 全部 `bom=True cr=False`，`06-dispatch-receipts/*.json` 全部 `bom=False cr=False`；全包满足 `.md` BOM+LF、非 `.md` 无 BOM+LF（`EVIDENCE_BYTES_OK`） | Closed |
| R-2 | Low | `integration-matrix2/premise.json` 仍仅 `roundsPerCell=5`，未冻结 payload 字节数；N=5 单侧统计边界尚未写入报告 | Report-time obligation（⑧a 报告口径） |
| R-3 | Low | `Get-P139Verdict.ps1:16-20,52-54,232-233` 已准确说明 `ConvertFrom-Json` 不拒重复键、Go `Canonicalize` 为严格权威；`strict JSON` 误导措辞已移除（残留 `strict` 仅指 Go 严格解码与严格 UTF-8 `:281`）。但 `03-verify-r1.md:40` F-3 仍留「两者均 fail-closed corruption」旧表述，需 ⑧a 按准确口径登记 | Report-time obligation（代码注释已闭合） |
| R-4 | Low | PS `:828-834` 钉住 `'request-' + $sid.ToLowerInvariant()` 并 `:959` 以派生值做槽绑定；Go `:119-121` `p139RequestIDForRound` 同构；`Test-P139Rig.ps1:736-756` 新增 `slot-requestid-derived-mismatch`，双 shell 50/50 通过 | Closed |
| R-5 | Low | Go `:1087-1136` 三态函数 + `:1489-1560` `TestP139VerdictStateRules`（本次 `-v` 实跑 PASS，覆盖反例/结构无效/门控/损坏）；PS `:1104-1109,1197-1201,1225-1234,1419-1437` 同优先级 `disproven>proven>unresolved` 且打印 `VERDICT disproven` 退出 1；`Test-P139Rig.ps1:804-842` 可归属反例负例双 shell PASS；正例仍 `proven`/exit 0 | Closed |
| R-6 | Low | PS 头注释 `:22-28` 明确 `-DateKind` 需 PS 5.1 或 7.5+，7.0–7.4 fail-closed；当前 PS 5.1 与 pwsh 7.7.1 自测/矩阵均通过（建议 ⑧a 报告照录支持矩阵） | Closed |
| R-7 | Low | `Test-P139Rig.ps1:703-734` 负例已隔离：round 保持 `dispatched-unknown`、仅改写 payload requestId 并同步 hash/journal，删去绑定守卫即可通过 → load-bearing；`:736-756` 另证派生钉住 load-bearing；双 shell `CHECKS: 50/50` | Closed |
| R-8 | Info | `tmp/.../04-integration/rig-selftest-ps51-fix2.txt` 与 `rig-selftest-pwsh-fix2.txt` 均为原始 `CHECKS: 50/50`（26 负例 + 24 其余）；尚未打入 docs 证据包 | Report-time obligation（⑨ 归档） |
| R-9 | Info | 伪日志 `contracts-157.txt` 已从 `04-integration` 删除；现存 `contracts.txt` 显示 `tests 4 / pass 4 / fail 0`；`tools/contracts/contracts.test.js:89` 仍为 `assert.equal(fixtureCount, 157)` | Report-time obligation（⑧a 引用规则） |
| R-10 | Info | `MANIFEST.md` 仍 13 条；`SHA256SUMS.txt` 仍记 `freedom-list.md` 5356/`680475ed…`，实测 6227/`026e0846…`；157 件归档副本已在 `tmp/.../integration-evidence`（157 文件）；docs 包当前 26 件 | Report-time obligation（⑨ 重建） |

## 2. 新增发现与回归核对

- **新增发现：无**（Medium+ 数量 = **0**；新增 Low = 0；新增 Info = 0）。
- **Go/PS 对等**：per-class 与 top 判定优先级逐条同构；`disproven` 仅在「结构有效且可归属反例>0」时成立，损坏/绑定失败/孤儿仍 fail-closed 归 `unresolved`；PS 额外含 inventory 检查（更严格方向）。
- **自测/矩阵**：PS 5.1 与 pwsh 均 `CHECKS: 50/50`；`integration-matrix2` 实测 50 轮、50 `slot.bin`、`journal.jsonl` 50 行；`matrix/verdict.json` 与两 shell 日志一致：`L/T 25/25 A/B/C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven`，`discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true`，`VERDICT proven`。
- **范围/H-1-A**：`git status` 仅见 7 个允许的已跟踪修改（6 文档 + L-1 测试文件，L-1 diff hunk 仍限于 `c6RunCommitWindowReadRace` `:889-995`）及允许的新增测试/rig/证据；生产 `.go`、`CONTRACTS*`、`schemas/`、`tools/gates/**`、`p83_security_findings_test.go`、P136 rig/证据全部零 diff；`publicationDurabilityProductionEvidence` 仍恰 1 条 `RecordClassRequestCompletion`（生产接线未动，H-1-A 边界完整）。
- **编码**：改动代码 `agent_runner_native_p139_windows_test.go` 无 BOM 无 CR、CJK=0、`gofmt -l` 空；4 个 `.ps1` 均 BOM+LF、CJK=0。
- `tmp` 顶层仅 `.gitkeep`、`gates-cache/`、`P135-S2-REAL-DISPATCH-PILOT/`、`P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`，无 `fix2-matrix` 残留。

## 3. 最终状态

fix2 已关闭全部代码级 r1 发现（R-1/R-4/R-5/R-6/R-7），R-3 代码注释已修正；剩余仅 R-2/R-3 报告口径、R-8/R-9/R-10 的 ⑧a/⑨ 归档与 MANIFEST 重建义务，无 Medium+ 阻断项。

PRE-REVIEW: PASS WITH NOTES
