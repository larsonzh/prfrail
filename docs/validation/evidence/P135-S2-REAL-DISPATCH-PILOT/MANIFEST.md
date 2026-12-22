# P135 S2-REAL-DISPATCH-PILOT 证据包 MANIFEST

- 切片：P135；日期：2026-12-22；性质：实现/试点类（含用户执行 UNCOVERED 腿）。
- 证据根：`docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/`；配套报告：`docs/validation/p135-s2-real-dispatch-pilot.md`（+ `_EN.md`）。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`；原始字节哈希，不含 `MANIFEST.md` 与校验件自身）。
- 归档载荷：存档条目清单如下（不含 `MANIFEST.md` 与 `SHA256SUMS.txt`）。

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 14186 | 起跑消息（逐字落盘） |
| `00-step0/gate-ci.txt` | 4712 | 步骤 0 ci 作用域门禁读数 |
| `00-step0/gate-index.txt` | 4029 | 步骤 0 index 作用域门禁读数 |
| `00-step0/gate-tree.txt` | 4033 | 步骤 0 tree 作用域门禁读数 |
| `00-step0/selftest.txt` | 82878 | 步骤 0 SELFTEST 读数 |
| `00-step0/step0-baseline.md` | 676 | 步骤 0 基线摘要 |
| `01-plan/01-proposal-r1.md` | 19687 | ① 实现方案书 |
| `02-stop1/02-medium-ruling.md` | 2543 | Medium 口径用户裁定转录 |
| `02-stop1/02-stop1-candidates.md` | 7069 | 停点 1 五项候选 |
| `02-stop1/02-stop1-ruling.md` | 4787 | 停点 1 用户裁定转录 |
| `03-preimpl/03-precheck-r1.md` | 9629 | ③ 实现前核查报告 r1 |
| `03-preimpl/03-precheck-r2.md` | 3238 | ③ 实现前核查复验报告 r2 |
| `03-preimpl/03-secedit-sebatchlogonright.txt` | 847 | 提升会话 secedit 导出片段（首份，SeBatchLogonRight 行） |
| `03-verify/03-verify-r1.md` | 6091 | ③ 契约事实核对报告 r1 |
| `04-local/go-build.txt` | 8 | ④ 本地验证读数 |
| `04-local/go-test-console-c6slot-identity.txt` | 65 | ④ 本地验证读数 |
| `04-local/go-test-console-identity.txt` | 65 | ④ 本地验证读数 |
| `04-local/go-test-console.txt` | 66 | ④ 本地验证读数 |
| `04-local/go-vet-c6slot.txt` | 8 | ④ 本地验证读数 |
| `04-local/go-vet-linux.txt` | 8 | ④ 本地验证读数 |
| `04-local/go-vet.txt` | 8 | ④ 本地验证读数 |
| `04-local/gofmt.txt` | 8 | ④ 本地验证读数 |
| `04-reviews/05-pre-review-r1.md` | 4374 | 审查件 / 处置记录 |
| `04-reviews/06-scan-r1.md` | 2132 | 审查件 / 处置记录 |
| `04-reviews/07-blind-review-r1.md` | 4662 | 审查件 / 处置记录 |
| `04-reviews/07-final-review-r1-disposition.md` | 4064 | 审查件 / 处置记录 |
| `04-reviews/07-final-review-r1.md` | 5125 | 审查件 / 处置记录 |
| `04-reviews/07-final-review-r2-ruling.md` | 2392 | 审查件 / 处置记录 |
| `04-reviews/07-final-review-r2.md` | 3974 | 审查件 / 处置记录 |
| `04-reviews/07-final-review-r3.md` | 2459 | 审查件 / 处置记录 |
| `04-reviews/07-final-review-r4.md` | 751 | 审查件 / 处置记录 |
| `04-reviews/08-neon-cross-r1-disposition.md` | 1459 | 审查件 / 处置记录 |
| `04-reviews/08-neon-cross-r1.md` | 9875 | 审查件 / 处置记录 |
| `05-gates/final/c6slot-build.txt` | 0 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/contracts-npm-test.txt` | 513 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/gate-ci.txt` | 4712 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/gate-index.txt` | 6850 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/gate-tree.txt` | 6853 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/git-diff-cached-check.txt` | 0 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/git-diff-cached-names.txt` | 6449 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/git-diff-cached-numstat.txt` | 6832 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/go-build.txt` | 0 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/go-test-console-c6slot-identity.txt` | 57 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/go-test-console-identity.txt` | 57 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/go-test-default-all.txt` | 1294 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/go-vet-c6slot.txt` | 0 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/go-vet-linux.txt` | 0 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/go-vet.txt` | 0 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/gofmt.txt` | 0 | ⑨ 收口验证读数（最终暂存集） |
| `05-gates/final/selftest.txt` | 82878 | ⑨ 收口验证读数（最终暂存集） |
| `06-dispatch-receipts/01-proposal-r1.json` | 423 | 派单回执（JSON） |
| `06-dispatch-receipts/02-implement-fix1.json` | 395 | 派单回执（JSON） |
| `06-dispatch-receipts/02-implement-r1.json` | 465 | 派单回执（JSON） |
| `06-dispatch-receipts/03-preimpl-r1.json` | 460 | 派单回执（JSON） |
| `06-dispatch-receipts/03-preimpl-r2.json` | 433 | 派单回执（JSON） |
| `06-dispatch-receipts/03-verify-r1.json` | 419 | 派单回执（JSON） |
| `06-dispatch-receipts/05-pre-review-r1.json` | 380 | 派单回执（JSON） |
| `06-dispatch-receipts/06-scan-r1.json` | 340 | 派单回执（JSON） |
| `06-dispatch-receipts/07-blind-review-r1.json` | 359 | 派单回执（JSON） |
| `06-dispatch-receipts/07-final-review-r1.json` | 363 | 派单回执（JSON） |
| `06-dispatch-receipts/07-final-review-r2.json` | 372 | 派单回执（JSON） |
| `06-dispatch-receipts/07-final-review-r3.json` | 410 | 派单回执（JSON） |
| `06-dispatch-receipts/07-final-review-r4.json` | 429 | 派单回执（JSON） |
| `06-dispatch-receipts/08-docs-a-r1.json` | 318 | 派单回执（JSON） |
| `06-dispatch-receipts/08-docs-b-r1.json` | 385 | 派单回执（JSON） |
| `06-dispatch-receipts/08-neon-cross-r1.json` | 404 | 派单回执（JSON） |
| `09-elevated/README.md` | 5160 | 提升腿执行指引（用户执行，UNCOVERED） |
| `freedom-list.md` | 4799 | 执行自由度清单 |
| `input-list.md` | 3192 | 输入清单 |
| `09-elevated/01-real-dispatch-transcript.txt` | 5453 | 提升腿执行转录（C0–C8，用户执行；部分执行+结构性阻断） |
