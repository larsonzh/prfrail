# P133 ⑦ narrowed re-review r4 (Sol, user ruling A′ extra round) — terminal record

- Model: `GPT-6.2 Sol (copilot)`, read-only, narrowed to r3 findings closure.
- Input: `08-final-input-r4.md`, `08-fix-diff-r3-to-r4.patch`.
- Conclusion: `RE-REVIEW: FINDINGS` (0 High, 4 Medium, 1 Low).

## Findings

- Medium (item 1): `Set-P133AdmissionState.ps1:1440` — `New-Item -ItemType Directory -Force -Path $parent` creates a missing parent by path before binding; a subsequent bind failure cannot undo the write. Fix: refuse when the parent directory is missing, or create it relative to a verified ancestor handle.
- Medium (item 1): `Set-P133AdmissionState.ps1:1460` — `WriteStateAtomically` replaces the state before `Read-P133StateDocument -Path $stateFull` verification at `:1462`; formatted output can exceed 256 KiB near the input limit, so `-Set` can fail after replacing the old state. Fix: apply equivalent bounded validation to the actual bytes before atomic replacement.
- Medium (item 2): `Set-P133AdmissionState.ps1:489` — `-ceq` is case-sensitive but culture-sensitive, not ordinal (e.g., `É` vs `E` + combining accent); PS handle final-path checks use the same comparison. Fix: after folding, compare with `StringComparison.Ordinal`; add combining-character boundary case.
- Medium (item 3): `p133_admission_proof_windows_test.go:1766` — `_ = os.RemoveAll(realTree)` on marker write failure deletes without marker check; normal-path final ACL restore at `:1919` calls `revert-policy-acl.ps1` without ownership check. Fix: report and preserve on marker write failure; verify exact marker before normal revert; mismatch preserves scene.
- Low (item 6): `p133_admission_proof_windows_test.go:1335` — witness is written before proof overwrite at `:1341`; regression checks post-witness replacement, not replacement between capture (Step 3) and Step 7. Fix: capture digest A, overwrite the same proof path with B, then write witness from captured value; keep proofSha256 refusal/no-state assertions.

## Item status

1. Not closed (parent creation before bind; validation after replace).
2. Not closed (offset and Go final path aligned; PS folded comparison not ordinal).
3. Not closed (four entries check marker; two other cleanup paths bypass it).
4. Closed — verified non-issue (pure validator full equality; production entry operator-SID toggle accept/reject with reads==1/err nil/len==raw each).
5. Closed — verified non-issue (FileStream bufferSize=1).
6. Not closed (capture/witness helpers reused, but overwrite is after witness write).
7. Closed — verified non-issue (case-sensitive full equality on decoded error).

## Disposition

- Per user ruling A′ item 4, r4 still contains Medium+ => stop and report again; no self-authorized extra round; no self-certified pass; do not proceed to ⑧a/⑨/⑧b/⑧c/⑩.
- ⑥ r3 HIGH remains RESIDUAL per user ruling A′ item 3 (no code change; not claimed as pass).
- Elevated ACL/admission proof leg and BYOK secret leg remain user-executed / UNCOVERED; formal admission state absent; ② production false.

`RE-REVIEW: FINDINGS`
