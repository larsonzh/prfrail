# P133 ⑦ narrowed re-review input r3 (after fix10a + fix10b)

- Input package version: 2026-12-21 post-fix10 working-tree snapshot.
- Repo: `d:\LZProjects\prfrail`.
- Scope of this round: **narrowed** re-review — verify closure of previously reported r2 findings only (Sol r2 #1–#8); do not re-review the full slice.
- Fix diff (r2 → r3, 6 files): `tmp/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-fix-diff-r2-to-r3.patch` (68826 bytes, LF).
- Full latest diff (reference only if needed): `tmp/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-diff-r3.patch`.
- Changed files in fix diff (sha256 after fix10):
  - `internal/adapters/p133_admission_proof_windows_test.go` `A9BBBE0A323F904D8A636B9B1A71E61FEC9BCF53E64E10D4061491756D298EB8`
  - `internal/console/agent_runner_admission_state.go` `B226DBC75CD458901AE14A13860BD238ECBDE0608ED5C3FEBE26517ADAF2D8A7`
  - `internal/console/agent_runner_admission_state_test.go` `80F40A48DD016307444516661ED830A7281805376FE329F4392B4E213E484BFC`
  - `internal/console/agent_runner_admission_state_windows.go` `25801D08C26C992456561AA4B5B2685E2DB4CA9B94ACFFA67E7E34B87E8FE65F`
  - `internal/console/agent_runner_admission_state_windows_test.go` `D28064771002BADB5B15CE3F40085704A4030B4FC021627C0847EEFC86AFBD49`
  - `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1` `0299BAD296BA8AACD47DB9F43EC976AD458A7D17DAB0E5830AD4C7091EE20DEA`

## Prior r2 findings to verify (only these closure paths)

1. High (Sol r2 #1): witness digest computed at Step 7 by re-reading proofPath instead of captured at proof serialization; residual producer snapshot gap.
2. Medium (Sol r2 #2): path check not bound to actual I/O object; fixed three-level only, higher reparse ancestors, script/Go default path mismatch.
3. Medium (Sol r2 #3): script `ReadAllBytes` after size precheck -> 256 KiB not a hard read bound.
4. Medium (Sol r2 #4): Go/PS acceptance sets diverge (invalid path characters; >7 fractional timestamp digits; PS exact key/enum ordinal comparisons).
5. Medium (Sol r2 #5): overlapping-run risk: non-atomic realTree/outDir creation, cleanup not owner-verified, cleanup after explicit deletion still active.
6. Medium (Sol r2 #6): production parsing chain test only checks any error/short name; must pin operator rejection reason, use real bounded reader in counter, add control toggling only operator SID.
7. Low (Sol r2 #7): refusal-proof script assertion matched any error containing "refusal"; must match exact dedicated diagnosis.
8. Low (Sol r2 #8): second `-Set` used identical proof/witness; could not distinguish real replace from preserved old value.

## Remediation summary (fix10a + fix10b; materialized by main agent)

- Producer digest: Step 3 serializes proof once (`p133ProofRawJSON`), hashes those exact bytes, writes them; Step 7 witness uses the stored digest via `p133WriteAdmissionWitnessDigest`, never re-reads proofPath. Contract regression `witness for proof A refuses proof B` covers post-write mutation refusal; `TestP133AdmissionWitnessForDigestWindows` pins digest provenance.
- Path/object binding: Go reader checks all existing ancestors to volume root for reparse, requires regular file, and verifies `GetFinalPathNameByHandleW` final path equals expected path; PS script default path uses only `$env:LOCALAPPDATA` (no fallback), checks all ancestors to root, and uses an Add-Type CreateFileW/GetFinalPathNameByHandleW helper to verify parent/temp/state final paths before/after I/O (Set/Clear/Status); unable to bind => fail-closed.
- Read bound: PS `Read-P133JsonDocumentWithBytes` uses one FileStream loop reading at most 262145 bytes, rejects >262144, parses/hashes same bytes; Go reader still `io.LimitReader(byteBound+1)`.
- Closed-set parity: Go explicit timestamp regex (1–7 fractional digits, uppercase Z) + RFC3339 parse and Windows path segment rules (invalid chars, control chars, trailing dot/space, reserved device names, `.`/`..`); PS same regex (TryParseExact) and explicit segment validation before GetFullPath; exact key/enum comparisons use Ordinal; SID comparisons keep OrdinalIgnoreCase.
- Exclusive ownership/cleanup: realTree via `os.Mkdir` (exists => fail preserving scene), unique run token marker; outDir via `os.Mkdir(baseOutDir/run-<UTC>)` (no deletion of old runs); cleanup verifies token marker, skips when preserveScene/removedByTest; normal explicit delete sets removedByTest disabling later cleanup; seal cleanup also skips removedByTest/missing; failure revert leaves deletion to owner-verified outer cleanup.
- Production parsing test: asserts exact `admission state: subjectSid names the current operator`, control with only currentOperatorSID changed returns nil, read counter wraps real `readAgentRunnerAdmissionStateFileBounded` and asserts reads==1.
- Refusal exact diagnosis: `p133RequireRefusalProofError` asserts full message `a refusal proof is refusal evidence only; it can never be installed as admission state`.
- Overwrite distinction: second `-Set` uses a second valid proof with different time/digests and matching witness; reads final state and asserts takenAtUtc + both digests updated; `-Status` valid.

## Materialized final local readings (main agent runs after fix10)

- `gofmt -l .`: empty; `go build ./...`, `go vet ./...`, `GOOS=linux go vet ./...`: exit 0.
- `go test -count=1 ./...`: exit 0; log `tmp/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-go-test-final.txt` (adapters ok 370.998s, console ok 42.749s).
- `tools/contracts npm test`: exit 0, 4/4 pass, fixtureCount=157 assertion (log `04-npm-contracts-final.txt`).
- `TestP133AdmissionProofWindows`: SKIP (explicit opt-in unset; non-elevated session); elevated leg remains UNCOVERED and user-executed. Log `04-p133-elevated-skip-final.txt`.

## Task

Narrowed re-review: verify only whether r2 #1–#8 are closed by the fix diff, and whether the fixes introduce a regression on those paths. Read the fix diff and relevant source lines directly; do not re-review full slice, do not modify files, do not execute/claim commands.

Findings format: severity + `file:line` + verbatim violated sentence + reason + minimal fix; mark verified-correct points `已核查、非问题`. End with one line: `RE-REVIEW: PASS` / `RE-REVIEW: PASS WITH FIXES` / `RE-REVIEW: PARTIAL` / `RE-REVIEW: FINDINGS`.
