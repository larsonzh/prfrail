# P145 report: S2-COST-LEDGER-PERSISTENCE (durable on-disk cost ledger persistence · implementation · M · medium-high risk · stopped at ⑩ for authorization)

- Slice: P145; date: 2026-12-28; type: implementation; size: M; risk: medium-high; tier `[SLICE]`; probes 0.
- Baseline: `HEAD = origin/main = 7ce641be9d105f76839d05fdcf01ded36250f653` (short `7ce641b`); directive `docs/DELIVERY_DIRECTIVE{,_EN}.md` v1.100 unchanged (2026-12-27).
- Report pair: this file (EN mirror, line-for-line same shape) and `docs/validation/p145-s2-cost-ledger-persistence.md` (CN authoritative).
- Evidence pack: `docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/` (`MANIFEST.md` + `SHA256SUMS.txt`; recomputed at ⑧b finalization).

## 1 Conclusion summary

- Conclusion form: **candidate A adopted in full and landed** (2026-12-28) — a same-package new file in `internal/tickets` provides `OpenDurableCostLedgerAt(ctx, path, record)` binding the existing `<runDir>/cost-ledger.json` to the P39/P40 frozen `DurableCostLedger` (shared lock + in-lock reload + five-phase commit + three-state classification + ack); the publisher gains `CostLedgerSink` as the single durable settlement path (`Settle` → `ack.RequireEntry` gate), with the nil-sink in-memory compatibility path retained; the CLI wires it through hardened read `ReadDurableCostLedgerAt` + fail-closed `OpenDurableCostLedgerAt` before assembly.
- Boundary and zero change: zero change to the 6 P39/P40 frozen files; zero change to schemas (38) / fixtures (17) / CONTRACTS / directive v1.100 / ARCHITECTURE / OPERATIONS / INSTALLATION / SECURITY / gate table / `tools/gates/**` (101) / cmd / .github; zero change to `internal/console/cost.go` and `trusted_ledger.go`; c6slot evidence entries remain 3.
- Review chain summary: ⑤ r1 PASS; ③ r1 FINDINGS → r2 PASS; ⑥ 3/3 FINDINGS (quota exhausted; findings closed by fix2–fix7, r2 finding 1 adjudicated by ⑦ as a scope-external future-slice observation); ⑦ Sol r1/r2/r3 FINDINGS (re-review quota 2/2 exhausted, no extra rounds; ② fix7 escalated to `DeepSeek V4 Pro` once per ADR-071) + Neon cross 1 (XR-01..XR-04) + ② fix8 (back to Flash); GLM ×3: batch1 PASS (0 findings; 4 Info), batch2 FINDINGS (M-1 Medium: inverted EN self-description fixed; L-1 Low: ledger §7 wording, recorded as not a defect), batch3 PASS (0 findings).
- Metering and deviations: R = 0, D = 1 (D-1: ③ r2 deleted tmp, receipts rebuilt by the controller); A-1 (controller briefly overwrote `01-proposal-r1.md` and restored it the same day, self-reported and self-corrected); probes 0.
- Final state and stop: ⑨ final three scopes (tree / index / ci) `TOTAL_FAIL=0`, SELFTEST 849/849, gofmt slice empty, build / vet / linux vet / c6slot vet exit 0, full suite 15 ok / 0 FAIL, P145 per-test 41 PASS / 4 SKIP / 0 FAIL, contracts 4/4, protected paths empty, baseline hashes all match, encoding violations=0, G4b `unknown=[]`; ⑧b finalization and ⑧c closeout executed; stopped at ⑩ for authorization (no commit or push executed).

## 2 Stop point 1 ruling (user, 2026-12-28)

- a Proposal: adopt **candidate A in full** — a same-package new file `durable_cost_ledger_path.go` in `internal/tickets` (`OpenDurableCostLedgerAt(ctx, path, record)`) binds the existing `<runDir>/cost-ledger.json` to the P39/P40 frozen `DurableCostLedger` protocol; **file-level zero change to the 6 P39/P40 frozen files is a hard boundary** (a same-package new file is not deemed to touch the frozen boundary, user ruling 2026-12-28); if ② finds CONTRACTS / OPERATIONS / ARCHITECTURE coupling ⇒ stop and report to a governance slice, no in-place scope expansion.
- b Bilingual equivalence and conservation: adopted — report pair mirror + numstat symmetry + G3(a.1) + six shapes; G6-4/G4b avoidance without widening the whitelist.
- c Blast radius and doc sync: adopted — per proposal §9; ADR-071 registered after this ruling (slice startup + stop point 1 ruling + ⑦ preset caliber + ② escalation clause if triggered).
- d Environment: adopted — Windows local, no VM/proxy, probes 0; `GOOS=linux` cross compile, CI ubuntu leg (incl. Race) covers real tests.
- e Rounds: adopted, with two locks — ⑦ keeps the preset (Sol Max 1 final + 2 re-reviews (2nd narrowed) + Neon Extra High cross 1 in the same round); below the M-tier row 1+4 literal, a user ruling on 2026-12-28 (budget background = Copilot Max 99% used + 0% extra), not a precedent, independently registered by ADR-071 per the OB-37 meta-rule; the ② escalation clause keeps the kickoff-message literal condition (only when the ⑦ re-review quota is exhausted and residual defect exposure is large and ② remediation is required, Flash may temporarily escalate to V4 Pro once, never again, registered in ADR-071, not a precedent).
- Blind review and tension: blind review = **not sampled** (2nd non-mandatory, 2 < 4); tension report withdrawn (appendix C.0 "blind review not sampled" records belong to slices ≤P128; the P144 C.0bl review row reads "per that slice's ⑩ receipt and report"; §12.4 ⑬ is the sole authority since P135, no conflict); the ① remaining 1 read corrects the proposal §2.4 point-2 misreading.
- P39 §4 pending item: transcribed only, not re-ruled by this slice (Windows directory barrier caliber); if ② finds it must be activated ⇒ stop and report; not triggered in practice.
- Transcript: `docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/02-stop1/02-stop1-ruling.md`.

## 3 Implementation and contract landing

### 3.1 Wiring and settlement path

| Dimension | Landing | Evidence anchor |
|---|---|---|
| Settlement write-back point | `settleTerminalIntent` (after `RecordTerminalIntent`, before `RecordCompletion` / `RecordTerminalClosure`); publisher field `CostLedgerSink *tickets.DurableCostLedger`; non-nil goes through `Settle(ctx, input)` → `ack.RequireEntry(outcome.EntryHash)` gate; nil keeps the existing in-memory branch | `internal/adapters/agent_runner_terminal_publisher.go`; `internal/console/cli.go`; `internal/console/runtime_agent.go` |
| Idempotency key | `intent.SettlementIdempotencyKey`; `SettlementEntryID == SettlementIdempotencyKey` (`stableTerminalSettlementKey(requestId, completionRecordHash)` → `settle-<20hex>`); same-key same-payload idempotent replay; same-key different-payload `ErrCostSettlementConflict`; same-reservation different-key `ErrCostReservationSettled` | frozen `durable_cost_ledger.go`; P1–P4 / T4 / T5 |
| scope / Root | Root = runDir; canonical = `<runDir>/cost-ledger.json`; the seven identity fields come from the CLI-decoded `CostLedgerRecord` (`LedgerID` / `CreatedAt` / `ScopeKind` / `ScopeHash` / `Currency` / `PricingMode` / `PricingVersion`); missing ledger fails closed (no create, no `.init` write, no initial allocation re-issue) | `OpenDurableCostLedgerAt`; T2 / T3 / T10 |
| Error matrix | Not committed (`ErrDurableNotCommitted`) / visible unconfirmed (`ErrDurableVisibleUnconfirmed`) / outcome unknown (`ErrDurableOutcomeUnknown`) / conflict / invalid ack (including zero-value `DurableAck`) all block C and closure, publish nothing, roll back nothing and keep the visible snapshot; replay/recovery re-runs the sink with the original intent and key to re-obtain confirmation | P1–P5; T7; `ack.RequireEntry` |
| `cost report --ledger` compatibility | written bytes = `evidence.EncodeCanonical` (UTF-8 no-BOM canonical JSON); readable by `DecodeCostLedgerRecord` / `LoadCostLedger`; `--ledger` / `--run-dir` path resolution and `trustedLedgerPath` unchanged; read surface `internal/console/cost.go` / `trusted_ledger.go` zero diff | T1; `TestCostReport*` / `TestP83Fix6*`; `cost.go` |
| c6slot evidence entries | none added (settlement is not in the replay publication record closed set; current 3 = `request-completion` / `launch-intent` / `terminal-intent`) | `agent_runner_replay_store_c6_evidence.go` |

### 3.2 Durable path hardening

- exists-only in-lock first read: `OpenDurableCostLedgerAt` runs `openExistingLocked` → `ReadDurableCostLedgerAt` under the lock (never enters the `bootstrap` create branch); missing/vanished fails closed with no `.init` and no initial allocation re-issue.
- Path and handles: only the parent directory goes through `EvalSymlinks` + the original final name is kept for the no-follow open; Windows `FILE_FLAG_OPEN_REPARSE_POINT` + reparse-point/directory rejection + `GetFinalPathNameByHandleW` binds the canonical final name (strip `\\?\`, normalize `\\?\UNC\`), so long/short names and case variants share one lock; Unix `O_NOFOLLOW|O_NONBLOCK|O_CLOEXEC`; opened handles are checked for regular file + hard-link count == 1; Windows handle identity = `VolumeSerialNumber` + `FileIndexHigh/Low` (`GetFileInformationByHandle`), Unix = `Dev` + `Ino` (`fstat`); `ReadDurableCostLedgerAt` compares the precheck-handle identity with the reading-handle identity before reading bytes (a byte-identical substitute is refused).
- CLI wiring: `executeAgentRunnerRun` first hardened-reads and decodes via `ReadDurableCostLedgerAt`, then fail-closed opens via `OpenDurableCostLedgerAt` before assembly and uses `defer Close()`; `observeAgentRunnerOptions` is test-only (`nil` in production); `AgentRunnerAssemblyOptions.CostLedgerSink` is passed through to each serial task publisher.
- Zero schema / semantics change: reuses the existing allocation/reservation/settlement types; c6slot remains 3; P39 §4 Windows directory barrier caliber transcribed (frozen backend remains no-op, not re-ruled).

## 4 Change summary and registration

### 4.1 Document and code registration

| File pair / surface | numstat (CN / main) | numstat (EN / mirror) | Content |
|---|---|---|---|
| `docs/ADR_REGISTER{,_EN}.md` | `+1/-0` | `+1/-0` | ADR-071 (slice startup + stop point 1 ruling + ⑦ preset caliber + ② escalation clause triggered record); ADR max 70 → 71 |
| `docs/DEV_PLAN{,_EN}.md` | `+1/-0` | `+1/-0` | P1.9 P145 entry (stop point 1 ruled + complete + report pointer) |
| `docs/t027/REMAINING_SLICES{,_EN}.md` | `+29/-0` | `+29/-0` | P145 section (startup + stop point 1 ruling + completion record + status row ✅ Complete) |
| `docs/validation/p145-s2-cost-ledger-persistence{,_EN}.md` | new (equal line count) | new (equal line count) | this report pair (CN authoritative + EN mirror; includes §12 backfill slot and §14 artifacts fence) |

- Code surface: tracked 4-file numstat = `agent_runner_terminal_publisher.go` `+35/-14`, `agent_runner_terminal_publisher_test.go` `+397/-0`, `internal/console/cli.go` `+15/-3`, `internal/console/runtime_agent.go` `+9/-4`; 9 new Go files (`internal/tickets` 8 files + `internal/console/p145_cost_ledger_sink_wiring_test.go`); the evidence pack is untracked new content (final payload 96 files incl. 26 receipts + 2 metadata = 98 paths; `MANIFEST.md` / `SHA256SUMS.txt` list 96 entries).

### 4.2 Explicit zero-change list

- File-level zero change to the 6 P39/P40 frozen files (`durable_cost_ledger.go` / `durable_cost_lock_{shared,unix,windows}.go` / `durable_cost_fault.go` / `durable_cost_ledger_test.go`); `durable_cost_lock_order_test.go` / `durable_cost_lock_reentry_test.go` unchanged.
- schemas 38 / `testdata/contracts` 17 (fixtures 157) / `tools/gates/**` 101 paths / `cmd/**` / `.github` zero change; gate table `s1-exit{,_EN}.md` / CONTRACTS / DIRECTIVE v1.100 / ARCHITECTURE / OPERATIONS / INSTALLATION / SECURITY zero change (mirror SHA256 baseline MATCH).
- `internal/console/cost.go`, `internal/console/trusted_ledger.go` zero change; c6slot evidence entries remain 3; SELFTEST 849/849 baseline; P125–P144 report pairs and evidence packs frozen; v121 and earlier snapshots frozen; `tmp/P135-S2-REAL-DISPATCH-PILOT/` read-only unchanged; `d:\LZProjects\sessbridge` zero change.

### 4.3 Review-chain remediation register

| Round | Trigger | Remediation |
|---|---|---|
| fix1 | ③ F-1 Medium | CLI gains test-only `observeAgentRunnerOptions` hook; console asserts options carries the sink and path |
| fix2 | ⑥ r1 F-1 Medium | in-lock open switches to exists-only `openExistingLocked`, never enters the `bootstrap` create branch, never writes `.init` |
| fix3 | ⑥ r2 finding 2 Medium | absolute path normalization, final-name symlink/non-regular refusal, parent realpath lock-path normalization |
| fix4 | ⑥ r3 findings 1–3 | adds `ReadDurableCostLedgerAt` + no-follow open + hard-link/type gate + unified resolved realpath for read/write/lock |
| fix5 | ⑦ r1 H-1 / M-1 / M-2 | in-lock first read goes through hardened read; Windows reparse refusal; deterministic after-precheck and in-lock hardlink-substitution tests; P3/P4 replay re-confirmation (`faultCalls > 0`) |
| fix6 | ⑦ r2 H-1 residual + Low | parent realpath keeps final name; handle-based link count (`GetFileInformationByHandle` / `fstat`); same-handle type/identity/link-count checks |
| fix7 (V4 Pro escalation) | ⑦ r3 H-1 High / Medium 8.3 / Low same handle | handle identity `VolumeSerialNumber` + `FileIndex` / `Dev` + `Ino`; dual-handle identity comparison; `GetFinalPathNameByHandleW` canonical final name shared lock; same-handle 1→2 sampling test rewrite + identity-swap/short-name tests |
| fix8 (back to Flash) | Neon XR-01 Medium / XR-02 Low | 3 test files normalize paths with `EvalSymlinks` + short-ancestor scenario test; Windows helper package-level `LazyProc` + `.Find()` + 65536 bound |

- Deviation disclosure: D-1 = ③ r2 deleted `tmp/P145-S2-COST-LEDGER-PERSISTENCE/` when cleaning the mutation copy (including receipts and scripts); evidence pack unaffected; controller rebuilt 6 receipts and registered D-1; A-1 = controller briefly overwrote `01-plan/01-proposal-r1.md` when saving ① r2, restored it from the original output the same day and landed r2 separately (self-reported and self-corrected, not counted as D).

## 5 Evidence pack and verification

### 5.1 Pack structure and disclosures

- Pack structure: `00-briefing.md` / `freedom-list.md` / `input-list.md`, `00-step0/`, `01-plan/`, `02-stop1/`, `03-verify/`, `04-integration/`, `04-reviews/`, `05-gates/`, `06-dispatch-receipts/`, `06-glm/`, `MANIFEST.md`, `SHA256SUMS.txt`.
- Final snapshot: 98 paths in the evidence tree = 70 process/review/integration/gate files + 26 receipts + 2 metadata files; `MANIFEST.md` and `SHA256SUMS.txt` are recomputed at ⑧b by final bytes (96 entries = 70 files + 26 receipts); `05-gates/` (17 files incl. three-scope final logs) and `06-glm/` (3 files) are in the pack.
- D-1 disclosure: ③ r2 deleted the whole `tmp/P145-S2-COST-LEDGER-PERSISTENCE/` directory after independent mutation verification (including receipts and scripts), violating append-only until ⑧c; evidence pack unaffected; controller rebuilt 6 receipts (`01-design` / `01-remediation-review` / `02-implement` / `02-fix1` / `03-verify-r1` / `03-verify-r2`) and registered D-1; D count = 1 (threshold 3, no stop report triggered).
- A-1 disclosure: when saving the ① r2 review, the controller reused a fixed-target script and briefly overwrote `01-plan/01-proposal-r1.md`; restored r1 from the original output the same day (31069 bytes), landed r2 separately, then applied ① r2's §2.4 / §11 / §13.4 / identity-construction fixes to r1; both files' first lines and content verified; self-reported and self-corrected, not counted as D.
- ⑥ 3/3 exhausted: r1/r2/r3 all FINDINGS, no rerun, no re-recording as PASS; r2 finding 1 (read-side admission / dispatcher / reconfirmer not on the durable confirmation prefix) was adjudicated by ⑦ r1 as a scope-external future-slice observation for candidate A and is not written up as a full P39 implementation.
- Honest test skip list: local `test-p145-verbose.txt` is PASS 41 / SKIP 4 / FAIL 0; the 4 SKIPs = helper subprocess entry (1) + Windows symlink privilege (`TestP145DurablePathSymlinkRejected` / `TestP145DurablePathParentSymlinkAliasSharesLock` / `TestP145ReadDurableCostLedgerAt/symlink`, T12 / T13 / T16-symlink, 3); T14 FIFO is Linux-only (not counted in this Windows file); the two Windows 8.3 cases (leaf `TestP145DurablePathWindowsShortNameSharesCanonicalLock` and short-ancestor `TestP145DurablePathWindowsShortAncestorSharesCanonicalLock`) actually ran PASS locally (not skipped). CI ubuntu / windows legs will cover the skips and Linux-only cases; not yet run — recorded as expected CI verification, not as achieved.
- Mutation evidence (overlay, real files untouched, temp dirs removed): fix5 M-1/H-1 mutations red; fix6 link-count refusal removed → 3 tests red; fix7 identity comparison removed → identity-swap test red, hardlink refusal removed → 4 tests red; fix8 old literal comparison → short-ancestor test red.
- Snapshot notes: `04-integration/*` are pre-⑧a snapshots, refreshed at ⑧b; the gate readings in §9 are post-fix8 stage readings; ⑨ three scopes and final logs recorded by the controller; the §12 backfill slot is backfilled after ⑩ authorization commit.
- Final tree preflight and closure: at the ⑧a draft `TOTAL_FAIL=3` (G7-b unstaged, G7-f ⑥ r3 severity casing, G8-b receipts not merged); ⑧a normalized the ⑥ r3 Section B severity markers per the P141 precedent (case only, content verbatim unchanged; archived file and fence byte-identical); after ⑨ staged all artifacts, G7-b/G8-b closed and all three final scopes are `TOTAL_FAIL=0`.

### 5.2 Verification and wrapping

- `SHA256SUMS.txt` has one `<sha256>  <relative path>` per line (raw-byte hashes; excludes `MANIFEST.md` and the checksum file itself).
- The `MANIFEST.md` `## Archive entry list` and `SHA256SUMS.txt` entry set == final payload 96 (70 process/review files + 26 receipts); evidence tree 98 paths (96 + 2 metadata); G8-a 98 paths / G8-b 1 pack consistent / G8-c exempt / G8-d all PASS.
- Wrapping: ⑧a landed and wrapped the report; ⑧b finalization recomputed MANIFEST/SHA256SUMS and merged receipts, GLM and ⑨ logs; ⑨ three-scope G8-a/b/c/d all PASS.
- Diff snapshots: `final-diff.txt` / `final-untracked-diff.txt` / `final-untracked.txt` / `index-state.txt` are the pre-⑧a snapshot (`git diff HEAD` matches the staged set; `index-state.txt` records no staged changes at capture time, see `gate-final-index.txt` after ⑨ staging).

## 6 Review chain

### 6.1 Review chain table

| Stage | Model | Conclusion | Archive | Receipt |
|---|---|---|---|---|
| ① r1 design | `DeepSeek V4 Pro (deepseek)` | proposal complete (14 sections; candidate A recommended) | `01-plan/01-proposal-r1.md` | `06-dispatch-receipts/01-design.json` |
| ① r2 post-stop remediation review | `DeepSeek V4 Pro (deepseek)` | `RE-REVIEW: PASS` (§2.4 misreading fixed, tension report withdrawn) | `01-plan/01-proposal-r2.md` | `06-dispatch-receipts/01-remediation-review.json` |
| ② implementation | `DeepSeek V4.1 Flash (deepseek)` | candidate A wiring landed; P39/P40 frozen files unchanged | `04-integration/final-diff.txt` / `final-untracked-diff.txt` | `06-dispatch-receipts/02-implement.json` |
| ② fix1 | `DeepSeek V4.1 Flash (deepseek)` | closes ③ F-1 (Medium coverage gap) | `03-verify/tester-report-r2.md` | `06-dispatch-receipts/02-fix1.json` |
| ② fix2 | `DeepSeek V4.1 Flash (deepseek)` | closes ⑥ r1 F-1 (exists-only in-lock open) | `04-integration/final-state.md` | `06-dispatch-receipts/02-fix2.json` |
| ② fix3 | `DeepSeek V4.1 Flash (deepseek)` | closes ⑥ r2 finding 2 (path/alias normalization) | `04-integration/final-state.md` | `06-dispatch-receipts/02-fix3.json` |
| ② fix4 | `DeepSeek V4.1 Flash (deepseek)` | closes ⑥ r3 findings 1–3 (`ReadDurableCostLedgerAt` + no-follow + hardlink refusal) | `04-integration/final-state.md` | `06-dispatch-receipts/02-fix4.json` |
| ② fix5 | `DeepSeek V4.1 Flash (deepseek)` | closes ⑦ r1 H-1/M-1/M-2 | `04-integration/fix5-final-state.md` | `06-dispatch-receipts/02-fix5.json` |
| ② fix6 | `DeepSeek V4.1 Flash (deepseek)` | closes ⑦ r2 H-1 residual + Low | `04-integration/fix6-final-state.md` | `06-dispatch-receipts/02-fix6.json` |
| ② fix7 | `DeepSeek V4 Pro (deepseek)` | closes ⑦ r3 residual (escalation clause triggered; never again) | `04-integration/fix7-final-state.md` / `07-r3-findings-disposition.md` | `06-dispatch-receipts/02-fix7.json` |
| ② fix8 | `DeepSeek V4.1 Flash (deepseek)` | closes Neon XR-01/XR-02 (back to Flash) | `04-integration/fix8-final-state.md` / `07-neon-findings-disposition.md` | `06-dispatch-receipts/02-fix8.json` |
| ③ r1 fact check | `DeepSeek V4.1 Flash (deepseek)` | `VERIFY: FINDINGS` (F-1 Medium + F-2 Low) | `03-verify/tester-report-r1.md` | `06-dispatch-receipts/03-verify-r1.json` |
| ③ r2 re-check | `DeepSeek V4.1 Flash (deepseek)` | `VERIFY: PASS` (F-1 closed; overlay mutation evidence) | `03-verify/tester-report-r2.md` | `06-dispatch-receipts/03-verify-r2.json` |
| ④ integration | controller | mechanical readings refreshed (after fix5–fix8) | `04-integration/summary.md` / `fix8-final-state.md` | — (controller) |
| ⑤ r1 pre-review | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS` (0 Medium+; F-2 Low + I-1..I-5 Info) | `04-reviews/05-pre-review-r1.md` | `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑥ r1 independent scan | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` (1 Medium) | `04-reviews/06-independent-scan-r1.md` | `06-dispatch-receipts/06-independent-scan-r1.json` |
| ⑥ r2 independent scan | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` (1 High + 1 Medium) | `04-reviews/06-independent-scan-r2.md` | `06-dispatch-receipts/06-independent-scan-r2.json` |
| ⑥ r3 independent scan (3/3) | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` (2 High + 1 Medium) | `04-reviews/06-independent-scan-r3.md` | `06-dispatch-receipts/06-independent-scan-r3.json` |
| ⑦ Sol r1 final review | `GPT-6.2 Sol (copilot)` Max | `FINAL REVIEW: FINDINGS` (H-1, M-1..M-4, L-1) | `04-reviews/07-final-review-sol-r1.md` | `06-dispatch-receipts/07-final-review-sol-r1.json` |
| ⑦ Sol r2 re-review (narrowed) | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS` (H-1 PARTIAL + Low; M-1..M-4/L-1 CLOSED) | `04-reviews/07-final-review-sol-r2.md` | `06-dispatch-receipts/07-final-review-sol-r2.json` |
| ⑦ Sol r3 re-review (narrowed) | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS` (H-1 High + 8.3 Medium + same-handle Low; re-review quota 2/2 exhausted) | `04-reviews/07-final-review-sol-r3.md` | `06-dispatch-receipts/07-final-review-sol-r3.json` |
| ⑦ Neon cross 1 | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS` (XR-01 Medium + XR-02 Low + XR-03 Low + XR-04 Info) | `04-reviews/07-cross-review-neon.md` | `06-dispatch-receipts/07-cross-review-neon.json` |
| ⑧a report draft and wrap | `DeepSeek V4.1 Flash (deepseek)` | report pair draft + stage wrap | this report pair + `MANIFEST.md` | `06-dispatch-receipts/08-docs-a.json` |
| GLM batch1 | `GLM-5.3-Flash (glm)` | `GLM-BATCH1: PASS` (0 findings; 4 Info) | `06-glm/batch1.md` | `06-dispatch-receipts/06-glm-batch1.json` |
| GLM batch2 | `GLM-5.3-Flash (glm)` | `GLM-BATCH2: FINDINGS` (M-1 Medium fixed + L-1 Low recorded) | `06-glm/batch2.md` | `06-dispatch-receipts/06-glm-batch2.json` |
| GLM batch3 | `GLM-5.3-Flash (glm)` | `GLM-BATCH3: PASS` (0 findings; 2 notes) | `06-glm/batch3.md` | `06-dispatch-receipts/06-glm-batch3.json` |
| ⑧b report finalization | `DeepSeek V4.1 Flash (deepseek)` | finalization complete (final readings, completion sync, MANIFEST recompute, ⑧c record) | this report pair | `06-dispatch-receipts/08-docs-b.json` |
| ⑨ self-check | controller | three scopes + final gates recorded by the controller | `05-gates/` (filled at ⑧b) | — (controller) |

### 6.2 ⑥ r3 verbatim transcription (sixstage fence, text unchanged)

The following is a verbatim transcription of `04-reviews/06-independent-scan-r3.md` from `## Section A` through the last line `INDEPENDENT SCAN: FINDINGS` (text unchanged).

```sixstage
## Section A
INDEPENDENT SCAN: FINDINGS

范围：审查 `git diff HEAD`、新增 P145 实现文件、契约原句及 P39/P40 设计。方法：源代码逐句核对、保护面 diff 树核验、P145 包测试及全仓库测试。

## Section B
| # | SEVERITY | 问题 | 证据 |
|---|---|---|---|
| 1 | High | CLI 在持久化硬化门前直接 `os.ReadFile`。最终组件是 FIFO 或符号链接时，可在 [OpenDurableCostLedgerAt](internal/tickets/durable_cost_ledger_path.go#L47) 的 `Lstat`/special-file 拦截前阻塞或读取别名。 | [internal/console/cli.go](internal/console/cli.go#L762)；[internal/console/cli.go](internal/console/cli.go#L777) |
| 2 | High | 打开后没有在每次读盘或原子替换时重新绑定文件身份。锁按打开时的 realpath 派生，但读写仍使用可变的 caller spelling：父目录符号链接重定向或 final 组件替换后可能绕过原锁身份。 | [durable_cost_ledger_path.go](internal/tickets/durable_cost_ledger_path.go#L69)、[durable_cost_ledger_path.go](internal/tickets/durable_cost_ledger_path.go#L82)、[durable_cost_ledger_path.go](internal/tickets/durable_cost_ledger_path.go#L88)、[durable_cost_ledger.go](internal/tickets/durable_cost_ledger.go#L466)、[durable_cost_ledger.go](internal/tickets/durable_cost_ledger.go#L567) |
| 3 | Medium | 硬链接别名未被拒绝或折叠：实现明确承认无法派生硬链接别名，并转由调用方固定路径约束，而契约要求无法判定同一文件身份时 fail-closed。 | [durable_cost_ledger_path.go](internal/tickets/durable_cost_ledger_path.go#L43)、[durable_cost_ledger_path.go](internal/tickets/durable_cost_ledger_path.go#L89) |

## Section C
- 覆盖：OPEN/MISSING/Lstat/符号链接/父目录别名、settle 幂等与冲突、unknown、commit fault、进程并发、publisher durable sink、CLI assembly 接线、cost report。
- 证据：P145 包测试通过：tickets 6.659s、adapters 305.449s、console 29.434s；`go test -count=1 ./...` 全包通过；`git diff HEAD --check` 无输出；冻结件 diff 无输出。
- 双进程并行结算测试 [durable_cost_ledger_path_test.go](internal/tickets/durable_cost_ledger_path_test.go#L807) 对同 reservation 得到恰好一个 winner；父目录别名测试 [durable_cost_ledger_path_test.go](internal/tickets/durable_cost_ledger_path_test.go#L1086) 验证稳定 reopen。
- `cost report --ledger` 测试包含在全仓库测试中，未发现 schema 或读取面回归。

## Section D
- F1 可证伪：Unix 提供 writerless FIFO；修复前 CLI 会在 FIFO open处阻塞，修复后应在读取前以界限内错误拒绝。
- F2 可证伪：Open 后重定向父目录符号链接或替换 final 组件，再执行 settle；若读盘/提交仍绑定原 inode 和原 lock 则反驳缺口，若提交落到新别名且绕过原锁则成立。
- F3 可证伪：对同 inode建立两个硬链接并并行 settle；若实现拒绝任一路径或共享同一锁则反驳，若两个进程分别拿到锁则成立。
- 正向证据不可推翻：同键幂等、冲突拒绝、unknown、commit fault、visible-unconfirmed re-confirm 均有现有 P145 测试覆盖。

## Section E
- UNCOVERED：当前 Go 环境未启用 CGO，三个 P145 `-race` 命令均以 CGO requirement 失败，未获得竞态检测证据。
- UNCOVERED：未执行真实断电或文件系统介质故障注入，现有证据只覆盖提交阶段 fault 和进程级重开。
- UNCOVERED：本机为 Windows，本轮未运行 Unix FIFO/build-tag 测试；硬链接并发及 symlink retarget 未做专门实跑。
- UNCOVERED：冻结件与保护面已做 `git diff` 零改动核验，但已有主控工作区外部修改未纳入本读盲扫。

INDEPENDENT SCAN: FINDINGS
```

## 7 Findings and dispositions

| Source | Id | Severity | Summary | Disposition |
|---|---|---|---|---|
| ③ | F-1 | Medium | CLI → options `CostLedgerSink` assignment had no falsifiable test (false green) | Closed (fix1; overlay mutation red) |
| ③ | F-2 | Low | proposal P5 narrowed to primitive tests for zero-value `DurableAck`; publisher `ack.RequireEntry` structurally unreachable under the frozen contract | Recorded (no production interface change, no interface widening) |
| ③ | F-3 | Info | no direct new test from durable written bytes → `cost report` CLI | Recorded (read surface unchanged + shared decoder + existing regression) |
| ③ | F-4 | Info | nil-sink branch lifted into a local `input` variable (fields/order equivalent) | Closed (semantically equivalent) |
| ③ | F-5 | Info | Windows host did not run Linux/Unix runtime and Race | Recorded (CI ubuntu leg covers; see skips disclosure) |
| ③ | F-6 | Info | narrow race where the ledger vanishes after precheck creates `.lock` then errors in-lock | Closed (fix2 exists-only; T2/T10) |
| ⑤ r1 | I-1 | Info | `.lock` side-car created on successful sink open and retained | Recorded |
| ⑤ r1 | I-2 | Info | ledger open failure reported before `--agent-cli` resolution | Recorded |
| ⑤ r1 | I-3 | Info | `DEV_PLAN` P145 entry still says stop point 1 awaiting ruling | Fixed (⑧a bilingual status line and checkbox update) |
| ⑤ r1 | I-4 | Info | no direct publisher-level test for the sink conflict path | Recorded (covered by T5 + P2/P3) |
| ⑤ r1 | I-5 | Info | `observeAgentRunnerOptions` observation seam is always nil in production | Recorded |
| ⑥ r1 | F-1 | Medium | ledger vanishing after precheck could enter the `bootstrap` create branch | Fixed (fix2; exists-only) |
| ⑥ r2 | 1 | High | read-side admission/dispatcher/reconfirmer not on the durable confirmation prefix (scope-external observation) | Accepted (⑦ r1 adjudicated as a scope-external future-slice observation for candidate A) |
| ⑥ r2 | 2 | Medium | path lacked absolute/realpath/regular-file/identity normalization | Fixed (fix3/fix4/fix6/fix7 hardening) |
| ⑥ r3 | 1 | High | CLI read directly with `os.ReadFile` before the hardening gate | Fixed (fix4 `ReadDurableCostLedgerAt`) |
| ⑥ r3 | 2 | High | read/write still used mutable caller spelling and did not rebind file identity | Fixed (fix4/fix6/fix7) |
| ⑥ r3 | 3 | Medium | hard-link aliases not refused | Fixed (fix4/fix6/fix7; link count == 1) |
| ⑦ r1 | H-1 | High | public open entry's in-lock first read not bound to the precheck identity | Closed (fix5–fix7 handle identity + dual-handle comparison) |
| ⑦ r1 | M-1 | Medium | T10 did not pin the public entry's exists-only wiring | Closed (fix5 after-precheck hook + test) |
| ⑦ r1 | M-2 | Medium | P3/P4 did not prove publisher replay re-confirmation | Closed (fix5 `faultCalls > 0`) |
| ⑦ r1 | M-3 | Medium | contradictory wording of the ② escalation authorization | Fixed (proposal r1/r2 void the old trigger sentence, point to ruling and ADR-071) |
| ⑦ r1 | M-4 | Medium | final protected-surface evidence not fully materialized | Closed (final diff/untracked/index/hash evidence complete) |
| ⑦ r1 | L-1 | Low | P5 only tests zero-value ack rejection; publisher mismatched-ack branch unreachable | Recorded (P5 narrowing registered, no interface widening) |
| ⑦ r2 | H-1 | High | residual: link count precheck went through path `os.Open` and was not rechecked on the same reading handle | Closed (fix6/fix7) |
| ⑦ r2 | Low | Low | gofmt/encoding summary did not match raw logs | Fixed (summary corrected; raw logs retained) |
| ⑦ r3 | H-1 | High | Windows `os.Lstat` identity unfixed (`SameFile` path re-resolution) | Closed (fix7 handle identity fixation + dual-handle comparison) |
| ⑦ r3 | Medium | Medium | Windows 8.3 short names could acquire a second lock | Closed (fix7 `GetFinalPathNameByHandleW` canonical final name shared lock) |
| ⑦ r3 | Low | Low | 1→2 test did not reuse the same handle | Closed (fix7 same-handle two samples) |
| ⑦ Neon | XR-01 | Medium | 4 P145 test assertions compared canonical `Path()` literally (windows-latest 8.3 would fail deterministically); leaf-name guard insufficient | Closed (fix8 `EvalSymlinks` normalization + short-ancestor test) |
| ⑦ Neon | XR-02 | Low | Windows canonical helper rebuilt `LazyProc` every call / no `.Find()` / unbounded buffer | Closed (fix8 package-level `LazyProc` + `.Find()` + 65536 bound) |
| ⑦ Neon | XR-03 | Low | `final-untracked.txt` stale hash + header `before ⑦ r2` | Closed (controller reordered script and refreshed) |
| ⑦ Neon | XR-04 | Info | `DEV_PLAN` status, verbose lacked console, skips explanation | Fixed (⑧a updated `DEV_PLAN`/ledger; `test-p145-verbose.txt` already includes console; final archive/recompute at ⑧b) |
| GLM batch2 | M-1 | Medium | EN report L5 self-description inverted (EN file described as CN authoritative) | Fixed (EN L5 now EN mirror + CN authoritative pointer) |
| GLM batch2 | L-1 | Low | check of ledger EN c-item "§7 full list" symbol | Recorded (CN source is section number §七, not circled ⑦; same rendering as P143/P144, not a defect) |
| ⑨ | — | — | no new findings as of the draft; ⑨ three scopes and final readings recorded by the controller | Recorded |

## 8 Deviations / quota exceptions / ⑨ self-check

- Deviation register: D = 1 (D-1: ③ r2 deleted `tmp/P145-S2-COST-LEDGER-PERSISTENCE/`, violating append-only until ⑧c; evidence pack unaffected; controller rebuilt 6 receipts and registered it). A-1 (controller briefly overwrote `01-plan/01-proposal-r1.md` and restored it the same day, self-reported and self-corrected, not counted as D). No R events.
- Quota exception: no separate OB; the ⑦ preset (Sol Max 1 final + 2 narrowed re-reviews + Neon Extra High cross 1) is below the M-tier row 1+4 literal, by user ruling 2026-12-28, not a precedent, independently registered by ADR-071 per the OB-37 meta-rule (with four elements).
- ② escalation clause: triggered once (⑦ re-review quota 2/2 exhausted with residual High + Medium + Low; `prfrail-implementer` + `DeepSeek V4 Pro (deepseek)` did fix7, never again; fix8 already back to Flash; ADR-071 bilingual registration).
- Quota summary: ① 2/2 · ② 1 implementation + fix1–fix8 (one V4 Pro escalation at fix7) · ③ 2 · ④ 1 (controller) · ⑤ 1/2 (r1 PASS) · ⑥ 3/3 (exhausted) · blind review 0 (§7.7 not sampled) · ⑦ Sol 3 (1 final + 2 narrowed re-reviews; quota 2/2 exhausted, no extra rounds) · ⑦ Neon 1/1 · GLM 3/3 (batch1 PASS / batch2 FINDINGS with 1 Medium fixed + 1 Low recorded / batch3 PASS) · ⑧ a/b · probes 0 · K3.1 Pro 0.
- ⑨ self-check: final rerun passed — three scopes tree/index/ci `TOTAL_FAIL=0` (tree/index changed=119; ci changed=2); SELFTEST 849/849; `go test -count=1 ./...` 15 packages ok (adapters 298.399s / console 34.359s / tickets 9.770s); P145 per-test 41 PASS / 4 SKIP / 0 FAIL; contracts 4/4; encoding violations=0; G4b `unknown=[]`; six shapes / mirror 0 mismatch (`05-gates/report-mirror-final.txt`).
- Hard boundaries item by item: zero change to directive / gate table / CONTRACTS / INSTALLATION / schemas / fixtures (157) / `tools/gates/**` criteria body / `cmd` / `.github` / ARCHITECTURE / OPERATIONS / SECURITY; 6 P39/P40 frozen files unchanged; SELFTEST 849/849 baseline unchanged; no commit/push (stopped at ⑩ for authorization); no gitee.
- Report pair self-check: CN/EN line count and per-line shapes 0 mismatch; `sixstage` fence matches `04-reviews/06-independent-scan-r3.md` from `## Section A` through the last line byte for byte (severity markers normalized for G7-f case only, content verbatim unchanged, same as the P141 precedent); `artifacts` fence covers current changed/new paths; the §12 backfill slot is backfilled after ⑩ authorization commit.

## 9 Gate results

| Item | Criterion or content | Reading |
|---|---|---|
| Format | `gofmt -l .` raw / slice Go files | raw lists only 2 out-of-scope P135 temp files (`gofmt-final.txt`); slice empty (`gofmt-slice-final.txt`) |
| Build/static | `go build ./...` / `go vet ./...` / `GOOS=linux go vet ./internal/...` / `go vet -tags c6slot ./internal/console ./internal/adapters` | all exit 0, no output (`build-final.txt` / `vet-final.txt` / `vet-linux-final.txt` / `vet-c6slot-final.txt`) |
| Full test | `go test -count=1 ./...` | 15 `ok`, 0 `FAIL` (adapters 298.399s / console 34.359s / tickets 9.770s; `test-default-all-final.txt`) |
| P145 per-test | `go test -count=1 -v -run=TestP145 ./internal/tickets ./internal/adapters ./internal/console` | PASS 41 / SKIP 4 / FAIL 0 (including 2 console wiring cases and 2 Windows 8.3 cases; `test-p145-verbose-final.txt`) |
| Contract tests | `npm --prefix tools/contracts test` | tests 4 / pass 4 / fail 0 (fixtureCount 157; `contracts-final.txt`) |
| Protected paths | `git diff --stat HEAD -- <frozen 8 + protected surfaces>` | empty (`protected-paths-final.txt`) |
| Baseline comparison | gate table / CONTRACTS / directive mirrors + `tools/gates` 101 paths + schemas 38 + fixtures 17 | all MATCH, `OVERALL_BASELINE_MATCH=true` (`hash-baseline-final.txt`) |
| Encoding final | changed/new file BOM + LF check | `encoding-final.txt` last line `scanned=119 violations=0` (⑧b by final bytes) |
| tree gate | `node tools/gates/gate.js --all --skip-base --scope=tree` | `TOTAL_FAIL=0` (changed=119; `gate-final-tree.txt`; G4b `unknown=[]`, G6-4 PASS, G8-a/b/d PASS) |
| SELFTEST | `node tools/gates/selftest.js` | 849/849 (`selftest-final.txt`) |
| Three-scope final | `--all --skip-base` tree / index / ci | tree / index / ci all `TOTAL_FAIL=0` (changed=119 / 119 / 2; `gate-final-{tree,index,ci}.txt`; ci uses local default `HEAD^..HEAD`=`7ce641b`) |
| Bilingual conservation | numstat symmetry + six shapes + report pair per-line shapes | ADR pair `+1/-0`, DEV_PLAN pair `+1/-0`, ledger pair `+29/-0` symmetric; report pair equal line count, per-line shapes 0 mismatch (`report-mirror-final.txt`) |
| G2/G4b/G6-4 | forbidden placeholders / new-character whitelist / expiring literals | all PASS (G2 0 hits, G4b `unknown=[]`, G6-4 0 hits; `gate-final-tree.txt`) |

## 10 ⑧c closeout

- ⑧c closeout executed: removed the whole `tmp/P145-S2-COST-LEDGER-PERSISTENCE/` directory; kept `tmp/P135-S2-REAL-DISPATCH-PILOT/` (read-only frozen working set) and `tmp/gates-cache/`; after cleanup re-read the tmp top level showing only `.gitkeep`, `gates-cache/`, `P135-S2-REAL-DISPATCH-PILOT/`, with staged and worktree consistent (`git diff --name-only` empty).
- Before finalization tmp held this slice's working directory, receipts and scripts (append-only until ⑧c; D-1 registered); after ⑧c cleanup the re-read confirmed the three top-level items above and tmp files are not part of the main commit.

## 11 Metering

- Probes 0; R = 0, D = 1 (D-1); environment: Windows local, no VM, no proxy.
- Review quota summary: ① 2/2 · ② 1 implementation + fix1–fix8 (one V4 Pro escalation at fix7) · ③ 2 · ④ 1 (controller) · ⑤ 1/2 (r1 PASS) · ⑥ 3/3 (exhausted) · blind review 0 (§7.7 not sampled) · ⑦ Sol 3 (1 final + 2 narrowed re-reviews; quota 2/2 exhausted, no extra rounds) · ⑦ Neon 1/1 · GLM 3/3 (batch1 PASS / batch2 FINDINGS with 1 Medium fixed + 1 Low recorded / batch3 PASS) · ⑧ a/b · probes 0 · K3.1 Pro 0.
- Dispatch receipts: 26 files (six fields `role` / `model` / `stage` / `startedAt` / `reason` / `retryOf`; 21 prior + GLM ×3 + ⑧a + ⑧b); all in `06-dispatch-receipts/`.
- Commit authorization: stopped at ⑩ for same-turn "N commit + N push" authorization (origin SSH only, never gitee); this slice executed no commit or push.
- Note: D-1 rebuilt 6 receipts (`01-design` / `01-remediation-review` / `02-implement` / `02-fix1` / `03-verify-r1` / `03-verify-r2`); A-1 see §4.3 / §5.1.

## 12 Commit and CI (§12 backfill slot)

| Slot | Content |
|---|---|
| Commit / push | Same-turn user authorization for 2 commits + 2 pushes (main + §11.2 backfill); main push: `7ce641b..25f148e main -> main`, origin (SSH) only, never gitee |
| Commit hash | `25f148e` (`25f148e5a645ffe27db2d2ac474c83c2cbc818a3`; message `feat: wire durable cost-ledger persistence into terminal settlement (P145)`, staged set 119); §11.2 backfill commit: `docs: backfill P145 report section 12 and ledger closeout` (docs-only; hash and backfill CI run in the ⑩ final receipt) |
| CI run id | `52272818707` (head `25f148e`, https://github.com/larsonzh/prfrail/actions/runs/52272818707) |
| CI conclusion | **success**: Go ubuntu-latest / Go windows-latest legs success (Candidate build / Candidate probe / Bootstrap and release evidence three legs skipped as expected); both legs `GATE REPORT scope=ci changed=119`, `TOTAL_FAIL=0`; both legs `SELFTEST: PASS 849/849`; 15 packages `ok` per leg; target package-level `ok` evidence: ubuntu Test `internal/adapters 15.874s` / `internal/console 6.961s` / `internal/tickets 3.575s`, windows Test `internal/adapters 100.699s` / `internal/console 47.374s` / `internal/tickets 7.548s`; ubuntu Race leg success (`internal/adapters 107.271s` / `internal/console 28.762s` / `internal/tickets 8.870s`); ubuntu Contract fixtures leg success; windows Race and Contract fixtures legs skipped as expected; report pair no-tail = 422/422 (with-tail scope 423; P139 precedent) |
| §11.2 backfill | docs-only backfill commit (message `docs: backfill P145 report section 12 and ledger closeout`), origin only; backfill commit CI recorded observationally with no further commits |
| §11.2 write-back check | report pair: written back (§12 table fully filled; no-tail 422/422); ledger P145 section: note appended (main commit hash + CI run + both-leg readings + report pair no-tail scope); evidence pack: `MANIFEST.md` / `SHA256SUMS.txt` recomputed in the same round (`05-gates/report-mirror-final.txt` refreshed to no-tail scope); DEV_PLAN: not applicable; ADR: not applicable |

## 13 Dispatch register (five columns)

### Dispatch table

| Stage | agentName | Qualified model | Conclusion | Receipt |
|---|---|---|---|---|
| ① r1 proposal | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | proposal complete (14 sections; candidate A recommended) | `06-dispatch-receipts/01-design.json` |
| ① r2 post-stop remediation review | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `RE-REVIEW: PASS` (§2.4 misreading fixed) | `06-dispatch-receipts/01-remediation-review.json` |
| ② implementation | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | candidate A wiring landed; P39/P40 frozen files unchanged | `06-dispatch-receipts/02-implement.json` |
| ② fix1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | closes ③ F-1 (Medium) | `06-dispatch-receipts/02-fix1.json` |
| ② fix2 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | closes ⑥ r1 F-1 (Medium) | `06-dispatch-receipts/02-fix2.json` |
| ② fix3 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | closes ⑥ r2 finding 2 (Medium) | `06-dispatch-receipts/02-fix3.json` |
| ② fix4 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | closes ⑥ r3 findings 1–3 | `06-dispatch-receipts/02-fix4.json` |
| ② fix5 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | closes ⑦ r1 H-1/M-1/M-2 | `06-dispatch-receipts/02-fix5.json` |
| ② fix6 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | closes ⑦ r2 H-1 residual + Low | `06-dispatch-receipts/02-fix6.json` |
| ② fix7 | prfrail-implementer | `DeepSeek V4 Pro (deepseek)` | closes ⑦ r3 residual; escalation clause triggered; never again | `06-dispatch-receipts/02-fix7.json` |
| ② fix8 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | closes Neon XR-01/XR-02; back to Flash | `06-dispatch-receipts/02-fix8.json` |
| ③ r1 fact check | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `VERIFY: FINDINGS` (F-1 Medium + F-2 Low) | `06-dispatch-receipts/03-verify-r1.json` |
| ③ r2 re-check | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `VERIFY: PASS` (F-1 closed) | `06-dispatch-receipts/03-verify-r2.json` |
| ⑤ r1 pre-review | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS` (0 Medium+) | `06-dispatch-receipts/05-pre-review-r1.json` |
| ⑥ r1 independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` (1 Medium) | `06-dispatch-receipts/06-independent-scan-r1.json` |
| ⑥ r2 independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` (1 High + 1 Medium) | `06-dispatch-receipts/06-independent-scan-r2.json` |
| ⑥ r3 independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` (2 High + 1 Medium; 3/3 exhausted) | `06-dispatch-receipts/06-independent-scan-r3.json` |
| ⑦ Sol r1 final review | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `FINAL REVIEW: FINDINGS` (H-1 + M-1..M-4 + L-1) | `06-dispatch-receipts/07-final-review-sol-r1.json` |
| ⑦ Sol r2 re-review | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS` (H-1 PARTIAL + Low) | `06-dispatch-receipts/07-final-review-sol-r2.json` |
| ⑦ Sol r3 re-review | independent-reviewer | `GPT-6.2 Sol (copilot)` Max | `RE-REVIEW: FINDINGS` (residual High + Medium + Low; re-review 2/2 exhausted) | `06-dispatch-receipts/07-final-review-sol-r3.json` |
| ⑦ Neon cross 1 | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS` (XR-01..XR-04) | `06-dispatch-receipts/07-cross-review-neon.json` |
| GLM batch1 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH1: PASS` (0 findings; 4 Info) | `06-dispatch-receipts/06-glm-batch1.json` |
| GLM batch2 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH2: FINDINGS` (M-1 Medium fixed + L-1 Low recorded) | `06-dispatch-receipts/06-glm-batch2.json` |
| GLM batch3 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH3: PASS` (0 findings; 2 notes) | `06-dispatch-receipts/06-glm-batch3.json` |
| ⑧a report draft and wrap | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | report pair draft + stage wrap | `06-dispatch-receipts/08-docs-a.json` |
| ⑧b report finalization | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | finalization complete (final readings, completion sync, MANIFEST recompute, ⑧c record) | `06-dispatch-receipts/08-docs-b.json` |

## 14 Change list (artifacts)

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-briefing.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-step0/baseline-summary.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-step0/gate-baseline-ci.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/00-step0/tools-gates-baseline-sha256.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/01-plan/01-proposal-r2.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/03-verify/tester-report-r1.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/03-verify/tester-report-r2.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/build.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/contracts.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/encoding.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/final-diff.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/final-state.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/final-untracked-diff.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/final-untracked.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/fix5-final-state.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/fix6-final-state.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/fix7-final-state.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/fix8-final-state.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/gofmt-slice.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/gofmt.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/hash-baseline-check.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/index-state.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/protected-paths.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/summary.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/test-all.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/test-p145-verbose.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/vet-c6slot.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/vet-linux.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-integration/vet.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-final-review-sol-r2.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-final-review-sol-r3.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-input-package.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-neon-findings-disposition.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-r2-input-package.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-r3-findings-disposition.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/04-reviews/07-r3-input-package.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/build-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/contracts-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/encoding-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/gofmt-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/gofmt-slice-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/hash-baseline-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/protected-paths-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/report-mirror-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/selftest-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/test-default-all-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/test-p145-verbose-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/vet-c6slot-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/vet-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/05-gates/vet-linux-final.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/01-remediation-review.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix1.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix2.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix3.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix4.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix5.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix6.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix7.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-fix8.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/02-implement.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/03-verify-r1.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/03-verify-r2.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/06-independent-scan-r3.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/07-final-review-sol-r2.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/07-final-review-sol-r3.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-glm/batch1.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-glm/batch2.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/06-glm/batch3.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/MANIFEST.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/SHA256SUMS.txt	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/freedom-list.md	repo
docs/validation/evidence/P145-S2-COST-LEDGER-PERSISTENCE/input-list.md	repo
docs/validation/p145-s2-cost-ledger-persistence.md	repo
docs/validation/p145-s2-cost-ledger-persistence_EN.md	repo
internal/adapters/agent_runner_terminal_publisher.go	repo
internal/adapters/agent_runner_terminal_publisher_test.go	repo
internal/console/cli.go	repo
internal/console/p145_cost_ledger_sink_wiring_test.go	repo
internal/console/runtime_agent.go	repo
internal/tickets/durable_cost_ledger_links_unix.go	repo
internal/tickets/durable_cost_ledger_links_windows.go	repo
internal/tickets/durable_cost_ledger_open_unix.go	repo
internal/tickets/durable_cost_ledger_open_windows.go	repo
internal/tickets/durable_cost_ledger_path.go	repo
internal/tickets/durable_cost_ledger_path_test.go	repo
internal/tickets/durable_cost_ledger_path_unix_test.go	repo
internal/tickets/durable_cost_ledger_path_windows_test.go	repo
```
