# P115 `S2-MANAGED-IDENTITY` · 04-reviews/05-pre-review-r2（⑤ r2 逐字归档）

> 载体 = ⑤ 预审员 `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`。以下为 ⑤ r2 输出逐字转录。

All evidence gathered. Verification summary:

**Clearance table (r1 findings → current state)**

| # | r1 finding | Status | Evidence |
|---|---|---|---|
| 1 | Low: unbounded NUL scan in `managedUTF16PtrToString` | ✅ CLEARED | `internal/guard/process_windows.go:455` bound const `managedCredentialAccountMaxUnits = 1024`; `:468` bounded loop; `:474` fail-closed `ErrSpawnOwnership` refusal; call site `:376` propagates the error |
| 2 | Info: dead observation-half declarations in `process_windows.go` | ✅ CLEARED | 0 grep matches for `procDuplicateTokenEx`/`procImpersonateLoggedOnUser`/`procRevertToSelf`/`securityImpersonation`/`tokenImpersonation`; `:96` var-block comment documents they live in adapters; live declarations now `adapters:176-183` |
| 3 | Info: A1 positive leg skips locally (environment) | ✅ REGISTERED | Skip retained with explicit reason at `agent_runner_policy_write_guard_identity_windows_test.go:317` (`skipReasonDedicatedPrivilege`, missing `SeImpersonatePrivilege`) — disposition item, not code |
| 4 | Info: precheck checklist not archived | ✅ REGISTERED | Closeout-report disposition item; no code surface |
| 5 | Info: adapters ~:205 imprecise comment | ✅ CLEARED | Current `adapters:201-216` slot-observation doc is precise (identity sandwich, root-chain walk, P85 R7 by-name-read placement); `:176-183` observation-only primitives; `:177-184` DuplicateTokenEx rationale |
| 6 | Info: two seam vars unannotated | ✅ CLEARED | `process_windows.go:69` `managedCredentialTarget` and `adapters:40` `managedPolicyProbeToken` both carry `// test seam; production value unchanged; documented at slice closeout` |

**Gate readings:** `gofmt -l .` → empty; `go vet ./internal/guard/ ./internal/adapters/` → exit 0; `go test -count=1 ./internal/guard/... ./internal/adapters/...` → `ok guard 7.259s`, `ok adapters 39.151s`.

**New findings:** none Medium+. The r1→r2 delta is not isolable via git (no intermediate commit/stash), so the two files were fully rescanned: bounded-scan fix re-audited (`unsafe.Add` per unit, overflow impossible at 1024 units ≥ UPN cap, truncation-free for real names); comment/annotation edits carry no semantic change; registration items touch no code.

END OF RE-PREVIEW
