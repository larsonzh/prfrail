# P133 ⑥ independent scan r1

- Role: independent-reviewer / MAI Code 2 Flash (copilot), read-only blind input (diff + CONTRACTS A5/C1).
- Conclusion: `INDEPENDENT SCAN: FINDINGS`.

## Section B findings
- High: `Set-P133AdmissionState.ps1:116` — script only validates proof fields; does not require elevation, derive/observe same-bound token, or check mutation rights; forged valid JSON could install state.
- Medium: `agent_runner_identity_selection.go:97` — dedicated must name a local short account before prerequisites; reject backslash/@ and SID option mixing.
- Medium: `agent_runner_admission_state.go:268` — local SAM domain SID proof required; S-1-5-21 prefix/generic lookup insufficient; script and Go should share local-account constraint.

## Disposition
- Mediums remediated by ② fix6 (C1 dedicated local short account; adapters local SAM proof wrapper; PS `Get-LocalUser -SID` check).
- High trust-model boundary accepted in ⑥ r2 as approved plan boundary; later re-raised in ⑥ r3 and registered RESIDUAL by user ruling A′ (2026-12-21).
