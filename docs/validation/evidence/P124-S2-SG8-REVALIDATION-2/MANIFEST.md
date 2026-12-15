# P124 `S2-SG8-REVALIDATION-2` 证据包 MANIFEST

- 切片：P124；日期：2026-12-15；性质：验证复验 + 条件实现（停点 1 裁定 a1+a4，零生产实现、零契约、零门表、零 schema；另含用户裁定的 §12.4 不升版登记）。
- 证据根：`docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/`；配套报告：`docs/validation/s2-sg8-revalidation-2.md`（+ `_EN.md`）。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`；原始字节哈希，不含 `MANIFEST.md` 与校验件自身）。

## 关键结论

- 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = **false**（P1/P2/P3 均不成立；P1 仅装配半面在库）；S-G8 维持 blocked，不宣称解锁；结论交 S2 前重评。
- 七项口径：① host-auth `ai check` 通过（探针 1/20，剩 19）；② R-1 不可执行；③–⑦ 结构性不可执行（fail-closed 归因）。
- 四反例全量：守恒 / 身份回归 / S1 同身份对照 / 平台等价；提升腿 pending（用户执行一次回传），UNCOVERED 照实标注。
- 审查链：⑤ r1→r2 PASS；⑥ r1 FINDINGS→r2 PASS（UNCOVERED 提升腿）；盲审 PASS WITH FIXES；⑦ Sol r1–r5 均 FINDINGS（r5 为额度外，新窗口第 1 例；M1/M2/L1 闭环、残留 2 Medium README-only 由裁定 B 主控亲修、免 r6、独立性降低、不得作先例）；Neon 交叉 `CROSS-REVIEW: FINDINGS`（3 Medium + 4 Low）按用户裁定修复后继续；OB-159 登记（§7.8.5 五字段）。
- 账目：R = 0、D = 0；无 VM、无代理；无 commit/push（停于 ⑩ 报授权）。

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 11047 | 步骤 0 简报（起跑消息逐字） |
| `01-plan/01-revalidation-plan.md` | 13998 | ① 复验方案书 |
| `02-stop1/02-stop1-candidates.md` | 4583 | 停点 1 候选与用户裁定转录 |
| `02-stop1/02-stop1-ruling.md` | 2253 | 停点 1 候选与用户裁定转录 |
| `03-byok/00-byok-credential-recheck.raw` | 285 | BYOK 禁闭只读预检（R-1） |
| `03-byok/00-byok-credential-recheck.txt` | 1047 | BYOK 禁闭只读预检（R-1） |
| `03-ce/ce1/ce1-conservation.md` | 3306 | 四反例① 守恒（restricted ACCEPT/REFUSE） |
| `03-ce/ce1/ce1-restricted-conservation.raw` | 391 | 四反例① 守恒（restricted ACCEPT/REFUSE） |
| `03-ce/ce2/ce2-adapters-leg.raw` | 1747 | 四反例② 身份回归（非提升腿） |
| `03-ce/ce2/ce2-adapters-p123.raw` | 567 | 四反例② 身份回归（非提升腿） |
| `03-ce/ce2/ce2-console-p123.raw` | 472 | 四反例② 身份回归（非提升腿） |
| `03-ce/ce2/ce2-guard-leg.raw` | 2390 | 四反例② 身份回归（非提升腿） |
| `03-ce/ce2/ce2-nonElevated.txt` | 4629 | 四反例② 身份回归（非提升腿） |
| `03-ce/ce3/ce3-00-guard-precheck.raw` | 1372 | 四反例③ S1 同身份对照与摘要根因 |
| `03-ce/ce3/ce3-00b-guard-precheck-rerun.raw` | 1372 | 四反例③ S1 同身份对照与摘要根因 |
| `03-ce/ce3/ce3-00c-guard-precheck-altpath.raw` | 1392 | 四反例③ S1 同身份对照与摘要根因 |
| `03-ce/ce3/ce3-03-digest-root-cause.md` | 2599 | 四反例③ S1 同身份对照与摘要根因 |
| `03-ce/ce3/guardprobe/main.go` | 2261 | 四反例③ S1 同身份对照与摘要根因 |
| `03-ce/ce4/ce4-platform-check.md` | 1933 | 四反例④ 平台等价说明 |
| `03-precheck/01-pinned-cli-recheck.raw` | 187 | 预检脚本与捕获（host-auth 已消毒） |
| `03-precheck/01-pinned-cli-recheck.txt` | 798 | 预检脚本与捕获（host-auth 已消毒） |
| `03-precheck/02-host-auth-credential-recheck.raw` | 213 | 预检脚本与捕获（host-auth 已消毒） |
| `03-precheck/02-host-auth-credential-recheck.txt` | 845 | 预检脚本与捕获（host-auth 已消毒） |
| `03-precheck/03-install-source-precheck.raw` | 711 | 预检脚本与捕获（host-auth 已消毒） |
| `03-precheck/03-install-source-precheck.txt` | 1311 | 预检脚本与捕获（host-auth 已消毒） |
| `03-precheck/04-admin-install-dir-precheck.raw` | 711 | 预检脚本与捕获（host-auth 已消毒） |
| `03-precheck/04-admin-install-dir-precheck.txt` | 1335 | 预检脚本与捕获（host-auth 已消毒） |
| `03-precheck/05-connectivity-precheck.raw` | 1360 | 预检脚本与捕获（host-auth 已消毒） |
| `03-precheck/05-connectivity-precheck.txt` | 1761 | 预检脚本与捕获（host-auth 已消毒） |
| `03-precheck/compose.ps1` | 5861 | 预检脚本与捕获（host-auth 已消毒） |
| `03-precheck/precheck.ps1` | 3630 | 预检脚本与捕获（host-auth 已消毒） |
| `03-run/01-stdout.raw` | 790 | ③ 运行证据（探针①、七项口径、tester 报告） |
| `03-run/01-stdout.txt` | 1630 | ③ 运行证据（探针①、七项口径、tester 报告） |
| `03-run/02-stderr.raw` | 0 | ③ 运行证据（探针①、七项口径、tester 报告） |
| `03-run/02-stderr.txt` | 661 | ③ 运行证据（探针①、七项口径、tester 报告） |
| `03-run/03-tester-report.md` | 5751 | ③ 运行证据（探针①、七项口径、tester 报告） |
| `03-run/ai-install-source-proof.json` | 546 | ③ 运行证据（探针①、七项口径、tester 报告） |
| `03-run/availability.json` | 597 | ③ 运行证据（探针①、七项口径、tester 报告） |
| `03-run/chain-host.json` | 1132 | ③ 运行证据（探针①、七项口径、tester 报告） |
| `03-run/compose-run.js` | 2474 | ③ 运行证据（探针①、七项口径、tester 报告） |
| `03-run/probe-ledger.md` | 1979 | ③ 运行证据（探针①、七项口径、tester 报告） |
| `03-run/README.md` | 1199 | ③ 运行证据（探针①、七项口径、tester 报告） |
| `03-run/run-probe.cmd` | 655 | ③ 运行证据（探针①、七项口径、tester 报告） |
| `03-run/seven-items.md` | 5293 | ③ 运行证据（探针①、七项口径、tester 报告） |
| `04-reviews/01-arch-design-raw.md` | 10201 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/03-glm-batch1.md` | 3488 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/03-glm-batch2.md` | 3335 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/04-pre-review-r1.md` | 4168 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/05-pre-review-r2.md` | 2035 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/06-independent-scan-r1.md` | 2438 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/07-independent-scan-r2.md` | 1225 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/08-blind-review-codex.md` | 3929 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/09-final-review-sol-r1.md` | 3415 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/11-sol-r1-remediation.md` | 12258 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/12-final-review-sol-r2.md` | 4218 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/13-final-review-sol-r3.md` | 2550 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/14-final-review-sol-r4.md` | 1858 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/15-r4-remediation-package.md` | 13093 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/16-final-review-sol-r5.md` | 1319 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/17-neon-cross-input.md` | 3418 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/18-neon-cross-review.md` | 9848 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/19-docs-8a.md` | 1951 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/20-advisor-glm-batch3.md` | 3841 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/dispatch-audit.js` | 3496 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/input-package-shared.md` | 6487 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/make-r4-package.js` | 6359 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/make-r5-check.js` | 8763 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/r4-before/README.md` | 7021 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/r4-before/run-elevated.ps1` | 16925 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/r5-before/README.md` | 8608 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `04-reviews/r5-before/run-elevated.ps1` | 17195 | 审查链逐字归档/输入包/整改记录/机械脚本 |
| `05-elevated/elevated-refused-non-elevated.txt` | 95 | 提升腿命令包（README/脚本/非提升拒绝证据） |
| `05-elevated/non-elevated-skip.raw` | 349 | 提升腿命令包（README/脚本/非提升拒绝证据） |
| `05-elevated/README.md` | 9634 | 提升腿命令包（README/脚本/非提升拒绝证据） |
| `05-elevated/run-elevated.ps1` | 17195 | 提升腿命令包（README/脚本/非提升拒绝证据） |
| `05-gates/04-local-validation-go1.22.12.txt` | 2167 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/04-local-validation-go1.27.0.txt` | 2166 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/04-local-validation.txt` | 2167 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/04b-go-toolchain-evidence.txt` | 241 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/08-step0-baseline-ci.txt` | 4415 | 步骤 0 三作用域基线读数（原样） |
| `05-gates/08-step0-baseline-index.txt` | 4026 | 步骤 0 三作用域基线读数（原样） |
| `05-gates/08-step0-baseline-tree.txt` | 4030 | 步骤 0 三作用域基线读数（原样） |
| `05-gates/dispatch-audit-stdout.txt` | 2686 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/elevated-runner-hardening-check.txt` | 9058 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/gate-readings-ci.txt` | 4415 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/gate-readings-index.txt` | 8188 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/gate-readings-tree.txt` | 8191 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/gate-selftest.txt` | 82878 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/make-neon-remediation-check.js` | 13489 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/make-scope-evidence.js` | 6270 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/migrate-pack.js` | 6499 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/neon-remediation-check.txt` | 2098 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/old-wording-grep.js` | 1337 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/old-wording-grep.txt` | 141 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/r5-readme-fix-check.txt` | 9308 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/run-gate-readings.js` | 951 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/run-local-validation.js` | 1685 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/scope-evidence-final.md` | 81070 | 门禁、本地验证、范围证据与机械核验读数 |
| `05-gates/scope-evidence.md` | 63321 | 门禁、本地验证、范围证据与机械核验读数 |
| `freedom-list.md` | 4262 | 执行自由度清单（含 F-1–F-14） |
| `input-list.md` | 3269 | 只读输入清单 |

## 未入库文件清单

- `03-run/prfrail-p124.exe`（运行构建二进制，非文本证据）；`03-ce/ce3/guardprobe.exe`（探针构建二进制）；`06-report/report-draft-zh.md` 与 `06-report/08a-brief.md`（⑧a 草稿/简报，正式报告在 `docs/validation/s2-sg8-revalidation-2{,_EN}.md`）；根 `capture-baseline.js` / `check-ledger.js` / `normalize-tmp.js`（临时辅助脚本）。

## 重建说明

- 载荷由当轮 `tmp/P124-S2-SG8-REVALIDATION-2/` 工件机械搬运并归一编码；`.md` 与 `.ps1` 为 UTF-8 with BOM + LF，`.txt` / `.json` / `.js` / `.go` / `.cmd` 为 UTF-8 without BOM + LF，`.raw` 原字节保留。
