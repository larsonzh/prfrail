# P142 `S2-SG8-REVALIDATION-3` · ① 复验方案书（S-G8 判定式第三次复验 + 环境前置登记 + 报告对/证据包）

> 角色 = ① `deep-reasoner`（只读载体）。本方案书全程只读——未写文件、未执行命令、未改门表/准则/契约；行号锚仅作定位提示、以磁盘原文为准；全部结论 = **推荐 + 风险标注**，采纳权在停点 1 用户裁定，本方案书不代裁、不写「已裁定」。

## 1 现状事实与锚点表

| # | 事实（要点式） | 锚（定位提示，磁盘为准） |
|---|---|---|
| F1 | 判定式原文：`S-G8-unlockable := P1 ∧ P2 ∧ P3`；P1 = enforcement 真实接入落地（guard 身份派生 + 观测切换 + 装配路径真实使用）；P2 = S1 同身份恒拒解除实证（0 rights + nil、Step 6b 通过、真实 dispatch 三事件、S1 对照件摘要 `sha256:3bc7b850…7fe5eb`）；P3 = 七项验收口径；正向证据路径 + 四反例 + 四推翻条件 | P114 `01-arch-design.md` §4（用户 2026-12-06 停点 1 b 项采纳为子片 4 判据输入） |
| F2 | P108 七项口径原文（① host-auth `ai check`；② secret/BYOK；③ run 端到端 completed+六事实；④ 三态注入；⑤ 计量可核；⑥ 矩阵对照；⑦ 负例注入），一律标注执行片 = 后续子片 | P108 `s2-enforcement-hookup.md` §4.3 |
| F3 | P121 基线：判定式 false；P1 不成立（零 Identity 接线）、P2 不可达（Step 6b 冻结先于引擎、permit 0）、P3 ① 过 / ② R-1 / ③–⑦ 结构性不可执行；反例③ 跨实例摘要口径修正列为候选议题③ | `s2-sg8-revalidation.md` §1/§3/§5 |
| F4 | P124：判定式 false；P1 仅装配透传半面（观测 current-only、生产无选择面）；P2 身份感知预检半面实测（restricted 0 rights + nil、单条 ACE 即 REFUSED）；三缺口立项（生产选择面 / Step 6b 身份观测接入 / Windows 耐久升级）+ 协议先行子片建议；停点 1 裁定 a1+a4（零生产实现） | `s2-sg8-revalidation-2.md` §3–§7 |
| F5 | P125：S2 前重评；S-G1 建议维持「不通过」、S-G8 建议维持 blocked；判定式 false 承继 P124；四推翻条件均未命中（④ 前提不成立 = Step 6b 未执行） | `s2-gate-reassessment.md` §4.1 |
| F6 | P127 三缺口实现：① Step 6b 身份感知观测已接入 = 真；② ACL 供给纪律生效且准入经身份观测域证明 = 假（供给与准入周期不实现，结构式 false）；③ 发布耐久 proven = 假（零真实证据恒 `unproven`）；三前置 真/假/假；`cli.go` 零改动、生产构造保持 current | `s2-assembly-identity-wiring-2.md` §1/§3.1/§3.2 |
| F7 | P131：S2 后重评；判定式 false（P1 观测接入子面真、装配路径真实使用子面仍假；P2/P3 不成立）；P127 三前置与 P124 的 P1/P2/P3 同名不同体（位次对应，用户 2026-12-19 裁定口径）；四推翻条件均未命中 | `p131-s2-post-reassessment.md` §1/§5.1 |
| F8 | P135（2026-12-22 报告）：`--agent-identity` 旗标落地（ADR-062 A1；`cli.go` + `cli_agent_identity_test.go`）；真实 dispatch 提升腿 = UNCOVERED（用户执行）；R-7-4 准入状态 runRoot 指向已删 P133 目录 | `p135-s2-real-dispatch-pilot.md` §1/§3/§7 |
| F9 | P140：记录类五名闭集 + C6 覆盖三名 + identity/closure 独立门控恒拒 + 附件 C 表头注记；CONTRACTS CN/EN 各 `+2/-2`（改后 CN `0ae2baea…` / EN `2e4f6ac2…`）；ADR-066 | `p140-s2-lt-durability-class-granularity-contract.md` §1/§2/§3.1 |
| F10 | P141：五值枚举 + 四发布点独立门控 + c6slot 三条目（request-completion 引 P134、launch-intent/terminal-intent 引 P139）；`RecordLaunchIdentity` 拒绝串 `process identity publication`；行为守恒 = 默认 Windows 五类恒 `unproven`、c6slot 仅 R/C+L/T intent proven、identity/closure 恒 unproven 不联动；契约 CN/EN 各 `+2/-2`（最终 SHA256 CN `31d7b59f…0ec23d` / EN `d5f3a69b…24088d`）；ADR-067 | `p141-s2-lt-durability-class-granularity-wiring.md` §1/§3.1/§3.2 |
| F11 | P135 提升腿 2026-12-26 重跑（03 转录件，SHA256 `4CCF8B691961961D5D568A8BB0E4E12F2CDA262F3E4EB7C4EDA134FBF7C37CE1`、30752 B）：真实 dispatch 端到端；终局串 = `AgentRunner launch identity unproven: AgentRunner replay store publication durability unproven: process identity publication: spawned process reclaimed (stopped)`；转录件瑕疵三处（§0/§11 过度声称、§1 缺首轮 C2 逐字输出） | `tmp/P135-S2-REAL-DISPATCH-PILOT/03-real-dispatch-transcript-rerun-20261226.txt` §0/§8/§9/§11/§12 |
| F12 | run-root 终态：R 槽有 payload（1141 B、payloadLen=1125）；launch-intent 槽有 payload（831 B、payloadLen=815、含 launch receipt `kind=agent-runner-launch-receipt`、`launchId=launch-request-p135-real`）；completions 与 terminal-intent 均为 16 B 空槽（payloadLen=0，SHA256 同为 `A9B0B63E…38615CC1`）；无 `launches/identity.*`、无 terminal-closure；state-events 11 条（step RUNNING→FAILED→task FAILED→chain FAILED）；managed-process.identity.json `{"pid":3060,"startToken":"01dd95348223a6fc"}`；policy anchor `identityWiring=dedicated`、`identityWriteProof` 非空、`managedWriteProofShape=creation`；cost-ledger settled=0/unknownReserved=1000 | 步骤 0 实测锚点 + 本片实读（路径见 §9） |
| F13 | acl-state-rerun7：apply ok=true、actions=4、5 项 verification 全 true；revert ok=true、`restoral: zero-difference`；探针四腿全 OK（A/B/C/D `StartManaged OK` + `Terminate: outcome="stopped" err=<nil>`） | `acl-state-rerun7/{apply-result.json,revert-result.json,revert-diff.txt}`；03 转录 §8 |
| F14 | 环境特权闭环：提升令牌初始缺 `SeAssignPrimaryTokenPrivilege`（`whoami /priv` 仅见 `SeIncreaseQuotaPrivilege`）⇒ 探针 A/B/D 报 `CreateProcessAsUserW` 1314；LsaAddAccountRights 第一版 0xC000000D、第二版（结构体数组）成功；`secedit /export` 解码确认 `SeAssignPrimaryTokenPrivilege = *S-1-5-19,*S-1-5-20,*S-1-5-32-544`；explorer 启动时间早于授权时刻 ⇒ 判定未重登；注销重登后 `whoami /priv` 显示该特权 | 03 转录 §2–§8 |
| F15 | P122 预登记：`s2-pre-reassessment{,_EN}.md:112` 风险行「权限与特权缺失 Medium+」= 缺 `SeAssignPrimaryTokenPrivilege` 等四特权（其余三项未实测） | `s2-pre-reassessment.md:112` 风险表 |
| F16 | 门表零改动对象：`s1-exit.md`（10221 B、SHA256 `07864149…E20A4FC`）/ `_EN`（11792 B、SHA256 `6CF72DCA…B4339C8A`） | P125 §6 / P131 §6 / P135 §5 |
| F17 | 机械基线：HEAD = origin/main = `b660943`；准则 v1.99；SELFTEST 849/849；三作用域 `TOTAL_FAIL=0`（index/tree changed=0、ci changed=4）；ADR 67 / OB 166 / DR 23 / 顺延 33；P141 报告对 no-tail=470、P140=316；c6slot 证据 3 条 | 步骤 0 实测锚点（已落盘） |

## 2 判定式逐因子重算表：`S-G8-unlockable := P1 ∧ P2 ∧ P3`

> 本表逐因子附证据锚；真值如实记录，false 不得美化；**即使逐因子全真 ⇒ 按 P114 §4 正向证据路径仅进入 S-G1/S-G8 可重评面（重评结论另行裁定），本片不宣称解锁、不解锁门表。**

### P1（enforcement 真实接入落地）——逐子面

| 子面（P114 §4 原文拆解） | 判定 | 证据锚 |
|---|---|---|
| guard 机制实现（`StartManaged` 身份派生） | **真** | P115/P127 实现；P135 实测：探针四腿 dedicated `StartManaged OK: pid=… token=…`；03 转录 §8；probe/main.go 源码（SHA256 `2E08FB5F…732F6`、5023 B） |
| 观测切换为受管身份 | **真** | P127 ①（Step 6b 身份感知观测全链接入）；本片实测锚 = policy anchor（533 B、SHA256 `6B601A2A…A2333`）显式 `identityWiring=dedicated` + `identityWriteProof=sha256:2070d618…187eb6ce` 非空 ⇒ 装配期真实封存身份观测摘要 |
| 装配路径真实使用 | **真**（自 P131 起翻转） | P135 ADR-062 A1 旗标 `--agent-identity`（`cli.go` + `cli_agent_identity_test.go`）；03 转录 §9 argv 含 `--agent-identity dedicated:pfrail-agent`；anchor `identityWiring=dedicated`；准入状态 tokenBinding source = `proofrail/agent-runner` |
| **P1 因子结论** | **真** | 三子面全真；风险标注 = 「cli.go 旗标解析路径 + anchor 字段 + 转录 argv」三锚须由 ③ 逐锚核对（本表结论为方案书预期，最终以 ③ 核对为准） |

### P2（S1 同身份恒拒解除实证）——逐子面

| 子面（P114 §4 原文拆解） | 判定 | 证据锚 |
|---|---|---|
| 受管身份 guard 预检 0 rights 且返回 nil | **真**（附陈旧件风险） | acl-state-rerun7 apply `ok=true`、5 项 verification 全 true；Step 6b 通过并产出 anchor（`identityWriteProof` 非空）⇒ 观测未判 REFUSED；风险标注 = P133 准入状态文件（takenAtUtc 2026-12-22）`rightsProbed=7 / granted=0` 但 `runRoot` 指向已删 P133 目录（P135 R-7-4）⇒ 本子面以 acl-state-rerun7 + anchor 为主锚，历史准入文件仅作参照 |
| Step 6b 通过 | **真**（自 P124/P131 翻转） | anchor 落盘（`managedWriteProof` 非空、shape=creation）+ state-events step RUNNING→FAILED 发生于 spawn 之后 ⇒ Step 6b 冻结已越过 |
| 真实 dispatch 三事件 | **部分** | permit 认领 = 真（probe-permit6.marker `state=claimed`、153 B、SHA256 `A91B7550…B6896E0`）；R 发布 = 真（requests 槽 1141 B、payloadLen=1125、SHA256 `B2CD5DCC…B2FAFE1`）；**launch-intent→identity = 未达成**——launch-intent 已发布（831 B、payloadLen=815、含 launch receipt）、spawn 成功（pid=3060）、子进程真实运行（stdout.log `proofrail-run-complete`、usage `{"calls":2,"tokens":123}`），但 launch-identity 发布被拒（无 `launches/identity.*` 文件、拒因 `process identity publication`、恒 unproven fail-closed）且子进程被回收（`spawned process reclaimed (stopped)`） |
| S1 对照件复测摘要仍为 `sha256:3bc7b850…7fe5eb` | **不成立/未满足**（如实、不美化） | 本片探针 0、无 S1 同身份复测；且该子面受 FileID 根因影响**结构性不可满足**（P121 ce3-03：跨实例逐字节恒等不可行；P124 裁定 b 已改口径 = 同实例确定性 + 拒因恒同）；属候选议题③ 口径漂移，本片不替其包装成通过 |
| **P2 因子结论** | **假** | launch-intent→identity 未达成（identity 发布恒拒）⇒ 真实 dispatch 三事件子面未闭合；S1 对照件子面未满足 |

### P3（七项验收口径可执行且通过）——逐项结论（明细见 §5）

| 项 | 判定 | 归因 |
|---|---|---|
| ① | 通过（仅可用性面） | 引用 P124 §4 ① 既有读数；P135 inputs/availability.json 为 gen 离线声明记录、**不能充当真实探针** |
| ② | R-1 不可执行 | 凭据未供给（P124 口径） |
| ③ | 未通过 | 真实 run 已 dispatch 至 spawn，但终态 = chain FAILED（launch-identity 恒拒），无 completed、无六事实、无 postflight |
| ④ | 未执行（部分观测） | stub.pid=3060（非空）、stub-child.pid 0 B（空）两态实测，缺失态未注入 |
| ⑤ | 部分（不判通过） | usage.json 存在可严格解码；cost-ledger settled=0 ⇒ 无结算 |
| ⑥ | 未执行 | enforcement.json 为 gen 离线声明，无真实矩阵对照对象 |
| ⑦ | 未执行 | 无负例注入；P135 回收（stopped）为 identity 拒绝回收路径、非负例实验 |
| **P3 因子结论** | **假** | 七项无一可判整体通过 |

### 合取结果

`P1（真）∧ P2（假）∧ P3（假）` = **false** ⇒ S-G8 维持 blocked 的判定式依据成立；本片不宣称解锁、不改门表、不自行判 S-G 门；**即使逐因子全真也仅进入可重评面（重评结论另行裁定）**——该句照录 P114 §4 正向证据路径口径。

## 3 四反例逐条核查表（P114 §4）

| 反例 | 现状（按新事实） | 判定 | 证据锚 |
|---|---|---|---|
| ① 守恒 | **口径重写**：P114 原文「零 dispatch」已不再成立——本次真实 dispatch 已发生。守恒现表述 = 任一前提缺失（mutation right 授予 / 特权缺失 / 证据缺失）⇒ 恒拒、零放行、不回落、不静默降级。P135 两面实证：(i) 特权缺失 ⇒ dedicated 腿 A/B/D `CreateProcessAsUserW` 1314 恒拒、腿 C（current）正常（03 转录 §2/§3）；(ii) identity 证据缺失 ⇒ 发布恒拒 + 回收（终局串）；既有测试锚 = P124 ce1 restricted 2/2（单条 ACE 即 REFUSED）、P121 提升 A1 双绿、P116 rehearsal、P141 四发布点拒绝串逐字钉住 + 零写 | 成立（按新事实口径；「零 dispatch」子句如实标注已失效） | 03 转录 §2/§3/§9；P124 §5；P141 §3.2 |
| ② 身份回归 | 特权缺失时 A/B/D 报 1314、C（current）OK ⇒ dedicated 派生失败绝不回落 current；`TestStartManagedDedicatedNeverFallsBackWindows` PASS（P124）；P127 租约纪律（派生失败拒绝） | 成立 | 03 转录 §2/§8；P124 §5 ② |
| ③ S1 同身份对照 | 本片无新 S1 同身份复测（探针 0、不重跑）；按 P124 裁定 b 口径沿用 = 同实例确定性 + 拒因恒同；跨实例摘要逐字节恒等结构性不可行（FileID 根因，ce3-03）；P112 冻结值 `sha256:3bc7b850…7fe5eb` 仅历史记录 | 成立（按裁定口径；如实标注不可行面；议题③ 仍未契约化） | P124 §5 ③；P125 §4.3；`03-ce/ce3/ce3-03-digest-root-cause.md` |
| ④ 平台等价 | 全部证据 Windows 本机面；无 VM、无跨主机等价声称；Linux 仅 `GOOS=linux go vet` 编译面对向覆盖 + CI ubuntu 腿（含 Race）补真实测试；Linux 半面结论引用既有证据 | 成立 | P124 §5 ④；`docs/CONTRACTS.md` 平台句；本片 §13 |

## 4 四推翻条件逐条核查表（P114 §4）

| # | 推翻条件 | 核查结论 | 证据锚 |
|---|---|---|---|
| ① | 受管进程实际以操作员令牌运行 | **未命中**：dedicated 派生实证（anchor `identityWiring=dedicated` + managed-process.identity.json pid/token + 特权授予前 dedicated 腿 1314 证明走受管令牌路径） | anchor（`6B601A2A…A2333`）；03 转录 §2/§8 |
| ② | guard 观测仍判定操作员令牌却返回 nil | **未命中**：观测走身份观测域 `:1`、`identityWriteProof` 非空；无操作员令牌被判 nil 的证据 | anchor；P127 §3.2 A1–A4 |
| ③ | ACL 供给后 REFUSED 且归因不可复现 | **未命中**：apply ok=true（5 项 verification 全 true）、revert `restoral: zero-difference`、归因可复现（1314 特权缺失 → 授权+重登后恢复 → identity 恒拒） | `acl-state-rerun7/*`；03 转录 §2–§10 |
| ④ | Step 6b 通过但七项口径任一不可执行 | **命中**：Step 6b 已通过（anchor 落盘），而七项中 ②（R-1）与 ⑥（无真实 enforcement 记录）仍不可执行、③ 未 completed、④/⑤/⑦ 未执行/未达成。按 P114 §4 原文「任一成立 ⇒ 断言推翻、S-G8 维持 blocked」 | §2 判定表；§5 七项表 |

**如实记录**：条件④ 由 P124/P131 的「前提不成立」（Step 6b 未执行）翻为「命中」——这是 P135 提升腿带来的新事实后果；本片**不自行改门表**，该结论交停点 1 用户裁定；报告对须显式写「断言推翻、S-G8 维持 blocked」而不作任何解锁表述。

## 5 P108 §4.3 七项口径逐行现状表（四列；不新做实验，探针 0）

| 项 | 环境 / 命令形态 | 实测读数（引用既有证据 + P135 新产物） | 判定 |
|---|---|---|---|
| ① host-auth `ai check` | Windows 本机直连（P124 预检五件全绿） | P124 §4 ① 读数：EXIT=0、ok=true、status=available、requestsUsed=1、DURATION_MS=19985、profileConfigHash=`sha256:a718e384…379a67c`；availability.json SHA256 `251D87BE…F4FCEE`、597 B；探针 1/20 剩 19 | **通过（仅可用性面）**；P135 inputs/availability.json（572 B、SHA256 `BBDFA6A0…31CA47`）为 gen 离线声明记录（`doDigest(..., "declared")`），**不能充当真实探针**，不替代 P124 读数 |
| ② secret/BYOK 禁闭与注入 | Windows 本机只读预检、零探针 | P124 §4 ② 读数：五键全 `PRESENT=False`；`ProofRail` MATCHES=0 | **R-1 不可执行**（不以可用性替代禁闭结论） |
| ③ host-auth `prfrail run` 端到端 | 真实 run 已提交并 dispatch（03 转录 §9 C2） | 终态 = step RUNNING→FAILED → task FAILED → chain FAILED（state-events 11 条）；终局串 = `AgentRunner launch identity unproven: AgentRunner replay store publication durability unproven: process identity publication: spawned process reclaimed (stopped)`；无 completed、无六事实、无 postflight | **未通过（fail-closed）**；归因 = `launch-identity`/`terminal-closure` 恒 `unproven` 恒拒（P141 独立门控），属契约预期拒绝点、不写作通过 |
| ④ 三态注入 | 无注入实验；真实 run 产物部分可观测 | stub.pid=3060（非空、5 B）、stub-child.pid 0 B（空）两态实测出现；缺失态未人为注入；六事实未完成 | **未执行（部分观测仅登记）** |
| ⑤ 计量可核对 | run 目录 usage.json | `{"calls":2,"tokens":123,"durationMs":5}`（39 B、SHA256 `4D51D872…1BF9AF953`）严格解码可做；cost-ledger（1781 B、SHA256 `3AABF622…E9171F`）reservedAmountMicros=1000 / settled=0 / unknownReserved=1000 ⇒ **无结算、无 R/C 摘要结算条目** | **部分（解码可、结算未达成），不判通过** |
| ⑥ 矩阵对照 | 真实 argv 已存在（03 转录 §9） | enforcement.json（1314 B、SHA256 `43B9B423…02DE5F29`）为 gen 离线声明记录（非真实探针）⇒ 无真实 enforcement 矩阵对照对象 | **未执行（如实）** |
| ⑦ 负例注入 | 未执行 | 无在途 run 注入超时/外部停止/日志截断；P135 回收（`stopped`）为 identity 拒绝后的回收路径、非负例实验；KL-4 未观测 | **未执行** |

## 6 新事实映射表（P135 提升腿 + P140/P141 → P1/P2/P3）

| 新事实 | 影响子面 | 旧态 → 新态 | 是否翻转 | 锚 |
|---|---|---|---|---|
| P135 `--agent-identity` 旗标（ADR-062 A1）+ 2026-12-26 真实使用 | P1 装配路径真实使用 | 假（`cli.go` 零改动、生产构造 current）→ 真（argv 显式 `dedicated:pfrail-agent`） | **翻转** | P131 §5.1 → 03 转录 §9 + anchor `identityWiring=dedicated` |
| 2026-12-26 真实 dispatch：permit 认领 + R 发布 + launch-intent 落盘 + dedicated spawn 成功 + 子进程真实运行 | P2 Step 6b 通过 | 假（从未在真实 run 执行）→ 真（anchor 落盘） | **翻转** | P124 §3/§6 → anchor + state-events |
| launch-identity 发布被拒（恒 unproven fail-closed）+ spawn 后回收 | P2 真实 dispatch 三事件后半 | 未达成 → 仍未达成 | 无翻转（维持假） | 终局串；无 `launches/identity.*` |
| 探针四腿全 OK（A/B/C/D） | P2 前提面（0 rights 观测 + 不回落） | 提升面 UNCOVERED → 实测达成 | **翻转** | 03 转录 §8 |
| P140 五名闭集 + P141 四发布点独立门控接线 | P3 ③ 归因 | 「生产无选择面/耐久门阻断」→「identity/closure 独立门控恒拒为设计预期」 | 归因更新（结论未翻） | P141 §3.2 |
| P141 c6slot L/T intent proven（`(windows, "")` 前提 P） | P2/P3 耐久前置 | launch-intent proven ⇒ spawn 被允许（本次实证）；identity 无条目恒 `unproven` 无翻转 | **部分翻转** | P141 §3.2；P140 §3.1 |
| P135 环境特权闭环（`SeAssignPrimaryTokenPrivilege`） | 新增环境前置面 | 缺特权 1314 → 授权 + 注销重登后四腿全 OK | **翻转（新登记对象）** | 03 转录 §2–§8 |

## 7 环境前置登记落点两案 + 登记草案全文（CN/EN 逐句等价）

### 7.1 案 A = `docs/CONTRACTS{,_EN}.md` 前置句（协议层）

- **(i) 理由与影响面**：该前置是 guard 派生机制的行为边界（缺特权 ⇒ 1314 fail-closed、不回落 current），与 CONTRACTS 身份观测域句「身份派生失败绝不回落操作员令牌」同层，放协议层可与既有纪律句相邻；影响面 = 契约权威文件 +1 句，⑦ 深水轮输入含契约 diff，G3(a.1) 镜像 + numstat 对称义务落在 CONTRACTS 对。
- **(ii) 精确插入锚点**：CN = `## 7. AgentRunner 与辅助消息通道边界` 标题行之后、首个段落之前；EN = `## 7. AgentRunner and Auxiliary Messaging Boundaries` 标题行之后、首个段落之前（CN/EN §7 首段内容不同，锚点取「标题行后、段前」同一位次，以磁盘原文为准，② 落盘前由 ③ 逐锚核）。
- **CN 草案全文**：

受管身份专用账户派生的平台前置：以 `dedicated` 身份启动受管进程时，调用方令牌须持有 `SeAssignPrimaryTokenPrivilege`；该特权在 Windows 默认只授予 LOCAL SERVICE 与 NETWORK SERVICE，Administrators 默认不持；缺失时受管进程启动以 `CreateProcessAsUserW` 的 1314 错误 fail-closed，绝不回落当前操作员令牌；环境处置 = 对该账户授予该特权并注销重登刷新登录令牌；其余受管身份相关特权未实测、不在此声明。

- **EN 草案全文**：

Platform prerequisite for dedicated managed-identity derivation: starting a managed process under a `dedicated` identity requires the calling token to hold `SeAssignPrimaryTokenPrivilege`; on Windows this privilege is granted by default only to LOCAL SERVICE and NETWORK SERVICE, and Administrators do not hold it by default; when missing, managed-process startup fails closed with `CreateProcessAsUserW` error 1314 and never falls back to the current operator token; environment remediation = grant the privilege to the account, then sign out and sign back in to refresh the logon token; other managed-identity privileges are not measured and are not asserted here.

- **(iii) 预期 numstat 与 G3(a.1)**：CN/EN 各 `+1/-0`（单句单行）；G3(a.1) 六形状镜像（标题序列不变、加粗/管道/反引号/空行数对称）。
- **(iv) 风险标注与推荐**：风险 = 契约层写入环境前置可能被读作协议义务扩张（草案已用「平台前置」限定、不新增拒绝语义）；触契约权威文件 ⇒ ⑦ 深水轮审契约 diff、与 P140/P141 修订同纪律；**若评审认定本句触安全信任边界 ⇒ 停报另立评审（P79 型）**。推荐位次 = 备选。

### 7.2 案 B = `docs/INSTALLATION{,_EN}.md` 环境前置节（安装文档层）

- **(i) 理由与影响面**：该事实是操作员环境要求（谁执行、怎么处置），安装指南本就是环境要求权威；不触 CONTRACTS ⇒ ⑦ 深水轮输入不含契约 diff、双语守恒面只落 INSTALLATION 对；与 P135 ADR-062 的「文档化边界」惯例同层（注：ADR-062 排除的是旗标文档化，本句是特权环境前置，属本片起跑消息点名的独立登记对象，不构成对 ADR-062 的改写）。
- **(ii) 精确插入锚点**：CN = §1.1 末段之后（「…而不是把原型界面冒充已交付功能。」句尾）、`## 2. 下载与离线核验` 之前；EN = §1.1 末段之后（「…instead of presenting a prototype interface as delivered functionality.」句尾）、`## 2. Download and Offline Verification` 之前。
- **CN 草案全文**：

### 1.2 受管身份提升运行的特权前置

以 `dedicated` 身份启动受管进程（提升运行）时，提升令牌须持有 `SeAssignPrimaryTokenPrivilege`；该特权在 Windows 默认只授予 LOCAL SERVICE 与 NETWORK SERVICE，Administrators 默认不持；缺失时受管进程启动以 `CreateProcessAsUserW` 的 1314 错误 fail-closed，绝不回落当前操作员令牌；环境处置 = 授予该特权（LSA 授权）并注销重登刷新登录令牌；其余受管身份相关特权未实测、不在此声明。

- **EN 草案全文**：

### 1.2 Privilege Prerequisite for Elevated Managed-Identity Runs

Starting a managed process under a `dedicated` identity (elevated run) requires the elevated token to hold `SeAssignPrimaryTokenPrivilege`; on Windows this privilege is granted by default only to LOCAL SERVICE and NETWORK SERVICE, and Administrators do not hold it by default; when missing, managed-process startup fails closed with `CreateProcessAsUserW` error 1314 and never falls back to the current operator token; environment remediation = grant the privilege (LSA authorization), then sign out and sign back in to refresh the logon token; other managed-identity privileges are not measured and are not asserted here.

- **(iii) 预期 numstat 与 G3(a.1)**：CN/EN 各 `+3/-0`（标题行 + 空行 + 段落单行）；G3(a.1) 镜像 = 标题级别序列新增同级 `###`、六形状对称。
- **(iv) 风险标注与推荐**：风险 = 安装文档层权威性低于契约层（若未来准入判据需引用特权存在性，须另立协议修订）；不触安全信任边界（只记录实测行为与操作处置，不改变信任边界）。**推荐位次 = 主推**（理由：非 wire/状态机协议语义；波及面最小；③/⑦ 核对面最小）。

### 7.3 措辞边界核对（两案共用）

只写实测兑现的 `SeAssignPrimaryTokenPrivilege`；Windows 默认仅授 LOCAL SERVICE / NETWORK SERVICE、Administrators 默认不持；缺特权 ⇒ 1314 fail-closed、不回落 current；环境处置 = 授权 + 注销重登。`SeIncreaseQuotaPrivilege`（whoami 已观测在提升令牌中）**不写入草案**（非本片新兑现）；其余特权未实测、草案显式写「未实测、不声明」防过度宣称。两案草案 CN/EN 逐句等价（六分句一一对应）、行数对称、无「数字 + 行」措辞、无未转义管道。

## 8 P122 风险兑现闭环登记形态（OB-167 vs 台账注记）

| 形态 | 形态描述 | 优点 | 风险 | 推荐 |
|---|---|---|---|---|
| OB-167 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` §12.4 新增 OB-167 行（编号预告已定）；四要素 = 裁决人（用户）/ 日期（2026-12-26）/ 理由（P122 预登记风险经 P135 提升腿部分兑现并闭环）/ 依据（本起跑消息 + 03 转录 + 探针四腿 + LSA 授权/重登/secedit 读数）；现象 = 提升令牌缺 `SeAssignPrimaryTokenPrivilege` ⇒ 1314；实测兑现范围**仅** `SeAssignPrimaryTokenPrivilege` 一项；其余特权未实测（明写）；OB max 166→167 | 编号已预告；独立可检索；与 P122 风险行可双向锚定 | 占用 OB 号；须与 ⑦ 降档登记共用编号空间 | **主推**（编号已预告 + 四要素齐备） |
| 台账注记 | 并入 `docs/t027/REMAINING_SLICES{,_EN}.md` P142 段（拟句见下） | 轻量、不占号、与 P142 段一体 | 检索性弱；与 P122 行缺双向登记 | 备选 |

- 台账注记拟句（CN，EN 同义镜像，停点 1 裁定该形态时落盘）：`P122 预登记「权限与特权缺失 Medium+」经 P135 提升腿部分兑现并闭环：实测兑现范围仅 SeAssignPrimaryTokenPrivilege（缺该特权 ⇒ CreateProcessAsUserW 1314 fail-closed；环境处置 = LSA 授权 + 注销重登）；其余特权未实测，不作闭环宣称。`
- **编号协调（须停点 1 一并裁定）**：⑦ 降档登记四要素推荐并入 ADR-068（不占 OB 号）；若 P122 闭环取 OB-167，则 ⑦ 降档不另占 OB；若 P122 闭环取台账注记，OB-167 号位释放（⑦ 降档是否改用 OB-167 由停点 1 裁定）。两种组合均不产生编号冲突。

## 9 证据包方案（`docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/`）

### 9.1 拟复制入库清单（源 → 目标；原件 SHA256 引用，tmp 工作集零改动）

| 源（tmp/P135-S2-REAL-DISPATCH-PILOT/） | 目标（证据包内） | 字节 | 原件 SHA256（大写） |
|---|---|---|---|
| `03-real-dispatch-transcript-rerun-20261226.txt` | `03-p135-elevated/03-transcript-20261226.txt` | 30752 | `4CCF8B691961961D5D568A8BB0E4E12F2CDA262F3E4EB7C4EDA134FBF7C37CE1` |
| `02-real-dispatch-transcript-rerun-20261224.txt` | `03-p135-elevated/02-transcript-20261224.txt` | 9435 | `1069F5398E07E5161DD25C83E6E51D2032157EB6C46B08A85E362DABA13D7695` |
| `probe/main.go` | `03-p135-elevated/probe-main.go` | 5023 | `2E08FB5F0F9BA75269743A66E707D983775A868D9AAB9A3D7C19045AEAF732F6` |
| `acl-state-rerun7/apply-result.json` | `03-p135-elevated/acl-apply-result.json` | 2566 | `D2E3A7FB8C5340D6582D45D1512B2BCFF4CD270CB160C712259D4EA9DAC77C12` |
| `acl-state-rerun7/revert-result.json` | `03-p135-elevated/acl-revert-result.json` | 1845 | `7F54C4E80EF83472F0D7E52C586DED5FF39420867755C1D4542871281A14F697` |
| `acl-state-rerun7/revert-diff.txt` | `03-p135-elevated/acl-revert-diff.txt` | 26 | `F3777C06E6C0E1B381AB796D46B8A1E5D8BC5014E98659F73CB14E3D8567C706` |
| `acl-state-rerun7/baseline.json` | `03-p135-elevated/acl-baseline.json` | 待 ② 落盘时实测 | 待 ② 落盘时实测 |
| `real-tree/run-root/events/state-events.jsonl` | `03-p135-elevated/run-root/state-events.jsonl` | 6153 | `0913F7DDB56147BBB5DF0043F3D6F7C4DD5507811BBD0E3186C02269D042B97F` |
| `real-tree/run-root/agent-runner-policy/task-dispatch.code-dispatch.1.anchor.json` | `03-p135-elevated/run-root/policy-anchor.json` | 533 | `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333` |
| `real-tree/run-root/agent-runner-policy/task-dispatch.code-dispatch.1.policy.json` | `03-p135-elevated/run-root/policy-body.json` | 待 ② 实测 | 待 ② 实测 |
| `real-tree/run-root/managed-process.identity.json` | `03-p135-elevated/run-root/managed-process.identity.json` | 44 | `D4E8705B52A62F485BE3D2454549C5BFAE9E946F0DA5ECA3B655455B4A3E02F2` |
| `real-tree/run-root/agent-runner-replay/ownership.json` | `03-p135-elevated/run-root/ownership.json` | 316 | `4CEA65E498419B7941BE86E8808CF93988633BC55E34B6DB7045952098679409` |
| `real-tree/run-root/agent-runner-replay/prebuild-set.jsonl` | `03-p135-elevated/run-root/prebuild-set.jsonl` | 264 | `3C55FDBC1A59281B2E3847A56C04B7992B3774E858B87FE9755D144CDEB98497` |
| `real-tree/run-root/agent-runner-replay/requests/request.request-p135-real.jsonl`（槽，二进制头 `PRSLOT1` + 8 字节小端 payloadLen） | 按字节复制（`.slot` 后缀） | 1141 | `B2CD5DCC5535E1761B5CC2C770653A3173A6A0956C603952CB8FF5403B2FAFE1` |
| `real-tree/run-root/agent-runner-replay/launches/intent.request-p135-real.jsonl`（槽） | 按字节复制（`.slot` 后缀） | 831 | `1ED8F22FD898CC720E63C43D32F238FE7A49CBEC80405C2889FA2CD8D66DA6DE` |
| `real-tree/run-root/agent-runner-replay/completions/completion.request-p135-real.jsonl`（空槽） | 按字节复制（`.slot` 后缀） | 16 | `A9B0B63E8010F12860BC0C1D7440692ED301A678B0B0323CDABEA8EB38615CC1` |
| `real-tree/run-root/agent-runner-replay/terminals/terminal-intent.request-p135-real.jsonl`（空槽） | 按字节复制（`.slot` 后缀） | 16 | `A9B0B63E8010F12860BC0C1D7440692ED301A678B0B0323CDABEA8EB38615CC1` |
| `real-tree/run-root/agent-runner-replay/runs/request-p135-real/usage.json` | `03-p135-elevated/run-root/runs/usage.json` | 39 | `4D51D872AAF586199A7D77DC5B623D83C2C58D36E94D62A2872984D1BF9AF953` |
| `real-tree/run-root/agent-runner-replay/runs/request-p135-real/events.jsonl` | `03-p135-elevated/run-root/runs/events.jsonl` | 45 | `4FAFB99CD4A2B5D910B7998711EF3F1FAA7357D4A5944FE288083F0A9DD5DEC1` |
| `real-tree/run-root/agent-runner-replay/runs/request-p135-real/stub.pid` | `03-p135-elevated/run-root/runs/stub.pid` | 5 | `B12CBA1EB93E77EBDB23D36D57E8B008F9527C1A3D8FFF88D2338A7CC4C62B9E` |
| `real-tree/run-root/agent-runner-replay/runs/request-p135-real/stub-child.pid` | `03-p135-elevated/run-root/runs/stub-child.pid` | 0 | `E3B0C44298FC1C149AFBF4C8996FB92427AE41E4649B934CA495991B7852B855` |
| `real-tree/run-root/agent-runner-replay/runs/request-p135-real/logs/stdout.log` 与 `stderr.log` | `03-p135-elevated/run-root/runs/logs/` 各一份 | 23 各 | 均 `4FB6D740CB144AA9A1263080025622FC1A4AD50EDAABA6C2EC74F73846E417B2` |
| `real-tree/run-root/cost-ledger.json` | `03-p135-elevated/run-root/cost-ledger.json` | 1781 | `3AABF62282D04F3B1BC025B064728595FF0519CBEBF78F8054FB65C558E9171F` |
| `real-tree/run-root/authorization-ledger.jsonl` | `03-p135-elevated/run-root/authorization-ledger.jsonl` | 923 | `E50CB9B93FE5A4E33A1A485439CE1D86EBAA77D2092EA41002930F6085C38292` |
| `real-tree/run-root/leases/ws-f3088aa7eb83abe49bb0c420.lease.json` | `03-p135-elevated/run-root/lease.json` | 414 | `99F676AD67901E28D31A358A9BA4074C52157FD476DE392D4BC95D2010F698EC` |
| `inputs/chain.json` / `enforcement.json` / `availability.json` / `request.json` | `03-p135-elevated/inputs/` 各一份 | 1093 / 1314 / 572 / 1298 | `E0984BB8…` / `43B9B423…` / `BBDFA6A0…` / `32F6FACB…`（全串见步骤 0 锚点） |
| `inputs/probe-permit6.marker` | `03-p135-elevated/inputs/probe-permit6.marker` | 153 | `A91B7550973AA64C033BBDA990686A22E839FFFD94D0C7F0E93F7C3BFB6896E0` |

### 9.2 「原件引用 + tmp 工作集零改动」证明法与瑕疵登记

- **复制证明法**：② 复制前对每件记录源路径 + 大小 + SHA256（步骤 0 锚点已录），复制后逐件重算 SHA256 与原件相等即证明只读字节复制；`MANIFEST.md` 与 `SHA256SUMS.txt` 同轮重算（G8-a/G8-b）。
- **对账件**（必做）：新增 `03-p135-elevated/slot-payloadlen-reconciliation.md`，落「磁盘实测槽位表」：R 槽 payloadLen=1125、launch-intent 槽 payloadLen=815、completions 与 terminal-intent 槽 payloadLen=0（16 B 空槽、SHA256 相同）。
- **转录件瑕疵如实登记**（写入对账件 + 报告 §残余）：(i) 03 转录 §0/§11 声称「R+C+terminal-intent 落盘」与磁盘不符——磁盘上 completions 与 terminal-intent 均为 16 B 空槽，实际有 payload 的只有 R 与 launch-intent；(ii) §1 首轮 C2 逐字输出缺失（转录件自述待操作员从终端历史补录）；(iii) §12 说明不涉仓库文件改动。三处均以磁盘槽位表 + 终局 JSON 为准引用，不采转录件过度声称。
- **终局 JSON 件**：C2 终局输出原文（03 转录 §9 围栏内 JSON）可作为 `03-p135-elevated/final-error.json` 派生件落盘（派生自转录件，注明出处节号与原件 SHA256）。
- **tmp 工作集零改动**：`tmp/P135-S2-REAL-DISPATCH-PILOT/` 只读复用；⑧c 只清本片 `tmp/P142-S2-SG8-REVALIDATION-3/`，不清 P135 工作集；porcelain 0 证明见 ⑨ 门禁。

## 10 ⑦ 锁定复核（用户 2026-12-26 同轮裁定，已锁定，不重开）

- 锁定值 = `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max **M 档 1+2**（1 终审 + 2 复审，第 2 次复审收窄输入）+ `Gemini 4 Neon (copilot)` Extra High 交叉 1（§5.2 组合条款、双腿同环排期）。
- 与 §7.5 字面差异：本片分级 = M 中高风险；§7.5 M 档行 = 1+2、高风险/L 档行 = 1+4。起跑消息口径 = 本片语义同 P121/P124/P131 同类（S-G8 门禁判据验证 + 真实候选类判定，历次同类片 ⑦ ≥1+3：P124 深度档 1+3、P131 1+4），按高风险行 1+4 字面衡量则 1+2 属降档。**本方案书只记录两口径并存的事实**（M 档行字面合规 vs 高风险行字面降档），不代裁；登记按起跑消息裁定口径执行。
- OB-37 元规则登记四要素（拟并入 ADR-068 或独立 OB，形态交停点 1）：裁决人 = 用户；日期 = 2026-12-26；理由 = 预算背景（本月 Copilot Max 已用 99%、额外预算 0%）+ 用户同轮裁定锁定；依据 = 本起跑消息同轮裁定原文。如实标注 = 「本片 ⑦ 低于 §7.5 高风险行字面标准、系用户直接裁定、不得作先例」。
- 预算背景 = 本月 Copilot Max 已用 99%、额外预算 0%；不重开除非用户另裁。
- ② 整改角色临时升级条款：仅当 ⑦ 复审额度用尽且残余问题缺口较大且裁定需派 ② 时触发；须 ADR-068 登记（比照 ADR-061/063/064/065/066/067）、下不为例、不得作先例、回执如实标注。

## 11 双语等价与守恒计划（候选 b）

- 报告对 `p142-s2-sg8-revalidation-3{,_EN}.md`：逐句镜像、六形状全等（行数/加粗/管道/反引号/空行/标题序列）、numstat 对称（`+N/-0` 对 `+N/-0`）。
- 登记落点对：案 A ⇒ CONTRACTS CN/EN 各 `+1/-0`；案 B ⇒ INSTALLATION CN/EN 各 `+3/-0`；两案草案已按逐句等价成稿（§7）。
- 台账 P142 段 / DEV_PLAN P1.9 / ADR-068 / OB-167（如裁定）各对 numstat 对称。
- G3(a.1) 镜像（登记草案插入位）；G4b newCjk 预检 + `unknown=[]`（新字改写规避、绝不扩白名单，触发即停报）；G6-4 规避「数字 + 行」与计数型措辞；DR-23 观察中（再现同断言串仅如实登记）。

## 12 波及面与文档同步清单（候选 c）+ 显式零改动清单

- **必改（§七 全清单）**：报告对 `docs/validation/p142-s2-sg8-revalidation-3{,_EN}.md`；证据包 `docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/`（MANIFEST + SHA256SUMS 同轮）；台账 `docs/t027/REMAINING_SLICES{,_EN}.md` P142 段（候选转正 + 状态行 + 完成记录；P122 闭环注记若裁定该形态则并入）；`docs/DEV_PLAN{,_EN}.md` P1.9 追加 P142 条目；`docs/ADR_REGISTER{,_EN}.md` ADR-068（必登记：本片立项 + 停点 1 裁定 + ② 升级条款 + ⑦ 降档四要素按裁定形态）；登记落点二选一（`CONTRACTS{,_EN}.md` 或 `INSTALLATION{,_EN}.md`，未选者零改动）；OB-167（若裁定 OB 形态）；`tools/gates/cjk-newwords.txt`（按需，unknown 即停报）。
- **显式零改动清单（逐件列全）**：准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md`（v1.99）；门表 `docs/validation/s1-exit{,_EN}.md`；`schemas/` 与 fixtures（157）；`tools/gates/**` 判据本体；生产代码 `internal/**`；v119 及更早快照（冻结）；P114–P141 报告对与证据包（冻结不追改；含 P136 rig、P139 证据、P140/P141 证据）；README、`OPERATIONS{,_EN}.md`、`ARCHITECTURE` / `BUSINESS_WORKFLOWS`（连带波及 ⇒ 停报）、`SECURITY`（触信任边界 ⇒ 停报）、`DOCUMENTATION_PLAN{,_EN}.md`、`S1_SUPPORT_MATRIX` / `S1_RELEASE_NOTES`；sessbridge；`tmp/P135-S2-REAL-DISPATCH-PILOT/`（只读复用）；`.github`（含 copilot-instructions）。

## 13 环境确认（候选 d）+ 轮次确认（候选 e）

- **环境**：Windows 本机；不开 Ubuntu VM、不开网络代理；探针 0；无新提升腿（P135 提升腿证据只读引用、不重跑）；`GOOS=linux go vet` 对向覆盖编译面，CI ubuntu 腿（含 Race 腿）补真实测试；Linux 半面结论引用既有证据。
- **轮次（起跑口径，只确认不加轮）**：主控 `DeepSeek V4.1 Flash (deepseek)` Max 全程一档；① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1（单案不双打，本片即本次 1 读）；② `prfrail-implementer` + Flash **必派**（登记实施片）+ 临时升级条款（§10，须 ADR-068）；③ `prfrail-tester` + Flash **必派 ≥1**（G7-g）；⑤ `deep-reasoner` + V4 Pro 1+1；⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 **必做**；盲审必抽 1 次（触「身份」触发词 = S-G8 判定式 P2 身份语义 + Step 6b + launch-identity；⑦ 前、不附清单、另计 +1、Codex 常规档、不推进窗口）；⑦ 见 §10；⑧ `prfrail-documenter` + Flash 实派；批量辅助 `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3 实派（batch1 判定式逐因子/门表/台账核对、batch2 双语镜像、batch3 台账/DEV_PLAN/ADR 一致性；未派如实登记）；探针 0；K3.1 Pro 不派。

## 14 残余风险、停止条件与越界点

| 残余风险 | 等级 | 处置 |
|---|---|---|
| P1 首翻真依赖三锚（旗标解析 + anchor 字段 + 转录 argv），任何一锚漂移即回退 | Medium | ③ 逐锚核对 + ⑧a 报告显式列三锚 |
| P2 0-rights 主锚（acl-state-rerun7 + anchor）与历史准入文件（runRoot 指向已删目录，R-7-4）并存 | Medium | 报告以 rerun7 为主锚、历史文件只作参照并注记 |
| 转录件瑕疵（§0/§11 过度声称、§1 缺句） | Medium | 对账件 + 报告 §残余如实登记（§9.2） |
| 推翻条件④ 首命中 ⇒ 断言推翻、S-G8 维持 blocked | High（表述面） | 报告显式写「维持 blocked、不宣称解锁」；结论交停点 1 裁定 |
| 反例③ 口径漂移（议题③ 未契约化） | Medium | 沿用 P124 裁定 b 口径并注记候选议题 |
| ⑦ M 档 1+2 与高风险行 1+4 两口径并存 | Medium | 按起跑消息口径登记降档四要素（§10）；不重开 |
| 案 A 若触安全信任边界 | Medium+ | 停报另立评审（P79 型） |
| 编号协调（OB-167 与 ⑦ 降档登记共用编号空间） | Low | §8 协调案交停点 1 |
| DR-23 观察中（同断言串再现仅如实登记） | Low | 如实登记 |

- **停止条件（起跑消息〇 八条）**：越界即停报——不自行解锁 S-G1/S-G8；不改门表；不改准则（v1.99）；不改 schemas/fixtures（157）；不改 `tools/gates/**` 判据本体；零生产代码 `internal/**`；不改 P114/P121/P124/P125/P131/P140/P141 报告对与证据包（冻结）；tmp/P135 工作集零改动；不代执行提升腿；不 commit/push；不做 gitee；全档不得加轮（② 升级条款唯一例外且须 ADR-068 登记）；不得自动代裁；探针 0；不宣称解锁。
- **越界点**：登记落点之外任何 docs 文件连带波及（ARCHITECTURE/BUSINESS_WORKFLOWS/SECURITY/OPERATIONS 等）即停报；G4b unknown 非空即停报；③ 核对发现判定式真值翻转证据链有误即停报。

## 15 停点 1 五项候选（a–e：推荐 + 风险标注，不代裁）

- **a 复验方案书**（判定式逐因子重算表 + 四反例/四推翻条件核查表 + 七项口径逐行现状 + 新事实映射 + 登记落点两案与草案全文 + P122 闭环形态 + 证据包方案 + ⑦ 锁定复核）：**推荐采纳本文**；风险 = 判定式内部形态首次翻转（P1 首真、P2 部分真、推翻条件④ 首命中）须 ③ 逐锚核对；S1 对照件子面口径漂移如实标注；登记落点**推荐案 B**（§7.2）、P122 闭环**推荐 OB-167**（§8）、⑦ 降档四要素**推荐并入 ADR-068**（§10）。
- **b 双语等价与守恒计划**：**推荐采纳 §11**；风险 = 案 A 选中则契约对镜像义务落在 CONTRACTS（⑦ 深水轮审契约 diff）；两案草案已逐句等价成稿，② 落盘前 ③ 逐锚核。
- **c 波及面与文档同步清单**：**推荐采纳 §12**；ADR-068 必登记；未选登记落点零改动；显式零改动清单逐件对证。
- **d 环境确认**：**确认 §13 环境项**；无新提升腿、探针 0、不开 VM/代理；P135 提升腿证据只读引用。
- **e 轮次确认**：**确认 §13 轮次项**；② 必派 + 升级条款（须 ADR-068、不得作先例）；GLM ×3 实派；盲审必抽 1；全档不加轮。

## 16 结论

判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = **false**（P1 = 真、P2 = 假、P3 = 假；P1 为首次三子面全真，P2 因 launch-intent→identity 未达成与 S1 对照件子面未满足而保持假，推翻条件④ 首次命中）；S-G8 维持 blocked、本片不宣称解锁、门表零改动；即使逐因子全真也仅进入可重评面。环境前置登记草案、P122 闭环形态、证据包方案与 ⑦ 锁定复核均已呈列，采纳权在停点 1 用户裁定。

DESIGN: DONE
