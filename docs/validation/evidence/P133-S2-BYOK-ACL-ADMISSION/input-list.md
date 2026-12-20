# input-list（P133 S2-BYOK-ACL-ADMISSION 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v113 快照 | `docs/t027/CHECKLIST_v113{,_EN}.md` §一/§二（P132 事实包）/§四/§六 | 当前锚点、P132 收束事实、队列与待裁定（主线 A2 起跑点名） |
| 2 | P132 报告 | `docs/validation/p132-s2-real-dispatch-startup{,_EN}.md` | 方案书子项 2 + A2 交接面：范围 / 验收断言 / 共同硬边界 |
| 3 | P114 报告 §2 | `docs/validation/s2-startup-ruling{,_EN}.md` | 停点 1 裁定转录：方向 1 选型 A1 优先 / A2 备选 + B1 host-auth 腿 + C 仅 Linux 对照 + BYOK secret 腿先行 |
| 4 | P116 证据包 | `docs/validation/evidence/P116-S2-ACL-PROVISION/`（01-arch/01-arch-design.md §2/§3/§5、diag-sddl.txt 等） | 四槽 deny 矩阵 / icacls 合并改写根因 / p116-acl-lib.ps1 唯一 ACL 写入路径 |
| 5 | P117 / P118 报告 | `docs/validation/validation-report-P117{,_EN}.md` 与 `docs/validation/p117-fix-revert-restoral{,_EN}.md` | DACL 存在性对等判定 + 成对 revert/restoral 口径 |
| 6 | P127 报告 | `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md` §2 三前置真值表 + §3.1 / §3.2 | 三前置 真/假/假 + C1 门禁 + ② 解除形态 |
| 7 | CONTRACTS | `docs/CONTRACTS.md` A5 `:237` / C1 `:239` | 准入判据句 + 生产选择面边界 |
| 8 | P124 报告 §4 | `docs/validation/s2-sg8-revalidation-2{,_EN}.md` | BYOK 五键口径与现状 `PRESENT=False` / 0 |
| 9 | P131 报告 §5.5 | `docs/validation/p131-s2-post-reassessment{,_EN}.md` | 提升腿回传终态口径（2026-12-17 全绿，不重测） |
| 10 | 门表 | `docs/validation/s1-exit{,_EN}.md` | 零改动声明对象（只读） |
| 11 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §1.8.2 / §5.2 / §7.5 / §7.7 / §13.1 | 深度档 + 排除句 / M 档 1+2 / 盲审触发词 / 步骤 0 通则 |
| 12 | P126 报告 | `docs/validation/s2-identity-observation-durability-protocol{,_EN}.md` | B1 记录类覆盖边界，准入证据采集面参照 |
| 13 | 台账与 DEV_PLAN | `docs/t027/REMAINING_SLICES{,_EN}.md`（P132 段）+ `docs/DEV_PLAN{,_EN}.md` P1.9 | P133 段格式模板；DEV_PLAN P1.9 追加条目 |
| 14 | ACL 资产 | `tools/agent-probe/s2-acl/p116-acl-lib.ps1` / `apply-policy-acl.ps1` / `revert-policy-acl.ps1` / `Invoke-P116AclRehearsal.ps1` | 唯一 ACL 写入路径与成对纪律资产 |
| 15 | 身份选择门禁 | `internal/console/agent_runner_identity_selection{,_test}.go`、`internal/console/runtime_agent.go` C1 调用点 | ② 现状 structural false 与三前置评估点 |
| 16 | 身份观测域 | `internal/console/agent_runner_identity_observation*.go`、`internal/adapters/agent_runner_policy_write_guard*` | `:1` 身份观测域摘要与 guard 观测入口 |
| 17 | 本机基线读数 | `tmp/P133-S2-BYOK-ACL-ADMISSION/00-step0/gate-{tree,index,ci}.txt`、`selftest.txt` | 步骤 0 三作用域 `TOTAL_FAIL=0` 与 SELFTEST 基线留痕 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- P124–P132 报告对与证据包冻结，不追改、不回写。
- 门表 `docs/validation/s1-exit{,_EN}.md`、`docs/CONTRACTS{,_EN}.md`、`schemas/`、准则 v1.99 与 `tools/gates/**` 只读，且本片须证明零改动。
