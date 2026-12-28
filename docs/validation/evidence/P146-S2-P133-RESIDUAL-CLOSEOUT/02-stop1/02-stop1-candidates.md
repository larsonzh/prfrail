# P146 停点 1 五项候选（主控汇总 · 只给推荐 + 风险标注，不得自行裁定）

> 性质：停点 1 真实停点候选回执；全部结论待用户 2026-12-28 裁定。① 方案书原文见 `tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/01-plan/01-proposal-r1.md`（① = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`；回执 `tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/01-design.json`）。本文件不复制方案书全文，仅汇总候选、推荐与风险标注，并附主控对磁盘事实的补充核对。

## 候选 a：方案书（R-1 硬化三案选型与实证依据 + R-8 对齐判定与推荐 + 验收断言清单 + ⑦ 锁定复核 + 盲审 §7.7 判定）

- **推荐（R-1）**：候选 **A —— 仅 PS 侧写入门**（`Set-P133AdmissionState.ps1` 内新增 Gate 1 提升校验 + Gate 2 受管令牌绑定校验 + witness 交叉核对钉；生产 Go 读取面零改动；共享 lib `p116-acl-lib.ps1` 零改动；`schemas/` 零改动）。
  - 写门位置 = 全部既有校验之后、`WriteStateAtomically` 之前（setter `:1505-1509` 之间）：既有拒绝串全部在门之前触发（逐字守恒）；门拒绝时零写入、零残留；`-Clear` / `-Status` 路径不动。
  - **Gate 1（提升校验）**：复用 `p116-acl-lib.ps1:94` 既有 `Test-P116Elevated`（kernel32 `GetCurrentProcess` + advapi32 `OpenProcessToken` + `GetTokenInformation` TokenElevation class 20；PS 5.1 已有 P116 脚本实证；`.NET WindowsPrincipal` 因 UAC 过滤令牌不可靠，不采用）。非提升 ⇒ 输出既有拒绝串（逐字复用 `p116-acl-lib.ps1:115`：`P116 requires an elevated administrator token (TokenElevation); run this script from an elevated session`），exit 1，状态不创建、既有状态不改写。
  - **Gate 2（受管令牌绑定校验）**：新增 `P133.CredentialBinding` Add-Type（advapi32 `CredEnumerateW`，仅枚举/用户名，不调 `CredRead`、不读 secret）：目标 `proofrail/agent-runner` 存在且 `UserName` 与 `$Proof.subjectAccount` 相等（OrdinalIgnoreCase）；不满足 ⇒ 拒绝（**新增 1 条拒绝串**；既有串全部守恒，新增串由伪造防护断言 N-2 钉死）。弃用 `cmdkey /list`（本地化输出不可机核）。
  - **witness 加固钉（语义钉，不加字段）**：`witness.elevated` / `witness.managedTokenBound` 从「自证布尔」改为与调用方事实交叉核对（写门强制二者与 Gate 1 / Gate 2 实测一致）；witness 11 字段闭集零变动。
  - **测试张力消解（实证）**：`TestP133AdmissionStateScriptContractWindows` 在非提升上下文运行，其中 4 处 `-Set` 成功子例（首写成功 `:1210`、二次替换 `:1262`、accepted offset ×2 `:1357`、成功回读 `:1298-1314`）按新安全语义**条件化**：提升分支保留原成功断言；非提升分支改为断言 exit 1 + 提升拒绝串逐字 + 状态不存在（N-1）；全部失败用例断言逐字不变（均在门之前触发）；真实成功面由提升腿承担（N-3 正向 + N-4 二次替换）；新增伪造防护断言 N-1..N-4。未发现「既有断言全绿 + 新增伪造防护断言」无法同时满足的冲突（备用「跳过化」牺牲 CI 非提升机械覆盖，不推荐）。
  - **备选呈列（不推荐）**：A′ 仅 Gate 1（不做受管绑定校验；残余敞口更大）；B 仅生产侧（读侧无法证伪「内容合法但来源伪造」，对 R-1 写入侧伪造几乎无效，且可能触 CONTRACTS 消费语义）；C 双侧（= A + B，引入生产回归面，违反最小化）。三案风险矩阵见方案书 §2.4。
- **推荐（R-8）**：**维持并登记销项**（不改冻结件/不改进生产）。证据：生产注入键 = `COPILOT_MODEL`（`internal/adapters/ai_probe_copilot.go:363`，子进程键闭集 `ai_probe_copilot_executor.go:189`）；五键预检口径 `COPILOT_PROVIDER_MODEL` 仅存在于 P112/P121/P124 冻结证据预检脚本与 P133 报告/证据包文档口径（父 env 隔离核查，期望 PRESENT=False）；两键角色不同（注入 vs 隔离探针），父 env 两键均被 spawn 白名单隔离，**无运行时安全影响**；「对齐工具/文档侧键名」需改冻结证据包 + P133 冻结报告 + 准则 v1.88/OB-150 文本或生产注入/测试 ⇒ 触碰硬边界，不可行。落点 = ADR-072 + P146 报告 §7 + 台账完成记录 + 前瞻注记（未来新生成 BYOK 预检证据包对齐或双键并探；P112/P121/P124 不追改）。
- **runRoot**：维持不校验并登记（不新写校验；C1 卷前提仍走 kernel32 探针）；落点 ADR-072 + 报告 §7 + 台账完成记录。
- **可机械核验验收断言清单**（方案书 §4，硬要求）：
  - `A-1` 非提升 `-Set`（有效 proof+witness+temp StatePath）⇒ exit 1、`error` 逐字 = 提升拒绝串、状态不存在、既有 sentinel 字节不变；
  - `A-2` 既有拒绝串逐字守恒（同一非提升调用换 refusal-proof ⇒ `error` 逐字 = `a refusal proof is refusal evidence only; it can never be installed as admission state`）；
  - `A-3` 提升腿成功面守恒（Step 7 `-Set` 正式路径 exit 0、written=true、`-Status` exists/valid/subject 字段逐项相等）；
  - `A-4` `go test ./internal/adapters -run 'TestP133Admission(WitnessForDigestWindows|StateScriptContractWindows)' -count=1 -v` 全绿（调整后契约测试 + helper 钉）；
  - `A-5` 提升腿 `TestP133AdmissionProofWindows`（opt-in + 提升）全绿（含 N-2/N-4）；
  - `A-6` SELFTEST 849/849 不变；
  - `A-7` schemas 38 / `testdata/contracts` 17 / 门表 / CONTRACTS / 准则 v1.100 零改动（逐路径 SHA256 恒等）；
  - `A-8` P133 冻结报告对 + 证据包 SHA256 恒等；
  - `B-1` setter 仅改一处资产（`p116-acl-lib.ps1` SHA256 恒等）；`B-2` witness 交叉核对钉；`B-3` gofmt/build/vet/linux vet/`go test ./...` exit 0；`B-4` c6slot vet/test exit 0；`B-5` 生产 Go 读取面零改动；`B-6` 三作用域 `TOTAL_FAIL=0` + npm contracts 157 + G4b `unknown=[]`；`B-7` `tools/gates/**` 与准则 SHA256 恒等；`B-8` setter UTF-8 BOM + LF 且 PS 5.1 Parser 0 错误；`B-9` 报告对双语镜像 + 六形状 + G6-4/G4b 规避；`B-10` 冻结件 / v122 快照 / .github / sessbridge / tmp/P135 零改动。
- **⑦ 锁定复核（预设，用户可同轮另裁）**：主读 = `independent-reviewer` + `GPT-6.2 Sol (copilot)` **Max**、**1 终审 + 2 复审**（第 2 次复审收窄输入）+ 交叉 = `independent-reviewer` + `Gemini 4 Neon (copilot)` **Extra High** 交叉 1（§5.2 组合条款、双腿同环排期；触信任边界/身份语义 ⇒ 深度档，Codex/Carbon 不得单独承担）。预设低于 M 档行 1+4 字面（少 2 读），系用户 2026-12-28 裁定（预算背景 = Copilot Max 已用 99% + 额外 0%）；如实标注、不得作先例；按 OB-37 元规则由 ADR-072 独立登记（四要素 + 不得作为先例）；用户可同轮另裁 1+4。
- **盲审 §7.7 判定（步骤 0 判定，回执申报）**：**必抽 1 次**——三触发词之一「身份」命中（setter 验证提升 / 受管令牌绑定 = 调用方令牌身份语义；主体 `subjectAccount`/SID 绑定语义；方案书亦指出可争议触「所有权」= 机器级状态文件写入权属判定，任一命中结论相同）；「停机」不成立。按 §7.7：⑦ 前、不附任何清单、另计 +1、Codex 常规档；独立于按比例窗口；§12.4 ⑬ 为 P135 起唯一权威口径。
- **风险标注**：**中高**（触信任边界 / 身份语义）；Gate 2 需新增 1 条拒绝串与 CredEnumerateW 代码（PS 5.1 兼容性已在方案书论证为 stdlib）；既有测试 4 处成功子例条件化属语义调整（非跳过，逐条声明）；若仅采 Gate 1 则残余敞口更大；提升腿成功面与 N-2/N-4 仍须用户提升会话执行（UNCOVERED 口径同 P133）；P133 R-1 残余口径保留「提升 operator 可自证自写」（operator 为受信执行方）。

## 候选 b：双语等价与守恒计划

- **推荐**：报告对 `docs/validation/p146-s2-p133-residual-closeout{,_EN}.md`（CN 权威 + EN 严格同位逐句镜像，含 §12 回填槽）；numstat 对称 + G3(a.1) 镜像硬门 + 六形状（行数 / 标题 / 加粗 / 竖线 / 空行 / 反引号）核对；G6-4 规避（不写「数字 + 行」/「数字 + 文件」类过期字面量）；G4b 规避（新字预检、unknown 即停报、**绝不扩白名单**）；G6-5（§ 引用可解析）；台账 P146 段双语同位；`DEV_PLAN{,_EN}.md` P1.9 同步。
- **风险标注**：报告对新增双语内容须逐行配平（`**` / `|` / 空行 / 标题）；拒绝串与 SHA256 长串须机械化镜像比对（GLM batch2），不得人工目测；证据包 MANIFEST + SHA256SUMS 须在每次增删文件后重算（⑧b 定稿）。

## 候选 c：波及面与文档同步清单（含 ADR-072 预登记位）

- **推荐**：按起跑消息 §七 全清单 + 方案书 §5：必改 = 报告对、证据包（MANIFEST + SHA256SUMS 同轮）、台账 P146 段（候选转正 + 状态行 + 完成记录）、`DEV_PLAN{,_EN}.md` P1.9 追加 P146 条目（已由步骤 0 落盘）、`ADR_REGISTER{,_EN}.md` ADR-072（本片立项 + 停点 1 裁定 + ② 升级条款如触发 + ⑦ 预设低于字面之用户裁定登记 + R-8 销项 + runRoot 登记）、`tools/gates/cjk-newwords.txt` 按需；可能改（停点 1 呈列裁定，预判零改动）= `CONTRACTS{,_EN}.md`（本片收紧「谁能写」不改变契约语义；若连带 ⇒ 停报）、`INSTALLATION{,_EN}.md`、`OPERATIONS{,_EN}.md`、`SECURITY{,_EN}.md`（R-1 硬化不改变既有信任边界模型；若连带信任边界 ⇒ 停报转治理片）；显式不动 = 门表 s1-exit、准则 v1.100、`tools/gates/**` 判据本体、超出方案书范围的 `internal/**`、P133 冻结报告对与证据包（SHA256 恒等硬断言）、v122 及更早快照（冻结）、P125–P145 报告对与证据包（冻结不追改）、README、ARCHITECTURE / BUSINESS_WORKFLOWS（若连带波及 ⇒ 停报）、DOCUMENTATION_PLAN、S1_SUPPORT_MATRIX / RELEASE_NOTES、sessbridge、`tmp/P135-S2-REAL-DISPATCH-PILOT`（工作集只读复用）、.github（含 copilot-instructions）。
- **ADR-072 预登记位**：停点 1 裁定后登记（本片立项 + 停点 1 裁定 + ② 升级条款如触发 + ⑦ 口径 + R-8 / runRoot 登记），比照 ADR-064/066/067/068/069/070/071 先例；ADR max 71 → 72。
- **风险标注**：若 ② 复查发现 `CONTRACTS` / `SECURITY` / `OPERATIONS` 连带 ⇒ 按停止条件①停报转治理片（不得自行扩范围）；ADR-072 / 台账 / DEV_PLAN 三处一致性由 GLM batch3 + ③ 核对。

## 候选 d：环境确认

- **推荐**：确认 Windows 本机、不开 Ubuntu VM、不开网络代理、探针 0；`GOOS=linux go vet` 对向覆盖编译面，CI ubuntu 腿（含 Race 腿）补真实测试；⑨ = 三作用域 `TOTAL_FAIL=0` + SELFTEST 849 起 + gofmt/build/vet/linux vet/`go test ./...` + `go vet -tags c6slot ./internal/console ./internal/adapters` + npm contracts（157）+ 双语六形状 + numstat 对称 + G4b `unknown=[]` + 零改动 SHA256 基线核对。
- **风险标注**：Windows 本机无法跑 `-race`（无 gcc），Race 腿由 CI 承担；提升腿成功面（N-2/N-3/N-4）与受管绑定负例须用户提升会话执行（本机非提升无法自行验证），结论标注 UNCOVERED 口径同 P133；CI 双腿证据待 ⑩ 授权推送后观测。

## 候选 e：轮次确认

- **推荐**：确认起跑消息固定的模型与审查链：主控 Flash Max 全程一档（漂移安全阀 = 连续 ≥2 次行为漂移 ⇒ 停报升 V4 Pro）；① `deep-reasoner` + V4 Pro 1+1（已用 1 读，余 1 = 停点整改后复核）；② `prfrail-implementer` + Flash **必派**（安全域实现）；③ `prfrail-tester` + Flash **必派 ≥1**（G7-g；令牌绑定 / 拒绝串 / 守恒事实核对）；⑤ `deep-reasoner` + V4 Pro 1+1；⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 必做；**盲审 = §7.7 步骤 0 判定 = 必抽 1 次**（身份触发词命中；⑦ 前、不附清单、另计 +1、Codex 常规档；独立于按比例窗口）；⑦ Sol Max 1 终审 + 2 复审（第 2 次复审收窄输入）+ Neon Extra High 交叉 1 同环（预设低于 M 档行 1+4 字面，系用户 2026-12-28 裁定、如实标注、不得作先例；用户可同轮另裁 1+4）；⑧ `prfrail-documenter` + Flash 实派；GLM ×3（`deep-reasoner` + `GLM-5.3-Flash (glm)`）实派；探针 0；K3.1 Pro 不派；全档不得加轮（唯一例外 = ② 整改角色临时升级条款）。
- **② 升级条款（按起跑消息原文口径）**：仅当 ⑦ 复审额度用尽（= 2 次复审已用完）且残余缺陷敞口较大且停点裁定需派 ② 时，② 整改角色可由 Flash 临时升级为 `DeepSeek V4 Pro (deepseek)`——下不为例；须按 ADR-061/063/064/065/066/067/068/069/070/071 先例登记 ADR-072、回执如实标注、不得作为先例；其余角色与档位不变。
- **风险标注**：⑦ 预设低于 M 档行字面，按 OB-37 元规则须 ADR-072 独立留痕并如实标注；全档不加轮 ⇒ 审查链耗尽额度且残余 Medium+ 时正确动作 = 停下升级（§7.8），不得自行加轮。

## 主控补充核对（磁盘事实，供停点 1 裁定参考）

1. 步骤 0 锚点已实测核对：HEAD = origin/main = `b9ad665`；porcelain 0（起跑前）；准则 v1.100；SELFTEST 849/849；三作用域 `TOTAL_FAIL=0`（index changed=0 / tree changed=0 / ci changed=2 = 步骤 0 实测值）；滚动窗口 v120=341 / v121=362 / v122=378（no-tail）；ADR 71 / OB 167 / DR 24 / 顺延 33；P145 报告对 no-tail = 422（带尾行 423）；c6slot 构建证据 3 条（`internal/adapters/agent_runner_replay_store_c6_evidence.go`）；sessbridge 零改动；tmp 顶层（起跑前）`.gitkeep` + `gates-cache/` + `P135-S2-REAL-DISPATCH-PILOT/`；schemas 38 个 `.json`；`testdata/contracts` 递归 17 文件；`tools/gates/**` 101 文件基线清单已落 `00-step0/tools-gates-baseline-sha256.txt`。
2. 基线 SHA256 实读：门表 CN `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc` / EN `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a`；CONTRACTS CN `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` / EN `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`；准则 v1.100 CN `bb13a76266d238f665449613bba8f6751516b56c8cbc16402e7995722429caf8` / EN `61a73a6544db18e26ba2fb7c4823cf63d7a3b3eeea22951f7dc1dea64548e556`。
3. ① 方案书关键事实抽核（主控）：`p116-acl-lib.ps1:94` 存在 `Test-P116Elevated`（TokenElevation 路径）、`:113/:115` 存在 `Assert-P116Admin` 既有拒绝串；setter `-Set` 主体（`:1444` 起）当前无任何调用方令牌校验、既有拒绝串位于写门之前（`:1470` proofSha256 / `:1483` parent directory 等）；`p133_admission_proof_windows_test.go` 现有 4 处非提升 `-Set` 成功子例（`:1210` / `:1262` / `:1357` / 回读 `:1298-1314`）；R-8 键名磁盘证据 `ai_probe_copilot.go:363` + `ai_probe_copilot_executor.go:189` 为 `COPILOT_MODEL`；runRoot 无存在性校验（仅形状校验）。
4. 步骤 0 后门禁预检（tree 作用域）：`TOTAL_FAIL=0`（G3(a) 对称、G4b `unknown=[]`、G6-4 PASS、G8-a/b/c/d PASS）；证据包 `MANIFEST.md` + `SHA256SUMS.txt` 已按步骤 0 文件生成（⑧b 定稿时按最终字节重算）。
5. 盲审 §7.7 复核：主控判定与步骤 0 一致 = **必抽 1 次**（身份触发词命中；独立于按比例窗口，不改变 P144/P145 非必抽计数 2 < 4）。
6. ① 回执已落盘：`tmp/P146-S2-P133-RESIDUAL-CLOSEOUT/06-dispatch-receipts/01-design.json`（OB-161 六字段，`startedAt` = 2026-12-28T22:48:30+08:00，`retryOf` = null）。
7. 起跑消息口径确认：用户既定「R-1 硬化方案选型 = 停点 1（预推荐：PS setter 侧增加提升/受管令牌绑定校验 + witness 加固钉，生产 Go 读取面零或极小改动）」与 ① 推荐案 A 一致；R-8 维持并登记销项与「不得以对齐为由改动冻结件」一致；runRoot 维持不校验并登记与 P135 R-7-4 一致。
