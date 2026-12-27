# P143 ③ 事实核对报告

- 角色：prfrail-tester（③ 测试/事实核对位）· DeepSeek V4.1 Flash
- 切片：P143 `S2-SG1-REASSESSMENT`（S-G1 重估 · 评估/重评类 docs-only）
- 工作目录：`d:\LZProjects\prfrail`
- 方式：纯只读（文件读取、`Get-FileHash -Algorithm SHA256`、`git status --porcelain=v1 -uall`、`git diff --numstat`）；未修改任何文件，未运行构建、测试、探针；所有读数取磁盘实测。行号仅为定位提示，以磁盘原文为准。

## 核对范围

1. S-G1 判据句与主锚（v105 / v120 / s1-exit / P76 §4 / ADR-046）
2. 三因子口径与 P122 §4 触发条件（P125 §3.2/§3.4、P122 §4）
3. P142 新事实读数（报告 §3.1–§3.4 + 证据包磁盘工件）
4. P135 事实包只读存在性（`tmp/P135-S2-REAL-DISPATCH-PILOT/`）
5. P140/P141 L/T intent proven 口径
6. P127 前置证据（Gap 1/2/3）与 P123 全链透传在库
7. 门表与 CONTRACTS 零改动基线 SHA256（四件实算）
8. 台账 / DEV_PLAN / ADR-069 登记一致性与 CN/EN numstat 对称
9. 边界零越界（porcelain 全量清单逐项判定）
10. 结论形态措辞扫描（建议态 / 无 PARTIAL 类中间状态词 / 不宣称解锁）
11. 停点 1 裁定转录与方案书/候选件存在性

## 逐项核对表

| 编号 | 检查项 | 结果 | 证据锚（路径 + 行号提示）/ 发现 / 无法核验项 |
|---|---|---|---|
| 1 | S-G1 判据句与主锚 | PASS | `docs/t027/CHECKLIST_v105.md` §四 层 1 行（行号 151 标题、行号 159 所在行）=「CLI 可真实启动经准入的 AI 候选并计费」/「**不通过**（Q2=(a) 判据字面）」/「P76 §4；ADR-046」；`docs/t027/CHECKLIST_v120.md` S-G1 门行（行号 253）现状照录一致；`docs/validation/s1-exit.md` 行号 52 =「核心任务链与 fail-close 场景 | BLOCKED」（`s1-exit_EN.md` 行号 52 镜像同位）；`docs/validation/s1-exit-closeout-assessment.md` §4（行号 44 标题；行号 46「口径 = (a) 判据字面」；行号 47 S-G1 = 不通过）；`docs/ADR_REGISTER.md` ADR-046 所在行（行号 57：Q2 = (a) 判据字面 + 不选 (b) S-G1 折中 PARTIAL + 硬边界含 `s1-exit.md:52` 与 S-G8 保持 blocked） |
| 2 | 三因子口径与触发条件 | PASS | `docs/validation/s2-gate-reassessment.md` §3.2（行号 54 起；三因子行：真实启动行号 58 / 准入证据（经准入的 AI 候选）行号 59 / 计费记录行号 60）；§3.4（行号 68 起；触发条件转述行号 70、所需证据行号 71、本片核查结论行号 72）；`docs/validation/s2-pre-reassessment.md` §4（行号 59 起；触发条件原文行号 64、重评所需证据原文行号 65）——与方案书转述一致 |
| 3 | P142 新事实读数（磁盘逐项） | PASS | 报告 `docs/validation/p142-s2-sg8-revalidation-3.md`：§3.1（行号 45 起；P1 真行号 49 / P2 假行号 50 / P3 假行号 51）；§3.2 四反例（行号 55 起，行号 59–62 均「成立」）；§3.3 推翻条件④ 首命中（行号 71、73）；§3.4 七项（行号 75 起；行号 79–85：① 通过（仅可用性面）/ ② R-1 不可执行 / ③ 未通过（fail-closed）/ ④ 未执行（部分观测）/ ⑤ 部分（不判通过）/ ⑥ 部分（不判通过）/ ⑦ 未执行）。磁盘工件逐项相符（详下「P142 工件实测」） |
| 4 | P135 事实包只读存在性 | PASS | `tmp/P135-S2-REAL-DISPATCH-PILOT/` 存在；`03-real-dispatch-transcript-rerun-20261226.txt` 存在（30752 B，SHA256 `4CCF8B691961961D5D568A8BB0E4E12F2CDA262F3E4EB7C4EDA134FBF7C37CE1`），与 P142 证据包副本 `03-transcript-20261226.txt` 散列一致；未重跑、未修改。局限：`tmp/` 被 gitignore，porcelain 不提供信号；仅按清单核存在性 + 该转录件散列，未逐件重算全部工作集 |
| 5 | P140/P141 L/T intent proven 口径 | PASS | `docs/validation/p141-s2-lt-durability-class-granularity-wiring.md` §3.2（行号 52 起；c6slot 证据三条目行号 64；行为守恒矩阵行号 73–79：c6slot Windows 下 `request-completion` 守恒（prebuild + 卷前提 P 后 proven）、`launch-intent` 与 `terminal-intent` unproven→proven、`launch-identity`/`terminal-closure` 恒 unproven 不联动；结论行号 84）；`docs/validation/p140-s2-lt-durability-class-granularity-contract.md` §3.1（行号 42 五名闭集 + C6 覆盖三名）、§3.2（行号 50 登记）；五名闭集亦见行号 27 裁定转录 |
| 6 | P127 前置证据（Gap 1/2/3）+ P123 | PASS | `docs/validation/s2-assembly-identity-wiring-2.md` §3.1（行号 69 标题；Gap 1 行号 73、Gap 2 行号 74、Gap 3 行号 75 均在库）；P123 全链透传见 v120 快照 §三 近期基线表（`docs/t027/CHECKLIST_v120.md` 行号 212：`v1.96 | P123 S2-ASSEMBLY-IDENTITY-WIRING | c0c9014 + 6354c76 | ✅ 闭环`，含「方案 A 全链身份透传」） |
| 7 | 门表 / CONTRACTS 零改动基线 SHA256 | PASS | PowerShell `Get-FileHash` 实算四件均与预期逐字符相等（详下「基线散列实测」） |
| 8 | 台账 / DEV_PLAN / ADR-069 登记与对称 | PASS | `docs/t027/REMAINING_SLICES.md` P143 段（标题行号 3710；标识行号 3714；起跑登记行号 3732；停点 1 裁定行号 3734）与 `_EN`（标题行号 3697；标识行号 3701；起跑登记行号 3719；停点 1 裁定行号 3721，含 a–e）；`docs/DEV_PLAN.md` 行号 248 / `DEV_PLAN_EN.md` 行号 249（均「停点 1 已裁定 / stop point 1 ruled」）；`docs/ADR_REGISTER.md` 行号 80 / `ADR_REGISTER_EN.md` 行号 81（ADR-069：本片立项 + 停点 1 裁定 + 硬边界「不宣称 S-G1/S-G8 解锁」/「no S-G1/S-G8 unlock claim」）；numstat 对称：ADR `1/0` 对 `1/0`、DEV_PLAN `1/0` 对 `1/0`、REMAINING_SLICES `26/0` 对 `26/0`。观察（非 FAIL，属中段态、预期 ⑧ 回填）：台账状态行（CN 行号 3715 / EN 行号 3702）仍为「停点 1 待用户裁定 / ① 方案书进行中」，与已追加的停点 1 裁定段并存；不影响本项存在性与对称性判据 |
| 9 | 边界零越界 | PASS | porcelain 共 17 项（6 个 `M` + 11 个 `??`），全部落在允许集内（详下「porcelain 全量清单」）；禁止路径命中 0；sessbridge porcelain 空 |
| 10 | 结论形态措辞 | PASS | 对 P143 证据包 11 件（除 selftest 日志）与 6 个改动文件扫描：建议态表述齐全（「建议：S-G1 维持『不通过』（建议、待用户裁定、不构成门表更新）」）；「解锁」全部为否定式；「PARTIAL」仅为「不附加 PARTIAL 类中间状态词」「否决 PARTIAL 折中」「s1-exit 历史行风险说明」及 selftest 日志无关测试名；「部分」仅作 P142 七项口径引用（⑤/⑥ 行，所属因子结论仍「不成立」）；「前半达成」仅作事实读数并明示「不折算为成立 / 不得改写为任何中间状态词」；无任何肯定式解锁或中间状态词用于 S-G1 |
| 11 | 停点 1 裁定转录与方案书/候选件 | PASS | `docs/validation/evidence/P143-S2-SG1-REASSESSMENT/02-stop1/02-stop1-ruling.md` 存在（2706 B），含 a–e（行号 9 / 20 / 21 / 23 / 25）及边界照录（行号 31–34）；`02-stop1/02-stop1-candidates.md` 存在（11454 B）；`01-plan/01-proposal-r1.md` 存在（24581 B） |

## 基线散列实测（第 7 项）

`Get-FileHash -Algorithm SHA256` 实算（输出大写，与预期小写 hex 等值）：

| 文件 | 实算 SHA256 | 与预期 |
|---|---|---|
| `docs/validation/s1-exit.md` | `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC` | 相等 |
| `docs/validation/s1-exit_EN.md` | `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A` | 相等 |
| `docs/CONTRACTS.md` | `31D7B59F219288CB10BE0B60F10F231C6A1935F415815ED6CE29D9340A0EC23D` | 相等 |
| `docs/CONTRACTS_EN.md` | `D5F3A69B103F447A83E51143A6B0BED464D44C3CE7694EFE9BD993BC3024088D` | 相等 |

## P142 工件实测（第 3 项）

| 工件 | 磁盘实测 | 与 P142 报告/方案书 |
|---|---|---|
| `03-p135-elevated/final-error.json` | `finalJson.error` 含 `AgentRunner launch identity unproven` 与 `spawned process reclaimed (stopped)`（行号 11，整串与 P142 报告 §3.1 一致） | 相符 |
| `run-root/runs/usage.json` | 39 B，逐字 `{"calls":2,"tokens":123,"durationMs":5}` | 相符 |
| `run-root/cost-ledger.json` | summary：`reservedAmountMicros` 1000、`settledAmountMicros` 0、`unknownReservedAmountMicros` 1000、`reservedCalls` 2、`settledCalls` 0、`reservedTokens` 1000、`settledTokens` 0；entries 仅 allocation 与 reservation 2 条，无 R/C 结算条目 | 相符 |
| `run-root/state-events.jsonl` | 11 条记录；末条 `agent-runner-event-11`（chain）`RUNNING` → `FAILED`（reason `step-failed`）；sequence 9 为 step `RUNNING` → `FAILED` | 相符 |
| `slot-payloadlen-reconciliation.md` §1（行号 14–17）与磁盘槽位文件 | `run-root/request.slot` 1141 B / payloadLen 1125；`run-root/launch-intent.slot` 831 B / payloadLen 815；`run-root/completion.slot` 16 B / payloadLen 0；`run-root/terminal-intent.slot` 16 B / payloadLen 0（磁盘字节与表一致；无 `identity.*` / `terminal-closure.*`） | 相符 |

## porcelain 全量清单（第 9 项）

```
 M docs/ADR_REGISTER.md
 M docs/ADR_REGISTER_EN.md
 M docs/DEV_PLAN.md
 M docs/DEV_PLAN_EN.md
 M docs/t027/REMAINING_SLICES.md
 M docs/t027/REMAINING_SLICES_EN.md
?? docs/validation/evidence/P143-S2-SG1-REASSESSMENT/00-briefing.md
?? docs/validation/evidence/P143-S2-SG1-REASSESSMENT/00-step0/baseline-summary.md
?? docs/validation/evidence/P143-S2-SG1-REASSESSMENT/00-step0/gate-baseline-ci.txt
?? docs/validation/evidence/P143-S2-SG1-REASSESSMENT/00-step0/gate-baseline-index.txt
?? docs/validation/evidence/P143-S2-SG1-REASSESSMENT/00-step0/gate-baseline-tree.txt
?? docs/validation/evidence/P143-S2-SG1-REASSESSMENT/00-step0/selftest-baseline.txt
?? docs/validation/evidence/P143-S2-SG1-REASSESSMENT/01-plan/01-proposal-r1.md
?? docs/validation/evidence/P143-S2-SG1-REASSESSMENT/02-stop1/02-stop1-candidates.md
?? docs/validation/evidence/P143-S2-SG1-REASSESSMENT/02-stop1/02-stop1-ruling.md
?? docs/validation/evidence/P143-S2-SG1-REASSESSMENT/freedom-list.md
?? docs/validation/evidence/P143-S2-SG1-REASSESSMENT/input-list.md
```

逐项判定：
- 6 个 `M` 文件（ADR_REGISTER CN/EN、DEV_PLAN CN/EN、REMAINING_SLICES CN/EN）：均在允许的登记改动范围内。
- 11 个 `??` 文件：全部位于 `docs/validation/evidence/P143-S2-SG1-REASSESSMENT/**`（本片证据包），允许。
- 禁止路径扫描（s1-exit / CONTRACTS / DELIVERY_DIRECTIVE / INSTALLATION / `schemas/**` / `internal/**` / `tools/gates/**` / CHECKLIST_v 快照 / P125–P142 报告对与证据包 / `tmp/P135-S2-REAL-DISPATCH-PILOT/**`）：命中 0。
- `tmp/P143-S2-SG1-REASSESSMENT/`（脚本、回执、步骤 0 副本）为声明临时件落点，`tmp/` 被 gitignore，故不出现在 porcelain；sessbridge 工作区 porcelain 为空。

## 无法核验项 / 局限

- `tmp/P135-S2-REAL-DISPATCH-PILOT/` 位于 gitignore 的 `tmp/` 下，无法用 git 证明全目录零改动；本片按清单只验存在性，并核 `03-real-dispatch-transcript-rerun-20261226.txt` 的 SHA256 与 P142 入库副本一致（30,752 B，`4CCF8B69…37CE1`）。未运行任何重跑/探针，符合只读约束。
- 除清单明确要求外，未对 P125–P142 冻结报告与证据包做全量内容复核（porcelain 无改动即为零改动证据）。

VERIFY: PASS
