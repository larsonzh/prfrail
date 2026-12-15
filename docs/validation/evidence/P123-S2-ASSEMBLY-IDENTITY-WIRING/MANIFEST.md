# P123 `S2-ASSEMBLY-IDENTITY-WIRING` 证据包 MANIFEST

- 切片：P123；日期：2026-12-15；性质：实现（装配身份接线，方案 A）。
- 证据根：`docs/validation/evidence/P123-S2-ASSEMBLY-IDENTITY-WIRING/`；配套报告：`docs/validation/s2-assembly-identity-wiring.md`（+ `_EN.md`）。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`；原始字节哈希，不含 `MANIFEST.md` 与校验件自身）。

## 关键结论

- 方案 A 全链身份透传落地：`AgentRunnerCLIOptions.Identity` → `AgentRunnerProcessConfig.Identity` → `chain.AgentRunnerLaunchRequest.Identity` → `guard.StartManaged` `ProcessSpec.Identity`（SID 每跳深拷贝；零值 = current）。
- guard 派生 / 观测 / 拒绝语义零改动；无 CLI 旗标、`FrozenSpawn` / `checkPinnedVersion` / `observeDomain` 未改；不宣称 S-G1/S-G8 解锁。
- ⑤ 预审 PASS、⑥ 独立扫描 PASS、盲审 PASS、⑦ Sol r1→r2 PASS + Neon 交叉 PASS（0 Medium+ 遗留）；A1 提升腿用户执行 7/7 PASS 零残留。
- 本片只接通 P1 装配半面；S-G8 维持 blocked，复验留待下一片。

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 11625 | 步骤 0 简报（起跑消息逐字） |
| `01-proposal/01-wiring-proposal.md` | 40464 | ① 接线方案书 |
| `02-impl/02-change-scope.txt` | 23478 | 改动范围声明（固化 hunk + 改前/改后 SHA256 + 保护件零改动） |
| `02-impl/02-implementer-report.md` | 7230 | ② 实现报告 |
| `02-stop1/02-stop1-ruling.md` | 2404 | 用户停点 1 裁定逐字转录 |
| `03-test/03-tester-report.md` | 7139 | ③ 测试报告 |
| `03-test/03b-tester-fix.md` | 4288 | ③b 测试修复报告（⑦ r1 整改） |
| `03-test/focused-adapters-after-fix.txt` | 567 | 修复后聚焦测试原始输出 |
| `04-reviews/05-pre-review-r1.md` | 13152 | ⑤ 预审 r1（PRE-REVIEW: PASS） |
| `04-reviews/06-blind-review.md` | 3702 | 盲审（BLIND REVIEW: PASS） |
| `04-reviews/06-independent-scan-r1.md` | 5040 | ⑥ 独立扫描 r1（INDEPENDENT SCAN: PASS） |
| `04-reviews/07-final-review-r1.md` | 4071 | ⑦ 终审 r1（FINAL REVIEW: FINDINGS） |
| `04-reviews/07-final-review-r2.md` | 2330 | ⑦ 复审 r2（RE-REVIEW: PASS） |
| `04-reviews/07-neon-cross-review.md` | 12829 | ⑦ Neon 交叉复核（CROSS-REVIEW: PASS） |
| `05-gates/08-step0-baseline-ci.txt` | 4161 | 步骤 0 三作用域基线（ci） |
| `05-gates/08-step0-baseline-index.txt` | 4036 | 步骤 0 三作用域基线（index） |
| `05-gates/08-step0-baseline-tree.txt` | 4039 | 步骤 0 三作用域基线（tree） |
| `05-gates/09-gate-readings.txt` | 2259 | ⑨ 最终门禁与自测读数 |
| `a1-elevated/elevated-summary.json` | 86 | A1 提升腿判定摘要（ok=true，零残留） |
| `a1-elevated/guard-a1.txt` | 1096 | A1 提升腿 go test 原始输出（7/7 PASS） |
| `a1-elevated/run-a1-elevated.ps1` | 2582 | A1 提升腿执行脚本 |
| `freedom-list.md` | 4122 | 执行自由度清单 |
| `input-list.md` | 2851 | 只读输入清单 |

## 未入库文件清单

- 无。

## 重建说明

- 载荷由当轮 `tmp/P123-S2-ASSEMBLY-IDENTITY-WIRING/` 工件机械搬运并归一编码；`.md` 与 `.ps1` 为 UTF-8 with BOM + LF，`.txt` / `.json` 为 UTF-8 without BOM + LF。
