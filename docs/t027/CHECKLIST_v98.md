# 任务执行清单（跟会话快照 v98 · P115 闭环后）

生成时点：2026-12-09。HEAD = `c866ad7`；准则 = v1.95（本快照不改）；P115 主提交 `b05167f`（run `48168826657` 双腿 success）→ 回填 `c866ad7`（run `48169657045` 双腿 success、仅观察）。

**替代关系**：本版替代 v97（`docs/t027/CHECKLIST_v97{,_EN}.md` 冻结，不追改）。

**结构说明**：同 v84（§一 锚点 → §二 事实包 → §三 已完成切片 → §四 执行队列 → §五 观察项 → §六 待裁定 → §七 / §八 / §九 指针节 → §十 开场 → §十一 一句话状态）；§七–§九 的规则实体已迁入准则 §13，本快照不复制规则本体。

**本版修订（相对 v97）**：

- ① §一 锚点换代：HEAD `c866ad7`；准则 **v1.95**（本快照不改）；SELFTEST **820/820**（不变）；滚动窗口挤出 v95、纳入 v96 / v97 / v98，v96（243）照录、v97（236）由本版复核，v98 自身行数留 v99 复核。
- ② §二 换成单事实包：P115 `S2-MANAGED-IDENTITY` **CLOSED**（受管身份机制落地：IdentityKind 闭集 current/dedicated/restricted/appcontainer + ProcessSpec.Identity 嵌套零值 = current、CreateProcessAsUserW 受管令牌派生 + Job 纪律不变、观测 = 真实令牌 impersonate 逐项探测、生产装配仍以 current 调用 ⇒ 本片不解锁 S-G1/S-G8；A1 提升双绿（dedicated 成功面 + 守恒反例；夹具 NetUserAdd 修复 + 批登录失败 FAIL 闸）；B1 非提升全链实跑；两笔额度例外授权（⑤ 第 2 例、⑦ 第 5 例，挂账 §7.5 修订片输入，不得作先例）；t025 双 BOM 按裁定仅登记；R = 0、D = 0、探针 0；主提交 `b05167f`（50 件，run `48168826657`）→ 回填 `c866ad7`（run `48169657045` 仅观察））。
- ③ §三 追加 P115 一行（沿用 v97 五十一行 = 共五十二行）。
- ④ §四 队列更新：P115 出队（闭环）；**下一项 = S2 实现子片 2 `S2-ACL-PROVISION`（待用户点名起跑）**；治理队列 = §7.5 修订片（不变）；S-G1 / S-G8 保持 blocked；层 3 本版空集照录。
- ⑤ §五 观察项：观察中 6 / 待议 3 / 待办 1 照录；P115 无新增非终态项；机械读数 ADR max 51 / OB max 157 / DR max 21 / 顺延 33。
- ⑥ §六 待裁定：`S2-ACL-PROVISION` 起跑点名；§7.5 修订片排期（照录）。
- ⑦ 附段 A：**销项 0 + 新增 0**；P111 / P113 两项义务照录（§7.5 修订 + Neon 例外 OB 补登），P115 两笔额度例外（⑤ 第 2 例、⑦ 第 5 例）已计入该片输入。
- ⑧ §十 / §十一 同步换代，`DOCUMENTATION_PLAN{,_EN}` 指针改指 v98。

## §一 当前锚点（开场先核这 7 个数）

**滚动窗口口径 = 最近 3 版（v96 / v97 / v98）**；v95 已挤出（同 v52 挤出规则）。

| 项 | 值 | 核对命令 |
|---|---|---|
| HEAD | `c866ad7` | `git rev-parse --short HEAD` |
| origin/main | `c866ad7` | `git rev-parse --short origin/main` |
| 准则版本 | **v1.95** | `docs/DELIVERY_DIRECTIVE.md` 头部 |
| SELFTEST | **820/820** | `node tools/gates/gate.js --selftest` |
| 三作用域 | **全 TOTAL_FAIL=0** | `gate.js --all --skip-base --scope=index` / `tree` / `ci` |
| v96 全文件行数 | **243**（按 LF 计数，CN / EN 对称；照录） | `docs/t027/CHECKLIST_v96{,_EN}.md` 按 LF 计数 |
| v97 全文件行数 | **236**（按 LF 计数，CN / EN 对称；**由本版复核**） | `docs/t027/CHECKLIST_v97{,_EN}.md` 按 LF 计数 |
| v98 全文件行数 | **留 v99 复核**（本版落盘后以磁盘 LF 实数为准） | `docs/t027/CHECKLIST_v98{,_EN}.md` 按 LF 计数 |

> 本快照的 HEAD = `c866ad7` 是 P115 回填提交后的生成时点锚点；v98 自身落盘后 HEAD 前移，届时以 `git rev-parse --short HEAD` 实况为准。v98 自身行数由 v99 复核。

> 机械读数：ADR max = **51**；OB max = **157**；DR max = **21**；试点顺延独立登记位 = 第 33 次（OB-156，序列已终结、登记位保持）。

> 滚动窗口 = 最近 3 版（v96 / v97 / v98），v95 已挤出；若 ≥2 项不符 ⇒ 以仓库实况为准，先报终态读数再继续。

`tmp` 固定断言：顶层 = `.gitkeep` + `gates-cache`（其下 `base` 与 `g4b`）。**P110、P111、P112、P113、P114 与 P115 的临时目录均已按 ⑧c 清除**，本断言不含这些项。

## §二 单事实包（P115 闭环）

### P115 `S2-MANAGED-IDENTITY` 事实包

- **切片 / 规模**：`S2-MANAGED-IDENTITY`（S2 受管身份落地 · guard 令牌派生与观测受管身份化 · 实现 / 行为变更）/ **M**；分级 **[SLICE]**、**中高风险**（安全语义 guard / 机器状态 / 底层 spawn 与句柄传递 = §13.1.8 第 1 类）；主控 `DeepSeek V4 Pro (deepseek)` Max（同轮授权升档、全程一档）；停点 1 五项候选 a–e 由用户裁定整批采纳；探针 0。
- **目标**：落地受管身份 / 令牌形态（ProcessSpec 身份描述 + Windows 令牌派生 A1/B1 + guard 观测受管身份化）；双平台测试绿；本片不解锁 S-G1 / S-G8（ADR-044 附条件 (c) 延续，实施报告明写）。
- **结论**：**`CLOSED`**。受管身份机制落地——`IdentityKind` 闭集 `current/dedicated/restricted/appcontainer` + `ProcessSpec.Identity` 嵌套字段（零值 = current，既有调用面零改动）；`CreateProcessAsUserW` 受管令牌派生（Job 锚 / `CREATE_SUSPENDED` / startup info 纪律不变、令牌句柄创建即关）；派生失败 wrap `ErrSpawnOwnership` 绝不回落操作员令牌；观测 = 真实令牌 impersonate 逐项探测（专用 goroutine + LockOSThread 纪律、revert 失败不解锁、级别降级拒绝、令牌绑定校验）；**生产装配仍以 current 调用 ⇒ 本片不解锁 S-G1 / S-G8**。
- **A1 提升双绿**：dedicated 派生成功面 PASS（derivedSID == accountSID）+ A-neg(A1) 守恒反例 PASS（REFUSED + digest 非空），无 SKIP、exit 0/0、`pfrail_t_` 残留 0；首轮提升补跑两腿 1326 → 夹具修复（netapi32 `NetUserAdd` 替代 net.exe 管道、密码单一来源、批登录失败 FAIL 闸、清理执行序 LsaRemoveAccountRights → NetUserDel → CredDeleteW）；输出归档证据包 `a1-elevated/` 四件。
- **B1 非提升全链实跑**：受限令牌派生、`CreateProcessAsUserW` 实跑（`TestStartManagedRestrictedIdentityWindows`）、观测正例 ACCEPT（OWNER RIGHTS ACE + 三层封口）、守恒 REFUSED、impersonate / revert / 降级故障注入。
- **审查链**：③ 1+1 + A1 复测（r1 `PASS WITH FINDINGS` → 复验 `PASS`）；⑤ 1+1+1（额度例外 +1 收窄读，**同类第 2 例**）；⑥ 3/3（r3 清理注册序 Medium 已闭合）；盲审 1（⑦ r1 判定 = 裁定边界内 + 本片无并发写面）；⑦ Sol 1+3+1（额度例外 +1 收窄读，**同类第 5 例**；r4/r5 均 `RE-REVIEW: PASS`）+ Neon 交叉 1（4H+5M+5L 并入 FIX-3）；GLM 3；两笔额度例外已登记报告对（四要素 + 收窄声明 + 不得作先例）、同类计数挂账 §7.5 修订片输入。
- **交付**：报告对 `docs/validation/s2-managed-identity{,_EN}.md`（六形状全等）；证据包 `docs/validation/evidence/P115-S2-MANAGED-IDENTITY/`（MANIFEST + SHA256SUMS，32 载荷 + 元数据两件，含审查方逐字回执与提升补跑输出）；台账 P115 段完成记录（双语，含 2026-12-09 补记）。
- **提交与 CI**：主提交 `b05167f`（变更集 50 件；run `48168826657` 双腿 success，两腿 `SELFTEST: PASS 820/820`、`changed=50`、`TOTAL_FAIL=0`，包级 ok ubuntu Test adapters/console/guard + Race 三包、windows Test 三包，`FAIL` 0）+ 回填 `c866ad7`（run `48169657045` 双腿 success、仅观察）。
- **边界与未改面**：门表、准则 v1.95、`CONTRACTS` / `schemas`（契约修订留子片 3）、`tools/gates/**`、`ADR_REGISTER`、`SECURITY.md`、`DEV_PLAN`、`internal/console`、`CHECKLIST_v97` 及更早零改动；t025 双 BOM 历史遗留按用户裁定仅登记；S-G1 / S-G8 保持 blocked。

### 附段 A：「义务传递」段（本版：**销项 0 + 新增 0**）

- **本版销项**：无（P115 为机制落地实现片，未销既有义务）。
- **本版新增**：无（P115 未留新增非终态项；两笔额度例外授权已计入 §7.5 修订片输入，属该片义务而非本版新增）。
- **既有义务照录**：① **§7.5 修订义务**（OB-157 触发，同类第 3 例达 §1.7.4 ⑤ 阈值）；② **Neon 例外 OB 补登义务**（P113 遗留，同类第 4 例）；**P115 两笔额度例外（⑤ 第 2 例、⑦ 第 5 例）已计入该片输入**；承接主体 = 后续治理片（由用户起草），本快照不预置修订文本。
- **惯例标注**：自 v59 起采用；落点片条目必须带「准入条件」面向。

### 附段 B：「AT-23 阶段 2 状态」段（不变）

- **状态**：A1 裁定「不适用」（2026-11-09 用户裁定；非永久禁止）。
- **S2 前可执行对象**：不存在（R-3 = (A)，P108 已按 ADR-049 转评估推进）。
- **重启路径**：若用户后续裁定重启阶段 2，需先有真实 enforcement 接入（S2）或替代路径。
- **自然重启时机**：S2 启动 → enforcement 真实接入 → S-G8 解锁 → R-3 重评。

## §三 已完成切片（近期基线）

**v63 §三 已包含 P64–P80 十六行；v64 追加 P81；v65 追加 P82；v66 沿用 v65 并追加 P79（十九行）；v67 → P83（二十行）；v68 → P84（二十一行）；v69 → P86（二十二行）；v70 → P85（二十三项）；v71 → P87（二十四行）；v72 → P88（二十五行）；v73 → P89（二十六行）；v74 → P90（二十七行）；v75 → P91（二十八行）；v77 → P93（二十九行）；v78 → P94（三十行）；v79 → P95（三十一行）；v80 → P96（三十二行）；v81 → P97（三十三行）；v82 → P98（三十四行）；v83 → P99（三十五行）；v84 → P100（三十六行）；v85 → P101（三十七行）；v86 → P102（三十八行）；v87 → P103（三十九行）；v88 → P104（四十行，四十一行）；v89 → P105（四十二行）；v90 → P106（四十三行）；v91 沿用 v90 的四十三行（读数照录、不追改）并追加 P107 一行（四十四行）；v92 沿用 v91 的四十四行（读数照录、不追改）并追加 P108 一行；v93 沿用 v92 的四十五行（读数照录、不追改）并追加 P109 一行；v94 沿用 v93 的四十六行（读数照录、不追改）并追加 P110 一行；v95 沿用 v94 的四十七行（读数照录、不追改）并追加 P111 一行；v96 沿用 v95 的四十八行（读数照录、不追改）并追加 P112、P113 两行；v97 沿用 v96 的五十行（读数照录、不追改）并追加 P114 一行；v98 沿用 v97 的五十一行（读数照录、不追改）并追加 P115 一行。共五十二行。**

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

> **§三 的 D 口径**（同 v61）：本表「D = n」为临时件纪律违规计数的简写（§5.1）；P98 的 **D = 1** 为 ⑧c 后 `build-pack-step0.js` 被编辑器缓冲二次落盘残留（已按用户裁定精确清理）；P97 的 D-1 与 P100 的 D-1~D-5 属报告「偏离表」序列，不回填本表；P101 的 **D = 1** 为 ⑧a 角色把检查脚本落在系统 TEMP（仓库外），按用户 2026-11-29 裁定以自愈档接受；P102 的 **D = 0**；P103 的 **D = 1** 为 ⑩ 前终验时门禁输出重定向文件误落仓库根（即清并 TEMP 复跑全绿，如实登记）；**P104 的 D = 3** 为终局上界（§5.1 累计达 3；三件均自愈档、用户裁定仅登记，见报告 §8）；**P105 的 D = 1** 为执行角色把 `git status` 捕获件写到 `tmp/` 根（已删并回读）；**P106 的 D = 0**（无临时件偏离）；**P107 的 D = 0**（无临时件偏离）；**P108 的 D = 0**（无临时件偏离；⑤ 额度越界单列，不进本表）；**P109 的 D = 0**（无临时件偏离）；**P110 的 D = 0**（无临时件偏离）；**P111 的 D = 0**（无临时件偏离）；**P112 的 D = 1 为 ② 载体偏离（§13.3.18，非临时件纪律；由二次 BLOCKED 裁定登记并续计）**；**P113 的 D = 0**（无临时件偏离）；**P114 的 D = 0**（无临时件偏离；锚点漂移以校准值登记、不计 D）；**P115 的 D = 0**（无临时件偏离）。**D 计数与 §9.2 的 R 计数是两个独立序列**。

---

## §四 执行队列

### 层 0 前置梳理（✅ 已出队；本版无新增）

- P5 / P6 已由 P57 收口；层 0 全部出队，无残留。

### 层 1 主线硬门

- 8–12 项：全部 ✅ 已出队（详见 v57 / v58 §四；如需追溯，从 v57 §四 的引用链逐层回溯）。
- **`T027-B`（防御性重构期）= 完成（部分不适用）**：C1–C7 / N1–N4 / R-1 / R-2 / R-3 全部处理完毕（R-3 = (A)，P108 已按 ADR-049 转评估推进）。**主线全部出队**。
- **`S1 Exit 收口`（门级侧完成；安全整改 F1–F8 全部收口）**：P76 出收口路线图；P77 闭合 S-G4；P78 闭合 S-G3；P80 判定 S-G6 门级侧成立；独立安全评审由 P79 补评完成、P83 / P84 / P86 / P85 完成 F1–F8 修复。八门状态按下表（P87 / P88 / P89 / P96 / P97 / P98 / P99 / P100 / P101 / P102 / P103 / P104 / P105 / P106 / P107 / P108 / P109 / P110 / P111 未改门表）：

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

**下一项 = S2 实现子片 2 `S2-ACL-PROVISION`（待用户点名起跑）**

- 层 1 / 层 2 均已出队；P115 闭环（S2-MANAGED-IDENTITY 受管身份机制落地）；层 3 本版为空集照录；本版不推进任何项。
- **新增治理义务**：**§7.5 修订片**（OB-157 触发，同类第 3 例达 §1.7.4 ⑤ 阈值；含 P113 遗留的 Neon 例外 OB 补登，同类第 4 例；P115 两笔额度例外（⑤ 第 2 例、⑦ 第 5 例）已计入该片输入）；修订片由用户起草，本快照不排队、不预置文本。
- 重新排队的入口：唯一入口 = S2 enforcement 真实接入 ⇒ S2 前重评（S-G1 / S-G8）解锁；或由用户点名新的切片。
- **启动裁定片已完成**：`S2-STARTUP-RULING`（P114）已闭环（三方向选型 + S-G8 解锁断言 + 五子片路线图）；**S2 实现子片 1 已完成**：`S2-MANAGED-IDENTITY`（P115）已闭环（受管身份机制落地；不解锁 S-G1 / S-G8）；S-G8 状态保持 blocked、门表零改动。

- 再后 = S2 前重评（S-G1 / S-G8）（T027 主线下一站，待 S2 enforcement 真实接入后解锁）：
  - 前置 = S2 enforcement 真实接入（方向 1 已由 P114 定选型：A 为主（A1 优先）+ B1 + C 对照；S2 实现子片 1 已闭环、子片 2 待用户点名起跑）；独立安全评审前置已由 P79 履行、P83 / P84 / P86 / P85 完成 F1–F8 修复 ⇒ ADR-047 回退条款不再阻断；S2 启动裁定已由 ADR-049 登记；
  - `S-G8` 保持 blocked 至真实端到端（P73 A2 / P75 A2 / ADR-044 / ADR-045 / ADR-049；P109 已装配；P112 验证片按方向 2 收口）；`s1-exit{,_EN}.md` 门表零改动。


- **S2 后重评项**：**S-G5 第二步（S1 Exit 整体批准）+ S-G7**，按 P80 报告 §7 的顺序推进。

### 层 2 常规治理

- **P72 / P73 / P74 / P75 / P76 / P77 / P78 / P80 / P81 / P82 / P79 / P83 / P84 / P86 / P85 / P87 / P88 / P89 / P90 / P91 / P92 / P93 / P94 / P95 / P96 / P97 / P98 / P99 / **P100** / **P101** / **P102** / **P103** / **P104** / **P105** / **P106** / **P107** / **P108** / **P109** / **P110** / **P111** / **P112** / **P113** / **P114** / **P115** ✅ 已出队（层 2 **全部清空**）。
- 各片完整 §1.2 字段定义见 `docs/t027/REMAINING_SLICES{,_EN}.md` 对应段。

### 层 3 低优先级备选

| 字段 | 内容 |
|---|---|
| 标识 | `OB-50` / `OB-147`（spawnGit，观察中） / `ci 冻结成本` / `%TEMP% 历史遗留 22 件`（本版空集：`OB-59` 已出登记位） |
| 当前状态（逐项核实） | OB-50 = **已处置**（§12.4，v1.41）；`spawnGit` = **已立 OB-147**（观察中，P99；出处 = P27 报告 §5 第 5 条与 §7.3），出登记位；ci 冻结成本 = 已由 P90 处置；`%TEMP%` 历史遗留 = OB-98 已处置、OB-99 / OB-100 已由 P102 裁决（接受 ⑧c 记录态收口 / 维持三段处置架）；`OB-145` 已由 P91 处置（v1.74）；`GATES-SELFTEST-SPLIT` / `GATES-EXEMPT` / `GATES-CRITERIA-ASYNC` / `GATES-BASE-CACHE` 均已闭环出层；`GATES-G1A-COLUMN-COUNT` = **已由 P103 消费**（v1.88）出登记位；**P105 消费**：`LEDGER-COLUMN-DRIFT-FIX` 已由 P105 修形清零（v1.90）出登记位；**P106 消费**：`OB-59 [PILOT]` 的契约侧方案已产出并出层；**P107 消费**：OB-59 的 A 方向实施已落地（v1.92）出登记位；**P111 未新增层 3 条目**；**P114 未新增层 3 条目**；**P115 未新增层 3 条目** |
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
- **DR 登记**：DR max = **21**（P111 登记 DR-21，观察中；DR-20 系 P103 登记）。
- **O-1（P96 留痕位，仅记录）**：P96 额度外两轮收窄复审未按 §1.7.4 ② 入 §12.4 独立留痕（`freedom-list` / 台账有、§12.4 无）；用户 2026-11-28 裁定**不追改历史、仅记录**。
- **性能候选层 3 登记（本版照录空集）**：`GATES-BASE-CACHE` 已由 P96 闭环出层（v1.81）；`GATES-CRITERIA-ASYNC` 已由 P95 闭环出层（评估不实施）；`GATES-SELFTEST-SPLIT` 已由 P92 闭环出层；`GATES-CI-PERF` 已由 P90 闭环出层；`GATES-EXEMPT` 已由 P94 闭环出层。
- 机械读数：§12.4 最大 OB = **157**；ADR max = **51**；DR max = **21**；试点顺延独立登记位 = 第 33 次（OB-156，P108 步骤 0 登记；序列已由 P109 试点通过终结、登记位保持）。
- **本版更新**：P115 **无新增非终态项**（观察中 6 / 待议 3 / 待办 1 照录）；Neon 例外 OB 补登义务（P113 遗留，同类第 4 例、阈值已触发）与 §7.5 修订义务（OB-157）照录；P115 两笔额度例外授权（⑤ 第 2 例、⑦ 第 5 例）已计入 §7.5 修订片输入；观测级 flake 照录（`TestP84T5h4C7HistoryDepthIsFailClosed` 为 DR-17 同测试复发、复跑绿；`TestAgentRunnerPinnedCLIChildEnvKeepsTheEvidenceDir` 一次 TempDir 清理竞态、复跑绿，未新立 DR 号；P115 无新增 flake，console 瞬态 flake 一次系门禁重跑自愈、未入统计）。
- **本版移除**：无。

## §六 待用户裁定

- **本表当前为空**（P115 已闭环，未留待裁定项）。
- **下一裁定项（预判）**：`S2-ACL-PROVISION` 起跑点名；§7.5 修订片排期（OB-157 + Neon 例外 OB 补登 + P115 两笔额度例外，照录）。

## §七 / §八 / §九 指针节

同 v60 结构：§七 起跑与步骤 0 通则 → 准则 §13.1；§八 跨片协作纪律 → §13.2；§九 清单元规则与门禁坑 → §13.3 / §13.4。**规则实体已迁入准则 §13，本快照不复制**。

---

## §十 给新会话的一句话开场

> 以下是我的项目状态快照（v98），请先核第一节 7 个锚点，相符则按第四节队列继续，不符以仓库实况为准。

> 【粘贴本清单全文 v98】

> 【补充文档】`REMAINING_SLICES{,_EN}.md`（P115 闭环完成记录；下一项 = S2 实现子片 2）、`DELIVERY_DIRECTIVE.md`（**v1.95**）、`s2-managed-identity{,_EN}.md`（P115 报告对）、`docs/validation/evidence/P115-S2-MANAGED-IDENTITY/`（P115 证据包）、`ADR_REGISTER{,_EN}.md`（**ADR-051**）、`DOCUMENTATION_PLAN{,_EN}.md`（交接入口指针已指 v98）、`CHECKLIST_v97{,_EN}.md`（已冻结，被 v98 替代）。

> 当前：P115 闭环（S2-MANAGED-IDENTITY 受管身份机制落地：IdentityKind 闭集 + ProcessSpec.Identity 嵌套零值 current、CreateProcessAsUserW 受管令牌派生 + Job 纪律不变、观测 = 真实令牌 impersonate 逐项探测；生产装配仍以 current 调用 ⇒ 不解锁 S-G1 / S-G8；A1 提升双绿 + B1 非提升全链实跑；主提交 `b05167f` → 回填 `c866ad7`，双腿 `SELFTEST 820/820`、`TOTAL_FAIL=0`）；下一步 = S2 实现子片 2 `S2-ACL-PROVISION`（待点名）+ §7.5 修订片（OB-157 + Neon 例外 OB 补登 + P115 两笔额度例外，待用户起草）；层 3 本版空集。

## §十一 当前状态一句话

P115 **闭环**（主提交 `b05167f` → 回填 `c866ad7` 已推 origin；两轮 run `48168826657` / `48169657045` 双腿 success 且两腿 `SELFTEST 820/820`、`TOTAL_FAIL=0`；S2-MANAGED-IDENTITY 受管身份机制落地：IdentityKind 闭集 + ProcessSpec.Identity 嵌套零值 current、CreateProcessAsUserW 受管令牌派生 + Job 纪律不变、观测 = 真实令牌 impersonate 逐项探测；生产装配仍以 current 调用 ⇒ 不解锁 S-G1 / S-G8；A1 提升双绿 + B1 非提升全链实跑；R = 0、D = 0）；**准则 v1.95 不变**；ADR max 51；OB max 157；DR max 21；下一步 = **S2 实现子片 2 `S2-ACL-PROVISION`（用户点名）+ §7.5 修订片（OB-157 + Neon 例外 OB 补登 + P115 两笔额度例外）**；层 3 本版空集；S-G1 / S-G8 待 S2 enforcement 真实接入后解锁重评。
