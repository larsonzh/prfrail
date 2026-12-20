# P133 ⑥ independent scan r3 (final snapshot after fix7)

- Role: independent-reviewer / MAI Code 2 Flash (copilot), read-only.
- Input: 06-input-r3 (final files/hashes, fix7 witness/duplicate-key summary, readings), CONTRACTS A5/C1.
- Conclusion: `INDEPENDENT SCAN: FINDINGS` (1 HIGH; ⑥ quota 3/3 exhausted).

## Section A
INDEPENDENT SCAN: FINDINGS

## Section B
HIGH | `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1:612-639,695-704`; `internal/adapters/p133_admission_proof_windows_test.go:794-827` | A5 admission evidence sentence | `-Set` must independently verify elevation and managed-token binding; cannot trust self-filled witness booleans; formal state path needs protected privileged write/DACL/provenance proof.

## Section C
- Non-elevated process can construct a valid proof and all-true witness; script only checks schema and byte SHA-256; no elevation/token binding verification. Test 794-827 proves non-elevated valid proof/witness can install to explicit temp state path.
- Duplicate-key scanner covers scopes/escapes/case fold; no direct bypass found.
- Coverage gaps noted: witness duplicate keys, U+212A, malformed witness/BOM/UTF-8/trailing.

## Section D
UNCOVERED — no direct production shortcut/bypass of C1 three prerequisites or platform isolation found, but witness/formal-state source authenticity is not independently provable; cannot prove admission evidence unforgeable.

## Section E
Core conclusion is one high risk: admission evidence plane can be forged by ordinary caller; do not treat witness/state pair as production admission anchor before fix.

INDEPENDENT SCAN: FINDINGS

## Disposition (user ruling A′ 2026-12-21)
- Registered as RESIDUAL trust-model boundary: operator is trusted execution party (SECURITY.md trust boundary); state file write surface elevated-only (defends non-elevated forgery); ② true is not unlock because ③ remains false and C1 refuses non-current; "state != per-run tree provisioning" and R6/A3 boundary remain pinned.
- Not fixed by code in this slice; not claimed as pass; cross-model divergence retained on stricter side (⑥ FINDINGS). State file DACL/machine-level placement hardening is a candidate topic, not in this slice.
