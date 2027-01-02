# P149 S2-IDENTITY-CLOSURE-EVIDENCE 证据包 MANIFEST（终版；278 条目）

- 切片：P149；日期：2027-01-02；性质：identity/closure 槽耐久证据生产（实现/验证类；只取证不接线）。
- 证据根：`docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/`；报告对：`docs/validation/p149-s2-identity-closure-evidence{,_EN}.md`。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`；原始字节哈希，不含 `MANIFEST.md` 与校验件自身）；MANIFEST ≡ SHA256SUMS ≡ 包内 payload。
- §1.7.3 自由度清单固定路径件在包外：`docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE-freedom-list.md`（与包内 `freedom-list.md` 同字节）。
- 版本性质：终版（⑧c 后按最终字节重建；payload 278 条目，含 `06-dispatch-receipts/23-docs-b.md`、`05-gates/` 14 件、`04-integration/` 8 件、`06-glm/` 6 件、回执 01–23；+ 两元数据 = 280 件；G8-b 可验）。

## 归档说明

- 归档范围：根目录 3 件（`00-briefing.md` / `freedom-list.md` / `input-list.md`）+ `00-step0/` 基线日志 + `01-plan/` 方案书 + `02-stop1/` 候选与裁定 + `02-implement/` 实现任务、报告与原始日志 + `03-verify/` 契约事实核对（报告 / 任务 / 独立复算脚本 / 原始输出；不含 `matrix-recheck/`、`archive-recheck/` 目录）+ `04-integration/` 集成期偏离登记与原始读数 + `04-reviews/` 审查件 + `05-evidence/` 规范证据归档（源自 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/fix2-matrix`；由 `tools/p149-rig/New-P149Evidence.ps1` 归档，159 件 / 0 store；输出 `NEW-P149-EVIDENCE OK files=159 bytes=133944`）+ `05-gates/` ⑨ 终验日志 14 件（含 ⑧c 收尾记录 `05-gates/tmp-cleanup-final.txt`）+ `06-dispatch-receipts/` 派单回执 01–23 + `06-glm/` batch1–batch3 任务与输出 6 件。
- 编码：包内 `.md` 为 UTF-8 BOM + LF；`.txt` / `.py` / `.log` / `.json` / `.jsonl` 为 UTF-8 无 BOM + LF；`.bin` 为原始字节（不做归一）。来源件 11 项在 ⑧a 归档时做纯编码/行尾归一（不改内容）：`02-implement/02-implementer-task.md`、`03-verify/_independent_check.py`、`03-verify/invoke-matrix-recheck.log`、`03-verify/rig-selftest-ps51.txt`、`03-verify/rig-selftest-pwsh.txt`、`03-verify/verdict-ps51.txt`、`03-verify/verdict-pwsh.txt`、`03-verify/verdict-recheck-ps51.txt`、`03-verify/verdict-recheck-pwsh.txt`、`04-reviews/02-role1-r2.md`、`06-dispatch-receipts/02-role1-r2.md`；⑧b 新增复制件 9 项做纯行尾归一（CRLF → LF，不改内容）：`04-integration/04-fix2-rig-selftest-ps51-run1-flake.txt`、`05-gates/contracts-final.txt`、`05-gates/gate-final-ci.txt`、`05-gates/gate-final-index.txt`、`05-gates/gate-final-tree.txt`、`05-gates/gofmt-dot-final.txt`、`05-gates/selftest-final.txt`、`05-gates/test-final.txt`、`05-gates/test-p149-focused-final.txt`。
- 计数：payload 条目 278 件（其中 `05-evidence/` 159 件）；`MANIFEST.md` 与 `SHA256SUMS.txt` 两元数据不计入 payload。
- 校验口径：逐件 SHA-256（原始字节）；`SHA256SUMS.txt` 与 `MANIFEST.md` 条目集合相等且等于包内 payload 集合；本件按最终字节重建（payload 278 条目，含 `05-gates/tmp-cleanup-final.txt`）。

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 17327 | 步骤 0 归档件（起跑消息存档） |
| `00-step0/gate-baseline-ci.txt` | 4165 | 步骤 0 基线日志 |
| `00-step0/gate-baseline-index.txt` | 4041 | 步骤 0 基线日志 |
| `00-step0/gate-baseline-tree.txt` | 4045 | 步骤 0 基线日志 |
| `00-step0/selftest-baseline.txt` | 83298 | 步骤 0 基线日志 |
| `01-plan/01-proposal-r1.md` | 33620 | 证据方案书 |
| `02-implement/02-implementer-fix1-report.md` | 11309 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/02-implementer-fix1-task.md` | 4289 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/02-implementer-fix2-report.md` | 19215 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/02-implementer-fix2-task.md` | 11773 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/02-implementer-fix3-report.md` | 7578 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/02-implementer-fix3-task.md` | 3031 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/02-implementer-fix4-report.md` | 13217 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/02-implementer-fix4-task.md` | 4165 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/02-implementer-fix5-report.md` | 9889 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/02-implementer-fix5-task.md` | 3823 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/02-implementer-report.md` | 14770 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/02-implementer-task.md` | 15564 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix3-encoding-parse.txt` | 207 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix3-rig-exitcodes.txt` | 227 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix3-rig-ps51.txt` | 4887 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix3-rig-pwsh.txt` | 4887 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix3-stress-loop-ps51.txt` | 1898 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix3-stress-loop-pwsh.txt` | 1948 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix4-encoding-parse.txt` | 698 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix4-go-test.txt` | 1738 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix4-gofmt-build-vet.txt` | 144 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix4-matrix-recompute.txt` | 782 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix4-rig-exitcodes.txt` | 389 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix4-rig-ps51.txt` | 4997 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix4-rig-pwsh.txt` | 4997 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix5-encoding-parse.txt` | 514 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix5-matrix-recompute.txt` | 782 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix5-rig-exitcodes.txt` | 776 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix5-rig-ps51.txt` | 5236 | ② 实现任务 / 报告 / 原始日志 |
| `02-implement/fix5-rig-pwsh.txt` | 5236 | ② 实现任务 / 报告 / 原始日志 |
| `02-stop1/02-stop1-candidates.md` | 13488 | 停点 1 候选 / 裁定转录 |
| `02-stop1/02-stop1-ruling.md` | 2183 | 停点 1 候选 / 裁定转录 |
| `03-verify/03-contract-verify-report.md` | 30018 | ③ 契约事实核对（报告 / 任务 / 独立复算 / 原始输出） |
| `03-verify/03-tester-task.md` | 7153 | ③ 契约事实核对（报告 / 任务 / 独立复算 / 原始输出） |
| `03-verify/_independent_check.py` | 22567 | ③ 契约事实核对（报告 / 任务 / 独立复算 / 原始输出） |
| `03-verify/invoke-matrix-recheck.log` | 187 | ③ 契约事实核对（报告 / 任务 / 独立复算 / 原始输出） |
| `03-verify/rig-selftest-ps51.txt` | 4402 | ③ 契约事实核对（报告 / 任务 / 独立复算 / 原始输出） |
| `03-verify/rig-selftest-pwsh.txt` | 4402 | ③ 契约事实核对（报告 / 任务 / 独立复算 / 原始输出） |
| `03-verify/verdict-ps51.txt` | 374 | ③ 契约事实核对（报告 / 任务 / 独立复算 / 原始输出） |
| `03-verify/verdict-pwsh.txt` | 374 | ③ 契约事实核对（报告 / 任务 / 独立复算 / 原始输出） |
| `03-verify/verdict-recheck-ps51.txt` | 374 | ③ 契约事实核对（报告 / 任务 / 独立复算 / 原始输出） |
| `03-verify/verdict-recheck-pwsh.txt` | 374 | ③ 契约事实核对（报告 / 任务 / 独立复算 / 原始输出） |
| `04-integration/04-deviation-log.md` | 1922 | ④ 集成偏离 / 临时件纪律登记（D-1） |
| `04-integration/04-fix2-archive-loop10-ps51-churn-fail.txt` | 1589 | ④ 集成原始读数（fix2 归档压力） |
| `04-integration/04-fix2-archive-loop10-ps51-nodelete.txt` | 192 | ④ 集成原始读数（fix2 归档压力） |
| `04-integration/04-fix2-archive-verdict-ps51.txt` | 374 | ④ 集成原始读数（fix2 归档复算） |
| `04-integration/04-fix2-archive-verdict-pwsh.txt` | 374 | ④ 集成原始读数（fix2 归档复算） |
| `04-integration/04-fix2-rig-selftest-ps51-run1-flake.txt` | 5189 | ④ 集成原始读数（fix2 自测首跑瞬态） |
| `04-integration/04-fix3-archive-loop10-churn-ps51.txt` | 192 | ④ 集成原始读数（fix3 归档压力） |
| `04-integration/d1-temp-cleanup.txt` | 545 | ④ 集成 D-1 清理记录 |
| `04-reviews/01-role1-r1.md` | 9201 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/02-role1-r2.md` | 7292 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/05-pre-review-r1-low-closure.md` | 2500 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/05-pre-review-r1.md` | 14900 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/05-pre-review-r2.md` | 4533 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/06-independent-scan-r1-closure.md` | 2303 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/06-independent-scan-r1.md` | 3195 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/06-independent-scan-r2.md` | 2664 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/07-blind-review-closure.md` | 2435 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/07-blind-review.md` | 4624 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/07-final-review-sol-r1-closure.md` | 6280 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/07-final-review-sol-r1.md` | 6632 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/07-re-review-sol-r2-closure.md` | 3228 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/07-re-review-sol-r2.md` | 6729 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/07-re-review-sol-r3-closure.md` | 2637 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/07-re-review-sol-r3.md` | 4041 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/07-re-review-sol-r4.md` | 3219 | 审查件（逐字转录 / 闭合登记） |
| `04-reviews/08-cross-review-neon.md` | 20898 | 审查件（逐字转录 / 闭合登记） |
| `05-evidence/journal.jsonl` | 21962 | 规范证据 journal（50 条 prev 链） |
| `05-evidence/matrix/cut.json` | 17764 | 矩阵产物（plan / cut / reconcile / verdict / run.log） |
| `05-evidence/matrix/plan.json` | 7093 | 矩阵产物（plan / cut / reconcile / verdict / run.log） |
| `05-evidence/matrix/reconcile.json` | 397 | 矩阵产物（plan / cut / reconcile / verdict / run.log） |
| `05-evidence/matrix/run.log` | 59 | 矩阵产物（plan / cut / reconcile / verdict / run.log） |
| `05-evidence/matrix/verdict.json` | 1150 | 矩阵产物（plan / cut / reconcile / verdict / run.log） |
| `05-evidence/payload/launch-identity.bin` | 390 | 载荷夹具（实测字节 / SHA-256） |
| `05-evidence/payload/terminal-closure.bin` | 519 | 载荷夹具（实测字节 / SHA-256） |
| `05-evidence/premise.json` | 1308 | 规范证据 premise（19 字段） |
| `05-evidence/rounds/launch-identity-slot-created-1/marker.json` | 257 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-created-1/round.json` | 941 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-created-1/slot.bin` | 16 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-created-2/marker.json` | 257 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-created-2/round.json` | 941 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-created-2/slot.bin` | 16 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-created-3/marker.json` | 257 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-created-3/round.json` | 941 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-created-3/slot.bin` | 16 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-created-4/marker.json` | 257 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-created-4/round.json` | 941 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-created-4/slot.bin` | 16 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-created-5/marker.json` | 257 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-created-5/round.json` | 941 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-created-5/slot.bin` | 16 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-data-synced-1/marker.json` | 321 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-data-synced-1/round.json` | 953 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-data-synced-1/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-data-synced-2/marker.json` | 322 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-data-synced-2/round.json` | 954 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-data-synced-2/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-data-synced-3/marker.json` | 322 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-data-synced-3/round.json` | 954 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-data-synced-3/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-data-synced-4/marker.json` | 322 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-data-synced-4/round.json` | 954 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-data-synced-4/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-data-synced-5/marker.json` | 322 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-data-synced-5/round.json` | 954 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-data-synced-5/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-synced-1/marker.json` | 413 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-synced-1/round.json` | 971 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-synced-1/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-synced-2/marker.json` | 413 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-synced-2/round.json` | 971 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-synced-2/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-synced-3/marker.json` | 414 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-synced-3/round.json` | 972 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-synced-3/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-synced-4/marker.json` | 414 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-synced-4/round.json` | 972 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-synced-4/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-synced-5/marker.json` | 414 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-synced-5/round.json` | 972 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-synced-5/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-written-1/marker.json` | 377 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-written-1/round.json` | 975 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-written-1/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-written-2/marker.json` | 377 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-written-2/round.json` | 975 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-written-2/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-written-3/marker.json` | 375 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-written-3/round.json` | 973 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-written-3/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-written-4/marker.json` | 376 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-written-4/round.json` | 974 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-written-4/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-written-5/marker.json` | 377 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-written-5/round.json` | 975 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-header-written-5/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-written-1/marker.json` | 272 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-written-1/round.json` | 942 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-written-1/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-written-2/marker.json` | 272 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-written-2/round.json` | 942 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-written-2/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-written-3/marker.json` | 272 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-written-3/round.json` | 942 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-written-3/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-written-4/marker.json` | 272 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-written-4/round.json` | 942 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-written-4/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-written-5/marker.json` | 272 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-written-5/round.json` | 942 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/launch-identity-slot-written-5/slot.bin` | 406 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-created-1/marker.json` | 259 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-created-1/round.json` | 943 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-created-1/slot.bin` | 16 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-created-2/marker.json` | 259 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-created-2/round.json` | 943 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-created-2/slot.bin` | 16 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-created-3/marker.json` | 258 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-created-3/round.json` | 942 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-created-3/slot.bin` | 16 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-created-4/marker.json` | 259 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-created-4/round.json` | 943 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-created-4/slot.bin` | 16 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-created-5/marker.json` | 258 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-created-5/round.json` | 942 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-created-5/slot.bin` | 16 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-data-synced-1/marker.json` | 324 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-data-synced-1/round.json` | 956 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-data-synced-1/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-data-synced-2/marker.json` | 323 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-data-synced-2/round.json` | 955 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-data-synced-2/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-data-synced-3/marker.json` | 323 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-data-synced-3/round.json` | 955 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-data-synced-3/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-data-synced-4/marker.json` | 324 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-data-synced-4/round.json` | 956 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-data-synced-4/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-data-synced-5/marker.json` | 324 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-data-synced-5/round.json` | 956 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-data-synced-5/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-synced-1/marker.json` | 415 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-synced-1/round.json` | 973 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-synced-1/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-synced-2/marker.json` | 415 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-synced-2/round.json` | 973 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-synced-2/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-synced-3/marker.json` | 416 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-synced-3/round.json` | 974 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-synced-3/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-synced-4/marker.json` | 416 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-synced-4/round.json` | 974 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-synced-4/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-synced-5/marker.json` | 416 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-synced-5/round.json` | 974 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-synced-5/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-written-1/marker.json` | 378 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-written-1/round.json` | 976 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-written-1/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-written-2/marker.json` | 378 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-written-2/round.json` | 976 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-written-2/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-written-3/marker.json` | 379 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-written-3/round.json` | 977 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-written-3/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-written-4/marker.json` | 379 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-written-4/round.json` | 977 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-written-4/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-written-5/marker.json` | 378 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-written-5/round.json` | 976 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-header-written-5/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-written-1/marker.json` | 273 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-written-1/round.json` | 943 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-written-1/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-written-2/marker.json` | 273 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-written-2/round.json` | 943 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-written-2/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-written-3/marker.json` | 274 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-written-3/round.json` | 944 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-written-3/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-written-4/marker.json` | 273 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-written-4/round.json` | 943 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-written-4/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-written-5/marker.json` | 273 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-written-5/round.json` | 943 | 轮次证据（round / marker / slot） |
| `05-evidence/rounds/terminal-closure-slot-written-5/slot.bin` | 535 | 轮次证据（round / marker / slot） |
| `05-gates/build-final.txt` | 0 | ⑨ 终验日志（go build） |
| `05-gates/contracts-final.txt` | 454 | ⑨ 终验日志（contracts node --test） |
| `05-gates/frozen-baseline-sha256.txt` | 507824 | ⑨ 终验日志（冻结件基线 2,890） |
| `05-gates/gate-final-ci.txt` | 4156 | ⑨ 终验日志（门禁 ci 作用域） |
| `05-gates/gate-final-index.txt` | 11603 | ⑨ 终验日志（门禁 index 作用域） |
| `05-gates/gate-final-tree.txt` | 11606 | ⑨ 终验日志（门禁 tree 作用域） |
| `05-gates/gofmt-dot-final.txt` | 90 | ⑨ 终验日志（gofmt -l .） |
| `05-gates/gofmt-final.txt` | 0 | ⑨ 终验日志（gofmt -l internal cmd） |
| `05-gates/selftest-final.txt` | 82878 | ⑨ 终验日志（SELFTEST 849/849） |
| `05-gates/test-final.txt` | 1448 | ⑨ 终验日志（go test ./...） |
| `05-gates/test-p149-focused-final.txt` | 59 | ⑨ 终验日志（P149 聚焦测试） |
| `05-gates/tmp-cleanup-final.txt` | 399 | ⑧c tmp 清理记录 |
| `05-gates/vet-final.txt` | 0 | ⑨ 终验日志（go vet） |
| `05-gates/vet-linux-final.txt` | 0 | ⑨ 终验日志（GOOS=linux go vet） |
| `06-dispatch-receipts/01-role1-r1.md` | 1211 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/02-role1-r2.md` | 649 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/03-role3-r1.md` | 917 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/04-role5-r1.md` | 898 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/05-role5-r2.md` | 627 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/06-role6-r1.md` | 712 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/07-role2-fix1.md` | 878 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/08-role6-r2.md` | 703 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/09-blind-review.md` | 914 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/10-role7-sol-r1.md` | 995 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/11-role2-fix2.md` | 1027 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/12-role2-fix3.md` | 1224 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/13-role7-sol-r2.md` | 1112 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/14-role2-fix4.md` | 1146 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/15-role7-sol-r3.md` | 1136 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/16-role2-fix5.md` | 1136 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/17-role7-sol-r4.md` | 1067 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/18-cross-neon.md` | 1093 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/19-glm-batch1.md` | 978 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/20-docs-a.md` | 934 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/21-glm-batch2.md` | 841 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/22-glm-batch3.md` | 875 | 派单回执（OB-161 六字段） |
| `06-dispatch-receipts/23-docs-b.md` | 1111 | 派单回执（OB-161 六字段） |
| `06-glm/batch1-task.md` | 2362 | GLM batch1 任务 / 输出 |
| `06-glm/batch1.md` | 8046 | GLM batch1 任务 / 输出 |
| `06-glm/batch2-task.md` | 2067 | GLM batch2 任务 / 输出 |
| `06-glm/batch2.md` | 8858 | GLM batch2 任务 / 输出 |
| `06-glm/batch3-task.md` | 2496 | GLM batch3 任务 / 输出 |
| `06-glm/batch3.md` | 10731 | GLM batch3 任务 / 输出 |
| `freedom-list.md` | 2502 | 步骤 0 归档件（执行自由度清单审查副本） |
| `input-list.md` | 3369 | 步骤 0 归档件（判据输入清单） |