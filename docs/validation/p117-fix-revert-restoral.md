# P118 验证报告 — `P117-FIX-REVERT-RESTORAL`

Verdict: PASS

- 切片：P118（`P117-FIX-REVERT-RESTORAL`）；日期：2026-12-09 至 2026-12-10；类型：修复 / 小修；规模 S；风险：中。
- 主控：`DeepSeek V4.1 Flash (deepseek)` High（全程一档）。
- 交付：主提交 `8c915e3`（`feat: land the S2 ACL provisioning assets and the P117/P118 revert fix chain`）；CI run `48471583481` 双腿 `success`（windows / ubuntu 均 `SELFTEST: PASS 820/820`、`TOTAL_FAIL=0`，`internal/adapters` 包级 `ok` 两腿齐全）。

## 1 目标与根因

第三次提升唯一失败 = 步骤 5 revert 零差异（`artifact` / `anchor` / `workspace` `sddl-changed`）。定案：基线快照记录**完整 SDDL**，其中含 **seal 之前的陈旧继承（ID）ACE**；该继承集不可复现，故「以完整 SDDL 判失败」在任何正确恢复后仍必红，且恰好只红在「继承来源变化」的三个子槽。候选②（回写 API）与④（恢复顺序）被 diag 排除。

## 2 修法

- 判定改为「存在性 → **DACL 存在性对等** → **显式 DACL（含 `P` 保护位 / `D:` 空拼写）全等**」，逐槽比较；差异行携带 `path` 与 `inherited-aces=N`。
- `Test-P116DaclPresent` 用 `RawSecurityDescriptor.DiscretionaryAcl` 做段级判定；空白/非法 SDDL 一律 throw（fail-closed）。
- 完整 SDDL 差异（raw 与 AI 归一化两种拼写）与 `Compare-P116Snapshot` 结果全部降级进 `rawDiffLines`；`diffLines` 只含裁决差异；`ok` 语义、diff 文件格式、JSON 键不变。
- 未改：`Invoke-P116RestoreDacl`、恢复顺序、`apply-policy-acl.ps1`、`p116-acl-lib.ps1`、`internal/`、baseline schema。

## 3 证据（第四次提升，双绿）

| 项 | 实测 |
|---|---|
| `elevated-summary.json` | `ok=true`、`guardExit=0`、`passFound=true`、`skipFound=false` |
| guard 腿 | `--- PASS: TestP116AclRehearsalWindows`，无 `--- SKIP` |
| Leg S（sealed） | apply 0 / revert 0 / `restoral: zero-difference` / `explicitMismatches=0` |
| Leg N（未 seal） | 同上（控制腿） |
| 残留 | `residue=[]`（探针树与临时目录全部清除） |
| 五态 DACL 判定 | `D:`→present、无 `D:`→absent、非法→throw、空串→throw、纯空白→throw |
| 门禁 | tree / index / ci `TOTAL_FAIL=0`；`SELFTEST 820/820`；`go build/vet/test` 全绿 |

## 4 评审轮次

| 轮 | 角色 / 模型 | 结论 |
|---|---|---|
| ⑤ r1 | `deep-reasoner` + `DeepSeek V4 Pro` | `ACCEPT`（4 Low 登记） |
| ⑤ r2 | 同上 | `ACCEPT` |
| ⑥ r1 | `independent-reviewer` + `MAI Code 2 Flash` | `ACCEPT-WITH-FIXES`（1 High + 1 Medium + 2 Low） |
| ⑥ r2 | 同上 | `ACCEPT-WITH-FIXES`（F-1 未闭合） |
| ⑥ r3 | 同上 | `ACCEPT-WITH-FIXES`（空串短路未闭合） |
| ⑥ +1 | 同上（收窄追加读，额度例外） | `ACCEPT-WITH-FIXES`（纯空白 Medium） |
| ⑦ r1 | `independent-reviewer` + `GPT-5.3-Codex` | `ACCEPT`（FINDINGS NONE） |
| ⑦ r2 | 同上 | `ACCEPT`（FINDINGS NONE） |

全部回执原文见 `docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/`。

## 5 偏离与残余风险

| 编号 | 内容 | 定性 |
|---|---|---|
| OB-37 | 用户直接裁定突破硬上限后继续（⛔ 终止登记保留） | **不得作先例**；挂账 §7.5 修订片输入 |
| D-2 | 1 词修法未经 ⑥ 复扫（硬上限维持），由 ⑦ 覆盖 | 偏离，已登记；⑦ 两读均 ACCEPT |
| 残余风险 | 同路径对象被替换且显式 DACL / 保护位恰与基线相同 ⇒ 不可检出；有效权限由守卫腿与 ancestor 检查兜底 | 已知残余，如实标注 |

R = 0、D = 1（D-2）。

## 6 ⑥ 独立扫描原文

以下为 ⑥ / ⑦ 结论摘录，围栏外不追加评价。

```sixstage
## Section A
Scope: this slice changes exactly one production script - tools/agent-probe/s2-acl/revert-policy-acl.ps1. The restorer (Invoke-P116RestoreDacl), the restore order, apply-policy-acl.ps1, p116-acl-lib.ps1, every file under internal/ and the baseline schema are untouched.

## Section B
Root cause: the baseline snapshot records the FULL descriptor, which includes inherited (ID) ACEs captured before the probe tree was sealed. Those ACEs cannot be reproduced by any restore, so a verdict computed on the full descriptor fails forever on exactly the objects whose inheritance source changed (artifact, anchor, workspace), while the explicitly changed slots (run-root, policy directory) stay green. Candidates 2 (write API) and 4 (restore order) are refuted by the dump: PHASE 4 of the earlier diagnostic shows a single explicit write already restores run-root, and parents-first ordering is correct.

## Section C
Fix: the verdict is now existence, DACL presence parity (a null DACL must never pass as an empty one, decided through RawSecurityDescriptor.DiscretionaryAcl and refused for a blank descriptor) and the explicit DACL with its protection flag. Full-descriptor differences in both spellings plus the snapshot comparison stay in rawDiffLines as information. ok semantics, diff file format and every JSON key are unchanged, so the Go consumer and the step 5/6 assertions are untouched.

## Section D
Evidence: the fourth elevated run returned ok=true with guardExit=0, passFound=true, skipFound=false, Leg S and Leg N both at applyExit=0 / revertExit=0 / revertOk=true / diff=restoral: zero-difference / explicitMismatches=0, and residue empty. The five-state DACL presence test is D: -> present, no D: -> absent, invalid -> throw, empty -> throw, whitespace -> throw.

## Section E
Residual risk: an object replaced in place at the same path whose explicit DACL and protection flag happen to equal the baseline cannot be detected by this comparison; the effective-rights consequence is covered by the guard legs and the ancestor-deny check. The one-word whitespace fix was not re-scanned by the 6 reviewer because the user kept the hard cap (recorded deviation D-2); it is covered by the 7 final review.

INDEPENDENT SCAN: PASS (5 x2 ACCEPT, 6 four reads with fixes, 7 x2 ACCEPT)
```

## 7 artifacts 围栏

本片归档条目（路径 + 归属，TAB 分隔，ASCII 字典序）。

```artifacts
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/00-briefing.md	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/01-arch/01-arch-design.md	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/MANIFEST.md	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/SHA256SUMS.txt	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/diag-allow.ps1	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/diag-allow.txt	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/diag-sddl.ps1	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/diag-sddl.txt	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/diag-user.ps1	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/diag-user.txt	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/freedom-list.md	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/input-list.md	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/mechanics-smoke.ps1	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/mechanics-smoke.txt	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/nonElevated-apply.txt	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/nonElevated-rehearsal.txt	repo
docs/validation/evidence/P116-S2-ACL-PROVISION/run-elevated.ps1	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/00-briefing.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/01-fix-design.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/05-prereview-r1.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/05-prereview-r2.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/06-scan-r1.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/06-scan-r2.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/06-scan-r3.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/06-scan-r4-narrowed.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/07-final-r1.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/04-reviews/07-final-r2.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/MANIFEST.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/SHA256SUMS.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/elevated-guard-test.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/elevated-summary.json	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/freedom-list.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/input-list.md	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/leg-N-apply.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/leg-N-revert.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/leg-N-sddl.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/leg-S-apply.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/leg-S-revert.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/leg-S-sddl.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/nonElevated-revert.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/nonElevated-runner.txt	repo
docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/run-elevated.ps1	repo
docs/validation/p117-fix-revert-restoral.md	repo
docs/validation/p117-fix-revert-restoral_EN.md	repo
tools/agent-probe/s2-acl/revert-policy-acl.ps1	repo
```
