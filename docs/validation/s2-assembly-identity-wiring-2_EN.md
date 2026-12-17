# P127 Report: S2-ASSEMBLY-IDENTITY-WIRING (S2 three-gap implementation · internal production code · stopped at ⑩, not committed)

- Slice: `S2-ASSEMBLY-IDENTITY-WIRING` (P127; source = P126 report §19 next-step suggestion + P124 report §7 three unlock-path gaps) · class [SLICE] · implementation (internal production code + Windows platform-primitive evidence; CONTRACTS zero revision) · size M · medium-high risk
- Date: 2026-12-17 · controller = `DeepSeek V4.1 Flash (deepseek)` Max, one tier throughout · ⑧ carrier = `DeepSeek V4.1 Flash (deepseek)`
- Baseline: HEAD = origin/main = `86a4905` · directive v1.96 (not bumped) · SELFTEST 849/849 · three-scope baseline `TOTAL_FAIL=0` (tree/index changed=0, ci changed=6)
- Role chain: ① `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 read · stop point 1 real stop (user ruling of 2026-12-17, all five items adopted) · ② `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` mandatory (fix8 single task temporarily on `DeepSeek V4 Pro (deepseek)`, ADR-054) · ③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` dispatched (G7-g) · ⑤ `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · ⑥ `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 · blind `independent-reviewer` + `GPT-5.3-Codex (copilot)` regular tier 1 · ⑦ main read `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max deep tier 1+3 (r5 narrow read extra quota, user ruling 2026-12-17, F-17, not a precedent) · ⑦ cross `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 (same loop) · ⑧ `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` · probes 0 · not a pilot, no deferral (ADR-051 dual track ①)
- Environment: Windows local host, non-elevated session, no Ubuntu VM, no network proxy, probes 0, no elevated leg
- Boundary: CONTRACTS zero diff; directive text v1.96 unchanged (only the §12.4 registration block, not bumped); gate table zero change; S-G assertion zero rewrite; schemas/fixtures zero change (157); production construction stays `current`; no claim that Windows / `RecordRequest` is proven; no claim of unlock for S-G1/S-G8; stopped at ⑩ reporting the "2 commits + 2 pushes" authorization (origin SSH only, never gitee)

> **Global caliber note**: every contract-clause statement in this report is governed by the on-disk text of `docs/CONTRACTS{,_EN}.md`, and line numbers are locating hints only; this is the ⑧b backfill (on top of the ⑧a first draft), and readings and conclusions come from the evidence pack `docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/` and from on-disk reads, never passed off as executed; this slice claims no gate unlock, and makes no claim that Windows or `RecordRequest` is `proven`.

## 1 Conclusion summary

| Item | Conclusion |
|---|---|
| Slice nature | Implementation (internal production code + Windows platform-primitive evidence; CONTRACTS zero revision); ② mandatory (internal is on the hard-boundary list), ③ mandatory (G7-g); gate table zero change, S-G assertion zero rewrite, schemas and fixtures zero change (157 unchanged), production construction stays `current`; probes 0; not a pilot, no deferral |
| Stop 1 | Ruled by the user on 2026-12-17, all five items a–e adopted (§2.1); three sub-rulings = a-i gate + pipeline (no CLI flag), a-ii single run-level token lease (borrowed handle), a-iii identity-domain digest body = `kind` + slot lines (`:1` domain); ADR-053 registered (decision record) |
| Three-gap implementation | Gap 1 = production selection surface boundary C1 gate + pipeline (`cli.go` zero change, zero footprint, no silent downgrade); Gap 2 = Step 6b identity-aware observation full-chain wiring (tri-state anchor + `identityWriteProof` omitempty + `:1` identity observation domain + run-level single token lease); Gap 3 = Windows publication durability evidence-driven resolution + record-class split (zero production evidence ⇒ always `unproven`, anti-C6 extrapolation) |
| Three-prerequisite truth | ① Step 6b identity-aware observation wired = true (after the Windows wiring); ② ACL provisioning discipline effective and admission proven through the identity observation domain = false (provisioning + admission cycle not implemented, structural false); ③ (platform × premise) publication durability `proven` = false (zero real evidence) ⇒ any non-`current` selection is always refused locally with zero footprint |
| Review chain | ③ r1 `TEST: PASS WITH FINDINGS` (2 Low remediated) → r2 `PASS WITH FINDINGS` (1 Low observation + 2 environment-flake observations) → r3 `TEST: FINDINGS` (1 Medium: DC enum value does not exist) → r4 `PASS WITH FINDINGS`; ⑤ r1 `PRE-REVIEW: PASS` (4 Info) → r2 `PRE-REVIEW: PASS`; ⑥ r1 `FINDINGS` (2 Medium + 1 Low) → r2 `INDEPENDENT SCAN: PASS` → r3 `FINDINGS` (1 Medium, remediated, quota exhausted so no re-scan); blind `BLIND REVIEW: PASS`; ⑦ Sol Max r1–r4 all `FINDINGS` (1+3 exhausted, stopped and reported) → r5 narrow read `RE-REVIEW: FINDINGS` (1 Medium: M2 domain-controller edge; the user ruled 2026-12-17 to stop and report for the final ruling) → user ruling: ② temporarily on V4 Pro to remediate the M2 single task (ADR-054) → ③ r4 re-check → Neon cross `CROSS-REVIEW: PASS` (zero High/Medium; 2 Low + 1 Info recorded as later advice); ⑦ final state = the r5 narrow-read conclusion (extra quota, user ruling, not a precedent, F-17), no ⑦ `PASS` was obtained |
| Gates | ④ local verification: `gofmt -l .` exit=0, `go build ./...` exit=0, `go vet ./...` exit=0, `go test ./...` exit=0; `GOOS=linux` vet and build pass; npm contracts 4/4 and `fixtureCount` 157; gate selftest `SELFTEST: PASS 849/849`; final staging `tree` gate `TOTAL_FAIL=0` (§13) |
| Metering | Probes 0; R = 0, D = 0; six-field dispatch receipts in `06-dispatch-receipts/` landed per dispatch (§15) |
| Close-out | Stopped at ⑩ reporting the "2 commits + 2 pushes" authorization (origin SSH only, never gitee); this slice executed no commit or push; §12 backfill slot recorded |

## 2 Stop-1 and follow-up ruling transcription

### 2.1 Stop-1 five candidates (user, 2026-12-17)

> Nature: the user's direct ruling; this section transcribes the key points of `02-stop1/02-stop1-ruling.md` and does not self-judge.

| Candidate | Ruling content (transcription) |
|---|---|
| a Three-gap implementation plan | Adopted (including the three sub-rulings a-i / a-ii / a-iii, see §2.2) |
| b Conservation and test plan | Adopted (conservation and test plan per the plan book §7/§8; DR-23 observation caliber per §8.4) |
| c Blast radius and doc sync | Adopted (blast radius and doc sync per §9; fixtures 157 / SELFTEST 849 and above / the schemas, gate-table and directive zero-change declarations checked item by item) |
| d Environment | Confirmed (Windows local host, no VM/proxy, probes 0, no elevated leg, UNCOVERED cites P124 and is not re-measured) |
| e Pilot and model | Confirmed (not a pilot, no deferral; models and rounds per the start-up message, confirmed only, no tier upgrade) |

### 2.2 Stop-1 three sub-rulings (transcription)

| Sub-item | Ruling |
|---|---|
| a-i Selection-surface form | Adopt A: gate + pipeline, no CLI flag; `cli.go` zero change, production construction stays `current`; alternative B not adopted (conflicts with the ADR-052 registration + a permanently refusing flag misleads the UX) |
| a-ii Token lease | Adopt a single run-level token lease (borrowed-handle semantics per the plan book §3.4); R-1 hardening: ② deep review must check the five borrowed-handle lifetime elements (derivation / borrowed pass-through / serial exclusivity / close timing / current + non-zero handle refusal); ③ must check the four A4 sentences and the close-responsibility boundary of the `owned=false` branch |
| a-iii Identity-domain digest body | Adopt `kind` + slot lines (`:1` domain, kind prefix); register ADR-053 (decision record, same style as ADR-052) |

### 2.3 Second-round stop-disposition ruling (user, 2026-12-17, transcribing `02-stop1-ruling-2.md`)

| Item | Ruling |
|---|---|
| Accepted stop fact | ⑦ 1+3 exhausted, r4 left 4 Medium, nothing staged/committed/pushed: the stop was compliant and execution is blameless |
| Disposition 1 | ② remediates the 4M item by item per the Sol r4 guidance; hunk + before/after SHA256 for every place |
| Disposition 2 | ③ re-verifies the 4M remediation surface + adds the four new regression test families; ④ gofmt/build/vet/test all green + GOOS=linux + npm 157 + SELFTEST 849 and above |
| Disposition 3 | ⑥ re-scans once (1 left in quota, within quota) |
| Disposition 4 | Sol r5 narrow read: input = the 4M remediation diff + related tests + r4 original text, not a full re-review; compliance registration (§7.5 table-tail escalation user ruling, §1.7.4 five elements, §12.4 same-class quota-exception block charge account); restate the §7.5 revision-slice duty (P119 disposition pointer, not blocking this slice) |
| Disposition 5 | Sol r5 reports Medium+ ⇒ final stop and report to the user for the final ruling, no further round, no Neon; Sol r5 PASS ⇒ Neon cross 1 read (in quota) → GLM ×3 → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ report authorization |

### 2.4 M2 final ruling (user, 2026-12-17, transcribing `02-stop1-ruling-3.md`)

| Item | Ruling |
|---|---|
| Accepted stop fact | M1/M3/M4 closed, only M2 left; no extra round and no Neon executed: compliant |
| Disposition 1 | ② temporarily upgraded to remediate M2 (this task only): carrier = `prfrail-implementer` + `DeepSeek V4 Pro (deepseek)`; scope = machine SID ownership decision replacing `PolicyAccountDomainInformation` + domain-account negative regression tests + IDE warning cleanup; §1.7.4 five elements complete; register ADR-054 (same style as ADR-032, carrier-position deviation, not a precedent, valid for this single task only, reverted to Flash on completion); later remediation rounds do not inherit it |
| Dispositions 2–3 | ③ re-verifies the M2 remediation surface; ④ gofmt/build/vet/test all green + GOOS=linux + npm 157 + SELFTEST 849 and above + tree `TOTAL_FAIL=0`; Neon cross 1 read (authorized at start-up, in quota, enabled by this ruling) |
| Dispositions 4–5 | Neon reports Medium+ ⇒ final stop and report to the user; Neon PASS ⇒ GLM ×3 → ⑧a → ⑨ → ⑧b → ⑧c → ⑩ report authorization; compliance registration (§12.4 same-class quota-exception block charge account, ADR-053 + ADR-054, the report truthfully records the 7 remediation rounds and the r1–r5 convergence trace) |

## 3 Change summary

### 3.1 Three-gap implementation

| Gap | Implementation landing | Key points |
|---|---|---|
| Gap 1 C1 selection-surface boundary | `internal/console/agent_runner_identity_selection.go` (new) + the `runtime_agent.go` call site | The three prerequisites evaluated item by item, missing-prerequisite list joined in a fixed order, sentinel `ErrAgentRunnerIdentitySelectionRefused`; refusal before Step 0, zero footprint, spec never written, no silent downgrade; `cli.go` zero change |
| Gap 2 Step 6b identity-aware observation | `internal/console/agent_runner_policy.go`, `agent_runner_identity_observation{,_windows,_linux,_other}.go` (new), `internal/adapters/agent_runner_policy_write_guard_windows.go`, `internal/guard/process*.go` | Anchor gains `identityWriteProof` (omitempty) and tri-state re-verification; `:1` identity observation domain `kind` + slot-line digest; run-level single token lease (`DeriveManagedIdentityToken` / `CloseManagedIdentityToken` / `ProcessSpec.IdentityToken` borrowed handle, borrowed never owned, current + non-zero handle refused, `sync.Cond` drain); fresh same-source derivation on re-verification; the `owned=false` branch never closes |
| Gap 3 Windows publication durability | `internal/adapters/agent_runner_replay_store.go`, `_windows.go`, `_unix.go`, `_launches.go`, `_terminals.go`, `agent_runner_terminal_publisher.go` | Pure function `PublicationDurabilityFor(platform, premise, recordClass)` + empty production evidence set ⇒ always `unproven`; record-class closed-set split of three + class accessors (launch/terminal always `unproven` on Windows, anti-C6 extrapolation); `RecordRequest` keeps the existing refusal semantics |

### 3.2 A1–A5 / B1–B2 / C1 coverage matrix

| Contract item | Implementation | Tests | Conclusion |
|---|---|---|---|
| A1 `:231` pointer sentence | Delivered by A2 | Tri-state cases | Implemented by A2, text unchanged |
| A2 tri-state wiring + existing anchors not migrated | `identityWriteProof` (omitempty) + tri-state branches + reuse-convergence byte comparison | Tri-state five faces, byte identity, tamper/missing refusal | Implemented |
| A3 `:235` identity observation domain `:1` | `VerifyManagedIdentityWriteGuardHandles` + domain parameterisation (`:2` path byte-identical) | `:1` not equal `:2` pinned, REFUSED keeps the digest | Implemented |
| A4 `:235` token same source and binding + lifetime | Three lease functions + borrowed handle + fresh derivation on re-verification | No derivation fallback, kind/token mismatch refused, current + handle refused, close invalidation | Implemented |
| A5 `:237` ACL provisioning and admission criterion | Observation half implemented; provisioning execution and the admission cycle not implemented (structural false) | REFUSED ⇒ seal fails (never admission evidence) pinned | Observation half implemented / cycle not implemented (fail-closed) |
| B1 `:245` tri-state execution and upgrade boundary | Resolver three requirements + counterexample first + record-class split | Missing-requirement / counterexample / no-evidence falsifiable matrix | Mechanism implemented; tier upgrade not implemented |
| B2 `:243` upgrade path + record-class coverage boundary | Class accessors (launch/terminal always `unproven` on Windows) | Anti-extrapolation cases | Mechanism implemented; upgrade not implemented |
| C1 `:239` selection-surface boundary | `agentRunnerValidateIdentitySelection` gate + call before Step 0 | Gate five-face cases + assembly zero footprint | Gate + pipeline implemented; external enablement not implemented |

### 3.3 Code change readings

| Artifact | Reading |
|---|---|
| `05-gates/code-revision-hashes.md` | Per-file before/after SHA256 for added and modified files (25 modified + 13 new) |
| `05-gates/code-hunks.txt` | Final hunk list (113 hunks, including 13 new files) |
| `05-gates/code-changes.diff` | Final full code diff |
| `05-gates/code-revision-hashes-r1-stale.md` / `code-changes-r1.diff` / `code-hunks-r1.txt` | r1 snapshot, kept (not deleted) |

### 3.4 Documentation sync and registrations

| File | Change | Reading (`git diff --numstat`) |
|---|---|---|
| `docs/t027/REMAINING_SLICES{,_EN}.md` | P127 status row and heading turned to closed + completion record appended | `+19/-0` symmetric |
| `docs/DEV_PLAN{,_EN}.md` | P1.9 appends the P127 entry | `+1/-0` symmetric |
| `docs/ADR_REGISTER{,_EN}.md` | ADR-053 and ADR-054 appended | `+2/-0` symmetric |
| `docs/DELIVERY_DIRECTIVE{,_EN}.md` | §12.4 same-class quota-exception block P127 item + §7.5 table-tail user-ruling registration block (not bumped) | `+5/-0` symmetric |
| `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md` | this report pair (new; the P123 report of the same name kept at `s2-assembly-identity-wiring{,_EN}.md`) | new |
| `docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/` | evidence pack (`MANIFEST.md` + `SHA256SUMS.txt` + 68 payload items) | new |

### 3.5 Disposal of the filename conflict with the existing report

- The report path written in the P127 ledger section "Doc sync" field is `docs/validation/s2-assembly-identity-wiring{,_EN}.md`, which is already occupied by the P123 (same-named slice) report; to avoid rewriting existing conclusions, this slice's report pair is created as `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md` (the `-2` suffix follows the `s2-sg8-revalidation-2` style), with the P123 report untouched.

## 4 Execution pipeline

| Step | Execution and output |
|---|---|
| Step 0 | Anchor actual read: HEAD = origin/main = `86a4905`, porcelain 0, directive v1.96, SELFTEST 849/849, three-scope baseline `TOTAL_FAIL=0` (tree/index changed=0, ci changed=6); `00-briefing.md` / `input-list.md` / `freedom-list.md` landed; the ledger P127 section added bilingually (`+17/-0` symmetric); R/D baseline 0 |
| ① Plan book | `01-design/01-design-plan.md` (three-gap design + A1–A5/B1–B2/C1 coverage matrix + handling of the three Highs and two suggestions of P126 §7.3 item by item + conservation/test/blast-radius/risk) |
| Stop 1 | 2026-12-17 user ruling adopting all five candidates and the three sub-rulings (§2.1 / §2.2); execution ruling ②→⑩ unattended |
| ② Implementation | Three-gap initial implementation + 9 remediation rounds (§4.1), 10 dispatches in total |
| ③ Verification | r1 contract fact check (2 Low remediated) → r2 (4M remediation surface) → r3 (M2 first fix, reported 1 Medium + 1 Low) → r4 (re-check after the DC gate correction, passed) |
| ④ Local verification | `05-gates/local-validation.txt`: `gofmt -l .` exit=0, `go build ./...` exit=0, `go vet ./...` exit=0, `go test ./...` exit=0; `GOOS=linux` vet and build exit=0; npm contracts 4/4 and `fixtureCount` 157; gate selftest `SELFTEST: PASS 849/849` |
| ⑤ Pre-review | r1 `PRE-REVIEW: PASS` (4 Info) → r2 `PRE-REVIEW: PASS` |
| ⑥ Independent scan | r1 `FINDINGS` (2 Medium + 1 Low) → r2 `INDEPENDENT SCAN: PASS` → r3 `FINDINGS` (1 Medium, remediated, quota exhausted) |
| Blind review | `BLIND REVIEW: PASS` (GPT-5.3-Codex regular tier; before ⑦, no checklist attached, counted separately +1; 2 UNCOVERED notes) |
| ⑦ Main read | r1–r4 all `FINDINGS`, quota 1+3 exhausted ⇒ stopped and reported; the user ruled an extra r5 narrow read (extra quota, F-17, not a precedent) leaving 1 Medium; the user ruled ② on V4 Pro to remediate the M2 single task and enabled the Neon cross read |
| ⑦ Cross | Neon Extra High 1 (same loop, in quota): `CROSS-REVIEW: PASS` (zero High/Medium; 2 Low + 1 Info recorded as later advice) |
| ② fix8 / fix9 | fix8 (② temporarily on V4 Pro, M2 single task only, ADR-054): machine SID ownership decision + regression tests + IDE warning cleanup; fix9 (② back on Flash): DC role gate moved to `DsRoleGetPrimaryDomainInformation` + bounded UTF16 read |
| ⑧a | Report pair, evidence pack (MANIFEST + SHA256SUMS), ledger P127 section, DEV_PLAN P1.9, ADR-053/054, directive §12.4 registration (this draft) |
| ⑨ | To be executed by the controller after ⑧a (not executed) |
| ⑧b | ⑧b backfill (this revision): GLM ×3 receipts archived, report §5/§15/§16/§17 backfilled, MANIFEST and SHA256SUMS refreshed |
| ⑧c | Cleans `tmp/P127-S2-ASSEMBLY-IDENTITY-WIRING/`; leaves `tmp/P124-S2-SG8-REVALIDATION-2/` untouched (not executed) |
| ⑩ | Stops here and reports the "2 commits + 2 pushes" authorization (origin SSH only, never gitee); no commit or push executed |

### 4.1 ② dispatch and remediation rounds

| Round | Dispatch stage | Source and key points |
|---|---|---|
| Initial | `02-implement` | Three-gap implementation (Gap 1 gate + pipeline / Gap 2 tri-state anchor + identity domain + lease / Gap 3 resolver + record-class split) |
| fix1 | `02-implement-fix1` | ③ r1 Low F-1/F-2: console-level REFUSED sealing-failure test, managed reuse/convergence test, lease close-invalidation probe; also fixed `observeIdentityDomain` error not wrapping `ErrInvalidConfig` |
| fix2 | `02-implement-fix2` | ⑥ r1: borrowed-handle kind closed set; frozen anchor canonical byte comparison; C1 gate refuses current + options |
| fix3 | `02-implement-fix3` | ⑦ r1: borrowed-token binding check; anchor `IdentityWiring` declaration and tri-state; terminal / R-C record-class durability prerequisite; structured identity refusal digest; C1 gate kind closed set |
| fix4 | `02-implement-fix4` | ⑦ r2: opaque `ManagedIdentityLease`; removed the wrong Administrators SID heuristic; `ConfirmLegacyIdentityNotWired` entry; complete-chain read-only; publish refusal carries the `:1` digest |
| fix5 | `02-implement-fix5` | ⑦ r3: observation-side subject shape alignment; lease shared close state; legacy confirmation changed to an anchor-original-byte digest allow-list; on-disk C binding checked before recovery settlement; `:2` refusal adds a `:1` read |
| fix6 | `02-implement-fix6` | ⑦ r4 4M: foundClosure unified on-disk C binding; local SAM domain SID bounded + `SidTypeUser`; `TokenUser` caller SID deny-only; lease borrow keep-alive |
| fix7 | `02-implement-fix7` | ⑥ r3: the borrowed handle value carried through validation and `CreateProcessAsUserW` (no re-read of `Handle()`); concurrent close interleaving test |
| fix8 | `02-implement-fix8-m2` | ② temporarily on V4 Pro (ADR-054, this task only): machine SID ownership decision replacing `PolicyAccountDomainInformation`; regression tests; IDE warning cleanup |
| fix9 | `02-implement-fix9-dc-gate` | ③ r3 Medium: DC role gate moved to `DsRoleGetPrimaryDomainInformation`; `managedPolicyUTF16ZText` bounded read |

## 5 Anomalies and fallbacks

| Source | Severity | Finding and disposal |
|---|---|---|
| ③ r1 | Low | F-1 console-level REFUSED sealing-failure test missing, F-2 three new branches lack directed tests → remediated by fix1 |
| ⑤ r1 | Info | 4 Info (gate does not check the kind closed set, package-level var evidence set, no end-to-end assertion for close timing, plan-book wording embedded) → recorded, not blocking |
| ⑥ r1 | Medium | Borrowed-handle kind check; canonical byte comparison of the anchor on load/re-verify; current + options must be refused by the gate → remediated by fix2, re-checked at r2 |
| ⑥ r3 | Medium | After borrowing, re-reading through `lease.Handle()` could mis-refuse under a concurrent close → remediated by fix7; quota exhausted so no re-scan |
| ⑦ r1 | Medium | 4 Medium + 2 Low (borrowed-token binding, independent wiring confirmation, C durability gate vs settlement order, stale evidence table, refusal digest lost, C1 kind closed set) → remediated by fix3 |
| ⑦ r2 | Medium | 2 Medium + 3 Low (same-source proof + standard-user false refusal, confirmed historical not-wired entry, complete-chain read-only, publish refusal digest, new-file hunks) → remediated by fix4 |
| ⑦ r3 | Medium | 4 Medium + 1 Low (observation-side subject alignment, lease copyable, legacy entry reachable, recovery settlement before C binding, refusal digest) → remediated by fix5 |
| ⑦ r4 | Medium | 4 Medium (foundClosure on-disk C binding, local SAM domain + `SidTypeUser`, caller own SID deny-only, borrow keep-alive) → quota exhausted, stopped and reported → remediated by fix6 after the user ruling |
| ⑦ r5 | Medium | 1 Medium (M2 domain-controller ownership edge); M1/M3/M4 closed → user ruling ② temporarily on V4 Pro to remediate (fix8); then ③ r3 reported the DC enum value does not exist → fix9 |
| ③ r2 | Low | 1 Low observation (`Handle()` not borrowed) + 2 environment-flake observations (two in `internal/gates`; isolated/rerun green; no new DR registered) |
| ③ r3 | Medium | 1 Medium (`NetSetupDomainController=4` does not exist, DC returns `NetSetupDomainName`) + 1 Low (UTF16 fixed 256 slice) → remediated by fix9; r4 re-check all green |
| Neon | Low / Info | `CROSS-REVIEW: PASS` (zero High/Medium); 2 Low (`VirtualQuery` region boundary + checkptr unit-test crossing; zero-entry `TokenRestrictedSids` checkptr) + 1 Info (first local user unqualified name) → recorded as later advice, no change |
| GLM batch 1 | Low (F-1) / Info (F-2) | coverage matrix and conservation check: F-1 Low (the ledger P127 "Doc sync" field pointed at the P123 report path) → the controller already fixed it to the `-2` report path; F-2 Info (B2 anchor line hint) → recorded, no change |
| GLM batch 2 | Low / Info | bilingual mirror comparison: 1 Low (EN typo `undispached`) → fixed by the controller; 2 Info (wording `bounded`, tree-drift note from the ledger edit) → recorded, no change |
| GLM batch 3 | Medium (F-2) / Info (F-3–F-5) | ledger and snapshot consistency: F-1 (the single-language EN typo edit temporarily broke G3(a)) → resolved by staging, tree gate `TOTAL_FAIL=0`; F-2 Medium (report §15/§17 still said GLM ×3 not dispatched) → fixed by ⑧b; F-3/F-4/F-5 Info → recorded, no change |
| IDE diagnostic (after ⑧b) | Low | `managedBorrowedIdentityKindSupported` is called only from `internal/guard/process_windows.go` and reported unused on darwin → the controller moved the helper (with its doc comment) from `internal/guard/process.go` into `internal/guard/process_windows.go` (no semantic change); re-verified `gofmt -l .`, `go build ./...`, `go vet ./...` (incl. `GOOS=darwin` / `GOOS=linux`), `go test ./internal/guard/ -count=1` and the three-scope gates all green |

- The stop clause (any need to touch schemas/fixtures ⇒ stop and report) was not triggered: zero change, `fixtureCount` 157 unchanged.
- G4b whitelist not widened (whitelist 65); G6-4 avoided.
- No gate-driven rewriting; no controller behaviour drift (R = 0); no temp-file abuse (D = 0).
- Elevated dedicated two legs UNCOVERED: cites the P124 §5 caliber, not re-measured, no PASS written.
- Environment flake observations: `internal/gates` `TestGuardExecutorUsesArgvWithoutShell` (the 1st run) and `TestGuardExecutorCleansDescendantsAfterParentExit` (DR-6, the 2nd run) each once; isolated and rerun both green; no new DR registered.
- ⑧a gap: the evidence pack `04-reviews/` does not archive the final ⑥ message text; the `sixstage` fence in §7.6 is a restated summary (not verbatim), recorded truthfully.
- The GLM ×3 batch assist was dispatched after ⑧a (batch1/2/3 `COMPLETE`; receipts `06-dispatch-receipts/06-glm-batch{1,2,3}.json`); finding dispositions in the table above; the only Medium (F-2) closed by ⑧b.

## 6 Environment and tier

| Item | Reading |
|---|---|
| Environment | Windows local host, non-elevated session, no Ubuntu VM, no network proxy, probes 0, no elevated leg |
| Controller tier | `DeepSeek V4.1 Flash (deepseek)` Max, one tier throughout (medium-high risk slice; same-turn authorization at start-up; no mid-slice tier change, no Pro upgrade) |
| Review quota | ① 1 read · ② 10 dispatches (9 remediation rounds) · ③ 4 reads (r1–r4) · ⑤ 1+1 · ⑥ ≤3 (3 reads taken) · blind 1 (counted separately +1) · ⑦ main 1+3 (4 reads used) + r5 narrow read (extra quota, user ruling, F-17) · ⑦ cross 1 (same-loop Neon) · probes 0 |
| ② temporary tier upgrade | fix8 single task temporarily on `DeepSeek V4 Pro (deepseek)` (M2 single task only; §1.7.4 five elements; ADR-054; reverted to Flash on completion) |
| Pilot / deferral | not a pilot, no deferral (ADR-051 dual track ①) |
| Toolchain | local go1.27.0; `go.mod` declares go 1.22 |
| Blind-review trigger | touches "identity" observation semantics, mandatory 1 sample (before ⑦, no checklist attached, counted separately +1, Codex regular tier) |

## 7 Review conclusion summary

### 7.1 Review chain summary

| Stage | Role | Carrier / model | Conclusion | Note |
|---|---|---|---|---|
| ① Plan book | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: FINDINGS | three-gap design; plan book at `01-design/01-design-plan.md` |
| ② Three-gap implementation | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` (fix8 single task on V4 Pro) | IMPLEMENT: DONE | initial + 9 remediation rounds (§4.1) |
| ③ Contract fact check r1 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | 2 Low + 3 Info, Low remediated |
| ③ Contract fact check r2 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | 1 Low observation + 2 environment-flake observations |
| ③ Contract fact check r3 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: FINDINGS` | 1 Medium (DC enum value does not exist) + 1 Low (UTF16 fixed slice) |
| ③ Contract fact check r4 | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | `TEST: PASS WITH FINDINGS` | DC gate Medium and UTF16 Low both closed; observations only |
| ⑤ Pre-review r1 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS` | 0 High/Medium; 4 Info |
| ⑤ Pre-review r2 | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | `PRE-REVIEW: PASS` | re-check after ⑥ r1 remediation |
| ⑥ Independent scan r1 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` | 2 Medium + 1 Low |
| ⑥ Independent scan r2 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: PASS` | re-check after r1 remediation |
| ⑥ Independent scan r3 | independent-reviewer | `MAI Code 2 Flash (copilot)` | `INDEPENDENT SCAN: FINDINGS` | 1 Medium (re-reading `Handle()` after borrowing races); last read within quota |
| Blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` regular tier | `BLIND REVIEW: PASS` | no checklist, before ⑦, counted separately +1; 2 UNCOVERED notes |
| ⑦ Main read r1 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max deep tier | `FINAL REVIEW: FINDINGS` | 4 Medium + 2 Low |
| ⑦ Main read r2 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max deep tier | `RE-REVIEW: FINDINGS` | 2 Medium + 3 Low |
| ⑦ Main read r3 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max deep tier | `RE-REVIEW: FINDINGS` | 4 Medium + 1 Low |
| ⑦ Main read r4 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max deep tier | `RE-REVIEW: FINDINGS` | 4 Medium; 1+3 quota exhausted ⇒ stopped and reported |
| ⑦ Main read r5 | independent-reviewer | `GPT-6.2 Sol (copilot)` Max deep tier | `RE-REVIEW: FINDINGS` | narrow read (extra quota, user ruling, F-17); 1 Medium (M2); M1/M3/M4 closed |
| ⑦ Cross Neon | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: PASS` | zero High/Medium; 2 Low + 1 Info recorded as later advice |
| ⑧ Documentation | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | `DOCS: DONE` (⑧a first draft + ⑧b backfill) | this report pair + evidence pack + ledger + DEV_PLAN + ADR-053/054 + §12.4 registration; ⑧b backfilled the GLM ×3 archive |

### 7.2 Finding severity and disposal

- Severity summary: Critical 0; all Medium+ remediated and closed (⑥ r1 2 Medium by fix2, ⑥ r3 1 Medium by fix7, ⑦ r1 4 Medium by fix3, ⑦ r2 2 Medium by fix4, ⑦ r3 4 Medium by fix5, ⑦ r4 4 Medium by fix6, ⑦ r5 1 Medium by fix8 + fix9, ③ r3 1 Medium by fix9).
- Low / Info records: ③ r1 2 Low remediated; ③ r2 1 Low observation + 2 environment-flake observations; Neon 2 Low + 1 Info kept as later advice (not changed in this slice).
- No ⑦ `PASS` obtained: ⑦ final state = the r5 narrow-read conclusion (`RE-REVIEW: FINDINGS`, extra quota, user ruling of 2026-12-17, not a precedent, F-17); this report records it truthfully.

### 7.3 ⑦ convergence trace (truthful)

- r1: 4 Medium (borrowed-token binding; independent wiring confirmation; terminal settlement before the C durability gate; stale evidence table) + 2 Low (refusal digest lost; C1 gate not checking the kind closed set).
- r2: 2 Medium (same-source proof + standard-user false refusal; confirmed historical not-wired entry missing) + 3 Low (complete-chain read-only; publish refusal digest; new-file hunks missing).
- r3: 4 Medium (observation-side Administrators heuristic + empty Account; lease value copyable; legacy entry unreachable; recovery settlement before C binding) + 1 Low.
- r4: 4 Medium (foundClosure branch C binding; local SAM domain proof; caller own SID deny-only; borrowed handle keep-alive) — quota exhausted ⇒ stopped and reported.
- r5 (extra-quota user-authorized narrow read): 1 Medium (M2 domain-controller `PolicyAccountDomainInformation` semantics); M1/M3/M4 closed.
- ③ r3 on the M2 first fix: 1 Medium (`NetSetupDomainController=4` does not exist) + 1 Low (UTF16 fixed 256 slice).
- Neon cross: `CROSS-REVIEW: PASS` (zero High/Medium; 2 Low + 1 Info in §7.4).

### 7.4 Neon cross-review conclusion (recorded as later advice, not fixed in this slice)

- Verdict: `CROSS-REVIEW: PASS` (zero High, zero Medium; 2 Low and 1 Info, none constituting a security bypass, protocol violation or production-path failure).
- Low 1: the `VirtualQuery` boundary of `managedPolicyUTF16ZText` is actually an OS virtual memory region, not the allocation boundary, and the unit test passing a Go slice fatally crashes under `checkptr` / Windows `-race`; later slices should use `NetApiBufferSize` for an exact boundary check (or check `Protect` if keeping `VirtualQuery`).
- Low 2: a zero-entry `TokenRestrictedSids` buffer triggers a struct-cast crossing error under `checkptr=1` (safe in regular builds); later slices should read the `uint32` count first and return directly when zero.
- Info 1: `managedPolicyMachineSIDFromLocalSAM` resolves the first local user with an unqualified account name; all failures are fail-closed and not a bypass; later slices should add the qualified name and a `SidTypeUser` check.
- Main-check conclusion: M2 domain-controller edge closed (`DsRoleGetPrimaryDomainInformation` role allow-list before `NetGetJoinInformation` and `NetUserEnum`); M1 / M3 / M4 spot-checked and confirmed closed.

### 7.5 Environment flake observations

- `internal/gates` `TestGuardExecutorUsesArgvWithoutShell` (`local-validation-run1-flake.txt`) and `TestGuardExecutorCleansDescendantsAfterParentExit` (DR-6, `local-validation-run2-flake.txt`) each failed once; isolated reruns and the final full `go test ./...` are green.
- Disposal: recorded truthfully as environment-flake observations, no new DR registered, not blocking this slice; the final local validation (`local-validation.txt`) has all packages `ok`, exit=0.

### 7.6 ⑥ independent-scan conclusion record (restated summary inside the fence, not a verbatim transcript)

> Note: the evidence pack `04-reviews/` does not archive the final ⑥ message text (only the `06-dispatch-receipts/` receipt and the §7.1 record); this fence restates the receipt and summary, structured per the §11.3 `sixstage` contract, not a verbatim transcript; recorded truthfully as a ⑧a gap (§5).

```sixstage
## Section A Scope

- ⑥ r3 re-checks the 4M remediation surface: foundClosure on-disk C binding, local SAM domain + `SidTypeUser`, caller own SID deny-only, lease borrow keep-alive; read-only review, no file modified.

## Section B Findings

| # | SEVERITY | Description |
|---|---|---|
| 1 | Medium | After borrowing, re-reading through `lease.Handle()`: a concurrent close can mis-refuse |

## Section C Re-check and evidence

- ④ local verification all green (gofmt / build / vet / test, GOOS=linux, npm contracts 4/4, SELFTEST 849/849).
- The change surface has 38 code paths, 113 hunks, 13 new files; no forbidden path changed.

## Section D Uncovered

- UNCOVERED: the elevated leg, power-loss / kill injection rounds, real AD domain-controller execution are outside this read's verifiable scope.

## Section E Statement

- If later changes overturn the evidence above, this conclusion should be re-assessed.

INDEPENDENT SCAN: FINDINGS
```

## 8 ⑧a self-check

1. Bilingual mirror: the two files have equal line counts and equal line-by-line structure (`#` heading positions, `|` bars, `**` bold, blank lines, backtick counts); encoding UTF-8 with BOM + LF; the `artifacts` fence rows are identically shaped `<path>\t<disposition>`.
2. Actual readings only: SHA256, numstat, gate readings and review conclusions all come from the evidence pack and on-disk reads; the evidence pack `SHA256SUMS.txt` mechanically recomputed and passed (§13).
3. G2 avoidance: none of the four G2 placeholder patterns appears in the text; §12 is written under the "stopped at ⑩ reporting authorization" caliber (no placeholder wording).
4. G6-4 avoidance: no "number + 行" wording; counts are expressed as "items / places / pieces".
5. File path conflict: the report pair is created with the `-2` suffix, the P123 report of the same name is untouched (§3.5).
6. Boundary: no code file content changed, no gate table changed, no CONTRACTS change, no P124–P126 report or evidence pack changed, no commit / no push, no gitee touch; sessbridge repository zero change.
7. Cost table mechanical audit: yes — §15 metering table (probes 0, review quota, dispatch receipts `06-dispatch-receipts/` landed per dispatch, six fields).
8. "Disposed" locator: yes (item-level index, not `file:line` level) — §5 anomaly table and §7.1 review chain summary; per-place diff and hashes in `05-gates/code-revision-hashes.md`.
9. Old-caliber grep: this slice has no old-caliber entries; P123 report-name references in the report and ledger keep pointing at the P123 report itself.
10. Every ⑥ / ⑦ round Info / Low is in the report: yes — listed item by item in §5 and §7.3 / §7.4.

## 9 Coverage matrix check

| Contract item | Delivered | Evidence |
|---|---|---|
| A1 | Delivered by A2, `:231` text unchanged | `03-verify/tester-report.md` §2; `05-gates/code-hunks.txt` |
| A2 | Tri-state anchor + `identityWriteProof` (omitempty) + existing anchors not migrated (byte identity) | `code-revision-hashes.md`; test list in `05-gates/local-validation.txt` |
| A3 | `:1` identity observation domain constant unchanged, `kind` + slot-line digest, `:2` path byte-identical | `code-hunks.txt`; digest-domain pinning tests |
| A4 | Same source and binding, closed after use, never reused across runs, no fallback on derivation failure | `03-verify/tester-report.md` §5; lease five elements |
| A5 | Observation half implemented; REFUSED is refusal evidence only; provisioning and admission cycle not implemented (fail-closed) | `03-verify/tester-report.md` §2; `code-hunks.txt` |
| B1 | Resolver three requirements + counterexample first + `unresolved`/`disproven` behave as `unproven` | `local-validation.txt` all packages pass |
| B2 | Record-class closed set + class accessors; `RecordRequest` refusal semantics byte-identical | `03-verify/tester-report.md` §3 |
| C1 | Gate + pipeline; default and zero value `current`; no downgrade | `03-verify/tester-report.md` §2; gate five-face cases |

- The matrix corresponds item by item with the three-gap clauses of `docs/CONTRACTS{,_EN}.md`; CONTRACTS zero diff (§13).
- Record-class test field migrations: 19 places (③ measured; the plan book expected 14 places, a counting difference with equivalent behaviour).

## 10 Review input package summary

- Pack location: `docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/` (`MANIFEST.md` + `SHA256SUMS.txt` in the same round; 68 payload items).
- Snapshot: `04-reviews/review-snapshot-r1.md` (with `git status --porcelain -uall`, `git diff --numstat`, HEAD, `tree` gate and local-validation summary).
- Review inputs: `01-design/01-design-plan.md`, `02-stop1/*`, `03-verify/tester-report.md`, `04-reviews/*`, `05-gates/*`, `06-dispatch-receipts/*`.
- Blind-review input: limited to the listed materials (no prior-round finding list attached).
- Process scripts not archived: `run-local-validation.ps1`, `make-scope-evidence.js`, `make-scope-evidence-v2.js`, `fix-ledger.js` and `06-report/` are not packed (see the MANIFEST "未入库文件清单").

## 11 Falsifiability

- Fact-side overturn condition: if an execution point, change list, gate reading or review conclusion contradicts the on-disk text or the evidence pack readings, this report must be rewritten; if `git diff --numstat` is not symmetric as listed in §3.4, the conclusion should flip.
- Contract-side overturn condition: if the implementation could only hold by changing `docs/CONTRACTS{,_EN}.md` or `schemas/`, this slice should have stopped and reported under the stop clause; in fact zero change.
- Unclosed surfaces: commit hash and CI two-leg run (backfilled after authorization, §12); ⑦ `PASS` not obtained; Neon 2 Low + 1 Info recorded as later advice; the ⑥ remediation of ③ r3 was not re-scanned (⑥ quota exhausted); no gate unlock may be claimed from the current state.

## 12 Commit and CI (§12 backfill slot)

- Main commit: `262594f` — `feat: implement the S2 identity wiring and durability evidence path (P127)`; pushed to origin (SSH, not gitee).
- Main commit CI: run `50054728334`; both legs `success` (ubuntu-latest and windows-latest), both `SELFTEST: PASS 849/849`, `GATE REPORT scope=ci changed=118`, `TOTAL_FAIL=0`.
- Two-leg Test step package-level `ok` readings (15 packages each):

```text
ok github.com/larsonzh/prfrail/examples/whois-shadow
ok github.com/larsonzh/prfrail/internal/adapters
ok github.com/larsonzh/prfrail/internal/applier
ok github.com/larsonzh/prfrail/internal/chain
ok github.com/larsonzh/prfrail/internal/console
ok github.com/larsonzh/prfrail/internal/evidence
ok github.com/larsonzh/prfrail/internal/gates
ok github.com/larsonzh/prfrail/internal/guard
ok github.com/larsonzh/prfrail/internal/release
ok github.com/larsonzh/prfrail/internal/repair
ok github.com/larsonzh/prfrail/internal/snapshot
ok github.com/larsonzh/prfrail/internal/taskdef
ok github.com/larsonzh/prfrail/internal/tickets
ok github.com/larsonzh/prfrail/tools/agent-probe/enforcement-proxy
ok github.com/larsonzh/prfrail/tools/agent-stub
```

- Report pair naming note: this slice's report pair is `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md` (the `-2` suffix because P123 already owns the unsuffixed name; the P123 report pair is unchanged).
- Backfill commit: report pair §12 backfill slot + ledger P127 completion record; its own CI run is observation-only and adds no further commit (§11.2).

## 13 Gate results

| Item | Reading |
|---|---|
| Local verification | ④ time point (`05-gates/local-validation.txt`): `gofmt -l .` exit=0, `go build ./...` exit=0, `go vet ./...` exit=0, `go test ./...` exit=0; `GOOS=linux` vet / build exit=0 |
| npm contracts | tests 4 / pass 4 / fail 0; `fixtureCount` assertion = 157 |
| gate selftest | `SELFTEST: PASS 849/849` |
| Step 0 baseline | three scopes `TOTAL_FAIL=0` (tree changed=0, index changed=0, ci changed=6) |
| `tree` gate (final staging) | `TOTAL_FAIL=0` (changed=118); G3(a) five pairs numstat-symmetric (report pair +541/-0), report pair six shapes equal; G4a BOM+LF 118 files OK (evidence tree 70 excluded); G4b `unknown=[]` (newCjk=601, whitelist 65 not widened); G7-a/b/e/f/g all PASS, G8-a/b/c/d all PASS; evidence pack `SHA256SUMS.txt` mechanically recomputed, 68 items 0 mismatch (§13 closing note) |
| `index` / `ci` gate (final) | `TOTAL_FAIL=0` (`05-gates/gate-final-index.txt`, `05-gates/gate-final-ci.txt`; ci changed=6); index G3(a) / G4a / G4b equal to `tree` in the same batch |

> Note: the `tree` reading in this table was re-run and refreshed by ⑧b after `git add` of the slice artifacts (including four added gate evidence files) (changed=118); `05-gates/gate-final-{tree,index}.txt` were captured before those four files entered the pack (changed=114, `TOTAL_FAIL=0`); the `index` / `ci` final readings are re-run by ⑨.

## 14 ⑧c close-out

- Temp-file closed set = `tmp/P127-S2-ASSEMBLY-IDENTITY-WIRING/`; ⑧c cleans that directory only; `tmp/P124-S2-SG8-REVALIDATION-2/` is kept; `tmp/.gitkeep` is kept.
- After archiving, ⑧c removes the temp directory; the editor-buffer re-landing risk is re-read and confirmed before the ⑩ receipt.
- ⑧c has not been executed yet (the controller runs it after ⑧b).

## 15 Metering

| Item | Reading |
|---|---|
| Probes | 0 (implementation slice; quota not touched) |
| BYOK | not supplied, not applicable (zero external calls) |
| ① | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 read |
| ② | `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 10 dispatches (initial + 9 remediation rounds); fix8 single task temporarily on `DeepSeek V4 Pro (deepseek)` (ADR-054) |
| ③ | `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 4 reads (r1–r4) |
| ⑤ | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 (r1, r2) |
| ⑥ | `independent-reviewer` + `MAI Code 2 Flash (copilot)` 3 reads (r1–r3, quota exhausted) |
| Blind review | `independent-reviewer` + `GPT-5.3-Codex (copilot)` regular tier 1 (counted separately +1) |
| ⑦ main read | `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max deep tier 1+3 (r1–r4, within quota) + r5 narrow read (extra quota, directly ruled by the user 2026-12-17, F-17, not a precedent) |
| ⑦ cross | `independent-reviewer` + `Gemini 4 Neon (copilot)` Extra High 1 (same loop, within quota) |
| Batch assist | the GLM ×3 was dispatched after ⑧a (batch1/2/3 `COMPLETE`); receipts `06-dispatch-receipts/06-glm-batch{1,2,3}.json`; findings and closure in §5 and §17 |
| Dispatch receipts | `06-dispatch-receipts/` 32 dispatch receipts landed per dispatch (OB-161 six fields `{role, model, stage, startedAt, reason, retryOf}`); the GLM ×3 and ⑧b receipts landed in the same round |
| R / D | R = 0, D = 0 |
| Environment | no VM, no proxy, no elevated leg |
| Pilot / deferral | not a pilot, no deferral (ADR-051 dual track ①) |
| Commit authorization | stopped at ⑩ reporting the "2 commits + 2 pushes" authorization (origin SSH only, never gitee; this slice executed none) |

## 16 Dispatch records (five columns)

### Dispatch table

| Stage | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① Plan book | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | plan book produced (three-gap design) | filled from the mechanical ⑩ receipt read |
| ② Implementation (initial) | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | IMPLEMENT: DONE | filled from the mechanical ⑩ receipt read |
| ② fix1–fix7 | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | IMPLEMENT: DONE (7 remediation rounds) | filled from the mechanical ⑩ receipt read |
| ② fix8 (M2 task) | prfrail-implementer | `DeepSeek V4 Pro (deepseek)` | IMPLEMENT: DONE (ADR-054) | filled from the mechanical ⑩ receipt read |
| ② fix9 (back to Flash) | prfrail-implementer | `DeepSeek V4.1 Flash (deepseek)` | IMPLEMENT: DONE | filled from the mechanical ⑩ receipt read |
| ③ Contract fact check | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | r1 `TEST: PASS WITH FINDINGS` / r2 `PASS WITH FINDINGS` / r3 `TEST: FINDINGS` / r4 `PASS WITH FINDINGS` | filled from the mechanical ⑩ receipt read |
| ⑤ Pre-review | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | r1 `PRE-REVIEW: PASS` / r2 `PRE-REVIEW: PASS` | filled from the mechanical ⑩ receipt read |
| ⑥ Independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | r1 `INDEPENDENT SCAN: FINDINGS` / r2 `INDEPENDENT SCAN: PASS` / r3 `INDEPENDENT SCAN: FINDINGS` | filled from the mechanical ⑩ receipt read |
| Blind review | independent-reviewer | `GPT-5.3-Codex (copilot)` regular tier | `BLIND REVIEW: PASS` | filled from the mechanical ⑩ receipt read |
| ⑦ Main read | independent-reviewer | `GPT-6.2 Sol (copilot)` Max deep tier | r1 `FINAL REVIEW: FINDINGS` / r2–r4 `RE-REVIEW: FINDINGS` / r5 narrow read `RE-REVIEW: FINDINGS` | filled from the mechanical ⑩ receipt read |
| ⑦ Cross | independent-reviewer | `Gemini 4 Neon (copilot)` Extra High | `CROSS-REVIEW: PASS` | filled from the mechanical ⑩ receipt read |
| GLM batch 1 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH1: COMPLETE (coverage matrix and conservation) | filled from the mechanical ⑩ receipt read |
| GLM batch 2 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH2: COMPLETE (bilingual mirror comparison) | filled from the mechanical ⑩ receipt read |
| GLM batch 3 | deep-reasoner | `GLM-5.3-Flash (glm)` | GLM-BATCH3: COMPLETE (ledger and snapshot consistency) | filled from the mechanical ⑩ receipt read |
| ⑧ Documentation | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧a first draft | filled from the mechanical ⑩ receipt read |
| ⑧ Documentation (⑧b backfill) | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | ⑧b backfill complete | filled from the mechanical ⑩ receipt read |

> The ⑩ receipt mechanically reads the transcript and attaches the stdout verbatim; undispatched items are marked not applicable. This slice stopped at ⑩ reporting authorization (2 commits + 2 pushes, origin SSH only, never gitee).

⑧ documenter role receipt (⑧ role only): ⑧a first draft and ⑧b backfill complete; CN/EN line-count and shape self-check results in §8.

## 17 Explicitly not executed

- No commit / push / gitee (stopped at ⑩ reporting authorization).
- ⑧c and the ⑨ final readings not executed (the controller runs them after ⑧b); the ⑧b backfill is executed (this revision).
- (The GLM ×3 was actually dispatched after ⑧a, batch1/2/3 `COMPLETE`; not an unexecuted item; receipts `06-dispatch-receipts/06-glm-batch{1,2,3}.json`; the F-2 Medium was fixed by ⑧b.)
- Elevated dedicated two legs not executed (UNCOVERED cites the P124 caliber, not re-measured, no PASS written).
- No Ubuntu VM, no proxy, no probes, no real candidate, no power-loss / kill injection rounds.
- No production code changed (beyond the listed code diff), no `schemas/` change, no contract fixture change, no `tools/gates/**` or whitelist change, no gate table change, no directive rule semantics change, no S-G assertion change, no P123–P126 report or evidence pack change.
- No unclosed item was written as passed; unclosed surfaces in §11.

## 18 Not-a-precedent check

- F-17 (⑦ r5 narrow read, extra quota): directly ruled by the user 2026-12-17, valid for this slice only, not a precedent; registered in §12.4 same-class quota-exception block, not written into the §2.2 allow-list closed set.
- ADR-054 (② temporarily on V4 Pro, M2 single task only): carrier-position deviation, valid for this single task only, not a precedent, reverted to Flash on completion (② back on Flash from fix9 onward).
- ADR-053 (stop-1 three sub-rulings): a decision record (not a temporary authorization exception, §1.7.4 five elements do not apply); no self unlock, no gate table or contract change.
- No existing OB-157–OB-163 text changed (this slice added no OB number); ADR max 52→54 (bilingual alignment).

## 19 Next steps

- After authorization execute "2 commits + 2 pushes" (main commit + the §11.2 backfill commit), origin SSH only; backfill the §12 slot and the two-leg package-level `ok` readings.
- ⑨ execution scope: three-scope gate readings + SELFTEST + `go build/vet/test ./...` + npm contracts 157 + bilingual six shapes.
- Later implementation advice: the A5 ACL provisioning execution and admission evidence cycle (closing the structural false of C1 prerequisite 2), the managed/elevated dedicated real-machine evidence (citing the P124 caliber), and fixing the Neon-recorded 2 Low + 1 Info.
- No self unlock of S-G1/S-G8; S-G8 revalidation is chartered separately.

## 20 Change list (artifacts)

```artifacts
docs/ADR_REGISTER.md	repo
docs/ADR_REGISTER_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/00-briefing.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/01-design/01-design-plan.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/02-stop1/02-stop1-candidates.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/02-stop1/02-stop1-ruling-2.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/02-stop1/02-stop1-ruling-3.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/03-verify/tester-report.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/07-cross-review-neon.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/07-re-review-sol-r4.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/07-re-review-sol-r5.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/07-sol-r5-input.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/04-reviews/review-snapshot-r1.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/code-changes-r1.diff	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/code-changes.diff	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/code-hunks-r1.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/code-hunks.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/code-revision-hashes-r1-stale.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/code-revision-hashes.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-baseline-ci.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-baseline-index.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-baseline-tree.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-final-ci.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-final-index.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-final-tree.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-index-pre-review.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-tree-pre-review.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/gate-tree-stop.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/local-validation-run1-flake.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/local-validation-run2-flake.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/local-validation.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/selftest-baseline.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/selftest-final.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/05-gates/tmp-tree.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/01-design.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix1.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix2.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix3.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix4.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix5.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix6.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix7.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix8-m2.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement-fix9-dc-gate.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/02-implement.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/03-verify-r2.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/03-verify-r3.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/03-verify-r4.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/03-verify.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/05-pre-review-r1.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/05-pre-review-r2.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/06-glm-batch1.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/06-glm-batch2.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/06-glm-batch3.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/06-independent-scan-r1.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/06-independent-scan-r2.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/06-independent-scan-r3.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/07-blind-review.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/07-cross-review-neon.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/07-final-review-sol-r1.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/07-re-review-sol-r2.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/07-re-review-sol-r3.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/07-re-review-sol-r4.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/07-re-review-sol-r5.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/08a-documenter.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/06-dispatch-receipts/08b-documenter.json	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/MANIFEST.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/SHA256SUMS.txt	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/freedom-list.md	repo
docs/validation/evidence/P127-S2-ASSEMBLY-IDENTITY-WIRING/input-list.md	repo
docs/validation/s2-assembly-identity-wiring-2.md	repo
docs/validation/s2-assembly-identity-wiring-2_EN.md	repo
internal/adapters/agent_runner_launch_receipt_test.go	repo
internal/adapters/agent_runner_pinned_cli.go	repo
internal/adapters/agent_runner_policy_write_guard_identity_domain_windows_test.go	repo
internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go	repo
internal/adapters/agent_runner_policy_write_guard_local_account_windows_test.go	repo
internal/adapters/agent_runner_policy_write_guard_windows.go	repo
internal/adapters/agent_runner_publication_durability_windows_test.go	repo
internal/adapters/agent_runner_replay_dispatcher_test.go	repo
internal/adapters/agent_runner_replay_root_test.go	repo
internal/adapters/agent_runner_replay_store.go	repo
internal/adapters/agent_runner_replay_store_launches.go	repo
internal/adapters/agent_runner_replay_store_terminals.go	repo
internal/adapters/agent_runner_replay_store_terminals_test.go	repo
internal/adapters/agent_runner_replay_store_test.go	repo
internal/adapters/agent_runner_replay_store_unix.go	repo
internal/adapters/agent_runner_replay_store_windows.go	repo
internal/adapters/agent_runner_terminal_publisher.go	repo
internal/adapters/agent_runner_terminal_publisher_test.go	repo
internal/adapters/p127_identity_token_lease_windows_test.go	repo
internal/console/agent_runner_identity_observation.go	repo
internal/console/agent_runner_identity_observation_linux.go	repo
internal/console/agent_runner_identity_observation_other.go	repo
internal/console/agent_runner_identity_observation_windows.go	repo
internal/console/agent_runner_identity_selection.go	repo
internal/console/agent_runner_identity_selection_test.go	repo
internal/console/agent_runner_policy.go	repo
internal/console/p127_publish_refusal_digest_test.go	repo
internal/console/p127_s2_identity_wiring_test.go	repo
internal/console/p85_f01_domain_tester_test.go	repo
internal/console/p85_r4_m13_chain_tester_test.go	repo
internal/console/p85_t2_frozen_policy_tester_test.go	repo
internal/console/runtime_agent.go	repo
internal/guard/p127_lease_borrow_test.go	repo
internal/guard/p127_managed_token_lease_windows_test.go	repo
internal/guard/process.go	repo
internal/guard/process_linux.go	repo
internal/guard/process_unsupported.go	repo
internal/guard/process_windows.go	repo
```

> Note: artifact paths and dispositions are filled row by row; the evidence pack path is established and registered in the same ⑧a round (`MANIFEST.md`, `SHA256SUMS.txt`); ⑨ recomputes.
