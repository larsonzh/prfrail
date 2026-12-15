R5_README_FIX_CHECK
RESULT=PASS
README_BEFORE_RAW_SHA256=753E8735F0DDC8C507B706C81F6C4481C3DE8150DDA1C5CDFCB3DC48F7CDB206
README_AFTER_RAW_SHA256=A2AF7C51F59F09A9208209F815AF4C1B62D834E2B005881715FF1DB3A74C2767
README_BEFORE_NORMALIZED_SHA256=753E8735F0DDC8C507B706C81F6C4481C3DE8150DDA1C5CDFCB3DC48F7CDB206
README_AFTER_NORMALIZED_SHA256=A2AF7C51F59F09A9208209F815AF4C1B62D834E2B005881715FF1DB3A74C2767
RUN_ELEVATED_SHA256=28037FEE01B913F9E14E16E27AA65175CB2BB01ECB8602831725074444A300E4
RUN_ELEVATED_UNCHANGED_FROM_R5_BEFORE=true
RUN_ELEVATED_STRICT_BASELINE_ASSERTION=true
POWERSHELL_BLOCKS_SECTION1=2
BLOCK_A_COMMAND_COUNT=1
BLOCK_A_COMMAND=powershell -NoProfile -ExecutionPolicy Bypass -File tmp\P124-S2-SG8-REVALIDATION-2\05-elevated\run-elevated.ps1
BLOCK_B_COMMAND_COUNT=1
BLOCK_B_COMMAND=powershell -NoProfile -ExecutionPolicy Bypass -File docs\validation\evidence\P124-S2-SG8-REVALIDATION-2\05-elevated\run-elevated.ps1
ASSERTION=old copy-only phrase absent
ASSERTION=archived(copied) sentence absent
ASSERTION=Backup vs unblocking present
ASSERTION=move out of run directory semantics present
ASSERTION=copying alone does not unblock exit 5 present
ASSERTION=archive-and-move unblock wording present
ASSERTION=exit 5 guard allow retry wording present
ASSERTION=Option A label present
ASSERTION=Option B label present
ASSERTION=Choose one present
ASSERTION=do not run both present
ASSERTION=old combined block absent
ASSERTION=old logs wording absent
ASSERTION=script unchanged
ASSERTION=strict baseline SHA line present
README_FIX_DIFF_BEGIN
diff --git a/tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/r5-before/README.md b/tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md
index 52dee63..272fbc4 100644
--- a/tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/r5-before/README.md
+++ b/tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md
@@ -1,21 +1,25 @@
 ﻿# P124 S2-SG8-REVALIDATION-2 · elevated leg package (prepared by role 3; executed by the USER)
 
 This folder contains the elevation-only leg of the slice. Role 3 prepared the
 package but MUST NOT execute it; the user runs it once from an elevated PowerShell
 and returns the output files.
 
-## 1. How to run (one command)
+## 1. How to run (choose exactly one command)
 
-Open **Windows PowerShell as Administrator** in `d:\LZProjects\prfrail` and run:
+Open **Windows PowerShell as Administrator** in `d:\LZProjects\prfrail`. Choose **one** of the two blocks below depending on whether `tmp\P124-S2-SG8-REVALIDATION-2\` still exists; do not run both.
+
+Option A — `tmp\P124-S2-SG8-REVALIDATION-2\` still exists:
 
 ```powershell
-# while tmp\ exists:
 powershell -NoProfile -ExecutionPolicy Bypass -File tmp\P124-S2-SG8-REVALIDATION-2\05-elevated\run-elevated.ps1
+```
 
-# after tmp\ is cleaned (evidence-pack copy; outputs land next to that script):
+Option B — `tmp\P124-S2-SG8-REVALIDATION-2\` has been cleaned by ⑧c (evidence-pack copy; outputs land next to that script):
+
+```powershell
 powershell -NoProfile -ExecutionPolicy Bypass -File docs\validation\evidence\P124-S2-SG8-REVALIDATION-2\05-elevated\run-elevated.ps1
 ```
 
 The script locates the repository root by walking up from its own folder to `go.mod`, so the preserved copy under `docs\validation\evidence\P124-S2-SG8-REVALIDATION-2\05-elevated\` can be run with the command above after `tmp\` is cleaned.
 
 The script accepts `-BaselineCommit <sha>` (default `da971f2`, the P124 slice
@@ -24,15 +28,16 @@ baseline) and resolves it to a full commit SHA; the resolved SHA must equal
 exit 6. Refusal conditions: not elevated (exit 2); `go` or `git` not on PATH
 (exit 4); baseline cannot be resolved, does not equal the exact P124 baseline,
 is not an ancestor of HEAD, or the working tree source paths (`internal`,
 `tools`, `go.mod`, `go.sum`) are dirty or differ from the baseline commit (exit
 6); any existing `05-elevated\isolated-repo`, `isolated-repo.zip`,
 `rehearsal-guard`, or a prior output file (`elevated-guard-test.txt`,
-`elevated-a1-tests.txt`, `guard-a1.txt`, `elevated-summary.json`) — archive old
-outputs before retrying (exit 5; never overwritten); archive/expand failure (exit
-7; archive retained on expand failure). It only runs tests; it applies no ACL and
+`elevated-a1-tests.txt`, `guard-a1.txt`, `elevated-summary.json`) — after confirmed rollback, archive and
+move old outputs out of the run folder before retrying (copying alone does not
+unblock exit 5; never overwritten in place); archive/expand failure (exit 7;
+archive retained on expand failure). It only runs tests; it applies no ACL and
 creates no probe tree of its own. The P116 rehearsal test drives the four
 `tools/agent-probe/s2-acl/*.ps1` scripts itself (apply / release / verify /
 revert).
 
 Isolation note (review r1/r2/r3 findings): `TestP116AclRehearsalWindows` hard-codes
 `tmp/P116-S2-ACL-PROVISION/rehearsal-guard`; editing that test is out of scope
@@ -82,18 +87,18 @@ an elevated local administrator").
 | `elevated-summary.json` | `{ok, atUtc, guardExit, a1Exit, guardA1Exit, passFound, skipFound, legs[], residue[], residualCreds[], cleanupErrors[], baselineCommitRequested, baselineCommitFull, headAtRun, isolatedSource, isolatedCleaned, isolatedRetained, rehearsalCaptured, rehearsalRelocationError, elevated}` |
 | `rehearsal-guard/` | moved copy of the freshly created P116 rehearsal evidence directory (tree/state), only after a confirmed passing guard leg |
 | `isolated-repo/` (failure only) | retained isolated tracked-tree copy containing the original-path rehearsal tree and outputs when the guard leg fails; do NOT delete or migrate it until rollback is confirmed — keep the original absolute path and return to the stop point (report §17; `revert-policy-acl.ps1:66` validates the original absolute path) |
 
 ### Retry / failure handling (aligned with report §17)
 
-- Old logs may be **archived (copied)** for audit before retrying, but they are never truncated/overwritten in place.
+- **Backup vs unblocking**: copying old outputs elsewhere is only a backup. After rollback success is confirmed, archive and **move** old outputs **out of the run directory** so the exit 5 guard can allow a retry; copying alone leaves the originals in place and does **not** unblock exit 5. Never truncate or overwrite outputs in place.
 - If rollback success is not confirmed (`ok=false`, `guardExit!=0`, guard lacks PASS or has SKIP, `isolatedRetained=true`, `rehearsalRelocationError` non-empty, or `cleanupErrors` non-empty): ⑧a MUST NOT migrate the recovery tree and ⑧c MUST NOT clean the original `05-elevated\isolated-repo` directory; keep the original absolute path and return to the stop point.
 - Only after rollback success is confirmed (`rehearsalCaptured=true`, `isolatedCleaned=true`, `isolatedRetained=false`, no relocation/cleanup errors) may `tmp` be cleaned under §17.
 
 Please copy all files back into `tmp\P124-S2-SG8-REVALIDATION-2\05-elevated\`
-(or paste their contents in the chat). A run is green only when `ok=true`,
+(or place them in the evidence-pack copy `docs\validation\evidence\P124-S2-SG8-REVALIDATION-2\05-elevated\` if `tmp` has been cleaned; or paste their contents in the chat). A run is green only when `ok=true`,
 `passFound=true`, `skipFound=false`, `guardA1PassCount=7`, `residue=[]`,
 `residualCreds=[]`, `cleanupErrors=[]`, `rehearsalCaptured=true`,
 `rehearsalRelocationError=""`, `isolatedCleaned=true`, `isolatedRetained=false`,
 `guardExit=0`, `a1Exit=0`, `guardA1Exit=0`.
 
 `residue` lists leftover `pfrail-policy-probe-*` directories on the system drive
@@ -111,12 +116,17 @@ After ⑦ r1, `run-elevated.ps1` was hardened (cleanup error tracking, `cmdkey`
 exit-code check). After ⑦ r2, the P116 path handling was replaced by true
 pre-run isolation (see §1), with failure retention and no writes/removals under
 the real workspace's `tmp\P116-S2-ACL-PROVISION`. After ⑦ r3, the runner also
 refuses to overwrite any prior output file, archives the verified baseline
 commit (recording its full SHA and `headAtRun` in the summary), and the ⑧c stop
 rule for retained recovery trees was added. After ⑦ r4, the retry/removal wording
-is aligned with report §17 (old logs may be archived; unconfirmed rollback stops
+is aligned with report §17 (old outputs may be archived and moved out of the run
+directory to unblock exit 5; unconfirmed rollback stops
 ⑧a/⑧c and keeps the original absolute path), the runner requires the resolved
 baseline SHA to equal `da971f294fe15f30b6d263e84313f25f70528d78` exactly (else
-exit 6), and the evidence-pack `-File` retry path is documented above. The script
-was re-verified non-elevated for syntax and exit 2 (`REFUSED`); no `isolated-repo`
-or `rehearsal-guard` output exists in this folder at handoff.
+exit 6), and the evidence-pack `-File` retry path is documented above. After ⑦ r5,
+two README-only wording issues (backup vs unblocking; split single-command blocks)
+were corrected by the main controller per user 2026-12-15 ruling B (no r6;
+independence lowered; Neon cross review covers); `run-elevated.ps1` remains
+unchanged with the same SHA256. The script was re-verified non-elevated for
+syntax and exit 2 (`REFUSED`); no `isolated-repo` or `rehearsal-guard` output
+exists in this folder at handoff.
README_FIX_DIFF_END
