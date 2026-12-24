## Section A
INDEPENDENT SCAN: FINDINGS

## Section B
1. **P138-I1｜High**：c6slot P135 零 spawn 腿仍假定 `launches/`、`terminals/` 完全为空，但 P138 已预建 L/T 空槽。[runtime_agent_e2e_test.go](internal/console/runtime_agent_e2e_test.go#L624) 的精确断言与契约冲突；重跑该测试实际失败：[runtime_agent_e2e_test.go](internal/console/runtime_agent_e2e_test.go#L806) 报 `launches/` 找到 `intent.request-run-t027.jsonl`。整改：允许四槽中 L/T 的 16B 空槽，但仍拒绝任何 payload 提交。

2. **P138-I2｜High**：P136 M-1 已改为 plain R/no-prebuild，但 P136 rig/verifier 仍按 slot/R-proven/prebuild-set 口径校验。
- [Get-P136Verdict.ps1](tools/p136-rig/Get-P136Verdict.ps1#L1413) 强制 `reopenPublicationDurability=proven`
- [Get-P136Verdict.ps1](tools/p136-rig/Get-P136Verdict.ps1#L741) 的磁盘读数只解析 16B slot
- [Get-P136Verdict.ps1](tools/p136-rig/Get-P136Verdict.ps1#L1827) 将 R 标成 `request-slot`
- [Test-P136Rig.ps1](tools/p136-rig/Test-P136Rig.ps1#L502) fixture 仍写入 slot 与 prebuild set
而 M-1 实际是 plain R、无 prebuild、reopen unproven：[agent_runner_native_p136_windows_test.go](internal/adapters/agent_runner_native_p136_windows_test.go#L893)、[agent_runner_native_p136_windows_test.go](internal/adapters/agent_runner_native_p136_windows_test.go#L1451)。整改：rig/verifier 增加 plain-arm 分支或冻结口径，不能保留旧 slot 假设。

3. **P138-I3｜High**：终局槽已提交冲突语义只比较 completion hash 与 settlement plan，没有比较完整 `intent.RecordHash`。[agent_runner_replay_store_terminals.go](internal/adapters/agent_runner_replay_store_terminals.go#L79)、[agent_runner_replay_store_terminals.go](internal/adapters/agent_runner_replay_store_terminals.go#L82)、[agent_runner_replay_store_terminals.go](internal/adapters/agent_runner_replay_store_terminals.go#L126) 可把 `DecidedAt`、facts 或其他载荷差异误收敛为 replay。整改：existing/collision 分支均比较完整 `existing.RecordHash != incoming.RecordHash`，再保留现有具体冲突诊断。

4. **P138-I4｜Medium**：已成功激活后再次调用失败的预建可残留 `slotsActive=true`。[agent_runner_replay_store_c6_enable.go](internal/adapters/agent_runner_replay_store_c6_enable.go#L129) 失败时只将 durability 置 unproven，[agent_runner_replay_store.go](internal/adapters/agent_runner_replay_store.go#L310) 的状态注释又明确从未清零。整改：每次预建起始清零 `slotsActive`，并增加“成功后再次失败”的反例测试。

## Section C
- 改动范围：共享 store/L/T call site、C6 windows/enable/noop、P136 helper、C6 LT 测试及 P138 evidence；未发现越界改动。
- `git diff --check`：PASS。
- 默认 `go build ./...`：PASS。
- 默认 `go test ./... -count=1`：PASS，含 adapters/console 全套。
- `go vet ./...`：PASS。
- Linux c6/adapter cross-build：PASS。
- c6slot Windows 构建：PASS。
- C6 LT 新测试矩阵：PASS。
- P136 native 50 轮 matrix：PASS。
- c6slot P135 精确测试：FAIL，见 I1。
- 默认 P135 精确测试：PASS。
- BOM/LF：P138 `.md` 均 BOM+LF，`.go` 均无 BOM+LF，`.json` 均无 BOM+LF。
- 扫描期间未改源文件，也未 commit/push。

## Section D
UNCOVERED：
- 未运行新鲜 P136 M1 evidence 的独立 PS rig/verifier 全量复算。
- 未跑断电恢复、SMB/提升权限等 P139 待取证矩阵。
- 缺少跨进程并发预建→失败的重复调用反例测试。
- 缺少 terminal intent 不同 facts/DecidedAt但相同 settlement 的完整 recordHash 冲突反例。

## Section E
复核声明：本次独立复核未受 ②③⑤结论影响，未改文件。按上述四项未闭合缺口，P138 不应宣告 PASS 或 promotion；修复 I1-I4 后需重跑 c6slot P135、P136 M1 matrix/rig、C6 LT 冲突矩阵及重复预建反例。

INDEPENDENT SCAN: FINDINGS
