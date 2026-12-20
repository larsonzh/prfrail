# P133 independent scan input r3 (final diff after fix7)

- Input package timestamp: 2026-12-21 (after fix7; final working-tree snapshot).
- Repo: `d:\LZProjects\prfrail`.
- Changed paths: 13.

## Changed files (read directly; sha256)

```text
docs/t027/REMAINING_SLICES.md	(ledger; not core code)
docs/t027/REMAINING_SLICES_EN.md	(ledger; not core code)
internal/adapters/managed_agent_local_account_proof_windows.go	4603ABF7CDAD7103EE7A357FC01997F701A3B2D6DAD1E8BB66CA63D440306D85
internal/adapters/p133_admission_proof_windows_test.go	E698A15125B2B507C1718E180DC10C2C00AFD67D9F8E8B68EC4945FB3C89C831
internal/console/agent_runner_admission_state_other_test.go	C196FC835FEBB41095EAB0412DAF187DE7F9479C326C2537A8E9095D8568FE81
internal/console/agent_runner_admission_state_other.go	8D44EEADA6F37DEE4537C76F90AE3817D4CE8A65E53B4BBDA49FDC87013232EC
internal/console/agent_runner_admission_state_test.go	E14A7F23BCE05AEE385F42FB1D6CF8AEC18B6D6F70A6F62CB588975D7A28F03E
internal/console/agent_runner_admission_state_windows_test.go	A2597B6EDDFE1BB86F9A901E769FC191E614B3E2CCA33D0454188595C9BDBF6F
internal/console/agent_runner_admission_state_windows.go	B9F3D4C616C1F3A339A5B93B3153DFAE4BBD0163DC49A2E2C57C681380B30C28
internal/console/agent_runner_admission_state.go	D64623406001320B538EA6486D050B384A25BAE78171D07AB9E0E1AE3BD2C9EF
internal/console/agent_runner_identity_selection_test.go	AF1BE44C402C1378D67306BC9CE3ED2774D776926846D07663BDEA4FC06BF775
internal/console/agent_runner_identity_selection.go	C4AAE4FF4B403A6F571D9BB8BB15332EA4632D4FEC98BAFC300E0D586357C6D3
tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1	E8124BFCD9FC5B1052F01155AFE8F2B808323A5596E176D0ADD69C62DDEAA8CA
```

## Final diff scope / new changes since the prior state

- The full implementation is in the files above. Changes after the prior state:
  - `Set-P133AdmissionState.ps1 -Set` now requires `-WitnessPath`; it strictly reads/validates an `admission-proof-witness` JSON (exact 11 fields, all 8 flags explicitly true), validates the proof, then compares the SHA-256 of the proof file bytes against `witness.proofSha256` before atomic install.
  - `Set-P133AdmissionState.ps1` now has a recursive-descent JSON duplicate-key scanner before `ConvertFrom-Json` (all object scopes, escaped strings, case-insensitive and U+017F/U+212A folding, malformed JSON fail-closed).
  - `internal/adapters/p133_admission_proof_windows_test.go` writes `admission-witness.json` after all checks/revert/residue pass (before `residue.json`), includes it in the declared outputs, and passes it to Step 7 `-Set`; contract tests cover missing/absent witness, false flag, hash mismatch, top-level/nested/case-variant/Unicode duplicate keys, and a non-elevated positive install/status path using a non-operator local account.
- Materialized final local readings (from main/② runs; reviewer must not claim to run commands):
  - `gofmt -l .` empty; `go build ./...`, `go vet ./...`, `GOOS=linux go vet ./...` exit 0.
  - `go test -count=1 ./...` exit 0 (all packages ok; log `tmp/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-go-test-final.txt`).
  - `go test ./internal/adapters -run TestP133AdmissionStateScriptContractWindows -count=1 -v` PASS (log `04-p133-script-contract-final.txt`).
  - `tools/contracts npm test` exit 0, 4/4 pass, fixtureCount=157 assertion (log `04-npm-contracts-final.txt`).

## Contract original sentences

Read `docs/CONTRACTS.md` A5 (`:237`) and C1 (`:239`) (and `docs/CONTRACTS_EN.md` if needed).

## Review scope

- Implementation: `internal/console/agent_runner_identity_selection.go`, `internal/console/agent_runner_admission_state.go`, `internal/console/agent_runner_admission_state_windows.go`, `internal/console/agent_runner_admission_state_other.go`, `internal/adapters/managed_agent_local_account_proof_windows.go`.
- Tests/script: `internal/console/agent_runner_admission_state_test.go`, `internal/console/agent_runner_admission_state_windows_test.go`, `internal/console/agent_runner_admission_state_other_test.go`, `internal/console/agent_runner_identity_selection_test.go`, `internal/adapters/p133_admission_proof_windows_test.go`, `tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1`.
- Docs: `docs/t027/REMAINING_SLICES.md`, `docs/t027/REMAINING_SLICES_EN.md` (not core code).
