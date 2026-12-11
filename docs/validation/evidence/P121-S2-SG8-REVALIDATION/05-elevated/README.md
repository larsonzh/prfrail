# P121 S2-SG8-REVALIDATION · elevated leg package (prepared by role 3; executed by the USER)

This folder contains the elevation-only leg of the slice. Role 3 prepared the
package but MUST NOT execute it; the user runs it once from an elevated
PowerShell and returns the output files.

## 1. How to run (one command)

Open **Windows PowerShell as Administrator** in `d:\LZProjects\prfrail` and run:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File tmp\P121-S2-SG8-REVALIDATION\05-elevated\run-elevated.ps1
```

The script refuses to run when the session is not elevated (exit 2) or when the
`go` toolchain is not on PATH (exit 4). It only runs tests; it applies no ACL and
creates no probe tree of its own.

## 2. What it runs and the expected readings

| Leg | Command | Expected reading |
|---|---|---|
| Guard | `go test -count=1 -run TestP116AclRehearsal -v ./internal/adapters` | exit 0; `--- PASS: TestP116AclRehearsalWindows`; **no** `--- SKIP` (this test carries the A-neg conservation face) |
| A1 | `go test -count=1 -run "TestDeriveManagedIdentityTokenDedicatedSuccessWindows|TestManagedPolicyProofRefusedForDedicatedSubjectWindows" -v ./internal/guard ./internal/adapters` | exit 0; `--- PASS: TestDeriveManagedIdentityTokenDedicatedSuccessWindows` (dedicated derivation success) and `--- PASS: TestManagedPolicyProofRefusedForDedicatedSubjectWindows` (derivation failure => REFUSED, never a fallback to the operator token); **no** `--- SKIP` |

These two A1 tests are exactly the non-elevated skips recorded in
`..\03-ce\ce2\ce2-nonElevated.txt` (both skipped with "the operator token is not
an elevated local administrator").

## 3. Output files to return

| File | Content |
|---|---|
| `elevated-guard-test.txt` | raw `go test -v` output of the guard leg (byte-level `cmd /c` redirection) |
| `elevated-a1-tests.txt` | raw `go test -v` output of the A1 leg (byte-level `cmd /c` redirection) |
| `elevated-summary.json` | `{ok, atUtc, guardExit, a1Exit, passFound, skipFound, legs[], residue[], elevated}` |

Please copy all three files back into `tmp\P121-S2-SG8-REVALIDATION\05-elevated\`
(or paste their contents in the chat). A run is green only when `ok=true`,
`passFound=true`, `skipFound=false`, `residue=[]`, `guardExit=0`, `a1Exit=0`.

`residue` lists leftover `pfrail-p121-*` directories on the system drive and
leftover `pfrail_t_*` local probe accounts; a non-empty residue means the run did
not clean up and must be reported as-is (not hidden).
