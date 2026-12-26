# P142 `S2-SG8-REVALIDATION-3` · 审查输入包（只读材料；仅事实与锚点，不含 ⑤/⑥/⑦ 结论）

- 切片：P142 `S2-SG8-REVALIDATION-3`（S-G8 判定式第三次复验 + 环境前置登记 · 验证复验 + 条件实现类 · M · 中高风险 · `[SLICE]` · 探针 0）
- 基线：`HEAD = origin/main = b660943e4e19e48782f31918b234ff02da76feb3`；准则 v1.99（未升版）；SELFTEST 849/849；步骤 0 三作用域 `TOTAL_FAIL=0`（index 0 / tree 0 / ci 4）。
- 环境：Windows 本机；不开 Ubuntu VM、不开网络代理；`GOOS=linux go vet` 对向覆盖编译面；P135 提升腿不重跑、证据只读引用。
- 输入包口径：本文件为各审查环节（⑤ / ⑥ / 盲审 / ⑦）的共享只读输入；仅陈述事实、锚点、变更清单与硬边界；回执 / 报告由主控在审查后归档。

## 1 切片目标（起跑消息要点）

1. 复验 `S-G8-unlockable := P1 ∧ P2 ∧ P3`（P114 §4）：逐因子 + 四反例 + 四推翻条件 + P108 §4.3 七项口径，如实记录；即便逐因子全真也只进入可重评面，本片不宣称解锁、不改门表。
2. 环境前置登记（协议先行，硬）：提升令牌须持有 `SeAssignPrimaryTokenPrivilege`；落点两案（A = `docs/CONTRACTS{,_EN}.md` 前置句 / B = `docs/INSTALLATION{,_EN}.md` §1.2）由停点 1 裁定；P122 风险闭环形态（OB-167 或台账注记）由停点 1 裁定。
3. 报告对 + 证据包：P135 关键证据复制入库并引用原件 SHA256（`tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集零改动）。
4. 门表 `docs/validation/s1-exit{,_EN}.md` 零改动；P135 提升腿不重跑；零生产代码 `internal/**`；不 commit/push（停于 ⑩ 报授权）。

## 2 停点 1 用户裁定（2026-12-26，原文见 `02-stop1/02-stop1-ruling.md`）

- a：采纳复验方案书 —— 判定式 false（P1 = 真 / P2 = 假 / P3 = 假；推翻条件④ 首命中 ⇒ 按 P114 §4 原文「断言推翻、S-G8 维持 blocked」）；报告对须显式写「维持 blocked、不宣称解锁」；三锚（旗标解析 + anchor 字段 + 转录 argv）交 ③ 逐锚核对。
- ① 登记落点：**案 B**（`docs/INSTALLATION{,_EN}.md` §1.2，numstat 各 `+3/-0`）；案 A 不落 ⇒ `docs/CONTRACTS{,_EN}.md` 零改动（⑨ 机械核对）。
- ② P122 风险兑现闭环：**OB-167**（§12.4 行；实测兑现范围**仅** `SeAssignPrimaryTokenPrivilege`，其余特权未实测明写、不作闭环宣称；四要素按方案书 §8）。
- ③ ⑦ 维持锁定案 B：`independent-reviewer` + `GPT-6.2 Sol (copilot)` Max **M 档 1+2**（末轮收窄输入）+ `Gemini 4 Neon (copilot)` Extra High 交叉 1（同环）；口径修正 = §7.5 分层 M 档行字面 = 1+2 ⇒ **不构成额度例外、不按 OB-37 降档登记**；ADR-068 如实注记「历次同类片（P124/P131/P141）按高风险行 1+3/1+4 执行、本片经用户 2026-12-26 裁定按 M 档行 1+2 执行（预算背景 = 本月 Copilot Max 已用 99%、额外预算 0%）、不得作先例」。
- ④ ⑥ 判读二义（方案书「未执行」vs 主控注记「comparison gate passed on real argv」）交 ③ 裁定统一口径；报告按 ③ 结论落笔，不预判。
- ⑤ 转录件瑕疵：落 `03-p135-elevated/slot-payloadlen-reconciliation.md` + 报告 §残余如实登记（三处）；tmp 转录件零改动；以磁盘槽位表与终局 JSON 为准。
- b/c/d/e 确认：b 双语等价 + 守恒；c 完整 §12 文档同步 + ADR-068 必登记 + CONTRACTS 零改动机械核对；d Windows 本机、无 VM/代理、探针 0、不重跑；e ② Flash 必派（升级条款预授权但未触发）、③ Flash ≥1、⑤ V4 Pro 1+1、⑥ MAI ≤3、盲审 1（触「身份」、⑦ 前、不附清单、另计 +1）、⑦ 案 B、⑧ 实派、GLM ×3、探针 0、无加轮。
- 边界：不宣称 S-G1/S-G8 解锁、门表零改动、准则 v1.99 未升版、零生产代码、不 commit/push、不做 gitee、P135 提升腿不重跑。

## 3 判定式与既有结论摘录（方案书 + ③ 复核）

- 判定式：`S-G8-unlockable := P1 ∧ P2 ∧ P3` = **false**（P1 = 真、P2 = 假、P3 = 假）。
- P1（enforcement 真实接入落地）= 真：三子面（guard 机制实现 / 观测切换 / 装配路径真实使用）全真。
  - 三锚（③ 已逐锚核对通过）：`internal/console/cli.go:350` 旗标 `--agent-identity` 声明、`:364-376` 解析（`parseAgentRunnerIdentityFlag` 定义 `:535`）、`:421` → `executeAgentRunnerRun`（`:664`）→ `:806` `Identity: inputs.agentIdentity`；测试 `internal/console/cli_agent_identity_test.go:259`；anchor 字段 `identityWiring="dedicated"`、`identityWriteProof` 非空（71 字符，前缀 `sha256:2070d618…`）、`managedWriteProofShape="creation"`；转录 §9 `:453` argv 含 `--agent-identity dedicated:pfrail-agent`。
- P2（S1 同身份恒拒解除实证）= 假：guard 预检与 Step 6b 通过（anchor 落盘 + acl rerun7 `ok=true` / 5 项 verification 全 true / revert `zero-difference`）；真实 dispatch 三事件 = 部分（permit `claimed`、R 槽 1141 B / payloadLen 1125、launch-intent 槽 831 B / payloadLen 815 含 launch receipt、spawn pid=3060、子进程真实运行）；`launches/` 无 `identity.*`、`terminals/` 无 `terminal-closure.*`；state-events 11 条终态 chain FAILED；终局串 `AgentRunner launch identity unproven: AgentRunner replay store publication durability unproven: process identity publication: spawned process reclaimed (stopped)`；S1 对照件子面未满足（探针 0；P124 裁定 b 口径 = 同实例确定性 + 拒因恒同；跨实例逐字节恒等结构性不可行，FileID 根因）。
- P3（七项验收口径可执行且通过）= 假：① 通过（仅可用性面；P135 availability 为 gen 离线声明记录，不充当真实探针）；② R-1 不可执行；③ 未通过（fail-closed，无 completed / 无 postflight）；④ 未执行（部分观测：stub.pid 非空 5 B、stub-child.pid 0 B；缺失态未注入）；⑤ 部分（不判通过：usage.json 可严格解码，cost-ledger settled=0 / unknownReserved=1000 无结算）；⑥ **部分（③ 统一裁定）**；⑦ 未执行。
- ③ 对 ⑥ 的**统一裁定**（停点 1 ④ 授权）：`agentRunnerValidateEnforcementArgv`（`internal/console/runtime_agent.go:276` 调用、`:2005` 定义）在 C2 真实 argv 上实际运行并放行（argv 含 `--available-tools` / `--deny-tool` / 双 `--deny-url`，C2 越过 Step 1 产出全部 run 产物）；但 `enforcement.json` / `capability.json` 记录源为 `gen` 离线声明（`gen/main.go:225/239/242-243/245` `doDigest(..., "declared")`），不构成真实矩阵对照 ⇒ **⑥ = 部分、不判通过**；**不改变 P3 = 假**。方案书 §5 ⑥ 原文「未执行」以 ③ 裁定为准，报告对按 ③ 裁定落笔。
- 四反例（① 守恒按 P114 原文判据保留 / ② 身份回归 / ③ S1 同身份对照按裁定口径 / ④ 平台等价）：均成立；守恒判据 = 受保护域任一 mutation right 获授 ⇒ REFUSED、零 dispatch（P114 §4 原文）；历史 restricted 负例见 P124 ce1（2/2 PASS）；本片 P135 为受保护域观测通过后的 dedicated 正向派发（非 mutation right 获授后的派发）、同条件负例未新增（探针 0），补充实测不替代原负例；方案书 §3 ① 的「口径重写 / 零 dispatch 子句已失效」表述按 ⑦ H-1 更正（不改方案书原件）。
- 四推翻条件：①②③ 未命中；**④ 首命中**（Step 6b 通过且 ② R-1 不可执行）⇒ 按 P114 §4 原文「断言推翻、S-G8 维持 blocked」；其余项结果只归 P3、不作为④的依据。
- 门表状态（只读）：`docs/validation/s1-exit.md` 无独立 S-G8 行；`:52` 门表格「核心任务链与 fail-close 场景」状态 `BLOCKED`（内含「其余门（S-G2~S-G6、S-G8）仍待」）；`:62` 说明本文件不引入 `S-G1`…`S-G8` 编号；无任何解锁表述。

## 4 本片已落盘变更（② + ③）

### 4.1 文档登记（`git diff --cached --numstat` 实测）

| 文件对 | numstat（CN / EN） | 落点 |
|---|---|---|
| `docs/INSTALLATION{,_EN}.md` | `3 0` / `3 0` | §1.2 新节：标题 `:58`、空行 `:59`、段落 `:60`，段落直连 `:61` `## 2.` |
| `docs/DELIVERY_DIRECTIVE{,_EN}.md` | `1 0` / `1 0` | §12.4 OB-167 行 `:1319`（紧接 OB-166；CN 状态 `**已登记**` / EN `**Registered**`；OB max 166→167；版本 v1.99 未动） |
| `docs/ADR_REGISTER{,_EN}.md` | `1 0` / `1 0` | ADR-068 行（CN `:79` / EN `:80`，紧接 ADR-067；含口径修正注记；ADR max 67→68） |
| `docs/t027/REMAINING_SLICES{,_EN}.md` | `26 0` / `26 0`（步骤 0 段 + 停点 1 段） | P142 段：起跑登记 + 停点 1 裁定段（CN `:3704` / `:3706`；EN `:3691` / `:3693`） |
| `docs/DEV_PLAN{,_EN}.md` | `1 0` / `1 0`（步骤 0） | P1.9 P142 行 |

- 显式零改动（③ 已按 SHA256 / diff 复核）：`docs/CONTRACTS{,_EN}.md`（CN `31d7b59f…` / EN `d5f3a69b…`）、`docs/validation/s1-exit{,_EN}.md`（CN `07864149…` / EN `6cf72dca…`）、准则版本 v1.99、`internal/**`、`tools/gates/**`、`schemas/**`、`fixtures`（157）、`.github/**`、P114/P121/P124/P125/P131/P140/P141 冻结报告对与证据包、sessbridge。

### 4.2 证据包（`docs/validation/evidence/P142-S2-SG8-REVALIDATION-3/`）

- 根：`00-briefing.md`、`freedom-list.md`、`input-list.md`。
- `00-step0/`：`baseline-summary.md` + `gate-baseline-{ci,index,tree}.txt` + `selftest-baseline.txt`。
- `01-plan/01-proposal-r1.md`（① 方案书）。
- `02-stop1/02-stop1-candidates.md`、`02-stop1/02-stop1-ruling.md`（用户裁定原文转录）。
- `03-p135-elevated/`（34 件）：32 份 P135 证据字节复制（`03-transcript-20261226.txt`、`02-transcript-20261224.txt`、`probe-main.raw.txt`、`acl-*.json/txt`、`inputs/*`、`run-root/*` 槽位与运行件）+ 2 份派生件 `final-error.json`（510 B，终局 JSON 逐字）与 `slot-payloadlen-reconciliation.md`（BOM+LF，槽位 payloadLen 对账 + 转录件瑕疵登记（初验三处，后经 ⑦ 交叉补记第四处顺序瑕疵，见对账件 §3）+ 复制核对表）。
- `03-verify/03-fact-check-report.md`（③ 事实核对报告，24434 B，末行 `VERIFY: PASS`）。
- `04-reviews/`（本文件与差异快照；审查轮次报告随后归档）。
- 备注：`MANIFEST.md` / `SHA256SUMS.txt` 将在 ⑧a 归档时补齐（当前门禁 G8-a 因缺两件而红属预期；其余判据绿）。

### 4.3 关键证据锚（03-p135-elevated/，字节与 SHA256 均经 ③ 重算）

- `03-transcript-20261226.txt`：30752 B，`4CCF8B691961961D5D568A8BB0E4E12F2CDA262F3E4EB7C4EDA134FBF7C37CE1`。
- `run-root/policy-anchor.json`：533 B，`6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333`。
- `run-root/request.slot`：1141 B / payloadLen 1125（`B2CD5DDC…B2FAFE1`）；`run-root/launch-intent.slot`：831 B / payloadLen 815（`1ED8F22F…D66DA6DE`）；`run-root/completion.slot` 与 `run-root/terminal-intent.slot`：16 B / payloadLen 0（同 SHA256 `A9B0B63E…38615CC1`）。
- `run-root/state-events.jsonl`：6153 B（11 条，末 3 条 step / task / chain 均 `FAILED`）；`run-root/managed-process.identity.json`：44 B（`{"pid":3060,"startToken":"01dd95348223a6fc"}`）；`run-root/runs/stub.pid`：5 B（`3060\n`）；`stub-child.pid`：0 B；`usage.json`：39 B（`{"calls":2,"tokens":123,"durationMs":5}`）；`logs/stdout.log`、`logs/stderr.log`：各 23 B（`proofrail-run-complete\n`）。
- `run-root/cost-ledger.json`：1781 B（settledAmountMicros=0 / unknownReservedAmountMicros=1000）；与 `inputs/cost.json` 逐字节同。
- 原件对照：`tmp/P135-S2-REAL-DISPATCH-PILOT/` 34 件原件逐件重算 SHA256 与步骤 0 快照相等（不符 0）⇒ tmp 工作集零改动。

### 4.4 本地机械读数（④ 初步）

- `gofmt -l cmd internal tools examples` 空输出；`go build ./...` exit 0；`go vet ./cmd/... ./internal/... ./tools/... ./examples/...` exit 0；`GOOS=linux go vet`（同范围）exit 0。
- `go test -count=1`（默认构建，同范围）exit 0：15 包 `ok`、4 包 `[no test files]`。
- `go test -count=1 -tags c6slot`（同范围）exit 0：15 包 `ok`、4 包 `[no test files]`。
- `node --test tools/contracts/contracts.test.js`：tests 4 / pass 4 / fail 0（fixtures 157 未改）。
- `node tools/gates/selftest.js`：`SELFTEST: PASS 849/849`。
- 三作用域门禁（preliminary）：G4a / G4b（`newCjk=436 unknown=[]`）/ G3(a) / G6 / G1 / G1-a / G1-b / G2 / G3-b / G9 绿；仅 G8-a 因证据包尚未带 `MANIFEST.md` / `SHA256SUMS.txt` 而红（⑧a 归档后收敛）。
- 注：`gofmt -l .` / `GOOS=linux go vet ./...` 的模块级通配会把 gitignored 的 `tmp/P135-S2-REAL-DISPATCH-PILOT/{gen,probe}` 纳入（Windows-only `syscall.NewLazyDLL`），属既有只读工作集，非本片改动；故 ④ 采用排除 tmp 的范围命令。

## 5 审查重点（⑤ / ⑥ / ⑦ 共用口径）

1. 判定式结论与 P114 §4 原文是否一致（推翻条件④ 命中 ⇒ 断言推翻、S-G8 维持 blocked；无任何解锁表述 / 无门表改动）。
2. 案 B 落文（`INSTALLATION{,_EN}.md` §1.2）是否与停点 1 裁定 / 方案书 §7.2 草案逐字一致、CN/EN 语义等价、不越界宣称（其余特权未实测不宣称）。
3. OB-167 是否四要素完整、只写实测兑现范围（`SeAssignPrimaryTokenPrivilege`）、状态闭集合法、编号与落点正确。
4. ADR-068 是否准确记录停点 1 裁定与口径修正（M 档 1+2、不构成额度例外、不按 OB-37 降档登记、历次同类片 1+3/1+4、不得作先例），边界清单是否齐全。
5. 台账 P142 停点 1 段是否忠实、CN/EN 对称。
6. ③ 报告的锚点核对与 ⑥ 统一裁定是否证据充分、无过度推断；方案书「⑥ 未执行」与 ③ 裁定「部分」的差异是否如实披露且不改因子结论。
7. 证据保真：槽位对账、转录件瑕疵登记（对账件 §3 四处）、`final-error.json` 逐字、34 件核对、tmp 零改动、probe CRLF 以 `.raw.txt` 保真的处置是否合规。
8. 编码 / 双语 / 门禁纪律：BOM+LF、CN/EN 行数对称（G3(a)）、无 G4b 未知新字、G6-4 / G6-6 闭集合规。
9. 硬边界：无 S-G1/S-G8 解锁宣称；门表 / CONTRACTS / schemas / fixtures / `tools/gates/**` / 生产代码 / 冻结件零改动（准则规则正文与版本（v1.99）零改动、不升版，仅 §12.4 追加 OB-167 记录行）；未 commit / push；无 gitee；未重跑提升腿；探针 0。

## 6 硬约束（复述，审查时逐条对照）

- 不宣称 S-G1 / S-G8 解锁，不改门表 `docs/validation/s1-exit{,_EN}.md`（零改动）。
- 不改准则规则正文与版本（`DELIVERY_DIRECTIVE{,_EN}.md` 版本仍 v1.99、不升版；仅按停点 1 裁定在 §12.4 追加 OB-167 记录行，CN/EN 各 `+1/-0`）；不改 `docs/CONTRACTS{,_EN}.md`（案 A 未落）。
- 零生产代码 `internal/**`；零 `tools/gates/**`、`schemas/**`、fixtures（157）改动；冻结报告对与证据包零改动；`tmp/P135-S2-REAL-DISPATCH-PILOT/` 工作集零改动（只读）。
- 编码：`.md` / `.ps1` = UTF-8 with BOM + LF；`.json` / `.txt` / `.go` = without BOM + LF（字节复制件保持原字节）。
- 探针 0；P135 提升腿未重跑；不开 VM / 代理；未 commit、未 push（停于 ⑩ 报授权；origin only，绝不 gitee）。
- 审查只读：不得修改任何文件；结论以报告文本返回。
