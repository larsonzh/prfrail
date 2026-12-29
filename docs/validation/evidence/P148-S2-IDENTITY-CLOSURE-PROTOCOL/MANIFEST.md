# P148 S2-IDENTITY-CLOSURE-PROTOCOL 证据包 MANIFEST（⑧b 定稿）

- 切片：P148；日期：2026-12-29；性质：协议修订类 docs-only（identity/closure 记录类纳入 C6 预建槽容器 / 发布点协议）。
- 证据根：`docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/`；报告对：`docs/validation/p148-s2-identity-closure-protocol{,_EN}.md`。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`；原始字节哈希，不含 `MANIFEST.md` 与校验件自身）；MANIFEST ≡ SHA256SUMS ≡ 包内 payload。
- §1.7.3 自由度清单固定路径件在包外：`docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL-freedom-list.md`（与包内 `freedom-list.md` 同字节）。

## 归档说明

- 本清单为 ⑧b 定稿版本（步骤 0 三件套 + 00-step0 / 01-plan / 02-stop1 / 02-contract / 03-verify / 04-reviews / 05-gates / 06-dispatch-receipts / 06-glm 全部归档件）；按最终字节重算。
- 回执：`06-dispatch-receipts/`（OB-161 六字段：role / model / stage / startedAt / reason / retryOf）；`04-reviews/` 为会话日志逐字转录；`06-glm/` 为 GLM 三批逐字输出；`05-gates/` 为 ⑨ 终验日志与冻结件基线散列。

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 17222 | 归档件 |
| `00-step0/gate-baseline-ci.txt` | 4158 | 归档件 |
| `00-step0/gate-baseline-index.txt` | 4033 | 归档件 |
| `00-step0/gate-baseline-tree.txt` | 4036 | 归档件 |
| `00-step0/selftest-baseline.txt` | 82878 | 归档件 |
| `01-plan/01-proposal-r1.md` | 42143 | 归档件 |
| `02-contract/contract-revision-record.md` | 10699 | 归档件 |
| `02-contract/contracts.diff` | 101972 | 归档件 |
| `02-stop1/02-stop1-candidates.md` | 10328 | 归档件 |
| `02-stop1/02-stop1-ruling.md` | 4487 | 归档件 |
| `03-verify/tester-report.md` | 7461 | 归档件 |
| `04-reviews/01-architect-r1.md` | 12934 | 归档件 |
| `04-reviews/02-architect-r2.md` | 5011 | 归档件 |
| `04-reviews/04-pre-review-r1.md` | 7076 | 归档件 |
| `04-reviews/05-pre-review-r2.md` | 10181 | 归档件 |
| `04-reviews/06-independent-scan-r1.md` | 6311 | 归档件 |
| `04-reviews/07-independent-scan-r2.md` | 3867 | 归档件 |
| `04-reviews/08-independent-scan-r3.md` | 3494 | 归档件 |
| `04-reviews/09-blind-review-r1.md` | 1521 | 归档件 |
| `04-reviews/10-final-review-r1.md` | 6221 | 归档件 |
| `04-reviews/11-re-review-r1.md` | 6455 | 归档件 |
| `04-reviews/12-re-review-r2.md` | 5132 | 归档件 |
| `04-reviews/13-cross-review-neon.md` | 15752 | 归档件 |
| `05-gates/build-final.txt` | 0 | 归档件 |
| `05-gates/contracts-final.txt` | 455 | 归档件 |
| `05-gates/frozen-baseline-sha256.txt` | 497123 | 归档件 |
| `05-gates/gate-final-ci.txt` | 4157 | 归档件 |
| `05-gates/gate-final-index.txt` | 8657 | 归档件 |
| `05-gates/gate-final-tree.txt` | 8660 | 归档件 |
| `05-gates/gofmt-final.txt` | 90 | 归档件 |
| `05-gates/selftest-final.txt` | 82878 | 归档件 |
| `05-gates/test-final.txt` | 1444 | 归档件 |
| `05-gates/test-guard-rerun1.txt` | 55 | 归档件 |
| `05-gates/test-run1-flake.txt` | 1835 | 归档件 |
| `05-gates/vet-final.txt` | 0 | 归档件 |
| `05-gates/vet-linux-final.txt` | 0 | 归档件 |
| `06-dispatch-receipts/01-role1-r1.md` | 1903 | 归档件 |
| `06-dispatch-receipts/02-role1-r2.md` | 1740 | 归档件 |
| `06-dispatch-receipts/03-role3.md` | 1602 | 归档件 |
| `06-dispatch-receipts/04-role5-r1.md` | 2283 | 归档件 |
| `06-dispatch-receipts/05-role5-r2.md` | 3431 | 归档件 |
| `06-dispatch-receipts/06-role6-r1.md` | 2169 | 归档件 |
| `06-dispatch-receipts/07-role6-r2.md` | 1885 | 归档件 |
| `06-dispatch-receipts/08-blind-r1.md` | 1885 | 归档件 |
| `06-dispatch-receipts/09-role6-r3.md` | 1843 | 归档件 |
| `06-dispatch-receipts/10-role7-r1.md` | 3749 | 归档件 |
| `06-dispatch-receipts/11-role7-r2.md` | 3091 | 归档件 |
| `06-dispatch-receipts/12-role7-r3.md` | 2131 | 归档件 |
| `06-dispatch-receipts/13-cross-neon.md` | 2740 | 归档件 |
| `06-dispatch-receipts/14-glm-batch1.md` | 1206 | 归档件 |
| `06-dispatch-receipts/15-glm-batch2.md` | 1125 | 归档件 |
| `06-dispatch-receipts/16-glm-batch3.md` | 1360 | 归档件 |
| `06-dispatch-receipts/17-docs-a.md` | 1703 | 归档件 |
| `06-dispatch-receipts/18-docs-b.md` | 1795 | 归档件 |
| `06-glm/batch1.md` | 9657 | 归档件 |
| `06-glm/batch2.md` | 8531 | 归档件 |
| `06-glm/batch3.md` | 11221 | 归档件 |
| `freedom-list.md` | 3051 | 归档件 |
| `input-list.md` | 2775 | 归档件 |
