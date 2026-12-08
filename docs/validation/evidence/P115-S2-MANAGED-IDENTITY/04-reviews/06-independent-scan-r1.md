# P115 `S2-MANAGED-IDENTITY` · 04-reviews/06-independent-scan-r1（⑥ r1 逐字归档）

> 载体 = ⑥ 独立扫描员 `independent-reviewer` + `MAI Code 2 Flash (copilot)`。以下为 ⑥ r1 输出逐字转录。

## Section A
Read-only audit of the P115 implementation diff, three new test files, reports, and frozen contract lines. No test execution or machine-state mutation.

## Section B
- **Medium** — [internal/guard/process_windows.go](internal/guard/process_windows.go#L334) and [internal/guard/process_windows.go](internal/guard/process_windows.go#L409): restricted/dedicated success does not reject a zero handle; `start` could interpret it as `IdentityCurrent` and call `CreateProcessW`. Fix: require nonzero derived handles and return `ErrSpawnOwnership`.
- **Medium** — [internal/guard/process_windows.go](internal/guard/process_windows.go#L311) and [internal/guard/process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L163): custom SID overrides replace defaults without invariant validation, and the custom-SID test does not verify the resulting sets. Fix: enforce mandatory deny/restrict groups or assert exact custom shapes.
- **Medium** — [internal/guard/process_identity_windows_test.go](internal/guard/process_identity_windows_test.go#L449): the dedicated success face, account-pin mismatch, unusable-secret branch, and a primary-token shape assertion are untested. Fix: add real-account success plus negative account/blob tests.
- **Medium** — [internal/adapters/agent_runner_policy_write_guard_windows.go](internal/adapters/agent_runner_policy_write_guard_windows.go#L103) and [internal/adapters/agent_runner_policy_write_guard_windows.go](internal/adapters/agent_runner_policy_write_guard_windows.go#L115): no test seam or mutation pins impersonation failure and `RevertToSelf` failure semantics. Fix: add injectable Windows procedures and force both failures.

## Section C
The core positives are intact: restricted token type/list assertions, dedicated no-fallback spawn, refuse-on-grant and accept-side subject tests, unchanged digest/domain/four-slot shape, Linux refusal, and clean no-BOM/no-CR touched Go files. The privileged restricted/ A1 legs are correctly skipped rather than falsely passing. No protected docs, schemas, gates, `.github`, or dependencies were added.

## Section D
Residual risk remains on live Windows privilege success, real A1 account logon, explicit impersonation/revert failure cleanup, and runtime equivalence of both create-process branches. The reports show build/vet/test success, but I did not independently execute privileged tests or alter machine state.

## Section E
Could not verify: live `SeIncreaseQuotaPrivilege`/`SeAssignPrimaryTokenPrivilege`, live `SeImpersonatePrivilege`, Linux CI execution, or real account creation. Overturn: live A1 and revert-failure tests would close the dedicated/revert gaps; changing the ruling to require real production subject handoff would reopen the currently authorized process-token assembly behavior as a High finding.

INDEPENDENT SCAN: FINDINGS
