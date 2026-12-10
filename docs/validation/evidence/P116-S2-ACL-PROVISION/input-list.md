# P116 输入清单（步骤 0）

| # | 路径 | 用途 | 状态 |
|---|---|---|---|
| 1 | `docs/t027/CHECKLIST_v98{,_EN}.md` §一 | 锚点核对命令表与滚动窗口读数 | 已读（区间） |
| 2 | `docs/validation/s2-startup-ruling{,_EN}.md` + `docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md` §5 | 子片 2 定义、退出判据、风险清单 | 已读（§3–§6） |
| 3 | `docs/validation/s2-managed-identity{,_EN}.md` | 受管身份机制现状、A-neg 守恒口径、环境限制与资格声明 | 已读（§3–§8） |
| 4 | `internal/adapters/agent_runner_policy_write_guard.go` / `_windows.go` / `_domain.go` | 四槽观测面与逐权访问检查 | 已读（头部与入口） |
| 5 | `internal/console/agent_runner_policy.go` | `<runRoot>/agent-runner-policy/` 布局与制品/锚命名 | 已读（头部与路径构造） |
| 6 | `internal/adapters/ai_install_proof_windows.go` | 突变权表：目录七权 / 文件七权 | 已读（:86-:135） |
| 7 | `docs/validation/B2-EXTERNAL-ENFORCEMENT.md` §3 / §4 | 成对 apply/revert + 基线 + 排练纪律 | 已读（区间） |
| 8 | `tools/agent-probe/appcontainer-b2/`（apply / revert / lib） | 供给脚本范本：幂等、基线 JSON、零差异 diff | 已读（三方） |
| 9 | `docs/CONTRACTS.md:228-:233` | CLI 工作于可丢弃 run-workspace、禁写策略；写保护摘要域 :2 | 已读 |
| 10 | `docs/SECURITY.md` §1 / §2 | 信任边界与写权限矩阵 | 已读（§1–§2） |
| 11 | `docs/DELIVERY_DIRECTIVE.md` §2.2 / §5.2 / §7.5 / §12.1 / §13.1.8 | 角色载体、档位、额度、试点、主控档位 | 已读（相关节） |

## 关键事实摘录（供 ① 使用）

- 观测向量固定四槽 `[策略目录 | 父目录 | 制品 | 锚]`，缺失槽用 `∅`；目录七项突变权、文件七项突变权逐项 AccessCheck。
- 布局：`<runRoot>/agent-runner-policy/<task>.<step>.<attempt>.policy.json` 与 `.anchor.json`；run-workspace 与 store 同在 runRoot 下。
- P115 已提供 `VerifyManagedAgentCannotWritePolicyDomainHandlesForIdentity`（dedicated 需 Account + 主令牌；restricted 需受限令牌），生产装配仍走 current 形态。
- A-neg 口径：给受管主体任一 mutation right ⇒ `ErrManagedAgentPolicyWriteProof`，拒绝仍携带摘要。
- B2 纪律：唯一系统改动必有 apply/revert、基线 JSON、排练转录、revert 后零差异。
- 提升需求：dedicated 观测需 `SeBatchLogonRight` + 提升令牌；P115 A1 提升双绿已实证。
