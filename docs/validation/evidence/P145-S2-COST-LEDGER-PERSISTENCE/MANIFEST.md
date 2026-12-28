# P145 S2-COST-LEDGER-PERSISTENCE 证据包 MANIFEST（⑧b 定稿 + §11.2 回填重算）

- 切片：P145；日期：2026-12-28；性质：实现类（磁盘成本账本持久化）。
- 证据根：`docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/`；报告对：`docs/validation/p145-s2-cost-ledger-persistence{,_EN}.md`。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`；原始字节哈希，不含 `MANIFEST.md` 与校验件自身）。

## 归档说明

- 本清单为 ⑧b 定稿 + §11.2 回填重算版本；按最终字节重算。
- 回执：`06-dispatch-receipts/`（OB-161 六字段：role / model / stage / startedAt / reason / retryOf）。

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 16979 | 归档件 |
| `00-step0/baseline-summary.md` | 5490 | 归档件 |
| `00-step0/gate-baseline-ci.txt` | 4160 | 归档件 |
| `00-step0/gate-baseline-index.txt` | 4032 | 归档件 |
| `00-step0/gate-baseline-tree.txt` | 4036 | 归档件 |
| `00-step0/selftest-baseline.txt` | 82878 | 归档件 |
| `00-step0/tools-gates-baseline-sha256.txt` | 11450 | 归档件 |
| `01-plan/01-proposal-r1.md` | 31779 | 归档件 |
| `01-plan/01-proposal-r2.md` | 17204 | 归档件 |
| `02-stop1/02-stop1-candidates.md` | 14981 | 归档件 |
| `02-stop1/02-stop1-ruling.md` | 2719 | 归档件 |
| `03-verify/tester-report-r1.md` | 24903 | 归档件 |
| `03-verify/tester-report-r2.md` | 9834 | 归档件 |
| `04-integration/build.txt` | 7 | 归档件 |
| `04-integration/contracts.txt` | 518 | 归档件 |
| `04-integration/encoding.txt` | 8000 | 归档件 |
| `04-integration/final-diff.txt` | 95441 | 归档件 |
| `04-integration/final-state.md` | 2285 | 归档件 |
| `04-integration/final-untracked-diff.txt` | 102315 | 归档件 |
| `04-integration/final-untracked.txt` | 15085 | 归档件 |
| `04-integration/fix5-final-state.md` | 5427 | 归档件 |
| `04-integration/fix6-final-state.md` | 5498 | 归档件 |
| `04-integration/fix7-final-state.md` | 5787 | 归档件 |
| `04-integration/fix8-final-state.md` | 4516 | 归档件 |
| `04-integration/gofmt-slice.txt` | 7 | 归档件 |
| `04-integration/gofmt.txt` | 97 | 归档件 |
| `04-integration/hash-baseline-check.txt` | 1275 | 归档件 |
| `04-integration/index-state.txt` | 507 | 归档件 |
| `04-integration/protected-paths.txt` | 121 | 归档件 |
| `04-integration/summary.md` | 4015 | 归档件 |
| `04-integration/test-all.txt` | 1452 | 归档件 |
| `04-integration/test-p145-verbose.txt` | 7605 | 归档件 |
| `04-integration/vet-c6slot.txt` | 7 | 归档件 |
| `04-integration/vet-linux.txt` | 7 | 归档件 |
| `04-integration/vet.txt` | 7 | 归档件 |
| `04-reviews/05-pre-review-r1.md` | 13475 | 归档件 |
| `04-reviews/06-independent-scan-r1.md` | 2433 | 归档件 |
| `04-reviews/06-independent-scan-r2.md` | 3607 | 归档件 |
| `04-reviews/06-independent-scan-r3.md` | 4224 | 归档件 |
| `04-reviews/07-cross-review-neon.md` | 12404 | 归档件 |
| `04-reviews/07-final-review-sol-r1.md` | 13764 | 归档件 |
| `04-reviews/07-final-review-sol-r2.md` | 4916 | 归档件 |
| `04-reviews/07-final-review-sol-r3.md` | 4593 | 归档件 |
| `04-reviews/07-input-package.md` | 7282 | 归档件 |
| `04-reviews/07-neon-findings-disposition.md` | 2833 | 归档件 |
| `04-reviews/07-r2-input-package.md` | 7155 | 归档件 |
| `04-reviews/07-r3-findings-disposition.md` | 2836 | 归档件 |
| `04-reviews/07-r3-input-package.md` | 4332 | 归档件 |
| `05-gates/build-final.txt` | 7 | 归档件 |
| `05-gates/contracts-final.txt` | 518 | 归档件 |
| `05-gates/encoding-final.txt` | 14150 | 归档件 |
| `05-gates/gate-final-ci.txt` | 4160 | 归档件 |
| `05-gates/gate-final-index.txt` | 8954 | 归档件 |
| `05-gates/gate-final-tree.txt` | 8957 | 归档件 |
| `05-gates/gofmt-final.txt` | 97 | 归档件 |
| `05-gates/gofmt-slice-final.txt` | 7 | 归档件 |
| `05-gates/hash-baseline-final.txt` | 1275 | 归档件 |
| `05-gates/protected-paths-final.txt` | 121 | 归档件 |
| `05-gates/report-mirror-final.txt` | 545 | 归档件 |
| `05-gates/selftest-final.txt` | 82885 | 归档件 |
| `05-gates/test-default-all-final.txt` | 1451 | 归档件 |
| `05-gates/test-p145-verbose-final.txt` | 7606 | 归档件 |
| `05-gates/vet-c6slot-final.txt` | 7 | 归档件 |
| `05-gates/vet-final.txt` | 7 | 归档件 |
| `05-gates/vet-linux-final.txt` | 7 | 归档件 |
| `06-dispatch-receipts/01-design.json` | 668 | 归档件 |
| `06-dispatch-receipts/01-remediation-review.json` | 483 | 归档件 |
| `06-dispatch-receipts/02-fix1.json` | 464 | 归档件 |
| `06-dispatch-receipts/02-fix2.json` | 447 | 归档件 |
| `06-dispatch-receipts/02-fix3.json` | 505 | 归档件 |
| `06-dispatch-receipts/02-fix4.json` | 562 | 归档件 |
| `06-dispatch-receipts/02-fix5.json` | 584 | 归档件 |
| `06-dispatch-receipts/02-fix6.json` | 664 | 归档件 |
| `06-dispatch-receipts/02-fix7.json` | 668 | 归档件 |
| `06-dispatch-receipts/02-fix8.json` | 542 | 归档件 |
| `06-dispatch-receipts/02-implement.json` | 432 | 归档件 |
| `06-dispatch-receipts/03-verify-r1.json` | 437 | 归档件 |
| `06-dispatch-receipts/03-verify-r2.json` | 354 | 归档件 |
| `06-dispatch-receipts/05-pre-review-r1.json` | 449 | 归档件 |
| `06-dispatch-receipts/06-glm-batch1.json` | 489 | 归档件 |
| `06-dispatch-receipts/06-glm-batch2.json` | 504 | 归档件 |
| `06-dispatch-receipts/06-glm-batch3.json` | 455 | 归档件 |
| `06-dispatch-receipts/06-independent-scan-r1.json` | 380 | 归档件 |
| `06-dispatch-receipts/06-independent-scan-r2.json` | 511 | 归档件 |
| `06-dispatch-receipts/06-independent-scan-r3.json` | 428 | 归档件 |
| `06-dispatch-receipts/07-cross-review-neon.json` | 657 | 归档件 |
| `06-dispatch-receipts/07-final-review-sol-r1.json` | 576 | 归档件 |
| `06-dispatch-receipts/07-final-review-sol-r2.json` | 491 | 归档件 |
| `06-dispatch-receipts/07-final-review-sol-r3.json` | 582 | 归档件 |
| `06-dispatch-receipts/08-docs-a.json` | 449 | 归档件 |
| `06-dispatch-receipts/08-docs-b.json` | 440 | 归档件 |
| `06-glm/batch1.md` | 5158 | 归档件 |
| `06-glm/batch2.md` | 4479 | 归档件 |
| `06-glm/batch3.md` | 6053 | 归档件 |
| `freedom-list.md` | 6566 | 归档件 |
| `input-list.md` | 5106 | 归档件 |
