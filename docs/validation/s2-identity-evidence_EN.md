# Report: S2-IDENTITY-EVIDENCE (the managed identity enters the frozen anchor · contract first · stopped at ⑩ uncommitted)

- Slice: `P120` · class `[SLICE]` · size M · contract revision + conditional implementation · medium-high risk
- Date: 2026-12-10 · controller = `DeepSeek V4 Pro (deepseek)` Max, one tier throughout

## 1 Conclusion

- Goal met: the identity observation domain `:1` enters the machine contract, the ACL provisioning discipline joins the narrative, 11 fixtures are added, and the implementation surface is minimal.
- Contract first: `docs/CONTRACTS{,_EN}.md` changed first, code and tests after; zero change under `schemas/**` and no third domain.
- S-G1/S-G8 stay locked: the ADR-044 condition (c) continues, zero S-G assertion rewrite, probes 0.
- Review chain ①⑤⑥⑦ all green: ⑤ r1 PASS, ⑥ three reads ending PASS, ⑦ four reads ending PASS, and the blind-review 1 High judged "not a defect" by ⑦.
- Counts: R = 0, D = 0; this slice stops at ⑩ without commit or push.

## 2 Stop-1 ruling transcription (the user, 2026-12-10)

| Candidate | Ruling |
|---|---|
| a | Option A (additive new domain): the domain string proofrail:agent-runner-policy-write-guard-identity:1\n; the four-slot domain :2 and the cross-version inequality sentence stay byte-identical; the Shape paragraph and the C6 paragraph each gain an additive reference sentence; the ACL evidence folds into the narrative without a third domain; the :228 platform-equivalence wording may not be weakened; option B is not taken |
| b | Minimal implementation surface: domain constant + pinned tests; the four-slot three-half planes / anchor DTO / guard stay untouched; a forced change to the four-slot chain stops and reports the end state |
| c | No new schema (store-local, never on the wire); fixtures gain positives + negatives + the A-neg counterexample; the existing 17 fixtures keep their semantics |
| d | Confirmed non-pilot and no deferral registration needed (the ADR-051 track-① sequence is closed); the ⑩ report cites ADR-051 as it stands |
| e | Model and round roster confirmed as recorded: ①⑤ 1+1; ②③⑧ Flash; ⑥ ≤3 mandatory; ⑦ Sol Max 1+3 + Neon Extra High cross 1; blind review 1; GLM batch4; probes 0; no mid-slice tier change |
| Discipline restated | Do not change directive v1.96, the gate table or docs/SECURITY.md; do not unlock S-G1/S-G8; no commit / push; the ⑩ stop requests authorization for "2 commit + 2 push" (origin SSH only, never gitee); the stop conditions match the start-up message |

## 3 Implementation and changes

- Four contract edits (CN and EN sentence-equivalent): the new domain paragraph (the identity observation domain `:1` coexists with the four-slot digest domain `:2`), the ACL provisioning narrative paragraph, the frozen-anchor Shape additive sentence, and the C6 activation-semantics additive sentence.
- Go side: `internal/adapters/agent_runner_policy_write_guard_domain.go` gains the domain constant (the existing `:20` constant is untouched) plus 3 pinned test functions (new domain constant / kind-token binding / non-current platform refusal).
- Count accounting: ruling b's "1–2 pinned tests" counts by test function = 3, the minimal pinned shape for three facts, confirmed by ⑦ r2 and recorded here as it stands.
- Semantic layer: `tools/contracts/semantic.js` gains the top-level `identityWriteGuard` rule with a five-member error-string closed set; 11 fixtures are added (4 positive, 7 negative) and `fixtureCount` moves 146→157.
- The existing 146 fixtures keep byte-level semantics; new entries are appended at the tail only.
- Production wiring boundary: the `:1` domain is declaration-only in this slice, and frozen-anchor assembly and re-verification still use only the four-slot domain `:2` (stated in the contract sentence).

## 4 Review-chain record

| Stage | Conclusion | Rounds and rework |
|---|---|---|
| ① architecture | DESIGN: DONE | 1 round; the design was delivered before stop 1 |
| GLM batch1–4 | DONE | 4 batches; batch4 = the MANIFEST draft |
| ② implementation | IMPLEMENT: DONE | contract + code + semantic layer + fixtures |
| ③ test | TEST: PASS WITH FINDINGS | 5 Info/Low items; F4 closed by the ⑦ r1 rework |
| ⑤ pre-review r1 | PRE-REVIEW: PASS | first-read pass; quota 1 of 2 used |
| ⑥ independent scan r1 | INDEPENDENT SCAN: FINDINGS | 2 Low (missing rights / unix assertion) → rework |
| ⑥ independent scan r2 | INDEPENDENT SCAN: FINDINGS | 1 Low (explicit null bypass) → rework |
| ⑥ independent scan r3 | INDEPENDENT SCAN: PASS | closed on the third read; the five sections are transcribed below |
| blind review | BLIND: FINDINGS | 1 High + 1 Medium + 1 Low; the High was judged not a defect by ⑦ |
| ⑦ main read r1 | FINAL REVIEW: FINDINGS | 4 Medium + 2 Low |
| ⑦ main read r2 | RE-REVIEW: FINDINGS | 1 Medium + 1 Low; M1/M2/M4/L5/L6 CLOSED, M3 PARTIAL |
| ⑦ main read r3 | RE-REVIEW: FINDINGS | 1 Low (ambiguous test comment) |
| ⑦ main read r4 | RE-REVIEW: PASS | narrowed read; findings NONE |
| ⑦ Neon cross | CROSS-REVIEW: FINDINGS | 3 Low items remediated |

- Rework mapping: B-MEDIUM (closed-set positives) CLOSED; B-LOW (count arithmetic) CLOSED; M1 CLOSED; M2 CLOSED; M3 CLOSED (confirmed by r3); M4 CLOSED; L5 CLOSED; L6 CLOSED (count accounting in §3); the Neon three LOW items CLOSED.

The five sections and the conclusion line of ⑥ r3 are transcribed verbatim below; text outside the fence is not part of the transcription:

```sixstage
## Section A

`INDEPENDENT SCAN: PASS`

## Section B

NONE

## Section C

- LOW-1 is closed: a missing key follows the hasOwnProperty branch and returns; null, arrays and other non-objects return after a single domain-mismatch (semantic.js#L419).
- The null negative case has landed, and the expectation is exactly ["identity-write-guard.domain-mismatch"] (semantic-rules.json#L6469).
- npm test: all 4 tests pass, 0 failures; the fixture-total assertion is 154.
- Full-directory deep comparison: baseline 146 / working tree 154; the existing 146 missing-key fixture objects are conserved item by item.
- Go package tests pass; the P120 additive-domain and Windows mismatch focused tests pass; gofmt emits nothing; gates tree TOTAL_FAIL=0 and G4b unknown=[].
- Three on-disk test anchors have been checked.

## Section D

- Mutation reasoning was done: replacing the missing-key test with observation === undefined || observation === null makes the real null negative case return an empty error under in-memory mutation, which cannot satisfy the expectation.
- Under the current implementation the null negative case returns domain-mismatch directly; the missing-key path produces no error.
- Counterexample conditions: the null fixture gains zero or extra errors, any existing fixture changes, a missing-key fixture produces a semantic error, or the domain constant drifts.

## Section E

This Windows host cannot really execute the Unix tests whose build tag is linux; that file only received a disk-level read and a wording-assertion recheck. The Windows and shared P120 tests were really executed.

INDEPENDENT SCAN: PASS
```

## 5 Change summary and freedom degrees

- F-1 contract extension shape (domain / vector / version / relation to the VM equivalence sentence) recommended by ① and ruled at stop 1; judged in-bounds.
- F-2 implementation surface assessed by ① and ruled at stop 1, minimal surface taken; judged in-bounds.
- F-3 schemas and fixtures surface assessed by ① and ruled at stop 1, no new schema; judged in-bounds.
- F-4 this slice is not a pilot and the ADR-051 track-① sequence is closed; judged in-bounds.
- F-5 model and rounds fixed at start-up, one Max tier throughout, no mid-slice tier change; judged in-bounds.
- F-6 temp directory tmp/P120-S2-IDENTITY-EVIDENCE/ is add-only until ⑧c; judged in-bounds.
- F-7 S-G1/S-G8 stay locked, probes 0; judged in-bounds.
- F-8 no commit / push, origin only, never gitee; judged in-bounds.
- F-9 minimal-surface preservation across rework rounds: rework stayed inside contract wording, semantic-layer rules, fixtures and test comments, with no implementation-surface growth; judged in-bounds.

## 6 Environment limits and honest declarations

- The Linux half cannot be executed on this host: the compile face passes under `GOOS=linux go vet` and the execution face is covered by the CI ubuntu leg.
- This host has no elevated privileges: the identity-related existing tests skip by class, while the three new tests actually ran and passed.
- The `:1` domain is declaration-only here and produces no digest; production sealing and re-verification still use only the four-slot domain.
- `schemas/` measures 38 (disk count, matching the ① design).
- The blind-review carrier is the standard Codex tier; the ⑦ main read Sol Max and the Neon Extra High leg share one ring.
- IDE warning registration: `identityTestSealDirectory` in the P115 file `internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go:231` is package-wide dead code with zero call sites (the other occurrences are comments or the `...ForDedicatedSubject` / `...ForManagedSubject` longer names); the user confirmed the true positive on 2026-12-11, this slice does not touch that file, and its removal joins the sub-slice 4 `S2-SG8-REVALIDATION` must-fix list (not handled here; the same caliber is already registered from P117).

## 7 Mechanical readings and gates

- SELFTEST: `SELFTEST: PASS 849/849`.
- Three scopes (final): tree `changed=39` `TOTAL_FAIL=0`; index `changed=39` `TOTAL_FAIL=0`; ci `changed=4` `TOTAL_FAIL=0`.
- G3(a) bilingual symmetry: the contract pair +6/-2, the DEV_PLAN pair +1/-1, the ledger pair +19/-0, the report pair +204/-0.
- G4b `newCjk=584 unknown=[]` (tree / index identical); G7-b 76 artifact rows all resolvable; G7-f both sixstage fences compliant; G7-g the ③ dispatch row hits in both reports; G8-b the evidence pack self-consistent (1 pack).
- Contract suite: npm 4/4 pass; `fixtureCount=157` (146 existing + 11 added).
- Go: `go test ./...` 15 packages ok, FAIL 0; gofmt / build / vet clean.
- Frozen-anchor conservation: all six `frozen` anchors of verify-4 read true; the single-line probe missing `semanticPin.domainConst` is due to the two-line constant spelling, the disk truth is correct (the JS and Go domain literals are byte-identical).
- Encoding: all 39 staged files pass G4a (.md BOM+LF, .go/.js/.json/.txt without BOM + LF, zero CR); the report pair mirrors line by line at 204/204 with zero mismatch.

## 8 Boundary zero-touch declaration

- Directive v1.96, the s1-exit gate table, `docs/SECURITY.md`, `schemas/`, README, `CHECKLIST_v100` and earlier, the P112–P118 reports and evidence packs, and the whole sessbridge repository are untouched; zero S-G assertion rewrite.

## 9 Write-back check

- Ledger `docs/t027/REMAINING_SLICES{,_EN}.md` P120 status: in progress, closed by ⑧b backfill.
- `docs/DEV_PLAN.md` P1.9: this slice changes no wording, pointer check only.
- This report pair: CI and gate final values backfilled after ⑧b.

## 10 Change inventory (artifacts)

```artifacts
docs/CONTRACTS.md	repo
docs/CONTRACTS_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
internal/adapters/agent_runner_policy_write_guard_domain.go	repo
internal/adapters/agent_runner_policy_write_guard_identity_domain_test.go	repo
internal/adapters/agent_runner_policy_write_guard_identity_domain_unix_test.go	repo
internal/adapters/agent_runner_policy_write_guard_identity_domain_windows_test.go	repo
testdata/contracts/invalid/semantic-rules.json	repo
testdata/contracts/valid/semantic-scenarios.json	repo
tools/contracts/contracts.test.js	repo
tools/contracts/semantic.js	repo
docs/validation/s2-identity-evidence.md	repo
docs/validation/s2-identity-evidence_EN.md	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/00-briefing.md	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/01-proposal/01-proposal.md	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/02-stop1-ruling.md	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/03-test/03-tester-report.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/05-pre-review-r1.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/06-scan-r1.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/06-scan-r2.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/06-scan-r3.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/06-blind-review.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/07-sol-r1.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/07-sol-r2.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/07-sol-r3.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/07-sol-r4.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/04-reviews/07-neon-cross.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/05-mechanical/gates-selftest.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/05-mechanical/gates-tree11.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/05-mechanical/go-test.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/05-mechanical/npm-test.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/05-mechanical/verify4-out3.txt	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/freedom-list.md	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/input-list.md	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/MANIFEST.md	repo
docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/SHA256SUMS.txt	repo
tmp/P120-S2-IDENTITY-EVIDENCE/	local-only
```

- repo rows = the 12 changed files of this slice + the report pair + the 23 evidence-pack files; the local-only row = the temp process directory.

## 11 Dispatch record

### Dispatch table

| Stage | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① | deep-reasoner | DeepSeek V4 Pro (deepseek) | DESIGN: DONE | controller-registered |
| GLM ×4 | glm | GLM (qualified name unregistered) | batch4 = the MANIFEST draft | controller-registered |
| ② | prfrail-implementer | DeepSeek V4.1 Flash (deepseek) | IMPLEMENT: DONE | controller-registered |
| ③ | prfrail-tester | DeepSeek V4.1 Flash (deepseek) | TEST: PASS WITH FINDINGS | controller-registered |
| ⑤ | deep-reasoner | DeepSeek V4 Pro (deepseek) | PRE-REVIEW: PASS | controller-registered |
| ⑥ (three reads) | independent-reviewer | MAI Code 2 Flash (copilot) | INDEPENDENT SCAN: PASS | controller-registered |
| blind review | independent-reviewer | GPT-5.3-Codex (copilot) | BLIND: FINDINGS | controller-registered |
| ⑦ main read (four reads) | independent-reviewer | GPT-6.2 Sol (copilot) Max | RE-REVIEW: PASS | controller-registered |
| ⑦ cross | independent-reviewer | Gemini 4 Neon (copilot) Extra High | CROSS-REVIEW: FINDINGS | controller-registered |
| ⑧ | prfrail-documenter | DeepSeek V4.1 Flash (deepseek) | DOCS: DONE | controller-registered |

- This session's debug-log measurement: models.json returns 0 hits for runSubagent / agentName / arguments, so the transcript is physically unavailable; the dispatch-table agentName column is registered by the controller from the dispatch record and is not mechanically verified (the §13.2.2 exemption condition holds).

## 12 Commit and CI

- The main commit `7b9038c` (feat, 39 files) is pushed to origin (04a0661..7b9038c, SSH, never gitee).
- CI run `48627799775`: attempt 1 red on the ubuntu `Test` leg (`TestAgentRunnerPinnedCLIChildEnvKeepsTheEvidenceDir` TempDir cleanup flake, registered as DR-22) with the windows leg green; `gh run rerun --failed` made attempt 2 green on both legs.
- attempt 2 hard evidence on both legs: `SELFTEST: PASS 849/849` on both, `GATE REPORT scope=ci changed=39`, `TOTAL_FAIL=0`; package ok: ubuntu Test 15 + Race 6, windows Test 15, FAIL 0 (the windows readings come from attempt 1, whose Test/Gates passed first-run and were not re-run).
- The backfill commit (these 4 docs-only files) is observed per §11.2 without a further commit; the backfill change set (4 files) gates: tree/index `changed=4`, `TOTAL_FAIL=0`, G4b `newCjk=185 unknown=[]`, and the G3(a) two pairs symmetric at +4/-2.

SLICE: READY_FOR_REVIEW
