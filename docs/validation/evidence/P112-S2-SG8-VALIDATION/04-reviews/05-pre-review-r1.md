# ⑤ 预审 r1 回执（逐字归档 · DeepSeek V4 Pro (deepseek) · 2026-12-05）

审查完成。以下是逐点判定与总评。

---

## P112-RESUME S2-SG8-VALIDATION · ⑤ 预审报告（只读，未改任何文件）

**审查基盘**：磁盘证据包 + 台账 P112 段（双语）+ 代码锚点实测 + 准则/契约/SECURITY 逐字核对。代码行号以 `git` 工作树实读为准；`recordHash` 以 JCS 独立重算核验；冻结件以 SHA256 重算核验。

### 1. 结论表述与用户裁定方向 2 的一致性 — **PASS**

- 台账 P112 段「现状缺口」行：「S-G8 保持 blocked（本片不改门表、不改判据本体，状态更新留 S2 前重评片）」——与裁定逐字一致；`CHECKLIST_v95.md` 门表 S-G8 行与「唯一入口 = S2 enforcement 真实接入 ⇒ S2 前重评（S-G1 / S-G8）解锁」与裁定解锁入口逐字一致；git 层面门表零改动（无 CHECKLIST M）。
- 全部磁盘证据（`03-stop-report.md`、`02-probe-ledger-resume.md` §5/§6、台账）**未发现**把「结构性 blocked」写成「已通过/已验证」或反向夸大的措辞；`03-stop-report.md` §5 的三方向为候选列表且明示「② 不决策、不排序」。
- 最终结论件（报告对 `s2-sg8-validation{,_EN}.md`）尚待 ⑧a 产出，属计划内。

### 2. C1-r2 证据链完整性 — **PASS**（1 条 Low）

- **COMMAND 与真实 argv 一致**：`c1-pass/01-stdout.txt` 的 `COMMAND:` 与 `--out` 产物路径、`availability.json` 实际落点一致，`probeId`/`requestsUsed` 全链一致。
- **availability.json 严格可解码**：无 BOM、尾字节 LF、严格 JSON 解码通过（实测）。
- **recordHash 合法且自洽**：以 RFC 8785 JCS 规范化 `availability` 对象 + 域前缀 `proofrail:ai-availability:1\n` 重算 SHA256 = `e59f6efc…6051da`，与落盘值 **MATCH**（独立重算实证）。
- **§4 预登记先于执行**：NTFS 旁证——账本创建时间早于 `availability.probedAt`（`09:30:44Z`）；§4「已登记（结算见 §5）」结构自述一致。
- **§5 结算加总正确**：付费 1/8（仅 C1-r2 一笔真实 provider 请求）、premium 1/190；C2 记 0（不可执行）、C3–C8 记 0（未发生），加总无透支。
- **Low-1**：审查要点预期的「C3–C8 0 permit 的 Test-Path 实测旁证」在磁盘证据中**不存在**——只有自述。逻辑上「C3 从未执行 ⇒ permit 不可能存在」自足，但建议 ⑧a 前补一条 `Test-Path` 捕获（permit marker / run-root），或明写「由 C3 未执行推得、无独立 Test-Path 捕获」。

### 3. ② 结构性阻断论证 — **PASS**（1 条 Low）

- **REFUSED 摘要一致**：`00-guard-precheck.txt` 原始捕获中 `NAME_FORM` 与 `HANDLE_FORM` 同为 `sha256:3bc7b850…7fe5eb` ✓；错误文本同时点名 policy directory 与 parent directory 各「5 mutation right(s)」⇒ 无 ACL 预制旁路，论证成立。
- **判据自述逐字一致**：`agent_runner_policy_write_guard.go:21-24` 与 `02-code-anchors.md` §1 引文逐字相同（已实读核对）；`agent_runner_policy.go:495`（`os.MkdirAll`）、`:530`（`observeDomain(nil, managedWriteProof)`）、`:775`（`VerifyManagedAgentCannotWritePolicyDomainHandles`）全部与磁盘一致。
- **拒绝链锚点**：`runtime_agent.go:295`（permit 认领）/`:304`（run-root 标记）/`:376`（Step 6b 冻结，拒绝点）/`:465`（Step 8 引擎，不可达）——精确；「早于 spawn、早于 permit 认领后的引擎」表述准确。
- **Low-2**：`02-code-anchors.md` §3 表格与账本 §6 链中的 `:308`、`:316`、`:325-326` 存在 1–5 行偏差，引向注释行而非语句行。不改变任何结论，建议 ⑧a 前勘误或标注「注释行锚定」。
- 可重放性满足 §13.1.20：guardprobe 源码逐字归档（`01-guard-probe-source.go.txt`）、verify-install-source 源码在 `00-resume-probe.md` §5，均已从 tmp 清理。

### 4. 安全语义引用 — **PASS**

- **SECURITY.md 信任边界**：第 11 行「S1 信任本机 OS……相同 OS 用户下目录分离不是恶意进程沙箱」与 `write_guard.go:14` 的引用一致，引用属实。
- **P85 T2/F01**：`write_guard.go:3`「T2 / F01 (P85 fix round 3)」、`runtime_agent.go` Step 6b 注释「T2 / finding F3」属实；替代单测 `p85_t8a_tester_test.go` 与 `agent_runner_native_a6_test.go` 均存在（Test-Path 实测 True）。
- **与 CONTRACTS A4/A5/A6 无冲突**：结构性阻断发生在装配 Step 6b 的 T2 写守卫（fail-closed 即契约要求的行为），证据未主张改 A4/A5/A6 或 S-G8 判据本体；S-G8 门表行未动。

### 5. 台账双语对称与冻结纪律 — **PASS**

- P112 段 CN/EN 各 24 行、表格管道符总数 81/81 全等；状态 `🔄 复跑中` / `🔄 Resuming` 对称。
- 冻结纪律未违反：git 工作树 21 项 = 台账对 2 M + 新证据 19 untracked，**冻结 27 件无 M**；冻结 27 件 SHA256 与 `SHA256SUMS.txt` 重算 **0 mismatch**。
- **Low-4**：状态行尚未登记第三次结构性阻断与方向 2 裁定，属待 ⑧b 回填（非错误）；回填时勿遗漏「方向 1 排入 S2 主线、方向 3 不采纳」与解锁入口。

### 6. ④ 门禁中态 — **PASS**

- 实测 tree 作用域：`G8-a PASS`（19 paths）、`G8-b FAIL`（`00-resume-probe/00-resume-probe.md not listed in payload`）——与预期中态完全一致。⑨ 收口时重建清单的处置与 P113 先例一致。
- 冻结 27 件哈希不变已实证（见上）。

### 7. 风险与降级援引 — **PASS**

- C4–C8 如实登记为「未执行（结构性阻断）」，**未**写成「设计缺口」；C9/C10 明示「无可复用工件」；KL-4「未观测」。未发现本可在本机完成而被漏报的验收项。
- **C8 的 R-3 降级未被错误援引**：`03-stop-report.md` §3 明写「R-3 降级须主控/用户裁定，本片不自行替代」，账本 §6「未降级」；冻结旧件 `02-execution-notes.md` §6 亦写「本次不援引该降级条件为已满足」。合规。
- 额外正向核对：`ai-install-source-proof.json` 与 `04-admin-install-dir-precheck.txt` 读数一致；`recordedAt 09:30:19Z` 早于 `probedAt 09:30:44Z`，时序合理。

---

## 总评：**PASS**

无 Medium、无 High 发现。结论与用户裁定方向 2 一致、证据链自洽（含 JCS 重算 recordHash 与冻结件哈希重算两项独立实证）、安全语义引用属实、门禁中态与 P113 先例吻合。

**Low 清单（⑧a 前建议处理，不阻塞）**：

| # | 位置 | 建议 |
|---|---|---|
| Low-1 | `02-win/c3/` 证据 | 补 0 permit 的 `Test-Path` 实测捕获，或明写「由 C3 未执行推得」 |
| Low-2 | `c3/02-code-anchors.md` §3、`02-probe-ledger-resume.md` §6 | 勘误行号 `:308→309`、`:316→321`、`:325-326→326-327`（或标注注释行锚定） |
| Low-3 | `c3/03-stop-report.md` §5 候选方向 2 | ⑧a 写最终结论时逐字采用用户裁定证据集四要素 |
| Low-4 | 台账 P112 段（双语） | ⑧b 回填第三次阻断与方向 2 裁定、解锁入口、方向 1/3 处置，勿遗漏 |

（本预审全程只读：未改文件、未 commit/push、未执行任何付费调用。）
