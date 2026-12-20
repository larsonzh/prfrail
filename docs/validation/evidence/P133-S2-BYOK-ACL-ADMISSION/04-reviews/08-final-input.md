# P133 ⑦ final review input r1 (2026-12-21, final snapshot)

## Input package version

- Package: P133 final working-tree snapshot after fix7 (no review history, no ⑤/⑥/blind findings attached).
- Repo: `d:\LZProjects\prfrail`.
- Baseline: current HEAD plus 13 changed paths.
- Raw unified diff: `tmp/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-diff.patch` (240978 bytes, LF).
- Source files are also on disk at the paths below and may be read directly.

## Slice definition (P133 S2-BYOK-ACL-ADMISSION)

- Identity: `[SLICE]`, implementation class, size M, medium-high risk (ACL security semantics, credentials, machine state).
- Goal:
  - Real-tree ACL apply with four-slot deny matrix and P116 paired discipline (idempotence, exact revert/zero-difference, zero residue) in a test-only elevated leg.
  - Admission proof capture from :1 identity-domain and :2 four-slot observations with the same-bound real dedicated token; strict admission state record `agent-runner-admission.json` under `%LOCALAPPDATA%\ProofRail\`.
  - C1 prerequisite ② becomes structurally true only on Windows when the admission state is valid and subject-bound; current/zero identity short-circuits without state reads; ③ remains false (publication durability unproven), so the gate still refuses non-current selection; no unlock claim.
  - BYOK five-key secret/profile provisioning is user-executed (no code); probe budget 0.
- Hard boundaries:
  - No changes to contracts, schemas, fixtures, gate tables, `s1-exit`, P116 four scripts, `internal/console/cli.go`, `README.md`, `SECURITY.md`, or sibling repo `sessbridge`.
  - Strict state schema; refusal proof never installable; operator/Everyone/SYSTEM/Administrators and non-local account SIDs refused; non-Windows structurally false; every invalid/missing state false (fail-closed); state install uses an atomic temp+replace/move; `Set-P133AdmissionState.ps1` never writes ACLs and never derives tokens.
  - Elevated ACL/admission proof leg and BYOK secret leg are user-executed; this session is non-elevated with no `proofrail/agent-runner` credential, so those legs remain pending/UNCOVERED; no fake pass.
  - Implemented witness/duplicate-key hardening after the prior round: `-Set` requires a same-round `admission-witness.json` (`proofSha256` must match proof file bytes; all eight flags explicitly true), and a recursive JSON duplicate-key scanner runs before `ConvertFrom-Json`.

## Changed paths

```text
M docs/t027/REMAINING_SLICES.md
M docs/t027/REMAINING_SLICES_EN.md
M internal/console/agent_runner_identity_selection.go
M internal/console/agent_runner_identity_selection_test.go
?? internal/adapters/managed_agent_local_account_proof_windows.go
?? internal/adapters/p133_admission_proof_windows_test.go
?? internal/console/agent_runner_admission_state.go
?? internal/console/agent_runner_admission_state_other.go
?? internal/console/agent_runner_admission_state_other_test.go
?? internal/console/agent_runner_admission_state_test.go
?? internal/console/agent_runner_admission_state_windows.go
?? internal/console/agent_runner_admission_state_windows_test.go
?? tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1
```

## Contract original sentences

Read exact text in:
- `docs/CONTRACTS.md` A5 (`:237`) and C1 (`:239`);
- `docs/CONTRACTS_EN.md` counterpart (if needed).

## Task

Perform the ⑦ final review (four parts: security / architecture consistency / completeness / test counterexample review). Read the actual raw diff and source files; do not rely on any prior review conclusions or checklists.

Rules:
- Read-only: do not modify, create, or delete any file.
- Do not execute or claim to execute commands; cite only read files/diff.
- Each finding must carry: severity (Critical/High/Medium/Low) + `file:line` + verbatim quote of the violated contract/slice sentence + reason + directly actionable minimal fix.
- For points that look like problems but are actually correct, explicitly write `已核查、非问题`.
- Do not suggest unfreezing contracts, relaxing gates, or expanding slice scope.
- End with one closed-set conclusion line: for the Sol main leg `FINAL REVIEW: PASS` / `FINAL REVIEW: PASS WITH FIXES` / `FINAL REVIEW: PARTIAL` / `FINAL REVIEW: FINDINGS`; for the Neon cross leg `CROSS-REVIEW: PASS` / `CROSS-REVIEW: FINDINGS` (same four-part review; findings use the same severity/location/quote/fix format).
