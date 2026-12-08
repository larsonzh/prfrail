# P115 `S2-MANAGED-IDENTITY` · 04-reviews/07-final-review-r5（⑦ +1 收窄读逐字归档）

> 载体 = ⑦ 独立终审员主读 `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max。用户 2026-12-09 同轮授权的额度例外 +1 读（§7.5/§7.8.3，收窄：仅 A1 夹具修复增量 + 前轮发现 + 机械读数；一次性、不得作先例）。以下为 Sol r5 输出逐字转录。

RE-REVIEW: PASS

| Prior finding | Disposition |
|---|---|
| ⑤ +1 Low | **Closed.** The orphaned `skipReasonDedicatedLogon` and unused declarations were removed. |
| ⑤ +1 Info ×2 | **Closed.** The elevation comments name `NetUserAdd`, and the guard's non-elevation message no longer repeats the reason. |
| ⑥ r3 Medium | **Closed.** The [guard fixture](internal/guard/process_identity_windows_test.go#L1046) registers `CredDeleteW` → `NetUserDel` → `LsaRemoveAccountRights`. `t.Cleanup` executes them in reverse: **`LsaRemoveAccountRights` → `NetUserDel` → `CredDeleteW`**. The target reset runs afterward. Adapters removes the right before deleting the account and does not write a credential. |
| ③ re-test L1 | **Closed.** The guard's focused run emitted the corrected wording verbatim below. |
| ③ re-test L2 | **Open, correctly classified.** The non-elevated runs did not exercise either A1 leg beyond its elevation gate. |

No new Medium+ findings in the increment. Both fixtures use `USER_INFO_1` for account creation and treat `NetUserDel` status `2221` as already absent. Guard uses the same password for account creation and the credential write; adapters uses the same password for creation and logon. The [post-grant adapters logon failure](internal/adapters/agent_runner_policy_write_guard_identity_windows_test.go#L795) now fails the test instead of skipping it.

**Mechanical Readings**
`gofmt -l .` printed nothing. `go build ./...`, native `go vet` for guard and adapters, and `GOOS=linux go vet ./internal/guard/` exited 0. The uncached package tests passed: guard `8.715s`, adapters `47.277s`. Both focused runs exited 0 with these elevation-class SKIPs, not 1326:

```text
    process_identity_windows_test.go:1029: the operator token is not an elevated local administrator (or the LSA is unavailable), so the dedicated success face cannot be produced on this host
    agent_runner_policy_write_guard_identity_windows_test.go:534: a local probe account cannot be created on this host: the operator token is not an elevated local administrator
```

**Section E**
The [environment coverage gap](docs/validation/s2-managed-identity.md#L84) remains open pending the user's elevated rerun of **both** legs. The absence of 1326 in these skips does not establish that the elevated failure is fixed. [§12](docs/validation/evidence/P115-S2-MANAGED-IDENTITY/01-arch-design.md#L100) correctly makes Path B conditional: if the elevated rerun remains abnormal, register A1 revalidation in sub-slice 2 without widening P115 or counting either leg as passed.

This was the one-time, narrowed §7.5/§7.8.3 exception, not a precedent or a re-review of the full slice. No files were changed.

END OF RE-REVIEW
