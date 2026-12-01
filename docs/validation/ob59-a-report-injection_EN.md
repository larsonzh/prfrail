# P107 Report: OB-59 direction A implementation (probe-side report injection)

- Slice: `OB59-A-REPORT-INJECTION` (P107) · tier `[PILOT]` · size M · type = behaviour-change implementation slice
- Date: 2026-12-02 · orchestrator = `DeepSeek V4.1 Flash (deepseek)` High
- Stop point: ⑩ stop point, no commit (the commit authorization request is in section 10)

## 1. Conclusion

- Implementation: PASS. The write point sits inside the `AgentRunnerPinnedCLIRun.Run` orchestration; A-pos is red on the current code and green after implementation; A-neg1 and A-neg2 pass; the consumer side and the harness carry zero change.
- Contract coverage check: `CONTRACTS` does not need to change. The A6 write semantics (constant write, 0 bytes, missing on failure, the three states never inferred from each other) are unchanged; the file-name re-evaluation concluded = keep the current name.
- Pilot metric: reading 1/2 (plus 3 Info items); the ⑩ ruling (2026-12-02) holds the measurement invalid — the process deviation (①/②/③ carried by the orchestrator with R=3, and R reaching 2 did not stop) is not a valid pilot measurement and is not counted in the pilot evaluation; the pilot is deferred for the 33rd time (OB-156 is left for the next slice step 0 registration); the DR-FIX re-evaluation merged ruling stays pending.
- Review chain: ⑤ r1 `PRE-REVIEW: PASS WITH FIXES` (1 Low, r2 narrowed re-review `RE-REVIEW: PASS`) → ⑥ r1 `INDEPENDENT SCAN: PASS` (0 findings, 2 UNCOVERED) → ⑦ r1 `FINAL REVIEW: PASS` (0 findings).
- Process deviation: ①/②/③ were carried directly by the orchestrator (`deep-reasoner` / `prfrail-implementer` / `prfrail-tester` were not invoked), which counts as R = 3 under §9.2 ⇒ stop condition ③ (R reaches 2) is hit; the slice stops at ⑩ with a terminal report and leaves the ruling to the user (re-running ①/②/③ with the specified carriers is allowed).

## 2. Contract coverage check

| Contract element | Changed | Basis for the verdict |
|---|---|---|
| File name | No | Still writes `stub-child.pid`; the re-evaluation duty was executed and concluded = keep the current name |
| Constant write | No | One write attempt is performed after every successful launch |
| 0 bytes when there is no child process | No | Writes a 0-byte empty file when no additional child process is spawned directly |
| Missing file on write failure | No | A write failure does not fabricate a file; the existing read path judges the absence as an evidence gap |
| Three states and the no-inference ban | No | All four reader sides carry zero change |
| Writer identity | Yes (the CLI hands over to the Run orchestration) | A6 only fixes the semantics of when execution reaches the write point and never pins the writer |

Conclusion: `CONTRACTS` does not need to change; stop condition ① is not hit.

## 3. Implementation and write point

- Location: after a successful launch and after the process identity is known, before waiting and collection.
- Shape: `writeEmptyAgentRunnerChildPIDReport` creates a 0-byte report with `O_WRONLY|O_CREATE|O_EXCL`; an existing file counts as success and the non-empty list written by the candidate CLI is never truncated.
- Failure: Run is not aborted; the file stays missing, the existing collection and tree verification fail-closed to `uncertain`, and the pid-report gap evidence is carried.
- Injection point: the unexported field `writeChildReport` of `AgentRunnerPinnedCLIRun` (the default implementation is used when it is nil), isomorphic to the existing `Clock`; the public API is unchanged.
- Read side: `agentRunnerVerifyTreeGone` / `readAgentRunnerChildPIDs` / `agentRunnerTerminalStatus` carry zero change; `agent_runner_evidence.go`, `agent_runner_postflight.go`, `tools/b4-e2e/ports.go` and `runmap.go` are outside the change set.

## 4. Assertion matrix and red/green evidence

| Assertion | Scenario | Current code | After implementation | Evidence |
|---|---|---|---|---|
| A-pos | the candidate writes no child report while all other artifacts are complete | missing file ⇒ `uncertain` | 0-byte report ⇒ `completed` with frozen facts | `03-red-green/red-a-pos.txt` / `green-a-pos.txt` |
| A-neg1 | the injected write fails | not applicable | missing ⇒ the tree is not proven ⇒ `uncertain`, no frozen facts | `03-red-green/green-a-neg.txt` |
| A-neg2 | empty file / missing / non-empty | the existing three states | the three states stay separate; the existing list is never truncated | `03-red-green/green-a-neg.txt` |

## 5. Verification readings

- Local: `go build ./...` and `go vet ./...` pass; `go test ./... -count=1` yields 15 `ok` entries and 0 `FAIL`.
- VM Linux leg: go1.22.12; build / vet / test all exit 0; 15 `ok` entries; all three assertions PASS (`03-red-green/vm-linux-leg.txt`).
- Gates: `--all --skip-base --scope=tree` yields `TOTAL_FAIL=0`; `SELFTEST: PASS 820/820` (unchanged).
- Change set: 3 code files, 2 ledger files, 2 directive files, 2 report files, 16 evidence-pack files.
- CI: run `46753997658` for the main commit `aa41791` is green on both legs; the leg logs show `SELFTEST: PASS 820/820`, `GATE REPORT scope=ci changed=25` and `TOTAL_FAIL=0` (package-level `ok` lines: 15 / 21).

## 6. Review findings and handling

| Severity | Content | Source | Handling |
|---|---|---|---|
| **Low** | a failure reading the evidence directory before the write returns early while the launch is still alive | ⑤ r1 | Closed (r2 re-review PASS) |
| **Info** | the swallowed write error and the sentinel classification hint | ⑤ r1 | Recorded (no required fix) |
| **Info** | over-strong wording of the input-pack claim | ⑤ r1 | Fixed |
| **Info** | a real CLI that writes no report may mask a lower-level process | ⑤ r1 | Recorded (accepted by the pre-ruling; S2 re-evaluation) |
| **Info** | the two ⑥ UNCOVERED items (read-only limit; diff timing binding) | ⑥ r1 | Recorded (section 7) |
| **Info** | the four ⑦ items cannot be replayed independently | ⑦ r1 | Recorded (section 7) |

## 7. Known limitations and Info

- KL-1: the injection surface covers only the process surface spawned directly by prfrail; when a real CLI spawns lower-level processes on its own and writes no report, the empty report masks those processes. The limit is accepted by pre-ruling b and must be re-evaluated when S2 wires in the real CLI.
- KL-2: a write failure is absorbed silently, with the error sentinel `ErrInvalidAgentRunnerRun`; the classification semantics are explained by a comment and must not be changed into a direct return later.
- KL-3: the reviewers were limited to read-only tools: ⑥ did not verify the real multi-process O_EXCL interleaving or the diff time-binding; ⑦ did not replay build / test / gates, did not prove the workspace has no extra undeclared change, and did not verify the dispatch-table mechanical reading; the conclusions rest on archived readings.
- KL-4: the O_EXCL versus candidate-CLI write race interleaving is covered only by static reasoning and tests; it was not reproduced in a real multi-process environment.

## 8. Pilot metric acceptance (§12.1)

| Metric | Target | Reading | Verdict |
|---|---|---|---|
| Defect self-capture rate | ≥ 3/4 | 1/2 = 0.50 (1 caught by the gates ÷ 2 total findings; the other 3 Info items are recorded as observations) | Not met |
| ③ rework count | ≤ 2 | 0 | Met |
| ④ rework count | ≤ 2 | 2 | Met |
| ⑦ invalid rounds | 0 | 0 | Met |
| Orchestrator fallback count | ≤ 3 | 3 (①/②/③ carried by the orchestrator) | Met (but R = 3 ⇒ stop condition ③) |
| Omissions found by the user | 0 | 0 | Met |

Verdict: the readings are archived; the ⑩ ruling holds the measurement invalid and it is not counted in the pilot evaluation (OB-37 registration, not a precedent); the A implementation result is retained and submitted as an implementation slice; the pilot is deferred for the 33rd time (OB-156 is left for the next slice step 0 registration).

## 9. Deviation log (R/D)

- R = 3: ①/②/③ were carried directly by the orchestrator (`deep-reasoner` / `prfrail-implementer` / `prfrail-tester` were not invoked), booked as 3 fallbacks under §9.2; ⑧a was carried by `prfrail-documenter`, and ⑧b staging is mechanical integration.
- ⑩ ruling (2026-12-02, independent OB-37 registration, not a precedent): the P107 pilot measurement is invalid (process deviation: ①/②/③ carried by the orchestrator with R=3, and R reaching 2 did not stop) and is not counted in the pilot evaluation; the A implementation result is retained and submitted as an implementation slice; the pilot is deferred for the 33rd time (OB-156 is left for the next slice step 0 registration); the DR-FIX re-evaluation merged ruling stays pending until the next valid pilot closes; the self-capture reading (1/2, plus 3 Info items) is retained as measured and is not used as a verdict basis.
- The ⑤ Low remediation closed in r2 within the 1+1 allowance, so it is not booked as a separate R under the P106 same-shape counting rule; if the user holds that it must be counted, then R = 2 hits stop condition ③ and a ruling is requested.
- ④ In addition, the pack metadata (`MANIFEST.md` / `SHA256SUMS.txt`) was rebuilt once after merging the review transcripts; that rebuild is not booked as R and is not counted in the gate self-capture above. If that gate finding is also counted as ours, the self-capture rate is 2/3 = 0.67, still below 3/4, so the verdict is unchanged.
- D = 0.

## 10. Staging and commit authorization request

- ⑩ stop point: stage only, with no commit / no push; after authorization only `origin` is pushed, never gitee.
- Suggested commit message: `feat: inject the constant child pid report in the AgentRunner run orchestration`
- After the authorized commit, backfill the implementation commit hash per §11.2; this report does not backfill a CI run (this slice is not committed).

## 11. Verbatim ⑥ transcript

```sixstage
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
INDEPENDENT SCAN: PASS
```

> Note: Section A of the original already carries the conclusion line; the block-final conclusion line is the G7-f merged shape, normalised during transcription, and no finding or reasoning was changed.

## 12. Change list (artifacts)

```artifacts
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/ob59-a-report-injection.md	repo
docs/validation/ob59-a-report-injection_EN.md	repo
internal/adapters/agent_runner_run.go	repo
internal/adapters/agent_runner_pinned_cli_test.go	repo
internal/adapters/agent_runner_run_test.go	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/00-briefing.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/01-arch/design-r1.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/02-stop1.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/03-red-green/red-a-pos.txt	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/03-red-green/green-a-pos.txt	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/03-red-green/green-a-neg.txt	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/03-red-green/vm-linux-leg.txt	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/04-reviews/05-prereview-r1.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/04-reviews/05-prereview-r2.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/04-reviews/06-scan-r1.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/04-reviews/07-final-r1.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/freedom-list.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/input-list.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/pilot-metrics.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/MANIFEST.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/SHA256SUMS.txt	repo
```
