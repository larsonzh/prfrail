# P141 Report: S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING (L/T record-class granularity resolver wiring · implementation · high risk · stopped at ⑩ pending authorization)

- Slice: `S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING` (P141; source = ledger P140 section P141 wiring-candidate registration (delivered 2026-12-26) + v118 snapshot §4/§6 "next item = awaiting user naming" + user naming on 2026-12-26) · tier `[SLICE]` · implementation · scale M-L · high risk (touches the production replay-store write path / publication-durability gates / no-replace concurrency semantics; ⑦ deep-water round)
- Date: 2026-12-26 · main controller = `DeepSeek V4.1 Flash (deepseek)` Max one tier throughout · ⑧ carrier = `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)`
- Baseline: HEAD = origin/main = `fd66f08` · directive v1.99 (not bumped) · SELFTEST 849/849 · step-0 three scopes `TOTAL_FAIL=0` (index 0 / tree 0 / ci 4)
- Role chain: ① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 read (1+1 with 1 left) · ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` mandatory (②a + ②b + fix1–fix5, 7 dispatches; upgrade clause not triggered) · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 2 times (a1 / a2) · ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 2 times (1+1 exhausted) · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` 3 times (3/3 exhausted) · blind `independent-reviewer` + `GPT-5.3-Codex (copilot)` regular tier 1 time (counted separately +1) · ⑦ main `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max depth tier 5 reads (high-risk 1+4 exhausted) · ⑦ cross `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 time · ⑧ dispatched (a / b): `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · GLM batch auxiliary `deep-reasoner` + `GLM-5.3-Flash (glm)` batch1 / batch2 / batch3 all dispatched · probes 0
- Boundaries: coupling contract amendment (CN/EN each `+2/-2`) + `internal/adapters/**` five-value enumeration and independent gate wiring + three c6slot evidence entries + B7 re-pin; zero directive (v1.99) / gate table / schemas / fixtures (157) / `tools/gates/**` criteria-body / P134 / P139 / P140 frozen artifact change; no S-G1 / S-G8 unlock claim, no Windows platform-tier upgrade claim, no identity/closure proven claim; P135 elevated leg stays blocked; stopped at ⑩ pending authorization, not committed (origin SSH only, never gitee)

> Global caliber note: every conclusion in this report is a fact record or a user-ruling transcription; line anchors are locator hints only, disk text prevails; ⑧a/⑧b report pair finalized, ⑨ readings are the actual final re-verification log readings, with no unexecuted result written; no gate-unlock or platform-tier upgrade claim.

## 1 Conclusion summary

| Item | Conclusion |
|---|---|
| Slice nature | implementation (`[SLICE]`); M-L high risk; five-value closed set + compatibility layer C1 + four independent publication gates + three c6slot evidence entries + B7 re-pin; protocol-first coupling contract amendment (CN/EN each `+2/-2`) landed and passed Gate A1 independent review; production write-path wiring passed the Gate A2 full chain |
| Stop point 1 | real user ruling of 2026-12-26, a–e all adopted: enumeration form A (five-value split) + compatibility layer C1; §3 gate remapping table and publisher three-gate order (TerminalIntent original string → TerminalClosure new string → R/C original string); two new closure refusal strings accepted and pinned verbatim; §4 three evidence entries + P139 reference only; coupling contract amendment form A (in-slice protocol-first + Gate A1/A2 staged sub-gates); §6 pin matrix + §9 quota mapping; ADR-067 registered |
| Contract amendment | CN/EN each `+2/-2` symmetric; final SHA256 CN `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d`, EN `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`; ②a initial CN `157e0337…` / EN `c12d31f5…`; H-1 final wording correction closed; P140 five-name closed-set sentence / R2 fallback sentence / Annex C conserved verbatim |
| Implementation wiring | five-value closed set (`request-completion` / `launch-intent` / `launch-identity` / `terminal-intent` / `terminal-closure`) + compatibility layer C1; four independent publication gates; resolver exact triple matching + counterexample-first + no cross-class extrapolation; publisher three gates and no-unclosable-settlement invariant granularity remap; three c6slot entries (P134 + P139); B7 two re-pins and new pin arms; `internal/adapters/**` wiring paths 21 + `internal/console` test 2 files + new tests 3 files |
| Behaviour conservation | default Windows five classes always `unproven`, four publication-point refusal strings verbatim unchanged, zero spawn; c6slot only R/C + `launch-intent` + `terminal-intent` proven (only `(windows, "")` premise P + prebuild success), `launch-identity` / `terminal-closure` always `unproven` with no linkage; Unix five classes `proven` conserved; P135 elevated leg stays blocked; no S-G1 / S-G8 unlock claim, no platform-tier upgrade claim |
| Review chain | ③ a1 `TEST: PASS WITH FINDINGS`→`TEST: DONE` (1 Low) · ⑤ a1 `PRE-REVIEW: PASS WITH FIXES` · ⑥ a1 `INDEPENDENT SCAN: FINDINGS` (same-type Low) · Gate A1 passed · ②b wiring (adapters wiring paths 21) · ③ a2 `TEST: PASS WITH FINDINGS`→`TEST: DONE` (2 Low + 1 Info) · ⑤ a2 `PRE-REVIEW: PASS WITH FIXES` · ⑥ a2 r2 `INDEPENDENT SCAN: PASS` · ⑥ a2 r3 `INDEPENDENT SCAN: FINDINGS` (encoding Low only) · blind `BLIND REVIEW: PASS` · ⑦ Sol r1 `FINAL REVIEW: FINDINGS` (High 1 / Medium 2 / Low 3) → r2 (H-1/M-2/L closed, M-1 OPEN) → r3 (M-1 OPEN) → r4 `FINAL REVIEW: PASS` → r5 (N-1/N-2/N-3 CLOSED; R5-1 receipt CRLF only; no code Medium+; 1+4 exhausted) · Neon `CROSS-REVIEW: FINDINGS` (Medium 2 / Low 1 / Info 2) · ② fix1–fix5 remediation · GLM batch1 FINDINGS (input filename typo only) · GLM batch2 all PASS (its own receipt CRLF normalized) · GLM batch3 all PASS (0 FAIL; 3 Info) |
| Gates | step-0 three scopes `TOTAL_FAIL=0` (index 0 / tree 0 / ci 4) and `SELFTEST: PASS 849/849` baseline measured; ⑨ full re-verification passed: `gofmt` / `go build ./...` / `go vet ./...` / `GOOS=linux go vet ./...` exit 0, default and c6slot all packages `ok` (15 packages `ok`, 6 `[no test files]`), npm contracts 4/4, `SELFTEST 849/849`, tree / index / ci three scopes `TOTAL_FAIL=0`, `G4b unknown=[]`, encoding scan 0 violations; logs `05-gates/` |
| Closeout | ⑧a/⑧b report pair finalized, ledger P141 status and completion record and DEV_PLAN P1.9 `[x]` synced; ⑨ full re-verification all green, GLM batch3 all PASS, ⑧c closeout executed; stopped at ⑩ reporting the authorization request, not committed (origin SSH only, never gitee) |
| Metering | probes 0; R = 0, D = 0; no quota exception; ① 1/2 · ② 7 dispatches (②a + ②b + fix1–fix5; upgrade clause not triggered) · ③ 2 · ⑤ 2/2 · ⑥ 3/3 · blind 1 (counted separately +1) · ⑦ Sol 5/5 (1+4 exhausted) · ⑦ Neon 1/1 · GLM batch1 / batch2 / batch3 all dispatched · ⑧ dispatched (a / b) |

## 2 Stop point 1 ruling (user, 2026-12-26)

- Nature: real user ruling; transcript `docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-stop1/02-stop1-ruling.md`.
- a adopted: enumeration form A (five-value split) + compatibility layer C1; narrowed legacy field semantics must be explicitly rewritten in comments (name matches reality); two aggregate-accessor assertions in `c6_lt_active` changed mechanically (not frozen); if remediation touches the P136/P139 frozen rigs ⇒ stop-report and rework.
- b adopted: §3 gate remapping table and publisher three-gate order (TerminalIntent original string → TerminalClosure new string → R/C original string); accepts the two new closure refusal strings (`"terminal publication requires proven terminal closure publication durability"` / `"terminal recovery requires proven terminal closure publication durability"`); observable publisher change, fail-closed direction, default build and Unix zero change; new strings must be pinned verbatim by tests; EN amendment 2 anchor corrected to the on-disk text = `"postflight acceptance is out of scope for this protocol."` (after the EN `:257` paragraph-final period, before the `:259` "Chain terminal routing (A4)" paragraph), the "previous paragraph final" typo corrected as well; ③ verifies the four CN/EN insert points anchor by anchor before ②a lands.
- c adopted: §4 three evidence entries (`request-completion` + `launch-intent` + `terminal-intent`) + P139 evidence bundle reference only (bundle unchanged); P134 comment needle kept verbatim; `TestP134` `len==1→3` is an expected re-pin.
- d adopted: coupling contract amendment form A (in-slice protocol-first + §7 staged sub-gates: ②a contract landing → Gate A1 (③+⑤r1+⑥r1 reviewing only the contract diff; passes only when all three reviews have no unclosed Medium+) → ②b wiring → Gate A2 full chain) + §8 amendment draft (including b's EN anchor fix); ADR-067 registers this slice inception + stop point 1 ruling (mandatory).
- e adopted: §6 pin-test matrix + §9 review-chain quota mapping; `TestP136` re-pin must be precise (in this file the two intent values assert only other-premise and linux unproven; windows "" stays in the c6slot positive test; identity/closure keep always-unproven arms).
- Execution requirements: ruling transcript landed at `docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-stop1/02-stop1-ruling.md`; after the ruling ②a→Gate A1→②b→Gate A2→⑨→⑩ unattended (any Gate A1 review reporting uncleared Medium+ ⇒ stop-report without wiring); stops at ⑩ reporting the same-turn "N commit + N push" authorization (origin SSH only, never gitee); P135 elevated leg stays blocked, §7.5 ledger maintained; no automatic reply constitutes a ruling.
- Registration: ADR-067 landed in `docs/ADR_REGISTER{,_EN}.md` (ADR max 66→67; includes this slice inception, the stop-point-1 ruling a–e, hard boundaries, and the ② temporary-upgrade clause not triggered as of this round).

## 3 Change summary

### 3.1 Contract pair `docs/CONTRACTS{,_EN}.md`

| File | Pre SHA256 (post-P140) | ②a initial SHA256 | Final SHA256 (post-H-1) | numstat |
|---|---|---|---|---|
| `docs/CONTRACTS.md` | `0ae2baea5e58bedc8e88344947d65ef5508b57dd06769a9402156a8e2762b6ea` | `157e03372671602acfa3b68e8361b6ff68bebd9c5c19d8ebb7c5fe070ce263d1` | `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` | `+2 / -2` |
| `docs/CONTRACTS_EN.md` | `2e4f6ac2205f3f510a23470c76895b7bfe61b8d361b3e78be29d6215c8c424ad` | `c12d31f5c41e4ddba303088be57f157ff929630013eea2696e4fd1f5ca43892f` | `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d` | `+2 / -2` |

- Mirror anchors: CN `:257` (launch receipt paragraph tail append) and `:263` (terminal publication paragraph tail append); EN `:251` and `:257`; EN anchor sentence `postflight acceptance is out of scope for this protocol.`; line anchors are locator hints only, disk text prevails.
- Revision 1 (launch side, CN `:257` / EN `:251`): takes effect per record class: `launch-intent` proven lifts only that record class's pre-write refusal and may publish and allow spawn; `launch-identity` is gated independently and keeps refusing until its own evidence covers it, not linked to launch-intent proven, no claim that identity is proven; the post-spawn identity-publication failure path keeps the existing reclaim discipline (stop and reclaim, no intent republish, no blind relaunch), and the unproven-identity gap is recorded truthfully.
- Revision 2 (terminal side, CN `:263` / EN `:257`, final wording after H-1): takes effect per record class: `terminal-intent` proven lifts only that record class's pre-write refusal; `terminal-closure` is gated independently and keeps refusing until its own evidence covers it; the three `AgentRunnerTerminalPublisher` gates (pre-settlement, complete-chain write-free replay, incomplete-chain recovery) and the invariant that no settlement that cannot be closed may be recorded are judged per record class by its own tier: a new terminal publication requires `terminal-intent`, `terminal-closure` and the R/C (C) record class all `proven` before settlement, and any unproven class executes its corresponding refusal; incomplete-chain recovery requires both `terminal-intent` and `terminal-closure` `proven` before settlement and additionally requires the R/C record class `proven` only when C has not yet been published (when C exists and binds the intent, an unproven R/C class still allows that recovery to settle once and publish the closure, but the `terminal-closure` gate may not be skipped); a complete chain may call the (idempotent) settlement only when both terminal classes and R/C are `proven`, and with any class unproven it is replayed write-free without settlement; a proven terminal-intent lifts neither the terminal-closure refusal nor any settlement of a terminal that cannot be closed.
- H-1 final wording correction: ⑦ Sol r1 H-1 (High) found the new sentence wrote "R/C unproven" as an unconditional pre-settlement refusal, inconsistent with the stop-point-1 rule and the existing test `agent_runner_terminal_publisher_test.go:576`; only the suffix of the CN `:263` / EN `:257` appended sentence was corrected (keeping the preceding full sentence verbatim), while the same file's launch side, P140 five-name closed set, R2 fallback and Annex C stayed verbatim; CN `157e0337…` → `31d7b59f…`, EN `c12d31f5…` → `d5f3a69b…`; `numstat` remains `+2 / -2` each; `02-contract/contracts.diff` re-landed.
- Conservation check: the P140 five-name closed-set sentence (CN `:245` / EN `:239`) has identical whole-line SHA256 before and after (CN `02153100edcace0a1865643c5ffb1953a44ad825172ade13bb59bee8d1f772d7`; EN `21ec3586c743b239bfaeeb4b683ad6fa27ce47270db5c1ee402a3df0f507705d`); the R2 fallback sentence is untouched verbatim on the same line (its "until production wiring lands" time condition naturally expired with this wiring, wording unchanged); the Annex C header note (CN `:310` / EN `:298`) is unchanged; all other existing content is verbatim, only 4 lines carry tail appends / suffix corrections.
- Full diff: `docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-contract/contracts.diff` (byte-identical to on-disk `git diff`, `26,784 B`, no BOM + LF).

### 3.2 Implementation wiring (②b + ② fix1–fix5)

| Publication point | Independent gate | Refusal string (verbatim unchanged) | Behaviour conclusion |
|---|---|---|---|
| `RecordLaunchReceipt` | `launchIntentPublicationDurabilityLocked()` | `launch receipt publication` | launch-intent gate; one of the only expected c6slot changes |
| `RecordLaunchIdentity` | `launchIdentityPublicationDurabilityLocked()` | `process identity publication` | launch-identity gate; no entry, always unproven, always refuses |
| `RecordTerminalIntent` | `terminalIntentPublicationDurabilityLocked()` | `terminal intent publication` | terminal-intent gate; one of the only expected c6slot changes |
| `RecordTerminalClosure` | `terminalClosurePublicationDurabilityLocked()` | `terminal closure publication` | terminal-closure gate; no entry, always unproven, always refuses |

- Enumeration and resolver: five-value closed set = `request-completion` / `launch-intent` / `launch-identity` / `terminal-intent` / `terminal-closure`; legacy constants `RecordClassLaunch` / `RecordClassTerminal` deleted, zero residual in Go code across the repository; `resolvePublicationDurability` matches the `(platform, premise, recordClass)` triple exactly, checks `Counterexample` before the three requirements, returns `proven` only when all three requirements are true, forbids cross-class extrapolation, and an other-class counterexample acts only on its matching triple without cross-class veto.
- Compatibility layer C1: legacy fields `launchPublicationDurability` / `terminalPublicationDurability` carry explicit comments narrowing them to intent gates; new `launchIdentityPublicationDurability` / `terminalClosurePublicationDurability`; four granular exported accessors + locked helpers; legacy aggregates `LaunchPublicationDurability()` / `TerminalPublicationDurability()` hold `mu`, are nil-safe and strictly two-gate AND (intent ∧ identity / intent ∧ closure); production gates all use exact `*Locked` helpers, `RecordRequest` checks before locking on the fast path and rechecks after locking, with no lock re-entry / deadlock.
- c6slot prebuild and downgrade: `prebuildReplaySlots` starts by setting R/C + `launch-intent` + `terminal-intent` three gates to `unproven`; only when premise P is satisfied and prebuild / reopen verification succeeds are those three lifted; premise mismatch, not prebuilt or reverify failure keeps / drops back to `unproven`; `launch-identity` / `terminal-closure` are never lifted and have no linkage.
- c6slot three evidence entries: `agent_runner_replay_store_c6_evidence.go` fixed order `request-completion` (P134) → `launch-intent` (P139) → `terminal-intent` (P139), all `{Platform:"windows", Premise:"", InjectionEvidence:true, DiscriminatingGate:true, MechanismEvidence:true, Counterexample:false}`; P134 comment needle kept verbatim; P139 comment carries premise P, net payload `632 B` / `2312 B`, slot total `648 B` / `2328 B` (`16 B` header), 25 rounds per class, negative controls 20/20, positive controls 10/10, mechanism 5/5 + 5/5, corruption 0 / orphans 0, N=5 single-cell 95% one-sided upper bound ~45.1%, `NOT power loss`; `p139EvidenceBundlePath` constant and `TestP141C6EvidenceP139SourceTraceability` block-scoped traceability; P139 evidence bundle referenced only, zero change, no rebuild; `launch-identity` / `terminal-closure` have no entry ⇒ always `unproven`, always refuse; default Windows evidence set empty; Unix five classes `proven`.
- Publisher three gates:

| Gate | Decision order / condition | Result |
|---|---|---|
| pre-settlement | `TerminalIntent` (original string `terminal publication`) → `TerminalClosure` (new string `terminal publication requires proven terminal closure publication durability`) → R/C (original string `terminal publication requires proven request/completion publication durability`) | any unproven class refuses before writing intent or settling, zero write |
| Complete-chain write-free replay | only when `TerminalIntent` ∧ `TerminalClosure` ∧ R/C are all `proven` is the idempotent settlement called; otherwise `Replayed=true` without `Settle` | write-free replay |
| Incomplete-chain recovery | `TerminalIntent` (original string `terminal recovery`) → `TerminalClosure` (new string `terminal recovery requires proven terminal closure publication durability`) → R/C (original string `terminal recovery requires proven request/completion publication durability`) only when C is not yet published; when C exists with a matching binding, an unproven R/C may still settle once and backfill closure, but may not skip the `terminal-closure` gate | binding mismatch refuses and writes no ledger |

- Behaviour conservation matrix:

| Build | `request-completion` | `launch-intent` | `terminal-intent` | `launch-identity` / `terminal-closure` |
|---|---|---|---|---|
| Default Windows (`windows && !c6slot`) | unproven (conserved) | unproven (conserved) | unproven (conserved) | unproven (conserved, always refuses) |
| c6slot Windows (`windows && c6slot`) | conserved (proven after prebuild + premise P) | **unproven → proven (one of the only expected changes)** | **unproven → proven (one of the only expected changes)** | unproven (always refuses, no linkage) |
| Unix (local premise) | proven (conserved) | proven (conserved) | proven (conserved) | proven (conserved) |

- Complete chain and recovery: a complete chain calls the idempotent settlement only when both terminal classes and R/C are `proven`, otherwise write-free replay; recovery requires both `terminal-intent` and `terminal-closure` `proven`, and additionally R/C `proven` only when C has not yet been published; when C exists with a matching binding, an unproven R/C may still settle once and backfill closure, but may not skip the `terminal-closure` gate; binding mismatch refuses and writes no ledger; the two new closure refusal strings are pinned verbatim.
- B7 re-pin and new arms: `TestP136PublicationDurabilityLaunchTerminalAlwaysUnprovenWindows` asserts the two intent values only `other-premise` / `linux` unproven and identity/closure always unproven across three premises; `TestP134PublicationDurabilityWiringC6Slot` asserts `len==3` fixed order, three classes `proven`, identity/closure `unproven`, other-premise / linux five classes all `unproven`; `TestPublicationDurabilityForProductionEvidenceIsUnprovenWindows` all five values `unproven`; `TestP141DefaultWindowsPublicationPointsRefuseZeroWrites` pins all four refusal strings verbatim and zero writes; new arms include `TestP141C6SlotIntentGatesProvenIdentityClosureRefuse`, `TestP141C6LTIntentGatesProvenIdentityClosureRefuse`, `TestP141TerminalPublisherClosureUnprovenRefusesBeforeSettlement`, `TestP141TerminalPublisherCompleteChainReplayClosureUnprovenIsWriteFree`, `TestP141TerminalPublisherRecoveryClosureUnprovenRefusesWithoutSettlement`, `TestP141C6EvidenceP139SourceTraceability`; resolver matrix 28 cases.
- Console test adaptation: only the two test files `internal/console/runtime_agent_e2e_test.go` and `internal/console/p83_security_findings_test.go` changed (zero production change); complementary Go build tags `agentRunnerP141C6SlotBuild` (`agent_runner_p141_buildflag_c6slot_test.go` / `agent_runner_p141_buildflag_other_test.go`) select the identity-refusal arm before the generic `proven` skip judgment; default Windows zero-spawn conserved; c6slot asserts dual sentinels `ErrAgentRunnerLaunchIdentityUnproven` + `ErrAgentRunnerReplayStoreDurabilityUnproven`, process reclaimed, single intent not republished, no identity/C/T/closure, re-entry refused via `chain.ErrInvalidState` + `FAILED` with unchanged bytes; revocation test runs in both builds; `TestAgentRunnerAssemblyFullChain` expected SKIP on both Windows builds.
- Behaviour conservation conclusion: default Windows five classes always `unproven`, four publication-point refusal strings verbatim unchanged, zero spawn; c6slot only R/C + `launch-intent` + `terminal-intent` become `proven` under `(windows, "")` premise P + prebuild success, `launch-identity` / `terminal-closure` stay `unproven` with no linkage; Unix five classes `proven`; no S-G1 / S-G8 unlock claim, no platform-tier upgrade claim, no identity/closure proven claim; P135 elevated leg stays blocked; `P134` / `P139` / `P140` frozen artifacts zero diff; `tools/gates/**` criteria body, directive v1.99, gate table, schemas, fixtures (157) zero change.

### 3.3 Doc sync and registrations

- `docs/ADR_REGISTER{,_EN}.md`: ADR-067 (this slice inception + stop-point-1 ruling a–e; hard boundaries; ② temporary-upgrade clause not triggered as of this round; ADR max 66→67).
- `docs/t027/REMAINING_SLICES{,_EN}.md`: P141 section status row changed to ✅ Completed + completion record (2026-12-26) finalized (⑧a/⑧b report finalization, ⑨ full re-verification three scopes `TOTAL_FAIL=0` and `SELFTEST 849/849`, GLM batch3 all PASS; stopped at ⑩ reporting authorization, not committed).
- `docs/DEV_PLAN{,_EN}.md`: P1.9 P141 entry `- [x]` + completed-state description (five-value enumeration / independent gates / three c6slot entries / contract `+2/-2` symmetric / publisher three gates / P139 reference / behaviour conservation / B7 re-pin; stop point 1 ruled a–e; completed, stopped at ⑩ pending authorization).
- Report pair `docs/validation/p141-s2-lt-durability-class-granularity-wiring{,_EN}.md`: ⑧a/⑧b report pair finalized (⑧b finalization backfill + artifacts rewrite).
- Evidence pack `docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/`: final 75 files (payload 73 + `MANIFEST.md` / `SHA256SUMS.txt` 2): `00-briefing.md`, `input-list.md`, `freedom-list.md`, `00-step0/` 5 files, `01-plan/01-proposal-r1.md`, `02-stop1/` 2 files, `02-contract/` 2 files, `03-verify/` 2 files, `04-reviews/` 14 files, `05-gates/` 14 log files, `06-dispatch-receipts/` 27 receipts (including `06-glm-batch3.json`, `08-docs-a.json`, `08-docs-b.json`), `06-glm/batch1–3` 3 files; `MANIFEST.md` / `SHA256SUMS.txt` self-consistent (G8-a / G8-b PASS).
- `tools/gates/cjk-newwords.txt`: unchanged (whitelist 65 not expanded; G4b precheck and ⑨ final re-verification `unknown=[]`, see §9).

### 3.4 Explicit zero-change list

- Directive `docs/DELIVERY_DIRECTIVE{,_EN}.md` (v1.99 not bumped); gate table `docs/validation/s1-exit{,_EN}.md` (no S-G1 / S-G8 unlock claim).
- `schemas/` and fixtures (157, zero change); `tools/gates/**` criteria body; `tools/gates/cjk-newwords.txt` (zero change).
- v118 and earlier snapshots; P125–P140 report pairs and evidence packs (frozen, not modified; including P136 rig, P139 evidence, P140 evidence); P134 evidence pack; P136/P139 native rigs zero diff (only `p136native` / `p139native` tag compile checks passed, no live rig run).
- README / INSTALLATION / OPERATIONS, `DOCUMENTATION_PLAN{,_EN}.md`, `S1_SUPPORT_MATRIX{,_EN}.md`, `S1_RELEASE_NOTES{,_EN}.md`, sessbridge, `tmp/P135-S2-REAL-DISPATCH-PILOT/` (working set read-only reuse), `.github`.

## 4 Execution pipeline

- Step chain: 0 → ① implementation proposal (with full contract amendment draft) → stop point 1 (user ruling) → ②a coupling contract amendment (`prfrail-implementer` + Flash) → Gate A1 (③a1 + ⑤r1 + ⑥r1 reviewing only the contract diff; passes when all three reviews have no unclosed Medium+) → ②b wiring (adapters wiring paths 21) → Gate A2 (③a2 → ⑤r2 → ⑥r2 → blind review → ⑦ Sol r1–r5 + Neon cross same ring) → ② fix1–fix5 remediation → ⑧a (report pair draft) → ⑨ (full re-verification all green) → ⑧b (report pair finalization + artifacts rewrite) → ⑧c (closeout executed) → ⑩ (stopped at ⑩, staged, not committed).
- ② mandatory: ②a contract, ②b wiring and fix1–fix5, 7 dispatches in total, all executed by `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)`; the ② remediation-role temporary-upgrade clause is pre-authorized but not triggered as of this round (no ADR exception, no precedent).
- Review chain: ③ 2 times, ⑤ 2/2 (exhausted), ⑥ 3/3 (exhausted), blind review 1 (counted separately +1), ⑦ Sol high-risk 1+4 (exhausted), Neon Extra High 1 same ring, GLM batch1 / batch2 / batch3 all dispatched; no extra rounds in any tier.
- Environment: Windows host; no Ubuntu VM, no network proxy (`GOOS=linux go vet` covers the compile surface, CI ubuntu leg including the Race leg covers real tests); probes 0; the elevated leg is executed by the user, not here; ⑨ full re-verification complete (three scopes `TOTAL_FAIL=0`, `SELFTEST 849/849`, logs `05-gates/`).
- Metering baseline: R = 0, D = 0; probes 0; receipts `06-dispatch-receipts/` 27 files (including `08-docs-b.json`).

## 5 Evidence pack and verification

- Evidence root: `docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/`; final 75 files (payload 73 + `MANIFEST.md` / `SHA256SUMS.txt` 2): `00-briefing.md`, `input-list.md`, `freedom-list.md`, `00-step0/` 5 files (baseline summary, three-scope and SELFTEST logs), `01-plan/01-proposal-r1.md`, `02-stop1/` 2 files (candidates and ruling), `02-contract/` 2 files (revision record and `contracts.diff`), `03-verify/` 2 files (③ a1 / a2 reports), `04-reviews/` 14 files (⑤⑥ blind ⑦ Sol r1–r5 / Neon / input package / diff), `05-gates/` 14 log files, `06-dispatch-receipts/` 27 files (OB-161 six fields, all with exact `startedAt`), `06-glm/batch1.md` / `batch2.md` / `batch3.md`; `MANIFEST.md` / `SHA256SUMS.txt` self-consistent (G8-a / G8-b PASS).
- Input package: `04-reviews/contract-a1-input.md` (Gate A1 read-only material) and `04-reviews/07-input-changes.diff` (post-wiring full diff snapshot); all inputs read-only, P134 / P139 / P140 frozen files unchanged, sessbridge unchanged.
- ⑥ sixstage fences: the r1 / r2 bodies are byte-identical to `04-reviews/06-independent-scan-a1-r1.md` / `04-reviews/06-independent-scan-a2-r2.md` after BOM removal; ⑥ r3 (`04-reviews/06-independent-scan-a2-r3.md`) has only an encoding Low and is closed, its structure has no Section A–E, so it is referenced only in the §6 table and §7 and is not placed in a `sixstage` fence.
- Report pair and evidence-pack verification: report pair finalized; `MANIFEST.md` / `SHA256SUMS.txt` self-consistent (G8-a / G8-b PASS); `05-gates/` 14 log files complete; every reading in this report comes from the ⑨ actual re-verification.
- Encoding and receipts: the 27 landed receipts all carry the OB-161 six fields and exact `startedAt`; receipt / report CRLF violations found during review rounds (Sol r2/r3/r4/r5 receipts, Sol r4 report, Neon receipt, GLM batch2 receipt, GLM batch3 receipt, ⑧a receipt) were line-ending-normalized only by the controller / ⑧a (content verbatim unchanged), full encoding scan 0 violations (`05-gates/encoding-final.txt`).

## 6 Review chain

| Stage | Carrier / model | Rounds | Conclusion |
|---|---|---|---|
| ① implementation proposal | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | proposal complete (form A + C1 recommended; §3 gate remapping table; §4 three evidence entries; §8 full amendment draft; `DESIGN: DONE`) |
| ②a contract amendment | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | CN/EN each `+2/-2`; ②a initial hashes CN `157e0337…` / EN `c12d31f5…`; initial diff and conservation check passed |
| ③ a1 contract fact check | `prfrail-tester` · `DeepSeek V4.1 Flash (deepseek)` | 1 | formal conclusion `TEST: DONE` (first line `TEST: PASS WITH FINDINGS`); 1 Low (F-1) + 3 Info; Medium+ 0; not blocking Gate A1 |
| ⑤ a1 r1 pre-review | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | `PRE-REVIEW: PASS WITH FIXES`; Medium+ 0; 1 Low (F-⑤1, same type as ③ F-1) + 3 Info |
| ⑥ a1 r1 independent scan | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: FINDINGS`; sole Low same type as ③ F-1; body confirms it does not block the Gate A1 Medium+ condition; verbatim transcription below |
| Gate A1 pass | main controller | — | all three reviews Medium+ 0; Low F-1 accepted as landed and closed in the revision record; no ②a backfill, contract hashes unchanged; released into ②b |
| ②b wiring | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | `internal/adapters/**` wiring paths 21 changed (`+1136/-268`); five-value enumeration, C1, gates, three evidence entries, B7 re-pin |
| ③ a2 wiring fact check | `prfrail-tester` · `DeepSeek V4.1 Flash (deepseek)` | 1 | formal conclusion `TEST: DONE` (first line `TEST: PASS WITH FINDINGS`); 2 Low (F-1 stale comments / F-2 falsifiability gap) + 1 Info (F-3); Medium+ 0 |
| ⑤ a2 r2 pre-review | `deep-reasoner` · `DeepSeek V4 Pro (deepseek)` | 1 | `PRE-REVIEW: PASS WITH FIXES`; Medium+ 0; 2 Low (carried from ③ F-1/F-2) + 3 Info; quota 2/2 exhausted |
| ② fix1 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | ③ a2 F-1/F-2/F-3 remediation: comment sync, falsifiability assertions and aggregate positive example reinforcement |
| ⑥ a2 r2 independent scan | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: PASS`; Section B `(no findings)`; confirms fix1 F-1/F-2/F-3 closed; verbatim transcription below |
| Blind review | `independent-reviewer` · `GPT-5.3-Codex (copilot)` regular tier | 1 | `BLIND REVIEW: PASS`; 0 findings |
| ⑦ main r1 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max depth tier | 1 | `FINAL REVIEW: FINDINGS`; High 1 (H-1) + Medium 2 (M-1/M-2) + Low 3 (L-1/L-2/L-3) |
| ② fix2 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | H-1 terminal wording suffix correction + M-1 (console tests) / M-2 (real c6slot publisher three arms) / L-1/L-2/L-3 remediation |
| ⑦ main r2 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max depth tier | 1 | `FINAL REVIEW: FINDINGS`; H-1 / M-2 / L-1 / L-2 / L-3 CLOSED; M-1 OPEN (test arm selection still could false-pass); new observation: two receipts CRLF |
| ⑥ a2 r3 independent scan | `independent-reviewer` · `MAI Code 2 Flash (copilot)` | 1 | `INDEPENDENT SCAN: FINDINGS`; only Low P141-E1 (two receipt JSON CRLF); Medium+ 0; H-1/M-1/M-2/L-1/L-2/L-3 PASS; quota 3/3 exhausted |
| ② fix3 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | M-1 remediation: dual sentinels + re-entry check (still needs independent build-tag arm selection) |
| ⑦ main r3 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max depth tier | 1 | `FINAL REVIEW: FINDINGS`; M-1 OPEN (arm selection still depends on production L durability evidence); M-2 CLOSED; E-1 CLOSED; new E-2 receipt CRLF |
| ② fix4 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | M-1 remediation: complementary Go build tags `agentRunnerP141C6SlotBuild` select the arm independently (before the generic `proven` skip judgment) |
| ⑦ main r4 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max depth tier | 1 | `FINAL REVIEW: PASS`; M-1 CLOSED; E-2 CLOSED; new E-3 (r4 receipt CRLF); no new High/Medium regression |
| ⑦ cross (Neon) | `independent-reviewer` · `Gemini 4 Neon (copilot)` Extra High | 1 | `CROSS-REVIEW: FINDINGS`; Medium 2 (N-1 encoding 2 files / N-2 vacuous test) + Low 1 (N-3) + Info 2 (N-4/N-5); production code 0 defects |
| ② fix5 | `prfrail-implementer` · `DeepSeek V4.1 Flash (deepseek)` | 1 | N-2 (terminal/launch unproven replay tests restore real premises) + N-3 (comments and precise accessor assertions) remediation |
| ⑦ main r5 | `independent-reviewer` · `GPT-6.2 Sol (copilot)` Max depth tier | 1 | `FINAL REVIEW: FINDINGS`; N-1/N-2/N-3 CLOSED; N-4/N-5 Info no change; new R5-1 Medium (r5 receipt CRLF); no code Medium+; Sol 1+4 quota exhausted |
| Controller closeout (encoding normalization) | main controller | — | Sol r5 receipt R5-1, Sol r4 report / Neon receipt N-1, E-2/E-3 and other receipts line-ending-normalized (content unchanged) + full encoding scan 0 violations; GLM batch2 own receipt CRLF normalized |
| GLM batch1 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | `GLM-BATCH1: FINDINGS` (sole finding is an input checklist filename typo; enumeration/gate/evidence/B7 mapping checks all PASS) |
| GLM batch2 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | B7/evidence/conservation all PASS; sole FAIL is its own receipt `06-glm-batch2.json` CRLF (normalized by controller); plus 1 pre-existing HEAD P134 path comment observation (not changed by this slice) |
| GLM batch3 | `deep-reasoner` · `GLM-5.3-Flash (glm)` | 1 | all PASS (0 FAIL; G3-1/G3-2/G3-3 Info) |
| ⑧ documenter | `prfrail-documenter` · `DeepSeek V4.1 Flash (deepseek)` | 2 (⑧a / ⑧b) | ⑧a report pair draft; ⑧b finalization backfill, ledger / DEV_PLAN sync and artifacts rewrite |

### ⑥ r1 verbatim transcription (sixstage fence, original unchanged)

```sixstage
## Section A
只读审查契约修订 diff、修订记录、停点裁定、CN/EN 原文及实际工作区差异；基线 `HEAD fd66f086`，未修改文件。

## Section B
Low | docs/CONTRACTS.md:257 ; docs/CONTRACTS_EN.md:251 | “维持既有回收纪律 / keeps the existing reclaim discipline” | 相对草案分别少“本节”/“of this section”；括号内回收纪律逐字保留、CN/EN 对称、语义不变，可接受为编辑性偏差，不阻断门 A1 的 Medium+ 条件。

## Section C
- 四处追加定位与既有字符核验：CN 257、263；EN 251、257；四行均 `prefixIntact=true`，其余行逐字一致。
- 两文件行数不变：CN 417/417，EN 409/409；numstat 均为 `+2/-2`。
- P140 五名闭集与 R2 兜底句：CN 245、EN 239 `same=true`；附件 C：CN 310、EN 298 `same=true`。
- EN 锚点逐字命中：`docs/CONTRACTS_EN.md:257`：`postflight acceptance is out of scope for this protocol.`。
- 追加句逐字符比对：CN 263 与 EN 257 完全等于草案；CN 257/EN 251 仅分别少“本节”/“of this section”，余文本相同。
- launch 侧独立门控、terminal 侧三门与结算 fail-closed 方向均落文，未与 P140 覆盖边界或 C6 框架矛盾；无悬空引用发现。
- 编码核验：CN/EN 均 BOM=true、doubleBOM=false、CR=0、末字节 LF；G4b `unknown=[]`、`TOTAL_FAIL=0`。
- 当前 SHA256：CN `157e0337…263d1`；EN `c12d31f5…892f`。
- 变更集：契约 diff 仅两份 CONTRACTS；其他六份跟踪修改均为 ADR/DEV/台账 P141；无准则、门表、schemas、fixtures、gates 判据、`internal/**` 或 sessbridge 改动。

## Section D
- 可推翻：追加位置、逐行前缀完整性、P140/R2/附件 C 守恒、EN 锚点、BOM+LF、numstat、句数等价、四处草案逐字差异、契约 diff 文件边界及启用后 fail-closed 方向均可由本扫描数据推翻。
- 不可推翻：②b 实装接线、运行时/并发行为、A2 全量测试、P135 提升腿状态及后续证据取证结论均不在本门 A1 扫描范围。

## Section E
- 未验证部分：②b 后生产解析器接线、测试和实际门控实现，以及门 A2 全量三审。
- 推翻本门结论的条件：发现未闭合 CRITICAL/HIGH/MEDIUM；P140 五名闭集或 R2/附件 C 任一变化；EN 锚点缺失；新增未知 CJK；契约外出现准则、门表、schemas、fixtures、gates 判据或代码改动。
- 当前 Low 为唯一独立发现；它不构成门 A1 Medium+ 阻断，可通过草案回填或修订记录登记闭合。

INDEPENDENT SCAN: FINDINGS
```

### ⑥ r2 verbatim transcription (sixstage fence, original unchanged)

```sixstage
## Section A

只读审查范围：提案 §2–§6、停点裁定、契约修订、③/⑤ 报告、`internal/adapters/**` 全量 diff、fix1 回执及当前源码。工作树有 21 个适配器文件改动，`+1171/-279`；未修改任何文件。

## Section B

(no findings)

## Section C

- 五枚闭集及 resolver 精确匹配：`internal/adapters/agent_runner_replay_store.go:48-125`，精确搜索无旧常量残留。
- C1 字段、strict AND 聚合与锁辅助：`agent_runner_replay_store.go:308-322`、`:451-583`。生产发布点使用粒度 locked helper，无持锁重入。
- c6slot 固定三条目：`agent_runner_replay_store_c6_evidence.go:73-107`；预建起始降级及 activate 三门：`agent_runner_replay_store_c6_enable.go:151-153`。
- 四发布点串逐字核对：`agent_runner_replay_store_launches.go:87`、`:205`；`agent_runner_replay_store_terminals.go:86`、`:206`。
- publisher 三门：`agent_runner_terminal_publisher.go:142-150`、完整链 `:276-279`、恢复 `:304-319`。
- 实测：c6slot 聚焦测试 `ok ... 1.822s`；default/publisher 聚焦测试 `ok ... 0.436s`；`gofmt -l`、`go vet ./...`、Linux `GOOS=linux go vet ./...`、`git diff --check` 均零输出。
- 契约 SHA256：CN `157e03372671602acfa3b68e8361b6ff68bebd9c5c19d8ebb7c5fe070ce263d1`；EN `c12d31f5c41e4ddba303088be57f157ff929630013eea2696e4fd1f5ca43892f`。
- 无文件删除、无冻结 P136/P139 rig diff、无准则、门表、schemas、fixtures、gates、console 或 sessbridge diff。

## Section D

- F-1 注释闭合：旧口径注释已同步为 three-class/identity-closure 口径。
- F-2 可证伪闭合：失败重验测试同时断言 R/C、两 intent 和两 identity/closure：`agent_runner_publication_durability_c6slot_windows_test.go:435-485`。删除 `agent_runner_replay_store_c6_enable.go:151-153` 中任一 intent 重置行，该测试应红。
- F-3 聚合正例闭合：已有直断言 launch/terminal 聚合在两子门均 proven 时为 proven：`agent_runner_replay_store_c6_lt_active_windows_test.go:79-83`。
- P136 精确改钉通过：`agent_runner_publication_durability_p136_windows_test.go:7-111`；P134 `len==3` 与跨类反例通过：`agent_runner_publication_durability_c6slot_windows_test.go:20-70`。

## Section E

- 未执行 P136/P139 native rig 真实运行，仅执行标签编译核对；若 live rig 暴露 identity/closure 或旧字段语义不一致，推翻 PASS。
- 未在当前 Windows 主机执行 Unix runtime；验证限于 Unix 源码与跨平台 vet；若 Unix 五字段 runtime 不为 proven，推翻 PASS。
- 未执行 publisher 与预建降级的并发 stress；若并发降级可在结算后留下 closure 缺口或可静默结算，推翻 PASS。

INDEPENDENT SCAN: PASS
```

> ⑥ r3 (`04-reviews/06-independent-scan-a2-r3.md`) is a scan with only the encoding Low P141-E1 (receipt CRLF, closed); its structure has no Section A–E, so per G7-f it is not placed in a `sixstage` fence and is referenced only in the §6 table and §7; the two r1 / r2 fence contents are byte-identical to the source files after BOM removal, with the conclusion line as the last line.

## 7 Findings and disposition

| ID | Source | Severity | Disposition |
|---|---|---|---|
| F-1 | ③ a1 | Low | landed text has one fewer "本节" / "of this section" than the §8 draft (`docs/CONTRACTS.md:257`, `docs/CONTRACTS_EN.md:251`); the controller accepts the landed text (avoids an untrue in-section reference, CN/EN symmetric, semantically equivalent) and closes it in the revision record; does not block Gate A1 |
| F-⑤1 | ⑤ a1 r1 | Low | same type as ③ F-1 (editorial deviation); closed with the Gate A1 registration |
| ⑥-L1 | ⑥ a1 r1 | Low | same type as ③ F-1; body confirms it does not block Gate A1; closed with the registration |
| F-1 | ③ a2 | Low | test comments still said "R/C only; launch/terminal stay unproven"; ② fix1 synced comments to five-class granularity; ⑥ r2 F-1 CLOSED |
| F-2 | ③ a2 | Low | prebuild-failure reverify downgrade of the two intent gates lacked falsifiable assertions; ② fix1 added R/C + two intents + identity/closure assertions after failure reverify; ⑥ r2 F-2 CLOSED |
| F-3 | ③ a2 | Info | legacy strict-AND positive example not directly asserted; ② fix1 added the positive assertion; ⑥ r2 F-3 CLOSED |
| F-1 | ⑤ a2 r2 | Low | carried from ③ a2 F-1 (stale comments); closed with ② fix1 |
| F-2 | ⑤ a2 r2 | Low | carried from ③ a2 F-2 (falsifiability gap); closed with ② fix1 |
| H-1 | ⑦ Sol r1 | High | new terminal sentence wrote "R/C unproven" as unconditional refusal, inconsistent with the stop-point-1 recovery rule and `agent_runner_terminal_publisher_test.go:576`; ② fix2 changed only the CN `:263` / EN `:257` suffix and recomputed hashes (CN `31d7b59f…` / EN `d5f3a69b…`); Sol r2 H-1 CLOSED, ⑥ r3 H-1 PASS |
| M-1 | ⑦ Sol r1 | Medium | old console refusal case entered the launcher under c6slot and the revocation case was skipped; ② fix2 → Sol r2 M-1 OPEN → ② fix3 (dual sentinels + re-entry) → Sol r3 M-1 OPEN → ② fix4 (complementary build tags `agentRunnerP141C6SlotBuild`) → Sol r4 M-1 CLOSED |
| M-2 | ⑦ Sol r1 | Medium | new terminal / recovery negative arms lacked the real c6slot prebuild path; ② fix2 added three arms in `agent_runner_terminal_publisher_p141_c6slot_windows_test.go` (new terminal / T-only / T+C; `beforeSettle` hardening); Sol r2 / r3 M-2 CLOSED |
| L-1 | ⑦ Sol r1 | Low | P139 comment confused net payload with slot total and traceability was not block-scoped; ② fix2 separated `632/2312 B` from `648/2328 B` and scoped traceability; Sol r2 L-1 CLOSED |
| L-2 | ⑦ Sol r1 | Low | comment drift in `first three` / Unix resolver vs store wording / H-1-A caliber; ② fix2 synced three comments; Sol r2 L-2 CLOSED |
| L-3 | ⑦ Sol r1 | Low | resolver matrix lacked the "other-class counterexample does not veto this-class positive evidence" arm; ② fix2 added it; Sol r2 L-3 CLOSED |
| P141-E1 | ⑥ a2 r3 | Low | `06-independent-scan-a2-r3.json`, `07-final-review-sol-r2.json` two receipts CRLF; controller normalized to no BOM + LF; Sol r3 E-1 CLOSED |
| E-2 | ⑦ Sol r3 | Low | r3 dispatch receipt CRLF; controller normalized; Sol r4 E-2 CLOSED |
| E-3 | ⑦ Sol r4 | Low | r4 dispatch receipt CRLF; controller normalized; Sol r5 re-scan closed (only R5-1 left) |
| N-1 | ⑦ Neon | Medium | `07-final-review-sol-r4.md` no BOM + CRLF, `07-cross-review-neon.json` CRLF (2 of 83 files violated); controller normalized to BOM + LF / no BOM + LF; Sol r5 N-1 CLOSED |
| N-2 | ⑦ Neon | Medium | `TestAgentRunnerReplayStoreTerminalUnprovenReplayOnly` re-pin wrongly set the closure field unproven while the intent gate stayed proven, making the assertion vacuous; ② fix5 lowered `terminalPublicationDurability` as well and restored the coverage (launch replay test reinforced too); Sol r5 N-2 CLOSED |
| N-3 | ⑦ Neon | Low | c6slot reopen recovery test comment drifted and the prebuild-failure branch did not check precise intent accessors; ② fix5 fixed comments + added precise accessor assertions; Sol r5 N-3 CLOSED |
| N-4 | ⑦ Neon | Info | EN contract `lifts neither ... nor ...` wording observation; contract hashes locked, CN/EN meaning unambiguous, no change, left for a later slice to polish |
| N-5 | ⑦ Neon | Info | test hardening observations (unify c6slot build flag / tighten len(launches) / read intent accessors in the concurrent goroutine); no change in this slice, recorded |
| R5-1 | ⑦ Sol r5 | Medium | r5 dispatch receipt CRLF, full evidence-pack encoding gate failed; controller normalized line endings only + full re-scan 0 violations; no code Medium+ |
| G1-1 | GLM batch1 | Info | input checklist filename typo (`agent_runner_replay_store_default_windows_test.go` does not exist; actual `agent_runner_publication_durability_default_windows_test.go` semantically PASS); recorded, no code change |
| G2-1 | GLM batch2 | encoding FAIL | `06-dispatch-receipts/06-glm-batch2.json` all CRLF (8 lines); controller normalized line endings only and re-scanned; B7 / evidence / conservation checks all PASS |
| G2-2 | GLM batch2 | Info | evidence-source comment P134 premise path misses the `05-evidence/` subdirectory (pre-existing HEAD text, unchanged by P141); recorded, left for a later correction round |
| ENC-1 | ⑧a | encoding | `06-dispatch-receipts/08-docs-a.json` written by the controller with CRLF; ⑧a normalized line endings only (no BOM + LF, JSON values unchanged), full encoding re-scan 0 violations |
| G3-1 | GLM batch3 | Info | the `artifacts` fence missed `06-glm-batch3.json` and 3 `05-gates/` logs (outputs produced after the ⑧a fence landed); closed by the ⑧b artifacts rewrite |
| G3-2 | GLM batch3 | Info | `06-dispatch-receipts/06-glm-batch3.json` receipt CRLF (8 lines); controller normalized line endings only and re-scanned 0 violations |
| G3-3 | GLM batch3 | Info | `docs/ADR_REGISTER{,_EN}.md` EOF has no newline (pre-existing HEAD state; P141 only `+1/-0` did not change the tail); no disposition, left for a later repository-level round |
| G7F-1 | ⑧b | normalization | ⑥ r1 Section B severity marker uppercase `LOW` normalized to `Low` (case only, content verbatim unchanged; satisfies G7-f; archive and fence byte-identical) |

- Residual open risks (to later slices): GLM batch3 dispatched and all PASS (3 Info); ⑨ full re-verification all green, ⑧b finalization complete, ⑧c closeout executed (see §10); risks still open to later slices = `launch-identity` / `terminal-closure` always `unproven` without their own evidence, P135 elevated leg stays blocked, N-4 / N-5 non-blocking observations recorded.

## 8 Deviations / quota exception / ⑨ self-check

1. Deviations: R = 0, D = 0; ② fix1–fix5 were all in-place remediation; the contract H-1 correction is disclosed item by item with recomputed hashes; receipt line-ending normalization is mechanical compliance with content unchanged; no quota exception.
2. Quota exception: none; the ② upgrade clause not triggered (②a / ②b / fix1–fix5 all Flash); Sol 1+4, ⑥ 3/3, ⑤ 2/2, Neon 1/1 all exhausted within quota; no extra rounds in any tier.
3. ⑨ self-check: passed — `gofmt` / `go build ./...` / `go vet ./...` / `GOOS=linux go vet ./...` / default and c6slot `go test` all green, npm contracts 4/4, `SELFTEST 849/849`, tree / index / ci `TOTAL_FAIL=0`, `G4b unknown=[]`, encoding scan 0 violations, report-pair mirror 0 mismatch, evidence pack `MANIFEST.md` / `SHA256SUMS.txt` self-consistent (G8-a / G8-b PASS); logs `05-gates/`.
4. Behaviour conservation declaration: default Windows five classes always `unproven`, four publication-point refusal strings verbatim unchanged, zero spawn; c6slot only R/C + `launch-intent` + `terminal-intent` (`(windows, "")` premise P + prebuild success) proven, `launch-identity` / `terminal-closure` always `unproven` with no linkage; not prebuilt / premise mismatch / reverify failure downgrades; Unix five classes `proven` conserved.
5. P140 carry-over closure: the launch-side spawn / identity coupling sentence and the terminal-side publisher three-gate / settlement-invariant coupling sentence landed per ruling; the R2 fallback sentence's time condition expired while its wording stayed verbatim; the two B7 pin tests were re-pinned per ruling; the "publication gates stay independently gated" implementation obligation landed (four independent publication gates).
6. P79-type security review: not triggered (no identity-authentication / secret / trust-anchor / permission-boundary definition changed; stop point 1 did not rule a security trust-boundary touch; ③⑤⑥ blind ⑦ reported no security trust boundary).
7. Frozen artifacts zero change: P136 / P139 frozen rigs zero diff (`p136native` / `p139native` tag compile checks passed only, no live rig run); P134 / P139 / P140 report pairs and evidence packs zero diff; P139 evidence bundle referenced only, zero change, no rebuild; the two B7 re-pins are limited to the ruled authorization surface.
8. Zero-overreach declaration: zero directive (v1.99) / gate table / schemas / fixtures (157) / `tools/gates/**` criteria-body change; no S-G1 / S-G8 unlock claim, no Windows platform-tier upgrade claim, no identity / closure proven claim; P135 elevated leg stays blocked and is not executed here; §7.5 ledger maintained.
9. Report-pair self-check: CN/EN line count, per-line backticks / pipes / bold markers and line-start structure are identical line by line (mirror 0 mismatch); encoding UTF-8 with BOM + LF; the ⑥ r1 / r2 `sixstage` fences are byte-identical to the source files after BOM removal; ⑧b: ⑥ r1 Section B severity marker uppercase `LOW` normalized to `Low` (case only, content verbatim unchanged; satisfies G7-f; archive and fence byte-identical); the `artifacts` fence lists all P141 changed / new repo files (count equals the `git status --porcelain -uall` file count).
10. Final state: report pair finalized; ledger / DEV_PLAN completed-state sync landed; `MANIFEST.md` / `SHA256SUMS.txt` / `05-gates/` 14 log files / `06-glm/batch3.md` / `08-docs-b.json` generated; ⑨ full re-verification all green; ⑧c closeout executed; stopped at ⑩ reporting authorization, not committed.
11. Review cost and quota: ⑧a/⑧b added no model rounds (GLM batch3 is the planned batch assist); all review rounds are evidenced by `06-dispatch-receipts/` receipts (27 files).

## 9 Gate results

| Item | Criterion / content | Reading (⑨ actual) |
|---|---|---|
| Local validation | `gofmt` / `go build ./...` / `go vet ./...` / `GOOS=linux go vet ./...` / `go test -count=1 ./...` / `go test -count=1 -tags c6slot ./...` (full run for an implementation slice) | all green (exit 0; default and c6slot all packages `ok`, each 15 packages `ok`, 6 `[no test files]`; logs `05-gates/`) |
| gofmt | empty output for repo Go files | exit 0, empty output; `05-gates/gofmt-final.txt` |
| go build | exit 0 | exit 0; `05-gates/build-final.txt` |
| go vet | exit 0 | exit 0; `05-gates/vet-final.txt` |
| linux vet | `GOOS=linux go vet ./...` exit 0 (opposite-direction compile coverage) | exit 0; `05-gates/vet-linux-final.txt` |
| go test default build | exit 0, all packages `ok` | exit 0; 15 packages `ok`, 6 `[no test files]` (including `internal/adapters 344.867s`, `internal/console 44.343s`); `05-gates/test-default-all-final.txt` |
| go test c6slot | `go test -count=1 -tags c6slot ./...` (Windows host c6slot build surface) exit 0, all packages `ok` | exit 0; 15 packages `ok`, 6 `[no test files]` (including `internal/adapters 427.482s`, `internal/console 52.164s`); `05-gates/test-c6slot-all-final.txt` |
| npm contracts (157) | `node --test tools/contracts/contracts.test.js` (fixtures 157 unchanged) | tests 4 / pass 4 / fail 0 (duration_ms 1662.9297); `05-gates/contracts-final.txt` |
| gate selftest | `SELFTEST: PASS 849/849` or above (baseline 849/849) | `SELFTEST: PASS 849/849` (exit 0); `05-gates/selftest-final.txt` |
| Step-0 baseline | three scopes `TOTAL_FAIL=0` (index 0 / tree 0 / ci 4) | three scopes `TOTAL_FAIL=0` (index changed=0 / tree changed=0 / ci changed=4 on a clean detached HEAD worktree); logs `00-step0/gate-baseline-{index,tree,ci}.txt` |
| tree gate | three-scope final gate (tree) | `TOTAL_FAIL=0` (three scopes; G3(a) symmetric, G4a OK, G4b `unknown=[]`, G6-4 PASS, G7-a…G7-g PASS, G8-a/G8-b PASS, G9 PASS); logs `05-gates/gate-final-tree.txt` |
| index gate | three-scope final gate (index) | `TOTAL_FAIL=0` (three scopes; G3(a) symmetric, G4a OK, G4b `unknown=[]`, G6-4 PASS, G7-a…G7-g PASS, G8-a/G8-b PASS, G9 PASS); logs `05-gates/gate-final-index.txt` |
| ci gate | three-scope final gate (ci) | `TOTAL_FAIL=0` (three scopes; G3(a) symmetric, G4a OK, G4b `unknown=[]`, G6-4 PASS, G7-a…G7-g PASS, G8-a/G8-b PASS, G9 PASS); logs `05-gates/gate-final-ci.txt`; CI dual-leg readings backfilled after authorized push (§12) |
| Behaviour conservation pin matrix | default / c6slot / Unix three builds + B7 re-pin + identity/closure always-refuse + publisher three gates | actual tests passed: default four-string zero-write, c6slot identity refusal / reclaim / re-entry, real c6slot publisher three arms, B7 re-pin, P136 / P139 compile checks; three-class `proven` / `unproven` conservation (see §3.2) |
| Bilingual six shapes / numstat / G4b | report-pair mirror; symmetric numstat for contract and doc pairs; `G4b unknown=[]`; encoding BOM + LF | report-pair mirror 0 mismatch, doc-pair numstat symmetric, `G4b unknown=[]` (whitelist 65 not expanded), encoding scan 0 violations (scanned=104); `05-gates/encoding-final.txt` |

- Note: the table readings are the final readings backfilled by ⑧b from the ⑨ re-verification logs (logs under `05-gates/`); the step-0 baseline readings are measured.

## 10 ⑧c closeout

- ⑧c closeout executed: `git worktree remove --force tmp/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/baseline-wt` + `git worktree prune`; the whole `tmp/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/` directory was removed; `tmp/P135-S2-REAL-DISPATCH-PILOT/` and `tmp/gates-cache/` are kept; after cleanup a re-read confirms the tmp top level holds only `.gitkeep`, `gates-cache`, `P135-S2-REAL-DISPATCH-PILOT/` and `git worktree list` shows only the main worktree.

## 11 Metering

- Probes 0; R = 0, D = 0; no quota exception; environment: Windows host, no VM, no proxy, no elevated leg.
- Review quotas: ① 1/2 (1+1, 1 left) · ② 7 dispatches (②a + ②b + fix1–fix5; upgrade clause not triggered) · ③ 2 · ⑤ 2/2 (exhausted) · ⑥ 3/3 (exhausted) · blind 1 (counted separately +1) · ⑦ Sol 5/5 (high-risk 1+4 exhausted; r1 `FINAL REVIEW: FINDINGS` → r2 FINDINGS → r3 FINDINGS → r4 `FINAL REVIEW: PASS` → r5 FINDINGS [R5-1 receipt CRLF, no code Medium+]) · ⑦ Neon 1/1 (`CROSS-REVIEW: FINDINGS`) · GLM batch1 / batch2 / batch3 all dispatched · ⑧ dispatched (a / b).
- Dispatch receipts: `06-dispatch-receipts/` landed per dispatch (OB-161 six fields; 27 files, all with exact `startedAt`; including `08-docs-b.json`).
- Submission authorization: stops at ⑩ with the same-turn "N commit + N push" authorization request (main commit + §11.2 backfill if it happens + ledger note if needed, origin SSH only, never gitee); no commit or push executed in this slice.

## 12 Commit and CI (§12 backfill slot)

| Slot | Content |
|---|---|
| Commit / push | same-turn user authorization for 2 commits + 2 pushes (main commit + §11.2 backfill); main push: `fd66f08..a1aa8be main -> main`, origin only (SSH), never gitee |
| Commit id | `a1aa8be` (`a1aa8bee545e2ac3c0408baaca0b27013742a622`; message `feat: wire five-class record durability gates and c6slot evidence (P141)`, staged set 111 items); §11.2 backfill commit: `docs: P141 closeout backfill CI evidence (§11.2)` (docs-only; hash and backfill CI run see the ⑩ final receipt) |
| CI run id | `51919547554` (head `a1aa8be`, https://github.com/larsonzh/prfrail/actions/runs/51919547554) |
| CI conclusion | **success**: Go ubuntu-latest / Go windows-latest both legs success (Candidate build / Candidate probe / Bootstrap and release evidence three legs skipped as expected); both legs `GATE REPORT scope=ci changed=111`, `TOTAL_FAIL=0`; both legs `SELFTEST: PASS 849/849`; package-level `ok` evidence: ubuntu `internal/adapters 18.563s`, windows `internal/adapters 114.442s`; ubuntu **Race leg** success (6 packages `ok`: adapters 106.036s / chain 2.151s / console 27.881s / gates 5.189s / guard 4.556s / tickets 5.541s); windows Race and Contract fixtures legs skipped as expected |
| §11.2 backfill | docs-only backfill commit (message `docs: P141 closeout backfill CI evidence (§11.2)`), origin only; the backfill commit CI is observed only, no further commit |
| §11.2 writeback check | Report pair: written back (§12 table fully populated); ledger P141 section: annotated (main commit hash + CI run + both-leg readings); DEV_PLAN: not applicable; ADR: not applicable |

## 13 Dispatch record (five columns)

### Dispatch table

| Stage | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① implementation proposal | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | proposal complete (form A + C1 recommended; `DESIGN: DONE`) | `06-dispatch-receipts/01-design.json` |
| ②a contract amendment | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | contract CN/EN each `+2/-2` landed (②a initial hashes CN `157e0337…` / EN `c12d31f5…`) | `06-dispatch-receipts/02a-contract.json` |
| ②b wiring | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | `internal/adapters/**` wiring paths 21 | `06-dispatch-receipts/02b-wiring.json` |
| ② fix1 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | ③ a2 F-1/F-2/F-3 remediation closed | `06-dispatch-receipts/02b-fix1.json` |
| ② fix2 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | Sol r1 H-1 contract suffix fix + M-1/M-2/L-1/L-2/L-3 remediation | `06-dispatch-receipts/02b-fix2.json` |
| ② fix3 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | Sol r2 M-1 remediation (dual sentinels + re-entry check) | `06-dispatch-receipts/02b-fix3.json` |
| ② fix4 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | Sol r3 M-1 remediation (complementary build-tag arm selection) | `06-dispatch-receipts/02b-fix4.json` |
| ② fix5 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | Neon N-2/N-3 remediation (real test premises + comments/assertions) | `06-dispatch-receipts/02b-fix5.json` |
| ③ a1 contract fact check | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` (first line `TEST: PASS WITH FINDINGS`; 1 Low + 3 Info) | `06-dispatch-receipts/03-verify-a1.json` |
| ⑤ a1 r1 pre-review | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES` (Medium+ 0; 1 Low / 3 Info) | `06-dispatch-receipts/05-pre-review-a1-r1.json` |
| ⑥ a1 r1 independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` (same-type Low; does not block Gate A1) | `06-dispatch-receipts/06-independent-scan-a1-r1.json` |
| ③ a2 wiring fact check | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: DONE` (first line `TEST: PASS WITH FINDINGS`; 2 Low + 1 Info) | `06-dispatch-receipts/03-verify-a2.json` |
| ⑤ a2 r2 pre-review | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS WITH FIXES` (Medium+ 0; 2 Low / 3 Info) | `06-dispatch-receipts/05-pre-review-a2-r2.json` |
| ⑥ a2 r2 independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` (0 findings; fix1 closure confirmed) | `06-dispatch-receipts/06-independent-scan-a2-r2.json` |
| ⑥ a2 r3 independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` (Low P141-E1 encoding; Medium+ 0) | `06-dispatch-receipts/06-independent-scan-a2-r3.json` |
| Blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` regular tier | `BLIND REVIEW: PASS` (0 findings) | `06-dispatch-receipts/07-blind-review.json` |
| ⑦ main r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max depth tier | `FINAL REVIEW: FINDINGS` (High 1 + Medium 2 + Low 3) | `06-dispatch-receipts/07-final-review-sol-r1.json` |
| ⑦ main r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max depth tier | `FINAL REVIEW: FINDINGS` (H-1/M-2/L closed; M-1 OPEN) | `06-dispatch-receipts/07-final-review-sol-r2.json` |
| ⑦ main r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max depth tier | `FINAL REVIEW: FINDINGS` (M-1 OPEN; M-2 CLOSED; E-1 CLOSED) | `06-dispatch-receipts/07-final-review-sol-r3.json` |
| ⑦ main r4 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max depth tier | `FINAL REVIEW: PASS` (M-1 CLOSED; E-2 CLOSED; E-3 receipt CRLF) | `06-dispatch-receipts/07-final-review-sol-r4.json` |
| ⑦ main r5 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max depth tier | `FINAL REVIEW: FINDINGS` (N-1/N-2/N-3 CLOSED; R5-1 receipt CRLF; no code Medium+) | `06-dispatch-receipts/07-final-review-sol-r5.json` |
| ⑦ cross | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: FINDINGS` (Medium 2 / Low 1 / Info 2) | `06-dispatch-receipts/07-cross-review-neon.json` |
| GLM batch1 | deep-reasoner | `GLM-5.3-Flash (glm)` | `GLM-BATCH1: FINDINGS` (sole finding is an input filename typo) | `06-dispatch-receipts/06-glm-batch1.json` |
| GLM batch2 | deep-reasoner | `GLM-5.3-Flash (glm)` | B7 / evidence / conservation all PASS; sole FAIL is its own receipt CRLF (normalized by controller) | `06-dispatch-receipts/06-glm-batch2.json` |
| GLM batch3 | deep-reasoner | `GLM-5.3-Flash (glm)` | all PASS (0 FAIL; G3-1/G3-2/G3-3 Info) | `06-dispatch-receipts/06-glm-batch3.json` |
| ⑧ documenter | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧a report pair draft complete; ⑧b finalization backfill, ledger / DEV_PLAN sync, artifacts rewrite complete | `06-dispatch-receipts/08-docs-a.json` / `06-dispatch-receipts/08-docs-b.json` |

> The ⑩ receipt mechanically reads the transcript and attaches raw stdout; this slice stops at ⑩ pending authorization (N commit + N push same-turn authorization: main commit + §11.2 backfill if it happens + ledger note if needed, origin SSH only, never gitee).

## 14 Change list (artifacts)

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/CONTRACTS.md	repo
docs/CONTRACTS_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/00-briefing.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/00-step0/baseline-summary.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/00-step0/gate-baseline-ci.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/00-step0/gate-baseline-index.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/00-step0/gate-baseline-tree.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/00-step0/selftest-baseline.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/01-plan/01-proposal-r1.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-contract/contract-revision-record.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-contract/contracts.diff	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/03-verify/tester-a1-report.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/03-verify/tester-a2-report.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/05-pre-review-a1-r1.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/05-pre-review-a2-r2.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/06-independent-scan-a1-r1.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/06-independent-scan-a2-r2.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/06-independent-scan-a2-r3.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-blind-review.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-final-review-sol-r1.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-final-review-sol-r2.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-final-review-sol-r3.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-final-review-sol-r4.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-final-review-sol-r5.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/07-input-changes.diff	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/04-reviews/contract-a1-input.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/build-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/contracts-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/encoding-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/gofmt-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/native-p136-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/native-p139-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/selftest-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/test-c6slot-all-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/test-default-all-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/vet-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/05-gates/vet-linux-final.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/02a-contract.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/02b-fix1.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/02b-fix2.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/02b-fix3.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/02b-fix4.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/02b-fix5.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/02b-wiring.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/03-verify-a1.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/03-verify-a2.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/05-pre-review-a1-r1.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/05-pre-review-a2-r2.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/06-independent-scan-a1-r1.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/06-independent-scan-a2-r2.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/06-independent-scan-a2-r3.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-final-review-sol-r2.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-final-review-sol-r3.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-final-review-sol-r4.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/07-final-review-sol-r5.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/08-docs-a.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-dispatch-receipts/08-docs-b.json	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-glm/batch1.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-glm/batch2.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/06-glm/batch3.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/MANIFEST.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/SHA256SUMS.txt	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/freedom-list.md	repo
docs/validation/evidence/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/input-list.md	repo
docs/validation/p141-s2-lt-durability-class-granularity-wiring.md	repo
docs/validation/p141-s2-lt-durability-class-granularity-wiring_EN.md	repo
internal/adapters/agent_runner_launch_receipt_test.go	repo
internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go	repo
internal/adapters/agent_runner_publication_durability_default_windows_test.go	repo
internal/adapters/agent_runner_publication_durability_p136_windows_test.go	repo
internal/adapters/agent_runner_publication_durability_windows_test.go	repo
internal/adapters/agent_runner_replay_dispatcher_test.go	repo
internal/adapters/agent_runner_replay_root_test.go	repo
internal/adapters/agent_runner_replay_store.go	repo
internal/adapters/agent_runner_replay_store_c6_enable.go	repo
internal/adapters/agent_runner_replay_store_c6_evidence.go	repo
internal/adapters/agent_runner_replay_store_c6_lt_active_windows_test.go	repo
internal/adapters/agent_runner_replay_store_c6_lt_windows_test.go	repo
internal/adapters/agent_runner_replay_store_c6_windows_test.go	repo
internal/adapters/agent_runner_replay_store_launches.go	repo
internal/adapters/agent_runner_replay_store_terminals.go	repo
internal/adapters/agent_runner_replay_store_terminals_test.go	repo
internal/adapters/agent_runner_replay_store_test.go	repo
internal/adapters/agent_runner_replay_store_unix.go	repo
internal/adapters/agent_runner_replay_store_windows.go	repo
internal/adapters/agent_runner_terminal_publisher.go	repo
internal/adapters/agent_runner_terminal_publisher_p141_c6slot_windows_test.go	repo
internal/adapters/agent_runner_terminal_publisher_test.go	repo
internal/console/agent_runner_p141_buildflag_c6slot_test.go	repo
internal/console/agent_runner_p141_buildflag_other_test.go	repo
internal/console/p83_security_findings_test.go	repo
internal/console/runtime_agent_e2e_test.go	repo
```

> This is the ⑧b finalization; the artifacts block is mechanically rewritten by the controller from the final list; no commit or push executed in this round.
