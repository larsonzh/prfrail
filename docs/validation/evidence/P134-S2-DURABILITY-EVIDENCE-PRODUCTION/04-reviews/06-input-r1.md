# P134 ⑥ 独立扫描输入包 r1（2026-12-21）

- 切片：`S2-DURABILITY-EVIDENCE-PRODUCTION`（P134）· 实现/验证类 · M 中高风险。
- 当前 HEAD = `7d626bf`；工作区 23 路径已暂存（`git status --porcelain` 无未暂存改动）。
- 停点 1 用户裁定：`tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/02-stop1/02-stop1-ruling.md`（方案 X；不启用 c6slot 至生产发布构建）。
- 批准方案：`tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/01-plan/01-proposal-r1.md`。
- 变更 diff：`tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-r2.diff`（完整暂存 diff）；numstat：`05-r2.numstat.txt`（23 路径，3559+/110-）。
- 审查链前序：③ `TEST: PASS WITH FINDINGS`（7 Low 已 fix1 处置）；⑤ r1 `PRE-REVIEW: PASS WITH FIXES`（3 Low + 4 Info）→ fix2 → ⑤ r2 `PRE-REVIEW: PASS`。
- 证据与验证：
  - `05-evidence/`：`premise.json`、`rounds/r001..r050/`、`journal.jsonl`、`matrix/{plan,cut,reconcile,verdict}.json`、`verifier/*`
  - `04-gates/`：gofmt / go build / go vet / GOOS=linux vet / GOOS=linux vet -tags c6slot / `go test -count=1 ./...`（exit 0，adapters 387.336s、console 43.867s）/ `SELFTEST: PASS 849/849` / npm contracts 4/4（fixtureCount 157）/ gate index `TOTAL_FAIL=0` changed=23
  - `04-build/`、`04-build-fix1/`、`04-build-fix2/`：各实现/修复轮默认与 c6slot 包测试、矩阵运行、复算器与 rig 自检输出
- 契约与先例：`docs/CONTRACTS.md` B1/B2 + §7 附件 C；`docs/validation/t027-b3b-durability.md`；`docs/validation/p132-s2-real-dispatch-startup.md`。

## 本次扫描要求（§7.2.2 五段形态）
- 请独立复核磁盘与变更集（不得只复述主控陈述），产出五段结构：
  - `## Section A`（范围 + 总体结论行）
  - `## Section B`（发现清单：每行 `SEVERITY | file:line | 被违反的句子 | 最小修复`；无发现写「无发现」）
  - `## Section C`（逐条证据与推理）
  - `## Section D`（可证伪性审计，硬性：列出会推翻本结论的条件；`UNCOVERED` 项单独成句）
  - `## Section E`（无法验证部分 + 什么会推翻 PASS）
- 结论行仅可取闭集：`INDEPENDENT SCAN: PASS` 或 `INDEPENDENT SCAN: FINDINGS`；**Section B 无发现 ⇒ PASS；有任何 SEVERITY 行 ⇒ FINDINGS**；最后一行必须是结论行（与 Section A 的结论行取值一致）。
- 只读：不要改文件。重点核：方案 X 构建分档、证据矩阵/允许集/机制证据/区分力门/journal 真伪、复算器独立性、测试不弱化、范围零触、证据与报告口径一致性。
