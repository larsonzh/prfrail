# P107 起跑消息（逐字原文，§13.1.10）

切片：P107 OB59-A-REPORT-INJECTION OB-59 A 方向实施片（探针侧报告注入）
（M 档 · 行为变更实现片 · [PILOT] 试点 · 停点 1 预裁定 + 全程无人
值守 · 停于 ⑩ 不提交）
=====================================================================

【〇·零】记忆唤醒（开场必读）
你是 VS Code 主控（DeepSeek V4.1 Flash (deepseek)，High 档；不取
Max；连续漂移 ≥2 次 ⇒ 停下报终态；方案书等长输出按 §13.1.16 分批，
单次 ≤10,000 字符）。本片 = P107，M 档行为变更实现片，片名 =
`OB59-A-REPORT-INJECTION`，分级 = **[PILOT] 试点**（用户 2026-12-02
裁定；§1.6 单向纪律：级别不得半途降级，用户要求降级 ⇒ 停止切片
并以 [ROUTINE] 重启）。**停点 1 已由用户预裁定**（下文「预裁定
五项」整批采纳，主控**不得再逐项请示、不得自行变更**）；① 完成后
发一条「① DONE + 预裁定核对」回执，随即按预裁定**无人值守执行
②→⑩**；任一环命中停止条件 ⇒ 停下报终态、不进入下一环；**任何
commit/push 一律不执行**（⑩ 停下、暂存、报提交授权请求）。目标 =
落地 P106 交接的 OB-59 A 方向方案：在 `AgentRunnerPinnedCLIRun.Run`
编排内（launcher 已知其直接派生的子进程 pid）注入「恒定写子报告」
（不派生子进程时写 0 字节空报告；写失败/写前中断 ⇒ 缺失 ⇒
fail-closed `uncertain`，与 A6 三态一致）；消费侧与 harness 四读者
**零改动**；以 A-pos（现码必红、实施后转绿）+ A-neg1/A-neg2 断言
矩阵做红绿验收。① 阶段先做**契约覆盖核查**：A 的写入方换手是否
触及 `CONTRACTS.md:263` A6 写入方语义——若判定须动契约 ⇒ **停下
报 §1.4 协议先行升级，不静默改契约**（即停止条件 ① 命中）。档位
启动前设定、不得中途升档（§8.3）。**预算口径（硬）**：模型环境
无法读取 credits ⇒ 控制面 = 档位 × 轮次硬上限、不得加轮；credits
由 operator 计量。

**试点指标声明（§12.1，预先声明，本片收尾按此验收）**：缺陷自捕获
率 ≥ 3/4（我方发现 ÷ 总发现）；③ 计数 ≤ 2；④ 计数 ≤ 2；⑦ 无效轮
0；主控兜底 ≤ 3；用户遗漏 0。

关键锚点（步骤 0 实测核对，以仓库实况为准）：
- HEAD / origin = `58d2086`；porcelain = 0；准则 = v1.91；SELFTEST
  = 820/820（本片不改断言）；三作用域 TOTAL_FAIL=0
- 滚动窗口 v88 / v89 / v90 = 217 / 219 / 230（磁盘 LF，照 v90 §一）
- 机械读数 ADR 48 / OB 155 / DR 20 / 试点顺延独立登记位 32（OB-155；
  本片以 [PILOT] 起跑 ⇒ 试点执行替代顺延，不登记第 33 次）
- tmp 断言顶层两件：.gitkeep / gates-cache（其下 base 与 g4b）

〇 切片标识与停点 1 预裁定
- 编号 P107；标识 OB59-A-REPORT-INJECTION；分级 **[PILOT]**；类型 =
  行为变更实现片（触 `internal/adapters` 生产路径）；规模 = M；
- 步骤链：0（试点指标声明落盘）→ ① 方案书（含契约覆盖核查）→
  **停点 1（已预裁定；① 完成后发核对回执、随即继续，不等待）** →
  ② 实现（TDD 红绿：A-pos 先红后绿 + A-neg1/A-neg2）→ ③ 测试与
  机械核对（含 Ubuntu VM Linux 腿复验）→ ④ 门禁 → ⑤ 预审 → ⑥
  必做 → ⑦ 终审 → ⑧a 报告对 → ⑨ → ⑧b → ⑧c → ⑩（暂存 + 报
  授权请求，不 commit/push）；
- 主控 = DeepSeek V4.1 Flash (deepseek) **High**；① 架构 =
  `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`（UI 档 Max）；② =
  `prfrail-implementer` + Flash（实现 + 测试）；③ = `prfrail-tester`
  + Flash（红绿断言复验 / go test / 机械核对）；⑤ = `deep-reasoner`
  + V4 Pro（UI 档 Max）1+1；⑥ = `independent-reviewer` +
  `MAI Code 2 Flash (copilot)` **必做 ≤3**（代码片不可跳过，§7.2）；
  ⑦ = `independent-reviewer` + `GPT-5.3-Codex (copilot)` **M 档
  1 终审 + 2 复审（1+2，§7.5）**（不触判据本体 ⇒ 常规档、Sol 不
  出场）；⑧a/⑧b = `prfrail-documenter` + Flash；GLM 可选、不设硬
  下限；盲审不抽；探针 0；
- **停点 1 预裁定五项（用户 2026-12-02 整批采纳，主控不得自行
  变更）**：
  a. 片名 / 规模 / 类型 / 分级 = `OB59-A-REPORT-INJECTION` / M /
     行为变更实现片 / [PILOT]（采纳）；
  b. 实现范围与修法 = 写入点 `agent_runner_run.go` 的 Run 编排内、
     launcher 已知其直接派生子进程 pid、等待/采集前写 0 字节空报告；
     写失败 exit/留缺失（fail-closed 与 A6 三态一致）；消费侧与
     harness 四读者零改动；测试矩阵 = A-pos（生产路径不派生子进程
     ⇒ 报告存在且 0 字节；现码必红、实施后转绿）+ A-neg1（写失败/
     写前中断 ⇒ 缺失 ⇒ 树验证 false ⇒ 终局 uncertain）+ A-neg2
     （空≠缺失、三态互推禁令回归）；**契约覆盖核查**：判须动
     CONTRACTS ⇒ 停下报 §1.4 协议先行升级（停止条件 ①）；判不须
     动 ⇒ 按本项继续（采纳）；
  c. 升版 = MINOR **v1.92** 同片落（头部 + §0.3 新行 + §12.4 OB-59
     行注记句补「A 已实施」（双语，含实施提交号）；**OB-59 状态词
     翻「已处置」**——A 实施即闭合其 S1 可达实质，真实侧残余已由
     D-1 归入 S2 域）（采纳）；
  d. 试点登记口径 = 步骤 0 落指标声明、不登记顺延（试点执行替代
     顺延，OB-155 为顺延序列终位）；本片收尾执行 §12.2 双轨③：
     P107 指标全达标 ⇒ 准则视为通过试点、DR-FIX 复评转记录项；
     未达标 ⇒ 回退路径 + 合并判定（不再二次豁免）；报告偏离节与
     §12.4 OB-14 行由收尾片落实（采纳）；
  e. 模型与轮次 = ⑦ Codex 常规 1+2 / ⑥ 必做 ≤3 / ⑤ 1+1 / GLM
     可选 / 探针 0；全档不得加轮（采纳）；
- **停止条件（任一命中 ⇒ 停下报终态，不进入下一环）**：① 方案书
  出现 Medium+ 设计风险或与准则冲突（含契约覆盖核查判定须动
  CONTRACTS）；② ⑤⑥⑦ 报 Medium+ 且原位重跑后仍未清零（§5.3）；
  ③ R 达 2（§9.2）；④ 临时件 D 达 3（§5.1 累计上界）；⑤ ⑦ 额度
  用尽（§7.8.3）；⑥ 主控连续漂移 ≥2 次。

〇.5 权威输入（§1.2 全字段为本片唯一落地依据；台账 P107 段尚未登记 ⇒
步骤 0 按本节先落台账「⬜ 未立项」再翻「执行中」）

### P107 — `OB59-A-REPORT-INJECTION`（OB-59 A 方向实施 · 探针侧报告注入 · [PILOT]）
| 字段 | 内容 |
|---|---|
| 标识 | `OB59-A-REPORT-INJECTION`（台账编号 = P107；来源 = v90 快照附段 A「OB-59 A 方向实施义务」+ 用户 2026-12-02 点名） |
| 状态 | ⬜ 未立项（本消息即点名；四要素见 §九） |
| 目标 | 在 `AgentRunnerPinnedCLIRun.Run` 编排内注入「恒定写子报告」；不派生子进程 ⇒ 0 字节空报告；写失败/中断 ⇒ 缺失 ⇒ fail-closed uncertain；A-pos 先红后绿 + A-neg1/A-neg2；消费侧与 harness 零改动 |
| 依赖 | P106 方案（`docs/validation/s2-enforcement-prevalidation{,_EN}.md` 与证据包 01-arch）；`agentrunner-pid-reader` 三态契约现状；P46 `contracts-quota-align` 写侧先例；无其它前置 |
| 规模 | M |
| 步骤 | 0（试点指标声明）→ ①（含契约覆盖核查）→ **停点 1（预裁定，不等待）** → ② 实现 → ③ 测试核对（含 VM Linux 腿）→ ④ → ⑤ → ⑥ 必做 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩（暂存，不提交） |
| 现状缺口 | 生产路径无写报告入口（P99 实测），真实候选不写报告 ⇒ 判 uncertain；A-pos 断言现码必红 |
| 交付物 | ① 方案书（写入点 + 契约覆盖核查 + 断言矩阵）；② 实现 + 测试（`internal/adapters/**`）；③ 报告对 `docs/validation/ob59-a-report-injection{,_EN}.md`；④ 台账 P107 段与完成记录；⑤ 证据包 `docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/`；⑥ 准则 v1.92 与 OB-59 行翻「已处置」注记（按预裁定 c） |
| 验收证据 | ① A-pos 实施前红 → 实施后绿（红绿证据双份）；② A-neg1/A-neg2 负例通过；③ 既有测试全绿（`go test ./...`，含 VM Linux 腿）+ 三作用域 TOTAL_FAIL=0 + CI 双腿 success；④ 消费侧与 harness 四读者零改动（`git diff` 路径集证明）；⑤ SELFTEST 820/820 不变；⑥ 双语报告对六形状全等；⑦ 试点指标六项验收（§12.1） |
| 边界 | 只改声明写入点与配套测试；CONTRACTS / schemas / fixtures / tools/gates / ci.yml / workflows / harness 镜像零改动（契约覆盖核查判须动契约 ⇒ 停下升级）；不动 v90 快照 / s1-exit 门表 / DEV_PLAN / ADR / G4b 白名单；不新增 ADR；不做 gitee；不 commit/push |
| 分级 | `[PILOT]` |
| 探针额度 | 0 |
| 执行自由度清单落盘路径 | `docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/freedom-list.md` |
| R/D 基线 | R = 0、D = 0（起跑时登记） |
| 临时件落点声明 | `tmp/P107-OB59-A-REPORT-INJECTION/`（⑧c 前只增不删） |
| 额度口径披露 | ⑦ = `GPT-5.3-Codex (copilot)` M 档 1+2（不触判据本体 ⇒ 常规档）；⑥ = `MAI Code 2 Flash (copilot)` 必做 ≤3；⑤ = V4 Pro 1+1（UI 档 Max）；GLM 可选不设下限；盲审不抽；主控 = Flash High；**预算控制 = 档位 × 轮次硬上限、不得加轮；credits 由 operator 侧计量** |
| 起跑条件 | 用户点名（本消息）；四要素留痕；v90 快照闭环 |

一 背景与目标
- 背景：P106 已交付 OB-59 A 方案（探针侧注入报告；实施点属 S1
  可达域）；v90 附段 A 已挂「A 方向实施义务」；试点已顺延 32 次
  无候选，A 实施片是首个满足 §12.1 试点选择标准的行为变更候选；
  用户 2026-12-02 裁定以 [PILOT] 起跑并预裁定停点 1 五项。
- 目标：见权威输入「目标」字段。试点指标见 〇 声明。停点 1 预裁定
  五项与停止条件见 〇。

二 模型与审查链（启动前一次性设定，不得中途升档；调用串一律写
§2.2 限定名，以 operator UI 当前显示为准）
- 见 〇 的模型清单；②③ 载体按 §2.2 三元组；⑤ 调用隔离 R2.6；审查
  输入包消毒（§7.3）；计量以轮次与档位为单一可执行真值源（credits
  数值不在回执要求内）。

三 环境声明
- Ubuntu VM **已开启、按需使用**（用户 2026-12-02 提供：地址
  10.0.0.199、用户 larson、密钥 c:\Users\妙妙呜\.ssh\id_rsa；代码
  同步与目录纪律按 b3a-vm-environment 既定惯例）；用途 = ③ Linux
  侧复验（`go build/vet/test ./...`、A-pos/A-neg 红绿断言 Linux 腿、
  adapters 包定向测试）；**VM 读数仅作 CI 前自查，不替代 CI 双腿
  硬证据**；VM 验证后清理临时件、不留仓库改动；
- 代理不开；不做 gitee；**不 commit/push**；⑨ =
  三作用域 `--all --skip-base` 全绿 + SELFTEST 820/820（不变）+
  双语六形状。

四 步骤 0 必做（§13.1）
- 锚点核对（出处 = docs/t027/CHECKLIST_v90{,_EN}.md §一）：HEAD
  实况 `58d2086`；准则 v1.91；SELFTEST 820/820；三作用域 0；窗口
  217/219/230（磁盘 LF）；机械读数 ADR 48 / OB 155 / DR 20 / 顺延
  独立登记位 32；tmp 断言两件。≥2 项不符 ⇒ 先报终态读数再继续；
- 台账 P107 段「⬜ 未立项」→「执行中」（双语，分级栏写 [PILOT]）；
  **试点指标声明落盘**（§12.1 预先声明；不登记第 33 次顺延——试点
  执行替代顺延，OB-155 为顺延序列终位，如实标注）；R/D = 0 基线；
  临时件落点；input-list + freedom-list；00-briefing 落盘
  （§13.1.10）；
- 每次 runSubagent 传 agentName + 限定名 model；⑩ 派单表按 §13.2.2
  逐字机械读取并附脚本 stdout 原文（若本会话 debug 日志不含
  transcript 须显式标注「未机械校验」并作为已知事实登记，不得引用
  任何未留痕先例）；**提交纪律（P98 纠正口径，硬）**：本片任何
  commit/push 一律不执行，⑩ 停下报授权请求。

五 必读清单（新会话先读，全部完整路径）
1. docs/t027/CHECKLIST_v90.md 及 _EN（§一 锚点 / §四 / 附段 A）；
2. docs/validation/s2-enforcement-prevalidation{,_EN}.md（P106 报告
   对：OB-59 三方向 + A 的改动面与断言设计）；
3. docs/validation/agentrunner-pid-reader{,_EN}.md（A6 三态契约现状）；
4. docs/validation/contracts-quota-align{,_EN}.md（P46 写侧先例）；
5. docs/CONTRACTS.md 的 A6 段（:263）与 DELIVERY_DIRECTIVE §1.4 /
   §6.3 / §11.1 / §12.1（试点标准与指标）/ §12.2（双轨③）/
   §13.1.10 / §13.2.2；
6. internal/adapters/agent_runner_run.go（Run 编排与读报告路径）、
   agent_runner_evidence.go（三态与第六枚事实）；
7. docs/CODING_CONVENTIONS.md（.go = 无 BOM + LF；gofmt）。

六 实现要点（缺一退回）
- 写入点 = Run 编排内、launcher 已知其直接派生子进程 pid、等待/
  采集前；写入 0 字节空报告的时机与 A6「无子进程写空文件」语义
  一致；写失败 exit/留缺失 ⇒ fail-closed（与 agent-stub
  writeEmptyChildPIDReport 先例同码面）；
- TDD 红绿：A-pos 断言先在现码上录红（证据落盘），实现后转绿；
  A-neg1/A-neg2 负例全程保持 fail-closed；消费侧与 harness 四读者
  零改动（git diff 路径集证明）；
- 契约覆盖核查（① 必含）：逐字核对 `CONTRACTS.md:263` 的「接入
  真实 CLI 候选时必须重新评估文件名」句是否覆盖写入方换手；判
  须动契约 ⇒ 停下报 §1.4 协议先行升级（停止条件 ①）；
- `go build ./...` / `go vet ./...` / `go test ./...` 全绿；
- VM 复验（③ 可选加做）：在 Ubuntu VM（10.0.0.199）跑 go test
  定向 adapters 包与 A-pos/A-neg 红绿断言 Linux 腿；结果入 ③ 核对
  记录；读数不替代 CI 双腿硬证据；
- G4b 新字预检（新报告对）；停点 1 预裁定核对（① 完成后逐项回显
  五项与预裁定是否一致、b 项契约核查结论）；停止条件六条全程
  生效；⑩：门禁全绿 + 精确暂存 + 报告终态四连 + 提交授权请求
  （含建议提交信息），**不 commit/push**。

七 文档同步更新（§13.1.18 硬规则，漏写即结构缺陷）
必改：
1. internal/adapters/（写入点实现 + 测试，含红绿证据件）；
2. docs/t027/REMAINING_SLICES{,_EN}.md：P107 段新增（⬜→🔄→✅）+
   完成记录；
3. docs/validation/ob59-a-report-injection{,_EN}.md（报告对，新增，
   双语严格镜像 + artifacts 围栏 + sixstage 围栏）；
4. docs/DELIVERY_DIRECTIVE{,_EN}.md：v1.92（头部 + §0.3 新行 +
   §12.4 OB-59 行注记句补「A 已实施」并翻「已处置」，双语，按
   预裁定 c）；
5. 证据包 docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/
   （00-briefing、input-list、freedom-list、01-arch 方案书、02-stop1、
   红绿证据、审查原文、MANIFEST / SHA256SUMS）。
不动：
6. docs/CONTRACTS{,_EN}.md、schemas/、契约 fixtures（契约覆盖核查
   判须动 ⇒ 停下升级）；
7. 消费侧与 harness 四读者（agent_runner_run.go 读侧、
   agent_runner_evidence.go、tools/b4-e2e/ports.go、postflight.go、
   runmap.go）；
8. docs/t027/CHECKLIST_v90{,_EN}（当前快照；换代留 v91 快照片）；
   CHECKLIST_v89 及更早（冻结）；DOCUMENTATION_PLAN{,_EN}（指针留
   v91 改）；
9. tools/gates/**、ci.yml、workflows、s1-exit 门表、DEV_PLAN、
   ADR_REGISTER、G4b 白名单、g6-whitelist.txt、evidence/** 既有包。

八 边界
- 只做本片声明范围与预裁定方向内的实现与测试；不触判据本体、
  不改契约条文（核查判须动 ⇒ 停下升级）；不 commit/push；不预设
  临时授权；不做 gitee；档位 × 轮次按 〇 清单硬上限、不得加轮。

九 回执要求
- 首行 P107: STARTED；四要素（裁决人=用户、日期=2026-12-02、理由=
  落地 OB-59 A 实施义务、以首个满足试点标准的行为变更片履行
  §12.1 试点（终结 32 次顺延）、依据=本起跑消息 + v90 快照附段 A）；
- **① 完成回执**：五项预裁定核对（a/b/c/d/e 逐项回显与预裁定一致
  性 + b 项契约覆盖核查结论 + A-pos 红绿断言设计），随后**直接继续
  无人值守 ②→⑩，不等待用户**；
- 每环完成出简短进度回执（② DONE → ③ DONE → … → ⑩ STOP）；
  停止条件命中时回执说明命中条款与终态读数（用户不在线，回执
  留在会话中待其醒来处置）；
- ⑩ 回执含：终态四连 + 派单表机械读取口径（§13.2.2，附 stdout
  原文或未机械校验标注）+ 偏离登记（R/D）+ 逐环轮次与档位明细 +
  暂存清单 + 提交授权请求（建议提交信息英文）+ **试点指标六项验收
  读数**（§12.1）；
- **任何 commit/push 一律不执行**；仅 origin 口径在授权后适用。
