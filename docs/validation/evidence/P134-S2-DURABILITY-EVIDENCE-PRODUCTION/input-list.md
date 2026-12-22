# input-list（P134 S2-DURABILITY-EVIDENCE-PRODUCTION 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v114 快照 | `docs/t027/CHECKLIST_v114{,_EN}.md` §二（P133 事实包）/§四/§六 | 当前锚点、P133 收束事实、队列与待裁定（主线耐久前片起跑点名） |
| 2 | P132 报告 | `docs/validation/p132-s2-real-dispatch-startup{,_EN}.md` | 停点裁定 b + 方案书子项 3 结构性发现（耐久前片职责） |
| 3 | A7 先例 | `docs/validation/t027-windows-publication-durability{,_EN}.md`、`docs/validation/t027-b3b-durability{,_EN}.md` | 前提 P / kill 矩阵 / 允许集 / 五条件形态 |
| 4 | 解析器现状 | `internal/adapters/agent_runner_replay_store.go:74-89`、`_windows.go`、`_launches.go`、`_terminals.go` | `publicationDurabilityProductionEvidence` 空集 + resolve 语义 + 记录类分档 |
| 5 | CONTRACTS | `docs/CONTRACTS{,_EN}.md` B1/B2（CN `:243`/`:245`）+ §7 附件 C（C6 允许集表） | 升级前置 (i)(ii)(iii) + 四重否定保险 + 记录类覆盖边界 + 进程 kill 列允许集 |
| 6 | P126 报告 | `docs/validation/s2-identity-observation-durability-protocol{,_EN}.md` | B1 记录类覆盖边界、协议先行修订面 |
| 7 | P127 报告 | `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md` §3.1 Gap 3 | 证据驱动解析器与记录类分档现状 |
| 8 | P121 / P124 证据包 | `docs/validation/evidence/P121-S2-SG8-REVALIDATION/`、`docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/` | A7 测试腿与反例形态参照 |
| 9 | P133 报告与证据包 | `docs/validation/p133-s2-byok-acl-admission{,_EN}.md` §3.3 / §7；`docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/05-elevated/README.md` | 提升态 ACL/准入证明与用户腿（〇.5 承接项）+ 残余 R-1…R-10 |
| 10 | 门表 | `docs/validation/s1-exit{,_EN}.md` | 零改动声明对象（只读） |
| 11 | 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §1.8.2 / §5.2 / §7.5 / §7.7 / §13.1 | 产品任务登记 / 角色矩阵 / 成本上限 / 盲审窗口 / 步骤 0 通则 |
| 12 | C6 槽实现 | `internal/adapters/agent_runner_replay_store_c6_windows.go`、`_c6_windows_create.go`、`_c6_enable.go`（`windows && c6slot`） | C6 预建槽实现与五阶段切点（`slot-created` … `slot-header-synced`） |
| 13 | A7 native 测试腿 | `internal/adapters/agent_runner_native_a7_test.go`、`_native_a7_fencing_test.go`、`_native_a7_windows_test.go` | 真进程 kill 矩阵先例（helper 进程 + stage 接缝 + 轮数环境变量） |
| 14 | 台账与 DEV_PLAN | `docs/t027/REMAINING_SLICES{,_EN}.md`（P133 段）+ `docs/DEV_PLAN{,_EN}.md` P1.9 | P134 段格式模板；DEV_PLAN P1.9 追加条目 |
| 15 | 本机基线读数 | `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/00-step0/gate-{tree,index,ci}.txt`、`selftest.txt`、`step0-baseline.md` | 步骤 0 三作用域 `TOTAL_FAIL=0` 与 SELFTEST 基线留痕 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- P124–P133 报告对与证据包冻结，不追改、不回写。
- 门表 `docs/validation/s1-exit{,_EN}.md`、`docs/CONTRACTS{,_EN}.md`、`schemas/`、准则 v1.99 与 `tools/gates/**` 只读，且本片须证明零改动。
