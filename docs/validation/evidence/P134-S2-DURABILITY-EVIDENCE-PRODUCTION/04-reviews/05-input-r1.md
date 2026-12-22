# P134 ⑤ 预审输入包 r1（2026-12-21）

- 切片：`S2-DURABILITY-EVIDENCE-PRODUCTION`（P134）· 实现/验证类 · M 中高风险 · 主控 = `DeepSeek V4.1 Flash (deepseek)` Max。
- 停点 1 用户裁定：`tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/02-stop1/02-stop1-ruling.md`（方案 X；关键决策 B 不启用 c6slot；⑦ 锁定 Sol Max M 1+2 + Neon 交叉 1 同环）。
- 已批准方案：`tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/01-plan/01-proposal-r1.md`。
- 当前 HEAD = `7d626bf`（未提交、未推送）；工作区已暂存（23 路径，`git status --porcelain` 全为 `M `/`A `，无未暂存改动）。

## 输入材料（请只读）
- `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-r1.diff`（完整 `git diff --cached`，206,869 字节）
- `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/05-r1.numstat.txt`
- `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/03-verify/`（③ 核对输出；结论 `TEST: PASS WITH FINDINGS`，7 Low；已由 fix1 处置，见下）
- `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-build/`（② 原始输出）与 `04-build-fix1/`（③ Low 修复后原始输出）
- `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-gates/`（④ 主控验证：gofmt/build/vet/linux vet/linux c6slot vet/go test ./.../selftest 849/npm contracts 4：4 通过且 fixtureCount=157/gate index `TOTAL_FAIL=0` changed=23）
- `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/`（真实 50 轮矩阵产物：`premise.json`、`rounds/r001..r050/`、`journal.jsonl`、`matrix/{plan,cut,reconcile,verdict}.json`、`verifier/`）
- 代码与测试：`git diff --cached` 中的全部 23 路径（重点：`internal/adapters/agent_runner_replay_store_c6_evidence.go`、`internal/adapters/agent_runner_native_p134_windows_test.go`、`internal/adapters/agent_runner_publication_durability_*`、`tools/p134-rig/*.ps1`、console 测试分档变更）
- 契约：`docs/CONTRACTS.md` B1/B2（约 :243-245）+ §7 附件 C（约 :310-322）；A7/B3b 五条件先例：`docs/validation/t027-b3b-durability.md`

## ③ 发现处置（fix1，全部 Low）
- F-1（rig 负例未隔离）→ `Test-P134Rig.ps1` 三负例改为仅改被测要素并保持 verdict ok；负例仍 exit 1。
- F-2（Go 侧 verifier pin 缺失）→ 新增 `TestP134VerdictVerifierPin`（读 `tools/p134-rig/Get-P134Verdict.ps1` 断言 5 阶段常量 + PASS + verdict token）。
- F-3（c6slot console 零 spawn 未查槽头）→ c6slot 非 launch-durability 路径读取 16B 槽头要求 payloadLen==0；默认分支不变。
- F-4（console 注释过时）→ 仅注释补 `windows && c6slot` 例外。
- F-5（verifier premise 校验缺字段）→ 追加 premiseId/os/goos/buildTags/recordClass 校验。
- F-6（缺默认全量 go test 与 `-v` 判据原文）→ 默认全量 go test 已由 ④ 补齐（`04-gates/go-test-all.txt`，exit 0）；`-v` 判据原文在 ⑨ 补。
- F-7（Invoke-P134Matrix `-Out` 未拒祖先目录）→ 追加拒绝并实测 exit 1。

## 关键事实（供复核）
- 生产证据（方案 X）：仅 `windows && c6slot` 构建的 `init()` 填充 1 条 `{Platform:"windows", Premise:"", RecordClass:RequestCompletion, InjectionEvidence:true, DiscriminatingGate:true, MechanismEvidence:true, Counterexample:false}`；共享声明默认空；`resolvePublicationDurability` 判定逻辑零改动；默认 Windows/Unix 恒 unproven、`RecordRequest` 仍拒。
- 矩阵：R/C × 5 阶段 × N=5 = 50 轮；真进程 `Process.Kill()`；允许集取 CONTRACTS §7 附件 C 进程 kill 列；决定格 = header-written/header-synced；区分力门 = 负对照 20/20 丢失、正对照 10/10 存活；全局不变量 corruption=0 / orphanCompletion=0 / prebuildReopenOk=true / slotBytesUnchanged=true / stateInspectConsistent=true；journalChainOk=true；counterexamples=0；verdict=`proven`。
- 独立复算器 `Get-P134Verdict.ps1`（PS5.1 与 pwsh7）exit 0 / `GET-P134-VERDICT: PASS`；`Test-P134Rig.ps1` checks=15 failures=0。
- ④ 读数：`gofmt -l .` 空；`go build ./...`、`go vet ./...`、`GOOS=linux go vet ./...`、`GOOS=linux go vet -tags c6slot ./...` 全 exit 0；`go test -count=1 ./...` exit 0（adapters 387.3s / console 43.9s 等全 ok）；`SELFTEST: PASS 849/849`；npm contracts 4/4（fixtureCount 157）；`gate.js --all --skip-base --scope=index` `TOTAL_FAIL=0` changed=23。

## 预审要求
- 对「实现是否满足已批准方案 + CONTRACTS B1/B2 + 附件 C + 范围边界 + 测试不弱化 + 证据装置无假绿」做独立复核；重点审查：方案 X 的构建分档语义、空前提槽可追溯性、证据与允许集逐轮可复算性、区分力门/机制证据定义、真进程 kill 与重开激活、console 测试改动的正当性与默认断言完整性、装置脚本负例有效性、无越界改动。
- 输出格式：发现清单（逐条 `SEVERITY: Critical/High/Medium/Low/Info | file:line | 事实 | 最小修复`）+ 结论行（闭集：`PRE-REVIEW: PASS` / `PRE-REVIEW: PASS WITH FIXES` / `PRE-REVIEW: FINDINGS`）。只读复核，不改文件。
