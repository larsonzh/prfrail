TEST: FINDINGS

# G7-g 事实核对（P131 · S2-POST-REASSESSMENT · 只读）

> 说明：本片严格只读，未创建/修改/删除任何文件，未执行任何命令，未运行探针；下列行号锚仅作定位提示，均已按磁盘原文实读复核。

## 逐项核对表

| 项 | 核对值 | 证据锚 | 是否一致 |
|---|---|---|---|
| 1a 门表「核心任务链与 fail-close 场景」 | 状态 `BLOCKED`；原文含「T027 未完成、AT-23 整体未通过」「AT-23 阶段 1 条件闭合达成（前提① F2 修复片满足、前提② P61 已满足；阶段 2 不适用，用户 2026-11-09 裁定 A1）⇒ S-G1 依据 = AT-23 阶段 1 条件闭合」「不得声称 S1 Exit 整体通过」 | `docs/validation/s1-exit.md:52` | 一致 |
| 1b 门表「产品所有者最终 S1 批准」 | 状态 `BLOCKED`；理由「本轮只授权 whois 夹具读取，不等于 S1 发布/阶段批准」 | `docs/validation/s1-exit.md:60` | 一致 |
| 1c AT-23 行 | 「阶段 1 条件闭合达成（2026-11-09，F2 修复片收口；阶段 2 不适用，用户 2026-11-09 裁定 A1）」；前提① 由 ⑦ `FINAL: PASS WITH FIXES` + 盲审四问成立 | `docs/validation/s1-exit.md:43` | 一致 |
| 1d AT-24 行 | 「条件闭合（2026-11-11，P64 验收；⑦ 复审 RE-REVIEW: PASS）」；附注真实 CLI 端到端仍依赖 T027-B、黑箱子项归属 S2、条件闭合不撤销 | `docs/validation/s1-exit.md:44` | 一致 |
| 2a v111 S-G1 | 状态「**不通过**（Q2=(a) 判据字面）」；依据含 P76 §4、ADR-046、P125 建议维持「不通过」（建议态、不构成门表更新）、P126 / P127（不宣称解锁） | `docs/t027/CHECKLIST_v111.md:166`（§四 层 1 表） | 一致 |
| 2b v111 S-G5 | 状态「**发行部分已批准（第一步）**」；依据 ADR-046 Q10=(C)、P76 §12 | `docs/t027/CHECKLIST_v111.md:170` | 一致 |
| 2c v111 S-G7 | 状态「不可达（合成门）」；依据 `s1-exit.md:52` / `:56`–`:58` / `:60`（已回读：52 = 核心任务链行、56–58 = 三行 PARTIAL、60 = 产品所有者批准行，锚全部对得上） | `docs/t027/CHECKLIST_v111.md:172` | 一致 |
| 2d v111 S-G8 | 状态「blocked 至真实端到端」；依据链 P75 A2 / ADR-045、P76 §6、P108–P112、P121 判定式 false、P122 建议、P123 P1 装配半面、P124 判定式 false + 三缺口、P125 建议维持 blocked、P126、P127（不宣称解锁） | `docs/t027/CHECKLIST_v111.md:173` | 一致 |
| 3a P125 §1 | S-G1 行「建议维持『不通过』」；S-G8 行「建议维持 blocked；判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = false（承继 P124 §3）」；全表带「建议、待用户裁定、不构成门表更新」 | `docs/validation/s2-gate-reassessment.md:17`–`:18`（§1 起 `:12`） | 一致 |
| 3b P125 §3 | §3.1「建议：S-G1 维持『不通过』」、不附加 PARTIAL 类中间状态词；§3.4 重评触发条件在当前基线仍未发生 | `s2-gate-reassessment.md:44`（§3 起 `:40`）、`:68` | 一致 |
| 3c P125 §4 判定式 | 「判定式合取结果：`P1 ∧ P2 ∧ P3` = **false** ⇒ 建议维持 blocked」；§4.1 逐因子 P1 / P2 / P3 均「不成立」 | `s2-gate-reassessment.md:78`、`:86`（§4 起 `:74`） | 一致 |
| 3d P125 七项口径 | ① 通过（仅可用性面）、② R-1 不可执行、③–⑦ 结构性不可执行（fail-closed） | `s2-gate-reassessment.md:88`–`:98`（§4.2） | 一致 |
| 3e P125 四反例 | ① 守恒 ② 身份回归 ③ S1 同身份对照 ④ 平台等价；提升 dedicated 面记为 UNCOVERED/pending（引 P124 §5/§17） | `s2-gate-reassessment.md:100`–`:107`（§4.3） | 一致（口径时点见发现 F-2） |
| 3f P125 推翻条件四条 | 四条逐条核查均「未命中」⇒ 建议维持 blocked | `s2-gate-reassessment.md:109`–`:118`（§4.4） | 一致 |
| 3g P125 缺口三项 | ① 生产选择面 ② Step 6b 身份感知观测接入 ③ Windows `RecordRequest` 耐久升级 + §4.6 协议先行子片立项建议（建议态） | `s2-gate-reassessment.md:120`–`:136`（§4.5 / §4.6） | 一致 |
| 4a P124 §3 | 判定式逐因子表三行：P1 不成立（装配透传半面在库，但 Step 6b 仍 current-only、生产无选择面 `cli.go:721`）、P2 不成立、P3 不成立 | `s2-sg8-revalidation-2.md:32`–`:38` | 一致 |
| 4b P124 §4 | 表列为「`#` / 环境 / 命令形态 / 实测读数 / 判定」；判定值 = ① 通过（探针 1/20）、② R-1 不可执行、③–⑦ 结构性不可执行 | `s2-sg8-revalidation-2.md:40`–`:52` | 一致（「四列」= 四内容列，见 F-3） |
| 4c P124 §5 四反例 | ① 守恒（非提升 2/2 PASS；提升面待用户执行回传）② 身份回归（30 PASS / 2 提升-only SKIP）③ S1 同身份对照（同实例确定性 + 拒因恒同；跨实例不可比）④ 平台等价（全 Windows 本机） | `s2-sg8-revalidation-2.md:54`、`:58`–`:61` | 一致 |
| 4d P124 §6 推翻条件 | 四条逐条核查：① 不适用 ② 无触发证据 ③ 无触发证据 ④ 前提不成立 | `s2-sg8-revalidation-2.md:65`–`:72` | 一致 |
| 4e P124 §7 缺口三项 | 1 生产选择面 / 2 Step 6b 身份感知观测接入 / 3 Windows `RecordRequest` 耐久升级 + 协议先行子片立项建议 | `s2-sg8-revalidation-2.md:74`–`:80` | 一致 |
| 4f P124 §9 异常表 2026-12-17 条 | 行头「run-elevated 检查语义微调（2026-12-17）」；处置列含「2026-12-17 提升腿回传成功：ok=true、三腿 exit 0/0/0、guardA1Pass=7、skipFound=false、residue/residualCreds/cleanupErrors 全空、isolatedRetained=false/isolatedCleaned=true、基线 da971f2…528d78、elevated=true；⑧c 已清 tmp」 | `s2-sg8-revalidation-2.md:102`（§9）、`:111`（该行） | 一致 |
| 4g §5 反例①「待用户执行回传」条 | 反例① 执行与证据列：「提升 dedicated 面（`TestP116AclRehearsalWindows`、`TestManagedPolicyProofRefusedForDedicatedSubjectWindows`）命令包 `05-elevated/run-elevated.ps1` 已备，**待用户执行回传**」；判定列「提升面待执行」 | `s2-sg8-revalidation-2.md:58` | 一致 |
| 4h 「提升面口径并存」是否成立 | **成立**：同一文件内 `:58`（§5）+ `:15`/`:17`（§1）+ `:210`–`:214`（§17 停止 ⑧c、tmp 原样保留）为「待执行/UNCOVERED」口径；`:111`（§9）为「2026-12-17 回传成功」口径，两者逐字并存、未见追改 §5/§1/§17 的痕迹；v111 另以收尾注记登记该成功（`CHECKLIST_v111.md:148`） | `s2-sg8-revalidation-2.md:15/17/58/111/210`；`CHECKLIST_v111.md:148` | 一致（并存为事实，见 F-2） |
| 5a P127 §1 三前置真值 | ① 真（Step 6b 身份感知观测已接入，Windows 接线后）② 假（ACL 供给纪律生效且准入经身份观测域证明；结构式 false）③ 假（（平台 × 前提）发布耐久 `proven`，零真实证据）⇒ 任何非 `current` 选择恒被拒绝且零落盘 | `s2-assembly-identity-wiring-2.md:19`（§1 起 `:12`） | 一致 |
| 5b P127 §3 Gap 1 | C1 选择面边界：新文件 `agent_runner_identity_selection.go` + `runtime_agent.go` 调用点；拒绝先于 Step 0、零足迹、不写 spec、不静默降级；**`cli.go` 零改动**；§3.2 C1 结论「门禁 + 管道实现；**对外启用不实现**」 | `s2-assembly-identity-wiring-2.md:73`、`:85`（§3 起 `:67`、§3.1 `:69`、§3.2 `:77`） | 一致 |
| 5c P127 生产构造保持 current | 边界句「生产构造保持 `current`」；§3.1 Gap 1 行同向（`cli.go` 零改动） | `s2-assembly-identity-wiring-2.md:9`、`:73` | 一致 |
| 5d P127 §3 Gap 2 | Step 6b 身份感知观测接入：三态锚 + `identityWriteProof`（omitempty）+ `:1` 身份观测域 `kind` + 槽行摘要 + run 级单一令牌租约（借用句柄，`owned=false` 不关闭） | `s2-assembly-identity-wiring-2.md:74`（Gap 2 行）、`:80`–`:84`（A2–A4 行） | 一致 |
| 5e P127 §3 Gap 3 | 「Windows 发布耐久证据驱动解析 + 记录类分档」：纯函数 `PublicationDurabilityFor` + 空生产证据集 ⇒ **恒 `unproven`**；launch/terminal 在 Windows 恒 `unproven`（反 C6 外推）；`RecordRequest` 维持既有拒绝语义 | `s2-assembly-identity-wiring-2.md:75`、`:84`–`:85`（B1 / B2 / C1 行） | 一致 |
| 6a P80 §7 S-G5 第二步 | 动作「S2 解锁后作出 S1 Exit 整体批准并登记四要素」；前置「S-G1 / S-G8 重评通过；T027 完成；AT-23 整体通过；独立安全评审已补评」；证据「批准裁定原文（裁决人 / 日期 / 理由 / 依据）」；主体 = 产品所有者 | `docs/validation/sg6-gatelevel-consolidate.md:85`–`:91`（§7） | 一致 |
| 6b P80 §7 S-G1 / S-G8 重评前提 | 动作「S2 enforcement 接入后重跑真实 E2E 并重评」；前置「R-08、R-09、T027 装配、兼容候选齐备，且 enforcement 已接入」；证据「重评报告与真实 E2E 证据链」 | `sg6-gatelevel-consolidate.md:87` | 一致 |
| 6c P80 §7 S-G7 | 「不重评；S1 内保持不可达」；前置「依赖 S-G1 至 S-G6 全绿」；证据形态「本清单即说明载体」 | `sg6-gatelevel-consolidate.md:88` | 一致 |
| 6d P80 §7 P79 条 | 「S2 启动前完成一次独立评审并登记结论」；前置「S2 启动前；范围 = `PRODUCT_REQUIREMENTS` §7 的 S0 到 S1 安全门禁」；证据「评审报告；`SECURITY.md` 注记更新；ADR-047 状态更新」 | `sg6-gatelevel-consolidate.md:89`（另见 `:95` 两项对象不得混用段） | 一致 |
| 7a T018 状态 | 勾选框 `- [ ] T018`（未勾选）；「T018 状态：`IN_PROGRESS / BLOCKED`」；P78 注记「T018 勾选状态不变」 | `docs/DEV_PLAN.md:94`、`:96`、`:98` | 一致 |
| 7b P1.9 现有条目 | 条目止于 P115 / P116 / P120 / P121 / P122 / P123 / P124 / P125 / P126 / P127（共 10 条）；**无 P128 / P129 / P130 条目**（全文 grep 三枚编号 0 命中） | `docs/DEV_PLAN.md:220`（§P1.9）、`:224`–`:233` | 一致（符合「治理片不登记」预期） |
| 8 ADR 存在性 | ADR-044 / 045 / 046 / 047 / 049 / 051 / 052 / 053 / 054 / 055 / 056 / 057 十二枚全部在册（同区另有 ADR-048 / 050，不在本项枚举） | `docs/ADR_REGISTER.md:55`–`:68` | 一致 |
| 8a ADR-046 两步批准 | Q10 = (C)：「分两步批准（第一步批 ADR-010 + v0.1.0 Release，第二步在 S2 后批 S1 Exit 整体）」；硬边界「任何批准不得被解读为 S1 Exit 通过」「S-G8 保持 blocked」 | `docs/ADR_REGISTER.md:57` | 一致 |
| 8b ADR-047 状态 | 状态列 `COMPENSATED`（已补偿；裁决人 = 用户；日期 = 2026-11-20；理由 = 补偿义务已履行——评审完成 + 结论登记 + `SECURITY{,_EN}` 注记 + 报告归档）；并附 P79 注记 | `docs/ADR_REGISTER.md:58` | 一致 |
| 8c ADR-051 双轨① | 标题「…用户 2026-12-03 裁定，**双轨① 成立**」；决策 ② 「DR-FIX 复评转为记录项（§12.2 **双轨①**…）」；硬边界「试点通过不代表 S2 其余门禁（S-G8 等）通过」 | `docs/ADR_REGISTER.md:62` | 一致 |
| 8d 其余 ADR 要点 | 044：Sandbox 由 S2 提前 S1 + 附条件 (c)「不解锁 S-G1/S-G8」；045：R-3 暂不可起跑 + S-G8 blocked 至 S2 enforcement；049：S2 启动裁定（R-3 转评估推进）；052：P126 协议先行修订面（A1–A5 / B1–B2 / C1）；053：P127 三子裁定；054：P127 ② 临时升 V4 Pro（仅 M2 单）；055：P129 §7.5 1+4 校准；056：P129 盲审抽取；057：P130 §7.7 计数口径统一（a2 / a-1） | `docs/ADR_REGISTER.md:55/56/60/63/64/65/66/67/68` | 一致 |
| 9a 判定式重算 | P124 §3 三因子均「不成立」⇒ `S-G8-unlockable := P1 ∧ P2 ∧ P3` = **false**；P125 §4.1 沿用 false；P127 三前置 ① 真 / ② 假 / ③ 假 亦非全真（且该三前置非解锁断言，P127 明确「不宣称解锁」） | `s2-sg8-revalidation-2.md:32`–`:38`；`s2-gate-reassessment.md:78`–`:86`；`s2-assembly-identity-wiring-2.md:19` | 一致 |
| 9b 「三前置与 P1/P2/P3 同名不同体」 | **不同体成立**：P124 P1 = 装配路径真实使用（含观测切换）、P2 = guard 预检 + Step 6b 通过 + 真实 dispatch、P3 = 七项验收口径；P127 ① = Step 6b 身份感知观测已接入、② = ACL 供给纪律生效且准入经身份观测域证明、③ =（平台 × 前提）发布耐久 `proven`。**同名仅限位次**：P127 原文用 ①②③，未见 `P1/P2/P3` 字面标注 | `s2-sg8-revalidation-2.md:34`–`:38`；`s2-assembly-identity-wiring-2.md:19` | 部分一致（见 F-1） |
| 9c P127 ① 接入后 P1 仍不成立的理由锚 | ① 生产构造保持 `current`（`:9`）；② `cli.go` 零改动（`:73`）；③ C1「门禁 + 管道实现；对外启用不实现」（`:85`）；④ A5「观测半面实现 / 周期不实现（结构式 false）」（`:83`）；⑤ 三前置 ②③ 假 ⇒ 任何非 `current` 选择恒被拒绝且零落盘（`:19`）；配合 P125 §4.1「`cli.go:721` 未设 `Identity` ⇒ 生产无选择面、P1 整体不成立」（`s2-gate-reassessment.md:80`） | 同上 | 一致 |
| 10a S-G5 第二步前置 · S-G1 重评通过 | **不满足**：P125 §3.1 建议维持「不通过」；§3.4 重评触发条件在基线仍未发生；v111 S-G1 状态列仍「不通过」 | `s2-gate-reassessment.md:44`、`:68`、`:70`；`CHECKLIST_v111.md:166` | 一致 |
| 10b · S-G8 重评通过 | **不满足**：P125 §4.1 判定式 false ⇒ 建议维持 blocked；P127 三前置 ②③ 假；v111 S-G8 仍 blocked | `s2-gate-reassessment.md:86`；`s2-assembly-identity-wiring-2.md:19`；`CHECKLIST_v111.md:173` | 一致 |
| 10c · T027 完成 | **不满足**：门表「T027 未完成」；DEV_PLAN 勾选框未勾、状态 `IN_PROGRESS`（防御性重构期），多处前置状态段记「T027 仍为 `BLOCKED / NOT IMPLEMENTED`」；P80 §6 亦记「T027 未实现（`BLOCKED / NOT IMPLEMENTED`）」 | `s1-exit.md:52`；`DEV_PLAN.md:119`、`:120`（`:123` 起多段同口径）；`sg6-gatelevel-consolidate.md:70`–`:83` | 一致 |
| 10d · AT-23 整体通过 | **不满足**：门表「AT-23 整体未通过」；AT-23 行仅「阶段 1 条件闭合达成」、阶段 2 不适用（非整体通过） | `s1-exit.md:52`、`:43` | 一致 |
| 10e · 独立安全评审已补评 | **满足**：ADR-047 状态已翻 `COMPENSATED`（评审完成 + 结论登记 + `SECURITY` 注记 + 报告归档）；报告 `docs/validation/s2-pre-independent-security-review.md` 在库；v111 §四 记「独立安全评审由 P79 补评完成、P83 / P84 / P86 / P85 完成 F1–F8 修复」「ADR-047 回退条款不再阻断」 | `ADR_REGISTER.md:58`；`CHECKLIST_v111.md:160`、`:189` 附近（§四 层 1 段） | 一致 |
| 10 小结 | S-G5 第二步前置五项中 **仅 1 项满足**（独立安全评审已补评），其余 4 项不满足 ⇒ 前置未集齐，S-G5 第二步不可执行 | 同上 | 一致 |

## 发现清单

| 编号 | 级别 | 内容 | 锚 |
|---|---|---|---|
| F-1 | Low | 「P127 三前置与 P124 P1/P2/P3 **同名**不同体」：不同体成立；但 P127 原文仅以 ①②③ 标注，无 `P1/P2/P3` 字面，故严格按名称陈述不成立（仅位次 1/2/3 对应）。建议 P131 表述为「位次对应、判据体不同（非同名）」 | `s2-assembly-identity-wiring-2.md:19`；`s2-sg8-revalidation-2.md:34`–`:38` |
| F-2 | Medium | 「提升 dedicated 面」口径在同一文件内并存且未追改：P124 §5 反例①/§1/§17 为「待用户执行回传 / UNCOVERED / 停 ⑧c」，§9 为「2026-12-17 提升腿回传成功（ok=true、三腿 exit 0/0/0、guardA1Pass=7…）」；P125 §4.3 与 P127 §5 仍引「UNCOVERED/pending」。引用反例① 或 S-G8 复验面现况时若直接采 §5/§17 原文，会把已回传成功误读为未执行。建议 P131 报告明写「P124 §5/§17 为回传前时点表述，回传成功见 P124 §9 与 v111 §三 收尾注记」并保持时点标注 | `s2-sg8-revalidation-2.md:15/17/58/111/210`；`s2-gate-reassessment.md:100`；`s2-assembly-identity-wiring-2.md:175`；`CHECKLIST_v111.md:148` |
| F-3 | Low | P124 §4 称「七项口径逐项结果（四列）」，磁盘表实际为 5 列（`#` + 环境 + 命令形态 + 实测读数 + 判定）。「四列」仅指四内容列，若 P131 引用或机械核对列数会与标题字面不符，建议写「四内容列（含序号列共 5 列）」 | `s2-sg8-revalidation-2.md:40`（表头）、`:42` |
| F-4 | Low | 评 S-G5 第二步「独立安全评审已补评」时，不可锚 `s1-exit.md:59` 的门表「独立评审 PASS」行（该行指 T017 基线 / Node 24 替换的切片审查）；P80 §7 已明示两者证据不可互换，正确锚为 ADR-047 `COMPENSATED` 与 P79 报告 | `s1-exit.md:59`；`sg6-gatelevel-consolidate.md:95`；`ADR_REGISTER.md:58` |
| F-5 | Low | P125 的逐门判定句全部带「建议、待用户裁定、不构成门表更新」限定；v111 §四 引用时已加「（建议态，不构成门表更新）」括注。若 P131 复述 P125 结论而省略限定词，会与门表实况（`s1-exit.md` 门表未引入 S-G 编号、状态列字面为 `BLOCKED`）混淆；建议原样保留限定语 | `s2-gate-reassessment.md:12`–`:19`（"全文口径总注" 段）；`CHECKLIST_v111.md:166`、`:173` |

## 不可核对项

- 无。本项 10 组核对均有盘面原文为证；探针、构建、测试类实证按本片额度 0 未复核（非本项核对范围）。

TEST: DONE