# input-list（P135 S2-REAL-DISPATCH-PILOT 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v114 快照 | `docs/t027/CHECKLIST_v114{,_EN}.md` §二（P133 事实包）/§四/§六 | 当前锚点、P133 收束事实、队列与待裁定（主线 A3 待点名） |
| 2 | P132 报告 | `docs/validation/p132-s2-real-dispatch-startup{,_EN}.md` §3 子项 3 | 真实 dispatch 试点口径 + 停点裁定 a/b + ADR-058 |
| 3 | P134 报告 | `docs/validation/p134-s2-durability-evidence-production{,_EN}.md` | ③ proven 口径 + c6slot 反外推 + OB-165/166 例外登记 |
| 4 | P133 报告与证据包 | `docs/validation/p133-s2-byok-acl-admission{,_EN}.md` §3.3 / §7；`docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/README.md` | ② 机制 + C1 主体绑定 + 残余 R-1…R-10 + 用户执行腿 |
| 5 | CONTRACTS | `docs/CONTRACTS{,_EN}.md` C1（CN `:239` / EN `:233`）、B1/B2（CN `:243`/`:245`） | 升级前置 (i)(ii)(iii) + 四重否定保险 + 记录类覆盖边界 + C1 三前置判定 |
| 6 | P127 报告 | `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md` | 三缺口实现（生产选择面门禁 + Step 6b + Windows 耐久证据驱动解析） |
| 7 | P123 报告 | `docs/validation/s2-assembly-identity-wiring{,_EN}.md` | P1 装配半面 |
| 8 | P122 / P121 / P124 | `docs/validation/s2-pre-reassessment{,_EN}.md` §4；`docs/validation/evidence/P121-S2-SG8-REVALIDATION/`、`P124-S2-SG8-REVALIDATION-2/` | S-G1 重评触发条件、S-G8 复验输入口径与形态参照 |
| 9 | ADR_REGISTER | `docs/ADR_REGISTER{,_EN}.md` 内 ADR-051 / ADR-052 ③ / ADR-053 a-i | 双轨① 试点口径、冲突消解、选择面形态（门禁 + 管道、cli.go 零改动） |
| 10 | 门表 | `docs/validation/s1-exit{,_EN}.md` | 零改动声明对象（只读） |
| 11 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §1.8.2 / §5.2 / §7.5 / §7.7 / §12.1 / §13.1 | 产品任务登记 / 角色矩阵 / 成本上限 / 盲审窗口 / 试点要求 / 步骤 0 通则 |
| 12 | 生产选择面代码 | `internal/console/agent_runner_identity_selection.go`、`runtime_agent.go:220`、`cli.go:721` | C1 三前置门禁 + 生产构造零值 current |
| 13 | 准入状态与耐久解析 | `internal/console/agent_runner_admission_state*.go`、`internal/adapters/agent_runner_replay_store_c6_*.go` | ② 正式准入状态读取 + ③ c6slot 构建 proven 口径 |
| 14 | 台账与 DEV_PLAN | `docs/t027/REMAINING_SLICES{,_EN}.md`（P133/P134 段）+ `docs/DEV_PLAN{,_EN}.md` P1.9 | P135 段格式模板；DEV_PLAN P1.9 追加条目 |
| 15 | 本机基线读数 | `tmp/P135-S2-REAL-DISPATCH-PILOT/00-step0/`、`00-step0/` | 步骤 0 三作用域 `TOTAL_FAIL=0` 与 SELFTEST 基线留痕 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- P124–P134 报告对与证据包冻结，不追改、不回写。
- 门表 `docs/validation/s1-exit{,_EN}.md`、`docs/CONTRACTS{,_EN}.md`、`schemas/`、准则 v1.99 与 `tools/gates/**` 只读，且本片须证明零改动。
