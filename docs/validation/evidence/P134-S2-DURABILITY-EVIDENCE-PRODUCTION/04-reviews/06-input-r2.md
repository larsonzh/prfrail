# P134 ⑥ 独立扫描输入包 r2（2026-12-21，r1 整改后复扫）

- r1 结论：`INDEPENDENT SCAN: FINDINGS`（1 MEDIUM + 2 LOW）。
- 已整改（fix3；当前暂存 27 路径：原 23 + `c6_enable.go` / `_unix.go` / 新 `agent_runner_replay_store_initial_windows.go` / `Get-P134Verdict.ps1` / `Test-P134Rig.ps1` 等；完整 diff：`06-r2.diff`，numstat：`06-r2.numstat.txt`）：
  1. **MEDIUM**：c6slot 构建下 store 初始 `publicationDurability=unproven`（`agent_runner_replay_store_initial_windows.go` 默认构建仍取 resolver；Unix 仍 proven 行为不变）；仅在 `prebuildReplaySlots` 首次预建完成或重开核验通过后置 proven（`activateReplaySlotsLocked`）；预建失败/未调用保持 unproven 并拒绝 `RecordRequest` 零写入；纯解析器 `PublicationDurabilityFor("windows","",RecordClassRequestCompletion)==proven` 不变；新增/更新测试覆盖未预建拒绝零写入、预建成功 first-dispatch、预建失败保持 unproven、重开核验成功 proven。
  2. **LOW-1**：`Get-P134Verdict.ps1` 重算 marker 绝对路径落点（请求/完成槽）与磁盘槽 payload 的 SHA-256/canonical/字节数/`payloadMatched`；`Test-P134Rig.ps1` 新增 `negative-wrong-marker-path`、`negative-payload-mismatch`（checks=17 failures=0 PS5.1/pwsh7）。
  3. **LOW-2**：console launch-durability 拒绝路径移除 `continue`，严格断言恰 1 条已提交 R、C 全未提交、无 launch/terminal/dispatch 产物。
- fix3 复跑读数（`tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-build-fix3/`）：gofmt 空；go build/vet/GOOS=linux vet/linux c6slot vet exit 0；default console 21.761s exit 0；c6slot console 27.209s exit 0；默认 adapters focused exit 0；`go test -tags c6slot -count=1 -timeout 20m ./internal/adapters` 324.871s exit 0；`go test -count=1 ./internal/adapters` 352.236s exit 0；矩阵重跑 `verdict=proven rounds=50 cells=10` exit 0 + `Get-P134Verdict.ps1` PASS；`Test-P134Rig.ps1` checks=17 failures=0。
- 证据已按新代码重新生成于 `tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/05-evidence/`。

## 请复核
- r1 MEDIUM/LOW 是否闭合；fix3 是否引入新问题（尤其：共享构造路径的默认行为是否仍逐字不变；预建失败/未预建/重开三态的 gate 是否严格；c6slot 测试/console 测试是否真覆盖；verifier 是否真正独立重算 off disk；无越界改动/无 commit/push）。
- 输出按 §7.2.2 五段（Section A–E）+ 闭集结论行（`INDEPENDENT SCAN: PASS` / `INDEPENDENT SCAN: FINDINGS`）；Section A 首非空行与全文末行结论一致；只读不改文件。
