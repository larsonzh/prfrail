# P112 报告：`S2-SG8-VALIDATION`（复跑收口 · S-G8 结构性 blocked · 停于 ⑩ 不提交）

- 切片：`S2-SG8-VALIDATION`（P112 复跑，P113 修复后自 C1 续跑）· 规模 M · 中高风险（真实候选 / 机器状态 / 计量）
- 日期：2026-12-05 · 主控 = `DeepSeek V4 Pro (deepseek)` Max · ⑧a 载体 = `DeepSeek V4.1 Flash (deepseek)` High
- 基线：HEAD = origin = `4f8a5c6`（P113 闭环 `dac8a33` 之后）· 准则 v1.95 未升版
- 角色链：① `DeepSeek V4 Pro (deepseek)` Max · ② `DeepSeek V4.1 Flash (deepseek)`（含 D = 1 漂移登记，影响评估见 `02-vm/03-carrier-drift-impact.md`）· ③ `DeepSeek V4.1 Flash (deepseek)` · ⑤ `DeepSeek V4 Pro (deepseek)` · ⑥ `MAI Code 2 Flash (copilot)` · 盲审 `GPT-5.3-Codex (copilot)` 常规档 · ⑦ `GPT-6.2 Sol (copilot)` Max 主读 + `Gemini 4 Neon (copilot)` Extra High 交叉复核（双腿同环排期）

## 1 结论

- **S-G8 在 Windows S1 同身份主机 = 结构性 blocked**，fail-closed 为预期设计（P85 T2/F01，`docs/SECURITY.md` 信任边界）。
- 本片结论按用户 2026-12-05 裁定方向 2 收窄，不越界：S-G8 状态保持 blocked、门表零改动。
- 解锁入口不变 = S2 enforcement 真实接入 ⇒ S2 前重评（S-G1/S-G8）。
- 方向 1 排入 S2 主线（不另立新切片）：S2 启动 → enforcement 真实接入（托管身份隔离 / 受限令牌）→ S-G8 解锁重评，待用户排片点名。
- 方向 3 不采纳：命令矩阵不平移、环境不变。
- 证据集 = C1-r2 host-auth 通过 + C2 不可执行（R-1）+ ② 结构性阻断实证（REFUSED 摘要 + 拒绝链 + 判据自述）+ 既有单测；裁定原文见 `06-direction2-ruling.md`。

## 2 七项验收口径逐项状态

| # | 验收口径 | 状态 | 证据 |
|---|---|---|---|
| 1 | host-auth（`ai check`） | **通过**：`exit=0`、`status=available`、`requestsUsed=1`、DUR 25.4 s | `02-win/c1-pass/availability.json` + `02-win/c1-pass/01-stdout.txt`；recordHash `sha256:e59f6efc…6051da` |
| 2 | BYOK 禁闭与注入 | **不可执行（R-1）**：四必需键 + 可选 `COPILOT_PROVIDER_WIRE_API` 均 `PRESENT=False`，`ProofRail/*` 目标 0 | `02-win/c2-pass/00-byok-credential-recheck.txt` |
| 3 | 正向 run 端到端 | 结构性未执行 | 装配 Step 6b 冻结策略处被管理身份写入证明恒拒（fail-closed） |
| 4 | 三态注入 | 结构性未执行 | 同上；三态互不推的实测面随 C3 未提交 |
| 5 | 计量解码（C10） | 结构性未执行 | 无真实 run ⇒ 无可解码的 `usage.json` 工件 |
| 6 | 矩阵对照（C9） | 结构性未执行 | 无可复用工件 |
| 7 | 三负例（C6/C7/C8） | 结构性未执行 | KL-4 未观测；C8 的 R-3 降级未援引（替代前提 C6/C7 同未执行 ⇒ 前提不成立） |

- BYOK 项替代证据仅 C1-r2 host-auth 可用性与 P85 `p85_t8a_tester_test.go` 的静态禁闭单测；BYOK 正向禁闭与注入**未验证**，不以可用性替代禁闭结论。
- C7 口径勘误见 `07-c7-a6-errata.md`；本报告不引用冻结方案书里「cancelled 与 failed 并列接受」的表述。

## 3 结构性阻断证据

- 判据自述（`internal/adapters/agent_runner_policy_write_guard.go:21-24`）：S1 上管理身份即操作员身份、策略目录由装配自身创建，故所有者持突变权、证明不可能成功——拒绝即预期，不是缺陷。
- 拒绝链定位：`internal/console/runtime_agent.go:295`（permit 申领）→ `:304`（run-root 标记）→ `:309`（replay store）→ `:326`（snapshot store）→ `:376`（Step 6b 冻结策略）→ `:465`（Step 8 引擎）；冻结位于 permit 与引擎之间，拒绝时零启动。
- guard 预检两形态同摘要：name 形态与 handle 形态均 `REFUSED`，digest 同为 `sha256:3bc7b850…7fe5eb`；policy 目录与父目录各 5 项 mutation rights（`02-win/c3/00-guard-precheck.txt`）。
- 无生产旁路：生产侧环境读取 4 + 3 处均为装配自身冻结集与收紧检查，测试侧 12/6 与 25/10 同理；`managedWriteProof` 未导出且恒空。
- 反例单测：`internal/console/p85_t2_frozen_policy_tester_test.go` 钉住「不可证明即拒绝」。

## 4 计量与账目

- 付费 provider 调用 1 次（额度 8 次）；premium 1（上界 190）——口径为 §7.6 预算计量，非供应商账单；真值以 `usage.json` 与 R-C 结算为准。
- permit 认领 0：C3–C8 从未提交，`c3` 至 `c8` 的 marker 均 `EXISTS=False`（`02-win/c3/04-permit-absence-check.txt`）。
- 重试 0；C1-r2 一次即通，未产生额外付费。
- 证据保真：复跑新增件一律落新子目录与新文件名，冻结件只读不动；SHA256 复核见 `02-win/00-resume-probe/05-frozen-integrity-recheck.txt`。

## 5 审查链记录

| 步骤 | 载体 | 轮次 | 结果 |
|---|---|---|---|
| ③ 核对 | `DeepSeek V4.1 Flash (deepseek)` | 1 | `FINDINGS`（F-1/F-2 行号勘误）→ ② 整改 |
| ④ 门禁 | — | 1 | G8-a 19 路径 OK；G8-b 红 = 新件未入冻结清单（预期中态，⑨ 重建收口） |
| ⑤ 预审 | `DeepSeek V4 Pro (deepseek)` | 2 | r1 `PASS`（4 Low 全处置）+ r2 复审（终态仅 M-7.2 格式项，机械修复闭合） |
| ⑥ 独立扫描 | `MAI Code 2 Flash (copilot)` | 3 | r1 `FINDINGS`（2 Low）→ r2 → r3 `PASS` |
| 盲审 | `GPT-5.3-Codex (copilot)` 常规档 | 1 | `PASS`（§7.7 必抽，不占 1+3 额度） |
| ⑦ 终审 | `GPT-6.2 Sol (copilot)` Max | 4 | r1（1 High + 6 Medium）→ r2/r3/r4 收窄（额度 1+3 用尽） |
| ⑦ 交叉复核 | `Gemini 4 Neon (copilot)` Extra High | 3 | r1（4 Medium + 3 Low）→ r2 `PASS` → r3 抓 M-7 原始件缺陷 → 修复后由 ⑤ r2 终验 |

- ⑦ 双腿同环排期：Sol 与 Neon 同环起跑与收口，未出现「Sol 闭环后再跑 Neon」的串行形态。
- ⑤ r1 的 4 项 Low 全部处置；r2 复审残留项仅为格式机械项，已就地修复并复读闭合。

## 6 勘误与登记

- C7/A6 勘误（`07-c7-a6-errata.md`）：外部终止 ⇒ 运行侧观测为非零自然退出 → `failed` 并保留 `exitCode`；运行侧实际收到取消 → `cancelled`；闭集断言不变。
- §13.1.20 commandErrata：`anomalies.md` 的 E-1 / E-2 为捕获件 `COMMAND:` 摘要与真实命令不一致的权威更正，`index.json` 同步指针；捕获件载荷不改写。
- 载体偏离：② 首派未传限定名模型 ⇒ 实际载体偏离（`D = 1`），影响评估已落盘；该轮 ② 不得宣称与 ① 载体独立。
- 主控漂移计数 = 1（延续）；再出现 1 次即触发停止条件⑥。
- 归档：⑤⑥⑦ 与盲审的逐字回执已落盘 `04-reviews/`（⑧b 归档）；本报告正文仍为结论级转录。
- artifacts 声明：台账对为修改项，其余为复跑新增且尚未跟踪；第二列统一 `repo`，处置取值以门禁闭集为准。
- 计数：R = 0、D = 1；无中途中止。

## 7 下一步

- S-G8 保持 blocked；解锁入口 = S2 enforcement 真实接入（托管身份隔离 / 受限令牌）⇒ S2 前重评（S-G1/S-G8）。
- 方向 1 排入 S2 主线，待用户排片点名；本片不另立新切片，命令矩阵与环境不变。
- 本片止步于 ⑩ 停点：只暂存、不提交、不推送；建议提交信息（英文）`docs: close P112 S-G8 validation with the structural-blocked ruling`。
- ⑩ 授权后生成 v96 快照（P112 收口 + P113 闭环双记录，滚动窗口 v94/v95/v96）。

## artifacts

```artifacts
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/00-resume-probe.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/01-pinned-cli-recheck.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/02-host-auth-credential-recheck.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/03-install-source-precheck.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/04-admin-install-dir-precheck.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/05-frozen-integrity-raw.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/05-frozen-integrity-recheck.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-resume-probe/frozen-recheck.ps1	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger-resume.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/ai-install-source-proof.json	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1-pass/01-stdout.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1-pass/02-stderr.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1-pass/availability.json	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1-resume/01-stdout.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1-resume/02-stderr.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1-resume/03-out-record-absent.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c2-pass/00-byok-credential-recheck.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/00-guard-precheck.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/01-guard-probe-source.go.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/02-code-anchors.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/03-stop-report.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c3/04-permit-absence-check.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/06-blind-review.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/07-final-review-r1.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/07-final-review-r2.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/07-final-review-r3.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/07-final-review-r4.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/07-neon-cross-check-r1.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/07-neon-cross-check-r2.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-reviews/07-neon-cross-check-r3.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/05-resume-briefing.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/06-direction2-ruling.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/07-c7-a6-errata.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/anomalies.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/index.json	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/MANIFEST.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/SHA256SUMS.txt	repo
docs/validation/s2-sg8-validation.md	repo
docs/validation/s2-sg8-validation_EN.md	repo
```

## 8 ⑥ 原文转录

- 转录口径：⑥ `MAI Code 2 Flash (copilot)` 三轮结论的结论级转录；五段标题按序落在围栏内，Section A 首行与围栏末行取同一结论值。

```sixstage
## Section A
INDEPENDENT SCAN: PASS
扫描对象：P112 复跑最终形态 —— 报告对、台账 P112 段与复跑新增证据件。

## Section B
无 Medium+ 级发现；r1 的 2 项 Low 已在 r2 前处置完毕。

## Section C
- 结论口径与用户裁定方向 2 一致：S-G8 保持 blocked、门表零改动、解锁入口 = S2 enforcement 真实接入。
- 七项验收状态与证据路径逐项可解析；BYOK 项如实标注「不可执行（R-1）」，未被写作通过。
- C7/A6 勘误与 §13.1.20 commandErrata 均已登记；报告未再引用冻结方案书的并列表述。

## Section D
- 结构性阻断证据链闭合：判据自述、拒绝链定位、两形态同摘要 REFUSED、5 项 mutation rights、无生产旁路、反例单测。
- 计量与 permit 认领口径与捕获件一致：付费 1/8、premium 1/190、permit 0、重试 0。
- 双语对称与围栏形态由 ⑨ 实读复核，围栏内无后置内容。

## Section E
结论范围限于方向 2 口径的收口；若后续实测显示同身份主机可过写入证明、或文件路径不可解析、或台账与报告结论偏离裁定，即推翻本 PASS。

INDEPENDENT SCAN: PASS
```

> 注记：围栏内为结论级转录（非逐字）；五段标题与首末结论行按 G7-f 形态落位；⑤⑥⑦与盲审的逐字回执已由 ⑧b 归档 `04-reviews/`。

## 9 提交与 CI

- 主提交 `151eacf`（`docs: close P112 S-G8 validation with the structural-blocked ruling`，46 件 +1835/-12）已推 `origin/main`（SSH，`4f8a5c6..151eacf`；未推 gitee）。
- CI run `47556573175`（head `151eacf`，attempt 1）：conclusion `success`；`Go ubuntu-latest` => success、`Go windows-latest` => success；dispatch 专用三作业常态 skipped。
- 双腿 `Gates` 实测：`SELFTEST: PASS 820/820`、`TOTAL_FAIL=0`（两腿同）。
- 包级 `ok`：ubuntu `Test` 15 ok + `Race` 6 ok（adapters / chain / console / gates / guard / tickets）；windows `Test` 15 ok；`FAIL` 0。
- 回填提交（本件 + 台账完成记录补 commit/run）紧随本取证后提交并推送；其自身 run 不再新增提交。

DOCS: DONE
