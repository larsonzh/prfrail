# P142 停点 1 五项候选（主控汇总 · 只给推荐 + 风险标注，不得自行裁定）

> 性质：停点 1 真实停点候选回执；全部结论待用户 2026-12-26 裁定。① 复验方案书原文见 `01-plan/01-proposal-r1.md`（① = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`；回执 `tmp/P142-S2-SG8-REVALIDATION-3/06-dispatch-receipts/01-design.json`）。本文件不复制方案书全文，仅汇总候选、推荐与风险标注，并附主控对磁盘事实的补充核对。

## 候选 a：复验方案书（判定式逐因子重算表 + 四反例/四推翻条件逐条核查表 + 七项口径逐行现状 + 新事实映射 + 环境前置登记落点两案与草案全文 CN/EN + P122 风险兑现闭环登记形态 + 证据包方案 + ⑦ 锁定复核）

- **推荐**：采纳 `01-proposal-r1.md` 的推荐组合：
  - **判定式结论（如实）**：`S-G8-unlockable := P1 ∧ P2 ∧ P3` = **false**。逐因子：**P1 = 真**（三子面全真：guard `StartManaged` 身份派生 + 观测切换为受管身份（P127）+ 装配路径真实使用（P135 `--agent-identity` 旗标 + 2026-12-26 真实 run `--agent-identity dedicated:pfrail-agent`；policy anchor `identityWiring=dedicated`、`identityWriteProof` 非空））；**P2 = 假**（0 rights 预检面与 Step 6b 通过已实证，但「真实 dispatch 三事件」的 `launch-intent→identity` 未达成：launch-intent 已发布、spawn 成功（pid=3060）、子进程真实运行，launch-identity 发布被拒（恒 `unproven` fail-closed、无 `launches/identity.*`）且子进程被回收（`spawned process reclaimed (stopped)`）；另「S1 对照件复测摘要仍为 sha256:3bc7b850…7fe5eb」子面受 FileID 根因影响结构性不可满足（P124 已改口径为同实例确定性 + 拒因恒同，属候选议题③口径漂移），如实记为不成立）；**P3 = 假**（① 通过（引用 P124 既有读数；P135 inputs/availability.json 是 gen 离线声明记录、不能充当真实探针）；② R-1；③ 未通过（终态 chain FAILED、无 completed/六事实/postflight）；④ 未执行（stub.pid=3060 非空、stub-child.pid 0 B 空两态部分观测，缺失态未注入）；⑤ 部分（usage.json 严格解码可、cost-ledger settled=0 无结算）；⑥ 未执行（enforcement.json 为 gen 离线声明，无真实矩阵对照对象——**主控注**：`agentRunnerValidateEnforcementArgv` 对照门在本次真实 argv 上实际通过、准入被接受，是否按「矩阵对照准入接受」判通过存在二义，留 ③ 复核）；⑦ 未执行）。
  - **四反例**：① 守恒成立（按新事实口径重写：「零 dispatch」子句已失效；新表述 = 前提缺失 ⇒ 恒拒、零放行、不回落；P135 特权缺失 1314 恒拒 + identity 缺失恒拒 + 回收）；② 身份回归成立（特权缺失时 A/B/D 报 1314、C current OK；派生失败绝不回落）；③ S1 同身份对照成立（按 P124 裁定 b 口径：同实例确定性 + 拒因恒同；跨实例摘要恒等结构性不可行，议题③ 未契约化）；④ 平台等价成立（全 Windows 本机面、无跨主机等价声称）。
  - **四推翻条件**：①②③ 未命中；**④ 首次命中**（Step 6b 已通过（anchor 落盘）而七项中多项仍不可执行/未达成）⇒ 按 P114 §4 原文「任一成立 ⇒ 断言推翻、S-G8 维持 blocked」；报告须显式写「断言推翻、S-G8 维持 blocked、不宣称解锁」，结论交停点 1 裁定、不自行改门表。
  - **环境前置登记落点两案**（草案全文见方案书 §7）：
    - **案 A = `docs/CONTRACTS{,_EN}.md` 前置句（协议层）**：插入 `## 7. AgentRunner 与辅助消息通道边界`（EN `## 7. AgentRunner and Auxiliary Messaging Boundaries`）标题行之后、首段之前；CN/EN 各新增 1 段（预计 numstat 实际可能为 `+2/-0`，含段间隔空行——以 ② 落盘后实测为准，两侧必须对称）；内容 = 仅 `SeAssignPrimaryTokenPrivilege` 平台前置（Windows 默认仅授 LOCAL SERVICE / NETWORK SERVICE、Administrators 默认不持；缺失 ⇒ `CreateProcessAsUserW` 1314 fail-closed、绝不回落 current；环境处置 = 授予 + 注销重登刷新登录令牌；其余特权未实测不声明）。风险：触契约权威文件 ⇒ ⑦ 深水轮审契约 diff；若评审认定触安全信任边界 ⇒ 停报另立评审。
    - **案 B = `docs/INSTALLATION{,_EN}.md` 环境前置节（安装文档层）**：在 §1.1 末段之后、`## 2` 之前新增 `### 1.2`（EN `### 1.2 Privilege Prerequisite for Elevated Managed-Identity Runs`）；CN/EN 各 `+3/-0`（标题 + 空行 + 段落行）；内容同上（仅实测兑现范围）。风险：文档层权威性低于契约层（未来若准入判据需引用特权存在性须另立协议修订）；不触安全信任边界。
    - **推荐：案 B（主推）**（波及面最小、不触契约 diff、③/⑦ 核对面最小）；两案均把措辞限定在实测范围，`SeIncreaseQuotaPrivilege` 实测已在提升令牌中（whoami 观测）不写入为「本片新兑现」，其余特权明写未实测。
  - **P122 风险兑现闭环登记形态**：**推荐 OB-167**（编号预告已定；四要素齐备：裁决人 = 用户 / 日期 = 2026-12-26 / 理由 = P122 预登记风险经 P135 提升腿部分兑现并闭环 / 依据 = 本起跑消息 + 03 转录 + 探针四腿 + LSA 授权/重登/secedit 读数；现象 = 提升令牌缺 `SeAssignPrimaryTokenPrivilege` ⇒ 1314；实测兑现范围仅该一项；其余特权未实测；OB max 166→167）；备选 = 台账注记并入 P142 段（方案书 §8 已给拟句）。编号协调：⑦ 降档四要素推荐并入 ADR-068（不占 OB 号）；若 P122 取台账注记形态，OB-167 号位释放、⑦ 降档是否占用由用户裁定（两组合均无编号冲突）。
  - **证据包方案**：`docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/03-p135-elevated/` 复制入库 P135 关键证据（03 转录件、02 转录件、probe/main.go、ACL rerun7 apply/revert/diff/baseline、run-root 终态工件（含槽文件按字节复制）、inputs 关键件、探针输出节）；原件 SHA256 引用（步骤 0 锚点已录；tmp 工作集零改动）；新增槽位 payloadLen 对账件 `slot-payloadlen-reconciliation.md` 如实登记转录件瑕疵（§0/§11「R+C+terminal-intent 落盘」与磁盘不符——磁盘仅 R 槽与 launch-intent 槽有 payload，completions 与 terminal-intent 为 16 B 空槽、payloadLen=0、SHA256 相同；§1 缺首轮 C2 逐字输出；§12 不涉仓库改动）；终局 JSON 派生件注明出处。
  - **⑦ 锁定复核**：已锁定案 B = `GPT-6.2 Sol (copilot)` Max **M 档 1+2**（1 终审 + 2 复审；第 2 次复审收窄输入）+ `Gemini 4 Neon (copilot)` Extra High 交叉 1（§5.2 组合条款、双腿同环排期）；低于 §7.5 高风险行 1+4 字面标准 ⇒ 属降档，按 OB-37 元规则四要素登记（拟并入 ADR-068）；如实标注「本片 ⑦ 低于高风险行字面标准、系用户直接裁定、不得作先例」；预算背景 = 本月 Copilot Max 已用 99%、额外预算 0%；不重开除非用户另裁。
- **风险标注**：判定式内部形态首次翻转（P1 首真、P2 部分真、推翻条件④ 首命中）须 ③ 逐锚核对（cli.go 旗标解析 + anchor 字段 + 转录 argv 三锚；acl-state-rerun7 为主锚、P133 准入状态文件 runRoot 指向已删 P133 目录（R-7-4）只作参照）；转录件瑕疵须落对账件；⑥ 判读二义待 ③ 复核；案 A 若触安全信任边界 ⇒ 停报另立评审；提案中「预期 numstat +1/-0」与插入形状（段前需空行）可能为 `+2/-0`，② 落盘后以实测对称数为准。

## 候选 b：双语等价与守恒计划

- **推荐**：采纳方案书 §11：报告对逐句镜像、六形状全等、numstat 对称（`+N/-0` 对 `+N/-0`）；登记落点对按裁定：案 A ⇒ CONTRACTS CN/EN 对称；案 B ⇒ INSTALLATION CN/EN 对称；台账 P142 段 / DEV_PLAN P1.9 / ADR-068 / OB-167（如裁定）各对 numstat 对称；G3(a.1) 镜像、G6-4/G4b 规避（unknown 即停报、不扩白名单）。
- **风险标注**：案 A 若落 CONTRACTS 则新增 G3(a.1) 镜像义务落在 CONTRACTS 对（历史非同位镜像，按既有口径只要求 numstat 对称）；两案草案须由 ③ 逐锚核（CN/EN 插入位 + 行数对称）。

## 候选 c：波及面与文档同步清单

- **推荐**：按起跑消息 §七 全清单：报告对 `docs/validation/p142-s2-sg8-revalidation-3{,_EN}.md`；证据包 `docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/`（MANIFEST + SHA256SUMS 同轮）；台账 P142 段（候选转正 + 状态行 + 完成记录；P122 闭环若裁定台账注记形态并入）；`docs/DEV_PLAN{,_EN}.md` P1.9 P142 条目；`docs/ADR_REGISTER{,_EN}.md` ADR-068（本片立项 + 停点 1 裁定 + ⑦ 降档四要素 + ② 升级条款如触发）；登记落点二选一（未选者零改动）；OB-167（若裁定）；`tools/gates/cjk-newwords.txt`（按需）。显式零改动：准则 v1.99、门表 s1-exit、schemas/fixtures（157）、`tools/gates/**` 判据本体、生产代码 `internal/**`、v119 及更早快照、P114–P141 报告对与证据包（冻结）、README、OPERATIONS、ARCHITECTURE / BUSINESS_WORKFLOWS、SECURITY、DOCUMENTATION_PLAN、S1_SUPPORT_MATRIX / RELEASE_NOTES、sessbridge、tmp/P135 工作集、.github。
- **风险标注**：ADR-068 必登记；未选登记落点零改动须 ⑨ 机械核对；临时件仅 `tmp/P142-S2-SG8-REVALIDATION-3/`（⑧c 前只增不删）。

## 候选 d：环境确认

- **推荐**：确认 Windows 本机、不开 Ubuntu VM、不开网络代理、探针 0、无新提升腿（P135 提升腿证据只读引用、不重跑）；`GOOS=linux go vet` 对向覆盖编译面 + CI ubuntu 腿（含 Race 腿）补真实测试；⑨ = 三作用域 `TOTAL_FAIL=0` + SELFTEST 849 起 + gofmt/build/vet/linux vet/`go test ./...` + `go test -tags c6slot`（Windows 本机 c6slot 构建面聚焦）+ npm contracts（157）+ 双语六形状 + numstat 对称 + G4b `unknown=[]`。
- **风险标注**：本片零生产代码改动 ⇒ 构建面聚焦照旧；c6slot 聚焦若涉时延按实际读数如实登记。

## 候选 e：轮次确认

- **推荐**：确认起跑消息固定的模型与审查链：主控 Flash Max 全程一档；① V4 Pro 1+1（已用 1 读，余 1 = 停点整改后复核）；② `prfrail-implementer` + Flash 必派（登记实施片）+ 临时升级条款（须 ADR-068、不得作先例）；③ `prfrail-tester` + Flash 必派 ≥1（G7-g）；⑤ `deep-reasoner` + V4 Pro 1+1；⑥ `independent-reviewer` + MAI Code 2 Flash ≤3 必做；盲审必抽 1 次（触「身份」触发词——S-G8 判定式 P2 身份语义 + Step 6b + launch-identity；⑦ 前、不附清单、另计 +1、Codex 常规档；不推进窗口）；⑦ 案 B（Sol Max M 档 1+2 + Neon Extra High 交叉 1 同环）；⑧ `prfrail-documenter` + Flash 实派；GLM ×3 实派；探针 0；K3.1 Pro 不派；全档不得加轮（② 升级条款唯一例外且须 ADR-068 登记）。
- **风险标注**：⑦ 的低高风险行字面降档已按 OB-37 四要素登记（ADR-068）、不得作先例；⑥ ≤3 用尽未 PASS 即停报。

## 主控补充核对（磁盘事实，供停点 1 裁定参考）

1. 步骤 0 锚点已实测核对：HEAD = origin/main = `b660943`；porcelain 0；准则 v1.99；SELFTEST 849/849；三作用域 index/tree changed=0、ci changed=4 均 `TOTAL_FAIL=0`；滚动窗口 v117=279 / v118=303 / v119=327（no-tail）；ADR 67 / OB 166 / DR 23 / 顺延 33；P141 报告对 no-tail=470 / P140=316；c6slot 证据 3 条；sessbridge 零改动；tmp 顶层四件（含本片 tmp）。
2. P135 槽位磁盘实测：requests 槽 1141 B（payloadLen=1125）、launches/intent 槽 831 B（payloadLen=815，launch receipt）、completions 槽 16 B（payloadLen=0）、terminals/terminal-intent 槽 16 B（payloadLen=0）；无 `launches/identity.*`、无 terminal-closure；state-events 11 条终态 FAILED；cost-ledger 与 inputs 逐字节相同（settled 0）；03 转录件 §0/§11 的「R+C+terminal-intent 落盘」与磁盘不符（如实登记、不采信其过度声称）。
3. 案 A 锚点核对：`docs/CONTRACTS.md` 的 `## 7. AgentRunner 与辅助消息通道边界` 在 :210、`docs/CONTRACTS_EN.md` 的 `## 7. AgentRunner and Auxiliary Messaging Boundaries` 在 :202（两处均标题后空行接首段）；案 B 锚点核对：INSTALLATION CN §1.1 末句「…而不是把原型界面冒充已交付功能。」/ EN「…instead of presenting a prototype interface as delivered functionality.」后接 `## 2`。
4. ⑥ 判读二义：方案书判「未执行」（因 enforcement.json 为 gen 离线声明记录）；主控提示 `agentRunnerValidateEnforcementArgv` 对照门已在本次真实 argv 上实际通过且准入被接受（`internal/console/runtime_agent.go` Step 1），是否按「矩阵对照准入接受」判通过请停点 1 明示（或交 ③ 复核后按 1 口径统一）。
