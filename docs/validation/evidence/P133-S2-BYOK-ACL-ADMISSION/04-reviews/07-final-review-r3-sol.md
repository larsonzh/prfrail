# P133 ⑦ narrowed re-review r3 (Sol) — terminal review record

- Model: `GPT-6.2 Sol (copilot)`, read-only, narrowed to r2 findings closure.
- Input: `08-final-input-r3.md`, `08-fix-diff-r2-to-r3.patch`.
- Conclusion: `RE-REVIEW: FINDINGS` (0 High, 4 Medium, 3 Low).

## Findings

- Medium (r2 #2): `Set-P133AdmissionState.ps1:1066,1114` — final-path handle is closed before actual write/replace/delete; failure cleanup re-resolves by path; handle-bound directory/file operations required; refuse if binding cannot be kept.
- Medium (r2 #4): `agent_runner_admission_state.go:382`, `Set-P133AdmissionState.ps1:802` — Go accepts `+15:00` offset while PS DateTimeOffset rejects > ±14h; path comparison Go `EqualFold` vs PS `OrdinalIgnoreCase` differs for non-ASCII fold classes.
- Medium (r2 #5): `p133_admission_proof_windows_test.go:1739,1759,2043` — only outermost cleanup verifies owner token; ACL reset, failure revert and Step 6 explicit delete do not; callback could modify scene before outer refusal; all scene-modifying cleanup entries must share full marker check.
- Medium (r2 #6): `agent_runner_admission_state_windows_test.go:781,823` — operator rejection still substring match; only-SID control only exercises pure validator; production entry asserts false and one read attempt, read failure could pass; need full equality in pure validator, production entry control with same record and operator SID toggle, assert each successful bounded read.
- Low (r2 #3): `Set-P133AdmissionState.ps1:576` — default FileStream buffer may read ahead 4 KiB when requesting final byte; construct FileStream with buffer size 1.
- Low (r2 #1): `p133_admission_proof_windows_test.go:1235` — regression only proves installer rejects witness A against proof B; does not exercise actual producer capture path; reuse capture/witness path, mutate proof between Steps 3 and 7, assert `proofSha256` mismatch refusal and no state.
- Low (r2 #7): `p133_admission_proof_windows_test.go:611` — refusal assertion uses `Contains`; use case-sensitive full equality on decoded `error` field.

## Confirmed closed items

- r2 #1 capture at Step 3 / use at Step 7: verified non-issue (but Low regression coverage gap above).
- r2 #2/#3 Go reader all-ancestor + handle final path; PS default path no fallback, all ancestors, single-read stream: verified non-issue (but Medium PS handle binding above).
- r2 #4/#5/#6 path/time/Ordinal basics, exclusive real-tree/outDir creation, run token marker, removedByTest disabling, production test real bounded reader: verified non-issue (residual Medium items above).
- r2 #8 second write uses different time/digests and matching witness, final file asserts all three fields and Status valid: verified non-issue.

`RE-REVIEW: FINDINGS`
