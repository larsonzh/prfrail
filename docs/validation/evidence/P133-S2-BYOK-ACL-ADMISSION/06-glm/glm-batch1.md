# P133 GLM batch1 — anchors and evidence consistency (read-only)

- Model: `GLM-5.3-Flash (glm)` via `deep-reasoner`.
- Scope: report §3/§4 source anchors and validation log readings.

## Result

1. `internal/adapters/managed_agent_local_account_proof_windows.go` — checked, consistent with report §3.1/§4 (single exported wrapper `RequireLocalManagedAgentAccountSID`, delegates to `managedPolicyRequireLocalAccountSID`; covered by `agent_runner_admission_state_windows_test.go:899-963` and `p133_admission_proof_windows_test.go:1738`; non-Windows fail-closed test exists).
2. Admission state / C1 gate files — checked, consistent (schemas, bounds, strict decode, subject binding, Windows adapter seam, C1 gate wiring).
3. `Set-P133AdmissionState.ps1` — checked, consistent (handle-bound parent/temp/rename/delete, missing-parent refusal, pre-write byte validation, ASCII fold + Ordinal path comparisons, no path-level mutation cmdlets, witness binding, action contract).
4. Validation logs — two notes:
   - `05-gates/gate-table-zero-change.txt` did not exist yet at check time (generated at ⑨; report §5 anchor).
   - `04-p133-script-contract-final.txt` was read while an in-progress run was being written (truncated at read time; a final rerun with `-timeout 20m` is in progress and overwrites it).
   - `04-go-test-final-rerun2.txt` readings match report (adapters 544.210s / console 49.184s / gates 7.943s, no FAIL); `04-gofmt-final.txt` / vet / build logs empty (exit 0); npm contracts 4/4 + fixtureCount=157.

`GLM-BATCH1: FINDINGS` (both notes handled: gate-table log at ⑨; contract log refreshed by final run)
