# P124 ⑦ r4 remediation package (narrowed r5 input only)

This package contains only: (1) the r4 findings path reference, (2) the exact r4 remediation diff for `05-elevated/README.md` and `05-elevated/run-elevated.ps1`, (3) before/after SHA256, and (4) mechanical grep/parse assertions. It does not contain the report and must not trigger a full re-review.

## r4 findings (verbatim, read separately)

- `tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/14-final-review-sol-r4.md`

## Files changed (r4 fixes)

| File | Before raw SHA256 | After raw SHA256 | Before normalized SHA256 | After normalized SHA256 |
|---|---|---|---|---|
| `05-elevated/README.md` | `3A25608BF8856D4D37EC275DDBDCCC5B591C47D0B613F14D8209E260680D1D76` | `753E8735F0DDC8C507B706C81F6C4481C3DE8150DDA1C5CDFCB3DC48F7CDB206` | `3A25608BF8856D4D37EC275DDBDCCC5B591C47D0B613F14D8209E260680D1D76` | `753E8735F0DDC8C507B706C81F6C4481C3DE8150DDA1C5CDFCB3DC48F7CDB206` |
| `05-elevated/run-elevated.ps1` | `591202B704806E4C3A9F3240EE83B5AA1A923B13996708CD4E93519D12DF126D` | `28037FEE01B913F9E14E16E27AA65175CB2BB01ECB8602831725074444A300E4` | `591202B704806E4C3A9F3240EE83B5AA1A923B13996708CD4E93519D12DF126D` | `28037FEE01B913F9E14E16E27AA65175CB2BB01ECB8602831725074444A300E4` |

## Unified diff (r4 fixes)

### README.md

```diff
diff --git a/tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/r4-before/README.md b/tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md
index 0b3f409..52dee63 100644
--- a/tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/r4-before/README.md
+++ b/tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md
@@ -4,32 +4,38 @@ This folder contains the elevation-only leg of the slice. Role 3 prepared the
 package but MUST NOT execute it; the user runs it once from an elevated PowerShell
 and returns the output files.
 
 ## 1. How to run (one command)
 
 Open **Windows PowerShell as Administrator** in `d:\LZProjects\prfrail` and run:
 
 ```powershell
+# while tmp\ exists:
 powershell -NoProfile -ExecutionPolicy Bypass -File tmp\P124-S2-SG8-REVALIDATION-2\05-elevated\run-elevated.ps1
+
+# after tmp\ is cleaned (evidence-pack copy; outputs land next to that script):
+powershell -NoProfile -ExecutionPolicy Bypass -File docs\validation\evidence\P124-S2-SG8-REVALIDATION-2\05-elevated\run-elevated.ps1
 ```
 
-The script locates the repository root by walking up from its own folder to `go.mod`, so the preserved copy under `docs\validation\evidence\P124-S2-SG8-REVALIDATION-2\05-elevated\` can be run with the same command after `tmp\` is cleaned (outputs land next to that script).
+The script locates the repository root by walking up from its own folder to `go.mod`, so the preserved copy under `docs\validation\evidence\P124-S2-SG8-REVALIDATION-2\05-elevated\` can be run with the command above after `tmp\` is cleaned.
 
 The script accepts `-BaselineCommit <sha>` (default `da971f2`, the P124 slice
-baseline) and resolves it to a full commit SHA. Refusal conditions: not elevated
-(exit 2); `go` or `git` not on PATH (exit 4); baseline cannot be resolved, is not
-an ancestor of HEAD, or the working tree source paths (`internal`, `tools`,
-`go.mod`, `go.sum`) are dirty or differ from the baseline commit (exit 6); any
-existing `05-elevated\isolated-repo`, `isolated-repo.zip`, `rehearsal-guard`, or
-a prior output file (`elevated-guard-test.txt`, `elevated-a1-tests.txt`,
-`guard-a1.txt`, `elevated-summary.json`) — archive/remove old outputs before
-retrying (exit 5; never overwritten); archive/expand failure (exit 7; archive
-retained on expand failure). It only runs tests; it applies no ACL and creates
-no probe tree of its own. The P116 rehearsal test drives the four
+baseline) and resolves it to a full commit SHA; the resolved SHA must equal
+`da971f294fe15f30b6d263e84313f25f70528d78` exactly, otherwise it refuses with
+exit 6. Refusal conditions: not elevated (exit 2); `go` or `git` not on PATH
+(exit 4); baseline cannot be resolved, does not equal the exact P124 baseline,
+is not an ancestor of HEAD, or the working tree source paths (`internal`,
+`tools`, `go.mod`, `go.sum`) are dirty or differ from the baseline commit (exit
+6); any existing `05-elevated\isolated-repo`, `isolated-repo.zip`,
+`rehearsal-guard`, or a prior output file (`elevated-guard-test.txt`,
+`elevated-a1-tests.txt`, `guard-a1.txt`, `elevated-summary.json`) — archive old
+outputs before retrying (exit 5; never overwritten); archive/expand failure (exit
+7; archive retained on expand failure). It only runs tests; it applies no ACL and
+creates no probe tree of its own. The P116 rehearsal test drives the four
 `tools/agent-probe/s2-acl/*.ps1` scripts itself (apply / release / verify /
 revert).
 
 Isolation note (review r1/r2/r3 findings): `TestP116AclRehearsalWindows` hard-codes
 `tmp/P116-S2-ACL-PROVISION/rehearsal-guard`; editing that test is out of scope
 for this zero-production-implementation slice. The runner therefore performs a
 **pre-run isolation**: it verifies the source paths equal the resolved baseline
 commit, extracts `git archive <baselineFullSHA>` into `05-elevated\isolated-repo`
@@ -70,17 +76,23 @@ an elevated local administrator").
 
 | File | Content |
 |---|---|
 | `elevated-guard-test.txt` | raw `go test -v` output of the guard leg (byte-level `cmd /c` redirection) |
 | `elevated-a1-tests.txt` | raw `go test -v` output of the A1 leg |
 | `guard-a1.txt` | raw `go test -v` output of the guard-a1 seven-test leg |
 | `elevated-summary.json` | `{ok, atUtc, guardExit, a1Exit, guardA1Exit, passFound, skipFound, legs[], residue[], residualCreds[], cleanupErrors[], baselineCommitRequested, baselineCommitFull, headAtRun, isolatedSource, isolatedCleaned, isolatedRetained, rehearsalCaptured, rehearsalRelocationError, elevated}` |
 | `rehearsal-guard/` | moved copy of the freshly created P116 rehearsal evidence directory (tree/state), only after a confirmed passing guard leg |
-| `isolated-repo/` (failure only) | retained isolated tracked-tree copy containing the original-path rehearsal tree and outputs when the guard leg fails; inspect and remove manually before retrying |
+| `isolated-repo/` (failure only) | retained isolated tracked-tree copy containing the original-path rehearsal tree and outputs when the guard leg fails; do NOT delete or migrate it until rollback is confirmed — keep the original absolute path and return to the stop point (report §17; `revert-policy-acl.ps1:66` validates the original absolute path) |
+
+### Retry / failure handling (aligned with report §17)
+
+- Old logs may be **archived (copied)** for audit before retrying, but they are never truncated/overwritten in place.
+- If rollback success is not confirmed (`ok=false`, `guardExit!=0`, guard lacks PASS or has SKIP, `isolatedRetained=true`, `rehearsalRelocationError` non-empty, or `cleanupErrors` non-empty): ⑧a MUST NOT migrate the recovery tree and ⑧c MUST NOT clean the original `05-elevated\isolated-repo` directory; keep the original absolute path and return to the stop point.
+- Only after rollback success is confirmed (`rehearsalCaptured=true`, `isolatedCleaned=true`, `isolatedRetained=false`, no relocation/cleanup errors) may `tmp` be cleaned under §17.
 
 Please copy all files back into `tmp\P124-S2-SG8-REVALIDATION-2\05-elevated\`
 (or paste their contents in the chat). A run is green only when `ok=true`,
 `passFound=true`, `skipFound=false`, `guardA1PassCount=7`, `residue=[]`,
 `residualCreds=[]`, `cleanupErrors=[]`, `rehearsalCaptured=true`,
 `rehearsalRelocationError=""`, `isolatedCleaned=true`, `isolatedRetained=false`,
 `guardExit=0`, `a1Exit=0`, `guardA1Exit=0`.
 
@@ -96,11 +108,15 @@ non-elevated legs ran locally (see `..\03-ce\ce1` and `..\03-ce\ce2`), and the
 elevated legs are recorded as **pending user execution** (never as a pass).
 
 After ⑦ r1, `run-elevated.ps1` was hardened (cleanup error tracking, `cmdkey`
 exit-code check). After ⑦ r2, the P116 path handling was replaced by true
 pre-run isolation (see §1), with failure retention and no writes/removals under
 the real workspace's `tmp\P116-S2-ACL-PROVISION`. After ⑦ r3, the runner also
 refuses to overwrite any prior output file, archives the verified baseline
 commit (recording its full SHA and `headAtRun` in the summary), and the ⑧c stop
-rule for retained recovery trees was added. The script was re-verified
-non-elevated for syntax and exit 2 (`REFUSED`); no `isolated-repo` or
-`rehearsal-guard` output exists in this folder at handoff.
+rule for retained recovery trees was added. After ⑦ r4, the retry/removal wording
+is aligned with report §17 (old logs may be archived; unconfirmed rollback stops
+⑧a/⑧c and keeps the original absolute path), the runner requires the resolved
+baseline SHA to equal `da971f294fe15f30b6d263e84313f25f70528d78` exactly (else
+exit 6), and the evidence-pack `-File` retry path is documented above. The script
+was re-verified non-elevated for syntax and exit 2 (`REFUSED`); no `isolated-repo`
+or `rehearsal-guard` output exists in this folder at handoff.
```

### run-elevated.ps1

```diff
diff --git a/tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/r4-before/run-elevated.ps1 b/tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1
index fd29457..b9b3ee3 100644
--- a/tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/r4-before/run-elevated.ps1
+++ b/tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1
@@ -110,16 +110,21 @@ if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
 }
 $baselineRequested = $BaselineCommit
 $baselineFullRaw = & git -C $repoRoot rev-parse --verify ($baselineRequested + '^{commit}') 2>$null
 if ($LASTEXITCODE -ne 0 -or -not $baselineFullRaw) {
     Write-Output ('run-elevated: REFUSED - baseline commit cannot be resolved: ' + $baselineRequested)
     exit 6
 }
 $baselineFull = ([string]($baselineFullRaw | Select-Object -First 1)).Trim()
+$expectedBaselineFull = 'da971f294fe15f30b6d263e84313f25f70528d78'
+if ($baselineFull -ne $expectedBaselineFull) {
+    Write-Output ('run-elevated: REFUSED - baseline commit must resolve exactly to ' + $expectedBaselineFull + ' (got ' + $baselineFull + ')')
+    exit 6
+}
 $headAtRunRaw = & git -C $repoRoot rev-parse HEAD 2>$null
 if ($LASTEXITCODE -ne 0 -or -not $headAtRunRaw) {
     Write-Output 'run-elevated: REFUSED - cannot resolve HEAD'
     exit 6
 }
 $headAtRun = ([string]($headAtRunRaw | Select-Object -First 1)).Trim()
 & git -C $repoRoot merge-base --is-ancestor $baselineFull HEAD
 if ($LASTEXITCODE -ne 0) {
```

## Mechanical grep assertions

- README M1 retention/stop wording — `tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md` hits=1
  - `84: | \`isolated-repo/\` (failure only) | retained isolated tracked-tree copy containing the original-path rehearsal tree and outputs when the guard leg fails; do NOT delete or migrate it until rollback is confirmed — keep the original absolute path and return to the stop point (report §17; \`revert-policy-acl.ps1:66\` validates the original absolute path) |`
- README M1 retry rule — `tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md` hits=1
  - `89: - If rollback success is not confirmed (\`ok=false\`, \`guardExit!=0\`, guard lacks PASS or has SKIP, \`isolatedRetained=true\`, \`rehearsalRelocationError\` non-empty, or \`cleanupErrors\` non-empty): ⑧a MUST NOT migrate the recovery tree and ⑧c MUST NOT clean the original \`05-elevated\isolated-repo\` directory; keep the original absolute path and return to the stop point.`
- README M1 archived logs — `tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md` hits=1
  - `88: - Old logs may be **archived (copied)** for audit before retrying, but they are never truncated/overwritten in place.`
- README L1 evidence-pack path — `tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md` hits=1
  - `16: powershell -NoProfile -ExecutionPolicy Bypass -File docs\validation\evidence\P124-S2-SG8-REVALIDATION-2\05-elevated\run-elevated.ps1`
- README exact baseline SHA — `tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md` hits=2
  - `23: \`da971f294fe15f30b6d263e84313f25f70528d78\` exactly, otherwise it refuses with`
  - `119: baseline SHA to equal \`da971f294fe15f30b6d263e84313f25f70528d78\` exactly (else`
- script M2 exact baseline SHA — `tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1` hits=1
  - `118: $expectedBaselineFull = 'da971f294fe15f30b6d263e84313f25f70528d78'`
- script M2 baseline mismatch branch — `tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1` hits=1
  - `120:     Write-Output ('run-elevated: REFUSED - baseline commit must resolve exactly to ' + $expectedBaselineFull + ' (got ' + $baselineFull + ')')`
- Old contradicting phrase `remove manually before retrying` hits=0

## Mechanical parse / refusal assertions

- PowerShell parser: `PARSE_ERRORS=0` (stderr="")
- Non-elevated execution exit=2; stdout=`run-elevated: REFUSED - this session is not elevated (launch an elevated PowerShell and retry)`; stderr=``
- Run-elevated.ps1 raw SHA256 (post-fix): `28037FEE01B913F9E14E16E27AA65175CB2BB01ECB8602831725074444A300E4`

