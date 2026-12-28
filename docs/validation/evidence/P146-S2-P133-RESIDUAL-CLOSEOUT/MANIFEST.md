# P146 S2-P133-RESIDUAL-CLOSEOUT 证据包 MANIFEST（⑧b 定稿；已按 ⑨ 门禁终稿日志最终字节重算）

- 切片：P146；日期：2026-12-28；性质：安全域实现 + 收口混合（P133 残余收口）。
- 证据根：`docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/`；报告对：`docs/validation/p146-s2-p133-residual-closeout{,_EN}.md`。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`；原始字节哈希，不含 `MANIFEST.md` 与校验件自身）。

## 归档说明

- 本清单为 ⑧b 定稿版本（步骤 0 初始件 + ① / ② / ③ / ④ / ⑤ / ⑥ / 盲审 / ⑦ / Neon / GLM batch1–3 / ⑨ 终态日志 / 回执归档件）；已按 ⑨ 门禁终稿日志最终字节重算。
- 回执：`06-dispatch-receipts/`（OB-161 六字段：role / model / stage / startedAt / reason / retryOf ）。
- `04-integration/` 读数早于 fix2/fix3；`05-gates/` 为 ⑨ 以 r3 终态重跑并落盘的终态读数（主控已按最终字节刷新三作用域门禁终稿日志与编码 / 审计 / 镜像读数后再次重算）。

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 16157 | 归档件 |
| `00-step0/baseline-summary.md` | 5533 | 归档件 |
| `00-step0/counts-baseline.txt` | 44 | 归档件 |
| `00-step0/gate-baseline-ci.txt` | 4504 | 归档件 |
| `00-step0/gate-baseline-index.txt` | 4032 | 归档件 |
| `00-step0/gate-baseline-tree.txt` | 4036 | 归档件 |
| `00-step0/protected-baseline-sha256.txt` | 631 | 归档件 |
| `00-step0/selftest-baseline.txt` | 82878 | 归档件 |
| `00-step0/tools-gates-baseline-sha256.txt` | 11450 | 归档件 |
| `01-plan/01-proposal-r1.md` | 32390 | 归档件 |
| `02-stop1/02-stop1-candidates.md` | 16244 | 归档件 |
| `02-stop1/02-stop1-ruling.md` | 3258 | 归档件 |
| `03-verify/tester-report-r1.md` | 16320 | 归档件 |
| `04-integration/contracts.txt` | 545 | 归档件 |
| `04-integration/gate-tree.txt` | 6491 | 归档件 |
| `04-integration/go-build.txt` | 33 | 归档件 |
| `04-integration/go-test-all.txt` | 1480 | 归档件 |
| `04-integration/go-vet-c6slot.txt` | 33 | 归档件 |
| `04-integration/go-vet-linux.txt` | 55 | 归档件 |
| `04-integration/go-vet.txt` | 33 | 归档件 |
| `04-integration/gofmt.txt` | 123 | 归档件 |
| `04-integration/integrity.txt` | 903 | 归档件 |
| `04-integration/ps-parser.txt` | 14 | 归档件 |
| `04-integration/run-integration.js` | 1607 | 归档件 |
| `04-reviews/05-code.diff` | 34923 | 归档件 |
| `04-reviews/05-pre-review-r1.md` | 8804 | 归档件 |
| `04-reviews/06-code-r2.diff` | 43371 | 归档件 |
| `04-reviews/06-independent-scan-r1.md` | 4064 | 归档件 |
| `04-reviews/07-blind-review-r1.md` | 5034 | 归档件 |
| `04-reviews/07-code-r3.diff` | 44920 | 归档件 |
| `04-reviews/07-final-review-sol-r1.md` | 12000 | 归档件 |
| `04-reviews/07-final-review-sol-r2.md` | 3493 | 归档件 |
| `04-reviews/07-final-review-sol-r3.md` | 2412 | 归档件 |
| `04-reviews/07-input-package.md` | 4002 | 归档件 |
| `04-reviews/08-cross-review-neon.md` | 19525 | 归档件 |
| `05-gates/build-final.txt` | 33 | 归档件 |
| `05-gates/contracts-final.txt` | 546 | 归档件 |
| `05-gates/dispatch-receipt-audit.txt` | 5366 | 归档件 |
| `05-gates/encoding-final.txt` | 25 | 归档件 |
| `05-gates/gate-final-ci.txt` | 4504 | 归档件 |
| `05-gates/gate-final-index.txt` | 9744 | 归档件 |
| `05-gates/gate-final-tree.txt` | 9747 | 归档件 |
| `05-gates/gofmt-final.txt` | 123 | 归档件 |
| `05-gates/gofmt-slice-final.txt` | 33 | 归档件 |
| `05-gates/hash-baseline-final.txt` | 389 | 归档件 |
| `05-gates/p133-frozen-final.txt` | 298 | 归档件 |
| `05-gates/protected-paths-final.txt` | 645 | 归档件 |
| `05-gates/ps-parser-final.txt` | 108 | 归档件 |
| `05-gates/report-mirror-final.txt` | 515 | 归档件 |
| `05-gates/selftest-final.txt` | 82912 | 归档件 |
| `05-gates/test-c6slot-final.txt` | 153 | 归档件 |
| `05-gates/test-default-all-final.txt` | 1479 | 归档件 |
| `05-gates/test-p133-verbose-final.txt` | 9928 | 归档件 |
| `05-gates/tmp-p135-final.txt` | 91 | 归档件 |
| `05-gates/vet-c6slot-final.txt` | 33 | 归档件 |
| `05-gates/vet-final.txt` | 33 | 归档件 |
| `05-gates/vet-linux-final.txt` | 33 | 归档件 |
| `06-dispatch-receipts/01-design.json` | 400 | 归档件 |
| `06-dispatch-receipts/02-fix1.json` | 279 | 归档件 |
| `06-dispatch-receipts/02-fix2.json` | 286 | 归档件 |
| `06-dispatch-receipts/02-fix3.json` | 310 | 归档件 |
| `06-dispatch-receipts/02-implement.json` | 326 | 归档件 |
| `06-dispatch-receipts/03-verify-r1.json` | 288 | 归档件 |
| `06-dispatch-receipts/05-pre-review-r1.json` | 269 | 归档件 |
| `06-dispatch-receipts/06-glm-batch1.json` | 248 | 归档件 |
| `06-dispatch-receipts/06-glm-batch2.json` | 267 | 归档件 |
| `06-dispatch-receipts/06-glm-batch3.json` | 263 | 归档件 |
| `06-dispatch-receipts/06-independent-scan-r1.json` | 299 | 归档件 |
| `06-dispatch-receipts/07-blind-review-r1.json` | 243 | 归档件 |
| `06-dispatch-receipts/07-cross-review-neon.json` | 285 | 归档件 |
| `06-dispatch-receipts/07-final-review-sol-r1.json` | 308 | 归档件 |
| `06-dispatch-receipts/07-final-review-sol-r2.json` | 268 | 归档件 |
| `06-dispatch-receipts/07-final-review-sol-r3.json` | 257 | 归档件 |
| `06-dispatch-receipts/08-docs-a.json` | 364 | 归档件 |
| `06-dispatch-receipts/08-docs-b.json` | 362 | 归档件 |
| `06-glm/batch1.md` | 6347 | 归档件 |
| `06-glm/batch2.md` | 12434 | 归档件 |
| `06-glm/batch3.md` | 11522 | 归档件 |
| `freedom-list.md` | 6907 | 归档件 |
| `input-list.md` | 5180 | 归档件 |
