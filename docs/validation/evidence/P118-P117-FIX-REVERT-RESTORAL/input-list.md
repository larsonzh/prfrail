# P118 输入清单（步骤 0）

| # | 路径 | 用途 | 读取范围 |
|---|---|---|---|
| 1 | `tools/agent-probe/s2-acl/revert-policy-acl.ps1` | 本片**唯一修改面** | 全文（30–174 已读；1–29 参数块已读） |
| 2 | `tools/agent-probe/s2-acl/p116-acl-lib.ps1` | `Invoke-P116RestoreDacl` / `New-P116Snapshot` / `Compare-P116Snapshot` / `Get-P116ComparableSddl` / `Get-P116ExplicitDaclSddl` | 484–610 已读；219–247 已读 |
| 3 | `tools/agent-probe/s2-acl/apply-policy-acl.ps1` | 供给侧 ACE 形态（继承位来源） | 157–240 已读 |
| 4 | `internal/adapters/p116_acl_rehearsal_windows_test.go` | 提升腿执行编排（本片不改正文） | 274–420 已读 |
| 5 | `tmp/P117-P116-FIX-SUMMARY-HYGIENE/elevated-guard-test.txt` | 第三次失败原文（本片触发事实） | 全文 |
| 6 | `tmp/P117-P116-FIX-SUMMARY-HYGIENE/elevated-summary.json` | 终态字段（ok=false / guardExit=1 / readErrorOk=true） | 全文 |
| 7 | `docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/diag-acl-dump.txt` | 四段 SDDL（PHASE 4 post-revert 曾显示 run-root 恢复成功） | PHASE 2–4 |
| 8 | `tmp/P117-P116-FIX-SUMMARY-HYGIENE/01-fix-design.md` | P117 方案书 §11–§15（掩码定案、终局记录） | §11–§15 |
| 9 | `docs/DELIVERY_DIRECTIVE.md` | §5.2 / §7.2 / §7.5 / §7.7 / §13.1.8 / §6.1 / §6.3 | 相关节 |
| 10 | `docs/t027/CHECKLIST_v98.md` | 锚点命令表 | §一 |

## 关键事实摘录（供 ① 使用）

- 失败三对象 = `artifact` / `anchor` / `workspace`；`run-root` / `policy-directory` 零差异。
- 供给侧：run-root deny 为**本对象 only**（`Inheritance=None`）；policy 目录 deny 为 `(OI)(CI)` + `(OI)(IO) InheritOnly`（**会继承进子对象**）；artifact/anchor 为显式 `None/None` deny。3b 注入 `runRoot (OI)(CI)M`、`policyDir (OI)(CI)M`、`artifact M`、`anchor M`（**继承位新增 allow**）。
- 恢复侧：`Invoke-P116RestoreDacl` = `SetSecurityDescriptorSddlForm(<显式 DACL>)` + `Set-Acl`，**无传播标志**；基线 `slot.dacl` = 显式 DACL（`Get-P116ExplicitDaclSddl`，`includeInherited=$false`）；比较用**完整 SDDL**（仅剥离 `AI`），因此**继承 ACE 差异会判 sddl-changed**。
- 顺序：`baseline.objects` = run-root → policy-directory → artifacts → anchors → workspace → control（父先子后已满足）。
- 第三次提升前，P117 diag `PHASE 4 post-revert` 显示 run-root 的显式 deny 已成功还原（说明单对象显式回写本身可用）。
