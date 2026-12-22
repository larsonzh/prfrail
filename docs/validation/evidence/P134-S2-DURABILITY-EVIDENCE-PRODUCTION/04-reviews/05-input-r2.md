# P134 ⑤ 预审输入包 r2（2026-12-21，r1 整改后复核）

- r1 结论：`PRE-REVIEW: PASS WITH FIXES`（0 Medium+；3 Low + 4 Info）。
- 已整改（fix2；变更集仍为 23 路径，已重新暂存；`05-r2.diff` / `05-r2.numstat.txt` 为本轮快照）：
  1. Low-1 `internal/console/runtime_agent_e2e_test.go`：c6slot 分支新增 `expectPrebuiltSlots` 判定，post-prebuild 拒绝路径（4 个 admission 拒绝 + workspace/replay overlap 拒绝）改用 `requireAgentRunnerZeroSpawnAfterPrebuild` 并断言 requests/completions 各 ≥1 条合法预建槽（PRSLOT1 + payloadLen=0）；早于预建的拒绝路径保持原行为；默认构建 `else` 分支逐字未动。
  2. Low-2 `internal/console/agent_runner_p134_durability_c6slot_test.go` / `_default_test.go`：构建镜像 helper 改为直接调用 `adapters.PublicationDurabilityFor(platform, "", adapters.RecordClassRequestCompletion)`（单源化）。
  3. Low-3 `tools/p134-rig/Test-P134Rig.ps1`：`negative-allowed-set-violation` 改为仅翻转 round 的 `allowedSetOk=false`（其余字段/磁盘槽/journal/reconcile 自洽，verdict 置 `unresolved`），断言 exit 1 且唯一 FAIL 行匹配 `recorded allowedSetOk disagrees with recomputation`；实证输出见 `04-build-fix2/10-rig-negative-allowed-set-reason.txt`。
- Info 项：按 r1 意见保留（premise 1084B 属 ~1 KiB；`-v` 判据原文 ⑨ 补；`-Root` 默认值 ⑧a/⑨ 处理；DEV_PLAN/ADR-061/证据包 MANIFEST 属 ⑧a）。
- fix2 验证（`tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-build-fix2/`）：gofmt 空 / go build / go vet / GOOS=linux go vet exit 0；`go test ./internal/console` 默认 exit 0（19.129s）、`-tags c6slot` exit 0（18.460s）；c6slot 聚焦拒绝路径全部 PASS；`Test-P134Rig.ps1` PS5.1/pwsh7 均 `checks=15 failures=0` exit 0。
- 请复核：上述三项整改是否闭合 r1 Low；fix2 是否引入新问题（尤其 console 测试断言强度与该路径的时点正确性、rig 负例隔离）；是否可判 `PRE-REVIEW: PASS`。
- 输出格式同 r1：发现清单 + 末行闭集结论（`PRE-REVIEW: PASS` / `PRE-REVIEW: PASS WITH FIXES` / `PRE-REVIEW: FINDINGS`）。只读。
