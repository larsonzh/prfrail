# P136 ③ r4 全量绿收官复验报告（prfrail-tester · DeepSeek V4.1 Flash）

范围：只核 r4 四项整改（H1/H3/M1/Low）闭合 + 全量复跑与清单/门禁/红线核对；未改生产代码，未改 `04-reviews/`、`02-stop1/`、`03-verify/` 既有文件。`MANIFEST.md` / `SHA256SUMS.txt` 为归档载荷清单，按实测新文件重建以保持与磁盘 payload 集合相等（见第三节）。

## 一、H1/H3/M1/Low 逐项闭合表

| 项 | 结论 | 证据（file:line） |
|---|---|---|
| H1 发布前四者一一对应且非空 | PASS | `tools/p136-rig/New-P136Evidence.ps1:465-510`（逐轮目录：`:468` 缺 `round.json` 拒、`:472` 空记录拒、`:479/:482` `roundId` 空/与目录不符拒、`:493/:497` marker 缺失/空拒、`:502-503` marker `round` 与目录不符拒）；`New-P136Evidence.ps1:511-523`（`:514` 空 `verdict.json` 拒、`:521` 空 `verdict` 字段拒） |
| H1 负测存在且 PASS | PASS | `tools/p136-rig/Test-P136Rig.ps1:1285-1290`（负测 `negative-archive-missing-round-record-rejected`，删除 `rounds\r050\round.json`，断言 `missing round.json`）；`Test-P136Rig.ps1:1295-1300`（负测 `negative-archive-empty-verdict-rejected`，写 0 字节 `matrix\verdict.json`，断言 `empty verdict`）；双 shell `selftest-ps5-r4.txt` / `selftest-pwsh7-r4.txt` 均 `PASS`（`checks=46 failures=0`） |
| H3 Go 聚合器按 `roundVerdict` 过滤失败轮 | PASS | `internal/adapters/agent_runner_native_p136_windows_test.go:1751-1766`（`:1756` `record.RoundVerdict != p136RoundOK` 即入 `Failures`/`InvalidRounds` 并 `continue`，不参与反例与可见性分类，`MechanismEvidence`/`Corruption` 等不再计数）；`:2127-2155`（全部断言通过后才写 `verdict.json`，`:2155` 为唯一写点） |
| H3 负测存在且 PASS | PASS | `agent_runner_native_p136_windows_test.go:2197-2224`（`TestP136AggregateFailedRoundNotCounterexample`：失败轮带 `MechanismEvidence=true` 且 `Corruption=true`，断言 `Counterexamples==0`、`InvalidRounds=[r001]`、`Verdict!=disproven`）；`go test -tags "p136native,c6slot" -run '^TestP136' -v` 实测 `PASS`（`ok ... 7.280s`） |
| M1 PID 绑定 + marker/退出记录比对 | PASS | `tools/p136-rig/Get-P136Verdict.ps1:1489-1495`（`marker.pid` 与记录 `childPid` 必须相等且为正）；`:2163-2178`（`cut.childPid` 绑定链 `markerPid -> round childPid -> cut childPid` 且绑定 `markerDigest`/`exitConfirmed`/`stageHit`，失配 `:2178` 拒） |
| M1 负测仅破坏 PID 绑定 | PASS | `tools/p136-rig/Test-P136Rig.ps1:1120-1127`（仅把 `cut.json` `entries[0].childPid` 改为 `999999`，marker 摘要保持完好；断言退出码 1 且精确拒因 `childPid is not bound to the round marker and exit evidence`）；双 shell `selftest-*-r4.txt` 均 `PASS negative-cut-child-pid-unbound-rejected` |
| Low `claimScope` 由轮次参数推导 | PASS | `agent_runner_native_p136_windows_test.go:200-202`（`p136ClaimScope(rounds, ...)` 用 `%d/%d` 与 `2*rounds` 推导，无写死 5/5、10/10）；`:1729` 调用传入 `premise.RoundsPerCell` |
| Low `-Rounds` 上界与前提一致 | PASS | `agent_runner_native_p136_windows_test.go:88`（`p136MaxRounds = 5`）与 `:186-187`（超界即 `t.Fatalf`）；`tools/p136-rig/Invoke-P136Matrix.ps1:17/:94-95`（`-Rounds` 必须恰为 5）；负测 `Test-P136Rig.ps1:1214-1216`（`-Rounds 6` 被拒且无输出目录，断言 `must be exactly 5`），双 shell `PASS` |

## 二、全量绿与复跑读数

- **c6slot 全量包（前台，r4 新跑）**：`go test -tags c6slot -count=1 ./internal/adapters/` → `ok github.com/larsonzh/prfrail/internal/adapters 251.291s`（exit 0，总耗时 252.407s；日志 `04-local/go-test-c6slot-adapters-fullcheck-r4.txt`）。
- **P133 处置**：未复现超时，全量单次通过，DR-6 未触发。另以 `-tags c6slot -run '^TestP133' -v` 复核：`TestP133AdmissionWitnessForDigestWindows` PASS、`TestP133AdmissionStateScriptContractWindows` PASS（228.70s）、`TestP133AdmissionProofWindows` SKIP（未开启 elevated opt-in），`ok ... 229.090s`，无超时。
- **具名 P136（`-tags "p136native,c6slot" -run '^TestP136' -v`）**：`PASS=8 FAIL=0`，`ok ... 7.280s`（含 `TestP136AggregateFailedRoundNotCounterexample`、`TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows`）；日志 `04-local/go-test-p136native-adapters-r4.txt`。
- **默认全量**：`go test -count=1 ./...` → exit 0，`internal/adapters 274.079s`，各包全 `ok`（日志 `04-local/go-test-default-all-r4.txt`）。
- **静态检查**：`gofmt -l .` 仅报 `tmp\P135-S2-REAL-DISPATCH-PILOT\gen\main.go`（gitignore 临时目录，非本切片）；`go vet ./...` exit 0；`GOOS=linux go vet ./internal/...` exit 0。
- **双 shell 自检**：PS 5.1 → `P136-RIG-SELFTEST checks=46 failures=0` / `P136-RIG-SELFTEST: PASS` / exit 0；pwsh 7 → 同上（49 行，日志 `04-local/selftest-ps5-r4.txt` / `selftest-pwsh7-r4.txt`，`SCRATCH-CLEANUP ... existsAfter=False`）。
- **双 shell 验证器（`-Root .../07-evidence`）**：PS 5.1 / pwsh 7 均 `GET-P136-VERDICT: PASS` exit 0；SUMMARY：`rounds=50 cells=10 roundsPerCell=5 allowedSetOk=True decisionCellsMechanismOk=False gateOk=False visibilityObservation(negativeLost=10/10 positiveSurvived=10/10) visibilityAnomalies=0 invalidRounds=0 corruption=0 partialReadable=0 prebuildReopenOk=True requestSlotUnchanged=True prebuildSetUnchanged=True stateInspectConsistent=True journalChainOk=True counterexamples=0 verdict=unresolved`（日志 `04-local/verifier-evidence-ps5-r4.txt` / `verifier-evidence-pwsh7-r4.txt`）。

## 三、清单与门禁

- **07-evidence 完整性**：`379` 个文件；双 shell 验证器 PASS 证明归档未被 normalize 破坏（normalize 跳过 `07-evidence` 全字节）。
- **MANIFEST / SHA256SUMS 集合相等**：入场时 `MANIFEST.md` 与 `SHA256SUMS.txt` 各 `445` 条、`manifestOnly=0` / `sumsOnly=0` / 哈希失配 `0`；因本轮新增 r4 复验与派单文件（3 个 go 日志、2 个自检日志、2 个验证器日志、19 号派单回执、本报告），为使清单与磁盘 payload 集合相等并满足门禁，按 `tmp/P136-S2-LAUNCH-TERMINAL-DURABILITY/build-manifest.mjs` 重建清单为 `454` 条（`normalize.mjs` 首轮 `normalized files: 4`、复核 `0`）。
- **gate.js**：`node tools\gates\gate.js --all --scope=tree --skip-base` → `TOTAL_FAIL=0`，exit 0（含 `G8-a` / `G8-b` 自洽 / `G8-d` / `G9`）。

## 四、红线

- `git status --porcelain`：已跟踪改动仅文档 `docs/ADR_REGISTER{,_EN}.md`、`docs/DEV_PLAN{,_EN}.md`、`docs/t027/REMAINING_SLICES{,_EN}.md`（`git diff --stat`：6 文件 +90 行）；未跟踪为证据包目录、2 个 `*_p136_windows_test.go`、`tools/p136-rig/`。
- 无生产 `.go` 改动、无 `docs/CONTRACTS.md`/`schemas/`/`tools/gates/**` 改动。

VERIFY: PASS
