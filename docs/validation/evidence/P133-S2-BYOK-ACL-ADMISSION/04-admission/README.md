# P133 admission proof outputs (user-executed)

This directory is reserved for outputs from the user-executed elevated ACL/admission proof leg (`05-elevated/run-elevated.ps1`). The focused test creates a per-run output directory under its temporary harness; copy only non-secret, user-approved evidence here if the user later runs the leg and authorizes archiving.

In this session the directory is intentionally empty (no elevated run, no formal admission state, no `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json`). Production prerequisite ② remains false; no admission claim is installed or unlocked.

Persistent machine state declared by stop point 1 (not cleaned by ⑧c, not created in this session):

- Formal admission state file: `%LOCALAPPDATA%\ProofRail\agent-runner-admission.json` (absent in this session).
- BYOK credentials / profile configuration: Windows Credential Manager entries under `ProofRail/byok/` and the user's profile configuration (user-executed leg; not created or read by the controller).

BYOK five-key contract (P114 ruling a / P132 §3.2): `COPILOT_PROVIDER_TYPE`, `COPILOT_PROVIDER_BASE_URL`, `COPILOT_PROVIDER_API_KEY`, `COPILOT_PROVIDER_MODEL`, `COPILOT_PROVIDER_WIRE_API`. Acceptance uses the profile plus SecretStore path (`prfrail secret status`, `ProofRail/byok/` presence, `prfrail validate`), not parent-env `PRESENT=True`. Never write secret values into this evidence pack.

Known key-name finding recorded by stop point 1: `COPILOT_MODEL` key-name difference is a finding only; production code is not changed in this slice.
