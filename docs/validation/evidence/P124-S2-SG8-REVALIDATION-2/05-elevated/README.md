# P124 S2-SG8-REVALIDATION-2 · elevated leg package (prepared by role 3; executed by the USER)

This folder contains the elevation-only leg of the slice. Role 3 prepared the
package but MUST NOT execute it; the user runs it once from an elevated PowerShell
and returns the output files.

## 1. How to run (choose exactly one command)

Open **Windows PowerShell as Administrator** in `d:\LZProjects\prfrail`. Choose **one** of the two blocks below depending on whether `tmp\P124-S2-SG8-REVALIDATION-2\` still exists; do not run both.

Option A — `tmp\P124-S2-SG8-REVALIDATION-2\` still exists:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File tmp\P124-S2-SG8-REVALIDATION-2\05-elevated\run-elevated.ps1
```

Option B — `tmp\P124-S2-SG8-REVALIDATION-2\` has been cleaned by ⑧c (evidence-pack copy; outputs land next to that script):

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File docs\validation\evidence\P124-S2-SG8-REVALIDATION-2\05-elevated\run-elevated.ps1
```

The script locates the repository root by walking up from its own folder to `go.mod`, so the preserved copy under `docs\validation\evidence\P124-S2-SG8-REVALIDATION-2\05-elevated\` can be run with the command above after `tmp\` is cleaned.

The script accepts `-BaselineCommit <sha>` (default `da971f2`, the P124 slice
baseline) and resolves it to a full commit SHA; the resolved SHA must equal
`da971f294fe15f30b6d263e84313f25f70528d78` exactly, otherwise it refuses with
exit 6. Refusal conditions: not elevated (exit 2); `go` or `git` not on PATH
(exit 4); baseline cannot be resolved, does not equal the exact P124 baseline,
is not an ancestor of HEAD, or the working tree source paths (`internal`,
`tools`, `go.mod`, `go.sum`) are dirty or differ from the baseline commit (exit
6); any existing `05-elevated\isolated-repo`, `isolated-repo.zip`,
`rehearsal-guard`, or a prior output file (`elevated-guard-test.txt`,
`elevated-a1-tests.txt`, `guard-a1.txt`, `elevated-summary.json`) — after confirmed rollback, archive and
move old outputs out of the run folder before retrying (copying alone does not
unblock exit 5; never overwritten in place); archive/expand failure (exit 7;
archive retained on expand failure). It only runs tests; it applies no ACL and
creates no probe tree of its own. The P116 rehearsal test drives the four
`tools/agent-probe/s2-acl/*.ps1` scripts itself (apply / release / verify /
revert).

Isolation note (review r1/r2/r3 findings): `TestP116AclRehearsalWindows` hard-codes
`tmp/P116-S2-ACL-PROVISION/rehearsal-guard`; editing that test is out of scope
for this zero-production-implementation slice. The runner therefore performs a
**pre-run isolation**: it verifies the source paths equal the resolved baseline
commit, extracts `git archive <baselineFullSHA>` into `05-elevated\isolated-repo`
and runs all three elevated legs there, so the hard-coded path resolves inside
this P124 folder; the real workspace's `tmp/P116-S2-ACL-PROVISION` is never
written, moved, or removed. The summary records `baselineCommitRequested`,
`baselineCommitFull`, and `headAtRun`.

- On a confirmed passing guard leg (exit 0, PASS found, no SKIP), the isolated
  `rehearsal-guard` directory is moved to `05-elevated\rehearsal-guard` and the
  isolated copy is removed; `ok` requires `rehearsalCaptured=true`,
  `isolatedCleaned=true`, `isolatedRetained=false`.
- On a failed guard leg, the entire isolated copy is retained at its original
  path (`isolatedRetained=true`, `ok=false`); nothing is moved or overwritten
  and the failure readings are returned as-is.
- If an elevated run ends with `isolatedRetained=true`, a non-empty
  `rehearsalRelocationError`, or a non-empty `cleanupErrors`, **STOP ⑧c**: do not
  migrate or delete `05-elevated\isolated-repo` (it contains the original-path
  recovery tree the revert script validates); keep the original path and return
  to the stop point for handling.
- Cleanup enumeration failures (directory, user, or `cmdkey` exit code) set
  `ok=false` and are recorded in `cleanupErrors`; they are never reported as
  zero residue.

## 2. What it runs and the expected readings

| Leg | Command | Expected reading |
|---|---|---|
| Guard | `go test -count=1 -run TestP116AclRehearsal -v ./internal/adapters` | exit 0; `--- PASS: TestP116AclRehearsalWindows`; **no** `--- SKIP` (A-neg conservation face; drives the s2-acl scripts) |
| A1 | `go test -count=1 -run "TestDeriveManagedIdentityTokenDedicatedSuccessWindows|TestManagedPolicyProofRefusedForDedicatedSubjectWindows" -v ./internal/guard ./internal/adapters` | exit 0; `--- PASS: TestDeriveManagedIdentityTokenDedicatedSuccessWindows` and `--- PASS: TestManagedPolicyProofRefusedForDedicatedSubjectWindows`; **no** `--- SKIP` |
| Guard A1 | `go test -count=1 -v ./internal/guard -run "<seven P115 dedicated tests>"` | exit 0; 7 PASS, 0 SKIP, 0 FAIL |

These skipped tests are exactly the non-elevated skips recorded in
`..\03-ce\ce2\ce2-nonElevated.txt` (both skipped with "the operator token is not
an elevated local administrator").

## 3. Output files to return

| File | Content |
|---|---|
| `elevated-guard-test.txt` | raw `go test -v` output of the guard leg (byte-level `cmd /c` redirection) |
| `elevated-a1-tests.txt` | raw `go test -v` output of the A1 leg |
| `guard-a1.txt` | raw `go test -v` output of the guard-a1 seven-test leg |
| `elevated-summary.json` | `{ok, atUtc, guardExit, a1Exit, guardA1Exit, passFound, skipFound, legs[], residue[], residualCreds[], cleanupErrors[], baselineCommitRequested, baselineCommitFull, headAtRun, isolatedSource, isolatedCleaned, isolatedRetained, rehearsalCaptured, rehearsalRelocationError, elevated}` |
| `rehearsal-guard/` | moved copy of the freshly created P116 rehearsal evidence directory (tree/state), only after a confirmed passing guard leg |
| `isolated-repo/` (failure only) | retained isolated tracked-tree copy containing the original-path rehearsal tree and outputs when the guard leg fails; do NOT delete or migrate it until rollback is confirmed — keep the original absolute path and return to the stop point (report §17; `revert-policy-acl.ps1:66` validates the original absolute path) |

### Retry / failure handling (aligned with report §17)

- **Backup vs unblocking**: copying old outputs elsewhere is only a backup. After rollback success is confirmed, archive and **move** old outputs **out of the run directory** so the exit 5 guard can allow a retry; copying alone leaves the originals in place and does **not** unblock exit 5. Never truncate or overwrite outputs in place.
- If rollback success is not confirmed (`ok=false`, `guardExit!=0`, guard lacks PASS or has SKIP, `isolatedRetained=true`, `rehearsalRelocationError` non-empty, or `cleanupErrors` non-empty): ⑧a MUST NOT migrate the recovery tree and ⑧c MUST NOT clean the original `05-elevated\isolated-repo` directory; keep the original absolute path and return to the stop point.
- Only after rollback success is confirmed (`rehearsalCaptured=true`, `isolatedCleaned=true`, `isolatedRetained=false`, no relocation/cleanup errors) may `tmp` be cleaned under §17.

Please copy all files back into `tmp\P124-S2-SG8-REVALIDATION-2\05-elevated\`
(or place them in the evidence-pack copy `docs\validation\evidence\P124-S2-SG8-REVALIDATION-2\05-elevated\` if `tmp` has been cleaned; or paste their contents in the chat). A run is green only when `ok=true`,
`passFound=true`, `skipFound=false`, `guardA1PassCount=7`, `residue=[]`,
`residualCreds=[]`, `cleanupErrors=[]`, `rehearsalCaptured=true`,
`rehearsalRelocationError=""`, `isolatedCleaned=true`, `isolatedRetained=false`,
`guardExit=0`, `a1Exit=0`, `guardA1Exit=0`.

`residue` lists leftover `pfrail-policy-probe-*` directories on the system drive
and leftover `pfrail_t_*` local probe accounts; a non-empty residue means the run
did not clean up and must be reported as-is (not hidden).

## 4. Status at handoff (2026-12-15)

The main-controller session is **non-elevated** (`IsInRole(Administrator)=False`),
so this package has not been executed in this pass; the four counterexamples'
non-elevated legs ran locally (see `..\03-ce\ce1` and `..\03-ce\ce2`), and the
elevated legs are recorded as **pending user execution** (never as a pass).

After ⑦ r1, `run-elevated.ps1` was hardened (cleanup error tracking, `cmdkey`
exit-code check). After ⑦ r2, the P116 path handling was replaced by true
pre-run isolation (see §1), with failure retention and no writes/removals under
the real workspace's `tmp\P116-S2-ACL-PROVISION`. After ⑦ r3, the runner also
refuses to overwrite any prior output file, archives the verified baseline
commit (recording its full SHA and `headAtRun` in the summary), and the ⑧c stop
rule for retained recovery trees was added. After ⑦ r4, the retry/removal wording
is aligned with report §17 (old outputs may be archived and moved out of the run
directory to unblock exit 5; unconfirmed rollback stops
⑧a/⑧c and keeps the original absolute path), the runner requires the resolved
baseline SHA to equal `da971f294fe15f30b6d263e84313f25f70528d78` exactly (else
exit 6), and the evidence-pack `-File` retry path is documented above. After ⑦ r5,
two README-only wording issues (backup vs unblocking; split single-command blocks)
were corrected by the main controller per user 2026-12-15 ruling B (no r6;
independence lowered; Neon cross review covers); `run-elevated.ps1` remains
unchanged with the same SHA256. The script was re-verified non-elevated for
syntax and exit 2 (`REFUSED`); no `isolated-repo` or `rehearsal-guard` output
exists in this folder at handoff.
