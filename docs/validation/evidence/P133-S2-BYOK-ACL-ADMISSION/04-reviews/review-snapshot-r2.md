# P133 review snapshot r2 (after ② fix5; ⑤ r1 L-P1..L-P3)

- Repo: prfrail
- Date: 2026-12-20
- Baseline HEAD: 7b6c7d87bc70925069a09b00d2499a52b802f3ac
- Working tree status count: 12

## git status --porcelain=v1 -uall

`	ext
 M docs/t027/REMAINING_SLICES.md
 M docs/t027/REMAINING_SLICES_EN.md
 M internal/console/agent_runner_identity_selection.go
 M internal/console/agent_runner_identity_selection_test.go
?? internal/adapters/p133_admission_proof_windows_test.go
?? internal/console/agent_runner_admission_state.go
?? internal/console/agent_runner_admission_state_other.go
?? internal/console/agent_runner_admission_state_other_test.go
?? internal/console/agent_runner_admission_state_test.go
?? internal/console/agent_runner_admission_state_windows.go
?? internal/console/agent_runner_admission_state_windows_test.go
?? tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1
`

## git diff --numstat (tracked)

`	ext
25	0	docs/t027/REMAINING_SLICES.md
25	0	docs/t027/REMAINING_SLICES_EN.md
49	15	internal/console/agent_runner_identity_selection.go
121	14	internal/console/agent_runner_identity_selection_test.go
`

## Changed file hashes (sha256)

`	ext
docs/t027/REMAINING_SLICES.md	25B46B31CFDFF2446D46AFAF9BBF3089F11A87AAAF6121CD0FB3C0156845CA3F
docs/t027/REMAINING_SLICES_EN.md	291AACC0B3BB3B7FB592F3C72ABAC1134D5C770A1A3E5B9D93D445E0F9F9E21C
internal/console/agent_runner_identity_selection.go	8A0735B04E9C5167A1417B747E2DC53F5B9365D655E6E4C9DA608B7BA8CDA3B5
internal/console/agent_runner_identity_selection_test.go	EB36BE58B4A40B7E50B5D87A9F8DBC1F0D641B370D2E9B12DEEBC775494318F0
internal/adapters/p133_admission_proof_windows_test.go	D6F753D1A96B062F1794D310ABD1332B664626220D4F04A7D382C3365F9A2544
internal/console/agent_runner_admission_state.go	674AACCD069416574BFC16FC61605C440E041AF5D159CC58A71E3A19A39AF04D
internal/console/agent_runner_admission_state_other.go	8D44EEADA6F37DEE4537C76F90AE3817D4CE8A65E53B4BBDA49FDC87013232EC
internal/console/agent_runner_admission_state_other_test.go	C196FC835FEBB41095EAB0412DAF187DE7F9479C326C2537A8E9095D8568FE81
internal/console/agent_runner_admission_state_test.go	2F55867E48D90F92BA92FBB87E3BB6A0AE746C4EB68FEA8EF3F71BF089875239
internal/console/agent_runner_admission_state_windows.go	66C03D89FAA4CB495DFC4CC96505382C5AE4EB75B703256A3BD3A85C93DB7203
internal/console/agent_runner_admission_state_windows_test.go	6B66007AD45A87003AB8F962A1748E62D26E1380D3F9FA90657887026B86F47A
tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1	752F166746C233F66F5ADE038C4563FCDBC79319BB38DBC8309604D9DF956420
`

## Fix5 remediation summary (② prfrail-implementer)

- L-P1: C1 now refuses dedicated with RestrictedSIDs/DenyOnlySIDs and restricted with non-empty Account independently of prerequisites; admission-state authorizes refuses malformed dedicated before any read (read count 0 asserted); tests added.
- L-P2: production read rejects symlink/junction reparse points on state file, parent (ProofRail) and grandparent (%LOCALAPPDATA%); real-junction Windows test added.
- L-P3: PS -Clear checks parent directory via Assert-P133NotReparse before Remove-Item; script contract test added clear_refuses_a_junction_parent.

## Validation after fix5 (as reported by ②, materialized by main agent)

- gofmt -l internal/console: empty
- go test ./internal/console -count=1: ok github.com/larsonzh/prfrail/internal/console 17.085s
- go test ./internal/adapters -run TestP133AdmissionStateScriptContractWindows -count=1 -v: PASS incl. clear_refuses_a_junction_parent, ok 54.633s
- go vet ./...: exit 0

## ④ local validation before fix5 (full logs under 05-gates/)

- gofmt/build/vet/linux-vet exit 0
- go test -count=1 ./... final rerun exit 0, all packages ok (two earlier runs hit known DR-6 internal/gates flake; isolated and final green)
- tools/contracts npm test exit 0, 4 tests pass / 0 fail (fixtureCount 157)

## Review inputs (read directly)

- Plan: tmp/P133-S2-BYOK-ACL-ADMISSION/01-plan/01-proposal-r1.md
- Stop-1 ruling: tmp/P133-S2-BYOK-ACL-ADMISSION/02-stop1/02-stop1-ruling.md
- Contracts A5/C1: docs/CONTRACTS.md lines 237-239
