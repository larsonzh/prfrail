# P133 independent scan input r2 (after fix6; prior ⑥ r1 findings closure scope)

- Repo: prfrail
- Baseline HEAD: read from git (unchanged)
- Changed paths: 13

## Changed files (read directly; sha256)

```text
docs/t027/REMAINING_SLICES.md	(ledger, not core code)
docs/t027/REMAINING_SLICES_EN.md	(ledger, not core code)
internal/adapters/managed_agent_local_account_proof_windows.go	4603ABF7CDAD7103EE7A357FC01997F701A3B2D6DAD1E8BB66CA63D440306D85
internal/adapters/p133_admission_proof_windows_test.go	230BB82F54D698FB3E7AF4B1B741B3A1D38FB7EA4052AEF948CE9B336FF3DF9A
internal/console/agent_runner_admission_state_other_test.go	C196FC835FEBB41095EAB0412DAF187DE7F9479C326C2537A8E9095D8568FE81
internal/console/agent_runner_admission_state_other.go	8D44EEADA6F37DEE4537C76F90AE3817D4CE8A65E53B4BBDA49FDC87013232EC
internal/console/agent_runner_admission_state_test.go	E14A7F23BCE05AEE385F42FB1D6CF8AEC18B6D6F70A6F62CB588975D7A28F03E
internal/console/agent_runner_admission_state_windows_test.go	A2597B6EDDFE1BB86F9A901E769FC191E614B3E2CCA33D0454188595C9BDBF6F
internal/console/agent_runner_admission_state_windows.go	B9F3D4C616C1F3A339A5B93B3153DFAE4BBD0163DC49A2E2C57C681380B30C28
internal/console/agent_runner_admission_state.go	D64623406001320B538EA6486D050B384A25BAE78171D07AB9E0E1AE3BD2C9EF
internal/console/agent_runner_identity_selection_test.go	AF1BE44C402C1378D67306BC9CE3ED2774D776926846D07663BDEA4FC06BF775
internal/console/agent_runner_identity_selection.go	C4AAE4FF4B403A6F571D9BB8BB15332EA4632D4FEC98BAFC300E0D586357C6D3
tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1	79AB7169176150DA5325C14EDECA1AD681DF5E503E927DB0F587F20B9D5164BC
```

## Prior ⑥ r1 findings (for closure verification)

- Major | tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1:116 | setter only validates proof fields; does not require elevation, derive/observe same-bound token or check mutation rights; forged valid JSON could be installed.
- Medium | internal/console/agent_runner_identity_selection.go:97 | dedicated must require non-empty local short account before prerequisites; reject backslash/@ and SID option mixing.
- Medium | internal/console/agent_runner_admission_state.go:268 | local SAM domain SID proof required; not just S-1-5-21 prefix or generic lookup; script and Go should share local account constraint.

## Fix6 remediation (materialized by main agent from ② report)

- C1: dedicated empty/whitespace account refused; dedicated account containing backslash or @ refused; admission-state authorizer refuses these before state read (zero reads asserted); tests cover all-prerequisites-true malformed cases and zero-footprint.
- Local SAM proof: new `internal/adapters/managed_agent_local_account_proof_windows.go` exports wrapper over P127 `managedPolicyRequireLocalAccountSID`; admission validator requires `requireLocalAccountSID` callback (nil -> fail-closed; failure -> refusal); Windows authorizer passes adapter verifier via existing seam; Windows test verifies real local operator SID passes and fake domain SID fails at both adapter and validator; pure tests updated with stub plus nil/failure cases.
- PS setter: after subject resolution, requires Get-LocalUser -SID to return exactly one local user whose SID equals subjectSid; rejects current operator SID; failures throw. Script remains BOM+LF/English/PS5.1; no ACL write/token derivation added (approved plan boundary).
- ② validation after fix6: gofmt empty; go test ./internal/console ok 18.361s; go test ./internal/adapters -run TestP133AdmissionStateScriptContractWindows ok 61.496s; go vet ./... exit 0; GOOS=linux go vet ./... exit 0; go build ./... exit 0.

## Approved plan trust model for admission proof (01-plan/01-proposal-r1.md §4)

- The elevated test `TestP133AdmissionProofWindows` is the only proof producer: it requires elevation, derives the real dedicated token via production path, performs the :1 identity-domain and :2 four-slot observations, requires all mutation rights refused, and only after all checks pass invokes `Set-P133AdmissionState.ps1 -Set`.
- The state file lives under the operator `%LOCALAPPDATA%` (dedicated account cannot write it); the gate strict-decodes, validates dual digests, subject SID binding, local SAM proof, and `refusal=false`; the operator account is the trust anchor (no crypto attestation exists; operator owns the state path).
- Plan §4 防伪造: (1) state file in operator LOCALAPPDATA (dedicated cannot write); (2) gate strict decode + dual ValidHash + SID subject + refusal false; (3) digest binds FileID; (4) refusal path separate/mutually exclusive.

## Contract original sentences

Read `docs/CONTRACTS.md` A5 and C1 sections (and EN counterpart if needed).

## Review scope

- Implementation: `internal/console/agent_runner_identity_selection.go`, `internal/console/agent_runner_admission_state.go`, `internal/console/agent_runner_admission_state_windows.go`, `internal/console/agent_runner_admission_state_other.go`, `internal/adapters/managed_agent_local_account_proof_windows.go`.
- Tests/script: `internal/console/agent_runner_admission_state_test.go`, `internal/console/agent_runner_admission_state_windows_test.go`, `internal/console/agent_runner_admission_state_other_test.go`, `internal/console/agent_runner_identity_selection_test.go`, `internal/adapters/p133_admission_proof_windows_test.go`, `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1`.
- Docs: `docs/t027/REMAINING_SLICES.md`, `docs/t027/REMAINING_SLICES_EN.md` (not core code).
