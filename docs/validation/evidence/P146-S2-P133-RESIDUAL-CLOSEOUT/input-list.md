# input-list（P146 只读输入清单）

> 性质：本片全部判据输入均为只读引用；本清单登记引用路径与用途，不复制规则实体。

| 序 | 输入 | 路径 | 用途 |
|---|---|---|---|
| 1 | v122 快照 | `docs/t027/CHECKLIST_v122{,_EN}.md` §二/§四/§六（层 3 括注「P133 R-1 与 R-8，仅指向、不新造登记位」） | 残余转正来源；P145 事实包；v122 冻结只读（本片不改） |
| 2 | P133 报告对 | `docs/validation/p133-s2-byok-acl-admission{,_EN}.md` §7 R-1/R-8、§3.2/§3.3 | R-1 原文口径（witness/state 可伪造、setter 不独立验证提升或受管令牌绑定）；R-8 原文口径（`COPILOT_MODEL` 键名差异为发现项）；声明性持久状态 |
| 3 | P133 证据包（只读） | `docs/validation/evidence/P133-S2-BYOK-ACL-ADMISSION/`（含 `04-admission/README.md`、`06-dispatch-receipts/`、§7 残余依据） | R-1/R-8 原文与 BYOK 五键口径；冻结不追改 |
| 4 | P135 报告对 | `docs/validation/p135-s2-real-dispatch-pilot{,_EN}.md` §7 R-7-4 | `runRoot` 不校验口径（C1 卷前提走 kernel32 探针）并入本片登记 |
| 5 | setter 脚本（资产） | `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1` + 同目录 `p116-acl-lib.ps1` | R-1 硬化主落点（-Set workflow、witness 校验、句柄绑定写入、既有拒绝串）；`p116-acl-lib.ps1` 为依赖只读 |
| 6 | witness/契约测试（资产） | `internal/adapters/p133_admission_proof_windows_test.go`（`TestP133AdmissionWitnessForDigestWindows` / `TestP133AdmissionStateScriptContractWindows` / `TestP133AdmissionProofWindows`） | 既有断言与提升腿；witness 加固钉与新增伪造防护断言落点；既有拒绝串与成功面核对 |
| 7 | Go 生产读取面（预判零改动） | `internal/console/agent_runner_admission_state.go` + `internal/console/agent_runner_admission_state_windows.go` + `internal/console/agent_runner_identity_selection.go` | 状态文件严格校验与 C1 主体绑定读取面；本片预判零改动（除非方案书呈列并经停点 1 裁定） |
| 8 | R-8 键名证据（生产侧） | `internal/adapters/ai_probe_copilot.go`（`COPILOT_MODEL` 注入）、`internal/adapters/ai_probe_copilot_executor.go`、`docs/validation/evidence/P124-S2-SG8-REVALIDATION-2/03-byok/00-byok-credential-recheck.txt`（`COPILOT_PROVIDER_MODEL` 五键预检口径） | R-8 键名差异的磁盘事实（工具/文档侧五键 vs 生产注入键）与对齐判定依据 |
| 9 | 准则（CN 权威 + EN 镜像） | `docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.100 §7.5（M 档行 1+4）/ §7.7（盲审窗口，三触发词 = 所有权/停机/身份）/ §13.1（步骤 0）/ §13.3.2（快照节奏）/ §1.8.2（DEV_PLAN）/ §12.4 ⑬ | 额度分层、盲审判定（必抽 1）、步骤 0 必做项、快照节奏、登记分工 |
| 10 | CONTRACTS | `docs/CONTRACTS{,_EN}.md`（准入/令牌绑定叙述段；A5 身份选择门禁） | 零改动预判；R-1 硬化不改变既有信任边界模型 |
| 11 | 安全 / 安装 / 操作文档 | `docs/SECURITY{,_EN}.md`、`docs/INSTALLATION{,_EN}.md`、`docs/OPERATIONS{,_EN}.md` | 零改动预判（若连带信任边界 ⇒ 停报；若新增 setter 使用说明 ⇒ 停点 1 呈列） |
| 12 | ADR 登记 | `docs/ADR_REGISTER{,_EN}.md`（ADR max 71；下一可用 = ADR-072；体例 ADR-064 / ADR-066 / ADR-067 / ADR-068 / ADR-069 / ADR-070 / ADR-071） | ADR-072 顺延预告（本片立项 + 停点 1 裁定 + ② 升级条款如触发）与登记体例 |
| 13 | 门表 | `docs/validation/s1-exit{,_EN}.md` | 零改动声明，00-step0 基线 SHA256 记录只读参照 |
| 14 | DEV_PLAN | `docs/DEV_PLAN{,_EN}.md` P1.9（P145 行尾） | P146 行追加落点（§1.8.2 登记分工：新切片须登 P1.x 段落后才可拆切片） |
| 15 | 台账 | `docs/t027/REMAINING_SLICES{,_EN}.md` | P145 段体例；P146 段新增落点；已知缺陷 DR-24 观察中口径 |
| 16 | 机械基线 | `docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/00-step0/`（`selftest-baseline.txt`、`gate-baseline-{tree,index,ci}.txt`、`tools-gates-baseline-sha256.txt`、`protected-baseline-sha256.txt`、`counts-baseline.txt`、`baseline-summary.md`） | SELFTEST 849/849 与三作用域 `TOTAL_FAIL=0` 基线留痕；`tools/gates/**` 101 文件 SHA256 基线；门表 / CONTRACTS / 准则镜像基线 |

## 读取纪律

- 全部输入只读；任何行号仅作定位提示，以磁盘原文为准。
- v122 及更早快照、P125–P145 报告对与证据包冻结，不追改、不回写（含 P133 证据包与 `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集）。
- 门表 `docs/validation/s1-exit{,_EN}.md`、准则 v1.100、CONTRACTS、INSTALLATION、OPERATIONS、SECURITY、schemas（38）与 fixtures（17）只读（本片零改动预判，若方案揭示连带 ⇒ 停点 1 呈列、越界即停报）。
- P133 报告对与证据包为冻结件；本片只引用 §7 为输入，不改原文（SHA256 恒等为硬断言）。
- `tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集只读复用，不属本片临时件、⑧c 不清除。
- `tools/gates/cjk-newwords.txt` 按需，unknown 即停报、绝不扩白名单。
