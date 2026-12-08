# P115 `S2-MANAGED-IDENTITY` · 04-reviews/07-final-review-r3（⑦ Sol r3 逐字归档）

> 载体 = ⑦ 独立终审员主读 `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max。以下为 Sol r3 输出逐字转录。

The post-test status is unchanged, and the on-disk freedom list still has only F-0. I'll separate the remaining closure gaps from the checks that passed or skipped.

RE-REVIEW: FINDINGS

| Item | Closure evidence |
|---|---|
| M-r2.1 | Partial. `TestManagedPolicyProofRefusedForRestrictedSubjectWindows` and `TestManagedPolicyProofRefusedForDedicatedSubjectWindows` now require `"can obtain"`, but the separate `"policy directory"` match still succeeds on the sentinel for a mutation on another slot. [Assertion](internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go#L277) |
| M-r2.2 | Partial. `TestManagedPolicyProofRefusesUnboundSubjectTokensWindows` asserts `subject == 0` and `errors.Is(..., ErrManagedAgentPolicyWriteProof)` for an unrestricted token and missing or unresolvable accounts. It also checks a positive restricted control, but not same-SID tokens with the wrong restrictions. |
| G-2 | Not pinned. `TestManagedPolicyProofRefusesWhenRevertFailsWindows` requires `revertCalls > 0` and `unlockCalls == 0`, but the latter check can run before deferred cleanup. |
| G-3 | Closed. `TestDeriveManagedIdentityTokenWipesCredentialBlobWindows` checks the original blob length and every byte is zero after `clear`, before `CredFree`. PASS. |
| G-5 | Open. The on-disk [freedom list](tmp/P115-S2-MANAGED-IDENTITY/freedom-list.md) contains only F-0. No F-2 registers the raw token handle in place of the design's spec-plus-probe API. |
| T-1 | Closed on this run. `TestStartManagedRestrictedIdentityWindows` asserts `Started`, exit code 0, and `"restricted-ok"` on stdout. PASS. |
| T-4 | Closed. `TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows` exercises cleanup that now reports both `icacls /reset` and `RemoveAll` failures via `t.Errorf`, with the affected path. |
| G-6 | Linux spawn fixed in source. `TestStartRejectsCurrentIdentityOptionsLinux` requires `command == nil` and `ErrSpawnOwnership` for account and both SID options. Not executed on Windows. The Linux proof helper still ignores those options, but its only wired caller passes option-free `current`. |

**FIX-4 Findings**
- **Medium (new)** [adapter:344](internal/adapters/agent_runner_policy_write_guard_windows.go#L344): The worker sends its result before running the deferred unlock decision. A regression that unlocks after failed revert can therefore pass the counter assertion; clean exits can also race the test's hook restoration. Publish the result after the cleanup decision.
- **Medium (M-r2.2 remains open)** [restricted binding:151](internal/adapters/agent_runner_policy_write_guard_windows.go#L151), [dedicated binding:180](internal/adapters/agent_runner_policy_write_guard_windows.go#L180): Restricted binding checks only token type, caller SID, and a nonempty restricting list, not the configured restrictions. Dedicated binding checks the account SID but accepts a same-account restricted token. In either case, a narrower probe token can understate the spawn's write rights.

**No-Fallback Tests**
`TestManagedPolicyProofRefusesWhenSubjectCannotBeImpersonatedWindows` and `TestManagedPolicyProofRefusesWhenSubjectIsNotATokenWindows` pin invalid-handle refusal at `"subject token"` binding, not at the impersonation call. `TestManagedPolicyProofRefusesWhenSubjectDuplicationIsDeniedWindows` uses a valid restricted `TOKEN_QUERY`-only handle and pins `"duplicate the managed identity token for impersonation"`. All three assert the sentinel and `digest == ""`; actual impersonation failure is covered separately.

**Captured Results**
`gofmt -l .` and `go vet ./internal/guard/ ./internal/adapters/` returned no output. The uncached suites passed: `guard` 8.808s, `adapters` 41.282s.

```text
--- PASS: TestStartManagedRestrictedIdentityWindows (0.12s)
--- PASS: TestDeriveManagedIdentityTokenWipesCredentialBlobWindows (0.02s)
    process_identity_windows_test.go:1039: the operator token is not an elevated local administrator (or the LSA is unavailable), so the dedicated success face cannot be produced on this host: the operator token is not an elevated local administrator
--- SKIP: TestDeriveManagedIdentityTokenDedicatedSuccessWindows (0.00s)
PASS
--- PASS: TestManagedPolicyProofRefusesUnboundSubjectTokensWindows (0.00s)
--- PASS: TestManagedPolicyProofRefusedForRestrictedSubjectWindows (0.22s)
    agent_runner_policy_write_guard_identity_windows_test.go:455: a local probe account cannot be created on this host: the operator token is not an elevated local administrator
--- SKIP: TestManagedPolicyProofRefusedForDedicatedSubjectWindows (0.00s)
--- PASS: TestManagedPolicyProofAcceptedForRestrictedSubjectWithoutMutationRightsWindows (0.27s)
--- PASS: TestManagedPolicyProofRefusesWhenImpersonationFailsWindows (0.00s)
--- PASS: TestManagedPolicyProofRefusesWhenImpersonationLevelDowngradedWindows (0.00s)
--- PASS: TestManagedPolicyProofRefusesWhenRevertFailsWindows (0.00s)
PASS
```

**Section E**
Post-test `git status --porcelain` was unchanged: two roadmap mirrors, eight modified guard/adapter sources, and four untracked tests. No contract, gate, charter, or schema changes. No files edited by this review.

END OF RE-REVIEW
