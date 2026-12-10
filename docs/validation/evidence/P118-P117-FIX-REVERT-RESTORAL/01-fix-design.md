# P118 `P117-FIX-REVERT-RESTORAL` 修复方案书（① 方案设计）

- 切片：P118 `P117-FIX-REVERT-RESTORAL`；角色：① 方案设计（deep-reasoner，只产文档、不改产品代码）
- 仓库根：`d:\LZProjects\prfrail`；日期：2026-12-09
- 修改面（本片唯一）：`tools/agent-probe/s2-acl/revert-policy-acl.ps1`（必要时含其独占使用的共享库函数）；**不改** `internal/`（含测试正文）、ACL 矩阵、主体闸、供给语义、apply
- 引用约定：`file:line` 为仓库内相对路径行号；diag 行号 = `docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/diag-acl-dump.txt` 行号

---

## 结论先行（TL;DR）

1. **首要根因 = 候选①（继承未刷新 / stale inherited ACE），但失效点不在 revert 写回，而在基线快照本身**：测试先建子对象（`p116_acl_rehearsal_windows_test.go:166-181`）、后 seal 父链（同文件 `195-197`；seal 助手 `agent_runner_policy_write_guard_identity_windows_test.go:251-263` 用 `icacls /inheritance:r`，无 `/t`，**不触达已存在的子对象**）。子对象基线 `slot.sddl` 固化了「seal 之前」物化的陈旧继承 ACE；revert 重写子对象显式 DACL 时 Windows 按「当前（已 seal）父链」重新物化继承 ACE——**任何写回都复现不了陈旧集**。失败槽（artifact/anchor/workspace = 三个未保护子槽）与不差分槽（run-root/policy-directory = 两个 protected 父槽）的分布与该机理完全吻合；diag 重放未复刻 seal 故零差异（`diag-acl-dump.txt:248`）。
2. **定案所需字节级观测（§2 O-1/O-2）**：逐槽对照「baseline `slot.dacl`（显式，含保护位）vs revert 后显式 DACL」与「baseline `slot.sddl` vs revert 后完整 SDDL」，判定「显式段全等 + 差异全部落在 ID（inherited）ACE 段」是否成立。
3. **推荐修法一句话**：把 revert 的裁决口径从「完整 SDDL（仅剥 AI）」改为「逐槽显式 DACL（含保护位）+ 存在性」对比，完整 SDDL 差异降级为 `rawDiffLines` 信息性证据（字段与格式保留）；恢复循环、恢复顺序、`Invoke-P116RestoreDacl` 一律不动。
4. §9 停点 1 推荐：a1（采纳显式口径修法，seal 不触达子对象为既定测试事实）、b1（承接第四次提升，runner 沿用 P117 形态）、c1（台账登记本片根因与修法，非先例标注）、d1（⑦ 档位按本片属性定，见 §9）、e1（④ 轮次按 §5 执行）。

---

## §1 事实核对

### 1.1 seal 用了什么

| 项 | 事实 | 出处 |
|---|---|---|
| 建树与落文件**先于** seal | `os.MkdirAll` policy/workspace、`os.WriteFile` artifact/anchor | `p116_acl_rehearsal_windows_test.go:166-181` |
| seal 调用三层 | root、run-root、policy-directory 各一次 | 同文件 `195-197` |
| seal 命令 | `icacls /inheritance:r /grant:r *BA:(OI)(CI)F *SY:(OI)(CI)F *Everyone:(OI)(CI)RX *<operator>:(OI)(CI)F` | `agent_runner_policy_write_guard_identity_windows_test.go:251-263`；`identityTestRestrictedEveryoneSID = "S-1-1-0"`（同文件 `:53`） |
| **是否 `/inheritance:r`** | **是** ⇒ 被 seal 对象 DACL 变为 **protected**、继承 ACE 全部移除（本树 seal 前无显式 ACE）；`/grant:r` 再替换指定 SID 的授予 ⇒ 最终显式 DACL = 4 条 ACE | `:254` |
| **是否 protected** | 是（`/inheritance:r` 的语义） | 同上 |
| 是否触达子对象 | **否**：icacls 仅处理被点名对象（无 `/t`），artifact/anchor/workspace 的 SD 不被重写 | `:253-260` |

推论（有 diag 证据支撑）：NTFS 的继承应用发生在**对象自身 SD 被重写时**（每次写入后 `AI` 标志置位、ID ACE 按写入时的父链重物化），父对象变更**不会**自动改写给已存在的子对象（`SetNamedSecurityInfo` 无传播标志时的标准语义）。diag PHASE 3 中「父 grant 出现在子对象」可解释为：policy-dir 与文件**各自被 icacls 重写**时按新父链重物化（`diag-acl-dump.txt:179` 的 `(A;OICIID;0x1301bf;;;LG)` 与 `:202` 的 `(A;ID;0x1301bf;;;LG)`），而非父变即传播——否则 P118 失败无法解释（见 §2）。

### 1.2 基线怎么取（显式 vs 完整）

| 项 | 事实 | 出处 |
|---|---|---|
| 取基线时点 | apply 在**任何 ACL 写入之前**取快照并落盘 `baseline.json` | `apply-policy-acl.ps1:148-153` |
| 槽记录双口径 | `sddl` = **完整 SDDL**（含继承 ACE、带 ID 标志）；`dacl` = **显式 DACL** | `p116-acl-lib.ps1:465-480`（`New-P116ObjectSlot`，`476` 取完整、`477` 取显式） |
| 显式口径 | `GetAccessRules($true,$false,Sid)` 只取显式 ACE；`AreAccessRulesProtected` 为真时 `SetAccessRuleProtection($true,$false)`（即带 `P` 保护位）；**空显式 DACL 拼 `D:`**（防 null-DACL） | `p116-acl-lib.ps1:219-242`（空拼 `D:` 在 `237-242`） |
| 槽顺序 | run-root → policy-directory → artifacts → anchors → workspace → control | `p116-acl-lib.ps1:490-510` |

**对第三次提升失败树的推论**（需 §4 字节级确认）：seal 后，run-root/policy-directory 的基线 `slot.dacl` = 4 条 seal 显式 ACE + `P` 保护位；artifact/anchor/workspace 的基线 `slot.dacl` = `D:`（空显式、无保护位），而其基线 `slot.sddl` 携带的是**建树时（seal 前）**物化的继承 ACE。

### 1.3 恢复怎么写（API 语义）

| 项 | 事实 | 出处 |
|---|---|---|
| 恢复函数 | `SetSecurityDescriptorSddlForm($DaclSddl)` + `Set-Acl`，无传播标志、无 TreeSetNamedSecurityInfo | `p116-acl-lib.ps1:545-556` |
| 写入内容 | `slot.dacl`（显式，含/不含 `P`） | `revert-policy-acl.ps1:92` |
| API 语义 | `Set-Acl` → .NET `File/DirectorySecurity.SetAccessControl` → `SetNamedSecurityInfo(DACL_SECURITY_INFORMATION)`：只写 DACL 段、不写属主、不传播；写未保护 DACL（无 `P`）时按当前父链重物化继承 ACE | 库行为 + `diag-acl-dump.txt:66-157`（每次写后 `AI` 置位、ID ACE 重物化） |
| 空 DACL 语义 | `D:` = 空 DACL、无保护位（未保护）；lib 显式区分空与 null | `p116-acl-lib.ps1:237-242` |

### 1.4 比较怎么比（含继承 ACE）

| 项 | 事实 | 出处 |
|---|---|---|
| 归一化 | 仅剥离 DACL 控制标志中的 `AI`（`Get-P116ComparableSddl`），**其余全部字节比较** | `p116-acl-lib.ps1:559-578` |
| 比较主体 | 逐槽：存在性 + 归一后**完整 SDDL** 全等 ⇒ **任何 ID（继承）ACE 差异都判 `sddl-changed`** | `p116-acl-lib.ps1:580-640`（比较点 `612-616`） |
| 调用点 | `Compare-P116Snapshot` 全库唯一调用方 = revert（`revert-policy-acl.ps1:115`）；revert 另有 rawDiff（**不剥 AI** 的完整 SDDL 差异，喂 `rawDiffLines`） | `revert-policy-acl.ps1:119-132` |
| 裁决 | `failureLines = restoreFailures + differences`；非空 ⇒ exit 1；`diffLines`/`rawDiffLines` 字段保留 | `revert-policy-acl.ps1:133-159` |

### 1.5 恢复顺序

- 顺序 = `baseline.objects` 记录顺序 = **父先子后**：run-root → policy-directory → artifacts → anchors → workspace → control（跳过 control 不写）：`revert-policy-acl.ps1:76-94` + `p116-acl-lib.ps1:490-510`。
- 效果：子槽写回时父槽已是基线态 ⇒ 子槽按「已恢复父链」重物化继承 ACE。

### 1.6 供给侧形态（与 apply 源码一致，确认无误）

- run-root：deny 目录 7 权，`Inheritance=None/Propagation=None`（本对象 only）；policy 目录：deny 目录 7 权 `(OI)(CI)` + deny 文件 7 权 `(OI)(IO) InheritOnly`；artifact/anchor：deny 文件 7 权 `None/None`；workspace：allow `Modify (OI)(CI)`。出处：`apply-policy-acl.ps1:157-245`（run-root 规则 157-166、policy 双 ACE 168-195、文件规则 201-218、workspace 222-233）。
- 3b 注入（测试正文，本片不改）：`runRoot (OI)(CI)M`、`policyDir (OI)(CI)M`、`artifact M`、`anchor M`：`p116_acl_rehearsal_windows_test.go:286-289`；步骤 4 `/remove:d` on policyDirectory：`:335`。

### 1.7 失败证据（第三次提升实测，用户给定事实）

- 失败点：步骤 5 首次 revert，`p116_acl_rehearsal_windows_test.go:350`（revert 调用 `:348`）。
- diff：`artifact: sddl-changed`、`anchor: sddl-changed`、`workspace: sddl-changed`；**run-root 与 policy-directory 不在差异列**。
- `elevated-summary.json`：`ok=false`、`guardExit=1`、无 PASS 无 SKIP、`readErrorOk=true`。
- diag 重放（无 seal）：`revert-diff: restoral: zero-difference` + `child[revert] exit=0`（`diag-acl-dump.txt:248-250`）；PHASE 1/2/3/4 分别在 `:4`/`:66`/`:158`/`:252`；残留 0（`:310-311`）。

---

## §2 根因分析（核心，可判）

### 2.1 候选① 继承未刷新（stale inherited ACE）——**成立，首要根因（精化表述）**

**精化结论**：不是「Set-Acl 不重算」——恰恰相反，Set-Acl 写未保护 DACL 时**会**按当前父链重物化继承 ACE；问题在于**基线快照自身携带了「seal 前」物化的陈旧继承 ACE**，revert 重物化的是「seal 后父链」的新集，二者**不可复现地不等**。

**支持证据（全链）**：
1. 时序：子对象建树先于 seal（`p116_acl_rehearsal_windows_test.go:166-181` vs `195-197`）。
2. seal 不触达子对象：icacls 无 `/t`（`agent_runner_policy_write_guard_identity_windows_test.go:253-260`）⇒ 子对象 SD 内 ID ACE 仍是 seal 前父链（卷根链 BA/SY/BU/AU 形态，参照 diag PHASE 1 `diag-acl-dump.txt:4-65`）。
3. 失败分布与机理精确吻合：protected 槽（run-root/policy-directory）基线无继承 ACE，写回显式即复现 ⇒ **不差分**；三个 unprotected 子槽基线含陈旧继承 ACE，写回触发重物化 ⇒ **全差分**。实测 diff 恰为 `{artifact, anchor, workspace}`。
4. diag 重放没有 seal（`diag-acl-dump.txt:4-65` PHASE 1 全槽 `daclProtected: False`、全 ID ACE），父链在「建树→基线→revert」间未发生 seal 类变更 ⇒ 重物化 == 基线 ⇒ 零差异（`:248-250`）。**这同时反证候选②（API 语义）**：同一 API 在可达目标下自洽。
5. 反面一致性检查：diag PHASE 3 子对象出现父 grant 的 ID ACE（`:179`、`:202`），可用「policy-dir 与文件各自被 icacls 重写时重物化」解释（文件自身被 `/grant` 重写，`diag-acl-dump.txt` grant 段），与「父变不自动传播」相容；若 Windows 是父变即传播，seal 后子对象 ID ACE 早被刷新、基线==重物化，失败不会发生。

**否定证据**：无（唯一弱点是缺实树字节级 PHASE C dump，见 O-1/O-2）。

### 2.2 候选② 回写 API 语义——**排除（作为直接原因）**

- 支持：无直接支持；`Set-Acl` 与 `TreeSetNamedSecurityInfo` 的差别（传播/不传播）确实存在，但本场景需要的是「对象自身 SD 写回 + 按父链重物化」，`Set-Acl` 已满足（diag PHASE 4 零差异）。
- 否定证据：
  - diag 同一 API 零差异（`diag-acl-dump.txt:248-250`）⇒ API 在父链未变时完全正确；
  - 空 DACL 已由 lib 显式处理（`p116-acl-lib.ps1:237-242`，`D:` 而非 null）；
  - 保护位缺失场景（未保护槽）写 `D:` 恰是基线口径（基线显式即 `D:`）；
  - `AI` 已归一（`p116-acl-lib.ps1:559-578`），失败不是 AI 所致（失败槽差异是 ID ACE 集合差异，AI 剥离后仍不等）。
- 排名：与候选④并列末位。

### 2.3 候选③ 快照口径错配（显式写回 + 完整比）——**成立（设计缺陷），修法落点**

- 支持证据：
  - 库自身注释已声明教义「Restoring the explicit DACL lets the parent supply the inherited part again」（`p116-acl-lib.ps1:213-218`），但比较却拿完整 SDDL 当金标准（`p116-acl-lib.ps1:612-616`）——「父供给」与「字节全等」在父链被外部（seal）改造后**互斥**。
  - 基线 `slot.sddl` 中的 ID ACE 是「基线时刻之前的父链状态」的函数；revert 只能恢复父槽自身的基线态，恢复不了「seal 之前」的父链态 ⇒ 陈旧 ID ACE 不可复现，判失败必然。
- 定性：缺陷不是「显式口径本身错」，而是**未区分「apply 实际写的（显式，可逆）」与「父供给的（继承，不可逆回旧集）」**。修法应把裁决对齐到可逆部分。
- 排名：第 2 位（触发条件由候选①提供，缺陷载体在本候选）。

### 2.4 候选④ 恢复顺序（父先子后 / 两遍 / 子先父后）——**排除**

- 支持：无。父先子后**是正确的**：子槽写回时父槽已恢复，子槽按已恢复父链重物化（§1.5）。反转成「子先父后」会让子槽按**未恢复**父链重物化，更错。
- 两遍恢复对陈旧继承无作用：显式在第一遍已恢复，第二遍重写重物化的仍是同一个「新」继承集，不会回到陈旧基线。
- 排名：与候选②并列末位。

### 2.5 排名结论

1. **候选①（触发根因）**：基线快照中的陈旧继承 ACE（seal 时序造成）。
2. **候选③（设计缺陷）**：比较口径用完整 SDDL 而非「显式 + 保护位」，把不可复现的陈旧集变成硬失败。
3. 候选② / 候选④：排除（diag 零差异反证②；父先子后正确、两遍无效反证④）。

### 2.6 定案所需字节级观测（一至两条）

- **O-1（显式段对照）**：逐槽输出 `baseline.slot.dacl` 与 PHASE C 重读的显式 DACL（同一渲染口径），预期**全部字符串相等**（含 `P` 保护位、`D:` 空拼写）。
- **O-2（ID 段定位）**：逐槽输出 `baseline.slot.sddl` 与 PHASE C 完整 SDDL（均剥 AI），预期差异**仅出现在** `{artifact, anchor, workspace}`，且将两条 SDDL 拆成 ACE 列表后**显式段逐 ACE 相等、差异全部落在 `ID` ACE 段**。
- 佐证 **O-3**：同一重放增加一条「无 seal 控制腿」（Leg N），预期零差异（复现 `diag-acl-dump.txt:248`）。
- 判定矩阵：O-1 全等 + O-2 差异仅 ID 段 ⇒ ①③ 定案；O-1 出现不等 ⇒ ②④ 复活（重新分析写回路径）；O-2 差异含显式段 ⇒ 恢复写入本身有缺陷。

---

## §3 修法设计（唯一修改面 = revert 恢复逻辑）

### 3.1 推荐修法（主案）

**裁决口径切换：revert 的失败判定从「完整 SDDL（剥 AI）」改为「逐槽显式 DACL（含保护位）+ 存在性」。完整 SDDL 差异保留为 `rawDiffLines` 信息性证据。**

实施形状（最小、可验证、fail-closed）：

1. **不动 `Invoke-P116RestoreDacl`**（`p116-acl-lib.ps1:545-556`）：单次写回未保护 DACL 已触发继承重物化（§1.3 证据），无需「先 protected 后 unprotected」双写。
2. **不动恢复循环与顺序**（`revert-policy-acl.ps1:76-94`）：父先子后保持。
3. **revert 内新增显式裁决**（替代 `$differences = @(Compare-P116Snapshot ...)` 作为判失败来源）：
   - 逐槽：槽集一致（object-missing/object-added）、存在性一致、`slot.dacl`（基线显式，含 `P`/`D:` 拼写）与「重读当前对象的显式 DACL（同一 `Get-P116ExplicitDaclSddl` 渲染）」字符串全等；不等 ⇒ 差异行（如 `artifact: explicit-dacl-changed`）。
   - `Compare-P116Snapshot` 调用**保留**，其返回值只喂 `rawDiffLines`（连同现有 raw 块 `revert-policy-acl.ps1:119-132` 合并），不再进 `failureLines`。该函数同时保留 runRoot/subject 身份门（`p116-acl-lib.ps1:583-590`）。
4. **保持不破坏**：
   - `ok` 语义：`failureLines.Count -eq 0` ⇒ exit 0，否则 exit 1（`revert-policy-acl.ps1:133-159` 不变）；
   - diff 文件格式：`restoral: zero-difference` 或 `<role>: <reason>` 失败行逐行文本；
   - JSON 键（`diffLines`/`rawDiffLines`/`failureLines`/`ok`/`error`）不变 ⇒ 测试 `p116RevertResult` 结构（`p116_acl_rehearsal_windows_test.go:56-62`）与 rehearsal 脚本读取零改动；`diffLines` 改由显式裁决的差异填充（健康时为空数组），完整 SDDL 差异（剥 AI 与不剥 AI）只进 `rawDiffLines`；
   - **不新增对 apply 的依赖**：`slot.dacl` 已在 baseline.json 里，无新数据流。
5. **语义论证（为何显式口径是诚实的）**：
   - apply 只写显式 ACE（§1.6）；其精确逆 = 显式 DACL 复位；
   - 继承部分由父供给（库教义 `p116-acl-lib.ps1:213-218`），且**父槽自身也是被逐槽显式对比的对象**（run-root、policy-directory 的显式+保护位被验证）⇒ 传递闭包成立：全树显式状态 + 保护位 + 存在性全等 ⇒ 继承重物化的输入（父链显式状态）与基线时刻父链显式状态一致；唯一不可复现的是「基线时刻父链显式状态之外」的历史状态（seal 前旧链），该状态不属于 apply 的逆。
   - 有效权限终判不依赖此比较：守卫腿（3/3b/3c/4）在每次 revert 前已用真实受限令牌验证内核裁决（`p116_acl_rehearsal_windows_test.go:276-343`）。

### 3.2 明确否决的备选（附理由）

| 备选 | 否决理由 |
|---|---|
| 「先写 protected 显式 DACL，再写 unprotected 触发重算」双写 | 终态仍按当前父链重物化（新集）≠ 陈旧基线；双写增加瞬态 protected 状态与失败窗口 |
| 恢复循环改两遍 | 显式第一遍已复位；第二遍重物化结果相同，对陈旧继承无效 |
| 恢复顺序改子先父后 | 子槽会按**未恢复**父链重物化，严格更差（§2.4） |
| revert 内主动 `icacls /inheritance:e` 刷新 | 对目录会**去保护化**（破坏 seal 的保护位语义，protected 槽基线无法复现）；对文件无 `/inheritance:e` 形态；且 Set-Acl 写回本身已触发重物化 |
| TreeSetNamedSecurityInfo / 传播标志恢复 | 引入对传播语义的依赖、超出「只恢复」边界，且无法把子对象继承 ACE 推回陈旧集 |
| 把继承 ACE 物化进显式写回（复现完整 SDDL） | ID 标志不可写回（`INHERITED_ACE` 无法由调用方设置），物化会改变保护位与语义（库注释已说明，`p116-acl-lib.ps1:213-218`） |
| 修改 apply 在基线前刷新子对象 | 超出本片修改面（禁止依赖 apply）+ 改变基线口径，且对已落盘旧基线无回补 |

### 3.3 可选硬化（仅登记，本片不实施）

- **H-1（建议采纳）**：显式裁决的差异行携带「槽内 ID ACE 数量」信息（便于 O-2 佐证）。
- **H-2（暂缓）**：对未保护槽额外验证「当前 ID ACE 集 == 按已恢复父槽显式 ACE 展开的期望集」——需要在 PowerShell 复刻 Windows 继承展开规则（OI/CI/IO、去 IO、子槽类型），复杂度与出错风险高，列为后续卫生项，不作为本片通过条件。

### 3.4 不得做（硬边界）

- 不改 ACL 矩阵、deny 权集、主体闸、供给语义（apply-policy-acl.ps1 一行不动）；
- 不改 `internal/`（含 `p116_acl_rehearsal_windows_test.go` 与助手测试正文）；
- 不改 baseline.json schema；
- 不动 `docs/CONTRACTS.md`（已核实其无 P116/revert 专属条款，本工具脚本不在契约权威面内）；
- 不 commit / push。

---

## §4 diag 级证据方案（一次性只读重放，用户提升执行一次）

- 脚本（④ 产出，非本片）：`tmp/P118-P117-FIX-REVERT-RESTORAL/diag-replay-p118.ps1`；树落 `C:\pfrail-p118-<hex>`；`-BaseDir tmp\P118-P117-FIX-REVERT-RESTORAL\diag-state`；结束即删树并断言残留（仿 P117 `diag-residue` 行）。
- 关键点：**必须复刻 seal**（P117 diag 缺 seal 是唯一缺陷）——Leg S 在 apply 前对 root/run-root/policy-directory 执行同款 `icacls /inheritance:r /grant:r`（4 ACE 用当前提升操作者 SID 替代 operatorSID）；subject 用临时专户或 Guest SID（P117 先例 `S-1-5-21-...-501`，`diag-acl-dump.txt:1`）。
- 同一次运行内导出（全部转 UTF-8 无 BOM，规避 PS5.1 `>` 的 UTF-16LE 坑）：
  - **PHASE A（apply 后）**：六槽 `sddl` 与 `slot.dacl`；
  - **PHASE B（3b 注入后）**：同 A 字段（复刻 `test:286-289` 四条 grant）；
  - **PHASE C（revert 后）**：六槽**完整 SDDL**、**显式 DACL**（同一 `Get-P116ExplicitDaclSddl` 渲染）、`AreAccessRulesProtected`、逐 ACE（type / sid / mask / inheritance / propagation / isInherited）——即 O-1/O-2 的全部原料；
  - **PHASE D（对照表）**：逐槽 `baseline.dacl == C.explicit?`、`baseline.sddl == C.full?`（剥 AI）、显式段差异集、ID 段差异集；
  - **Leg N（无 seal 控制腿）**：同一流程去 seal，预期 `restoral: zero-difference`（复现 `diag-acl-dump.txt:248`）。
- 双重用途：**修复前**执行一次 ⇒ 字节级定案（O-1/O-2/O-3）；**修复后**同一脚本 ⇒ Leg S 的 revert 应 exit 0 且 PHASE D 显式列全等（零差异），即修法验证。

---

## §5 复测计划（③，非提升可做 / 不可做）

可做（非提升）：
1. **语法/解析**：PS5.1 `Parser::ParseFile` 过 `revert-policy-acl.ps1` 与 `p116-acl-lib.ps1`（P117 既有手段复用）。
2. **fail-closed 门序**：非提升运行 revert ⇒ exit 1 + `P116 requires an elevated administrator token (TokenElevation)`，且该断言先于 baseline 读取/任何写（`revert-policy-acl.ps1:33`）——用「目标树 ACL 未被触碰」的读盘核验佐证。
3. **比较函数纯逻辑测试（关键增量）**：dot-source `p116-acl-lib.ps1`（非提升即可，仅需 Get-Acl 存在），构造合成 baseline/current 槽对，机械断言差异行：零差异、`object-missing`、`object-added`、`existence-changed`、显式差异、保护位差异（`P`）、`D:` 空拼写一致性。
4. **SKIP 分类复核**：非提升 `go test -run TestP116AclRehearsalWindows ./internal/adapters` ⇒ 必须 SKIP（`skipReasonP116Elevation`），不得 PASS/SKIP 锚定回退；`go build ./...`、`go vet ./...` 不受影响（本片不改 Go）。
5. **编码门禁**：改动后 `.ps1` UTF-8 **with BOM** + LF（仓库硬规则；实测四脚本首 3 字节 `EF BB BF`、CR=0）；本方案书 `.md` UTF-8 **with BOM** + LF。

不可做（非提升）：任何真实 ACL 写回、继承重物化、有效权限核验——只能第四次提升。

第四次提升判据（预先固定）：§6。

---

## §6 第四次提升承接

- runner 形态沿用 P117：TokenElevation 门（`p116-acl-lib.ps1:94-119` 语义）、`cmd /c` 字节落盘、PASS 锚定、SKIP 非零化；输出落 `tmp/P118-P117-FIX-REVERT-RESTORAL/`。
- 通过判据（全部同时成立）：
  1. `--- PASS: TestP116AclRehearsalWindows`；
  2. 无 `--- SKIP`；
  3. `elevated-summary.json`：`ok=true`、`guardExit=0`；
  4. 残留 0（探针树已删、临时专户已删、`pfrail_t_*` = 0）；
  5. diag 重放 Leg S：PHASE D 显式列全等 + revert exit 0（若与修法验证合并执行）。
- 失败/缺项 ⇒ 停下另议（不重复提升）。

---

## §7 风险表

| ID | 风险 | 触发条件 | 缓解 |
|---|---|---|---|
| R1 | 修法破坏幂等 | 第二次 revert 对已基线态槽再写 | 写回内容恒为 `slot.dacl`；再写同显式 DACL 重物化同继承集，比较仍零差异；diag Leg N 复跑即验证 |
| R2 | 两遍恢复导致重复写 | 若采纳两遍硬化 | 本片**不采纳**两遍（§3.2）；单遍即可 |
| R3 | `/inheritance:e` 误删显式子 ACE | 若未来引入显式刷新 | 本片**不引入**；即使误引入，保护位变化会被显式裁决的 `P` 标志捕获 ⇒ fail-closed |
| R4 | 空 DACL 变成 null-DACL | `SetSecurityDescriptorSddlForm('D:')` 语义漂移 | lib 已显式拼 `D:`（`p116-acl-lib.ps1:237-242`）；裁决两侧同口径渲染，空/null 同义（都含于「空显式」语义）；PHASE C 重读比对兜底 |
| R5 | revert 与 apply 口径漂移 | 显式渲染规则被改 | 双方共用 `Get-P116ExplicitDaclSddl` 单一来源（`p116-acl-lib.ps1:219`）；§8 判据含「渲染函数仅一处」grep |
| R6 | 显式裁决漏检树外祖先继承漂移 | 卷根等外部 ACL 被改 | apply 前置/后置 `ancestor-no-deny` 检查（`apply-policy-acl.ps1:73-78`、`246-247`）；rawDiffLines 仍记录完整 SDDL 漂移供人审；守卫腿以真实令牌重验有效权限 |
| R7 | 子对象残留陈旧 ID ACE | 若写回不重物化（与 §1.3 证据相反） | PHASE C 逐 ACE dump 直接观测；diag PHASE 2→4 已证写回重物化（`diag-acl-dump.txt:66-157` vs `252-309`） |
| R8 | diag 重放与实测形态差异 | Leg S 未复刻 seal / 用错 SID 形态 | §4 强制 Leg S 复刻同款 `icacls` 命令与真实提升操作者 SID；Leg N 作对照 |

---

## §8 验收判据（机械可核验）

1. `grep -n "Invoke-P116RestoreDacl" tools/agent-probe/s2-acl/revert-policy-acl.ps1` ⇒ 调用点仍在且未增双写/传播参数。
2. revert 判失败来源改显式：`grep -n "explicit-dacl-changed\|Get-P116ExplicitDaclSddl" tools/agent-probe/s2-acl/revert-policy-acl.ps1` ⇒ 裁决处使用显式渲染；`Compare-P116Snapshot` 返回值只进 `rawDiffLines`。
3. 恢复顺序不变：revert 恢复循环仍遍历 `$baseline.objects` 单遍（`revert-policy-acl.ps1:76-94` 区段 diff 为空或仅注释）。
4. `apply-policy-acl.ps1`、`internal/`、`p116-acl-lib.ps1` 的 deny/allow 规则区 **git diff 为空**（唯一允许的 lib 改动若有，须是 revert 独占函数且显式登记）。
5. 非提升命令：
   - `go build ./... && go vet ./...` 全绿；
   - `go test -run TestP116AclRehearsalWindows ./internal/adapters` ⇒ SKIP（分类复核）；
   - PS5.1 ParseFile 双脚本通过；
   - 非提升 revert ⇒ exit 1 + 提升断言文本。
6. 编码：`git diff --check` 空；改后 `.ps1` UTF-8 **with BOM** + LF（首 3 字节 `EF BB BF`、CR=0，字节头核验）；本 md 首三字节 `EF BB BF` + 无 CR。
7. 第四次提升证据（§6 五项）全绿；diag 重放 PHASE D 显式列全等、Leg N 零差异。
8. diff 文本格式回归：零差异时文件内容恰为 `restoral: zero-difference` + 换行；失败时每行形如 `<role>: <reason>`。

---

## §9 停点 1 五项候选（推荐 + 风险标注，不替用户裁定）

- **a 根因定案与修法**：
  - a1（推荐）：采纳「显式 DACL + 保护位 + 存在性」裁决口径，§3.1 主案；风险低（全证据链吻合，唯一残余 = O-1/O-2 未做，故修法与定案同步用 §4 重放闭合）。
  - a2：仅等字节级定案、本片不改设计——风险 = 需要一次额外提升轮，且设计已收敛，性价比低。
- **b 第四次提升承接**：
  - b1（推荐）：按 §6 承接，重放与提升合并一轮（先 Leg S 定案，再跑 guard 腿）；风险 = 单轮证据量增大（可控，输出全落 tmp/P118）。
- **c 台账衔接**：
  - c1（推荐）：本片结论与 P117 台账（`p117-status.md`）联动登记，标注「非先例」；风险 = 无。
- **d ⑦ 档位确认**：
  - d1（推荐）：本片为纯文档设计片、不触及门禁判据/规则语义/代码 ⇒ ⑦ 可用 `deepseek-v4-pro`（预算策略白名单内）；若用户裁定涉及代码实现片再升级 `gpt-5.3-codex`。
- **e 模型与轮次**：
  - e1（推荐）：本片（①②③④⑤）由 `DeepSeek V4 Pro` 完成；④ 产出 diag 脚本（文档化产物）；⑥/⑦ 按 §5/§9-d 执行；不新增提升轮。

---

## 附：事实链一图流

```mermaid
flowchart TD
    A[测试建树/落文件 test:166-181] --> B[seal 三层 /inheritance:r test:195-197]
    B --> C[apply 取基线 lib:148-153]
    C --> D[基线: 父槽显式+protected<br/>子槽 sddl 含 seal 前陈旧 ID ACE<br/>子槽 dacl=D: 空显式]
    D --> E[apply 写显式 deny/allow]
    E --> F[守卫腿 3/3b/3c/4 通过]
    F --> G[步骤5 revert: 父先子后写回显式]
    G --> H[子槽写回触发按已恢复(sealed)父链重物化<br/>新 ID ACE ≠ 基线陈旧 ID ACE]
    H --> I[完整 SDDL 比较 ⇒ artifact/anchor/workspace sddl-changed]
    I --> J[P118 修法: 裁决改显式 DACL+保护位<br/>完整 SDDL 差异降级 rawDiffLines]
```

### §10 停点 1 登记（2026-12-09）

**状态：等待用户显式裁定（未代裁）**。

- 05: ① 方案书交付后，主控按协议发起停点 1 五项询问（a 根因与修法 / b 提升承接 / c 台账衔接 / d ⑦ 档位 / e 模型与轮次）。
- 回复为「用户不在场」自动回复。按 **P117 D-1 纪律**（停点遇自动回复**不得代裁**，用户 2026-12-09 裁定），主控**未作任何选择**，切片就此**停在停点 1**：不进入 ② 修复、不改码、不生成 runner、不请求提交授权、不新增审查读。
- 已就绪待裁定内容：本方案书全部章节（§1 事实 / §2 根因排名 / §3 修法主案与否决备选 / §4 diag 重放 / §5 复测 / §6 第四次提升承接 / §7 风险 / §8 验收判据 / §9 五项候选）。

## §11 停点 1 后的执行记录与停止（2026-12-09）

### §11.1 裁定内容（用户）

- a = **a1 + a2**：失败判定改「逐槽显式 DACL（含 `P` / `D:`）+ 存在性」；完整 SDDL 差异（raw 与 AI 归一化）降级 `rawDiffLines`；差异行附 ID ACE 计数（H-1）。
- b = **b1**：生成 runner、用户执行第四次（唯一一次），runner 内合并 Leg S 重放（PHASE A–D + Leg N）。
- c = **c1**；d = **d1**（⑦ = Codex 常规 1+1；方案书 §9 d1「纯文档可用 V4 Pro」**不适用于本片**——审查对象是脚本代码，以本裁定为准）；e = **e1**（全程一档、加读请求即停、第四次 FAIL/SKIP 即停）。

### §11.2 ② 修法（已落地，未暂存）

- `revert-policy-acl.ps1`：新增本地函数 `Test-P116DaclPresent`（`RawSecurityDescriptor.DiscretionaryAcl` 段级判定）；裁决循环改为「存在性 → DACL 存在性对等 → 显式 DACL 全等」，差异行携带 `path` 与 `inherited-aces`；`Compare-P116Snapshot` 结果与两种拼写差异只进 `rawDiffLines`（`snapshot|` 前缀）；`diffLines` 只含裁决差异。
- 未改：`Invoke-P116RestoreDacl`、恢复顺序/循环、`apply-policy-acl.ps1`、`internal/`、baseline schema、JSON 键。

### §11.3 ③④ 机械读数（全绿）

| 项 | 实测 |
|---|---|
| `Parser::ParseFile`（revert + lib） | 零错误 |
| 非提升运行 | exit 1，`revert-failed: P116 requires an elevated administrator token` |
| 段级三态 | `D:` → present=True；无 `D:` → present=False；非法 SDDL → throw |
| `go build` / `go vet` / `go test ./...` | 0 / 0 / 15 包 ok、0 FAIL |
| tree / ci | `TOTAL_FAIL=0`；index 因本片脚本未暂存报 `G5(f)`（已知态） |

### §11.4 ⑤ 预审 1+1（`deep-reasoner` + V4 Pro）

- r1：**ACCEPT**（F1 object-added 不可达 / F2 双 `Get-Acl` TOCTOU 仅影响注记 / F3 PS5.1 单元素数组旧坑 / F4 继承面降级为已裁定口径）。
- r2：**ACCEPT**（无新增 Medium+、无 P116/P117 回归）。


### §11.5 ⑥ 独立扫描（`MAI Code 2 Flash`，额度 3 读用尽）

| 读 | 结论 | 主要发现 | 整改 |
|---|---|---|---|
| r1 | `ACCEPT-WITH-FIXES` | **High**：null DACL 与空 DACL 未区分（都渲染 `D:`）；**Medium**：槽内对象替换无身份证据；Low：`rawDiffLines` 仅标记、差异行缺 path | 加 DACL 存在性对等判定；差异行加 `path`；F-2 走残余风险路线 |
| r2 | `ACCEPT-WITH-FIXES` | **High 仍在**：`-match 'D:'` 是全 SDDL 子串扫描，非段级判定 | 引入 `RawSecurityDescriptor.DiscretionaryAcl` 段级判定 |
| r3 | `ACCEPT-WITH-FIXES` | **High 仍在**：`Test-P116DaclPresent` 对**空字符串**短路返回 `false`（未 fail-closed） | 未实施（见下） |

### §11.6 停止条件 ② 触发（原始记录）

- 停止条件原文：「② ⑤⑥⑦ 报 Medium+ 且原位重跑后未清零」。
- 事实：⑥ 连续三读均在**原位整改后**仍报 1 High（同一语义簇：DACL 存在性判定的退化输入）。⑥ 额度（≤3）已用尽，**不再加读**。
- 依规**停下报终态**：不进入 ⑦、不生成第四次提升 runner、不做 ⑧a/⑨、不请求提交授权。

### §11.7 备查：闭合该 High 的最小修法（未实施）

```powershell
function Test-P116DaclPresent {
    param([string]$Sddl)
    # No short-circuit: a missing/blank descriptor must throw, never read as "no DACL".
    $descriptor = New-Object System.Security.AccessControl.RawSecurityDescriptor($Sddl)
    return ($null -ne $descriptor.DiscretionaryAcl)
}
```

即删除 `[string]::IsNullOrEmpty($Sddl)` 的 `return $false` 短路，让空串走 `RawSecurityDescriptor` 构造抛错 ⇒ 外层 catch ⇒ exit 1（fail-closed）。改动 1 处、3 行。

### §11.8 残余风险登记（⑥ F-2 要求补写）

- **同一路径对象被替换**：baseline 只记录 `role / path / kind / exists / sddl / dacl`，不记录对象身份（file/dir identity）。若槽内对象在基线后被删除并在同一路径重建，且新对象的**显式 DACL 与保护位恰好与基线相同**，本判定无法检出（完整 SDDL 差异只进 `rawDiffLines`）；有效权限后果由守卫腿（真实受限令牌、revert 前执行）与 ancestor-deny 检查兜底。属**已知残余风险**，不改 baseline schema（本片边界）。

### §12 收窄追加读（⑥ +1）与硬上限终止（2026-12-09）

- 授权：⑥ +1（`MAI Code 2 Flash`，仅 3 行 diff + 前轮发现 + 机械读数）；额度例外、不得作先例、挂账 §7.5 修订片输入。
- 整改前状态：空串已 fail-closed（throw），四态实测 `D:`→True、无 `D:`→False、非法→throw、空串→throw。
- **⑥ +1 结果：`ACCEPT-WITH-FIXES`，1 Medium**：`IsNullOrEmpty` 未拦**纯空白** SDDL（实测 `"   "` 被解析为 null DACL 并返回 `False`，未 throw）；建议改 `IsNullOrWhiteSpace`。
- **硬上限触发（用户裁定第 8 条：本裁定后任何 Medium+ ⇒ 无条件终止另议、不再加读）**：
  - 本片**终止**：不加读（⑦ 未执行）、不再修码、不生成第四次提升 runner、不进入 ⑧a/⑨/⑧b/⑧c、不请求提交授权；
  - 保留现状：revert 判定改造（显式 DACL + DACL 存在性对等 + path/ID 计数）已落地并复测全绿；
  - 终止记录如实登记，作为后续另议起点。

**备查：闭合该 Medium 的最小修法（未实施）**

```powershell
    if ([string]::IsNullOrWhiteSpace($Sddl)) {
        throw 'the recorded security descriptor is blank; the DACL presence cannot be judged'
    }
```

即 `IsNullOrEmpty` → `IsNullOrWhiteSpace`（1 词），空白串同样 fail-closed。实测说明：`Get-Acl` 产出的 `Sddl` 不会是纯空白（P116/P117 全部基线与重读均为完整 SDDL），该缺口属**退化输入防御**而非现网可复现缺陷；按硬上限仍记 Medium 并终止。

**残余风险（沿用 §11.8）**：同路径对象被替换且显式 DACL/保护位恰与基线相同 ⇒ SDDL 比较不可检出；有效权限由守卫腿与 ancestor 检查兜底；报告须如实标注。

### §13 硬上限后继续裁定与 ⑦ 终审（2026-12-10）

| 项 | 内容 |
|---|---|
| 授权 | 用户直接裁定突破硬上限（**OB-37 口径：不得作先例**，挂账 §7.5 修订片输入）；⛔ 终止登记保留不撤销 |
| ② 1 词修法 | `revert-policy-acl.ps1` 的 `IsNullOrEmpty($Sddl)` → `IsNullOrWhiteSpace($Sddl)`（仅此 1 处） |
| ③ 五态 | `O:BAG:SYD:` → present=True；`O:BAG:SY` → present=False；`O:BADX` → throw；空串 → throw；**纯空白 → throw** |
| ③ 其余 | Parser 零错误；非提升 exit 1（提升门）；`go build`/`vet`/`test ./...` 全绿；tree/ci `TOTAL_FAIL=0`；脚本 `git diff --numstat` = 92/9 |
| **D-2 偏离** | 1 词 diff **未经 ⑥ 复扫**（硬上限维持），由 ⑦ 覆盖；⑦ 第 1 读已对五态输入做运行态复核并判定该偏离可接受 |
| ⑦ r1 | `independent-reviewer` + `GPT-5.3-Codex` 常规档：**ACCEPT**，FINDINGS NONE；逐项核实判定链、五态、降级完整性、身份门、Go 侧兼容、边界 |
| ⑦ r2 | 同上：**ACCEPT**，FINDINGS NONE；确认脚本自 r1 未变、五态与机械读数仍成立 |
| 残余风险 | 同路径对象被替换且显式 DACL/保护位恰与基线相同 ⇒ 不可检出（已登记；守卫腿与 ancestor 检查兜底；报告如实标注） |

### §13.1 第四次提升 runner（已生成）

- 路径：`tmp/P118-P117-FIX-REVERT-RESTORAL/run-elevated.ps1`（273 行，UTF-8 with BOM + LF，Parser 零错误）。
- 内容：TokenElevation 门（非提升 exit 2，已实测）→ guard 腿（`go test -run TestP116AclRehearsal`，PASS 锚定 + SKIP 非零化）→ **Leg S**（sealed 探针树：apply → PHASE A dump → 注入 4 条 competing grant → PHASE B dump → revert → PHASE C dump → **PHASE D** baseline `slot.dacl` vs 现值逐槽对照）→ **Leg N**（同一流程但不 seal，控制腿）→ 清理与残留检查 → `elevated-summary.json`。
- 通过判据：`ok=true`（guard PASS 无 SKIP ∧ Leg S ok ∧ Leg N ok ∧ 残留 0），并逐槽 `explicitMismatches=0`、`revert-diff = restoral: zero-difference`。
- 失败即按最终兜底停下另议（届时评估「演练树迁出卷根」替代形态）。
