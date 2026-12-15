# P124 Neon cross-review input package (1 read, authorized)

## Mandate
- Slice: P124 `S2-SG8-REVALIDATION-2` (revalidation; zero production/contract/gate/schema changes; conclusion `S-G8-unlockable = false`, no S-G8 unlock).
- ⑦ terminal state: r5 `RE-REVIEW: FINDINGS` (2 Medium README-only residual after M1/M2/L1 closed). Per user 2026-12-15 ruling B, main controller fixed the 2 README items without r6 (independence lowered; not a precedent; Neon cross review covers).
- Neon cross-review must verify:
  1. Correctness of the two r5 README fixes (backup vs unblocking wording; two single-command blocks with exclusive selection).
  2. README semantics vs the runner's exit 5 overwrite guard and report §17 retention-first rule consistency.
  3. Terminal package overall (report draft, review/quota registrations, mechanical evidence, scope hygiene).
- Output: `CROSS-REVIEW: PASS` or `CROSS-REVIEW: FINDINGS`; any Medium+ ⇒ stop terminal (no further reads). Low findings list separately.

## Files to read
- r5 findings (verbatim): `tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/16-final-review-sol-r5.md`
- r4 findings (verbatim): `tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/14-final-review-sol-r4.md`
- r4 remediation package: `tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/15-r4-remediation-package.md`
- README before r5 fix: `tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/r5-before/README.md`
- README after r5 fix: `tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md`
- Runner (unchanged in r5): `tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1`
- r5 mechanical check (diff, hashes, grep/parse assertions): `tmp/P124-S2-SG8-REVALIDATION-2/05-gates/r5-readme-fix-check.txt`
- hardened runner check: `tmp/P124-S2-SG8-REVALIDATION-2/05-gates/elevated-runner-hardening-check.txt`
- remediation/review history: `tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/11-sol-r1-remediation.md`
- shared fact input package: `tmp/P124-S2-SG8-REVALIDATION-2/04-reviews/input-package-shared.md`
- report draft: `tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md`
- scope evidence: `tmp/P124-S2-SG8-REVALIDATION-2/05-gates/scope-evidence.md`
- seven items: `tmp/P124-S2-SG8-REVALIDATION-2/03-run/seven-items.md`
- r5 exception registration diff: `docs/DELIVERY_DIRECTIVE.md` / `docs/DELIVERY_DIRECTIVE_EN.md` §12.4 block (line with P124 / r5)
- freedom list F-13: `tmp/P124-S2-SG8-REVALIDATION-2/freedom-list.md`
- ledger P124 section: `docs/t027/REMAINING_SLICES.md` / `docs/t027/REMAINING_SLICES_EN.md`

## Mechanical readings summary
- r5 check result: `RESULT=PASS`; `README_BEFORE_RAW_SHA256=753E8735...7CDB206`; `README_AFTER_RAW_SHA256=C9598EB0...E0D3D4`.
- `RUN_ELEVATED_SHA256=28037FEE01B913F9E14E16E27AA65175CB2BB01ECB8602831725074444A300E4` (unchanged vs r5-before snapshot; strict baseline equality assertion present).
- Section 1 has 2 separate `powershell` blocks; each block has exactly 1 command; Option A uses `tmp\` path; Option B uses `docs\validation\evidence\P124-S2-SG8-REVALIDATION-2\05-elevated\` path; selection text says choose exactly one / do not run both.
- Old copy-only wording (`archived (copied)`) absent; `move old logs out of the run directory` + `copying alone ... does not unblock exit 5` + `archive and move old outputs out of the run folder` present.
- Probe 1/20 used (remaining 19); R = 0, D = 0; elevated legs pending user execution (UNCOVERED, not reported as PASS).
