# P149 报告：S2-IDENTITY-CLOSURE-EVIDENCE（identity/closure 槽耐久证据生产 · 实现/验证类 · 高风险 · 停于 ⑩ 报授权）

- 切片：`S2-IDENTITY-CLOSURE-EVIDENCE`（P149；来源 = 台账解锁链候选登记位「第一环已启动（P148）」第二环 + 用户 2027-01-02 点名转正）· 分级 `[SLICE]` · 实现/验证类（identity/closure 槽耐久证据生产；只取证不接线）· 规模 M-L · **高风险**（真实子进程 kill = 机器状态与停机语义 / 身份语义 / 深水轮）
- 日期：2027-01-02 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `23b158e` · 准则 v1.100（未改）· SELFTEST 849/849 · 步骤 0 三作用域 `TOTAL_FAIL=0`（index changed=0 / tree changed=0 / ci changed=2）
- 角色链：① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1（方案书 r1 + 停点裁定后复核 r2）· ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 必派（初始 + fix1–fix5；**未触发** ② 升级条款）· ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 1 次（G7-g）· ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1（r1 + r2）· ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` 2 次（额度 ≤3）· 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1 次（必抽 1）· ⑦ 主读 `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 4 读（1 终审 + 3 复审；复审少于 1+4 字面 1 次，低于字面、系用户 2027-01-02 ⑩ 授权裁定确认，按 OB-37 元规则登记、不得作先例）· ⑦ 交叉 `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 次 · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · 批量辅助 `deep-reasoner` + `GLM-5.3-Flash (glm)`（batch1 / batch2 / batch3 三批实派；结论见 §6）· 探针 0
- 边界：零生产代码（仅新增 native 测试与 `tools/p149-rig/` 四脚本）/ 零解析器接线 / 零门表改动 / 零准则正文改动（v1.100）/ 零 CONTRACTS 改动 / 零 schemas（38）/ 零 fixtures（17）/ 零 `tools/gates/**` 判据本体改动；identity/closure 恒 `unproven`；不宣称 S-G1 / S-G8 解锁、不宣称平台等级升级；未执行 commit / push（停于 ⑩ 报授权，仅 origin SSH、绝不 gitee）

> 全文口径总注：本报告全部结论为事实记录或用户裁定转录；行号锚仅作定位提示，以磁盘原文为准；本片按停点 1 裁定 K-1-A 只取证、不接线——证据在前提 P 下满足 (a)(b)(c)，但生产解析器 / 判定面未接线，identity/closure 保持 `unproven`，不宣称任何等级升级或门解锁。

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 切片性质 | 实现/验证类（`[SLICE]`）；M-L；高风险；解锁链第二环；两类槽（`launch-identity` / `terminal-closure`）五切点 × N=5 真实子进程 kill 矩阵证据生产 + 独立复算 + 证据归档；只取证不接线 |
| 停点 1 | 用户 2027-01-02 真实裁定：a = 采纳 `01-proposal-r1.md`（含 ① r1 整改 M-1 / L-1…L-6）；确认 K-1-A（rig 侧六槽预建边界、只取证不接线，P150 承接端点接线与六槽预建集合持久化）；⑦ 锁定 = Sol Max 1+4 字面满额 + Neon Extra High 交叉 1（同环不重开、不低配）；盲审必抽 1；b 采纳；c 采纳；d 确认；e 锁定；ADR-075 于裁定后登记 |
| 证据结果 | 证据满足 (a)(b)(c)（前提 P 下，每类独立复算）：两类各 25/25；每类 15 `absent` + 10 `dispatched-unknown`；每类 neg 10/10、pos 5/5、mech 5/5；corruption=0、orphans=0、journalBindings=50、discriminationGate=true、premiseSatisfied=true、`VERDICT proven`（证据级，非生产判定） |
| 接线状态 | **未接线**：生产解析器 / 判定面零改动；c6slot 生产证据仍 3 条（R-C / launch-intent / terminal-intent；identity/closure 0 条）；默认构建证据集空；identity/closure 恒 `unproven`；拒绝串逐字不变；不宣称任何门解锁或等级升级 |
| 审查链 | ① 1+1（r1 `DESIGN: NEEDS_FIXES` 1 Medium + 6 Low → r2 `DESIGN: OK`）· ③ 1 次 `TEST: DONE`（`CONTRACT VERIFY: PASS`，0 Critical / High / Medium，1 Low + 5 Info）· ⑤ 1+1（r1 `PRE-REVIEW: PASS WITH FIXES` → r2 `PRE-REVIEW: PASS`）· ⑥ 2 次（r1 `INDEPENDENT SCAN: FINDINGS` 1 Medium + 1 Low → r2 `INDEPENDENT SCAN: PASS`）· 盲审 1 次 `BLIND REVIEW: PASS WITH FIXES`（1 Medium，按盲审方案二反向修订方案书 §C.2 闭合）· ⑦ Sol 4 读（r1 `FINAL REVIEW: FINDINGS` 1 High + 5 Medium + 2 Low → r2 `RE-REVIEW: FINDINGS` 1 Medium + 1 Low → r3 `RE-REVIEW: FINDINGS` 1 Medium → r4 `RE-REVIEW: PASS`；复审 3 次少于 1+4 字面 1 次，用户 ⑩ 授权裁定确认，OB-37 登记、不得作先例）· Neon `CROSS-REVIEW: PASS` · GLM batch1 `GLM-BATCH1: PASS` · batch2 `GLM-BATCH2: FINDINGS`（1 Low，⑧b 已修 EN:97）· batch3 `GLM-BATCH3: PASS` |
| 门禁 | ⑨ 终验 PASS：三作用域 `TOTAL_FAIL=0`（tree / index / ci changed=294 / 294 / 2）；SELFTEST 849/849；`go test ./...` exit 0；contracts 4/4；冻结件 2,890（mismatch=0 / missingWorktree=0 / indexMismatch=0）；G1-a / G2 / G3(a) / G4b / G6-4 / G7 / G8 / G9 PASS；详见 §9.2 |
| 计量 | 探针 0；R = 0、D = 1（② fix1 于 `$env:TEMP` 遗留 3 件，已逐件清除并复验；低于 D=3、不得作先例）；② 升级条款未触发（② 全程 Flash）；ADR max 74→75（ADR-075） |
| 证据包 | 最终 payload 278 件 + 元数据两件 = 280 件；`MANIFEST ≡ SHA256SUMS ≡ payload = 278` 条目（`05-evidence/` 159 件不变）；回执 01–23 齐备；详见 §5 |
| 收口 | 停于 ⑩ 报授权（主提交 + §11.2 回填（如发生），仅 origin SSH、绝不 gitee）；§12 为回填槽 |

**必须登记的结论口径**：

- 结论句式：仅在前提 P（Windows 本机 + 本地固定 NTFS 卷 + `windows && c6slot` 构建 + 生产四槽激活 + rig 以生产 `createReplaySlotWindows` 在合同路径预建两新槽合成六槽前提 + 真实子进程 kill（`TerminateProcess`，页缓存保留，**非断电**）+ 每格 N=5）与该装置 / 统计分辨率（单格 0/5 丢失的 95% 单侧上界约 **45.1%**，不跨格 / 跨类外推）内，证据满足 (a)(b)(c)；生产解析器 / 判定面未接线，identity/closure 恒 `unproven`；不宣称门解锁 / 等级升级。
- 前提 P = Windows 本机 + 本地固定 NTFS 卷（`driveType=fixed`、`filesystem=NTFS`、`local=true`）+ `windows && c6slot` 构建 + 生产四槽激活 + rig 侧两新槽预建（合成六槽前提）+ 单主机 + 探针 0 + 无 VM / 无网络代理 + 注入 = 真实子进程 kill（`TerminateProcess`，页缓存保留，**非断电**）+ 每格 N=5；`powerLossCovered=false`。
- 载荷冻结（本片实测）：`launch-identity` 390 B（SHA-256 `80e573c7ebc3ec1dceea9c624289481ee8bd83401b39c69d04203a44cc272a10`）、`terminal-closure` 519 B（SHA-256 `a2a83c10e9d63dc69a4ed84faf3b6d2b372bbc60051e908dc686da17d49501ca`）；不沿用 P139 L/T 的 632 / 2312 B 口径。
- 记录 hash（premise 固定值）：`sha256:94675461166389a7e32fe9da1e642c1e123e107f2ea941cbda416ab8dd51b53e`（launch-intent）、`sha256:f3f736a38e833b80b59d5b53e90dc4f16cf24607e05fffec10159445464be824`（terminal-intent）、`sha256:f3e0ab26f8750ba637c6b03bb954babc37d53715538838b5d88c2e60b736b33c`（completion）。
- 术语：`dispatched-unknown`（单槽头已提交、payloadLen>0）≠ replay-store 级 `unknown-block`；`absent` = 未提交 / 空槽（未提交尾冻结为 absent，不判 corruption）；corruption 一律 fail-closed，且不作为 disproven 反例。
- 机制证据：首令牌 `slot-create-executed`；五切点令牌序列 = `[slot-create-executed]` / `[slot-create-executed]` / `[slot-create-executed, flush-1-executed]` / `[slot-create-executed, flush-1-executed, header-write-executed]` / `[slot-create-executed, flush-1-executed, header-write-executed, flush-2-executed]`；令牌仅在真实系统操作成功后追加。
- 三要件（每类）：(a) 25/25 轮全落允许集、corruption=0、orphans=0、六槽预建完成且预建集合一致、journal 25/25 绑定、载荷精确匹配；(b) 区分力门负 10/10 absent ∧ 正 5/5 dispatched-unknown；(c) `mechanismHeaderWritten=5` ∧ `mechanismHeaderSynced=5`。
- 反外推：两类各自独立矩阵、互不外推；R/C 与 L/T 既有证据、P136 plain-link 五十轮证据均**不折抵**本片两类证据；单格 N=5 的 45.1% 上界不得跨格 / 跨类合并外推。
- 禁止句式：断电安全、永久耐久、长期保证、跨前提普遍耐久、生产 identity/closure `proven`、S-G1 / S-G8 解锁、平台等级升级。

## 2 停点 1 裁定与 K-1-A

- 性质：用户真实裁定；转录 `docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-stop1/02-stop1-ruling.md`（候选 `02-stop1-candidates.md`；方案书 `01-plan/01-proposal-r1.md`）。
- a 证据方案书 = 采纳 `01-proposal-r1.md`（含 ① r1 整改 M-1 / L-1…L-6）；**确认 K-1-A**（rig 侧六槽预建边界、只取证不接线；P150 承接端点接线与六槽预建集合持久化）；⑦ 锁定 = `GPT-6.2 Sol (copilot)` Max 1 终审 + 4 复审（1+4 字面满额，不低配）+ `Gemini 4 Neon (copilot)` Extra High 交叉 1（同环不重开）；盲审 = 必抽 1（停机 + 身份触发词；`GPT-5.3-Codex (copilot)` 常规档、⑦ 前、不附清单、另计 +1）；① r2 于 ② 前确认闭合（已达成：`DESIGN: OK`）。
- b 双语等价与守恒计划 = 采纳；c 波及面与文档同步清单 = 采纳（含 ADR-075 预登记位）；d 环境确认 = 确认（Windows 本机、不开 VM / 代理、探针 0）；e 轮次确认 = 锁定（与起跑消息一致）。
- K-1-A 边界口径：本片证据覆盖 = **槽机制 + 合同路径 + 记录级载荷**；不覆盖端点接线、六槽 `prebuild-set` 持久化记录扩展与 resolver 放行（P150 承接）；`prebuildShape=six-slot-contract-prebuild-rig`、`productionWiring=not-wired-evidence-only` 如实入 premise。
- 执行指示与代裁禁令：裁定后按无人值守链推进至 ⑩ 停；⑩ 停于报授权不提交；commit / push 仅在 ⑩ 报授权后由用户同轮授权（N commit + N push、仅 origin SSH、回填含台账完成记录注记）；任何自动回复不构成裁定（P131 D-1 教训）。

## 3 变更概要

### 3.1 五个实现文件（fix5 后）

| 文件 | 行计数 | 字节 | 编码 | 职责 |
|---|---:|---:|---|---|
| `internal/adapters/agent_runner_native_p149_windows_test.go` | 5324 | 236260 | 无 BOM + LF；`//go:build p149native && windows && c6slot` | helper（真实 store + 四槽 `PrebuildReplaySlots` + 两合同槽预建 + 既有测试接缝 + marker 阻塞待 kill）+ 50 轮矩阵父测试 + 独立复算与三态判定 + 状态规则 / 降级臂 / 重开预检 / 直接入口安全 |
| `tools/p149-rig/Invoke-P149Matrix.ps1` | 269 | 11295 | BOM + LF | 矩阵驱动（`go test -tags "p149native c6slot"`；`try/finally` 环境恢复；输出目录与产物核验；`matrix/run.log` 独占创建） |
| `tools/p149-rig/Get-P149Verdict.ps1` | 2447 | 133257 | BOM + LF | 独立复算器（不读 verdict 自证；根形状 / 键集 / 前提 / 计划 / 逐轮分类 / 门 / 机制令牌 / 三态；`corruption` fail-closed；双 shell 同判） |
| `tools/p149-rig/New-P149Evidence.ps1` | 351 | 16480 | BOM + LF | 证据归档（固定 159 件 allow-list、staging + 双向 SHA-256 校验、非覆盖发布、路径安全；非覆盖发布 10 次 × 150ms 有界重试） |
| `tools/p149-rig/Test-P149Rig.ps1` | 1946 | 121458 | BOM + LF | 装置自测（正例 + 负例 + 变异 + 静态编码 / 解析检查 + 归档与驱动参数检查；双 shell 均 `CHECKS: 121/121`） |

- 构建标签与默认构建：`//go:build p149native && windows && c6slot`；`go test -list 'TestP149'` 默认构建无测试列出（`go test -tags "p149native c6slot" -list 'TestP149'` 列出 5 个）。
- 五个实现文件均属新增；编码 / 行计数 / 字节经 ③ 与主控磁盘实测一致（`02-implement/fix4-encoding-parse.txt`、`fix5-encoding-parse.txt`；Go 文件的 fix4 后读数（行计数 / 字节）= 5324 / 236260，fix5 未变）。
- 其余生产代码零改动：`internal/**` 仅新增该 `*_p149_windows_test.go`；`publicationDurabilityProductionEvidence` 仍 3 条（R-C / launch-intent / terminal-intent；identity/closure 0 条）；默认构建证据集恒空；identity/closure 恒 `unproven`；拒绝串逐字不变。

### 3.2 文档、证据包与固定路径件

- 报告对：`docs/validation/p149-s2-identity-closure-evidence{,_EN}.md`（本文件与其镜像）。
- 证据包：`docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/`（最终包：根目录 3 件 + `00-step0/` 4 + `01-plan/` 1 + `02-stop1/` 2 + `02-implement/` 30 + `03-verify/` 10 + `04-integration/` 8 + `04-reviews/` 18 + `05-evidence/` 159 + `05-gates/` 14 + `06-dispatch-receipts/` 23 + `06-glm/` 6 + `MANIFEST.md` / `SHA256SUMS.txt` 2 元数据 = 280 件 / payload 278 件；`MANIFEST` / `SHA256SUMS` 由 ⑧b 重建、终版 278 条目）。
- 固定路径件：`docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE-freedom-list.md`（§1.7.3；与包内 `freedom-list.md` 同字节）。
- 登记：`docs/ADR_REGISTER{,_EN}.md` ADR-075（本片立项 + 停点 1 裁定 K-1-A + ② 升级条款未触发 + fix2–fix5 / r2–r4 审查链与 Neon / GLM + D=1 偏离登记 + 只取证不接线边界；ADR max 74→75）；`docs/t027/REMAINING_SLICES{,_EN}.md` P149 完成态 + 完成记录 + 解锁链段「第二环已完成（P149）」注记；`docs/DEV_PLAN{,_EN}.md` P1.9 P149 条目翻 `[x]`。
- 未改：`tools/gates/cjk-newwords.txt`（G4b 改写规避、不扩白名单）；`docs/CONTRACTS{,_EN}.md`；`docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.100）；门表 `docs/validation/s1-exit{,_EN}.md`。

### 3.3 显式零改动清单

- 生产：`internal/**` 生产代码（除新增 native 测试）、解析器 / 判定面 / 默认构建 / `PrebuildReplaySlots` 四槽语义 / `prebuild-set.jsonl` 格式 / 拒绝串零改动。
- 契约与判据：`docs/CONTRACTS{,_EN}.md`、准则 v1.100、门表 `docs/validation/s1-exit{,_EN}.md`、`schemas/`（38）、fixtures（17）、`tools/gates/**` 判据本体。
- 冻结件：P36、v127 及更早快照、P125–P148 报告对与证据包、P134/P136/P139 rig 与冻结证据、README、DOCUMENTATION_PLAN{,_EN}、S1_SUPPORT_MATRIX / RELEASE_NOTES、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT/` 与 `tmp/P133-S2-BYOK-ACL-ADMISSION/`（只读复用）、`.github`。

## 4 执行流水线

- 步骤链：0 → ① 证据方案书（① r1 独立评审 + 整改 → ① r2 `DESIGN: OK`）→ 停点 1（用户 2027-01-02 裁定）→ ② 证据装置与实现（必派；初始 + fix1–fix5）→ ③ 契约事实核对（必派 1 次）→ ④ 主控集成 → ⑤ 预审 1+1 → ⑥ 独立扫描 2 次 → 盲审 1 次 → ⑦ Sol 1 终审 + 3 复审 + Neon 交叉 1 → GLM batch1 → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ 报授权。
- ② 轮次：初始 + fix1（⑥ r1）→ fix2（⑦ Sol r1）→ fix3（主控复核期 PS 5.1 归档瞬态加固）→ fix4（⑦ Sol r2）→ fix5（⑦ Sol r3）；② 全程 `DeepSeek V4.1 Flash (deepseek)`，② 整改角色临时升级条款**未触发**。
- ⑥ 额度：2/3（r1 FINDINGS → fix1 → r2 PASS）。
- ⑦ 额度：Sol 4 读（1 终审 + 3 复审；复审少于 1+4 字面 1 次，低于字面、系用户 2027-01-02 ⑩ 授权裁定确认，按 OB-37 元规则登记、不得作先例；以 r4 `RE-REVIEW: PASS` 收口）+ Neon 交叉 1（同环）。
- 环境：Windows 本机；不开 Ubuntu VM、不开网络代理；探针 0；`GOOS=linux go vet` 对向覆盖编译面。
- 临时件纪律：基线 R = 0、D = 0；累计 **D = 1**（D-1，见 §7 / §8）；临时件闭集 = `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/`（含 `.gotmp/` 进程内 TEMP 重定向）；⑧c 统一清理并二次回读。
- D-1 摘要：② fix1 在系统 `$env:TEMP` 遗留 3 件（`p149-fix1-impl-matrix-baseline-agg.txt` 64 B、`p149-fix1-impl-matrix-baseline.txt` 19185 B、`p149-fix1-selftest-pwsh.txt` 4694 B）；主控发现并逐件清除（`TEMP_HITS_BEFORE=3` → `TEMP_HITS_AFTER=0`；`TMP_FILES_BEFORE=1657` → `TMP_FILES_AFTER=1657`，只减不增）；D = 1，低于 D=3 停片线、**不得作先例**（登记 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-integration/04-deviation-log.md` 与 `d1-temp-cleanup.txt`，⑧c 清理）。

## 5 证据包与校验

- 证据根 `docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/`；最终包归档：根目录 3 件（`00-briefing.md` / `freedom-list.md` / `input-list.md`）+ `00-step0/`（4）+ `01-plan/`（1）+ `02-stop1/`（2）+ `02-implement/`（30）+ `03-verify/`（10）+ `04-integration/`（8）+ `04-reviews/`（18）+ `05-evidence/`（159，不变）+ `05-gates/`（14，含 ⑧c 收尾记录 `05-gates/tmp-cleanup-final.txt`）+ `06-dispatch-receipts/`（23，01–23）+ `06-glm/`（6）+ 元数据两件 = 280 件（payload 278 件）。
- `05-evidence/`：源自最终规范矩阵 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/fix2-matrix`，由 `tools/p149-rig/New-P149Evidence.ps1 -Root tmp\P149-S2-IDENTITY-CLOSURE-EVIDENCE\fix2-matrix -Out docs\validation\evidence\P149-S2-IDENTITY-CLOSURE-EVIDENCE\05-evidence` 归档；实测输出 `NEW-P149-EVIDENCE OK files=159 bytes=133944`（159 件、0 store）；结构 = 50 轮 × {`round.json`, `marker.json`, `slot.bin`}（150）+ `premise.json` + `journal.jsonl` + `payload/{launch-identity,terminal-closure}.bin`（2）+ `matrix/{plan,cut,reconcile,verdict}.json` + `matrix/run.log`（5）= 159 件；`store/` 不入归档。
- 矩阵规模与分布：50 轮 = 2 类 × 5 切点 × N=5；每类 25/25；两类各 15 `absent` + 10 `dispatched-unknown`、corruption=0；每类 neg 10/10、pos 5/5、mech 5/5；`journal.jsonl` 50 条、`seq` 1..50 连续、`prev` 链 50/50 成立；50 个互异 PID；`killed=true`、`exitCode=1`、错误字段空（`omitempty` 口径见 §8 L-1）；`discriminationGate=true`、`totalRounds=50`、`corruption=0`、`orphans=0`、`journalBindings=50`、`premiseSatisfied=true`；`VERDICT proven` 为**证据级**判定，非生产判定。
- `premise.json`：19 个顶层字段；`platform=windows`、卷 `fixed` / `NTFS` / `local=true`、`injection=process-kill`、`powerLossCovered=false`、`roundsPerCell=5`、`classes=["launch-identity","terminal-closure"]`、`stages` 五切点闭集、`prebuildShape=six-slot-contract-prebuild-rig`、`productionWiring=not-wired-evidence-only`；两类 `payloadBytes` / `payloadSha256` 与三条固定记录 hash 入 premise 并由复算器基线锚定。
- 载荷（本片实测冻结）：`launch-identity` 390 B（SHA-256 `80e573c7…2a10`）、`terminal-closure` 519 B（SHA-256 `a2a83c10…1ca`）；两类互异、均大于 16 B、≠ P139 632 / 2312；记录 hash `94675461…b53e`（launch-intent）、`f3f736a3…e824`（terminal-intent）、`f3e0ab26…b33c`（completion）。
- 机制令牌（50 份 `marker.json` 全量核对）：首令牌 `slot-create-executed`；五切点序列与方案 §F 表逐格一致（见 §1 机制口径）；`trace` 为五切点前缀且止于本轮 `cut`；降级臂（flush #2 失败）C 不成立（`TestP149MechanismDegradeFlushNotExecuted`）。
- 双 shell 复算：`Get-P149Verdict.ps1 -Root` 在 PS 5.1 与 pwsh 7.7.1 输出逐字节一致（四行、归档归一 LF 后各 374 B）；`VERDICT proven`、exit 0/0；对 `05-evidence/` 最终归档的 ⑧a 复跑同样 exit 0/0、输出一致（`P149 VERDICT OK` + 两类 `CLASS …` + `GATE …` + `VERDICT proven`）。
- 双 shell 自测：`Test-P149Rig.ps1` 在 PS 5.1 与 pwsh 7.7.1 均 `CHECKS: 121/121`、exit 0；两日志逐字节一致（各 5236 B、SHA-256 `79979b37…d285`）；动态文件 symlink 用例两端 `SKIP`（主机无 `SeCreateSymbolicLinkPrivilege`），静态守卫 `static-new-evidence-round-leaf-reparse-guard` PASS。
- fix3 压力：修正后归档后即删压力循环双 shell 各 10/10 PASS、staging 残留 0（`02-implement/fix3-stress-loop-ps51.txt` / `-pwsh.txt`）；fix2 期即删压力 6/10 失败、不删目标 10/10 通过为瞬态归因依据（`04-integration/` 原始读数）。
- 归档元数据（终版）：`MANIFEST.md` ≡ `SHA256SUMS.txt` ≡ 包内 payload = 278 条目（含 `06-dispatch-receipts/23-docs-b.md` 与 `05-gates/tmp-cleanup-final.txt`）；payload 278 + 两元数据 = 280 件。
- 45.1% 边界：独立同分布假设下单格 0/5 丢失的 95% 单侧上界约 45.1%（`1−0.05^(1/5)=0.4507`）；不跨格 / 跨类合并外推。
- store 排除口径：`New-P149Evidence.ps1` 固定 allow-list 159 件且 staging 出现 `store` 目录即抛错；前置 L/T 槽原始字节仅在现场由 Go rig 回读；③ 已对 `impl-matrix` 全部 50 个 store 逐轮核对前置记录 hash 与 premise 一致（`bad=0`）。
- 历史中间矩阵：`impl-matrix` 为 r1 前中间矩阵（旧 marker 无 `slot-create-executed`），非最终规范证据（最终以 `fix2-matrix` 与包内 `05-evidence/` 为准；⑧c 清理确认）。
- 原始日志：`02-implement/fix3-*`、`fix4-*`、`fix5-*`；`03-verify/{verdict-*,verdict-recheck-*,rig-selftest-*,invoke-matrix-recheck.log}`；`03-verify/03-contract-verify-report.md`。

## 6 审查链

| 环节 | 载体 / 模型 | 轮次 | 结论 |
|---|---|---|---|
| ① 证据方案书 | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1+1 | r1 `DESIGN: NEEDS_FIXES`（1 Medium + 6 Low）→ 整改 → r2 `DESIGN: OK`（0 Medium+，4 Info） |
| ② 证据装置与实现 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 6（初始 + fix1–fix5） | 5 个实现文件 + 逐轮整改（fix1 ⑥ r1；fix2 ⑦ r1；fix3 瞬态加固；fix4 ⑦ r2；fix5 ⑦ r3）；未升档 |
| ③ 契约事实核对 | `prfrail-tester` · `DeepSeek V4.1 Flash (deepseek)` | 1 | `CONTRACT VERIFY: PASS`；末行 `TEST: DONE`（0 Critical / High / Medium；1 Low + 5 Info） |
| ⑤ 预审 | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1+1 | r1 `PRE-REVIEW: PASS WITH FIXES`（3 Low + 5 Info）→ 登记落位 → r2 `PRE-REVIEW: PASS`（0 新增） |
| ⑥ 独立扫描 | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 2（额度 ≤3） | r1 `INDEPENDENT SCAN: FINDINGS`（1 Medium + 1 Low）→ fix1 → r2 `INDEPENDENT SCAN: PASS` |
| 盲审 | `independent-reviewer` · `GPT-5.3-Codex (copilot)` 常规档 | 1 | `BLIND REVIEW: PASS WITH FIXES`（1 Medium：退出码措辞 vs 方案 §C.2；按盲审方案二反向修订方案书，不改代码） |
| ⑦ 主读 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max | 4（1 终审 + 3 复审；少于 1+4 字面 1 次，OB-37 登记） | r1 `FINAL REVIEW: FINDINGS`（1 High + 5 Medium + 2 Low）→ r2 `RE-REVIEW: FINDINGS`（1 Medium + 1 Low）→ r3 `RE-REVIEW: FINDINGS`（1 Medium）→ r4 `RE-REVIEW: PASS` |
| ⑦ 交叉 | `independent-reviewer` · `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: PASS`（0 新增 Critical / High / Medium / 未闭合 Low；列出 ⑧ / ⑨ / ⑩ 前向义务） |
| GLM 批量辅助 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 3（batch1–batch3 实派） | batch1 `GLM-BATCH1: PASS`（0 发现；观察项 `impl-matrix` 为旧中间矩阵）；batch2 `GLM-BATCH2: FINDINGS`（1 Low：EN:97 漏译 `impl-matrix` 限定语，⑧b 已修）；batch3 `GLM-BATCH3: PASS`（0 发现）；三批均落盘 `06-glm/` |
| ⑧ 文档 | `prfrail-documenter` · `DeepSeek V4.1 Flash (deepseek)` | 2（⑧a 初稿 + ⑧b 定稿） | ⑧a 报告对起草、证据包组装、台账 / DEV_PLAN / ADR-075 与 ⑧a 时点门禁自查；⑧b 定稿：⑨ 终验读数回填、GLM batch2 Low 修复（EN:97）、最终 `MANIFEST` / `SHA256SUMS` 重建与围栏更新（回执 20 / 23） |

### 6.1 ⑥ r2 sixstage 围栏（原文转录）

- 口径注记：`04-reviews/06-independent-scan-r2.md` 原文分节标题为粗体（`**Section A**` … `**Section E**`），按 G7-f 六阶段围栏契约归一为 `## Section A` … `## Section E`；其余正文与结论行 `INDEPENDENT SCAN: PASS` 逐字未改（Section A 内与围栏末行各保留原结论行）；原文全文见 `04-reviews/06-independent-scan-r2.md`。

```sixstage
## Section A

INDEPENDENT SCAN: PASS

## Section B

无

## Section C

- Medium 已闭合：`run.log` 已列为必需叶子并无条件加入固定 159 allow-list；staging 前断言为 159；缺失负例在双 shell 均返回 exit 1、无目标/残留并恢复源文件。[New-P149Evidence.ps1:200](tools/p149-rig/New-P149Evidence.ps1#L200) [New-P149Evidence.ps1:238](tools/p149-rig/New-P149Evidence.ps1#L238) [Test-P149Rig.ps1:1476](tools/p149-rig/Test-P149Rig.ps1#L1476)
- Low 已闭合：三个 round 叶子均改用 regular-leaf + ReparsePoint 双检；动态 symlink 因权限确实仍为 SKIP，但静态守卫和实际 helper 实现均已闭合。[New-P149Evidence.ps1:125](tools/p149-rig/New-P149Evidence.ps1#L125) [New-P149Evidence.ps1:219](tools/p149-rig/New-P149Evidence.ps1#L219) [Test-P149Rig.ps1:1565](tools/p149-rig/Test-P149Rig.ps1#L1565)
- 未发现回归：fixed 159 计数、无 store、双向 SHA-256、staging 清理和非覆盖发布均可验证；只读现场归档具有 50 round ×3 = 150 项加 9 顶层项 = 159 项、无 store。[New-P149Evidence.ps1:262](tools/p149-rig/New-P149Evidence.ps1#L262) [New-P149Evidence.ps1:296](tools/p149-rig/New-P149Evidence.ps1#L296)
- 双 shell 均为 `109/109`、`VERDICT proven`，BOM/LF、解析、无内联 `$(if ...)` 和非覆盖归档守卫全通过。[Test-P149Rig.ps1:1410](tools/p149-rig/Test-P149Rig.ps1#L1410)
- 变更范围和文档面无新越界：修复落点登记仅为 `New-P149Evidence.ps1` 与 `Test-P149Rig.ps1`；文档差异限 DEV_PLAN、台账与 P149 证据工件，未触 CONTRACTS、准则、门表、schema、fixture 或判据本体。

## Section D

- 可证伪条件：缺失 `run.log` 仍被归档成功、缺失后留目标或 staging、round leaf symlink 被接受、归档出现 store 或非 159 件、任一 shell 输出不一致或编码/解析失败，即推翻 PASS。
- 未覆盖不变量：动态 symlink 因主机权限而未运行；未覆盖物理断电、长期保证、VM/代理/SMB 边界及 P150 生产接线、resolver 放行。
- 本轮结论只覆盖 fix1、归档脚本、双 shell 自测、原始门禁读数与只读现场载荷，不把证据级结果升格为生产或平台级 `proven`。

## Section E

无法验证真实符号链接动态负例、物理断电恢复及生产端接线；本轮未执行修改、未执行验证命令或 claim 命令执行，所有结论均来自只读材料与磁盘现场。

若修复后的脚本在有权限主机接受 round leaf reparse、缺失 `run.log` 仍归档成功、或场景复算出现 corruption/store/159 计数漂移或双 shell 分歧，则应撤回 PASS。

INDEPENDENT SCAN: PASS
```

## 7 发现与处置

### 7.1 发现与处置表

| 来源 | 编号 | 级别 | 摘要 | 处置 |
|---|---|---|---|---|
| ① r1 | M-1 | Medium | orphan 分类口径与生产实现及 P139 先例冲突、条文自相矛盾 | 已整改（方案书 §D.4 改生产同构口径：坏 magic / 长度 / JSON / 绑定 ⇒ corruption；orphan 仅前置绑定缺口；G(a) / A-3 同步）；① r2 确认闭合 |
| ① r1 | L-1…L-6 | Low | 跨记录绑定缺口 / matrix 第 5 件未枚举 / 六槽激活措辞 / 降级臂语义 / P150 漏项 / 载荷 wire 同一性 | 全部整改入 `01-proposal-r1.md`；① r2 确认闭合 |
| ① r1 | Info ×3 | Info | 证据集 3 条澄清 / rig 禁 plain 读 / §K Medium 处置合规 | 记录在案 |
| ① r2 | Info ×4 | Info | orphan / corruption 分类次序实现约束 / ⑦ 全名 / 证据集口径 / r2 条件载体 | 记录在案（分类次序由 ② 负例钉住） |
| ③ | L-1 | Low | `round.json` 空错误字段以 `omitempty` 省略 | 记录在案（缺省 ≡ 空，双复算器一致；本报告 §8 登记） |
| ③ | I-1…I-5 | Info | `-Root` 参数写法 / PS 重复键限制 / store 不入包 / 摘要行形式 / 45.1% 需入报告 | 记录在案（报告 §8 / §1 落位） |
| ⑤ r1 | L-1…L-3 | Low | omitempty / 双 shell 多行摘要与方案 §D.7 示例差异 / plan 与 cut 数组根 | 以最终报告口径登记闭合（`05-pre-review-r1-low-closure.md`）；⑤ r2 确认 |
| ⑤ r1 | I-1…I-5 | Info | `-Root` / 重复键 / store / 45.1% / gofmt 命中 P135 tmp | 落位成立（⑤ r2 核）；gofmt 命中非本片引入 |
| ⑥ r1 | Medium | Medium | `New-P149Evidence.ps1` 将 `matrix/run.log` 视为可选且未断言 159 件 | 已整改（fix1：run.log 必需 + 固定 159 断言 + 负例）；⑥ r2 核闭合 |
| ⑥ r1 | Low | Low | round 叶子未拒绝 reparse point | 已整改（fix1：`Assert-P149SourceRegularLeaf` 双检；动态 symlink 用例 SKIP、静态守卫 PASS）；⑥ r2 核闭合 |
| 盲审 | Medium-1 | Medium | `Get-P149Verdict.ps1` 退出码与方案书 §C.2 原句不一致 | 已整改（按盲审方案二反向修订方案书 §C.2，保留原句留档，不改代码；P139 先例 + fail-closed；`07-blind-review-closure.md`）；已闭合 |
| ⑦ r1 | H-1 | High | 50 marker 缺槽创建原语令牌 | 已整改（fix2：`slot-create-executed` 仅在目标槽创建成功后追加 + 双端期望表同步 + 新目录重新取证）；r2 核闭合 |
| ⑦ r1 | M-1 | Medium | PS 基线未锚定固定载荷 / 记录 hash | 已整改（fix2：包外基线 390 / 519 B + 三条记录 hash + 负例）；r2 核闭合 |
| ⑦ r1 | M-2 | Medium | 直接入口路径 / 非覆盖 / 截断缺口 | 已整改（fix2：组件级 reparse 拒绝、输出目录新建或空、`O_EXCL` 独占写 + 4 子测）；r2 核闭合 |
| ⑦ r1 | M-3 | Medium | 已提交轮前置字段 null 用零值计 orphan；一类 orphan 压掉另一类有效反例 | 已整改（fix2：保留字段有效性；orphan 仅本类失效 + 全局 proven 阻断；corruption 全局优先；混合负例）；r2 核闭合 |
| ⑦ r1 | M-4 | Medium | Go 元数据先解 map，重复键可被末值覆盖 | 已整改（fix2：`evidence.Canonicalize` 严格前置 + 重复键 / UTF-8 / 尾随数据负例）；r2 核闭合（残余非 JSON 空白由 r2 Medium 接续） |
| ⑦ r1 | M-5 | Medium | 合法但不匹配 `-TestName` 可让驱动返回 0 | 已整改（fix2：go test 后核验矩阵产物与 50 轮三件套 + 零匹配负例）；r2 核闭合 |
| ⑦ r1 | L-1 / L-2 | Low | 缺令牌 unresolved 仅打印通用 FAIL；降级臂未在独立 helper 进程内 | 已整改（fix2：区分输入不足与已复算 unresolved；独立 helper 降级臂）；r2 核闭合 |
| 主控复核期 | fix3 瞬态 | Info | PS 5.1 归档首跑 111/115（`Directory.Move` 瞬态「访问被拒绝」）；复跑 115/115；即删压力 6/10 失败 | 已整改（fix3：`New-P149Evidence.ps1` 非覆盖发布 10 次 × 150ms 有界重试；fix3 后即删压力双 shell 10/10；双 shell 自测 115/115） |
| ⑦ r2 | Medium | Medium | Go `p149RawJSONObject` 用 `bytes.TrimSpace` 吞掉 0x0B 等非 JSON 空白 | 已整改（fix4：仅剥 BOM；原始字节交 `Canonicalize`；`p149JSONSpaceCopy` 仅根形状；0x0B 负例）；r3 核闭合 |
| ⑦ r2 | Low | Low | PS 缺 / 坏载荷夹具未标记输入不足，已提交槽被误计 corruption | 已整改（fix4：`P149InputIncomplete` + `FixtureUnavailable` + 双 shell 断言）；r3 核原例闭合、组合判据转 r3 Medium |
| ⑦ r3 | Medium | Medium | 夹具不可用时早退跳过固定基线，`recordHash` 篡改漏报 corruption；组合断言缺失 | 已整改（fix5：早退分支仍校验 390 / 519 B 与 SHA-256 固定基线，不符判 corruption；新增双 shell 组合断言）；r4 核闭合 |
| ⑦ r4 | — | — | 新增 Medium+ 无；r3 Medium 已闭合；`fix2-matrix` 双 shell 复算仍 proven | `RE-REVIEW: PASS`；⑦ 主读收口 |
| Neon | — | — | 0 新增 Critical / High / Medium / 未闭合 Low；列出 ⑧ / ⑨ / ⑩ 前向义务 | `CROSS-REVIEW: PASS`；前向义务落位 ⑧a（归档后双 shell 复算 + 报告对 + 台账 / ADR）+ ⑨ / ⑧b |
| GLM batch1 | — | — | 无发现；50 轮 / 159 件 / 390·519 B / 三条 hash / 机制令牌 / 双 shell 121/121 / 45.1% 全吻合；观察项 `impl-matrix` 为旧中间矩阵 | `GLM-BATCH1: PASS`；`impl-matrix` 由 ⑧c 清理确认 |
| 主控 | D-1 | Info | ② fix1 于 `$env:TEMP` 遗留 3 件临时文件（违反临时件闭集） | D = 1 登记（`04-deviation-log.md` + `d1-temp-cleanup.txt`）；已逐件清除并复验（`TEMP_HITS_AFTER=0`）；低于 D=3、不得作先例 |
| ⑧a | ⑤ L-1…L-3 落位 | Low | ⑤ r1 三条 Low 的报告落位（omitempty / 多行输出 / 数组根） | 已落位本报告 §8 已知限制（⑧a 自查） |
| GLM batch2 | Low | Low | EN 报告 §5 `store` 排除条目漏译 CN 限定语「对 `impl-matrix`」（EN:97） | 已修（⑧b 定稿在 EN:97 补 `impl-matrix` 限定，不改数字与结论，CN 行未改）；双语回读一致 |
| GLM batch3 | — | — | 无发现；台账 / DEV_PLAN / ADR-075 一致性、报告对关键数字与措辞、`MANIFEST` / `SHA256SUMS`、G2 / G6-4 / G1-a、cjk-newwords 未扩白名单均核对通过 | `GLM-BATCH3: PASS`；进入 ⑨ |

### 7.2 残余与边界登记

- 接线边界（K-1-A）：本片证据覆盖槽机制、合同路径与记录级载荷；端点接线、六槽 `prebuild-set` 持久化与 resolver 放行移交 P150（登记不启动）。
- RA-2 与 `runtime_agent.go:148→:181` 陈旧引用移交 P150（本片只登记不执行）。
- `impl-matrix` 为历史中间矩阵，已由 ⑧c 随 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/` 清理并二次回读确认（`05-gates/tmp-cleanup-final.txt`）；最终规范证据以 `fix2-matrix` 与包内 `05-evidence/` 为准。
- 不改门表 `docs/validation/s1-exit{,_EN}.md`、不改准则 v1.100、不改 CONTRACTS、不改 P36、不改 schemas / fixtures、不改 `tools/gates/**` 判据本体；DR-24 观察中（本片无同断言串再现）。
- 产物：`docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/`（最终包 payload 278 件 + 元数据两件 = 280 件；`MANIFEST` / `SHA256SUMS` 由 ⑧b 重建、终版 278 条目；`05-gates/` 14 件、`04-integration/` 8 件、`06-glm/` 6 件、`06-dispatch-receipts/` 01–23）。

## 8 已知限制

1. L-1：`round.json` 的 `error` / `killError` / `reapError` 因 `omitempty` 省略；两套复算器按可选键处理（缺省 ≡ 空字符串，出现时须为空字符串），与方案书「错误字段空」语义等价。
2. L-2：双 shell 输出为 P139 风格多行（四行：`P149 VERDICT OK` + 两类 `CLASS …` + `GATE …` + `VERDICT proven`），与方案书 §D.7 的单行摘要示例不同但语义字段等价，且双 shell 逐字节一致；不改为单行以免破坏逐字节一致性验证。
3. L-3：`matrix/plan.json` 与 `matrix/cut.json` 的权威形状为 JSON 数组根（其余为对象根），与方案书 §D.1 的笼统措辞有差异；实现按每文件权威形状严格校验并有负例钉住。
4. PS `ConvertFrom-Json` 不拒绝重复对象键（Go `evidence.Canonicalize` 为严格权威；脚本头注已登记）。
5. PS `-DateKind String` 宿主支持矩阵 = PS 5.1 / pwsh ≥7.5；pwsh 7.0–7.4 fail-closed（脚本头注已登记）。
6. `store/` 不入归档：前置 L/T 槽原始字节仅在现场由 Go rig 经生产 `LaunchReceipt()` / `TerminalIntent()` 回读；③ 已逐轮核对 50 个 store 的前置记录 hash 与 premise 一致（`bad=0`）。
7. 动态文件 symlink 用例两端 `SKIP`（本机无 `SeCreateSymbolicLinkPrivilege`，不伪造 PASS）；静态守卫与同一 helper 复用为等价证据。
8. PS 5.1 归档首次瞬态 111/115 与 fix3 有界重试（`Directory.Move`「访问被拒绝」；即删压力 6/10 → fix3 后双 shell 10/10）；不证明重试耗尽时清理必成功。
9. `gofmt -l .` 仅命中 P135 既有 tmp 工作集两件（`tmp/P135-S2-REAL-DISPATCH-PILOT/{gen,probe}/main.go`，非本片变更；本片新增 Go 文件 `gofmt -l` 空）。
10. `impl-matrix` 为 r1 前历史中间矩阵（旧 marker 无 `slot-create-executed`）；最终规范证据以 `fix2-matrix` 与包内 `05-evidence/` 为准，⑧c 清理。
11. 非断电：注入 = `TerminateProcess`（页缓存保留），`powerLossCovered=false`；不覆盖物理断电、页缓存丢失、其它平台 / 文件系统、SMB / 共享卷、长期保证。
12. 统计分辨率：单格 N=5、0/5 丢失的 95% 单侧上界约 45.1%；不得跨格 / 跨类合并外推。
13. `p149native` 不入 CI（先例）；native 测试仅本机 Windows 执行，CI ubuntu 腿补真实测试 / Race 腿。
14. K-1-A 范围边界：不证明 P150 端点接线、六槽 prebuild-set 持久化或 resolver 放行。
15. 归档元数据（终版）：⑨ 终验日志已归档 `05-gates/`（14 件）；`MANIFEST.md` / `SHA256SUMS.txt` 已按最终字节重建为 278 条目（含 `05-gates/tmp-cleanup-final.txt`）。

## 9 验收断言映射与 ⑨ 终验门禁读数

### 9.1 验收断言 A-1…A-10 映射

| 断言 | 要求摘要 | 证据与读数 | 时点 |
|---|---|---|---|
| A-1 零越界 | 生产 / CONTRACTS / 准则 v1.100 / 门表 / schemas / fixtures / `tools/gates/**` / 冻结件零改动；c6slot 证据仍 3 条；默认构建空；identity/closure 恒 `unproven`；拒绝串逐字不变 | ③ 报告 §3 条目 1.1 / 2.1–2.4；`git diff HEAD` 禁改路径为空；`publicationDurabilityProductionEvidence` 3 条（R-C / launch-intent / terminal-intent）；`TestP141C6SlotIntentGatesProvenIdentityClosureRefuse` PASS（拒绝串逐字）；`git status` 见 §14 | ⑧a 时点 |
| A-2 矩阵 | 50 轮 = 2 类 × 5 切点 × N=5；`plan.json` 50 条；`journal.jsonl` 50 条且 `seq` 连续、`prev` 链 50/50；两类独立 | 双 shell 复算 `totalRounds=50`、`journalBindings=50`；③ 报告 §3 条目 4.2 / 4.3；GLM batch1 全部核对吻合 | ⑧a 时点（`05-evidence/` 归档） |
| A-3 允许集与结构 | 每轮落允许集；corruption=0、orphans=0；prebuildSetConsistent=true 且 sixSlotPrebuildComplete=true；prerequisiteIntentPresent=true 且交叉绑定一致；载荷精确匹配；killed=true、exitCode≠0、错误字段空、PID 绑定一致 | 每类 15 `absent` + 10 `dispatched-unknown`；GATE 行 `corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true`；③ 报告 50 轮 store 逐轮核对 `bad=0`；错误字段口径见 §8 L-1 | ⑧a 时点 |
| A-4 区分力门 | 每类 neg 10/10 absent、pos 5/5 dispatched-unknown；`discriminationGate=true` | `CLASS launch-identity … neg=10/10 pos=5/5` / `CLASS terminal-closure … neg=10/10 pos=5/5`；`GATE discriminationGate=true` | ⑧a 时点 |
| A-5 机制证据 | 每类 `mechanismHeaderWritten=5`、`mechanismHeaderSynced=5`；trace 精确前缀、令牌顺序精确；降级臂 C 不成立 | `CLASS … mech=5/5`；50 份 `marker.json` 首令牌 `slot-create-executed`；`TestP149MechanismDegradeFlushNotExecuted` PASS（fix4 聚焦测试） | ⑧a 时点 |
| A-6 载荷冻结 | premise 含两类实测 payloadBytes / SHA-256 与三条记录 hash；夹具与生产 wire 一致；每轮已提交槽载荷与夹具一致；两类互异且 >16 B；不沿用 632 / 2312 | 390 B / `80e573c7…2a10`；519 B / `a2a83c10…1ca`；三条记录 hash（§1）；`payload/*.bin` 与 premise 精确一致；③ 报告 §3 条目 3.3 / 3.4 | ⑧a 时点 |
| A-7 独立复算 | `Get-P149Verdict.ps1` 不读 verdict 自证；双 shell 输出一致（`VERDICT proven`）；`Test-P149Rig.ps1` 正例 + 负例全过；corruption fail-closed | 双 shell exit 0/0、输出逐字节一致（四行）；自测双 shell `CHECKS: 121/121`；`03-verify/verdict-*` 与 `fix5-rig-*` 日志 | ⑧a 时点（`05-evidence/` 复跑） |
| A-8 归档 | 159 件规范载荷；MANIFEST ≡ SHA256SUMS ≡ 包内载荷；逐件 SHA-256 一致；编码合规；CR=0 | `05-evidence/` 159 件 / 0 store（`NEW-P149-EVIDENCE OK files=159 bytes=133944`）；终版 278 条目（含 `05-gates/tmp-cleanup-final.txt`）；编码复扫 0 违规 | ⑨ 终验 / ⑧b 定稿 |
| A-9 门禁 | 三作用域 `TOTAL_FAIL=0`；SELFTEST 849/849；gofmt / build / vet / `GOOS=linux go vet` / `go test`；contracts 4/4；双语六形状 + numstat 对称；G4b、G6-4；冻结件 SHA-256 恒等 | ⑨ 终验读数见 §9.2（⑧b 已以 `05-gates/` 日志回填；三作用域 `TOTAL_FAIL=0`、SELFTEST 849/849、`go test ./...` exit 0、contracts 4/4、冻结件 2,890/0/0） | ⑨ / ⑧b |
| A-10 收口与登记 | 报告对、台账 / 解锁链注记 / DEV_PLAN / ADR-075 齐备；停于 ⑩ 报授权、未 commit / push；探针 0 | 本报告对；`docs/ADR_REGISTER{,_EN}.md` ADR-075；`docs/t027/REMAINING_SLICES{,_EN}.md` P149 完成记录 + 解锁链「第二环已完成（P149）」；`docs/DEV_PLAN{,_EN}.md` P1.9 `[x]`；§12 回填槽 | ⑧a 时点 |

### 9.2 ⑨ 终验门禁读数（⑧b 回填）

| 检查 | 读数（⑨ 终验） | 依据 |
|---|---|---|
| 三作用域门禁 | tree / index / ci 均 `TOTAL_FAIL=0`（changed=294 / 294 / 2） | `05-gates/gate-final-tree.txt` / `gate-final-index.txt` / `gate-final-ci.txt` |
| SELFTEST | `SELFTEST: PASS 849/849` | `05-gates/selftest-final.txt` |
| `go test ./...` | exit 0（`internal/adapters 443.001s` 等包级 ok；无 FAIL） | `05-gates/test-final.txt` |
| `gofmt` | `gofmt -l internal cmd` 空（exit 0）；`gofmt -l .` 仅命中 `tmp/P135-S2-REAL-DISPATCH-PILOT/{gen,probe}/main.go`（exit 0） | `05-gates/gofmt-final.txt` / `gofmt-dot-final.txt` |
| `go build` / `go vet` / `GOOS=linux go vet` | 均 exit 0 | `05-gates/build-final.txt` / `vet-final.txt` / `vet-linux-final.txt` |
| P149 聚焦测试 | exit 0（`ok github.com/larsonzh/prfrail/internal/adapters 22.949s`） | `05-gates/test-p149-focused-final.txt` |
| contracts | `node --test` pass 4 / fail 0 | `05-gates/contracts-final.txt` |
| 冻结件基线 | 2,890 件：`mismatch=0 missingWorktree=0 indexMismatch=0` | `05-gates/frozen-baseline-sha256.txt` |
| G4b | PASS：`newCjk=621 unknown=[]`（whitelist=65；fence-exempt 60） | `05-gates/gate-final-tree.txt`（`--check=G4b`） |
| G6-4 | PASS：零命中（scanned 1206，fence-exempt 60） | `05-gates/gate-final-tree.txt`（`--check=G6-4`） |
| G1-a / G2 | PASS：表结构无空单元格；G2 判据零命中（fence-exempt 60） | `05-gates/gate-final-tree.txt`（`--check=G1-a` / `--check=G2`） |
| G3(a) | PASS：numstat 对称（ADR / DEV_PLAN 各 +1/-0；台账 +29/-1；报告对 +602/-0） | `05-gates/gate-final-tree.txt` + ⑧b 自查 |
| G7-a…G7-g | G7-a…G7-g 全 PASS（G7-b 588 artifact row(s) OK；git ls-files + worktree）；全量 `--all --skip-base --scope=tree` 38 项 PASS | `05-gates/gate-final-tree.txt` |
| G8 / G9 | G8-a / b / c / d PASS（281 paths、1 pack self-consistent）；G9 PASS（294 path(s) OK） | `05-gates/gate-final-tree.txt`（`--check=G8` / `--check=G9`） |
| 证据包自洽（MANIFEST ≡ SHA256SUMS ≡ payload） | 终版 278 条目（含 `05-gates/tmp-cleanup-final.txt`；MANIFEST ≡ SHA256SUMS ≡ payload） | ⑨ 终验（G8-b PASS）+ `MANIFEST.md` / `SHA256SUMS.txt` |
| 证据包编码 / 行尾 | `.md` 全 BOM + LF；`.txt` / `.py` / `.log` / `.json` / `.jsonl` 全无 BOM + LF；`.bin` 原样；CR=0 | ⑨ 终验编码复扫（含全部新增件） |
| `05-evidence/` 双 shell 复算（⑧a 时点读数保留） | PS 5.1 与 pwsh 7.7.1 均 exit 0；输出逐字节一致；`VERDICT proven`；`corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true` | ⑧a 复跑（fix5 版 `Get-P149Verdict.ps1 -Root`） |

## 10 ⑧c 收尾

- ⑧c 收尾：清理 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/` 整目录并二次回读（`tmp/` 递归计数归零、顶层仅余四件：`.gitkeep`、`gates-cache`、`P135-S2-REAL-DISPATCH-PILOT`、`P133-S2-BYOK-ACL-ADMISSION`）；`impl-matrix` 随 tmp 一并清除；无编辑器缓冲二次落盘；执行记录 `05-gates/tmp-cleanup-final.txt`。
- `05-gates/tmp-cleanup-final.txt` 已由主控在 ⑧c 后生成并计入最终 `MANIFEST` / `SHA256SUMS`（278 条目）。

## 11 计量

- 探针 0；R = 0、D = 1（D-1 见 §4 / §7 / §8；低于 D=3、不得作先例）；② 升级条款未触发（② 全程 `DeepSeek V4.1 Flash (deepseek)`）；ADR max 74→75（ADR-075）。
- 读次：① 2（1+1）· ② 6（初始 + fix1–fix5）· ③ 1 · ⑤ 2（1+1）· ⑥ 2（额度 2/3）· 盲审 1 · ⑦ Sol 4（1 终审 + 3 复审；少于 1+4 字面 1 次，OB-37 登记）+ Neon 1 · ⑧ 2（⑧a + ⑧b）· GLM 3（batch1–batch3 实派）。
- 回执：`06-dispatch-receipts/` 01–23 已归档（OB-161 六字段：role / model / stage / startedAt / reason / retryOf）；⑧a = `20-docs-a.md`、GLM batch2/3 = `21-glm-batch2.md` / `22-glm-batch3.md`、⑧b = `23-docs-b.md`。
- 提交授权：2027-01-02 用户 ⑩ 授权 2 commit + 2 push（主提交 + 回填提交；仅 origin SSH、绝不 gitee）；主提交已推、其 CI 见 §12；回填提交 hash 与推送结果见 ⑩ 终态回执（self-hash 不入本提交）。

## 12 提交与 CI（§12 回填槽）

- 用户 2027-01-02 同轮授权 2 commit + 2 push（仅 origin SSH、绝不 gitee）：主提交 `98390c826b7d9a06263f6fc103530b807b60df0f`（message `feat: add P149 identity/closure slot durability evidence`；294 files changed, 24,749 insertions(+), 2 deletions(-)，`git add <specific files>` 精确暂存、无 `-A`）已推 `origin main`（`23b158e..98390c8`）；主提交 CI run `53283236527`：`Go ubuntu-latest`（job `165010560906`，2m53s）success + `Go windows-latest`（job `165010561073`，5m24s）success；双腿均 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=294`、`TOTAL_FAIL=0`（ubuntu repo=/home/runner/work/prfrail/prfrail；windows repo=D:\a\prfrail\prfrail）；包级 `ok` 行：`ok github.com/larsonzh/prfrail/internal/adapters`（ubuntu Test 15.981s；ubuntu Race 105.729s；windows Test 146.426s）。
- §11.2 回填：本提交（报告对 §12 + 台账 P149 完成记录 + ADR-075 的 OB-37 登记与授权状态 + DEV_PLAN 状态；无 self-hash 需求——回填提交自身 hash 与推送结果无法嵌入本提交，见 ⑩ 终态回执；回填提交 CI 结论亦见 ⑩ 回执）；⑦ Sol 复审实际 3 次、少于 1+4 字面 1 次，低于字面、系用户 2027-01-02 ⑩ 授权裁定确认，按 OB-37 元规则登记、不得作先例；收口从「停于 ⑩ 报授权」转为「主提交已推 + 回填已提交」。

## 13 派单记录（五列）

### 派单表

| 环节 | agentName | model | 轮次 | 结论 |
|---|---|---|---|---|
| ① 方案书评审 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | r1 `DESIGN: NEEDS_FIXES` → r2 `DESIGN: OK` |
| ② 证据装置与实现 | `prfrail-implementer` | `DeepSeek V4.1 Flash (deepseek)` | 6（初始 + fix1–fix5） | 初始 + 逐轮整改；未升档（升级条款未触发） |
| ③ 契约事实核对 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 1 | `CONTRACT VERIFY: PASS`；`TEST: DONE` |
| ⑤ 预审 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1+1 | r1 `PRE-REVIEW: PASS WITH FIXES` → r2 `PRE-REVIEW: PASS` |
| ⑥ 独立扫描 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | 2 | r1 `INDEPENDENT SCAN: FINDINGS` → r2 `INDEPENDENT SCAN: PASS` |
| 盲审 | `independent-reviewer` | `GPT-5.3-Codex (copilot)` | 1 | `BLIND REVIEW: PASS WITH FIXES`（已闭合） |
| ⑦ 终审 / 复审 | `independent-reviewer` | `GPT-6.2 Sol (copilot)` | 4（1 终审 + 3 复审；少于 1+4 字面 1 次，OB-37 登记） | r1 `FINAL REVIEW: FINDINGS` → r2 `RE-REVIEW: FINDINGS` → r3 `RE-REVIEW: FINDINGS` → r4 `RE-REVIEW: PASS` |
| ⑦ 交叉 | `independent-reviewer` | `Gemini 4 Neon (copilot)` | 1 | `CROSS-REVIEW: PASS` |
| GLM batch1 | `deep-reasoner` | `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH1: PASS` |
| GLM batch2 | `deep-reasoner` | `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH2: FINDINGS`（1 Low：EN:97 限定语漏译，已修） |
| GLM batch3 | `deep-reasoner` | `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH3: PASS` |
| ⑧a 报告对与封包 | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | 1 | 见 `06-dispatch-receipts/20-docs-a.md` |
| ⑧b 定稿 | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | 1 | 见 `06-dispatch-receipts/23-docs-b.md` |

## 14 变更清单（artifacts）

- 注：`05-gates/tmp-cleanup-final.txt` 已生成并暂存；G7-b 已在 ⑨ 终跑 PASS。

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE-freedom-list.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/00-briefing.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/00-step0/gate-baseline-ci.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix1-report.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix1-task.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix2-report.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix2-task.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix3-report.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix3-task.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix4-report.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix4-task.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix5-report.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix5-task.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-report.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-task.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix3-encoding-parse.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix3-rig-exitcodes.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix3-rig-ps51.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix3-rig-pwsh.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix3-stress-loop-ps51.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix3-stress-loop-pwsh.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix4-encoding-parse.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix4-go-test.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix4-gofmt-build-vet.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix4-matrix-recompute.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix4-rig-exitcodes.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix4-rig-ps51.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix4-rig-pwsh.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix5-encoding-parse.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix5-matrix-recompute.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix5-rig-exitcodes.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix5-rig-ps51.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/fix5-rig-pwsh.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/03-verify/03-contract-verify-report.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/03-verify/03-tester-task.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/03-verify/_independent_check.py	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/03-verify/invoke-matrix-recheck.log	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/03-verify/rig-selftest-ps51.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/03-verify/rig-selftest-pwsh.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/03-verify/verdict-ps51.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/03-verify/verdict-pwsh.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/03-verify/verdict-recheck-ps51.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/03-verify/verdict-recheck-pwsh.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-integration/04-deviation-log.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-integration/04-fix2-archive-loop10-ps51-churn-fail.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-integration/04-fix2-archive-loop10-ps51-nodelete.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-integration/04-fix2-archive-verdict-ps51.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-integration/04-fix2-archive-verdict-pwsh.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-integration/04-fix2-rig-selftest-ps51-run1-flake.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-integration/04-fix3-archive-loop10-churn-ps51.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-integration/d1-temp-cleanup.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/01-role1-r1.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/02-role1-r2.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/05-pre-review-r1-low-closure.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/06-independent-scan-r1-closure.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-blind-review-closure.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-final-review-sol-r1-closure.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-re-review-sol-r2-closure.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-re-review-sol-r2.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-re-review-sol-r3-closure.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-re-review-sol-r3.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-re-review-sol-r4.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/08-cross-review-neon.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/journal.jsonl	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/matrix/cut.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/matrix/plan.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/matrix/reconcile.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/matrix/run.log	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/matrix/verdict.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/payload/launch-identity.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/payload/terminal-closure.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/premise.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-created-1/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-created-1/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-created-1/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-created-2/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-created-2/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-created-2/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-created-3/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-created-3/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-created-3/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-created-4/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-created-4/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-created-4/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-created-5/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-created-5/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-created-5/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-data-synced-1/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-data-synced-1/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-data-synced-1/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-data-synced-2/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-data-synced-2/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-data-synced-2/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-data-synced-3/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-data-synced-3/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-data-synced-3/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-data-synced-4/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-data-synced-4/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-data-synced-4/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-data-synced-5/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-data-synced-5/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-data-synced-5/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-synced-1/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-synced-1/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-synced-1/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-synced-2/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-synced-2/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-synced-2/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-synced-3/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-synced-3/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-synced-3/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-synced-4/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-synced-4/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-synced-4/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-synced-5/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-synced-5/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-synced-5/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-written-1/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-written-1/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-written-1/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-written-2/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-written-2/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-written-2/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-written-3/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-written-3/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-written-3/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-written-4/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-written-4/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-written-4/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-written-5/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-written-5/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-header-written-5/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-written-1/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-written-1/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-written-1/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-written-2/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-written-2/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-written-2/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-written-3/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-written-3/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-written-3/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-written-4/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-written-4/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-written-4/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-written-5/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-written-5/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/launch-identity-slot-written-5/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-created-1/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-created-1/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-created-1/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-created-2/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-created-2/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-created-2/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-created-3/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-created-3/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-created-3/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-created-4/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-created-4/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-created-4/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-created-5/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-created-5/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-created-5/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-data-synced-1/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-data-synced-1/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-data-synced-1/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-data-synced-2/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-data-synced-2/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-data-synced-2/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-data-synced-3/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-data-synced-3/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-data-synced-3/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-data-synced-4/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-data-synced-4/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-data-synced-4/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-data-synced-5/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-data-synced-5/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-data-synced-5/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-synced-1/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-synced-1/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-synced-1/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-synced-2/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-synced-2/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-synced-2/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-synced-3/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-synced-3/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-synced-3/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-synced-4/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-synced-4/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-synced-4/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-synced-5/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-synced-5/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-synced-5/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-written-1/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-written-1/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-written-1/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-written-2/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-written-2/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-written-2/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-written-3/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-written-3/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-written-3/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-written-4/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-written-4/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-written-4/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-written-5/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-written-5/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-header-written-5/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-written-1/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-written-1/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-written-1/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-written-2/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-written-2/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-written-2/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-written-3/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-written-3/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-written-3/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-written-4/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-written-4/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-written-4/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-written-5/marker.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-written-5/round.json	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-evidence/rounds/terminal-closure-slot-written-5/slot.bin	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-gates/build-final.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-gates/contracts-final.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-gates/frozen-baseline-sha256.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-gates/gofmt-dot-final.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-gates/gofmt-final.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-gates/selftest-final.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-gates/test-final.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-gates/test-p149-focused-final.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-gates/tmp-cleanup-final.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-gates/vet-final.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/05-gates/vet-linux-final.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/01-role1-r1.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/02-role1-r2.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/03-role3-r1.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/04-role5-r1.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/05-role5-r2.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/06-role6-r1.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/07-role2-fix1.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/08-role6-r2.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/09-blind-review.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/10-role7-sol-r1.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/11-role2-fix2.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/12-role2-fix3.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/13-role7-sol-r2.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/14-role2-fix4.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/15-role7-sol-r3.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/16-role2-fix5.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/17-role7-sol-r4.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/18-cross-neon.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/19-glm-batch1.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/20-docs-a.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/21-glm-batch2.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/22-glm-batch3.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-dispatch-receipts/23-docs-b.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-glm/batch1-task.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-glm/batch1.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-glm/batch2-task.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-glm/batch2.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-glm/batch3-task.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-glm/batch3.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/MANIFEST.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/SHA256SUMS.txt	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/freedom-list.md	repo
docs/validation/evidence/P149-S2-IDENTITY-CLOSURE-EVIDENCE/input-list.md	repo
docs/validation/p149-s2-identity-closure-evidence.md	repo
docs/validation/p149-s2-identity-closure-evidence_EN.md	repo
internal/adapters/agent_runner_native_p149_windows_test.go	repo
tools/p149-rig/Get-P149Verdict.ps1	repo
tools/p149-rig/Invoke-P149Matrix.ps1	repo
tools/p149-rig/New-P149Evidence.ps1	repo
tools/p149-rig/Test-P149Rig.ps1	repo
```

## 15 口径注记与后续链节

- 行计数口径注记：报告 / ③ 报告的「行计数」为 LF 计数（与 `ReadAllLines` 一致）；本报告 §3.1 表格列值不带单位，避免过期字面量。
- 回执与日志口径注记：③ 报告在 fix2 前时点记自测 `107/107`、fix4 后 `117/117`、fix5 后 `121/121`，均为各时点真实读数；`02-implement/fix5-*` 为最终读数。
- tmp 引用注记：本报告引用的 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/…` 路径（含 `04-integration/` D-1 登记与 `fix2-matrix`）于 ⑧c 清理；永久归档件在证据包对应目录（`01-plan/`、`02-stop1/`、`02-implement/`、`03-verify/`、`04-integration/`、`04-reviews/`、`05-evidence/`、`05-gates/`、`06-dispatch-receipts/`、`06-glm/`）。
- `impl-matrix` 注记：r1 前的历史中间矩阵（旧 marker 无 `slot-create-executed`），不作最终证据；最终规范证据 = `fix2-matrix` 与包内 `05-evidence/`。
- GLM 批量辅助注记：batch1 `GLM-BATCH1: PASS`、batch2 `GLM-BATCH2: FINDINGS`（1 Low：EN:97 漏译 `impl-matrix` 限定语，⑧b 已修）、batch3 `GLM-BATCH3: PASS`；三批均实派并落盘 `06-glm/` 与回执 `21-glm-batch2.md` / `22-glm-batch3.md`。
- ⑧c 收尾注记：清理 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/`（含 `impl-matrix`）并二次回读，保留 `tmp/` 顶层四件；无二次落盘；执行记录 `05-gates/tmp-cleanup-final.txt`（计入最终 278 条目）。
- 后续链节（本片不启动，照方案书 §I 与台账登记位）：P150 `S2-IDENTITY-CLOSURE-WIRING`（解析器接线 + 六槽预建全集 + `prebuild-set` 覆盖 / 重开核验 + `loadLaunchIdentitySlot` 的 `launchId` 校验对齐 + RA-2 旧 plain 文件槽化迁移口径 + `runtime_agent.go` 陈旧引用修正）· P151 `S2-SG8-REVALIDATION-4` · P152 `S2-SG1-REASSESSMENT-2`（S-G1 三因子按 P143 §3.3 独立判定）；v128 快照按 §13.3.2「每 2 片」预计 P150 闭环后触发（须用户点名）。
- 本片不宣称任何门解锁：`S-G1` / `S-G8` 状态不变；`docs/validation/s1-exit{,_EN}.md` 零 diff；不改门表、不改准则 v1.100、不改 CONTRACTS。
- 边界重申：45.1% 仅单格分辨率、不跨格 / 跨类外推；非断电（`TerminateProcess`，页缓存保留）；K-1-A 只取证不接线边界；生产 identity/closure 恒 `unproven`；⑧c 清 tmp。
