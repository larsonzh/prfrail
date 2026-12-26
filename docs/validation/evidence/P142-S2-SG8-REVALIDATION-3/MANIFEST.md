# P142 S2-SG8-REVALIDATION-3 证据包 MANIFEST（⑧b 定稿）

- 切片：P142；日期：2026-12-26 起，2026-12-27 收口；性质：S-G8 判定式第三次复验 + 环境前置登记（验证复验 + 条件实现类）。
- 证据根：`docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/`；报告对：`docs/validation/p142-s2-sg8-revalidation-3{,_EN}.md`。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`；原始字节哈希，不含 `MANIFEST.md` 与校验件自身）。

## 归档说明

- `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集只读复用、零改动；`03-p135-elevated/` 34 件（32 复制 + 2 派生）。
- probe 更名：`probe/main.go` → `03-p135-elevated/probe-main.raw.txt`（5023 B、144 处 CRLF；以既有 `docs/validation/evidence/**/*.raw.txt -text` 规则保真；SHA256 `2E08FB5F0F9BA75269743A66E707D983775A868D9AAB9A3D7C19045AEAF732F6`）。
- 34→32 去重：`inputs/authorization.json`、`inputs/cost.json` 与 `run-root/authorization-ledger.jsonl`、`run-root/cost-ledger.json` 逐字节相同，未重复复制。
- 对账件 §3 登记转录件四处瑕疵 (i)–(iv)，§4 登记 rerun6 未 revert 残留与 `zero-difference` 相对 rerun7 基线口径。
- 回执 22 件在 `06-dispatch-receipts/`；`06-glm-batch1.json` 源 CRLF 已归一无 BOM + LF（内容不变）；`06-glm/batch1.md` 归一为 BOM + LF；`06-glm/` 含 `batch1.md` / `batch2.md` / `batch3.md`。
- `05-gates/`：04 日志 9 件 + 终稿日志（命令复验 8 件 + gate-final 3 件 + encoding-final 1 件，由 ⑧b 收尾固定点补齐）。
- 本清单为 ⑧b 定稿。

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 18414 | 归档件 |
| `00-step0/baseline-summary.md` | 2907 | 归档件 |
| `00-step0/gate-baseline-ci.txt` | 6491 | 归档件 |
| `00-step0/gate-baseline-index.txt` | 4030 | 归档件 |
| `00-step0/gate-baseline-tree.txt` | 4033 | 归档件 |
| `00-step0/selftest-baseline.txt` | 82878 | 归档件 |
| `01-plan/01-proposal-r1.md` | 43325 | 归档件 |
| `02-stop1/02-stop1-candidates.md` | 13181 | 归档件 |
| `02-stop1/02-stop1-ruling.md` | 3161 | 归档件 |
| `03-p135-elevated/02-transcript-20261224.txt` | 9435 | 归档件 |
| `03-p135-elevated/03-transcript-20261226.txt` | 30752 | 归档件 |
| `03-p135-elevated/acl-apply-result.json` | 2566 | 归档件 |
| `03-p135-elevated/acl-baseline.json` | 2388 | 归档件 |
| `03-p135-elevated/acl-revert-diff.txt` | 26 | 归档件 |
| `03-p135-elevated/acl-revert-result.json` | 1845 | 归档件 |
| `03-p135-elevated/final-error.json` | 510 | 归档件（终局 JSON 派生件） |
| `03-p135-elevated/inputs/availability.json` | 572 | 归档件 |
| `03-p135-elevated/inputs/capability.json` | 2994 | 归档件 |
| `03-p135-elevated/inputs/chain.json` | 1093 | 归档件 |
| `03-p135-elevated/inputs/enforcement.json` | 1314 | 归档件 |
| `03-p135-elevated/inputs/probe-permit6.marker` | 153 | 归档件 |
| `03-p135-elevated/inputs/request.json` | 1298 | 归档件 |
| `03-p135-elevated/probe-main.raw.txt` | 5023 | 归档件（probe 复制件，CRLF 保真） |
| `03-p135-elevated/run-root/authorization-ledger.jsonl` | 923 | 归档件 |
| `03-p135-elevated/run-root/completion.slot` | 16 | 归档件 |
| `03-p135-elevated/run-root/cost-ledger.json` | 1781 | 归档件 |
| `03-p135-elevated/run-root/launch-intent.slot` | 831 | 归档件 |
| `03-p135-elevated/run-root/lease.json` | 414 | 归档件 |
| `03-p135-elevated/run-root/managed-process.identity.json` | 44 | 归档件 |
| `03-p135-elevated/run-root/ownership.json` | 316 | 归档件 |
| `03-p135-elevated/run-root/policy-anchor.json` | 533 | 归档件 |
| `03-p135-elevated/run-root/policy-body.json` | 387 | 归档件 |
| `03-p135-elevated/run-root/prebuild-set.jsonl` | 264 | 归档件 |
| `03-p135-elevated/run-root/request.slot` | 1141 | 归档件 |
| `03-p135-elevated/run-root/runs/events.jsonl` | 45 | 归档件 |
| `03-p135-elevated/run-root/runs/logs/stderr.log` | 23 | 归档件 |
| `03-p135-elevated/run-root/runs/logs/stdout.log` | 23 | 归档件 |
| `03-p135-elevated/run-root/runs/stub-child.pid` | 0 | 归档件 |
| `03-p135-elevated/run-root/runs/stub.pid` | 5 | 归档件 |
| `03-p135-elevated/run-root/runs/usage.json` | 39 | 归档件 |
| `03-p135-elevated/run-root/state-events.jsonl` | 6153 | 归档件 |
| `03-p135-elevated/run-root/terminal-intent.slot` | 16 | 归档件 |
| `03-p135-elevated/slot-payloadlen-reconciliation.md` | 13853 | 归档件（槽位对账与四处瑕疵登记） |
| `03-verify/03-fact-check-report.md` | 26797 | 归档件 |
| `04-reviews/05-input-changes.diff` | 401761 | 归档件 |
| `04-reviews/05-input-docs.diff` | 81110 | 归档件 |
| `04-reviews/05-input-package.md` | 15530 | 归档件 |
| `04-reviews/05-pre-review-r1.md` | 13248 | 归档件 |
| `04-reviews/06-independent-scan-r1.md` | 3293 | 归档件 |
| `04-reviews/06-independent-scan-r2.md` | 3679 | 归档件 |
| `04-reviews/07-blind-review.md` | 2524 | 归档件 |
| `04-reviews/07-cross-review-neon.md` | 27130 | 归档件 |
| `04-reviews/07-final-review-sol-r1.md` | 9929 | 归档件 |
| `04-reviews/07-final-review-sol-r2.md` | 5969 | 归档件 |
| `04-reviews/07-final-review-sol-r3.md` | 8567 | 归档件 |
| `04-reviews/07-input-changes-r2.diff` | 452871 | 归档件 |
| `04-reviews/07-input-changes-r3.diff` | 459673 | 归档件 |
| `04-reviews/07-input-changes.diff` | 437456 | 归档件 |
| `05-gates/build-04.txt` | 0 | 归档件 |
| `05-gates/build-final.txt` | 9 | 归档件（终稿命令复验日志） |
| `05-gates/contracts-04.txt` | 455 | 归档件 |
| `05-gates/contracts-final.txt` | 461 | 归档件（终稿命令复验日志） |
| `05-gates/encoding-final.txt` | 49 | 归档件（终稿编码扫描日志） |
| `05-gates/gate-final-ci.txt` | 6500 | 归档件（终稿 ci 作用域门禁日志） |
| `05-gates/gate-final-index.txt` | 10740 | 归档件（终稿 index 作用域门禁日志） |
| `05-gates/gate-final-tree.txt` | 10743 | 归档件（终稿 tree 作用域门禁日志） |
| `05-gates/gate-index-04.txt` | 17653 | 归档件 |
| `05-gates/gofmt-04.txt` | 0 | 归档件 |
| `05-gates/gofmt-final.txt` | 9 | 归档件（终稿命令复验日志） |
| `05-gates/selftest-04.txt` | 82878 | 归档件 |
| `05-gates/selftest-final.txt` | 82887 | 归档件（终稿命令复验日志） |
| `05-gates/test-c6slot-all-04.txt` | 1150 | 归档件 |
| `05-gates/test-c6slot-all-final.txt` | 1159 | 归档件（终稿命令复验日志） |
| `05-gates/test-default-all-04.txt` | 1150 | 归档件 |
| `05-gates/test-default-all-final.txt` | 1159 | 归档件（终稿命令复验日志） |
| `05-gates/vet-04.txt` | 0 | 归档件 |
| `05-gates/vet-final.txt` | 9 | 归档件（终稿命令复验日志） |
| `05-gates/vet-linux-04.txt` | 0 | 归档件 |
| `05-gates/vet-linux-final.txt` | 9 | 归档件（终稿命令复验日志） |
| `06-dispatch-receipts/01-design.json` | 597 | 归档件 |
| `06-dispatch-receipts/02-blindfix.json` | 465 | 归档件 |
| `06-dispatch-receipts/02-fix-glm.json` | 448 | 归档件（② fix-glm 回执） |
| `06-dispatch-receipts/02-fix-neon.json` | 737 | 归档件 |
| `06-dispatch-receipts/02-fix-sol-r1.json` | 535 | 归档件 |
| `06-dispatch-receipts/02-fix-sol-r2.json` | 411 | 归档件 |
| `06-dispatch-receipts/02-fix-sol-r3.json` | 536 | 归档件 |
| `06-dispatch-receipts/02-stop1-docs.json` | 587 | 归档件 |
| `06-dispatch-receipts/03-fact-check.json` | 456 | 归档件 |
| `06-dispatch-receipts/05-pre-review-r1.json` | 488 | 归档件 |
| `06-dispatch-receipts/06-glm-batch1.json` | 356 | 归档件 |
| `06-dispatch-receipts/06-glm-batch2.json` | 479 | 归档件（GLM batch2 回执） |
| `06-dispatch-receipts/06-glm-batch3.json` | 324 | 归档件（GLM batch3 回执） |
| `06-dispatch-receipts/06-independent-scan-r1.json` | 430 | 归档件 |
| `06-dispatch-receipts/06-independent-scan-r2.json` | 361 | 归档件 |
| `06-dispatch-receipts/07-blind-review.json` | 580 | 归档件 |
| `06-dispatch-receipts/07-cross-review-neon.json` | 707 | 归档件 |
| `06-dispatch-receipts/07-final-review-sol-r1.json` | 687 | 归档件 |
| `06-dispatch-receipts/07-final-review-sol-r2.json` | 532 | 归档件 |
| `06-dispatch-receipts/07-final-review-sol-r3.json` | 534 | 归档件 |
| `06-dispatch-receipts/08-docs-a.json` | 498 | 归档件（⑧a 报告初稿回执） |
| `06-dispatch-receipts/08-docs-b.json` | 516 | 归档件（⑧b 报告定稿回执） |
| `06-glm/batch1.md` | 11246 | 归档件（GLM batch1 报告） |
| `06-glm/batch2.md` | 9343 | 归档件（GLM batch2 报告对镜像比对报告） |
| `06-glm/batch3.md` | 9609 | 归档件（GLM batch3 台账 / DEV_PLAN / ADR 一致性报告） |
| `freedom-list.md` | 5426 | 归档件 |
| `input-list.md` | 3825 | 归档件 |
