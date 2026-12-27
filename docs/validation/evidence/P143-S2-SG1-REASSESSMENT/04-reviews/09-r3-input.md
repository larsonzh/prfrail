# P143 ⑦ 复审 r3 输入（收窄）

> 本件为 ⑦ 位「复审 r3」收窄输入（§7.3 口径：修复 diff / 落点 + 前轮发现 + 机械读数）。r3 为 M 档 1+2 的最后一读（r1 终审首读 + r2 硬隔离首读替代 + r3 复审）。

## 1 前轮发现（⑦ r2，原文归档 `04-reviews/07-final-review-sol-r2.md`）

| 编号 | 级别 | 摘要 |
|---|---|---|
| R2-1 | Medium | 方案 §9 与台账授权行把门禁词表列为「按需」可改，与隔离定义禁止修改 `tools/gates/**` 冲突；建议双语登记明确词表只读、遇 `unknown` 停报、确需修改另行授权 |
| R2-2 | Low | `07-isolated-input.md` §1 把三因子与触发条件结论错列为裁定 b（应属 a；b = 双语等价与守恒计划） |
| R2-3 | Low | 方案书 §3 计费因子引注「P142 §1 结论摘要『终局未结算』」出处有误（原句在 P142 §5.1，行号 145） |
| R2-4 | Info | `gate-index-04` `TOTAL_FAIL=1` 唯一失败项 G8-a（未封包）属预期中段态；⑧a 封包后由 ⑨ 复核，④ 不得写作门禁全绿 |

## 2 修复落点（可只读核对）

- **R2-1**：台账 `docs/t027/REMAINING_SLICES{,_EN}.md` P143 段尾新增「审查链登记（2026-12-27，⑦ r2 整改）」两语对照段：`tools/gates/cjk-newwords.txt` 属数据白名单、非 `tools/gates/**` 判据本体；本片 G4b 实测 `unknown=[]`，该词表零改动；如遇 `unknown` 即停报、须另行授权，绝不扩白名单。另见 `05-input-package.md` §4.5 R2-1 行（方案书为归档件不改原文，以该两语登记为口径澄清）。
- **R2-2**：`04-reviews/07-isolated-input.md` §1「停点 1 用户裁定」行已按 `02-stop1/02-stop1-ruling.md` 转录更正：a = 采纳重估方案书（含三因子均不成立、P122 §4 触发条件未完全发生、结论形态同上、⑦ 锁定案 B）；b = 采纳双语等价与守恒计划（方案书 §8）；c = 采纳波及面与文档同步清单（方案书 §9）+ ADR-069 必登记 + 门表/CONTRACTS/准则零改动须 ⑨ 机械核对；d = 环境确认；e = 轮次确认。
- **R2-3**：台账两语「审查链登记」段第（2）条：P142 报告「终局未结算」出处为 §5.1（行号 145），非 §1；`05-input-package.md` §4.5 R2-3 行同登记；本片报告 §5.1 勘误将承接该更正（⑧a 落地）。
- **R2-4**：`05-input-package.md` §4.5 R2-4 行（预期中段态；⑧a 封包后 ⑨ 复核）；台账状态行已如实表述。
- 另：`05-input-package.md` §4.5 增补 ⑦ r2 四行处置；`04-reviews/05-pre-review-r2.md`（⑤ 复审 r2，末行 `PRE-REVIEW: PASS`）已归档并 stage。

## 3 机械读数（本轮实测）

- `git diff --cached --numstat`：台账 CN/EN 各 `28 0`；DEV_PLAN CN/EN 各 `1 0`；ADR CN/EN 各 `1 0`。
- gate `scope=tree`（本轮）：G3(a) symmetry PASS（ADR `1/0` 对 `1/0`、DEV_PLAN `1/0` 对 `1/0`、台账 `28/0` 对 `28/0`）；G4b `unknown=[]`；G6-4 PASS；唯一 FAIL = G8-a（证据包未封包，待 ⑧a）。
- 全量暂存快照：`04-reviews/09-input-changes-r3.diff`。

## 4 只读约束

- 全程只读：不得修改任何文件；不得运行构建/测试/门禁/探针；不得 commit/push。允许读文件、`grep`、`git status`、`git diff --cached --numstat`、`git rev-parse`、`Get-FileHash`。
