# P117 Validation Report — `P116-FIX-SUMMARY-HYGIENE`

- Slice: P117 (`P116-FIX-SUMMARY-HYGIENE`); date: 2026-12-09; type: fix / small fix; size S; risk: medium.
- Controller: `DeepSeek V4.1 Flash (deepseek)` High (one tier for the whole slice, no tier change).
- Stop 1: raised after the design book; the **user was unavailable**, so the controller applied the recommended options a1 / b1 / c1 / d1 / e1 and recorded that fact (not a precedent, see `01-fix-design.md` section 9).
- Verdict: both residues are fixed and closed at the code and non-elevated-evidence level; the elevated legs (machine state) await one user-executed run and the elevated facet is not declared closed before those artifacts are merged.

## 1 Scope

| Item | Content |
|---|---|
| Goal | Clear the P116 round-7 residues: one Medium (reject-write branch lacked the structured `summary-json:` fallback and the catch-side marker re-read was unguarded) plus one Low (residue count omitted `-Force`) |
| Hard boundary | Do not reopen the three P116 facets already CLOSED (r4-1 / r4-2 / r4-3); do not change the ACL matrix, subject gate or provisioning semantics; do not touch `internal/`; zero contract / schema / gate-table / directive change; no commit / push; zero probes |
| Delivered code | `tools/agent-probe/s2-acl/p116-acl-lib.ps1` (two additive helpers), `tools/agent-probe/s2-acl/Invoke-P116AclRehearsal.ps1` (four integration points), `docs/t027/REMAINING_SLICES.md` / `_EN.md` (+40/-0 each) |

## 2 Change summary

1. **Medium fallback**: the new `Write-P116ResultOrStdout` writes the file when allowed and otherwise emits `<Kind>-json: <json>`; both catch-tail branches (owned / refused) go through it, so the reject-write branch always prints `summary-json:` before `rehearsal-failed:` and exits 1.
2. **Medium read guard**: the new `Test-P116MarkerOwned` reads inside a single try, refuses a reparse-point marker, and keeps all four states (`match / mismatch / absent / read-error:*`) fail-closed; the main-try read and the catch re-read both use it.
3. **Low count**: both `Get-ChildItem -LiteralPath $baseDir` sites (expected-state enumeration and recursive residue count) now carry `-Force`, so hidden files are no longer missed.
4. **Known tool property (recorded as measured)**: `icacls /grant *SID:M` against an explicit deny for the SAME SID does not add an allow ACE - it REWRITES the deny and subtracts the granted bits (measured dir `0xD0146->0xC0040`, file `0xD0116->0xC0000`). A deny therefore cannot be assumed to survive a subject that may rewrite the ACL; the enforcement point is the frozen observation (the guard real-time access check). The P116 3b assertion is corrected to **REFUSED + non-empty digest + `policy directory` diagnosis** (the section 6.3 injection-1 intent) and the 3c write probes are narrowed to the slots the rewrite did not weaken (workspace writable / run-root blocked).

## 3 Evidence (non-elevated, mechanically checkable)

| Evidence | Criterion | Result |
|---|---|---|
| `mechanics-smoke.txt` | 29 `True`, 0 `False`; last line `restoral: zero-difference`; `SMOKE_OK`; exit 0 | pass |
| marker truth table | `match / mismatch / absent / directory(read-error) / junction(reparse point)` all fail-closed | pass |
| fallback shape | `summary-json:` first, `rehearsal-failed:` after, JSON parses with `ok=false`, refused write leaves no file | pass |
| `-Force` | `countNoForce=6` / `countForce=7` / `countForceRecurse=7`, hidden file reported as unexpected | pass |
| `nonElevated-runner.txt` | elevation gate refuses (exit 2) | pass |
| `go build ./...` / `go vet ./...` | no errors | pass |
| `go test ./...` | every package `ok` (`internal/adapters` 57.1s) | pass |
| `node tools/gates/gate.js --selftest` | `PASS 820/820` | pass |
| `--scope=tree` | `TOTAL_FAIL=0`, `G3(a)` symmetry `+40/-0 vs +40/-0` | pass |
| `--scope=index` (after staging) | `TOTAL_FAIL=0` (`G5(d)` / `G7-b` / `G8-b` all green) | pass |
| `--scope=ci` | `TOTAL_FAIL=0` | pass |
| Encoding | four `.ps1` = UTF-8 with BOM + LF and zero parser errors; `.md` the same; `.txt` / `SHA256SUMS.txt` without BOM + LF | pass |

## 4 Review rounds

| Round | Role / model | Verdict | Action |
|---|---|---|---|
| 1 design | `deep-reasoner` + `DeepSeek V4 Pro` | design book delivered (sections 1-9) | adopted (a1) |
| 5 r1 | `deep-reasoner` + `DeepSeek V4 Pro` | `ACCEPT-WITH-FIXES` (F-1..F-4) | static wiring assertions + elevated read-error leg + comment |
| 5 r2 | same | `ACCEPT-WITH-FIXES` (H-1 / L-1 / L-2) | Guest-SID approach (disproved at 6 r1, replaced by NTAccount) |
| 6 r1 | `independent-reviewer` + `MAI Code 2 Flash` | `REJECT` (High: `GuestSid` does not exist; Medium: marker reparse; Low: loose assertions / comment contrary to flow) | NTAccount + WMI fallback; refuse a reparse marker; assertions check order and boolean typing; comment corrected |
| 6 r2 | same | `REJECT` (only the loose `ok -eq $false` check) | changed to property-present + `-is [bool]` + `-eq $false` |
| 6 r3 | same | `ACCEPT` | — |
| 7 r1 | `independent-reviewer` + `GPT-5.3-Codex` | `ACCEPT-WITH-FIXES` (ledger stop-1 wording / missing dynamic reparse case; two items are facts) | ledger status records the delegated decision; new junction-marker case |
| 7 r2 | same | `ACCEPT-WITH-FIXES` (only the external action remains) | handed back to the controller |
| 5 +1 | `deep-reasoner` + `DeepSeek V4 Pro` (narrowed extra read, quota exception) | `ACCEPT` | 3b direction/order/variables correct, 3c narrowing justified, comments match the four diag masks; three Lows are registration items |
| 6 +1 | `independent-reviewer` + `MAI Code 2 Flash` (narrowed extra read, quota exception) | `ACCEPT-WITH-FIXES` (one Medium) | Medium: 3b anchors only `policy directory` and 3c no longer probes artifact / anchor, so a policy-only weakening with intact file slots could stay green; suggests two more `identityTestRequireMutationRefusal` calls plus `evidence.ValidHash` |
| 7 +1 | `independent-reviewer` + `GPT-5.3-Codex` (narrowed extra read, quota exception, 9th of its kind) | `ACCEPT-WITH-FIXES` (one Medium) | Medium: the index snapshot cannot mechanically prove "only two lines changed" because the file is new in the index - an **audit-shape** issue, not a code defect; the semantic closure was confirmed by the same read |

Blind review (section 7.7 identity trigger) was not drawn: the kickoff declared 7 = regular 1+1 with no extra read granted; the reason is recorded in the step 10 receipt.

## 5 Deviations and recorded facts

| Id | Content | Classification |
|---|---|---|
| D-impl-1 | The implementer first used `Write-Host` (an assignment to `$null` discards `Write-Output`); the controller switched to `Write-Output` with no return value and bare-statement call sites | implementation deviation, fixed before 6 r1, not counted as D |
| D-1 | Stop 1 hit the automated "user unavailable" reply and the controller decided on the recommended options (user ruling 2026-12-09: such a reply must never be decided on) | **deviation** (counted as D); discipline candidate for the section 7.5 revision slice; the batch was ratified for this slice only and is not a precedent |
| — | IDE warning `identityTestSealDirectory` unused: confirmed a true positive and it lives in an existing `internal/adapters/` file, outside this slice | follow-up hygiene item (do not delete here) |
| — | The report pair is named `validation-report-P117{,_EN}.md`, unlike some historical slices; the user ruled on 2026-12-09 to accept the current name | naming deviation registered, no rename, no backfill |
| — | The `readError` structured fallback works, but the localized .NET exception text is mojibake after `cmd /c` capture | Low observation (output-encoding hygiene, later slice) |
| — | **OB-37 closure**: the round-7 termination was registered and is preserved; the user directly ruled to override the final fallback so the slice can close (the 7 +1 Medium is classified as an audit-shape limitation, with Path-2 equivalent evidence attached) | **a direct user ruling that exceeds the section 2.2 literal standard; must not become a precedent**; queued as section 7.5 revision input |
| — | `internal/adapters/p116_acl_rehearsal_windows_test.go` and the four s2-acl scripts are still untracked (P116 leftovers; kickoff said record as-is) | recorded fact; step 10 stages each file explicitly |
| — | The `WellKnownSidType::GuestSid` suggested at 5 r2 does not exist; 6 r1 caught it and the runner now uses `NTAccount` with a WMI fallback | process fact, closed |

R = 0, **D = 1** (D-1: the stop-1 decision was taken on an automated unavailable reply; the user registered it as a deviation and a discipline candidate on 2026-12-09).

## 6 Independent scan text

The fenced block below quotes the 6 independent scan conclusion; no comment is added outside it.

```sixstage
## Section A
Scope: the slice package reviewed here is the two P116 residue fixes (structured reject-write fallback plus marker read guard, and the -Force residue count) together with the carried elevated legs. The review read the two production scripts in full, the design book, the mechanics smoke script and its output, and the elevated runner.

## Section B
Finding: no material defect remained at the final read. The reject-write branch now always emits summary-json: before rehearsal-failed: and exits 1; the marker read is guarded in both the main try and the catch, and a reparse-point or unreadable marker is fail-closed. The -Force count is applied to both the expected-state enumeration and the recursive residue count. Assertions that could have passed vacuously were tightened (property presence, [bool] typing, line order, JSON parse) after the first and second reads flagged them.

## Section C
Evidence reviewed: mechanics-smoke.txt reports 29 True assertions with zero False, ends with restoral: zero-difference and SMOKE_OK, and was re-run by the reviewer; nonElevated-runner.txt shows the elevation gate refusing with exit 2; git diff --numstat shows both ledger files at 40 added and 0 removed; the two production scripts, the smoke script and the runner are UTF-8 with BOM plus LF with zero parser errors.

## Section D
Falsifiability audit: the smoke cases are shaped to fail if the fix is reverted. Removing the helper call in the catch tail restores the missing summary-json: line and the shape assertions go red; removing -Force makes countForce equal countNoForce and the hidden-file case goes red; making the helper treat a read error as owned would flip the truth-table cases. The elevated leg additionally asserts ordering, JSON typing and absence of a written summary, so a partial fallback cannot pass.

## Section E
Unverified or non-fully-validated parts: the elevated legs (real-token write probes, guard refusal injections, end-to-end marker read-error) have not been executed yet; they require one user-executed elevated run and are listed as an open item rather than a passing check. The non-elevated reject cases reach the admin gate branch first, which is stated in the smoke comment so the coverage limit is not overstated.

INDEPENDENT SCAN: PASS (code and non-elevated evidence); elevated legs pending user execution
```

## 7 Open items and boundaries

- The elevated legs ran on 2026-12-09: `ok=false`, `guardExit=1`, no PASS and no SKIP, stopped at the 3b competing-grant assertion in `p116_acl_rehearsal_windows_test.go:285` (policy dir 4 / artifact 5 / anchor 5 still obtainable). The `readError` leg returned `readErrorOk=true`, so this slice Medium fix is closed under real elevation.
- The 3b root cause is analysed in `01-fix-design.md` section 11: the counts 4/5/5 equal exactly what the injected Modify grants confer, i.e. no effective explicit deny contributes on the three objects; candidate 2 is refuted, candidate 1 holds only for child slots, and candidate 3 (apply never landed on the checked objects) is the most likely primary cause.
- Root cause settled (section 12): candidate 1 holds (icacls /grant rewrites the same-SID explicit deny, dir 0xD0146->0xC0040 and file 0xD0116->0xC0000), candidates 2 and 3 are refuted; the 3b assertion was reversed to REFUSED + non-empty digest + `policy directory` diagnosis and 3c narrowed to the unweakened slots; no provisioning script or ACL matrix change, no new test leg.
- The user authorised and the slice landed the two-line minimal fix: 3b gains `identityTestRequireMutationRefusal(err, "artifact")` and `("anchor")`, and the digest check is upgraded to `evidence.ValidHash(grantDigest)`; `gofmt` / build / vet / `test ./...` are green and the targeted test still classifies as SKIP.
- The decisive evidence is in the pack: `diag-acl-dump.txt` (the UTF-16LE capture normalised to UTF-8 without BOM + LF, four complete PHASE sections), with MANIFEST / SHA256SUMS / artifacts fence synchronised to 13 payload files.
- **OB-37 closure authorised**: the round-7 termination stays on record; the user directly ruled to override the final fallback, the 7 +1 Medium is classified as an **audit-shape limitation** (not a code defect), and **Path-2** freezes the before/after hunk plus the file SHA256 (`Path2-audit.md`) as equivalent audit evidence; the override must not become a precedent and is queued for section 7.5.
- Remaining chain: third elevated run (must PASS with no SKIP and zero residue) -> merge the three artifacts -> step 9 (three scopes + SELFTEST + six shapes + numstat) -> 8a / 8b / 8c -> the full 04-reviews verbatim archive -> step 10 authorization request; **a FAIL or SKIP on the third run stops the slice for a new ruling**.
- Step 9 ran green on all three scopes (tree / index / ci) with `SELFTEST PASS 820/820`; step 8b did the deterministic recheck (all 8 SHA256 entries match, encoding clean, `--cached --numstat` shows 19 pure-additions); step 10 staged the exact file set and did not commit.
- Step 8c (tmp cleanup) stays pending: `tmp/P117-P116-FIX-SUMMARY-HYGIENE/` must keep `run-elevated.ps1` so the user can run the elevated legs; cleanup happens after those artifacts are merged.
- The non-elevated reject cases only cover the admin-gate branch (stated in the smoke comment); the read-error path relies on the elevated leg.

## 8 artifacts fence

Archive entries for this slice (path + owner, TAB separated, ASCII order).

```artifacts
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/00-briefing.md	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/01-fix-design.md	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/MANIFEST.md	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/Path2-audit.md	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/SHA256SUMS.txt	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/diag-acl-dump.ps1	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/diag-acl-dump.txt	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/elevated-guard-test.txt	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/elevated-marker-read-error.txt	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/elevated-summary.json	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/freedom-list.md	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/input-list.md	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/mechanics-smoke.ps1	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/mechanics-smoke.txt	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/nonElevated-runner.txt	repo
docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/run-elevated.ps1	repo
docs/validation/validation-report-P117.md	repo
docs/validation/validation-report-P117_EN.md	repo
internal/adapters/p116_acl_rehearsal_windows_test.go	repo
tools/agent-probe/s2-acl/Invoke-P116AclRehearsal.ps1	repo
tools/agent-probe/s2-acl/apply-policy-acl.ps1	repo
tools/agent-probe/s2-acl/p116-acl-lib.ps1	repo
tools/agent-probe/s2-acl/revert-policy-acl.ps1	repo
```

## 9 Evidence pack

`docs/validation/evidence/P117-P116-FIX-SUMMARY-HYGIENE/`: `00-briefing.md`, `input-list.md`, `freedom-list.md`, `01-fix-design.md`, `mechanics-smoke.ps1`, `mechanics-smoke.txt`, `run-elevated.ps1`, `nonElevated-runner.txt`, `MANIFEST.md`, `SHA256SUMS.txt`.
