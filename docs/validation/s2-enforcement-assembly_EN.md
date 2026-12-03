# P109 Report: `S2-ENFORCEMENT-ASSEMBLY` (S2 enforcement real-candidate assembly · behaviour change)

- Slice: `S2-ENFORCEMENT-ASSEMBLY` (P109) · tier `[PILOT]` · size M · type = behaviour-change implementation
- Date: 2026-12-03 · orchestrator = `DeepSeek V4 Pro (deepseek)` High (authorized switch at stop point 1 e②; Flash at start)
- Stop point: the ⑩ stop point; stage only, no commit (the commit authorization request is in section 9)

## 1 Conclusion

- **Assembly complete**: the real-candidate argv is injected through the existing `AgentRunnerCLIOptions.RunArgs` / `EnvAllow`, with no new type.
- **Matrix reconciliation**: the enforcement matrix is the fact declaration and the run argv is the enforcement itself; both directions are reconciled at assembly.
- **KL-1 registered**: the duty of a real candidate to write its own child pid report is registered as a known limitation, and the three-state semantics stay unchanged.
- **KL-4 landed**: the three `O_EXCL` write-mode races and the concurrent-Start single winner are covered by process-level tests.
- **FrozenSpawn fully reconciled**: frozen at assembly, compared element by element before the spawn, with zero artifacts on a mismatch.
- **Zero contract change**: `CONTRACTS{,_EN}.md`, `schemas/**` and `testdata/contracts/**` are untouched.
- **Left to the validation slice**: the real-candidate end-to-end run and the S-G8 validation body are not in this slice; probe quota 0.
- **⑦ final review `RE-REVIEW: PASS`**: every r1 finding was remediated in place and cleared by the re-run; R = 0, D = 0.

## 2 Scope and boundaries

- Changed surface: `internal/console/**`, `internal/adapters/**`, `tools/agent-stub/main.go`, the report pair, the evidence pack and the ledger pair.
- **The only scope extension of this slice**: `tools/agent-stub/main.go` gains the lazy enforcement-surface flags, driven by ⑦ r1 H2; they belong to the test tool's parse surface rather than production semantics, and are registered here as they are.
- Untouched list: `docs/CONTRACTS{,_EN}.md`, `schemas/**`, `testdata/contracts/**`, `tools/gates/**`, `ci.yml`, workflows, `DEV_PLAN{,_EN}.md`, the `s1-exit{,_EN}.md` gate table, `docs/t027/CHECKLIST_v92.md`.
- No directive version bump, no new ADR, no gitee operation, no commit / push of any kind.

## 3 Implementation summary

| # | Change point | Path | Content | Key anchors |
|---|---|---|---|---|
| ① | CLI flags and assembly | `internal/console/cli.go` | repeatable `--agent-run-args` (one token each) and `--agent-env-allow`; `runUsage` kept in sync | `:307-340`, `:351-356`, `:487`, `:716-729` |
| ② | Shared argv entry | `internal/adapters/agent_runner_run_args.go` | single construction and validation: the `--` terminator, the prompt rule, closed value classes for enforcement flags | `:100`, `:127`, `:195`, `:220`, `:257` |
| ③ | Matrix-to-argv reconciliation | `internal/console/runtime_agent.go` | side-wise judgement: a verified control without its flags is refused, and so are undeclared enforcement flags; it runs before `requireProbePermit` | `:252` (before `:295`), `:347-352` (frozen block), `:1882` |
| ④ | FrozenSpawn reconciliation | `internal/adapters/agent_runner_pinned_cli.go` | one env snapshot; element-wise comparison of executable / argv / grace / env key set; `PROOFRAIL_EVIDENCE_DIR` must be in the set; zero artifacts on a mismatch | `:68`, `:175`, `:180`, `:969`, `:1026` |
| ⑤ | stub lazy enforcement flags | `tools/agent-stub/main.go` | `-p` / `--prompt` / `--deny-url` / `--available-tools` / `--deny-tool` are parsed and never applied | `:89-107` |
| ⑥ | Test matrix | five test files | A-pos1/2/3/4, A-neg1/2/3/4/6, the three KL-4 race modes, the terminator negatives, the programmatic counter-examples | see section 12 |

- **A-pos coverage**: the argv reaches the launch request end to end, the matrix agrees with the flags, the frozen reconciliation agrees, and `EnvAllow` filters while `PROOFRAIL_EVIDENCE_DIR` is kept.
- **A-neg coverage**: a missing flag is refused before the quota claim, undeclared flags are refused, a frozen mismatch is refused with zero artifacts, an undeclared env key is filtered out, and a concurrent Start has one winner.
- **Terminator and programmatic counter-examples**: a `-p` or an enforcement flag after `--` declares nothing (⑦ r1 H1); a programmatic assembly goes through the same entry (⑥ r1 M2).

## 4 Review chain

- ① architecture: `DESIGN: DONE`, one read; the design forks went to the stop-point-1 ruling, and the orchestrator rewrote no conclusion.
- ⑤ pre-review: two reads; r1 `PASS WITH FIXES` (2 Medium + 1 Low + 4 Info) ⇒ remediation ⇒ r2 `RE-REVIEW: PASS`.
- ⑥ independent scan: two reads; r1 `INDEPENDENT SCAN: FINDINGS` (4 Medium + 1 Low) ⇒ remediation ⇒ r2 `INDEPENDENT SCAN: PASS`.
- ⑦ final review: two reads; r1 `FINAL REVIEW: FINDINGS` (1 High + 1 Medium + 1 Info) ⇒ remediation ⇒ r2 `RE-REVIEW: PASS`.
- GLM 0 calls (optional, no floor, F-7); probe 0; every remediation re-ran its own ring in place.

| r1 finding | Fix round | Re-run conclusion |
|---|---|---|
| ⑤ F1 (Medium · closed-set reading when `EnvAllow` is empty) | fix round 1 | ⑤ r2 `RE-REVIEW: PASS` |
| ⑤ F2 (Medium · closed value classes and the shared argv validation) | fix round 1 | ⑤ r2 `RE-REVIEW: PASS` |
| ⑤ 1 Low and 4 Info (identifiers not retained) | fix round 1 | ⑤ r2 `RE-REVIEW: PASS` |
| ⑥ M1 (Medium · side-wise reverse judgement) | fix round 2 | ⑥ r2 `INDEPENDENT SCAN: PASS` |
| ⑥ M2 (Medium · shared entry for a programmatic assembly) | fix round 2 | ⑥ r2 `INDEPENDENT SCAN: PASS` |
| ⑥ M4 (Medium · single env snapshot) | fix round 2 | ⑥ r2 `INDEPENDENT SCAN: PASS` |
| ⑥ the fourth Medium and 1 Low (identifiers not retained) | fix round 2 | ⑥ r2 `INDEPENDENT SCAN: PASS` |
| ⑦ H1 (High · the `--` terminator) | fix round 3 | ⑦ r2 `RE-REVIEW: PASS` |
| ⑦ H2 (Medium · stub lazy enforcement flags and the e2e production argv) | fix round 3 | ⑦ r2 `RE-REVIEW: PASS` |
| ⑦ 1 Info (identifier not retained) | fix round 3 | ⑦ r2 `RE-REVIEW: PASS` |

- Identifier note: rows whose identifiers were not retained on disk are registered by the r1 count and marked "historically missing"; no identifier is invented.

## 5 Contract coverage check

- Conclusion: **zero contract change**; `docs/CONTRACTS{,_EN}.md`, `schemas/**` and `testdata/contracts/**` are untouched by this slice, and the ⑨ changed-path assertion re-checks it.
- **Looks changeable but unnecessary (four exemption arguments)**:
  - Adding a prompt field to `chain.AgentRunnerLaunchRequest`: `Args` already exists and is consumed, and the prompt is an argv token.
  - Adding an argv field to the enforcement schema: the matrix stays a fact declaration, while the argv is a run-side assembly product that never enters the enforcement record.
  - Renaming the pid report files: A6 already reserves "must be re-evaluated when a real CLI candidate is attached", and this slice renames nothing.
  - Recording an argv summary: a real duty, but not a precondition of this slice's argv injection, so it is registered as a residual item.
- **What would really touch the contract (four items, to stop later slices from misreading)**:
  - Adding a field to the request record: the binding sentence at `CONTRACTS.md:212`, the strict request schema set, the fixture and the recordHash domain.
  - Putting an argv summary into launch-intent or identity: the two-file protocol field list at `CONTRACTS.md:251` is a descriptive closed set.
  - KL-1 "candidate-written ⇒ uncertain": changing the three-state semantics at `CONTRACTS.md:263`.
  - Renaming the pid report files: `CONTRACTS.md:263` plus the evidence read side, the six-fact domain and the postflight leg.
- **Residual item registration (hard duty of stop point 1 b)**: the run-side argv-summary recording duty at `CONTRACTS.md:230` is not implemented in this slice; **carrying trigger = must be handled before the validation slice starts (protocol first or folded into the validation slice)**.
- Residual-item reason: all three landing points touch the two-file protocol field list at `CONTRACTS.md:251`, so the protocol must come first; that is outside this slice's zero-change stance.

## 6 KL-1 and KL-4 conclusions

- KL-1: the three-state semantics and the terminal mapping are unchanged; prfrail always writes an empty report, so a real candidate that writes none is still read as "no child process", and CLI-spawned descendants may be masked; that is the known limitation.
- KL-1 rejected path: telling "not written ⇒ explicit uncertain" apart by writer would add a fourth judgeable state and necessarily touch `CONTRACTS.md:263`; this slice does not take it.
- KL-4: process-level concurrency tests landed, covering `O_TRUNC` / `O_APPEND` / `O_CREATE|O_EXCL` three modes × 20 rounds plus the concurrent-Start single winner.
- KL-4 assertions: prfrail never truncates an existing list, the loser leaves no log artifact, the identity mirror is not overwritten, and a concurrent Start has exactly one winner whose error is identifiable by `errors.Is`.
- KL-4 boundary: the real candidate's write mode and a crash half-write are measured in the validation slice.

## 7 FrozenSpawn reconciliation conclusions

- Frozen content: executable, argv, the env key set and grace; the freeze happens when the console assembly constructs it and cannot change afterwards, and it reaches the launcher through `AgentRunnerPinnedCLIConfig`.
- Comparison timing: inside `StartAgentRunnerProcess` and before `guard.StartManaged`, and earlier still than the version precheck and the log artifacts; a mismatch leaves zero artifacts and the slot is released by the existing defer.
- The environment is snapshotted exactly once, and the reconciliation and the spawn share that slice, so no key can slip out of the closed set between two reads.
- **Closed-set reading revisited (⑤ r1 F1 adopted)**: when `EnvAllow` is empty the frozen set = the inherited key set plus `PROOFRAIL_EVIDENCE_DIR`, not the evidence directory alone.
- Design consequence: a key that enters the environment after assembly is outside the set, so the launcher refuses; production must therefore declare `--agent-env-allow` explicitly to obtain a provably narrow set.
- Timing of that consequence: the refusal happens before the version precheck, the slot, the logs and the spawn, but after `requireProbePermit` and the launch-intent publication, so that requestId lands in a "first dispatch recorded, spawn refused" state.
- stub compatibility: the unfrozen (zero-value) path is kept, so the existing offline tests are unaffected.

## 8 Mechanical readings and gates

- Three scopes (`--all --skip-base`): `tree` / `index` / `ci` all report `TOTAL_FAIL=0`; the local `ci` reading is this round taken from the previous commit's change set (a reading caliber), and the real `ci` reading is produced on the CI side.
- `SELFTEST: PASS 820/820` (unchanged).
- Gates: `gofmt -l` empty, `go build ./...`, `go vet ./...` and `go test ./... -count=1` = 15 packages ok / 0 FAIL.
- Bilingual: the report pair mirrors line by line at 186/186 (G3(a) OK); numstat is +186/-0 against +186/-0 for the report pair and +22/-0 against +22/-0 for the ledger pair (all of the above are the ⑨ staging readings; after the ⑧b finalization adds to this section both files grow together and the mirror stays line-for-line equal).
- `G4b newCjk=470 unknown=[]`; `G8-a 7 paths OK`; `G8-b 1 pack consistent`.
- Boundary assertion: the staged path set contains zero occurrences of `docs/CONTRACTS*`, `schemas/` and `testdata/contracts/`.
- **⑨ first-run failure event (registered as it happened)**: on the first full `go test ./...` run of ⑨, `internal/adapters` reported 37 failures (`never published …/stub.pid` plus temp-directory cleanup); the source = the stub run evidence of ② fix round 3 left the environment variable `PROOFRAIL_EVIDENCE_DIR` (its directory already deleted) behind in a shared terminal, and the test subprocesses inherited it and wrote pid reports to a dead path; **an environment problem, not a code defect** — after clearing the variable the full re-run reported 15 ok / 0 FAIL. Note: an evidence approach that hands the environment to test subprocesses must not leave state variables behind in a shared terminal; later evidence runs must run in a subshell or after restoring the environment.
- ④ mid-state note: before the evidence pack was complete the tree scope once reported one G8-a finding (not a pack member), and it turned green once the pack landed; this is not a criteria defect.
- **Commit and CI (main commit)**: the main commit `97ebc52`; CI run `47087628802` is green on both legs (`Go ubuntu-latest` 2m47s / `Go windows-latest` 1m58s); both legs' `Gates` step logs show `SELFTEST: PASS 820/820`, `GATE REPORT scope=ci changed=21` and `TOTAL_FAIL=0`; the Ubuntu leg `Test` reports 15 ok and the `Race` leg is ok; the §11.2 backfill is in section 14.

## 9 Staging and commit authorization request

- This slice stops at the ⑩ stop point: **stage only, no commit**; no git write operation was performed anywhere in this slice.
- Suggested commit messages (English): the main commit `feat: assemble the real-candidate run argv and enforcement reconciliation for S2 (P109)`; the backfill commit `docs: backfill the P109 report and ledger with CI run id`.
- Suggested 2 commits + 2 pushes, **both requiring the user's same-turn authorization**; push to `origin` only, never gitee.
- After authorization, stage precisely with `git add <specific file>` and avoid `git add -A`.

## 10 Pilot wrap-up

- §12.1 defect self-capture rate: the measure = defects captured by the review chain ÷ all defects; in this slice ⑤ 2 plus ⑥ 4 plus ⑦ 2 = 8 real defects, all captured by the review chain itself, with 0 found by the user or outside, so **self-capture rate 8/8**.
- Pilot status: this slice started as `[PILOT]`; the pilot has been deferred 33 times and is still not run, so this is a recorded sample only, and whether the metric is met is judged by the user per §12.1.
- DR-FIX reassessment merge decision: per §12.2 dual track ③ this is a **recommendation only**; the sample supports "fold the reassessment into a record item", and the user decides.

## 11 Dispatch table

| Ring | Carrier | Model | Rounds |
|---|---|---|---|
| ① architecture | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1 |
| ② implementation | `prfrail-implementer` | `DeepSeek V4.1 Flash (deepseek)` | 4 (first round plus 3 fix rounds) |
| ③ verification | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 1 |
| ⑤ pre-review | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 2 |
| ⑥ independent scan | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | 2 |
| ⑦ final review | `independent-reviewer` | `GPT-5.3-Codex (copilot)` | 2 (the r2 dispatch first hit a network error and was resent; per §7.2.2 a resend is not counted) |
| ⑧a and ⑧b documentation | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | 1 each |

- Ring conclusions transcribed:
  - ① `DESIGN: DONE` (one read).
  - ⑤ r1 `PASS WITH FIXES` (2 Medium + 1 Low + 4 Info) → r2 `RE-REVIEW: PASS`.
  - ⑥ r1 `INDEPENDENT SCAN: FINDINGS` (4 Medium + 1 Low) → r2 `INDEPENDENT SCAN: PASS`.
  - ⑦ r1 `FINAL REVIEW: FINDINGS` (1 High + 1 Medium + 1 Info) → r2 `RE-REVIEW: PASS`.

- R = 0, D = 0; orchestrator model switch = user-authorized Pro (F-9; an upgrade, not a downgrade, so no OB-37 registration), and the actual session model is read from the UI and recorded as it is.
- GLM 0 calls, probe 0; no ring received an extra round.

## 12 Artifact list (artifacts)

```artifacts
internal/console/cli.go	repo
internal/console/runtime_agent.go	repo
internal/adapters/agent_runner_run_args.go	repo
internal/adapters/agent_runner_pinned_cli.go	repo
tools/agent-stub/main.go	repo
internal/console/p109_s2_enforcement_assembly_test.go	repo
internal/console/runtime_agent_e2e_test.go	repo
internal/adapters/agent_runner_frozen_spawn_test.go	repo
internal/adapters/agent_runner_run_args_test.go	repo
internal/adapters/agent_runner_pinned_cli_env_snapshot_test.go	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/s2-enforcement-assembly.md	repo
docs/validation/s2-enforcement-assembly_EN.md	repo
docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/00-briefing.md	repo
docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/01-arch/01-arch-design.md	repo
docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/02-stop1-ruling.md	repo
docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/freedom-list.md	repo
docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/input-list.md	repo
docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/MANIFEST.md	repo
docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/SHA256SUMS.txt	repo
```

## 13 ⑥ transcript

- Transcription rule: the round-2 output of ⑥ `independent-reviewer` / `MAI Code 2 Flash (copilot)` is transcribed in its original order; the first section and the block end carry the same conclusion value, and the note sits outside the fence.

```sixstage
## Section A
INDEPENDENT SCAN: PASS

## Section B
无

## Section C 证据与推理（逐条）
1. 报告对镜像闭合：`docs/validation/s2-enforcement-assembly.md` 与 `_EN.md` 逐行结构三元组相等，各节两侧同时落位。

2. 零契约闭合：`docs/CONTRACTS.md`、`schemas/`、`testdata/contracts/` 不出现在变更路径集内。

3. 矩阵与 argv 对账闭合：调用点位于额度认领之前，两个方向均 fail-closed，反向判定按侧进行。

4. 冻结启动闭合：单次环境快照，比对早于版本预检与日志创建，失配后 run root 保持原样。

5. KL-4 闭合：三模式写竞态与并发 Start 单赢家均有进程级测试。

## Section D 可证伪性审计
上述各项均可被现文逐句反驳；反例包括变更路径集出现契约文件、对账调用点落到额度认领之后、核对与启动之间再读一次环境、败者留下日志工件、报告对结构三元组失配。未发现新增 Medium+。

## Section E 无法验证部分 + 什么会推翻 PASS
本轮只读且无实时命令，无法在本次复核中重新执行门禁与 CI；上述内容依现盘材料核验。若实时复核发现新增 Medium+、变更路径集出现契约文件或报告对形状失配，即推翻当前 PASS。
INDEPENDENT SCAN: PASS
```

> Note: the fence transcribes the round-2 conclusion of ⑥ in order and keeps the original `## Section A` through `## Section E` structure; G7-f requires the note outside the fence, so it follows the fence.

## 14 Commit and CI (§11.2 backfill)

- The main commit `97ebc52` (`feat: assemble the real-candidate run argv and enforcement reconciliation for S2 (P109)`, 21 paths, +2850/-5) was pushed to `origin/main` (SSH, not gitee).
- CI run `47087628802` is green on both legs: `Go ubuntu-latest` 2m47s, `Go windows-latest` 1m58s; both legs' `Gates` step reports `SELFTEST: PASS 820/820`, `GATE REPORT scope=ci changed=21` and `TOTAL_FAIL=0` (extracted from the logs).
- Ratification note (a): the scope expansion of `tools/agent-stub/main.go` (the test-tool parsing surface driven by ⑦ H2) is ratified by the user after the fact and must not serve as a precedent; the registration in report section 2 is not deleted or altered.
- Tier note (b): the orchestrator tier High → Max (the user switched it manually before ⑤; after the switch the orchestrator turns actually ran at the session tier Max), which is an operator environment setting, not counted as D, and must not serve as a precedent.
- This section was added by the docs-only commit after the double-green CI (§11.2); that backfill commit's own CI run is observation-only.
