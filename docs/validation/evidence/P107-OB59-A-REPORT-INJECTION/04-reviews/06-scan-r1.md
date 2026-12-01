# ⑥ 独立扫描 r1 原文（transcribed verbatim, 2026-12-02）

载体：`independent-reviewer` + `MAI Code 2 Flash (copilot)`；输入包：`tmp/P107-OB59-A-REPORT-INJECTION/inputs/06-context.md` + `06-impl.diff`。

## Section A
INDEPENDENT SCAN: PASS

## Section B
无

## Section C
1. **写入点与 A6**：通过。写点位于启动成功后、等待前；缺失与空文件在消费侧分离，空文件零字节、缺失按证据缺口处理。参见 [agent_runner_run.go](internal/adapters/agent_runner_run.go#L108)、[CONTRACTS.md](docs/CONTRACTS.md#L263)。

2. **报告缺失仍 completed**：不存在。缺失报告使 `PidReportsComplete=false`，进程树验证返回未证明，终态映射为 `uncertain`；冻结事实不下发。参见 [agent_runner_run.go](internal/adapters/agent_runner_run.go#L207)、[agent_runner_evidence.go](internal/adapters/agent_runner_evidence.go#L346)。

3. **O_EXCL 与竞态**：通过。O_EXCL 不截断候选报告；已有非空列表由候选先写或后写两种顺序均保留。A-neg2 已覆盖空、缺失、非空三态及不截断断言。

4. **契约覆盖核查**：成立。「不须动 CONTRACTS」与逐句核对一致；A6 未固定写入方，文件名、恒定写、0 字节、失败缺失和三态语义均未改变。参见 [design-r1.md](docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/01-arch/design-r1.md)。

5. **消费侧与 harness 零改动**：通过。提供的 diff 仅涉及三个 `internal/adapters` 文件；`tools/b4-e2e/ports.go`、`agent_runner_postflight.go`、`runmap.go`、`agent_runner_evidence.go` 均不在变更集内；diff 的写点不改读侧函数。

6. **三条断言**：通过且互为独立证伪。A-pos 的候选无子报告缺口已由红转绿；A-neg1 注入写失败后保持缺失和 `uncertain`；A-neg2 锁定空文件、缺失和现有非空列表的区别。

7. **台账与证据包**：一致。台账 P107 为执行中，试点指标尚待收尾填写，与本次⑩ 前快照一致；证据包载荷、哈希清单和门禁读数自洽，gate `TOTAL_FAIL=0`、自测 `PASS 820/820`。参见 [REMAINING_SLICES.md](docs/t027/REMAINING_SLICES.md#L2824)。

## Section D
- 缺失报告结论可由“缺失报告被判停机且终态仍为 completed”推翻。
- 写失败结论可由“写失败后文件仍被当成真实零字节无子进程事实并完成”推翻。
- O_EXCL 结论可由“已有非空 PID 列表被清空或改写成空报告”推翻。
- 契约结论可由“A6 实质语义或写入方义务与本片冲突且仍声称无需动 CONTRACTS”推翻。
- 零改动结论可由变更集实际包含任一读者、harness 或读侧实现推翻。
- 三断言结论可由任一红绿或负例断言失效、或断言可由其他行为同义通过推翻。
- 台账结论可由 P107 状态、交付物或证据哈希互相矛盾推翻。

UNCOVERED: 未能在本只读扫描中核验真实线上多进程 O_EXCL 竞态、Windows 句柄级交错和未提供的全工作区磁盘差异；结论仅基于给定 diff、源码和证据读数。

UNCOVERED: 未能核验提供的 06-impl.diff 与任意端点提交哈希的时序绑定，也无法证明未列出文件在提交区外未被同时修改。

## Section E
PASS 会被下列任一事实推翻：缺失报告仍产生 completed；已存在的非空 PID 列表被截断；写失败后形成可完成的假事实；A6 逐句覆盖或零改动边界被证伪；A-pos/A-neg1/A-neg2 任一失败；台账状态与证据包或门禁读数不一致。
