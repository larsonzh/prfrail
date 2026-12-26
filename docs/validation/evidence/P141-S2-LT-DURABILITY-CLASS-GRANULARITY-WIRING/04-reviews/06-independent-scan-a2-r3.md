# P141 ⑥ 独立扫描报告（A2 r3）

| 编号 | 级别 | 文件:行 | 说明 | 建议 |
|---|---|---|---|---|
| P141-E1 | Low | [06-independent-scan-a2-r3.json](docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/06-independent-scan-a2-r3.json#L1); [07-final-review-sol-r2.json](docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-final-review-sol-r2.json#L1) | 两份 receipt JSON 均为 CRLF；仓库要求 `.json` 无 BOM + LF。 | 转为 UTF-8 no-BOM + LF。 |

**逐项核验结论**

**H-1：PASS**
- [CONTRACTS.md](docs/CONTRACTS.md#L263) / [CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L257) 新终局措辞逐句对应。
- Intent → Closure → R/C 三门与终局发布、完整链、恢复分支一致；完整链未证只无写重放，匹配 C 的恢复允许结算一次且仍必须 closure。
- CN/EN 哈希精确匹配目标值；numstat 均为 `2 2`。
- 差异包与实时 `git diff` 原始字节完全一致，26784 字节。
- P140 五名闭集、R2 行、附件 C 相对 HEAD逐字相同。
- H-1契约修正未改 [agent_runner_terminal_publisher.go](internal/adapters/agent_runner_terminal_publisher.go)；现有生产代码差异属于 P141 接线，不是 H-1措辞修正本身。
- 合同文件与证据差异均编码正确；[contract-revision-record.md](docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-contract/contract-revision-record.md) 记录完整。

**M-1：PASS**
- `internal/console` 仅有两个测试文件改动，无生产代码改动。
- 五类粒度探针与 c6slot prebuild 探针逻辑未掩盖真实失败。
- 默认拒绝保留原 durability sentinel 与零 spawn；c6slot 分支真实断言 identity sentinel、无 identity/closure、R提交、C/T空、单一 intent 与回收。
- 撤权测试在 c6slot 真跑；无新增 skip，旧逃避分支已移除。
- `newAssemblyFixture` 的 c6slot stub 仅覆盖 Windows+c6slot，并不改变默认或 Unix语义。

**M-2：PASS**
- 新测试使用真实 `newAgentRunnerReplayStoreAt` + `PrebuildReplaySlots`，无字段手赋值或 `c6LTProvenStore`。
- 三臂均PASS：新终局、T-only恢复、T+C恢复；均为闭合门拒绝、零 Settle、账本/槽/树快照不变。
- T+C臂已写 C并到 `terminal-receipt-present`。

**L-1/L-2/L-3：PASS**
- P139 注释区分净载荷与槽总长；追溯测试限制在 P139块内。
- P134冻结注释和 native rig 无diff。
- 三处注释现已正确区分五名闭集、Unix resolver/store、record-class粒度。
- 异类反例不否决本类正证据的 resolver臂实跑通过。

**整体回归：PASS**
- `git diff --check`：PASS。
- P136/P139 native rig、`tools/p136-rig/**`、`tools/p139-rig/**`、P139/P140证据包、准则、门表、schemas、fixtures、gates 均无diff。
- `sessbridge` 工作树无改动。
- 工作树为31个已跟踪 P141文件及 P141证据包＋新增测试文件；无删除测试、放宽断言或生产行为回退。
- 正链 c6slot/fullchain的SKIP属已证 identity/closure 边界；拒绝与撤权测试没有skip。

**实跑读数**
- c6slot console：撤权PASS、拒绝PASS、fullchain预期SKIP。
- 默认console：撤权PASS、拒绝PASS、fullchain预期SKIP。
- c6slot publisher三臂：全部PASS。
- 默认publisher recovery及28例 resolver matrix：全部PASS。
- `go build ./...`：PASS。
- `go vet ./...`：PASS。
- `GOOS=linux go vet ./internal/adapters ./internal/console`：PASS。
- `go test -count=1 ./...`：PASS。
- c6slot `go test -count=1 -tags c6slot ./internal/adapters ./internal/console`：PASS。
- `git diff --check`：PASS。

Medium+问题：0。

INDEPENDENT SCAN: FINDINGS
