# P111 report: `S2-ARGV-EVIDENCE` (run-side argv redacted-summary evidence · protocol first, implementation in the same slice)

- Slice: `S2-ARGV-EVIDENCE` (P111) · class `[SLICE]` · size M · high risk (touches protocol semantics)
- Date: 2026-12-04 · controller = `DeepSeek V4.1 Flash (deepseek)` High
- Stop: the ⑩ stop; staging only, no commit (the commit-authorization request is in section 13)

## 1 Conclusion

- Final state: the run-side argv redacted-summary obligation at `docs/CONTRACTS.md:230` is honoured - four bilingual contract edits landed and the digest domain `proofrail:agent-runner-launch-argv:1\n` is in force.
- **Protocol first, implementation in the same slice**: `docs/CONTRACTS{,_EN}.md` changed first, then the Go implementation and focused tests, with zero change under `schemas/**` and `testdata/contracts/**`.
- **Six fields, named per side**: launch-intent records `requestArgv*` (only when the request explicitly carries argv), process-identity records `spawnArgv*` (the launcher reports the argv it actually spawned).
- Compatibility: both existing digest domains stay at `:1`, `SchemaVersion` is unchanged, and an old record stays readable and verifiable through the all-absent pointer-presence shape.
- Plaintext discipline: argv plaintext (including undecodable bytes) never enters a ProofRail-written record, log or error text; invalid UTF-8 is refused outright.
- The review chain ①③⑤⑥⑦ is all green with no Medium+ open; R = 0, D = 0, probes 0, GLM 0.
- This slice contains no real-candidate end-to-end run, no S-G8 verification body and no pre-S2 reassessment (those belong to the verification slice).

## 2 Scope and boundaries

- Changed surface (code): the implementation and focused tests under `internal/adapters/**`, `internal/chain/agent_runner_launcher.go`, `internal/console/cli.go` and the two console focused tests.
- Changed surface (documents): `docs/CONTRACTS{,_EN}.md`, `docs/DELIVERY_DIRECTIVE{,_EN}.md` (the §0.3 changelog row and the §12.4 OB-157 row), the P111 section of `docs/t027/REMAINING_SLICES{,_EN}.md`; plus the new report pair and evidence pack.
- Untouched: `schemas/**`, `testdata/contracts/**`, `tools/gates/**`, `ci.yml`, the workflow files, and every other paragraph of `docs/CONTRACTS{,_EN}.md`.
- Stop-1 ruling c: zero change under `schemas/**` and `testdata/contracts/**`, with every test landing as a Go unit test; both records are store-local, never on the wire and never part of any R/C recordHash.
- Encoding and line endings: changed Markdown = UTF-8 with BOM + LF; Go files without BOM + LF (G4a PASS).

## 3 Execution pipeline

| Step | Role carrier | Model | Rounds | Result |
|---|---|---|---|---|
| Step 0 (controller) | controller | `DeepSeek V4.1 Flash (deepseek)` | 1 | anchor check, the P111 ledger section, the initial evidence-pack items |
| ① architecture | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1 | `DESIGN: DONE` |
| Stop 1 | the user | — | — | the 2026-12-04 ruling adopted a–e as one batch (verbatim in the evidence pack `02-stop1-ruling.md`) |
| ② implementation | `prfrail-implementer` | `DeepSeek V4.1 Flash (deepseek)` | 8 | ②a contract + ②b code (1 each) + 6 rework rounds driven by the review chain |
| ③ anchor check | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 1 | PASS 36 / MOVED 11 / FAIL 1 (FAIL = a mislabelled design anchor, corrected) |
| ④ gates (controller) | controller | `DeepSeek V4.1 Flash (deepseek)` | 1 | `--all --skip-base --scope=tree`, `TOTAL_FAIL=0` |
| ⑤ pre-review | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 2 | r1 `FINDINGS` (1 Medium) → r2 `PRE-REVIEW: PASS` |
| ⑥ independent scan | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | 3 | r1 1 High + 3 Medium → r2 one new Medium → r3 `INDEPENDENT SCAN: PASS` |
| ⑦ final review | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 5 | r1 6 Medium → r2 4 Medium → r3 2 Medium → r4 2 Medium → narrowed read 5 `RE-REVIEW: PASS` |
| ⑧a report draft | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | 1 | this report pair |

- ⑨ native validation, ⑧b finalization and ⑧c cleanup are recorded by the controller in the later stages; this section stops at ⑦.

## 4 Contract edits and implementation

- Edit one (the `:230` obligation wording): `docs/CONTRACTS.md:230` gains an in-sentence parenthetical - digest input `{"executable":…,"args":[…]}`, domain `proofrail:agent-runner-launch-argv:1\n`, counts covering only `args` with bytes as that token's UTF-8 byte length, the triple all-absent or all-present, counts bounded by `0..2^53-1`, and plaintext with undecodable bytes barred from records, logs and error text; same position in EN at `docs/CONTRACTS_EN.md:224`.
- Edit two (the launch-intent field list): `docs/CONTRACTS.md:251` adds `requestArgvDigest`/`requestArgvTokenCount`/`requestArgvBytes` to the intent field list and limits them to **records only when the request explicitly carries argv**; same position in EN at `docs/CONTRACTS_EN.md:245`.
- Edit three (the process-identity field list): the identity sentence of the same `docs/CONTRACTS.md:251` adds `spawnArgvDigest`/`spawnArgvTokenCount`/`spawnArgvBytes`; same position in EN at `docs/CONTRACTS_EN.md:245`.
- Domain decision (stop-1 b): the new domain `proofrail:agent-runner-launch-argv:1\n` (`internal/adapters/agent_runner_launch_receipt.go:21`); the `agent-runner-launch-receipt` and `agent-runner-process-identity` domains stay at `:1` (`:16`/`:17`) and `SchemaVersion` is unchanged - a domain bump would make every existing launch record fail its recordHash recomputation on replay.
- Single derivation point: `newAgentRunnerLaunchArgvSummary` (`internal/adapters/agent_runner_launch_receipt.go:51`) is the only summary entry of this package; non-UTF-8 input is refused outright (the fixed classification at `:33`), and an out-of-range count is refused before `:72`.
- Single derivation of the effective argv: the launcher takes the effective argv at `internal/adapters/agent_runner_pinned_cli.go:247` (falling back to `config.RunArgs` when `launch.Args` is empty), and the same slice feeds both the spawn and the summary (`:254`), so the request summary and the spawn summary can never describe two different argvs.
- Record validation (presence): `validateAgentRunnerLaunchArgvSummary` (`internal/adapters/agent_runner_launch_receipt.go:85`) enforces all-absent-or-all-present by pointer presence; `rejectNullArgvSummaryFields` (`:138`) walks the whole document and refuses an explicit `null` under any of the six keys, which blocks "presented as the old shape while really claiming the field".
- Write-back path: the dispatcher fills `requestArgv*` only when `len(Process.Args)>0` (`internal/adapters/agent_runner_replay_dispatcher.go:239`), and the identity copies the launcher report field by field by presence (`:119`, filled at `:299`), with a partial report failing closed.
- Error-surface redaction: the refusal texts in `run_args.go` drop the value itself and keep only the flag name and the token index (`internal/adapters/agent_runner_run_args.go:159`, `:280`); the console `flagValueRedactor` (`internal/console/cli.go:978`) replaces only the `%q` quoted form the flag package actually prints (`:995`) and never a bare value, so unrelated help text survives.
- Spawn-failure redaction: `redactedLaunchFailure` (`internal/adapters/agent_runner_pinned_cli.go:44`) keeps `Unwrap` (`:54`), so the failure is classified neutrally without echoing argv.

## 5 Exception handling

- Exception one (③ anchor mislabels, design side, corrected): the design appendix A labelled `agent_runner_replay_dispatcher.go:60-66` as `AgentRunnerProcessConfig` (actual `:41-47`); ③ reported FAIL 1, and ⑤ found one more contract anchor off by one line (labelled `:232`, actual `:233`); both are design anchors rather than implementation defects, corrected in the design and recorded here as they stand.
- Exception two, DEVIATION-1 (Low, implementation wording adopted): the design rule "tokens>0 ⇒ bytes ≥ tokens" is not executable (a token may be the empty string), so the implementation uses `tokenCount==0 ⇒ bytes==0`.
- Exception three, DEVIATION-2 (closed): the design's "any one present means all present" contradicts `omitempty` for an empty argv (⑥ r1 Medium) ⇒ the six fields became pointer presence: all absent = old shape, partial refusal, all present = consistent, and an empty argv writes an explicit `0/0`.
- Exception four, DEVIATION-3 (closed): the original §5.2 held that intent may record an "empty argv summary" (⑥ r1 High) ⇒ the contract now says "recorded only when the request explicitly carries argv", and the dispatcher fills it only when `len(Process.Args)>0`.
- Observation one, OBS-1 (Low, recorded as it stands): locating the δ "single source" by line number is imprecise (`args := launch.Args` appears once for the spawn and once for the reconciliation), while single-sourcing still holds at the level of "the summary and the spawn share one slice".
- Observation two, OBS-2 (Info): the status rows of appendix C and the P111 ledger are process state before ⑧b, and ⑧b closes them in one pass.
- Local observation flake one: `TestP84T5h4C7HistoryDepthIsFailClosed` failed once on the first run, and both the isolated re-run and the whole-package re-run are green, which is the local observation-level flake already registered as DR-17.
- Local observation flake two: `TestAgentRunnerPinnedCLIChildEnvKeepsTheEvidenceDir` hit one TempDir cleanup race, and both the isolated and the whole-package re-runs are green; recorded as an observation without minting a new DR number.
- ⑦ quota ruling: after the high-risk 1+3 quota was spent, N-03 (the `:230` closure test) and the N-02 residue remained, so the user ruled on 2026-12-04 for one extra narrowed read; it is registered as **OB-157** under the OB-37 meta-rule (the §12.4 row of directive v1.95) with the four elements, the narrowing scope and "not a precedent".
- Anomaly 5 (⑧b carrier deviation, not counted as R): the ⑧b finalization is carried by the controller without dispatching `prfrail-documenter`; the user ruled on 2026-12-04 to record it here and not count it as R (the carrier-takeover R wording covers ①②③ only), and later ⑧b dispatches follow the kickoff wording.
- Anomaly 6 (first-attempt CI red, DR-21): CI run `47349349524` for the main commit `cb78927` went red at the ubuntu leg `Test` step (the `Path` assumption in `TestAgentRunnerPinnedCLILauncherSpawnFailureIsRedacted` does not hold, while the Windows leg succeeded); it is registered as **DR-21** under section 6.4 and DR boundary 1, and the assertion became platform-neutral with production code unchanged.
- Anomaly 7 (cross-check closure, not counted as R): the remediation after the second cross-check read (the falsifiable `syscall.Errno` anchor plus the DR-21 wording alignment) was not confirmed by a third read; the user ruled on 2026-12-04 to waive it (basis = a verbatim landing of the reviewer's minimal fix plus mechanical verification on the ubuntu CI leg), and it **must not be treated as a precedent**.
- Counts: **R = 0, D = 0, probes 0, GLM 0 (optional, no floor)**; nothing aborted midway.

## 6 Environment and tiers

- Controller `DeepSeek V4.1 Flash (deepseek)` High: set once before the start and unchanged throughout.
- ①⑤ `DeepSeek V4 Pro (deepseek)` (UI tier Max); ②③⑧ are Flash carriers; ⑥ `MAI Code 2 Flash (copilot)`; ⑦ primary read `GPT-6.2 Sol (copilot)` Max.
- Stop-1 ruling d (size M): ⑦ runs the deep 1+3 tier; the extra read 5 is narrowed by the user's ruling and does not redefine the standing quota.
- The kickoff configuration also lists a `Gemini 4 Neon (copilot)` Extra High cross-check slot; this report claims no call count for it and records only the ⑦ primary read in the measured rounds.
- No proxy, no Ubuntu VM, no gitee; no commit / push executed.

## 7 Review conclusion summary (⑤⑥⑦)

- ⑤ pre-review (`DeepSeek V4 Pro (deepseek)`, 2 rounds): r1 reported 1 Medium - the frozen-spawn mismatch error path echoed argv; after the fix r2 concludes `PRE-REVIEW: PASS` with no Medium+ open. Verbatim archive: `04-reviews/05-pre-review-*.md`.
- ⑥ independent scan (`MAI Code 2 Flash (copilot)`, 3 rounds): r1 reported 1 High and 3 Medium - the request summary disagreed with the fallback, `run_args` echoed the value, a digest-only record could forge an empty argv, and a test gap; r2 added 1 Medium (`AgentRunnerLaunchResult` carried no presence); r3 concludes `INDEPENDENT SCAN: PASS`. Verbatim archive: `04-reviews/06-independent-scan-*.md`.
- ⑦ final review (`GPT-6.2 Sol (copilot)` Max, 5 reads): r1 6 Medium, r2 4 Medium, r3 2 Medium, r4 2 Medium; read 5 checks only the N-03 and N-02 reworks per the user's ruling and concludes `RE-REVIEW: PASS` with both N-03 and N-02 CLOSED (N-03 = a real spawn failure could carry `argv[0]`, reworked into the neutral `redactedLaunchFailure` classification that keeps `Unwrap`; N-02 = the residue item). Verbatim archive: `04-reviews/07-*.md`.
- The ⑥ conclusion line and the five section headings are transcribed in order below, with the note outside the fence.

```sixstage
## Section A 扫描范围与输入面
INDEPENDENT SCAN: PASS

本稿只转录第 3 轮的五段标题与两处结论行；正文原文由主控在 ⑧b 从轮次记录补入。

## Section B 发现清单

## Section C 证据与推理

## Section D 可证伪性审计

## Section E 无法验证部分 + 什么会推翻 PASS

INDEPENDENT SCAN: PASS
```

> Note: the fence is the ordered transcript of the ⑥ round-3 headings and conclusion line; the body is not transcribed with this draft and is filled in by the controller at ⑧b, with no invention or rewording here.

## 8 ⑧a self-check

- Cost-table mechanical audit: yes - the round counts in section 10 correspond item by item to the section 3 table (①1 / ②8 / ③1 / ⑤2 / ⑥3 / ⑦5 / ⑧a1).
- "Disposed" file:line: yes - OB-157 is disposed at `docs/DELIVERY_DIRECTIVE.md:1291` (`已登记`), with the four elements and the narrowing scope in place.
- Legacy-wording grep: yes - `git grep -n "agent-runner-launch-argv" -- docs internal` hits only the contract sentence, the summary domain constant, the test mirror constant and the v1.95 directive row added by this slice, with no other stale wording.
- Six fields and the "explicitly carries" phrase present on both sides: yes - inside the contract pair, `requestArgv*` and `spawnArgv*` appear only at `docs/CONTRACTS.md:251` and `docs/CONTRACTS_EN.md:245`, with the directive and the ledger carrying pointers only.
- Every ⑥ / ⑦ finding lands in the report: yes - the ⑤ 1 Medium, the ⑥ 1 High + 4 Medium, and the ⑦ 6 + 2 + 2 Medium plus the narrowed read all appear in sections 5 and 7.

## 9 Gate results

- ④ controller gates: `node tools/gates/gate.js --all --skip-base --scope=tree` → `TOTAL_FAIL=0`.
- SELFTEST: `node tools/gates/gate.js --selftest` → `SELFTEST: PASS 820/820` (same as the pre-slice baseline, `tools/gates/**` unchanged).
- Base gates: `go build ./...` and `go vet ./...` pass; `go test -count=1 ./...` is all green.
- G3(a) numstat symmetry (CN = EN): `docs/CONTRACTS{,_EN}.md` `+2/-2` each, `docs/DELIVERY_DIRECTIVE{,_EN}.md` `+3/-1` each, `docs/t027/REMAINING_SLICES{,_EN}.md` `+22/-0` each.
- Six shapes: line count / heading positions / bold / pipes / blank lines / backticks are all true for the directive pair and the report pair (G3(a.2) PASS); the contract pair and the ledger pair are bound only by numstat symmetry under the gate's reading (G3(a) PASS).
- G4b new-character pre-check: the ⑨ reading is `newCjk=538 unknown=[]` (whitelist=65, fence-exempt 30), PASS.
- G1-b: the v1.95 header and the last §0.3 row share one source, with 2026-12-04 agreeing in both directions.
- ⑨ three scopes: index / tree / ci all report `TOTAL_FAIL=0`; after precise staging G7-b reports `64 artifact row(s) OK` and G8-b `1 pack(s) self-consistent`.
- Evidence-pack landing: migrated to `docs/validation/evidence/P111-S2-ARGV-EVIDENCE/` (MANIFEST and SHA256SUMS self-consistent, G8-b PASS).
- G7-b final state: PASS after precise staging (`64 artifact row(s) OK`); after ⑧c both tree and index re-runs report `TOTAL_FAIL=0`.
- CI: the main commit `cb78927` (run `47349349524`) was green on the Windows leg and red at the ubuntu leg `Test` step (DR-21); the fix commit `131ebf1` (run `47370542581`) is green on both legs - both legs `SELFTEST: PASS 820/820`, `GATE REPORT scope=ci changed=5`, `TOTAL_FAIL=0`, and the ubuntu leg reports `internal/adapters ok`.
- The backfill commit (this one) only has its own run observed; no extra commit is added for it (section 11.2).

## 10 Cost and metering

- Subagent rounds: ①1 / ②8 / ③1 / ⑤2 / ⑥3 / ⑦5 / ⑧a1; the ⑧b finalization plus steps 0 / ④ / ⑧c belong to the controller and are not subagent rounds.
- The 8 implementation calls under ② = ②a contract 1 + ②b code 1 + 6 rework rounds (F-1 / ⑥ r1 / ⑥ r2 / ⑦ r1 / ⑦ r2 / N-03-N-02).
- Probes 0; GLM 0 (optional, no floor).
- Quotas: ① 1 used 1, ⑤ 1+1 used 2, ⑥ ≤3 used 3, ⑦ 1+3 spent plus 1 user-ruled extra read (OB-157).
- Credits are metered operator-side; this report estimates nothing.

## 11 Explicitly not executed

- The real-candidate end-to-end run and the S-G8 verification body: they belong to the verification slice `S2-SG8-VALIDATION` and are not executed here.
- The pre-S2 reassessment: outside this slice.
- commit / push: this slice stops at ⑩ and runs them only after the user's same-turn authorization (2 commits + 2 pushes, origin only).
- The ⑨ three-scope and SELFTEST re-check readings, the ⑧b finalization and the ⑧c cleanup readings: recorded by the controller in the later stages.
- gitee: not executed; this slice touches `origin` only.

## 12 Precedent-disabling check

- **OB-157 states "not a precedent"**: the extra read 5 is confined to this slice, checks only the N-03 and N-02 reworks, never re-reviews the whole slice, and does not change the standing §7.5 quota definition.
- The "same-class counting" follows the ADR-050 reading: counted from v1.72, P97 is the first, P108 the second and this slice the third, which reaches the §1.7.4 ⑤ threshold ⇒ a separate slice formally revises §7.5 (queued for later governance, not blocking this slice).
- This slice cites no other clause marked "not a precedent" as an authorization basis; freedoms F-1 to F-8 are all judged `in-bounds`.
- The DEVIATION-1 implementation wording and the DEVIATION-2/3 closures are internal design convergence and grant no precedent.

## 13 Next-step recommendations

- Verification slice `S2-SG8-VALIDATION`: the run-side obligation at `docs/CONTRACTS.md:230` is honoured, so it can consume this slice's evidence before it starts.
- The §7.5 revision slice: drafted by the user; this slice pre-writes no text and does not change the directive quota clause.
- ⑩ commit authorization: 2 commits + 2 pushes declared explicitly, origin only (no gitee).

## 14 ⑧c cleanup record

- Deleted `tmp/P111-S2-ARGV-EVIDENCE/`: the `tmp/` recursive file reading is 1 (only `.gitkeep`; `gates-cache/` is excluded under the §5.1 runtime-cache exception), the top level is `.gitkeep` plus `gates-cache`, and `git status --porcelain` shows no untracked residue.
- After the cleanup, `--all --skip-base` re-runs: both tree and index report `TOTAL_FAIL=0`; evidence-pack self-consistency and G9 stay PASS.

## 15 Change list (artifacts)

```artifacts
docs/CONTRACTS.md	repo
docs/CONTRACTS_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
internal/adapters/agent_runner_frozen_spawn_test.go	repo
internal/adapters/agent_runner_launch_receipt.go	repo
internal/adapters/agent_runner_launch_receipt_test.go	repo
internal/adapters/agent_runner_pinned_cli.go	repo
internal/adapters/agent_runner_pinned_cli_test.go	repo
internal/adapters/agent_runner_replay_dispatcher.go	repo
internal/adapters/agent_runner_replay_dispatcher_test.go	repo
internal/adapters/agent_runner_run_args.go	repo
internal/adapters/agent_runner_run_args_test.go	repo
internal/chain/agent_runner_launcher.go	repo
internal/console/cli.go	repo
internal/console/p109_s2_enforcement_assembly_test.go	repo
internal/console/flag_value_redactor_test.go	repo
docs/validation/s2-argv-evidence.md	repo
docs/validation/s2-argv-evidence_EN.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/00-briefing.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/00-input-list.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/00-freedom-list.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/01-arch/01-arch-design.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/02-stop1-ruling.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/03-quota-ruling.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/04-reviews/05-pre-review.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/04-reviews/06-independent-scan.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/04-reviews/07-final-review.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/MANIFEST.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/SHA256SUMS.txt	repo
```

SLICE: READY_FOR_REVIEW
