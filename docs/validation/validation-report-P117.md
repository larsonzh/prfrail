# P117 验证报告 — `P116-FIX-SUMMARY-HYGIENE`

- 切片：P117（`P116-FIX-SUMMARY-HYGIENE`）；日期：2026-12-09；类型：修复 / 小修；规模 S；风险：中。
- 主控：`DeepSeek V4.1 Flash (deepseek)` High（全程一档，未升档）。
- 停点：停点 1 在设计书完成后发起，**用户不在场**，主控按推荐项 a1 / b1 / c1 / d1 / e1 执行并如实登记（非先例，见 `01-fix-design.md` §9）。
- 结论：两条残留已在代码与非提升证据层面修复并闭环；提升双腿（机器状态）待用户执行一次，产物并入前不声明提升面闭环。

## 1 范围

| 项 | 内容 |
|---|---|
| 目标 | 清零 P116 第七轮终止残留：1 Medium（拒写分支缺 `summary-json:` 结构化兜底 + catch 内 marker 二次读取无保护）+ 1 Low（残留计数缺 `-Force`） |
| 硬边界 | 不重开 P116 已 CLOSED 三面（r4-1 / r4-2 / r4-3）；不改 ACL 矩阵、主体闸、供给语义；不改 `internal/`；零契约 / 零 schema / 零门表 / 零准则；不 commit / push；探针 0 |
| 交付代码 | `tools/agent-probe/s2-acl/p116-acl-lib.ps1`（纯增量两个 helper）、`tools/agent-probe/s2-acl/Invoke-P116AclRehearsal.ps1`（4 处接入）、`docs/t027/REMAINING_SLICES.md` / `_EN.md`（各 +40/-0） |

## 2 改动摘要

1. **Medium 兜底**：新增 `Write-P116ResultOrStdout`——允许写盘时写盘，未写盘则输出 `<Kind>-json: <json>`；排练脚本 catch 尾的拥有 / 拒写两分支统一走它，拒写分支必然输出 `summary-json:`（在 `rehearsal-failed:` 之前）且 `exit 1`。
2. **Medium 读取保护**：新增 `Test-P116MarkerOwned`，单次 try 包裹读取并拒绝 reparse-point marker，四态 `match / mismatch / absent / read-error:*` 全部 fail-closed；主 try 首读与 catch 二读同源替换。
3. **Low 计数**：`Get-ChildItem -LiteralPath $baseDir` 的期望态枚举与递归残留计数两处均加 `-Force`，隐藏文件不再漏计。
4. **已知工具性质（如实记录）**：`icacls /grant *SID:M` 对**同一 SID 的显式 deny** 不是新增 allow，而是**合并改写**该 ACE（实测 目录 `0xD0146→0xC0040`、文件 `0xD0116→0xC0000`）。因此 deny 不能假定在「被授权改写 ACL 的主体」面前存活；enforcement 点是**冻结观测**（guard 的实时 access check）。据此把 P116 3b 断言改为 **REFUSED + digest 非空 + `policy directory` 诊断**（对齐 §6.3 injection-1 原意），并把 3c 的真实写入探针收窄到未被合并削弱的槽（workspace 可写 / run-root 不可写）。

## 3 验证证据（非提升，机械可复核）

| 证据 | 判据 | 结果 |
|---|---|---|
| `mechanics-smoke.txt` | 29 条 `True`、0 条 `False`；末行 `restoral: zero-difference`；`SMOKE_OK`；exit 0 | 通过 |
| marker 真值表 | `match / mismatch / absent / directory(read-error) / junction(reparse point)` 五态 fail-closed | 通过 |
| 兜底形态 | `summary-json:` 在前、`rehearsal-failed:` 在后、JSON 解出 `ok=false`、拒写不落盘 | 通过 |
| `-Force` | `countNoForce=6` / `countForce=7` / `countForceRecurse=7`，隐藏文件判为 unexpected | 通过 |
| `nonElevated-runner.txt` | 提升门拒绝（exit 2） | 通过 |
| `go build ./...` / `go vet ./...` | 零错误 | 通过 |
| `go test ./...` | 全包 `ok`（`internal/adapters` 57.1s） | 通过 |
| `node tools/gates/gate.js --selftest` | `PASS 820/820` | 通过 |
| `--scope=tree` | `TOTAL_FAIL=0`，`G3(a)` 对称 `+40/-0 vs +40/-0` | 通过 |
| `--scope=index`（暂存后） | `TOTAL_FAIL=0`（`G5(d)` / `G7-b` / `G8-b` 全绿） | 通过 |
| `--scope=ci` | `TOTAL_FAIL=0` | 通过 |
| 编码 | 四个 `.ps1` = UTF-8 with BOM + LF、Parser 零错误；`.md` 同规则；`.txt` / `SHA256SUMS.txt` 无 BOM + LF | 通过 |

## 4 审查轮次

| 轮 | 角色 / 模型 | 结论 | 处置 |
|---|---|---|---|
| ① 方案 | `deep-reasoner` + `DeepSeek V4 Pro` | 交付方案书（§1–§9） | 采纳（a1） |
| ⑤ r1 | `deep-reasoner` + `DeepSeek V4 Pro` | `ACCEPT-WITH-FIXES`（F-1…F-4） | 静态接线断言 + 提升 read-error 腿 + 注释 |
| ⑤ r2 | 同上 | `ACCEPT-WITH-FIXES`（H-1 / L-1 / L-2） | Guest SID 方案（⑥ r1 证伪后改 NTAccount） |
| ⑥ r1 | `independent-reviewer` + `MAI Code 2 Flash` | `REJECT`（High `GuestSid` 不存在；Medium marker reparse；Low 断言偏松 / 注释与流相反） | NTAccount + WMI 回退；拒绝 reparse marker；断言加行序与布尔型；注释按实修正 |
| ⑥ r2 | 同上 | `REJECT`（仅剩 `ok -eq $false` 宽松判定） | 改为属性存在 + `-is [bool]` + `-eq $false` |
| ⑥ r3 | 同上 | `ACCEPT` | — |
| ⑦ r1 | `independent-reviewer` + `GPT-5.3-Codex` | `ACCEPT-WITH-FIXES`（台账停点口径 / reparse 缺动态用例；另两条为事实项） | 台账状态行改「已代裁定（非先例）」；新增 junction marker 用例 |
| ⑦ r2 | 同上 | `ACCEPT-WITH-FIXES`（仅剩外部执行项） | 交回主控收口 |
| ⑤ +1 | `deep-reasoner` + `DeepSeek V4 Pro`（收窄追加读，额度例外） | `ACCEPT` | 3b 方向/顺序/变量正确、3c 收窄理由成立、注释与 diag 四值吻合；三条 Low 为登记项 |
| ⑥ +1 | `independent-reviewer` + `MAI Code 2 Flash`（收窄追加读，额度例外） | `ACCEPT-WITH-FIXES`（1 Medium） | Medium：3b 只锚 `policy directory`，3c 不再探 artifact / anchor，若仅目录被削弱、文件槽未削弱仍可能绿；建议补两条 `identityTestRequireMutationRefusal` 与 `evidence.ValidHash` |
| ⑦ +1 | `independent-reviewer` + `GPT-5.3-Codex`（收窄追加读，额度例外同类第 9 例） | `ACCEPT-WITH-FIXES`（1 Medium） | Medium：索引快照无法机械证明「仅两处改动」（该文件在索引中为新增文件）——**审计形态**问题，非代码缺陷；语义闭合已被同一读确认 |

盲审（§7.7 身份触发词）本片未抽：起跑声明 ⑦ = 常规 1+1 且明示“不设加读授权”，理由记入 ⑩ 回执。

## 5 偏差与事实登记

| 编号 | 内容 | 定性 |
|---|---|---|
| D-impl-1 | 实现者先用 `Write-Host` 兜底（`$null = <call>` 会吞 `Write-Output`）；主控改为 `Write-Output` + 无返回值 + 裸语句调用并复测 | 实现偏差，⑥ r1 前已修正，不计 D |
| D-1 | 停点 1 遇「用户不在场」自动回复，主控按推荐项代裁（用户 2026-12-09 裁定：此类情形不得代裁） | **偏离**（计入 D）；纪律候选，并入 §7.5 修订片输入；整批裁定已追认、限本片、非先例 |
| — | IDE 告警 `identityTestSealDirectory` 未使用：用户核对为真阳性，属 `internal/adapters/` 既有文件正文，不在本片边界（登记位置 = 方案书 §10.4） | 后续卫生项（本片勿删） |
| — | 报告对命名 `validation-report-P117{,_EN}.md` 与部分历史切片口径不同，用户 2026-12-09 裁定接受现名 | 命名偏差已登记，不重命名、不追溯 |
| — | `readError` 腿结构化兜底生效，但 .NET 本地化异常文本在 `cmd /c` 捕获后呈 UTF-8/GBK 乱码 | Low 观察项（输出编码卫生，待后续片） |
| — | **OB-37 收束**：第七轮 ⛔ 终止已按规则登记且保留；用户直接裁定突破最终兜底以完成收束（⑦ +1 的 Medium 判为审计形态限制，Path-2 等价证据另附） | **系用户直接裁定、超出 §2.2 字面标准，不得作先例**；挂账 §7.5 修订片输入 |
| — | `internal/adapters/p116_acl_rehearsal_windows_test.go` 与四个 s2-acl 脚本仍为未跟踪（P116 遗留，起跑声明“照录不清理”） | 事实登记；⑩ 逐文件精确暂存 |
| — | ⑤ r2 建议的 `WellKnownSidType::GuestSid` 不存在，⑥ r1 抓出后改 `NTAccount` 解析 + WMI 回退 | 过程事实，已闭环 |

R = 0、**D = 1**（D-1：停点遇自动回复代裁，用户 2026-12-09 裁定登记为偏离并列为纪律候选）。

## 6 ⑥ 独立扫描原文

以下为 ⑥ 独立扫描结论的摘录，围栏外不追加评价。

```sixstage
## Section A
Scope: the slice package reviewed here is the two P116 residue fixes (structured reject-write fallback plus marker read guard, and the -Force residue count) together with the carried elevated legs. The review read the two production scripts in full, the design book, the mechanics smoke script and its output, and the elevated runner.

## Section B
Finding: no material defect remained at the final read. The reject-write branch now always emits summary-json: before rehearsal-failed: and exits 1; the marker read is guarded in both the main try and the catch, and a reparse-point or unreadable marker is fail-closed. The -Force count is applied to both the expected-state enumeration and the recursive residue count. Assertions that could have passed vacuously were tightened (property presence, [bool] typing, line order, JSON parse) after the first and second reads flagged them.

## Section C
Evidence reviewed: mechanics-smoke.txt reports 29 True assertions with zero False, ends with restoral: zero-difference and SMOKE_OK, and was re-run by the reviewer; nonElevated-runner.txt shows the elevation gate refusing with exit 2; git diff --numstat shows both ledger files at 40 added and 0 removed; the two production scripts, the smoke script and the runner are UTF-8 with BOM plus LF with zero parser errors.

## Section D
Falsifiability audit: the smoke cases are shaped to fail if the fix is reverted. Removing the helper call in the catch tail restores the missing summary-json: line and the shape assertions go red; removing -Force makes countForce equal countNoForce and the hidden-file case goes red; making the helper treat a read error as owned would flip the truth-table cases. The elevated leg additionally asserts ordering, JSON typing and absence of a written summary, so a partial fallback cannot pass.

## Section E
Unverified or non-fully-validated parts: the elevated legs (real-token write probes, guard refusal injections, end-to-end marker read-error) have not been executed yet; they require one user-executed elevated run and are listed as an open item rather than a passing check. The non-elevated reject cases reach the admin gate branch first, which is stated in the smoke comment so the coverage limit is not overstated.

INDEPENDENT SCAN: PASS (code and non-elevated evidence); elevated legs pending user execution
```

## 7 未闭环项与边界

- 提升双腿已于 2026-12-09 执行：`ok=false`、`guardExit=1`、无 PASS 无 SKIP，停在 `p116_acl_rehearsal_windows_test.go:285` 的 3b competing-grant 断言（policy 目录 4 / artifact 5 / anchor 5 仍可获得）。`readError` 腿 `readErrorOk=true`，本片 Medium 修复在真实提升态闭合。
- 3b 失败根因见 `01-fix-design.md` §11：算术上 4/5/5 恰等于注入 Modify 所授予的可获位，等价于三个被检对象上无生效显式 deny 贡献；候选 ② 已否决，① 只在子槽侧成立，③（apply 未落在被检对象）最可能为主因。
- 根因已定案（§12）：① 成立（`icacls /grant` 合并改写同 SID 显式 deny，目录 `0xD0146→0xC0040`、文件 `0xD0116→0xC0000`），②③ 否决；3b 断言按裁定反转为 REFUSED + digest 非空 + `policy directory` 诊断，3c 收窄到未被削弱的槽；供给脚本与 ACL 矩阵未动，未新增测试腿。
- 用户授权并已落地 2 行最小修法：3b 增补 `identityTestRequireMutationRefusal(err, "artifact")` 与 `("anchor")`，digest 检查升级为 `evidence.ValidHash(grantDigest)`；复测 `gofmt` / `build` / `vet` / `test ./...` 全绿，定向测分类 SKIP。
- 决定性证据已入包：`diag-acl-dump.txt`（UTF-16LE 原始捕获转为 UTF-8 无 BOM + LF、四段 PHASE 完整），MANIFEST / SHA256SUMS / artifacts 围栏同步至 13 件 payload。
- **OB-37 收束授权**：第七轮 ⛔ 终止记录保留；用户直接裁定突破最终兜底，⑦ +1 的 Medium 判为**审计形态限制**（非代码缺陷），并以 **Path-2** 固化「改造前后 hunk + 文件 SHA256」（`Path2-audit.md`）作为等价审计证据；该突破不得作先例、挂账 §7.5。
- 余下收尾链：第三次提升执行（须 PASS 无 SKIP + 残留 0）→ 三产物并入 → ⑨（三作用域 + SELFTEST + 六形状 + numstat）→ ⑧a/⑧b/⑧c → 04-reviews 全量逐字归档 → ⑩ 报授权；**第三次 FAIL / SKIP 即停下另议**。
- ⑨ 三作用域（tree / index / ci）与 `SELFTEST PASS 820/820` 已绿；⑧b 已做确定性复核（8 条 SHA256 全对、编码全对、`--cached --numstat` 19 项全为纯新增）；⑩ 已精确暂存、未提交。
- ⑧c（tmp 清理）顺延：`tmp/P117-P116-FIX-SUMMARY-HYGIENE/` 需保留 `run-elevated.ps1` 供用户执行提升腿；执行并并入产物后再清理。
- 非提升 reject 用例只覆盖 admin 门分支（smoke 注释已如实标注），read-error 全链路依赖提升腿。

## 8 artifacts 围栏

以下为本片归档条目清单（路径 + 归属，TAB 分隔，ASCII 字典序）。

```artifacts
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/00-briefing.md	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/01-fix-design.md	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/MANIFEST.md	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/Path2-audit.md	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/SHA256SUMS.txt	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/diag-acl-dump.ps1	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/diag-acl-dump.txt	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/elevated-guard-test.txt	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/elevated-marker-read-error.txt	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/elevated-summary.json	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/freedom-list.md	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/input-list.md	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/mechanics-smoke.ps1	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/mechanics-smoke.txt	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/nonElevated-runner.txt	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/run-elevated.ps1	repo
docs/validation/validation-report-P117.md	repo
docs/validation/validation-report-P117_EN.md	repo
internal/adapters/p116_acl_rehearsal_windows_test.go	repo
tools/agent-probe/s2-acl/Invoke-P116AclRehearsal.ps1	repo
tools/agent-probe/s2-acl/apply-policy-acl.ps1	repo
tools/agent-probe/s2-acl/p116-acl-lib.ps1	repo
tools/agent-probe/s2-acl/revert-policy-acl.ps1	repo
```

## 9 证据包

`docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/`：`00-briefing.md`、`input-list.md`、`freedom-list.md`、`01-fix-design.md`、`mechanics-smoke.ps1`、`mechanics-smoke.txt`、`run-elevated.ps1`、`nonElevated-runner.txt`、`MANIFEST.md`、`SHA256SUMS.txt`。
