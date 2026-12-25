# P139 GLM Batch-3 — 文档同步面 / 范围锁定 / 编码 / 证据清单批量审计报告

- 审计角色：GLM batch-3 bulk assistant（只读批量审计；本文件为唯一写出件）
- 审计日期：2026-12-25；审计时点 HEAD = `5bd520c`（P138 §11.2 回填提交；与起跑锚点一致，本轮无新提交）
- 审计范围：P139 文档同步面 + 范围锁定 + 编码 + 证据包清单（当前工作树状态）；MANIFEST/SHA 重建属后续 ⑨ 步骤，本报告**不宣称清单终态**
- 审计输入：报告对 `docs/validation/p139-s2-lt-durability-slot-evidence{,_EN}.md`；`docs/ADR_REGISTER{,_EN}.md`（ADR-065）；`docs/t027/REMAINING_SLICES{,_EN}.md`（P139/P140/§7.5）；`docs/DEV_PLAN{,_EN}.md`（P139）；证据包 `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/` 全树；`git status --porcelain -uall`（250 条）、`git diff --numstat`、`git diff --check`
- 方法：全部为磁盘直读机械核验（BOM/EOL 字节检测、围栏逐字节比对、artifacts 路径逐条 Test-Path、porcelain 白名单比对、P126–P138 共 14 个历史证据包横排对照）；不采信报告自身转述

## 结论速览

**PASS WITH FINDINGS** —— 文档同步面（ADR-065 / 台账 / DEV_PLAN / 报告对围栏）CN/EN 结构对称、关键要素齐备、`artifacts` 与 `sixstage` 围栏逐字节一致（batch2 修复 F-B2-1 已落地）；范围锁定零越界、sessbridge 零改动、`git diff --check` 干净；证据包 157 件 / 50 轮 / 0 store 与清单声明相符，235 条 artifacts 路径全部在盘。发现 **2 项编码类 findings（D-1 / D-2，均建议 ⑨/⑧c 归一化修复）** 与若干预期未决项（见 §7），无范围锁定破坏、无同步面漂移。

## 1 ADR-065（CN/EN）

| 检查项 | CN | EN | 结果 |
| --- | --- | --- | --- |
| 行数存在性（`| ADR-065 \|`） | 1 行 | 1 行 | ✅ |
| 列结构（`\|` 计数 = 5，4 列） | 5 | 5 | ✅ 结构对称 |
| stop1 H-1-A 裁定（仅取证、暂不接线） | ✅ | ✅ | ✅ |
| P140 候选登记（不启动） | ✅ | ✅ | ✅ |
| ⑦ r5 额度例外登记（2026-12-25） | ✅「同类额度例外第 5 例（前四例 = OB-165 / OB-166 / ADR-063 / ADR-064）」 | ✅「5th same-class quota exception」+「OB-165 / OB-166」 | ✅ |
| 「不得作为先例」 | ✅ | ✅（not a precedent / not be a precedent） | ✅ |
| §7.5 修订片挂账 +1 | ✅「§7.5 修订片挂账 +1」 | ✅「§7.5」+「ledger +1」 | ✅ |
| 四要素（裁决人 = 用户；日期 = 2026-12-25；理由；依据） | ✅ | ✅（arbiter = user） | ✅ |
| 依据路径 `02-stop1/02-stop1-ruling-r5.md` | ✅ | ✅ | ✅ |
| 依据文件在盘 | `02-stop1/02-stop1-ruling-r5.md`（1,589 B）存在 | 同 | ✅ |
| numstat | +1/-0 | +1/-0 | ✅ 对称 |

## 2 台账 / DEV_PLAN（P139）

| 检查项 | CN | EN | 结果 |
| --- | --- | --- | --- |
| P139 段标题（`### P139 — S2-LT-DURABILITY-SLOT-EVIDENCE`） | 1 处 | 1 处 | ✅ |
| 状态 ✅ 完成 / completed | ✅ | ✅ | ✅ 对称 |
| DEV_PLAN `- [x] S2-LT-DURABILITY-SLOT-EVIDENCE (P139) [Plan:P1.9]` | 1 处 | 1 处 | ✅ |
| P140 候选登记保留 + 「未启动 / not started」 | ✅（1 处） | ✅（1 处） | ✅ |
| §7.5 挂账保留 | ✅（「§7.5…挂账」4 处） | ✅（§7.5 共 77 处） | ✅ |
| 完成记录关键数字对称（45.1% / 9cae4ed9 / 8b9f69fa / 50/50） | 各 1 处 | 各 1 处 | ✅ |
| numstat | +30/-0 | +30/-0 | ✅ 对称（DEV_PLAN 亦 +1/-0 对称） |
| 台账/报告 GLM 批次状态 | 「GLM 批次 1 实派（批次 2 / 3 未派）」 | 同 | ⚠️ 相对当前状态已过期（见 §7 预期未决 P-3） |

小注（非缺陷）：DEV_PLAN P139 行内「停点 1 已裁定 H-1-A」出现两次（前段详述 + 行尾收口各一次）；CN/EN 两侧形态一致，属对称的措辞冗余，不构成漂移。

## 3 报告对围栏（artifacts / sixstage）

| 检查项 | 结果 |
| --- | --- |
| `artifacts` 围栏每文件恰 1 个 | ✅ CN=1 / EN=1 |
| `sixstage` 围栏每文件恰 1 个 | ✅ CN=1 / EN=1 |
| `artifacts` 围栏 CN vs EN 逐字节 | ✅ **一致**（两侧均 25,066 字符；batch2 F-B2-1 修复已落地） |
| `sixstage` 围栏 CN vs EN 逐字节 | ✅ **一致**（两侧均 9,040 字符） |
| 行数对称 | ✅ CN=601 / EN=601 行 |
| 报告对编码 | ✅ 双侧 UTF-8 BOM + LF，CRLF=0 |
| EN 字节量对账 | batch2 审计时 81,456 B → 现值 81,459 B（+3 B = F-B2-1 逐字转录修复落盘）；CN 76,993 B 未变 |

### 3.1 artifacts 清单核验

- 条目数：**235 条**（路径全部互异；标签全部为 `repo`）。
- 在盘存在性：**235/235 全部存在，0 缺失**。
- 构成：15 件仓库级（6 文档 + 2 报告 + 3 测试文件 + 4 个 `tools/p139-rig` 脚本）+ 220 件证据包内文件（含 05-evidence 全部 157 件）。
- 相对当前磁盘的**未列差额（15 件，均属 ⑨ 刷新预期，非缺陷）**：`05-gates/` 12 件（⑨ 门禁日志，采集进行中）、`06-dispatch-receipts/06-glm-batch2.json` 与 `06-glm-batch3.json`（批次收据，⑨ 随清单重建补录）、`06-glm/batch2.md`（batch2 输出；batch3.md 即本文件，⑨ 同步补录）。
- `MANIFEST.md` / `SHA256SUMS.txt` 本身已在清单内，但两者均为「步骤 0 初步件」（MANIFEST 自述待重建；SHA256SUMS 仅 13 行步骤 0 子集）——**按授权不宣称终态，随 ⑨ 重建**。

## 4 证据包清单与编码

### 4.1 目录/文件计数

| 顶层项 | 件数 | 与清单核对 |
| --- | --- | --- |
| 00-step0 | 5 | ✅ 与 artifacts 清单一致（4 txt + baseline-summary.md） |
| 01-plan | 1 | ✅ |
| 02-stop1 | 3（candidates / ruling / ruling-r5） | ✅ |
| 04-reviews | 24 | ✅ 与 artifacts 清单逐条一致 |
| 05-evidence | **157**（matrix 5 + rounds 150〔50 目录 × 3 文件〕+ journal.jsonl + premise.json） | ✅ **157 件 / 50 轮 / 0 store 目录**（05-evidence 下仅 matrix 与 rounds，无 store） |
| 05-gates | 12 | ⚠️ ⑨ 门禁日志在采（本轮实测 `final-test-c6slot-adapters.txt` 被占用，⑨ 采集进行中） |
| 06-dispatch-receipts | 26 | ⚠️ artifacts 清单列 24（差额 = batch2/batch3 收据，⑨ 补录预期） |
| 06-glm | 2（batch1 / batch2） | ⚠️ artifacts 清单列 1（差额 = batch2.md，⑨ 补录预期） |
| 顶层散件 | 5（00-briefing / freedom-list / input-list / MANIFEST / SHA256SUMS） | ✅ |
| 游离目录/文件 | 无（顶层仅上述 8 目录 + 5 文件；各目录内无预期外子项） | ✅ |

### 4.2 编码（全量扫描，非抽样）

| 类别 | 结果 |
| --- | --- |
| 包内 `.md`（35 件） | ✅ 35/35 BOM + LF；CRLF=0；无 no-BOM 件 |
| 包内 `.json`（135 件） | ✅ 135/135 无 BOM；⚠️ **4 件 CRLF**（见 D-1） |
| 包内 `.txt`（17 件）/ `.jsonl`（1）/ `.log`（1） | 全部无 BOM；`SHA256SUMS.txt`、`00-step0` 4 件、`journal.jsonl`、`matrix/run.log` 均 LF ✅；⚠️ `05-gates` 12 件中 5 件 CRLF（见 D-2），1 件被占用未能读取（`final-test-c6slot-adapters.txt`） |
| `.bin`（50 件） | 未适用（二进制） |

**D-1（缺陷，编码）**：`06-dispatch-receipts/06-glm-batch1.json`、`06-glm-batch2.json`、`06-glm-batch3.json`、`08-docs-a.json` 共 **4 件收据 JSON 含 CRLF**。依据：仓库硬规则 `.json = UTF-8 无 BOM + LF`；横排对照 P126–P138 共 14 个历史证据包、263 件收据 JSON **CRLF 全部为 0**，P139 为唯一含 CRLF 的包。旁证：⑥ r1 sixstage I-1（Low）曾登记 `06-independent-scan-r1.json` CRLF，该件现已为 LF（说明归一化曾执行过一轮，残余 4 件未归一）。**处置建议：⑨/⑧c 前统一改写为 LF**（不改 JSON 值/序），本轮依只读纪律不代改。

**D-2（待归一，编码）**：`05-gates/final-contracts.txt`、`final-test-default-all.txt`、`final-test-p136native.txt`、`final-test-p139-state.txt`、`selftest-final.txt` 共 5 件含 CRLF（gofmt/build/vet 类 7 件为 LF）。横排对照 60+ 个历史包 `*gates*` 目录 txt：除 P95 一件历史件外 **CRLF 全部为 0**。属 ⑨ 门禁日志落盘形态偏差，建议 ⑨ 采集收口后统一 LF 归一（与 D-1 同轮处置）。

## 5 范围锁定

| 检查项 | 结果 |
| --- | --- |
| `git status --porcelain -uall` | 共 250 条 = 7 件已跟踪修改 + 243 件未跟踪新增；无删除项 |
| 已跟踪修改白名单 | `docs/ADR_REGISTER{,_EN}.md`、`docs/DEV_PLAN{,_EN}.md`、`docs/t027/REMAINING_SLICES{,_EN}.md`（全部 P139 声明面）+ `internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go`（+62/-15；P139 声明测试文件，已在 artifacts 清单）——**白名单外零修改** |
| 未跟踪新增 | P139 证据包（235 件）+ 报告对 2 件 + 2 个新测试文件（`agent_runner_native_p139_windows_test.go`、`agent_runner_replay_store_c6_lt_active_windows_test.go`）+ `tools/p139-rig/` 4 脚本——全部在 P139 声明交付面内 |
| `docs/CONTRACTS{,_EN}.md` | 零 diff ✅ |
| `docs/DELIVERY_DIRECTIVE{,_EN}.md` | 零 diff ✅ |
| `docs/validation/s1-exit*` | 零 diff ✅ |
| `schemas/`、`testdata/` fixtures | 零 diff ✅ |
| `tools/gates/**`（含判据本体与 cjk-newwords） | 零 diff ✅ |
| `tools/p134-rig`、`tools/p136-rig` | 零 diff ✅ |
| `internal/adapters/agent_runner_replay_store_c6_evidence.go` 及其它生产 store 文件 | 零 diff ✅（无任何其它 internal/adapters 源文件出现在 porcelain） |
| `internal/console/p83_security_findings_test.go` | 零 diff ✅ |
| P134/P136/P137/P138 报告对与证据包 | 零 diff（冻结不追改）✅ |
| `git diff --check` | exit 0，无空白/冲突标记 ✅ |
| sessbridge 仓库 | porcelain = 0，零改动 ✅ |
| `tmp/` 顶层 | `.gitkeep` + `gates-cache/` + `P135-S2-REAL-DISPATCH-PILOT/`（〇.5 工作集只读复用，声明保留）+ `P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`（声明落点，8,709 件，⑧c 清理待办）+ `_probe_ps.ps1`（627 B，2026-12-25 11:46，PS ConvertTo-Json 形态探针一次性脚本，位于声明落点外，建议 ⑧c 一并清除）+ 本轮审计自建 2 件 diff 暂存（已即时清除） |

## 6 报告对 H-1-A 关键表述对称性（抽查）

`记录类覆盖边界/record-class coverage boundary`（5/5）、`证据满足 (a)(b)(c)`（4/4）、`unproven`（7/7）、`P140`（8/8）、`H-1-A`（14/14）计数 CN/EN 完全一致；「暂缓/deferred」类计数 CN 5 vs EN 4，为个别句式措辞差异，非结构缺项，核验非 §7/§8 义务句（义务句 4/4 对齐）。不构成缺陷，登记为 Low 观察即可。

## 7 缺陷与预期未决项分账

**缺陷（本轮不代改，留待授权步骤处置）**

- D-1：4 件收据 JSON CRLF（`06-glm-batch1.json` / `06-glm-batch2.json` / `06-glm-batch3.json` / `08-docs-a.json`）→ 建议 ⑨/⑧c LF 归一。
- D-2：5 件 `05-gates` txt CRLF（1 件因被占用未读，归一前需复核）→ 建议 ⑨ 采集收口后同轮 LF 归一。

**预期未决项（非缺陷，按流程收口）**

- P-1：`MANIFEST.md` / `SHA256SUMS.txt` 重建 + artifacts 围栏刷新（补录 `05-gates` 12 件、batch2/batch3 收据、`06-glm/batch2.md`、`06-glm/batch3.md`）——⑨。
- P-2：⑨ 门禁终读数（`05-gates` 现有 12 件仍在采集/收口中）——⑨。
- P-3：报告对与台账的 GLM 批次状态回填：现文案「批次 1 实派（批次 2 / 3 未派）」已过期（batch2 已实派且产出 batch2.md；batch3 收据在盘、batch3.md 即本文件）；报告自身已标注「收口 `[⑧b 回填]`」——⑧b/⑨。
- P-4：`tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`（8,709 件）与 `tmp/_probe_ps.ps1` 清理——⑧c。
- P-5：⑩ 报授权（未提交未推送；本轮亦未执行任何 git add/commit/push）。

## 8 审计纪律声明

本轮全程只读（除本文件）：未修改任何代码/文档/证据件；未执行 `git add`/`commit`/`push`；未触碰 `d:\LZProjects\sessbridge`；审计过程中在 `tmp/` 产生的 2 件 diff 暂存（`p139-audit-diff1.txt` / `p139-audit-diff2.txt`）已即时清除。

GLM-BATCH3: DONE
