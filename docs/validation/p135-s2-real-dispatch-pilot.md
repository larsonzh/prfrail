# P135 报告：S2-REAL-DISPATCH-PILOT（真实候选 dispatch 试点 · 实现/试点类 `[PILOT]` 单轨 · 停于 ⑩ 请求提交授权）

- 切片：`S2-REAL-DISPATCH-PILOT`（P135；来源 = v114 快照 §四/§六「下一项 = 主线 A3 待点名」+ P132 方案书 §3 子项 3 + 〇.5 用户执行腿闭环（② 转真）+ P134 闭环（③ proven）+ 用户 2026-12-22 点名）· 分级 `[PILOT]`（单轨）· 实现/试点类 · 规模 M-L · 高风险（真实候选面 + 身份 / 停机 / 所有权触发词全触）
- 日期：2026-12-22 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档 · ⑧ 载体 = `DeepSeek V4.1 Flash (deepseek)`
- 基线：HEAD = origin/main = `9af1840` · 准则 v1.99（未升版）· SELFTEST 849/849 · 步骤 0 三作用域 `TOTAL_FAIL=0`（tree changed=0 / index changed=0 / ci changed=2）· 起跑 R = 0、D = 0
- 角色链：①⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)`（fix1 亦 Flash）· ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)`（r1/r2 实现前核查 + r1 契约核对）· ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` 1 · 盲审 `independent-reviewer` + `GPT-5.3-Codex (copilot)` 常规档 1（必抽、另计 +1）· ⑦ `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 1+4（r1–r4 已用）+ `Gemini 4 Neon (copilot)` Extra High 交叉 1（同环）· ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM 批量辅助 0 次（未派发，如实登记）· 探针 0
- 环境：Windows 本机、非提升会话、不开 Ubuntu VM、不开网络代理、探针 0；真实 dispatch 提升腿由用户本人执行（未执行）
- 边界：零门表改动、零 CONTRACTS 改动、准则规则正文与版本零改动（v1.99 不动；`docs/DELIVERY_DIRECTIVE{,_EN}.md` 仅 §12.4 记录态追加 P131–P134 判定行 + Medium-1 注记）、零 schemas / fixtures（157）改动、零 `tools/gates/**` 判据本体改动；不宣称解锁 S-G1 / S-G8；不执行 commit / push（停于 ⑩ 请求授权，仅 origin SSH、绝不 gitee）

> 全文口径总注：本报告全部结论为事实记录或用户裁定转录；行号锚仅作定位提示，以磁盘原文为准；未执行项一律 fail-closed 归因，不冒充通过；真实 dispatch 试点执行腿（提升腿）由用户执行、UNCOVERED，本报告不记为通过、不宣称 S-G1 / S-G8 解锁。

## 1 结论摘要

| 项 | 结论 |
|---|---|
| 切片性质 | 实现/试点类（`[PILOT]` 单轨；真实候选 dispatch 试点）；M-L 高风险；零门表 / 契约 / 准则规则正文及版本改动 |
| 停点 1 | 用户 2026-12-22 真实裁定：五项全采 + 三项明确口径（A1 选定；提升腿由用户执行；本地结算面口径）；r2 停报点裁定：High-1 现有转录足以放行、审计缺口如实登记、补强义务 = 真实 dispatch 用户执行腿同一提升会话再取一次 secedit 片段、R = 3 确认续行、续行后任何新增 R 即停报 |
| 实现落地 | A1 唯一形态：`internal/console/cli.go` `run` 新增显式 opt-in 旗标 `--agent-identity`（闭集 `dedicated:<account>` / `restricted`，C1 闭集词汇），填入 `AgentRunnerCLIOptions.Identity`；零值缺省 = current；既有行为与用法文本逐字节守恒（fix1 已回退 `runUsage`）；门禁 / guard / adapters / `runtime_agent.go` 调用点零改动；新增 `internal/console/cli_agent_identity_test.go` |
| ③ 判定 | 实现前核查 r1 阻断（`SeBatchLogonRight` 非提升会话不可验证）→ 用户提升会话 secedit 转录 → r2 复验阻断闭合；契约事实核对 r1 结论 = PASS WITH FINDINGS（3 Low + 3 Info） |
| ④ 本地验证 | gofmt / 默认构建 / vet / linux vet / c6slot vet / 目标测试全绿（日志在 `04-local/`，fix1 后最终代码态刷新：默认与 c6slot 身份测试 PASS、console 全包 PASS） |
| 审查链 | ⑤ r1 预审 PASS；⑥ r1 独立扫描 PASS；盲审（Codex 常规档）FINDINGS（2 Medium 文档口径不一致，已整改）；⑦ r1 FINDINGS（2 High + 5 Medium + 1 Low）、r2 FINDINGS、r3 FINDINGS、r4 PASS；Neon 交叉 r1 FINDINGS（3 Medium + 3 Low，已处置）；GLM 批量未派发（0 次） |
| R / D | R = 3（R-1 ③ 阻断后补证复验（主控兜底）；R-2 盲审 2 Medium 返工；R-3 ⑦ r1 FINDINGS 整改）；D = 2（D-1 ③ 实现前核查 build 命令 / 输出路径未留证；D-2 ⑧a documenter 提前删除 tmp/P135-S2-REAL-DISPATCH-PILOT、违反 ⑧c 前只增不删、证据副本完整无损）；探针 0 |
| 未覆盖腿 | 真实 dispatch 试点执行（提升腿：受管身份真实 run + ACL 成对 apply / revert + 第二份 secedit 片段）由用户执行、UNCOVERED；本报告不记为通过 |
| §12.1 试点指标 | 观察窗口未收尾（真实 dispatch 执行腿未执行），指标尚不可测、登记为 pending；单轨 `[PILOT]` |
| 硬边界 | 试点通过不代表 S2 其余门禁（S-G8 等）通过 |
| 收口 | 停于 ⑩ 请求提交与推送授权（本片未执行提交或推送） |

## 2 停点 1 裁定转录

| 候选 | 裁定（用户 2026-12-22） |
|---|---|
| a 方案书 + 试点指标 + ⑦ 锁定 | 整包采纳 `01-proposal-r1.md`（A–H 全章）；生产选择面启用形态 = **A1**（`cli.go` `run` 新增显式 opt-in 旗标 `--agent-identity dedicated:<account>`，复用 C1 闭集词汇，填入 `AgentRunnerCLIOptions.Identity`；门禁 / guard / adapters / `runtime_agent.go` 调用点零改动；零值缺省 = current、默认构建恒拒绝、既有调用行为逐字节守恒）；ADR-062 义务（ADR-053 a-i 前提变化再裁定 + ADR-052 ③ 冲突消解）；`cli.go` 连续零改动记录在本片终结如实登记为「裁定使然」；旗标不写入 README / INSTALLATION / OPERATIONS；⑦ 锁定 Sol Max 深度档高风险 1+4 + Neon 交叉 1 同环 |
| b 双语等价与守恒 | 采纳：报告对 / 台账 / ADR-062 / DEV_PLAN 逐行镜像、六形状全等、numstat 对称；不扩白名单、unknown 即停报 |
| c 波及面与文档同步 | 采纳：按方案书 F 节执行；显式零改动清单逐件 SHA256 / LF 对证；DEV_PLAN P1.9 P135 条目与 ADR-062 按需落盘 |
| d 环境 + 提升腿 | 确认 Windows 本机、探针 0、不开 VM / 代理；提升腿 = 需要、由用户本人执行（受管令牌派生 + 四槽 deny 矩阵 apply / revert）；③ 在 ② 前磁盘复核机器状态在位性 |
| e 试点与轮次 | 指标五项锁定（自捕获率 ≥3/4、返工 ③ ≤2、返工 ④ ≤2、⑦ 无效轮次 0、主控兜底 ≤3、用户发现遗漏 0；通过判据 = 五项全达标）；单轨 `[PILOT]` + c6slot 构建口径确认；「真实计费」口径 = 本地成本账本严格解码 + 可审计结算计划（本地结算面成立、真实付费面不成立） |
| r2 停报点裁定 | High-1：现有转录足以放行、不重跑〇.5 提升腿；〇.5 历史 SID 枚举缺盘存记录 = 审计缺口、如实登记；补强义务 = 真实 dispatch 用户执行腿同一提升会话再取一次 secedit 导出片段并归档；R = 3 确认续行（续行后任何新增 R ⇒ 立即停报）；r2 时 D = 1 已登记、⑧a 新增 D-2（合计 D = 2） |

## 3 实现方案与落地（A1）

| 项 | 落地（事实） |
|---|---|
| 旗标解析 | `parseAgentRunnerIdentityFlag`：闭集恰两 kind（`restricted` 禁带账户；`dedicated:<account>` 必带短名、禁 `\` / `@`）；显式空值、`current`、`appcontainer`、未知 kind 一律拒绝 |
| 缺省分离 | `set.Visit` 区分「未给」（零值 = current）与「显式空」（usage error）；解析在 `set.Parse` 后、任何文件读取与副作用之前 |
| 消费者约束 | 非 current 且链定义无可执行 / 受管步骤（noop 链）⇒ usage error，拒绝而非静默忽略；受管（supervised）链落入既有互斥拒绝 |
| 单一来源接线 | `agentRunnerRunInputs.agentIdentity` → `AgentRunnerCLIOptions.Identity` → 既有 C1 调试点 `agentRunnerValidateIdentitySelectionForRoot`；门禁 / guard / adapters / `runtime_agent.go` 零改动 |
| 守恒 | 零值缺省路径行为不变；`runUsage` 与既有错误输出逐字节守恒（fix1 回退；新增字节级断言钉住） |
| 测试 | 新增 `internal/console/cli_agent_identity_test.go`（闭集正反例、零足迹、缺旗标守恒、受管互斥、`anyProvided` 三态、usage 字节、全链透传至门禁拒绝） |

## 4 本地验证与机械读数

| 项 | 读数 | 证据 |
|---|---|---|
| gofmt | exit=0 | `04-local/gofmt.txt` |
| `go build ./...` | exit=0 | `04-local/go-build.txt` |
| `go vet ./...` | exit=0 | `04-local/go-vet.txt` |
| `GOOS=linux go vet ./internal/console` | exit=0 | `04-local/go-vet-linux.txt` |
| c6slot vet | exit=0 | `04-local/go-vet-c6slot.txt` |
| 身份聚焦测试（默认构建） | `ok internal/console 0.785s` | `04-local/go-test-console-identity.txt` |
| 身份聚焦测试（c6slot 构建） | `ok internal/console 2.595s` | `04-local/go-test-console-c6slot-identity.txt` |
| console 全包测试 | `ok internal/console 20.118s` | `04-local/go-test-console.txt` |

- 日志刷新说明：N-M2 处置后在最终代码态重跑；`03-verify-r1.md` 的 `2.040s` 为 fix1 前读数，不替代本表。
- ③ 机械读数（实现前核查）：r1 `TEST: BLOCKED`（`SeBatchLogonRight` 不可验证）→ r2 `TEST: DONE`；契约事实核对 r1 `TEST: PASS WITH FINDINGS`。

## 5 门表零改动证明

- 门表 `docs/validation/s1-exit{,_EN}.md` 本片零改动（只读引用、未改写）。
- 机械读数：`s1-exit.md` 10221 B、SHA256 `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc`；`s1-exit_EN.md` 11792 B、SHA256 `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a`。
- 本片不宣称任何门解锁、不自行判 S-G 门；S-G1 / S-G8 复验输入待真实 dispatch 用户执行腿产出。

## 6 审查链记录

| 环节 | 载体 / 模型 | 轮次 | 结论 | 证据 |
|---|---|---|---|---|
| ⑤ 预审 | `deep-reasoner` · V4 Pro | r1 | `PRE-REVIEW: PASS` | `04-reviews/05-pre-review-r1.md` |
| ⑥ 独立扫描 | `independent-reviewer` · MAI Code 2 Flash | r1 | 独立扫描 PASS（3 Low） | `04-reviews/06-scan-r1.md` |
| 盲审（必抽） | `independent-reviewer` · Codex 常规档 | r1 | `BLIND REVIEW: FINDINGS`（2 Medium，已整改） | `04-reviews/07-blind-review-r1.md` |
| ⑦ 终审 | `independent-reviewer` · Sol Max | r1 | `FINAL REVIEW: FINDINGS`（2 High + 5 Medium + 1 Low） | `04-reviews/07-final-review-r1.md` |
| ⑦ 复审 | Sol Max | r2 | `RE-REVIEW: FINDINGS` | `04-reviews/07-final-review-r2.md` |
| ⑦ 复审 | Sol Max | r3 | `RE-REVIEW: FINDINGS` | `04-reviews/07-final-review-r3.md` |
| ⑦ 复审 | Sol Max | r4 | `RE-REVIEW: PASS` | `04-reviews/07-final-review-r4.md` |
| 交叉审查 | `independent-reviewer` · Neon Extra High | r1 | `CROSS-REVIEW: FINDINGS`（3 Medium + 3 Low） | `04-reviews/08-neon-cross-r1.md` |
| 交叉处置 | 主控处置记录 | — | N-M1 逐字补档；N-M2 日志刷新 + 快照登记；N-M3 R 合并口径；N-L1 ADR-062 残余；N-L3 笔误修正；N-L2 登记 | `04-reviews/08-neon-cross-r1-disposition.md` |
| GLM 批量辅助 | `deep-reasoner` · GLM-5.3-Flash | 0 次 | 未派发（如实登记） | 派单回执目录无 GLM 回执 |

- 派单回执：`06-dispatch-receipts/` 16 份 JSON（角色 / 模型 / 阶段 / 时间）。
- ⑥ 跳过：⑥ 五段原文已逐字归档于 `04-reviews/06-scan-r1.md`；按 ⑧a 口径本报告不逐字转录、不改写原文（§7.2.1 非空理由豁免转录）。

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ③ 实现前核查 r1 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: BLOCKED` | `06-dispatch-receipts/03-preimpl-r1.json` |
| ③ 实现前核查 r2 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` | `06-dispatch-receipts/03-preimpl-r2.json` |
| ③ 契约事实核对 r1 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | `06-dispatch-receipts/03-verify-r1.json` |

## 7 残余、未覆盖与边界登记

| 编号 | 项 | 登记 |
|---|---|---|
| U-1 | 真实 dispatch 试点执行腿（提升腿）未执行 | UNCOVERED，由用户执行；受管身份真实 run + ACL 成对 apply / revert + 第二份 secedit 片段均未取证；本报告不记为通过、不宣称 S-G1 / S-G8 解锁；命令序见 `09-elevated/README.md` |
| R-7-1 | 陈旧注释 | `runtime_agent.go:69-71` 仍称无 CLI 旗标设置该值；零改动边界内保留；已登记 ADR-062 残余 |
| R-7-2 | 解析器空白 / 冒号口径 | 账户前后空白原样存入（下游均 trim）；`dedicated:a:b` 被接受（准入主体绑定处 fail-closed）；与 C1 接受集无分歧，登记待后续收紧 |
| R-7-3 | 结算未回写磁盘成本账本 | terminal-intent 记录 + 结算条目内嵌 R/C recordHash + usage 严格解码构成审计面；本地结算面成立、真实付费面不成立；盘账本持久化另立议题 |
| R-7-4 | 准入状态 `runRoot` 指向已删 P133 目录 | 维持不校验（C1 卷前提走 kernel32 探针）；并入 P133 §7 R-8 键名对齐候选 |
| R-7-5 | 〇.5 历史 SID 枚举缺盘存记录 | 审计缺口，如实登记、不追溯补证、不新立 OB；补强义务 = 执行腿同一提升会话再取 secedit 片段 |
| R-7-6 | ⑦ r1 逐字原文归档 | N-M1 已逐字补档 `04-reviews/07-final-review-r1.md`（非要点重建） |
| R-7-7 | D-1 | ③ 实现前核查 build 命令 / 输出路径未留证；无 P135 残留；仓库根 `prfrail.exe` 为 P135 之前默认构建（mtime 10:29:54），非本片产物 |
| R-7-8 | R 记账 | R = 3（R-1 / R-2 / R-3）；r2 / r3 连续文档措词返工 = 同环同根因并入 R-3（不新增 R）；续行后未新增 R；D = 2；探针 0 |

## 8 试点指标（§12.1）

| 指标 | 试点目标 | 本片读数 |
|---|---|---|
| 缺陷自捕获率 | ≥ 3/4 | pending（观察窗口未收尾） |
| 返工 ③ | ≤ 2 | pending（真实 dispatch 执行腿未执行） |
| 返工 ④ | ≤ 2 | pending（真实 dispatch 执行腿未执行） |
| ⑦ 无效轮次 | 0 | pending（观察窗口未收尾） |
| 主控兜底 | ≤ 3 | 已发生 R = 3（记录态；窗口收尾后按固定分母复算） |
| 用户发现遗漏 | 0 | pending（观察窗口未收尾） |

- 单轨 `[PILOT]`；观察窗口 = 步骤 0 起跑至 ⑦ 终审闭环；分母固定 = 我方 + 审查方 + 用户（按条计、同根因合并）。
- 试点状态 = 未收尾（真实 dispatch 用户执行腿未执行）；本报告不宣称试点通过、不宣称通过判据达标。
- 硬边界：试点通过不代表 S2 其余门禁（S-G8 等）通过。
- 通过后默认构建是否启用 c6slot 另行裁定、不随本片。

## 9 计量与账目

| 角色 | 模型 | 额度 / 实读 |
|---|---|---|
| 主控 | `DeepSeek V4.1 Flash (deepseek)` Max | 全程一档 |
| ①⑤ | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1+1（1 读） |
| ② | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | r1 + fix1 |
| ③ | `prfrail-tester` · `DeepSeek V4.1 Flash (deepseek)` | r1/r2 实现前核查 + r1 契约核对 |
| ⑥ | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 1 |
| 盲审 | `independent-reviewer` · `GPT-5.3-Codex (copilot)` 常规档 | 1（必抽、另计 +1） |
| ⑦ | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max | 1+4（r1–r4 已用） |
| ⑦ 交叉 | `independent-reviewer` · `Gemini 4 Neon (copilot)` Extra High | 1（同环） |
| ⑧ | `prfrail-documenter` · `DeepSeek V4.1 Flash (deepseek)` | r1（⑧a）+ r2（⑧b） |
| GLM 批量辅助 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 0 次（未派发） |
| 探针 | — | 0 |

- R = 3、D = 2；R≥2 ⇒ 高风险切片（已标记）；D 累计达 3 ⇒ 停报。
- 计费口径：探针 0 + 离线 pinned CLI ⇒ 本地成本账本严格解码 + 可审计结算计划；本地结算面成立、真实付费面不成立；真实 BYOK 付费腿另立议题、不属本片。

## 10 机械读数与门禁

| 项 | 读数 |
|---|---|
| 步骤 0 SELFTEST | `PASS 849/849` |
| 步骤 0 三作用域 | tree changed=0 / index changed=0 / ci changed=2，均 `TOTAL_FAIL=0` |
| 机械读数基线 | ADR 61 / OB 166 / DR 23 / 试点顺延 33 |
| 滚动窗口 | v112=257 / v113=258 / v114=259（no-tail 口径） |
| ⑨ 三作用域（最终暂存集 83 路径） | tree / index changed=83、ci changed=2，均 `TOTAL_FAIL=0`（`05-gates/final/gate-tree.txt` / `gate-index.txt` / `gate-ci.txt`） |
| ⑨ SELFTEST | `SELFTEST: PASS 849/849`（`05-gates/final/selftest.txt`） |
| ⑨ 格式 / 构建 / 静态检查 | `gofmt -l internal cmd` 空；`go build ./...`、`go vet ./...`、`GOOS=linux go vet ./internal/console`、`go vet -tags c6slot ./internal/console ./internal/adapters` 均 exit 0；`c6slot` 真实候选构建 exit 0（`05-gates/final/*.txt`） |
| ⑨ 测试与契约 | 定向（默认 + c6slot）pass；`go test ./...` 全绿；`npm --prefix tools/contracts test` 4/4 pass / 0 fail（fixtureCount=157）（`05-gates/final/contracts-npm-test.txt`） |
| ⑨ 双语 / G4b / 证据包 | G3(a) 双语对称 PASS；G4b `unknown=[]`；`git diff --cached --check` exit 0；证据包 71 项 = 69 载荷 + `MANIFEST.md` + `SHA256SUMS.txt`（`05-gates/final/gate-*.txt`） |

## 11 边界零触声明

| 边界 | 状态 |
|---|---|
| 准则规则正文与版本（v1.99） | 零改动；仅 §12.4 记录态追加 P131–P134 判定行 + Medium-1 注记（用户裁定、不得作先例） |
| CONTRACTS | 零改动 |
| 门表 `docs/validation/s1-exit{,_EN}.md` | 零改动（§5 SHA256 对证） |
| schemas / fixtures（157） | 零改动 |
| `tools/gates/**` 判据本体 | 零改动 |
| P124–P134 报告对与证据包 | 冻结、零改动 |
| README / INSTALLATION / OPERATIONS | 零改动（旗标不写入；文档化 = 本报告 + ADR-062 + 帮助文本） |
| ARCHITECTURE / BUSINESS_WORKFLOWS / SECURITY | 零改动 |
| sessbridge | 零改动 |
| 生产代码改幅 | 仅 `internal/console/cli.go` + 新增 `internal/console/cli_agent_identity_test.go` |

## 12 提交与 CI 回填槽

| 槽位 | 内容 |
|---|---|
| 提交 / 推送 | 已执行（2026-12-22 用户同轮授权；仅 origin SSH、绝不 gitee）：`9af1840..b262ab6` `main -> main`；工作树干净 |
| 提交号 | `b262ab686f6ee47d7dc6b6d5665bfa45c78b7851`（short `b262ab6`）；提交信息 `feat: P135 S2-REAL-DISPATCH-PILOT agent-identity selection surface, reports and evidence pack` |
| CI run 号 | `51025035924`（https://github.com/larsonzh/prfrail/actions/runs/51025035924） |
| CI 结论 | `success`；双腿 `Go ubuntu-latest` / `Go windows-latest` success（其余 3 job skipped）；两腿 `SELFTEST: PASS 849/849`、`GATE REPORT scope=ci changed=83`、`TOTAL_FAIL=0`、包级 `ok` 行齐全 |
| 回填口径 | 按准则 §11.2 回填，回写字段取自实际证据；偏差注记：授权文本 `changed=2` 系起草笔误（提交前本地基线读数），CI 门禁按 `HEAD^1..HEAD` 差集计 = 83，经用户裁定校正、**不记 D、不得作先例**；提升腿维持 UNCOVERED 口径（执行前试点结论 = pending 用户腿） |

## 13 变更清单（artifacts）

本片变更集（以 `git status --porcelain=v1 -uall` 与 `git diff --cached --name-only` 为准；`tmp/` 不入清单）：

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/00-briefing.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/00-step0/gate-ci.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/00-step0/gate-index.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/00-step0/gate-tree.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/00-step0/selftest.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/00-step0/step0-baseline.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/02-stop1/02-medium-ruling.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/03-preimpl/03-precheck-r1.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/03-preimpl/03-precheck-r2.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/03-preimpl/03-secedit-sebatchlogonright.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/03-verify/03-verify-r1.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-local/go-build.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-local/go-test-console-c6slot-identity.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-local/go-test-console-identity.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-local/go-test-console.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-local/go-vet-c6slot.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-local/go-vet-linux.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-local/go-vet.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-local/gofmt.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-reviews/06-scan-r1.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-reviews/07-blind-review-r1.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-reviews/07-final-review-r1-disposition.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-reviews/07-final-review-r1.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-reviews/07-final-review-r2-ruling.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-reviews/07-final-review-r2.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-reviews/07-final-review-r3.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-reviews/07-final-review-r4.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-reviews/08-neon-cross-r1-disposition.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/04-reviews/08-neon-cross-r1.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/c6slot-build.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/contracts-npm-test.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/gate-ci.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/gate-index.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/gate-tree.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/git-diff-cached-check.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/git-diff-cached-names.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/git-diff-cached-numstat.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/go-build.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/go-test-console-c6slot-identity.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/go-test-console-identity.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/go-test-default-all.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/go-vet-c6slot.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/go-vet-linux.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/go-vet.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/gofmt.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/05-gates/final/selftest.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/01-proposal-r1.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/02-implement-fix1.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/02-implement-r1.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/03-preimpl-r1.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/03-preimpl-r2.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/03-verify-r1.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/06-scan-r1.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/07-blind-review-r1.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/07-final-review-r1.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/07-final-review-r2.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/07-final-review-r3.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/07-final-review-r4.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/08-docs-a-r1.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/08-docs-b-r1.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/06-dispatch-receipts/08-neon-cross-r1.json	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/09-elevated/README.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/MANIFEST.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/SHA256SUMS.txt	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/freedom-list.md	repo
docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/input-list.md	repo
docs/validation/p135-s2-real-dispatch-pilot.md	repo
docs/validation/p135-s2-real-dispatch-pilot_EN.md	repo
internal/console/cli.go	repo
internal/console/cli_agent_identity_test.go	repo
```
