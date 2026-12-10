# 任务执行清单（跟会话快照 v99 · P118 闭环后）

生成时点：2026-12-10。HEAD = `fa0c9a9`；准则 = v1.95（本快照不改）；P118 主提交 `8c915e3`（69 件，run `48471583481` 双腿 success）→ 回填 `fa0c9a9`（run `48472651173` 双腿 success、仅观察）。

**替代关系**：本版替代 v98（`docs/t027/CHECKLIST_v98{,_EN}.md` 冻结，不追改）。

**结构说明**：同 v84（§一 锚点 → §二 事实包 → §三 已完成切片 → §四 执行队列 → §五 观察项 → §六 待裁定 → §七 / §八 / §九 指针节 → §十 开场 → §十一 一句话状态）；§七–§九 的规则实体已迁入准则 §13，本快照不复制规则本体。

**本版修订（相对 v98）**：

- ① §一 锚点换代：HEAD `fa0c9a9`；准则 **v1.95**（本快照不改）；SELFTEST **820/820**（不变）；滚动窗口挤出 v96、纳入 v97 / v98 / v99，v97（236）照录、v98（236）由本版复核，v99 自身行数留 v100 复核。
- ② §二 换为三片收束事实包：P116 `S2-ACL-PROVISION` ⛔ 终止 / P117 `P116-FIX-SUMMARY-HYGIENE` ⛔ 终止 + 🔁 收束 / P118 `P117-FIX-REVERT-RESTORAL` ✅ 闭环。
- ③ §三 追加 P116 / P117 / P118 三行（沿用 v98 五十二行 = 共五十五行），三行均带「③ / ⑧ 实为主控自执行」更正注记指针。
- ④ §四 队列更新：P116 / P117 / P118 出队；**下一项 = §7.5 修订片（治理队列第一优先，用户已裁）**；再后 = S2 实现子片 3 `S2-IDENTITY-EVIDENCE`（待修订片后点名）；S-G1 / S-G8 保持 blocked；层 3 本版空集照录。
- ⑤ §五 观察项：观察中 6 / 待议 3 / 待办 1 照录 + 本版新增登记 a–c（派单表补报衍生四项登记的前三项，逐字照录）；机械读数 ADR 51 / OB 157 / DR 21 / 顺延 33 不变（不新立编号）。
- ⑥ §六 待裁定：本版为空（P118 已闭环）；§7.5 修订片已由用户裁定为下一项，不再列为待裁定。
- ⑦ 附段 A：**销项 0 + 新增 0**；既有义务照录（§7.5 修订 + Neon 例外 OB 补登 + P115–P118 同类额度例外 + §7.5 修订片输入三条即四项登记的 d）。
- ⑧ §十 / §十一 同步换代，`DOCUMENTATION_PLAN{,_EN}` 指针改指 v99。

## §一 当前锚点（开场先核这 7 个数）

**滚动窗口口径 = 最近 3 版（v97 / v98 / v99）**；v96 已挤出（同 v52 挤出规则）。

| 项 | 值 | 核对命令 |
|---|---|---|
| HEAD | `fa0c9a9` | `git rev-parse --short HEAD` |
| origin/main | `fa0c9a9` | `git rev-parse --short origin/main` |
| 准则版本 | **v1.95** | `docs/DELIVERY_DIRECTIVE.md` 头部 |
| SELFTEST | **820/820** | `node tools/gates/gate.js --selftest` |
| 三作用域 | **全 TOTAL_FAIL=0** | `gate.js --all --skip-base --scope=index` / `tree` / `ci` |
| v97 全文件行数 | **236**（按 LF 计数，CN / EN 对称；照录） | `docs/t027/CHECKLIST_v97{,_EN}.md` 按 LF 计数 |
| v98 全文件行数 | **236**（按 LF 计数，CN / EN 对称；**由本版复核**） | `docs/t027/CHECKLIST_v98{,_EN}.md` 按 LF 计数 |
| v99 全文件行数 | **留 v100 复核**（本版落盘后以磁盘 LF 实数为准） | `docs/t027/CHECKLIST_v99{,_EN}.md` 按 LF 计数 |

> 本快照的 HEAD = `fa0c9a9` 是 P118 回填提交后的生成时点锚点；v99 自身落盘后 HEAD 前移，届时以 `git rev-parse --short HEAD` 实况为准。v99 自身行数由 v100 复核。

> 机械读数：ADR max = **51**；OB max = **157**；DR max = **21**；试点顺延独立登记位 = 第 33 次（OB-156，序列已终结、登记位保持）。

> 滚动窗口 = 最近 3 版（v97 / v98 / v99），v96 已挤出；若 ≥2 项不符 ⇒ 以仓库实况为准，先报终态读数再继续。

`tmp` 固定断言：顶层 = `.gitkeep` + `gates-cache`（其下 `base` 与 `g4b`）。**P116、P117、P118 的临时目录均已按 ⑧c 清除**（P118 目录另经二次回读清理，见 §五 a），本断言回归标准形态。

## §二 事实包（三片收束：P116 / P117 / P118）

### P116 `S2-ACL-PROVISION` 事实包（⛔ 终止）

- **切片 / 规模**：`S2-ACL-PROVISION`（S2 ACL 供给：policy 目录 + run root 对受管主体 deny、run-workspace 授权读写；成对 apply / revert + 基线比对）/ **S/M**；分级 **[SLICE]**、**中高风险**（ACL 安全语义 / 机器状态）；探针 0、零契约改动。
- **目标**：落地 ACL 供给机器纪律（四槽 deny 矩阵 + 成对纪律 + 排练与基线比对），为 S-G1 / S-G8 解锁的第二步铺路。
- **结论**：**`⛔ 终止`**（2026-12-09）。⑥ / ⑦ 达六读硬上限时残留 1 Medium（排练无 marker 拒写分支缺 `summary-json:` 兜底、marker 二次读取未保护）+ 1 Low（state 递归计数未用 `-Force`）；片终止于 ⑧a 之前，⑤/⑥/⑦/盲审回执未归档。
- **根因链（本版照录，由 P118 逐层定案）**：1326 夹具（net.exe 管道 + 批登录失败）→ `icacls /grant` 对**同 SID 显式 deny 的合并改写**（目录 `0xD0146`→`0xC0040`、文件 `0xD0116`→`0xC0000`）→ revert 零差异（基线快照记录含 seal 前陈旧继承 ACE 的完整 SDDL）逐层定案。
- **资产去向**：四脚本（`p116-acl-lib.ps1` / `apply-policy-acl.ps1` / `revert-policy-acl.ps1` / `Invoke-P116AclRehearsal.ps1`）+ test-only `internal/adapters/p116_acl_rehearsal_windows_test.go` 经 P117 / P118 收束后随 P118 主提交入库。
- **证据包**：`docs/validation/evidence/P116-S2-ACL-PROVISION/`（**17 件** = 15 载荷 + MANIFEST + SHA256SUMS；由 P118 ⑩ 后按用户裁定**补归档**，排练树与 `state/` 不归档）。
- **口径更正**：③ / ⑧ 实为主控自执行（见 §五 a）。

### P117 `P116-FIX-SUMMARY-HYGIENE` 事实包（⛔ 终止 + 🔁 收束）

- **切片 / 规模**：`P116-FIX-SUMMARY-HYGIENE`（P116 残留修复：拒写分支结构化摘要兜底 + marker 读取保护 + 计数 `-Force`）/ **S**；分级 **[SLICE]**、**低-中风险**。
- **目标**：闭合 P116 遗留的 1 Medium + 1 Low，并给出可机械复验的收束证据。
- **结论**：**`⛔ 终止 + 🔁 收束`**（2026-12-09）。⑦ 终审末轮一度报红后由用户以 **OB-37** 裁定突破硬上限继续、完成收束；OB-37 记录保留并**不得作先例**。
- **审计形态 Medium**：以 **Path-2**（固化 hunk + SHA256 摘要）闭合——索引快照无法机械证明「仅两处改动」，属审计形态问题而非代码缺陷。
- **口径更正**：③ / ⑧ 实为主控自执行（见 §五 a）。

### P118 `P117-FIX-REVERT-RESTORAL` 事实包（✅ 闭环）

- **切片 / 规模**：`P117-FIX-REVERT-RESTORAL`（revert 零差异缺陷：诊断 + 修复 + 承接第四次提升验收）/ **S**；分级 **[SLICE]**、**中风险**（机器状态改动仅第四次提升，成对纪律不变）；主控 `DeepSeek V4.1 Flash (deepseek)` High（全程一档）。
- **根因（定案）**：基线快照记录**完整 SDDL**（含 seal 前陈旧继承（ID）ACE），该继承集不可复现 ⇒ 旧判定在任何正确恢复后仍必红，且恰只红在「继承来源变化」的三个子槽；候选「回写 API」「恢复顺序」被 diag 排除（`PHASE 4` 显示单次共享显式写即恢复 run-root、父先序正确）。
- **修法**：判定改为「存在性 → **DACL 存在性对等**（`RawSecurityDescriptor.DiscretionaryAcl`，null 与空段必须区分）→ **显式 DACL（含 `P` 保护位 / `D:` 空拼写）全等**」，差异行携带 `path` 与 `inherited-aces=N`；完整描述符差异（raw 与 AI 归一化两拼写）与快照比对结果全部降级进 `rawDiffLines`；空白 / 非法 SDDL 一律 throw（fail-closed）；`ok` 语义、diff 文件格式、JSON 键、`Invoke-P116RestoreDacl` 与恢复顺序、`apply-policy-acl.ps1`、`p116-acl-lib.ps1`、`internal/` 零改动。
- **验收**：第四次提升**双绿** —— `ok=true`、`guardExit=0`、`passFound=true`、`skipFound=false`；Leg S / Leg N 均 `applyExit=0` / `revertExit=0` / `revertOk=true` / `restoral: zero-difference` / `explicitMismatches=0`；残留 `residue=[]`。
- **审查链**：⑤ `deep-reasoner` + V4 Pro 1+1（ACCEPT×2）；⑥ `independent-reviewer` + `MAI Code 2 Flash` 四读（r1/re2/re3 + 1 次收窄 +1），逐轮原位整改；⑦ `independent-reviewer` + `GPT-5.3-Codex` 常规档 1+1（ACCEPT×2、FINDINGS NONE）。
- **交付**：报告对 `docs/validation/p117-fix-revert-restoral{,_EN}.md`（六形状全等，`artifacts` 围栏 47 条含 P116 包全部路径）；证据包 `docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/`（23 载荷 + MANIFEST + SHA256SUMS，含 8 份审查回执，其中 `06-scan-r2` / `06-scan-r4-narrowed` 为回执正文重录）；台账 P117 / P118 段完成记录（双语）。
- **提交与 CI**：主提交 `8c915e3`（69 件；run `48471583481` 双腿 success，两腿 `SELFTEST: PASS 820/820`、`TOTAL_FAIL=0`，包级 `ok github.com/larsonzh/prfrail/internal/adapters` 于 windows Test 与 ubuntu Test + Race 均在）+ 回填 `fa0c9a9`（run `48472651173` 双腿 success、仅观察、不回填）。
- **偏离 / 残余**：**R = 0、D = 1**（D-2：`IsNullOrWhiteSpace` 1 词修法未经 ⑥ 复扫、硬上限维持、由 ⑦ 两读覆盖，不得作先例）；OB-37 硬上限突破（不得作先例）；残余风险 = 同路径对象被替换且显式 DACL / 保护位恰与基线相同则不可检出（守卫腿与 ancestor 检查兜底）。
- **口径更正**：③ / ⑧ 实为主控自执行（见 §五 a）。

### 附段 A：「义务传递」段（本版：**销项 0 + 新增 0**）

- **本版销项**：无（三片均未销既有义务）。
- **本版新增**：无（三片未留新增非终态项；派单表补报衍生的四项登记计入 §五 a–c 与本节 d，属登记而非新增义务）。
- **既有义务照录**：① **§7.5 修订义务**（OB-157 触发，同类第 3 例达 §1.7.4 ⑤ 阈值）；② **Neon 例外 OB 补登义务**（P113 遗留，同类第 4 例）；③ **P115–P118 同类额度例外**（P115 ⑤ 第 2 例 / ⑦ 第 5 例；P116 ⑤ 第 3 例 / ⑥ +1；P117 ⑤+1 / ⑥+1 / ⑦+1；P118 ⑥+1）均已计入该片输入，不得作先例；④ **§7.5 修订片输入三条**（见下）。承接主体 = 后续治理片（由用户起草），本快照不预置修订文本。
- **§7.5 修订片输入三条（四项登记的 d，逐字照录）**：
  1. ⑩ 派单表机械读取**必附**，缺件按**结构缺陷**判（不得以「未机械校验」豁免）；
  2. ③ 强制派单判据落地（可机检形态：`agentName == prfrail-tester` 计数 ≥1，例外须用户同轮明示留痕）；
  3. 子代理结果正文落盘义务（本次「结论不可机械取证」根因 = transcript `tool.execution_complete` 仅 `{toolCallId, success}`，无 `result` 字段）。
- **惯例标注**：自 v59 起采用；落点片条目必须带「准入条件」面向。

### 附段 B：「AT-23 阶段 2 状态」段（不变）

- **状态**：A1 裁定「不适用」（2026-11-09 用户裁定；非永久禁止）。
- **S2 前可执行对象**：不存在（R-3 = (A)，P108 已按 ADR-049 转评估推进）。
- **重启路径**：若用户后续裁定重启阶段 2，需先有真实 enforcement 接入（S2）或替代路径。
- **自然重启时机**：S2 启动 → enforcement 真实接入 → S-G8 解锁 → R-3 重评。

## §三 已完成切片（近期基线）

**v63 §三 已包含 P64–P80 十六行；v64 追加 P81；v65 追加 P82；v66 沿用 v65 并追加 P79（十九行）；v67 → P83（二十行）；v68 → P84（二十一行）；v69 → P86（二十二行）；v70 → P85（二十三项）；v71 → P87（二十四行）；v72 → P88（二十五行）；v73 → P89（二十六行）；v74 → P90（二十七行）；v75 → P91（二十八行）；v77 → P93（二十九行）；v78 → P94（三十行）；v79 → P95（三十一行）；v80 → P96（三十二行）；v81 → P97（三十三行）；v82 → P98（三十四行）；v83 → P99（三十五行）；v84 → P100（三十六行）；v85 → P101（三十七行）；v86 → P102（三十八行）；v87 → P103（三十九行）；v88 → P104（四十行，四十一行）；v89 → P105（四十二行）；v90 → P106（四十三行）；v91 沿用 v90 的四十三行（读数照录、不追改）并追加 P107 一行（四十四行）；v92 沿用 v91 的四十四行（读数照录、不追改）并追加 P108 一行；v93 沿用 v92 的四十五行（读数照录、不追改）并追加 P109 一行；v94 沿用 v93 的四十六行（读数照录、不追改）并追加 P110 一行；v95 沿用 v94 的四十七行（读数照录、不追改）并追加 P111 一行；v96 沿用 v95 的四十八行（读数照录、不追改）并追加 P112、P113 两行；v97 沿用 v96 的五十行（读数照录、不追改）并追加 P114 一行；v98 沿用 v97 的五十一行（读数照录、不追改）并追加 P115 一行（五十二行）；v99 沿用 v98 的五十二行（读数照录、不追改）并追加 P116 / P117 / P118 三行。共五十五行。**

（以上为历史沿革压缩记述；各版逐字原句见对应冻结快照。）

| 版本 | 切片 | 主提交 | 结论 |
|---|---|---|---|
| v1.66 | P64 AT24-SUPERVISED-BLACK-BOX | `2dbc54a` | 闭环（AT-24 条件闭合；R = 2；run `42948727363` 首跑双绿） |
| v1.66 | P65 GATE-PIT-26-LANDING | `0eda074` | 闭环（附录 B.7.1 槽位 + A-part 台账待办；R = 1；run `42969802819`） |
| v1.66 | P66 CHECKLIST-RULES-HOIST | `1650d5f` | 闭环（§13 五节 + 快照新结构；R = 3、D = 2；run `43022796716`） |
| v1.67 | P67 GATES-DEBT-CLEANUP | `18b6ef9` + `365a930` | 闭环（g4b LRU + 门禁坑 27–30 + §12.4 清账块 + B.6 加固；R = 3、D = 1；run `43124686702`） |
| v1.67 | P68 REMAINING-RULINGS | `e0d745c` + `665a31f` | 闭环（评估类；R = 1、D = 1；⑦ PASS；五项 R 已裁；ADR-042；run `43177025096`） |
| v1.67 | P69 T027B-E2E-WIRING | `759c934` | 闭环（实现类；R = 0、D = 1；⑦ PASS；E-1 登记；run `43264324421`） |
| v1.68 | P70 S1-STREAM-PROGRESS | `ca88fa3` | 闭环（实现类；R = 1、D = 2；⑦ PASS；DR-14；run `43400311736` → `43403891205` → `43408438643`） |
| v1.68 | P71 S1-SCOPE-ANNOTATE | `6ee2c61` + `16c98f7` | 闭环（文档类；R = 0、D = 2；⑦ 盲审 PASS + 终审 PASS；run `43463089586` + `43468806314`） |
| v1.68 | P72 REQ020-S2-RESTRICTION | `fb0ab57` + `406f4a0` | 闭环（文档类；R = 0、D = 0；⑥ 跳过经 ⑦ 确认；⑦ 终审 PASS WITH FIXES；run `43566904684` + `43568186355`） |
| v1.69 | P73 T027B-ADMISSION | `8c59712` + `f834ce5` | 闭环（评估类；R = 0、D = 0；⑥ 跳过经 ⑦ 确认；⑦ 终审 PASS；**准则升 v1.69**；run `43622770750` + `43624661784`；OB-55 = 方案 b） |
| v1.69 | P74 SANDBOX-INTERFACE | `3300364` + `150423d` | 闭环（实现类；R = 3、D = 0；⑥ 必做 PASS；⑦ 终审 PASS；**R=3 首例触发 §9.2 高风险**；run `43669748483` + `43672994996`） |
| v1.69 | P75 R3-REAL-CLI-ASSESSMENT | `ed2e26e` + `70a04cd` + `60146c0` | 闭环（评估类；R = 1、D = 1；⑦ 盲审 1 + 终审 1；**R-3 = (A)**；ADR-045；run `43732384194` + `43734829063` + `43739409108`） |
| v1.69 | P76 S1-EXIT-CLOSEOUT-ASSESSMENT | `77f23d2` + `aca19af` + `0f80c1e` | 闭环（评估类；R = 1、D = 1；⑦ 终审 PASS WITH FIXES；Q2=(a)、Q10=(C)；ADR-046 / ADR-047；run `43785603244` + `43787083404` + `43793273520`） |
| v1.69 | P77 ADR010-APPROVAL | `33272be` + `fc00c4b` | 闭环（文档类；R = 1、D = 0；ADR-010 = `APPROVED`；S-G4 通过；run `43986942087` + `43997058549`） |
| v1.69 | P78 RELEASE-ZIP-BINDING | `c935713` + `0741fae` + `308b235` | 闭环（实现类；R = 0、D = 0；⑦ 终审 FINDINGS → 复审 PASS；GitHub Release `v0.1.0` 已绑定；S-G3 通过；run `44043705691` + `44060224254`） |
| v1.69 | P80 SG6-GATELEVEL-CONSOLIDATE | `e00d79b` + `58c2794` | 闭环（文档类；R = 2、D = 1；⑦ 收窄读 `RE-REVIEW: PASS`；S-G6 门级侧成立；run `44211368890` + `44213070006`） |
| v1.70 | P81 DIRECTIVE-MODEL-UPGRADE | `45590e8` + `fd4d8fb` + `9ca6576` | 闭环（治理片；⑥ `MAI Code 2 Flash`、⑦ `GPT-6.2 Sol`；SELFTEST 737 → 740；R = 1、D = 2；run `44281812336` + `44284200392` + `44392113028`） |
| v1.71 | P82 TMP-DISCIPLINE-OUT-OF-REPO | `0264bcd` + `adb8cb9` + `1015430` + `9d83089` + `9fd8cd6` | 闭环（治理片；§5.1 新增仓库外自愈子款；OB-139 翻 `已处置`；**准则升 v1.71**；R = 2、D = 3；五提交 CI 全 success） |
| v1.71 | P79 S2-PRE-INDEPENDENT-SECURITY-REVIEW | `a464a44` + `1b7f9c6` | 闭环（评估类；三面皆 `FINDINGS`，F1–F8 移交修复片；ADR-047 翻 `COMPENSATED`；R = 2、D = 1；run `44585713851` + `44589887023`） |
| v1.71 | P83 SECURITY-FINDINGS-REMEDIATION | `ec532a4` + `c820743` + `4323503` | **部分闭合**（F2 / F5 / F7 + T9 收窄闭合；F1 / F4 部分实现；F3 / F6 / F8 顺延 P84 / P85；R = 2、D = 0；DR-15；首跑红 `44795140136` → `44801690679` 双绿 → 观察 `44805856028`） |
| v1.71 | P84 BOUNDDIR-RESIDUAL | `d597f1e` + `32bf234` + `509b01b` | **部分闭合**（T5#4 全闭合、T4 大部分闭合；残余 N13-UNC + 证据归因 Low **已由 P86 闭合**；R = 3、D = 0；DR-16 / DR-17；首跑红 `44877224368` → 修复 `44926215282` 双绿 → 观察 `44928363670`） |
| v1.71 | P86 BOUNDDIR-UNC-EQUIVALENCE | `f1ae821` + `a5ef122` + `1eb63d9` + `565fc9f` | **闭环**（N13-UNC + W10 闭合，F1 全闭合；R = 0、D = 0；DR-18；首跑 `44962802936` 双绿 → 守卫轮红 `44965434402` → 修复轮 `44967047189` 双绿 → 观察 `44969239294`） |
| v1.71 | P85 SECURITY-PROOF-SUBSYSTEM | `cc7d90f` + `6480bb1` + `18b2613` + `ef1e1f2` | **闭环**（T2 / T3 / T8a 闭合，F3 / F6 / F8 收口、**F1–F8 全闭合**；R = 8、D = 0；OB-140/141/142/143/144；首跑 `45201921016` windows 腿 2 例环境性红 → R=8 修复 `6480bb1` → `45208001981` 双腿 success） |
| v1.72 | P87 DIRECTIVE-REVIEW-MODEL-POLICY | `8b64ce3` + `2782a09` | **闭环**（准则升 **v1.72**；⑦ 四档选型矩阵 + 判级门槛共识 + 新增 §5.4；G5-b 闭集 11 枚；ADR-048；R = 0、D = 0；run `45294006169` 双腿 success + 观察 `45356014951`；Hydrogen 前置缺口已由 P97 补足、档位冲突已由 P98 修订） |
| v1.73 | P88 GATES-PERF-ASSESS | `03c45f7` + `9b44dbf` | **闭环**（工具片；判据本体与判定逻辑零改动，同输入 A/B 五对逐字节相同；SELFTEST 744/744；三作用域 0；CI 关键路径 380.3→141.8 s；R = 0、D = 0；run `45523666470` 首跑双绿 + 观察 `45524509376`） |
| v1.73 | P89 TMP-ARCHIVE-P84-P85 | `5b85f7a` + `a8eccc9` + `e15ad3d` + `9a784dc` | **闭环**（工具 / 证据片；110 件整目录归档、三包三方相等 P84 58 / P85 95 / P89 14、残余命中 16 = 白名单 16；R = 0、**D = 1**；主轮 `45584959722` 双腿 success → 回填轮 `45587252859` `Gates` 红（`G8-b` CRLF 计哈希）→ 修复轮 `45589128432` 双腿 success → 收尾轮 `45590253878` 双腿 success） |
| v1.73 | P90 GATES-CI-PERF | `ec221f5` + `9ac8f6b` | **闭环**（工具片；`Gates` 步 `--skip-base` + 新增 `Format` 步，判据本体零改动，③ A/B 剥 base 后逐字一致；SELFTEST 744/744；三作用域 0；`Gates` 步 windows 103→45 s / ubuntu 44→6 s；R = 1、D = 0；主轮 `45659843522` attempt 1 双腿 success + 观察 `45660930671`） |
| v1.74 | P91 DIRECTIVE-CI-INVOCATION-SYNC | `f963dd7` + `3232d57` | **闭环**（治理片；准则升 **v1.74**，§6.3 的 CI 调用句同步为 `--all --skip-base --scope=ci` + base 覆盖括注；OB-145 已处置；判据本体零改动；SELFTEST 744/744；三作用域 0；R = 1、D = 0；主轮 `45688549781` attempt 1 双腿 success + 观察 `45689325140`） |
| v1.75 | P92 GATES-SELFTEST-SPLIT | `785115f` + `10a1f95` | **闭环**（工具片；`selftest` 仓库根发现记忆化 150.9 → 70.1 s（2.15×）、stdout 逐字节不变；判据本体零改动；准则升 **v1.75**；SELFTEST 744/744；三作用域 0；R = 3、D = 1；主轮 `45726904763` attempt 1 双腿 success + 观察 `45727490167`） |
| v1.76 | P93 DIRECTIVE-G6-4-TRANSCRIPT-EXEMPT | `23afa2d` + `04f2c0d` + `d4ae682` | **闭环**（治理片；通道 = b（G6-4 作用域子规则：已闭合且五段按序的 `sixstage` 围栏体豁免），判定逻辑本体零改动、单源复用 G7 internals、fail-closed 三面；准则升 **v1.76**；SELFTEST 744 → 757（T133–T143）；R = 4、D = 0；主轮 `45782329377` 双腿 success + 更正 `04f2c0d` + 回填 `d4ae682`） |
| v1.77 | P94 GATES-EXEMPT | `49f1609` + `afd9fb9` | **闭环**（治理片；三件合并评估 = 豁免扩 G2+G4b / 通用登记位不做 / 白名单门槛只加文本；判据逻辑本体零改动；准则升 **v1.77**；SELFTEST 757 → 770（T144–T156）；R = 6、D = 0；主轮 `45910223000` 首跑双腿 success + 回填 `45910797198` 观察） |
| v1.77 | P95 GATES-CRITERIA-ASYNC | `238e45c` + `bea554b` | **闭环**（评估类；① 收益闸 = 不做（ctx 全同步 ⇒ 收益 ≈0）；P88 建议 4 登记「已评估、收益不成立、不实施」；判据零改动、准则不升版；R = 1、D = 0；主轮 `45939437180` 双腿 success + 回填 `45940170692` 观察） |
| v1.81 | P96 GATES-BASE-CACHE | `81a6794` + `90932ee` | **闭环**（工具片；§6.1 base 结论缓存条款；`gofmt` 恒真跑、缓存只覆盖 build / vet / test；准则 v1.78 → v1.81 同片四段；SELFTEST 770 → 806（T157–T165）；R = 12、D = 0；主轮 `46053254410` changed=17 + 回填轮 `46056837161` changed=8，双腿 success） |
| v1.82 | P97 HYDROGEN-CONTROL-PILOT | `4f3af5f` + `c30b2de` | **闭环**（docs-only 实测片；准则升 **v1.82** + OB-146；Hydrogen 对照实测 1 轮 `FINDINGS`（1 High + 2 Medium + 2 Low，184.3 credits）；P87 结论不重裁、前置缺口已补足；R = 0、D = 0；主轮 `46077231907` changed=18 + 回填轮 `46078089184` changed=4，双腿 success） |
| v1.83 | P98 DIRECTIVE-REVIEW-TIER-ALIGN | `a3fa412` + `6bb3e90` + `cf54aa2` + `edeb4e0` | **闭环**（治理片；O-2..O-4 / O-5 全处置：§5.2 档位对齐 §8.2、§7.5 单价按 operator UI 实读；准则升 **v1.83**；SELFTEST 806/806 不变；R = 0、**临时件 D = 1**；**重大偏离登记**：7 次未授权提交经用户追溯追认、不得作先例；run `46093203794` / `46093550773` / `46095600247` / `46096087094` / `46097218281` 均双腿 success） |
| v1.84 | P99 OB-TRIAGE-ASSESSMENT | `f498943` + `d5cdb55` | **闭环**（评估类；三合一 7 翻 + 16 维持 + OB-147 + OB-14 复评 3/5 不达标（双轨③合并、顺延 26 裁定语）；准则升 **v1.84**；SELFTEST 806/806 不变；R = 0、D = 0、探针 0；主轮 `46174278598` 双腿 success + 回填 `46175537103` 观察） |
| v1.85 | P100 GATES-HYGIENE | `41c4eaa` + `1ac78fb` | **闭环**（工具片；OB-105 = `--list` 摘除手工 base 行、判据本体零改动 + A/B 逐字一致 + selftest T166–T169；表格两处修复（DD 附注行转义 + 台账 DR-9 五格重拆、第 4 格置空、内容逐字保全）；G1-a 盲区三因登记于 OB-105 处置列 + 建议立片 `GATES-G1A-COLUMN-COUNT`；准则升 **v1.85**；SELFTEST 806 → 810；R = 0、§5.1 临时件 D = 0；主轮 `46198884143` changed=25 双腿 success + 回填 `46200191335` 观察） |
| v1.86 | P101 DIRECTIVE-OB53-OB135-SWEEP | `fbd7812` + `77d2693` | **闭环**（治理片三合一；auto 禁令三段式（§2.4 禁令句 + 探针 argv fail-closed + CONTRACTS 一句，host-auth 一并禁已明示）；OB-53 数值零改动收口 + OB-135 不放宽收口；OB-149 顺延第 27 次、OB-150 待议；判据本体零改动；SELFTEST 810/810 不变；R = 0、**§5.1 临时件 D = 1**；主轮 `46262629280` changed=28 双腿 success + 回填 `46265095318` 观察） |
| v1.87 | P102 STATIC-ANALYSIS-UPGRADE-ASSESSMENT | `cf4cdf4` + `c79bd11` | **闭环**（评估类三合一；OB-61 不实施 AST 升级、维持文本级 + 语义等价测试；OB-99 接受 ⑧c 记录态收口为长期方案；OB-100 不立 G9-d、维持三段处置架；三项均带复活触发；OB-151 顺延第 28 次；准则升 **v1.87**；SELFTEST 810/810 不变；R = 0、§5.1 临时件 D = 0；主轮 `46282697567` changed=18 双腿 success + 回填 `46284112806` 观察） |
| v1.88 | P103 GATES-AGENTPROBE-HYGIENE | `3be3b75` + `abf6c32` | **闭环**（工具片二合一；OB-150 探针模型来源卫生（`-Model` 显式必填 + fail-closed + 环境隔离）与 G1-a 第 2 条列数比对脚本化（T170–T179）；准则升 **v1.88**；OB-152 顺延第 29 次、DR-20 登记（观察中）；SELFTEST 810 → 820；R = 0、**§5.1 临时件 D = 1**；⑦ Sol Max 1+3 + Neon 交叉 1 整改清零；主轮 `46399673543` 双腿 success（两腿 `SELFTEST: PASS 820/820`、`changed=35`、`TOTAL_FAIL=0`）+ 回填 `46404051422` 仅观察） |
| v1.89 | P104 STRATEGIC-READINESS | `111afaf` + `751484f` | **闭环**（评估类二合一；WP1 漂移 100 条 / 36 份按 RC-1…RC-5 归因且只列方案，WP2 OB-59 首选候选（待核 N-1…N-4），WP3 次序与 D-1…D-6；准则升 **v1.89**（OB-153 顺延第 30 次）；SELFTEST 820/820 不变；R = 0、**§5.1 临时件 D = 3（终局上界）**；⑥ 4/4（OB-37 授权轮）；主轮 `46553644017` 双腿 success（两腿 `SELFTEST: PASS 820/820`、`changed=26`、`TOTAL_FAIL=0`）+ 回填 `46555532545` 仅观察） |
| v1.90 | P105 LEDGER-COLUMN-DRIFT-FIX | `a9bea93` + `2184583` | **闭环**（docs-only 修形片；活文档 85 条 / 27 份清零（RC-1 分隔行 8 + 连带 48 零改动、RC-2 8、RC-3 26、RC-4 2、RC-5 1），重扫残留 15 条全为冻结件、活文档 0；F-6 / F-8 如实登记；准则升 **v1.90**（OB-154 顺延第 31 次）；SELFTEST 820/820 不变；R = 1、§5.1 临时件 D = 1；主轮 `46608115892` 双腿 success（两腿 `SELFTEST: PASS 820/820`、`changed=36`、`TOTAL_FAIL=0`）+ 回填 `2184583` 仅观察） |
| v1.91 | P106 S2-ENFORCEMENT-PREVALIDATION | `c2dda35` + `a8240e0` | **闭环**（评估类 docs-only；六项前置 ① `blocked`·H-1 / ② `pass` / ③ `pass` / ④ `pass` / ⑤ `blocked`·H-3 / ⑥ `blocked + note`；OB-59 三方向推荐 C 落点 + A 交接、B 排除（只设计不实施）；准则升 **v1.91**（OB-155 顺延第 32 次）；SELFTEST 820/820 不变；R = 0、§5.1 临时件 D = 0；主轮 `46688760759` 双腿 success（两腿 `SELFTEST: PASS 820/820`、`changed=17`、`TOTAL_FAIL=0`）+ 回填 `46690018234` 仅观察） |
| v1.92 | P107 OB59-A-REPORT-INJECTION | `aa41791` + `d461ced` + `3a65397` | **闭环**（实现片 `[PILOT]`；特殊形态 = 试点测量无效裁定；A 实现 = Run 编排恒定写 0 字节子报告（`O_EXCL` 不截断、写失败留缺失 fail-closed；A-pos 红转绿 + A-neg1/A-neg2；消费侧与 harness 四读者零改动；契约覆盖核查判不须动 `CONTRACTS`）；准则升 **v1.92**（OB-59 翻「已处置」+ OB-14 收尾判定改写）；R = 3（①②③ 主控承接，如实登记）、§5.1 临时件 D = 0；⑤ 2/2（r1 `PASS WITH FIXES` 1 Low → r2 `RE-REVIEW: PASS`）、⑥ 1/3（`PASS`）、⑦ 1/3（`FINAL REVIEW: PASS` 0 发现）、GLM 0、探针 0；主轮 `46753997658` 双腿 success（两腿 `SELFTEST: PASS 820/820`、`changed=25`、`TOTAL_FAIL=0`）+ 回填 `46755320895` 仅观察 + 微修轮 `46756799941` 双腿 success；试点测量无效、顺延第 33 次 OB-156） |
| v1.93 | P108 S2-ENFORCEMENT-HOOKUP | `42709cb` + `bfb6e31` | **闭环**（评估 / 准备类 docs-only；三件产出（装配准备 / S-G8 验证准备清单 / S2 路线图细化，只设计不执行、探针 0）；ADR-049（S2 启动裁定）+ ADR-050（⑤ 单点收窄读额度例外，含编排失误登记，不得作先例）；准则升 **v1.93**（OB-156 顺延第 33 次 + ADR 指针句）；SELFTEST 820/820 不变；R = 0、§5.1 临时件 D = 0；⑤ 1+1+1（收窄读经 ADR-050 授权）、⑥ 2/2（`FINDINGS` → `PASS`）、⑦ 2/3（`PASS WITH FIXES` → `RE-REVIEW: PASS`）、GLM 0、探针 0；主轮 `47021167354` 双腿 success（两腿 `SELFTEST: PASS 820/820`、`changed=15`、`TOTAL_FAIL=0`）+ 回填 `47021955422` 仅观察（`changed=4`）） |
| v1.93 | P109 S2-ENFORCEMENT-ASSEMBLY | `97ebc52` + `be287b5` | **闭环**（行为变更实现 `[PILOT]`；argv 注入 + enforcement 矩阵按侧双向对账（先于 `requireProbePermit`）+ run 侧 `FrozenSpawn` 全量 + KL-1 如实登记 + KL-4 进程级并发测试 + `--` 终止符语义 + 零契约改动；**试点通过**（双轨①，自捕获率 8/8、五项全达标）；R = 0、§5.1 临时件 D = 0；⑤ 2/2、⑥ 2/3、⑦ 2/3 无 Medium+ 遗留；GLM 0、探针 0；主轮 `47087628802` 双腿 success（两腿 `SELFTEST: PASS 820/820`、`changed=21`、`TOTAL_FAIL=0`）+ 回填 `47088996909` 仅观察） |
| v1.94 | P110 PILOT-PASS-RECORD | `97fdb69` + `88fe5b6` | **闭环**（治理记录片 docs-only；四落点（§0.2 试点通过注记 + §0.3 变更日志行 + §12.2 双轨① 独立记录句 + §12.4 的 OB-14 处置列行尾追加注记）+ ADR-051（决策记录、照录硬边界句「试点通过不代表 S2 其余门禁（S-G8 等）通过」）；准则 v1.93 → **v1.94**（MINOR、零规则语义变更、零判据改动）；SELFTEST 820/820 不变；R = 0、§5.1 临时件 D = 0；①③⑤⑥⑦ 全一次通过（⑦ 0/0/0）、额度未超限；主轮 `47155521427` 双腿 success（两腿 `SELFTEST: PASS 820/820`、`changed=18`、`TOTAL_FAIL=0`）+ 回填 `47156380443` 仅观察） |
| v1.95 | P111 S2-ARGV-EVIDENCE | `cb78927` + `131ebf1` + `ff309ae` | **闭环**（协议先行 + 实现一体 `[SLICE]`，M 档高风险 · 触协议语义；契约四处改写（CN `:230`/`:251`、EN `:224`/`:245`）+ 新域 `proofrail:agent-runner-launch-argv:1` + run 侧六字段（指针 presence、递归 null 扫描、非法 UTF-8 拒绝、计数上界 `0..2^53-1`）+ 有效 argv 单点派生 + 全链错误面脱敏；准则 v1.94 → **v1.95**（OB-157：⑦ 第 5 读收窄授权，同类第 3 例达 §1.7.4 ⑤ 阈值 ⇒ 另立 §7.5 修订片义务）；DR-21（新测试名首跑红，§6.4 与 DR 处置口径边界①）；SELFTEST 820/820 不变；R = 0、§5.1 临时件 D = 0；③ FAIL 1 为方案书锚点错标（已更正）；⑤ 2/2、⑥ 3/3、⑦ 5 读（6→4→2→2→收窄 PASS）、Neon 交叉 2 读（第 2 读后整改经用户裁定豁免第 3 读，不得作先例）、⑧b 主控承担（已登记偏离）；主轮 `47349349524`（windows 腿 success、ubuntu 腿红 ⇒ DR-21）→ 修复 `131ebf1`（run `47370542581` 双腿 success，两腿 `SELFTEST: PASS 820/820`、`changed=5`、`TOTAL_FAIL=0`）→ 回填 `ff309ae`（run `47372033242` 双腿 success、仅观察，`changed=4`）） |
| v1.95 | P112 S2-SG8-VALIDATION | `151eacf` + `e34edf6` | **收口**（验证/执行 `[SLICE]`，M 档中高风险 · 真实候选/机器状态/计量；方向 2 裁定口径 = S-G8 在 Windows S1 同身份主机结构性 blocked、fail-closed 为预期设计（P85 T2/F01，SECURITY.md 信任边界）；门表零改动、解锁入口 = S2 enforcement 真实接入；七项口径终态 = C1-r2 通过（available、requestsUsed=1、付费 1/8、premium 1/190）+ C2 不可执行（R-1）+ C3–C8 结构性未执行（0 permit）；SELFTEST 820/820 不变；R = 0、**D = 1（② 载体偏离 §13.3.18，非临时件）**；③ F-1/F-2 勘误→② 整改；⑤ r1 PASS+r2 终验、⑥ 三读 r3 PASS、盲审 Codex 常规档 1 次 PASS（§7.7 必抽）、⑦ Sol Max 1+3 + Neon Extra High 交叉 r1-r3 双腿同环（Neon r3 抓出 M-7 修复）；勘误件 07-c7-a6 + anomalies/index（§13.1.20）；主轮 `151eacf`（46 件 docs-only；run `47556573175` 双腿 success，两腿 `SELFTEST: PASS 820/820`、`TOTAL_FAIL=0`）→ 回填 `e34edf6`（run `47557664610` 双腿 success、仅观察）） |
| v1.95 | P113 FIX-AGENT-CLI-EXEC-BOUND | `dac8a33` + `4f8a5c6` | **闭环**（修复/实现 `[SLICE]`，M 档中高风险 · 安全语义 executable binding 守卫/机器状态；绑定上限 64→256 MiB（探针侧导出 `CopilotCLIExecutableMaxBytes` + 守卫侧 `managedExecutableMaxBytes`），fail-closed 保留、契约零改动；两包回归（cap±1 两向 + 恰处边界 + 字面量哨兵）；SELFTEST 820/820 不变；R = 0、§5.1 临时件 D = 0；③ 7 项 PASS、⑤ 1 读 PASS、⑥ 3 读（r3 合规重发 PASS）、⑦ Sol 四读 + Neon 授权例外 +1 `CROSS-CHECK: PASS`（M3.2 用户裁定闭合；Neon 例外 OB 编号补登挂 §7.5 修订片，同类第 4 例）；主轮 `47497447057` 双腿 success（两腿 `SELFTEST: PASS 820/820`、`changed=67`、`TOTAL_FAIL=0`）→ 回填 `47498032051` 双腿 success、仅观察（`changed=4`）） |
| v1.95 | P114 S2-STARTUP-RULING | `5bd493e` + `54ec8e0` | **闭环**（评估 / 规划 docs-only `[SLICE]`，M 档低风险 · 不触代码 / 机器状态 / 协议；停点 1 裁定 a–e 整批采纳 + BYOK secret 腿先行 = A 为主（A1 专用本地账户优先、A2 备选）+ B1 承担 host-auth 腿与加固层 + C 仅 Linux 对照验证宿主；S-G8 解锁断言 `S-G8-unlockable := P1 ∧ P2 ∧ P3` + 四反例；五子片路线图 1 S2-MANAGED-IDENTITY → 2 S2-ACL-PROVISION → 3 S2-IDENTITY-EVIDENCE → 4 S2-SG8-REVALIDATION → 5 S2-PRE-REASSESSMENT；SELFTEST 820/820 不变；R = 0、§5.1 临时件 D = 0；⑤ 1+1（r1 `PASS WITH FIXES` 1 Medium 锚点漂移 → r2 `RE-PREVIEW: PASS`）、⑥ 跳过经 ⑦ 确认、⑦ 常规档 1+1（r1 `PASS WITH FIXES` 1 Low → r2 `RE-REVIEW: PASS`），0 Medium+；锚点校准四件（`runtime_agent.go:1488`→`:1502/:1505`、`CONTRACTS:229`→`:228`、`observeDomain :775`→`:768`、拒绝链 `:326`→`:325-:327`）；主轮 `48040465765` 双腿 success（两腿 `SELFTEST: PASS 820/820`、`changed=16`、`TOTAL_FAIL=0`）→ 回填 `54ec8e0`（run `48041417728` 双腿 success、仅观察）） |
| v1.95 | P115 S2-MANAGED-IDENTITY | `b05167f` + `c866ad7` | **闭环**（实现 / 行为变更 `[SLICE]`，M 档中高风险 · 安全语义 guard / 机器状态 / 底层 spawn 与句柄传递；受管身份机制落地：`IdentityKind` 闭集 current/dedicated/restricted/appcontainer + `ProcessSpec.Identity` 嵌套零值 current、CreateProcessAsUserW 受管令牌派生（Job 锚 / 挂起纪律不变）、观测 = 真实令牌 impersonate 逐项探测（专用 goroutine + LockOSThread、revert 失败不解锁、级别降级拒绝、令牌绑定校验）；生产装配仍以 current 调用 ⇒ 不解锁 S-G1 / S-G8（ADR-044 (c)）；A1 提升双绿（dedicated 成功面 + 守恒反例；首轮 1326 → 夹具 NetUserAdd 修复 + 批登录失败 FAIL 闸）；B1 非提升全链实跑；③ 1+1+复测、⑤ 1+1+1（额度例外第 2 例）、⑥ 3/3、盲审 1、⑦ Sol 1+3+1（额度例外第 5 例）+ Neon 交叉 1、GLM 3；两笔额度例外已登记报告对并挂账 §7.5 修订片输入；t025 双 BOM 仅登记；SELFTEST 820/820 不变；R = 0、§5.1 临时件 D = 0；主轮 `48168826657` 双腿 success（两腿 `SELFTEST: PASS 820/820`、`changed=50`、`TOTAL_FAIL=0`；包级 ok ubuntu Test adapters/console/guard + Race 三包、windows Test 三包）→ 回填 `48169657045` 双腿 success、仅观察） |
| v1.95 | P116 S2-ACL-PROVISION | —（资产随 `8c915e3` 入库；本片无自身主提交） | **⛔ 终止**（供给 / 工具 `[SLICE]`，中高风险 · ACL 安全语义 / 机器状态；⑥ / ⑦ 六读硬上限终止、未进 ⑧a；根因链 = 1326 夹具（net.exe 管道 + 批登录失败）→ `icacls /grant` 对同 SID 显式 deny 的合并改写（`0xD0146`→`0xC0040` / `0xD0116`→`0xC0000`）→ revert 零差异逐层定案；资产经 P117 / P118 收束入库；证据包 `docs/validation/evidence/P116-S2-ACL-PROVISION/` 17 件由 P118 ⑩ 后补归档；③ / ⑧ 实为主控自执行（§五 a 更正注记）） |
| v1.95 | P117 P116-FIX-SUMMARY-HYGIENE | —（修复并入 `8c915e3`） | **⛔ 终止 + 🔁 收束**（修复 / 小修 `[SLICE]`；拒写分支结构化摘要兜底 + marker 读取保护 + 计数 `-Force`；⑦ 末轮报红后经 **OB-37** 裁定突破硬上限完成收束、记录保留且不得作先例；审计形态 Medium 以 **Path-2**（固化 hunk + SHA256）闭合；③ / ⑧ 实为主控自执行） |
| v1.95 | P118 P117-FIX-REVERT-RESTORAL | `8c915e3` + `fa0c9a9` | **✅ 闭环**（修复 / 小修 `[SLICE]`，中风险；判定改「存在性 + DACL 存在性对等（`RawSecurityDescriptor.DiscretionaryAcl`）+ 显式 DACL（含 `P` / `D:`）」，完整描述符差异降级 `rawDiffLines`、空白 / 非法 SDDL throw；1 词 fail-closed（`IsNullOrWhiteSpace`）未经 ⑥ 复扫、由 ⑦ 覆盖；第四次提升双绿 Leg S / N `explicitMismatches=0`、`restoral: zero-difference`、残留 0；P116 证据包补归档；R = 0、D = 1（D-2）；主提交 `8c915e3`（69 件，run `48471583481` 双腿 success）→ 回填 `fa0c9a9`（run `48472651173` 仅观察）；③ / ⑧ 实为主控自执行） |

> **§三 的 D 口径**（同 v61）：本表「D = n」为临时件纪律违规计数的简写（§5.1）；P98 的 **D = 1** 为 ⑧c 后 `build-pack-step0.js` 被编辑器缓冲二次落盘残留（已按用户裁定精确清理）；P97 的 D-1 与 P100 的 D-1~D-5 属报告「偏离表」序列，不回填本表；P101 的 **D = 1** 为 ⑧a 角色把检查脚本落在系统 TEMP（仓库外），按用户 2026-11-29 裁定以自愈档接受；P102 的 **D = 0**；P103 的 **D = 1** 为 ⑩ 前终验时门禁输出重定向文件误落仓库根（即清并 TEMP 复跑全绿，如实登记）；**P104 的 D = 3** 为终局上界（§5.1 累计达 3；三件均自愈档、用户裁定仅登记，见报告 §8）；**P105 的 D = 1** 为执行角色把 `git status` 捕获件写到 `tmp/` 根（已删并回读）；**P106 的 D = 0**（无临时件偏离）；**P107 的 D = 0**（无临时件偏离）；**P108 的 D = 0**（无临时件偏离；⑤ 额度越界单列，不进本表）；**P109 的 D = 0**（无临时件偏离）；**P110 的 D = 0**（无临时件偏离）；**P111 的 D = 0**（无临时件偏离）；**P112 的 D = 1 为 ② 载体偏离（§13.3.18，非临时件纪律；由二次 BLOCKED 裁定登记并续计）**；**P113 的 D = 0**（无临时件偏离）；**P114 的 D = 0**（无临时件偏离；锚点漂移以校准值登记、不计 D）；**P115 的 D = 0**（无临时件偏离）。**D 计数与 §9.2 的 R 计数是两个独立序列**；**P116 / P117 无自身主提交（资产随 P118 主提交入库）**；**P118 的 D = 1 为审查覆盖偏离 D-2（1 词修法未经 ⑥ 复扫、由 ⑦ 覆盖；非临时件纪律）**。

---

## §四 执行队列

### 层 0 前置梳理（✅ 已出队；本版无新增）

- P5 / P6 已由 P57 收口；层 0 全部出队，无残留。

### 层 1 主线硬门

- 8–12 项：全部 ✅ 已出队（详见 v57 / v58 §四；如需追溯，从 v57 §四 的引用链逐层回溯）。
- **`T027-B`（防御性重构期）= 完成（部分不适用）**：C1–C7 / N1–N4 / R-1 / R-2 / R-3 全部处理完毕（R-3 = (A)，P108 已按 ADR-049 转评估推进）。**主线全部出队**。
- **`S1 Exit 收口`（门级侧完成；安全整改 F1–F8 全部收口）**：P76 出收口路线图；P77 闭合 S-G4；P78 闭合 S-G3；P80 判定 S-G6 门级侧成立；独立安全评审由 P79 补评完成、P83 / P84 / P86 / P85 完成 F1–F8 修复。八门状态按下表（P87 / P88 / P89 / P96 / P97 / P98 / P99 / P100 / P101 / P102 / P103 / P104 / P105 / P106 / P107 / P108 / P109 / P110 / P111 / P112 / P113 / P114 / P115 / P116 / P117 / P118 未改门表）：

| 门 | 判据 | 状态 | 依据 |
|---|---|---|---|
| S-G1 | CLI 可真实启动经准入的 AI 候选并计费 | **不通过**（Q2=(a) 判据字面） | P76 §4；ADR-046 |
| S-G2 | `supervised-black-box` 实现完成且 AT-24 判定成立 | **通过**（T028 `COMPLETED` + AT-24 条件闭合） | P76 §4；`0f80c1e`；ADR-046 |
| S-G3 | 最终 ZIP 绑定发行记录并复验 | **通过**（P78 闭环） | P78 报告 §5 / §7 |
| S-G4 | ADR-010 获产品所有者批准 | **通过**（2026-11-16 用户批准；P77 闭环） | P77 报告 §5 |
| S-G5 | 产品所有者作出批准 | **发行部分已批准（第一步）** | ADR-046 Q10=(C)；P76 §12 |
| S-G6 | 依赖字段满足且四道剩余门闭合 | **门级侧成立**（P80 合并判定） | P80 报告 §5 / §6 |
| S-G7 | 全 AT 通过且 T018 完成且 §14 全 exit | 不可达（合成门） | `s1-exit.md:52` / `:56`–`:58` / `:60` |
| S-G8 | 受监督路径可在真实 CLI 与真实候选下端到端运行 | blocked 至真实端到端（P109 已装配；P112 验证片按方向 2 收口 = Windows S1 同身份主机结构性 blocked，解锁入口 = S2 enforcement 真实接入） | P75 A2 / ADR-045；P76 §6；P108 未改；P109 已装配；P110 / P111 未改；P112 方向 2 收口 |

**下一项 = §7.5 修订片（治理队列第一优先；用户 2026-12-10 已裁）；再后 = S2 实现子片 3 `S2-IDENTITY-EVIDENCE`（待修订片后点名）**

- 层 1 / 层 2 均已出队；P116 / P117 / P118 三片已收束（P116 ⛔ 终止、P117 ⛔ + 🔁 收束、P118 ✅ 闭环）；层 3 本版为空集照录；本版不推进任何项。
- **新增治理义务**：**§7.5 修订片**（OB-157 触发，同类第 3 例达 §1.7.4 ⑤ 阈值；含 P113 遗留的 Neon 例外 OB 补登，同类第 4 例；P115–P118 同类额度例外已计入该片输入；并新增三项输入：⑩ 派单表必附、③ 强制派单判据落地、子代理结果正文落盘义务，见 §二附段 A 的 d）；**该片已由用户裁定为下一项（治理队列第一优先）**，文本由用户起草，本快照不预置。
- 重新排队的入口：唯一入口 = S2 enforcement 真实接入 ⇒ S2 前重评（S-G1 / S-G8）解锁；或由用户点名新的切片。
- **启动裁定片已完成**：`S2-STARTUP-RULING`（P114）已闭环（三方向选型 + S-G8 解锁断言 + 五子片路线图）；**S2 实现子片 1 / 2 已收束**：`S2-MANAGED-IDENTITY`（P115）CLOSED、`S2-ACL-PROVISION`（P116，资产经 P117 / P118 收束入库）已交付；S-G8 状态保持 blocked、门表零改动。

- 再后 = S2 前重评（S-G1 / S-G8）（T027 主线下一站，待 S2 enforcement 真实接入后解锁）：
  - 前置 = S2 enforcement 真实接入（方向 1 已由 P114 定选型：A 为主（A1 优先）+ B1 + C 对照；S2 实现子片 1 / 2 已收束、子片 3 `S2-IDENTITY-EVIDENCE` 待 §7.5 修订片后点名）；独立安全评审前置已由 P79 履行、P83 / P84 / P86 / P85 完成 F1–F8 修复 ⇒ ADR-047 回退条款不再阻断；S2 启动裁定已由 ADR-049 登记；
  - `S-G8` 保持 blocked 至真实端到端（P73 A2 / P75 A2 / ADR-044 / ADR-045 / ADR-049；P109 已装配；P112 验证片按方向 2 收口）；`s1-exit{,_EN}.md` 门表零改动。

- **S2 后重评项**：**S-G5 第二步（S1 Exit 整体批准）+ S-G7**，按 P80 报告 §7 的顺序推进。

### 层 2 常规治理

- **P72 / P73 / P74 / P75 / P76 / P77 / P78 / P80 / P81 / P82 / P79 / P83 / P84 / P86 / P85 / P87 / P88 / P89 / P90 / P91 / P92 / P93 / P94 / P95 / P96 / P97 / P98 / P99 / **P100** / **P101** / **P102** / **P103** / **P104** / **P105** / **P106** / **P107** / **P108** / **P109** / **P110** / **P111** / **P112** / **P113** / **P114** / **P115** / **P116** / **P117** / **P118** ✅ 已出队（层 2 **全部清空**）。
- 各片完整 §1.2 字段定义见 `docs/t027/REMAINING_SLICES{,_EN}.md` 对应段。

### 层 3 低优先级备选

| 字段 | 内容 |
|---|---|
| 标识 | `OB-50` / `OB-147`（spawnGit，观察中） / `ci 冻结成本` / `%TEMP% 历史遗留 22 件`（本版空集：`OB-59` 已出登记位） |
| 当前状态（逐项核实） | OB-50 = **已处置**（§12.4，v1.41）；`spawnGit` = **已立 OB-147**（观察中，P99；出处 = P27 报告 §5 第 5 条与 §7.3），出登记位；ci 冻结成本 = 已由 P90 处置；`%TEMP%` 历史遗留 = OB-98 已处置、OB-99 / OB-100 已由 P102 裁决（接受 ⑧c 记录态收口 / 维持三段处置架）；`OB-145` 已由 P91 处置（v1.74）；`GATES-SELFTEST-SPLIT` / `GATES-EXEMPT` / `GATES-CRITERIA-ASYNC` / `GATES-BASE-CACHE` 均已闭环出层；`GATES-G1A-COLUMN-COUNT` = **已由 P103 消费**（v1.88）出登记位；**P105 消费**：`LEDGER-COLUMN-DRIFT-FIX` 已由 P105 修形清零（v1.90）出登记位；**P106 消费**：`OB-59 [PILOT]` 的契约侧方案已产出并出层；**P107 消费**：OB-59 的 A 方向实施已落地（v1.92）出登记位；**P111 未新增层 3 条目**；**P114 未新增层 3 条目**；**P115 未新增层 3 条目**；**P116 / P117 / P118 未新增层 3 条目** |
| 内含 | 逐项见 §12.4 对应行；`GATES-PERF-ASSESS`（P88，v1.73）与 `GATES-CI-PERF`（P90）均已闭环出层；性能候选见下表；`GATES-G1A-COLUMN-COUNT` = 已由 P103 落地为 `g1a.js` 第 2 条（v1.88）；`LEDGER-COLUMN-DRIFT-FIX` 已由 P105 清零（报告对 `docs/validation/ledger-column-drift-fix{,_EN}.md`）；`OB-59` 的契约侧方案与 A 方向实施分别由 P106 / P107 完成。 |
| 依赖 | 长期挂起仅针对未处置项，均无明确触发；spawnGit 已转 OB-147 观察中；`GATES-G1A-COLUMN-COUNT` 已出登记位（P103 消费）；`LEDGER-COLUMN-DRIFT-FIX` 已出登记位（P105 消费）；`OB-59` 已出登记位（P106 / P107 消费） |
| 规模 | 不等（含 S 到 M-L） |
| ⑦ 额度 | 无 |
| 边界 | 本版不推进任何挂起项，登记位保持；性能候选为空集，无立项面 |
| 起跑条件 | 须用户显式点名。 |

**性能候选（风险升序；本版为空集）**：

| 标识 | 一句话范围 | 与既有项的关系 / 前提 |
|---|---|---|
| 无 | `GATES-BASE-CACHE` 已由 P96 闭环（v1.81）出层；本版无记录态性能候选 | 后续若新增，仍须先立准则条款 |

**队列纪律**：层边界与编号纪律同 v60；本片不升版。

---

## §五 观察项

- 观察中（**6**）：`OB-7 / 10 / 33 / 107 / 111 / 147`。
- 待议（**3**）：`OB-19 / 21 / 75`。
- 待办（1）：`OB-69`。非终态合计 **10**（6 + 3 + 1），与本版实况复核一致。
- **DR 登记**：DR max = **21**（P111 登记 DR-21，观察中；DR-20 系 P103 登记）。三片未新增 DR 号。
- **O-1（P96 留痕位，仅记录）**：P96 额度外两轮收窄复审未按 §1.7.4 ② 入 §12.4 独立留痕（`freedom-list` / 台账有、§12.4 无）；用户 2026-11-28 裁定**不追改历史、仅记录**。
- **性能候选层 3 登记（本版照录空集）**：`GATES-BASE-CACHE` 已由 P96 闭环出层（v1.81）；`GATES-CRITERIA-ASYNC` 已由 P95 闭环出层（评估不实施）；`GATES-SELFTEST-SPLIT` 已由 P92 闭环出层；`GATES-CI-PERF` 已由 P90 闭环出层；`GATES-EXEMPT` 已由 P94 闭环出层。
- 机械读数：§12.4 最大 OB = **157**；ADR max = **51**；DR max = **21**；试点顺延独立登记位 = 第 33 次（OB-156，序列已由 P109 试点通过终结、登记位保持）。

**本版新增登记（派单表补报衍生；用户 2026-12-10 裁定，逐字照录）**：

- **a. 更正注记（§13.3.14 事实错误口径）**：

  > P116 / P117 / P118 三片台账「额度口径披露」的 ③ / ⑧ 行与事实不符：③（`prfrail-tester`）与 ⑧（`prfrail-documenter`）三片均零派单，相关工件由主控自执行。
  >
  > 机械读数（transcript `runSubagent` 的 `arguments.agentName` 字面量计数）：P116 ②=0 / ③=0 / ⑧=0；P117 ②=1 / ③=0 / ⑧=0；P118 ②=0 / ③=0 / ⑧=0（P117 的 ② = `prfrail-implementer` ×1，是唯一一处产品层派单）。
  >
  > 判据：③ = §13.1.9「角色载体不可替代」（例外仅限「纯证据补证 / 抓日志类切片 + 用户同轮明示」，三片均不属该类）；⑧ = §12.4 OB-96（该条自带「再见 ②③⑧ 零派单 ⇒ 重新激活该候选」，P116 / P118 两片均为三零 ⇒ 重启条件成立，`GATES-FLOW` 候选由「不必立」回到候选）。

- **b. 观察项（照录）**：P116 于 ⑦ 第六读硬上限终止、未进 ⑧a，其 ⑤/⑥/⑦/盲审共 **15 条**派单记录（line 772/1084/1293、1366/1486/1619、1713、1856/2061/2287/2443/2618/2724/2830/2926）**无任何回执归档**，结论列全部「未机械校验」；仅可用台账完成记录口径（⑤ 三读、⑥ 三读 +1、盲审 1 次 High 已修、Neon 交叉 1 次 H 全并入、⑦ r1–r4 + 收窄第五读 + 第六读终止、残留 1 Medium + 1 Low）。
- **c. 照录事实**：P118 ① 出现**同名重复派单 ×2**（line 5826 / 5885，均 `success`）后接 `retry`（line 5987）；`quick-verifier`（line 7281，`GPT-5.3-Codex`，`P118第二读剩余机械核验`）**无归档回执**。

- **本版更新**：三片未新增非终态项（观察中 6 / 待议 3 / 待办 1 照录）；本版新增登记仅为上表 a–c（事实订正与观察项，不新立编号）；观测级 flake 照录（P118 期间无新增 flake；CI 两轮均首跑双腿 success）；**⑧c 清理不全登记**：P118 ⑧c 后编辑器缓冲把 `tmp/P118-…/04-reviews/06-scan-r2.md` 二次落盘，⑩ 前二次回读清理并断言 `tmp` 顶层两件（如实登记、不得作先例）。
- **本版移除**：无。

---

## §六 待用户裁定

- **本表当前为空**（P118 已闭环，未留待裁定项）。
- **下一裁定项（预判）**：S2 实现子片 3 `S2-IDENTITY-EVIDENCE` 起跑点名（**§7.5 修订片已由用户裁定为下一项**，见 §四，不再列为待裁定）。

---

## §七 / §八 / §九 指针节

同 v60 结构：§七 起跑与步骤 0 通则 → 准则 §13.1；§八 跨片协作纪律 → §13.2；§九 清单元规则与门禁坑 → §13.3 / §13.4。**规则实体已迁入准则 §13，本快照不复制**。

---

## §十 给新会话的一句话开场

> 以下是我的项目状态快照（v99），请先核第一节 7 个锚点，相符则按第四节队列继续，不符以仓库实况为准。

> 【粘贴本清单全文 v99】

> 【补充文档】`REMAINING_SLICES{,_EN}.md`（P116 / P117 / P118 完成与终止记录；下一项 = §7.5 修订片）、`DELIVERY_DIRECTIVE.md`（**v1.95**）、`p117-fix-revert-restoral{,_EN}.md`（P118 报告对）、`docs/validation/evidence/P118-P117-FIX-REVERT-RESTORAL/`（P118 证据包）、`docs/validation/evidence/P116-S2-ACL-PROVISION/`（P116 补归档证据包）、`ADR_REGISTER{,_EN}.md`（**ADR-051**）、`DOCUMENTATION_PLAN{,_EN}.md`（交接入口指针已指 v99）、`CHECKLIST_v98{,_EN}.md`（已冻结，被 v99 替代）。

> 当前：P118 闭环（revert 零差异定案并修复：判定改「存在性 + DACL 存在性对等 + 显式 DACL 含 `P` / `D:`」，完整描述符差异降级 `rawDiffLines`，空白 / 非法 SDDL throw；第四次提升双绿 Leg S / N `explicitMismatches=0`；主提交 `8c915e3`（69 件）→ 回填 `fa0c9a9`，两轮 run `48471583481` / `48472651173` 双腿 success、两腿 `SELFTEST 820/820` 且 `TOTAL_FAIL=0`）；三片派单表补报已出具（40 条 `runSubagent`：P116 16 / P117 12 / P118 12），四项登记入 §五 a–c 与附段 A d；下一步 = **§7.5 修订片（治理队列第一优先，用户已裁）**，再后 = S2 实现子片 3 `S2-IDENTITY-EVIDENCE`；层 3 本版空集。

---

## §十一 当前状态一句话

P118 **闭环**（主提交 `8c915e3` → 回填 `fa0c9a9` 已推 origin；两轮 run `48471583481` / `48472651173` 双腿 success 且两腿 `SELFTEST 820/820`、`TOTAL_FAIL=0`、包级 `ok internal/adapters` 两腿齐全；revert 判定改「存在性 + DACL 存在性对等 + 显式 DACL（含 `P` / `D:`）」，第四次提升双绿 Leg S / N `explicitMismatches=0`、残留 0；R = 0、D = 1）；P116 ⛔ 终止（六读硬上限；资产经 P117 / P118 收束入库、证据包 17 件补归档）、P117 ⛔ 终止 + 🔁 收束（OB-37 记录保留、不得作先例）；**准则 v1.95 不变**；ADR max 51；OB max 157；DR max 21；下一步 = **§7.5 修订片（治理队列第一优先）+ 再后 S2 实现子片 3 `S2-IDENTITY-EVIDENCE`**；层 3 本版空集；S-G1 / S-G8 待 S2 enforcement 真实接入后解锁重评。
