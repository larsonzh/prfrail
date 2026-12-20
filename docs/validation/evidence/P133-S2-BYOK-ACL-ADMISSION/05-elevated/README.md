# P133 user-executed elevated ACL/admission proof leg

## Status in this session

UNCOVERED. The controller session is non-elevated, `PROOFRAIL_P133_ELEVATED_ADMISSION` is not set, and no `proofrail/agent-runner` credential exists in Windows Credential Manager. `TestP133AdmissionProofWindows` therefore records `SKIP`. No formal admission state file was created at `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json`; production prerequisite ② remains false.

## Prerequisites (P117 / P124 / P131 caliber)

1. Elevated Windows PowerShell session (local administrator).
2. A dedicated local account and a `proofrail/agent-runner` credential provisioned by the user through the existing P117/P124 flow; the controller does not create accounts, rotate credentials, or read secret values.
3. Working tree at the authorized commit (or the staged slice state) under the repository root.
4. No competing process modifying the test tree; the test uses a unique per-run real tree and output directory and refuses an existing tree.

## Command

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File docs\validation\evidence\P133-S2-BYOK-ACL-ADMISSION\05-elevated\run-elevated.ps1 -RepoRoot d:\LZProjects\prfrail
```

The script only checks administrator membership, sets the opt-in environment variable for this process, runs the focused test, and removes the variable on exit. It does not create accounts, set ACLs outside the test, install the formal state file, or push anything. `TestP133AdmissionProofWindows` creates an exclusive real tree, seals and applies the four-slot deny matrix twice, observes `:1` and `:2` domains, injects two refusal-producing mutations, reverts to `restoral: zero-difference`, verifies residues, writes a transient witness outside the tree, and invokes `Set-P133AdmissionState.ps1 -Set` with explicit `-StatePath` only after all tree/residue/output checks pass.

## Interpreting results

- The test calls `-Set` with an explicit temporary output `statePath`; it does not install the formal `%LOCALAPPDATA%` state file by default.
- Any failure must be recorded verbatim with the command, timestamp, elevation state and evidence output; do not edit the evidence pack to mask a failure.
- The formal admission state remains absent unless a later user-authorized step installs it from a reviewed admission proof and witness. Production ② remains false in this slice; no unlock claim is made.
