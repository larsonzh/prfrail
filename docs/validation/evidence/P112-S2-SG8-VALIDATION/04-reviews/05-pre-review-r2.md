# ⑤ 预审 r2 回执（逐字归档 · DeepSeek V4 Pro (deepseek) · 2026-12-05）

核验完成。以下为 r2（1+1 额度内整改后复审）逐项判定。

---

# P112-RESUME ⑤ 预审 r2 回执（收窄读：⑦ Medium 闭合路径 + 可收口性）

**总评：FINDINGS（1 Medium）—— M-7 的 SCRIPT 段逐字判据未达字节级闭合；其余全 PASS，可收口性无阻断。**

## 1. M-5（§13.1.20 勘误链）→ **全 PASS**

| 子项 | 判定 | 证据 |
|---|---|---|
| `anomalies.md` E-1/E-2 无 `...` 残留 | **PASS** | 全文件机械扫描 `.Contains('...')` = False |
| `index.json` 合法 JSON | **PASS** | 解析成功，entries=10 |
| `faithfulCommands` 自捕获件 ERRATA 段 `(1) ` 起逐字提取 | **PASS** | `adm-precheck` 648 字符、`byok-recheck` 428 字符，`CompareOrdinal` 与捕获件逐字节全等 |
| 10 条 entry bytes/sha256 与磁盘一致 | **PASS** | 10/10 OK，stale=0 |

## 2. M-7（冻结复算证据）→ **1 Medium + 4 PASS**

| 子项 | 判定 | 证据 |
|---|---|---|
| `frozen-recheck.ps1` 纯 .NET、无模块依赖、BOM+LF | **PASS** | BOM=True、无 CR、LF 结尾、无 `Import-Module` |
| `05-frozen-integrity-raw.txt` SCRIPT 段与 ps1 去 BOM **逐字一致** | **Medium** | 见下 |
| stdout 段恰 27 行 `^OK [0-9a-f]{16} <path>$`、0 报错、无 U+FFFD | **PASS** | 27 行全匹配，bad=0，U+FFFD=False |
| 与 `SHA256SUMS.txt` 27 行一一对应 | **PASS** | 27↔27，前缀+路径 0 mismatch |
| `05-frozen-integrity-recheck.txt` 无 BOM+LF | **PASS** | BOM=False、hasCR=False |

**M-7.2 Medium（实测字节证据）**：raw 的 SCRIPT 段 = ps1 去 BOM 内容**每行前导 2 空格 + 末尾一行 2 空格空行**。去缩进后 989 字符与 ps1（989）**完全相等（firstDiff=-1）**，即内容级逐字、字节级非逐字。判据字面为"逐字一致"，磁盘未满足。
- 修复链佐证：`tmp/P112-S2-SG8-VALIDATION/frozen-recheck-new.ps1` 与 evidence 版 ps1（BOM+LF）内容全等——修复只重写了脚本件本身，raw 的 SCRIPT 段存档仍带统一缩进。
- 修复建议：重写 raw 的 SCRIPT 段为无缩进逐字节存档（可保留 COMMAND 段格式），或由主控引用本件时明确"内容逐字、统一缩进存档"并获用户裁定。**不涉及任何冻结件与复算结果**（stdout 27 行独立成立）。

## 3. 整体可收口性 → **重点项全 PASS**

| 处置 | 落位核验 |
|---|---|
| ③ F-1/F-2（`:30-34→:21-24`、`:492→:495`） | `c3/02-code-anchors.md:9` 引用 `agent_runner_policy_write_guard.go:21-24`，磁盘源码 21-24 行 = "On S1…" 段 ✔；`:38` 与 `c3/00-guard-precheck.txt:17` 引用 `agent_runner_policy.go:495`，磁盘源码 495 行 = `os.MkdirAll(policyDirectory, 0o755)` ✔；无 `:30-34`/`:492` 残留 |
| 账本 §5 合计行 | `02-probe-ledger-resume.md` §5："复跑累计合计…付费 1/8、premium credits 1/190" ✔ |
| C2 收窄措辞 | §5 C2 行"本行已收窄" + `c2-pass` VERDICT 维持 R-1 口径 ✔ |
| KL-4 两处 | ledger-resume §6 + `c3/03-stop-report.md` 末节 ✔ |
| R-3 前提不成立两处 | ledger-resume §6 处置行 + stop-report C8 行 ✔ |
| 06/07 新件 | `06-direction2-ruling.md`、`07-c7-a6-errata.md` 在磁盘 ✔ |
| ⑤ Low-1..Low-4 / ⑥ Low-1/Low-2 | 无独立落盘的 FINDINGS 原件可逐项核对；抽查到 ⑤ 旁证与 ② 整改登记表均在磁盘。如实标注：该两项仅抽查、非逐项。 |
| 报告对 | `docs/validation/s2-sg8-validation{,_EN}.md` 尚未产出——属 ⑧a 阶段产物，当前停在 ⑦，符合流程，非缺口 |

## 4. 冻结纪律 → **PASS**

- 冻结 27 件 + MANIFEST/SHA256SUMS：`git status --porcelain -uall` 中**无任何 M 行** ✔
- 门表 / CONTRACTS / schemas / tools / gates/**：porcelain 零改动 ✔
- 唯一 M = `docs/t027/REMAINING_SLICES{,_EN}.md`（P112 状态行 执行中→复跑中，双语）——属起跑消息授权，不在禁止清单 ✔

## 风险提示
- M-7.2 属文档性格式缺陷，修复零代码改动、不触冻结件；但按判据字面需主控再落一次整改后终验，或取得用户对"内容逐字+统一缩进存档"口径的裁定。
- 本核验全程只读：未创建、修改、删除任何文件；未执行 commit/push。

**判词：M-5 闭合 ✔；M-7 除 SCRIPT 段字节级逐字外全部闭合 ✔；整体可收口性无其它阻断。建议主控按上文修复 M-7.2 后由 ⑤ 做额度内终验（或请用户裁定口径）。**
