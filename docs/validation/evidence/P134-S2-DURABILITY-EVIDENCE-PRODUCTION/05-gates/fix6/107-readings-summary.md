# P134 最终开发/验证读数汇总（2026-12-22）

- 暂存集：34 路径（`git diff --cached --shortstat` = 34 files, 7721 insertions(+), 140 deletions(-)）；`git diff --cached --check` exit 0；工作树无未暂存/未跟踪变更（v114 已 restore）。
- 构建/静态：gofmt 空；go build / go vet / GOOS=linux go vet / GOOS=linux go vet -tags c6slot / go vet -tags "a6native,a7native,b3bnative,c6slot,p134native" 均 exit 0。
- 测试（最终树）：
  - console 默认 `ok ... 28.144s`，c6slot `ok ... 29.711s`（`100-console-default-final.txt` / `101-console-c6slot-final.txt`）。
  - adapters 默认 `ok ... 704.862s` exit 0（`100-test-default-adapters-final.txt`）；c6slot `ok ... 649.736s` exit 0（`101-test-c6slot-adapters-final.txt`）。
  - pin 测试 `ok ... 2.423s`（`104-pin-final.txt`）。
  - 首轮全量默认测试因并发 rig 负载触发 adapters 包默认 10m 超时（`100-failed-default-full-contended-timeout.txt`，P133 同型观察项）；上述 30m 超时隔离重跑通过。
- Test-P134Rig（最终树）：PS5.1 `checks=73 failures=0`（`105-rig-postdead-ps51.txt`）；pwsh 7 `checks=73 failures=0`（`106-rig-postdead-pwsh.txt`）；两 shell 均 exit 0。
- 50 轮矩阵（`05-evidence-fix6b`）：`INVOKE-P134-MATRIX exitCode=0 rounds=5`；`P134 native matrix: verdict=proven rounds=50 cells=10 roundsPerCell=5 allowedSetOk=true decisionCellsMechanismOk=true gateOk=true corruption=0 orphanCompletion=0 prebuildReopenOk=true slotBytesUnchanged=true journalChainOk=true counterexamples=0`；双 shell verdict PASS（`81/82`）。
- 档案（`05-evidence`，309 文件 / 410,205 B）：`NEW-P134-EVIDENCE ... files=309 replacedIdentity=3599078632:851968:830861`（`95`）；双 shell verdict PASS（`96/97`）。
- 契约测试：npm test 4/4 pass / 0 fail（`102-contracts-npm-test.txt`）。
- 门禁：34 路径暂存集三作用域均 `TOTAL_FAIL=0`（index `04-gates/09-r4-final-gate-index.txt` / tree `11-r4-final-gate-tree.txt` / ci `12-r4-final-gate-ci.txt`）；SELFTEST `PASS 849/849`（`04-gates/10-selftest-final.txt`）。
- PSScriptAnalyzer（`PSUseApprovedVerbs` + `PSUseDeclaredVarsMoreThanAssignments`）：`tools/p134-rig` 0 告警（dead-code 清理后；`$rollbackNeeded` 已删，陈旧 `Rebuild-*` 诊断已通过 Test-P134Rig 注释刷新触发重解析）。
- 已知限制：无 gcc ⇒ `go test -race` 无运行证据。
