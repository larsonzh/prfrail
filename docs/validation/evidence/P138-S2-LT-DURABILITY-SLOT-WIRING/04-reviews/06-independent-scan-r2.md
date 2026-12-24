## Section A
INDEPENDENT SCAN: FINDINGS

## Section B
1. **I-1**：闭合。零 spawn 断言已覆盖 R/C/L/T 文件名、16B 头、payloadLen、提交态及 `runs/`；实现见 [runtime_agent_e2e_test.go](internal/console/runtime_agent_e2e_test.go#L626)。指定测试通过。
2. **I-4**：核心闭合。入口清空 `slotsActive` 与 durability proven claim，见 [agent_runner_replay_store_c6_enable.go](internal/adapters/agent_runner_replay_store_c6_enable.go#L132)，定向测试见 [agent_runner_replay_store_c6_lt_windows_test.go](internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go#L391)；复跑通过。
3. **I-2**：定性成立。P136 frozen evidence 与 `tools/p136-rig` 无 git diff；helper 仅删除 prebuild、改为 plain-link/R 观察，见 [agent_runner_native_p136_windows_test.go](internal/adapters/agent_runner_native_p136_windows_test.go#L890)。应继续登记为 P139 边界，不属本片缺陷。
4. **I-3**：定性成立。`sameTerminalSettlementPlan` 明确排除 facts/DecidedAt，见 [agent_runner_replay_store_terminals.go](internal/adapters/agent_runner_replay_store_terminals.go#L297)。HEAD 基线已有相同函数和 existing/collision 分支；P138 diff 仅替换 5 条 launch/terminal 读写分派，不改比较语义。
5. **I-5（新 Medium）**：未闭合。P134 降级态测试复现失败：移除 completion slot 后失败 revalidation 清 `slotsActive=false`；R 残留 16B PRSLOT1 头，`State` 随后走普通 JSONL reader，解码头部为 corruption，而测试要求 absent，见 [agent_runner_publication_durability_c6slot_windows_test.go](internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go#L319)、[agent_runner_replay_store.go](internal/adapters/agent_runner_replay_store.go#L488)、[agent_runner_replay_store.go](internal/adapters/agent_runner_replay_store.go#L755)。

## Section C
- I-1 指定测试：PASS，`internal/console`，2.660s。
- I-4 指定测试：PASS，`internal/adapters`，1.924s。
- `TestC6LT*`：PASS，2.034s。
- c6slot adapters/console 聚焦：console PASS；adapters 失败于唯一 P134 降级测试。
- `go test ./... -count=1`：PASS。
- `go build ./...`：PASS；`go vet ./...`：PASS；gofmt：无输出；`git diff --check`：PASS。
- G4a：PASS，G4b：PASS；gate selftest：849/849 PASS。

## Section D
UNCOVERED：
- I-5 需修复：降级后不再激活 slot path 时，读入口仍需能把预建 16B 头正确分类为 absent，不能回落到 JSON 解码。
- P136 冻结证据与 P139 L/T slot evidence 边界保持不变。
- 未发现 I-1/I-2/I-3/I-4 新的修复性破坏；未发现新的 High。

## Section E
声明：本次只读复扫，无改文件、无 commit、无 push。

结论：I-1、I-2、I-3、I-4 核心定性成立；I-4 定向验证闭合，但 P138 需要修复 I-5 后才能整体闭合。

INDEPENDENT SCAN: FINDINGS
