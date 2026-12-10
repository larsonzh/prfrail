# P116 `S2-ACL-PROVISION` 证据包 MANIFEST

- 切片：P116（`S2-ACL-PROVISION`）；日期：2026-12-09；性质：S2 ACL 供给机器纪律落地（后经 P117 / P118 修复与验收）。
- 说明：本包于 P118 ⑩ 后按用户裁定**补归档**（原证据仅存在于 `tmp/`）；包内条目为当时交付的原始文本，未作改写。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`）。

## 1 结论摘要

- 四槽 deny 矩阵（policy 目录 / 父目录 / 制品 / 锚）与 run-workspace `(OI)(CI)M` 授权由 `apply-policy-acl.ps1` 落地，`revert-policy-acl.ps1` 成对恢复；排练与门禁证据见 `mechanics-smoke.txt`。
- 排演树 `rehearsal-guard/` 与 `state/` 为一次性排练产物，**不归档**，随 `tmp/` 目录删除（用户 2026-12-10 裁定）。
- P116 阶段遗留的 1 Medium（拒写分支缺结构化兜底）+ 1 Low（计数缺 `-Force`）由 P117 修复合入；revert 零差异缺陷由 P118 修复并经第四次提升双绿验收。

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 2344 | 步骤 0 简报（锚点、裁决事实、边界） |
| `01-arch/01-arch-design.md` | 46340 | ① 供给方案书（§1–§15：ACL 矩阵、执行形态、成对纪律、排练、门禁、风险、裁定与十五条实施登记） |
| `freedom-list.md` | 1980 | 执行自由度清单 |
| `input-list.md` | 2534 | 步骤 0 输入清单 |
| `mechanics-smoke.ps1` | 6568 | 非提升机制 smoke 脚本（5 项 True + restoral: zero-difference） |
| `mechanics-smoke.txt` | 318 | smoke 输出原文 |
| `diag-user.ps1` | 641 | 主体分类诊断脚本（operator/group/everyone/phantom） |
| `diag-user.txt` | 79 | 主体分类诊断输出 |
| `diag-sddl.ps1` | 1724 | SDDL 形态诊断脚本 |
| `diag-sddl.txt` | 670 | SDDL 形态诊断输出 |
| `diag-allow.ps1` | 1547 | allow 规则诊断脚本 |
| `diag-allow.txt` | 116 | allow 规则诊断输出 |
| `nonElevated-apply.txt` | 119 | 非提升 apply 的 fail-closed 证据 |
| `nonElevated-rehearsal.txt` | 123 | 非提升排练的 fail-closed 证据 |
| `run-elevated.ps1` | 4787 | 提升执行 runner（TokenElevation 门 + cmd /c 字节落盘 + PASS 锚定） |
