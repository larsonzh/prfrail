# P130 input-list

All items are read-only references; disk text is authoritative, line numbers are locating hints only.

1. Directive §7.7 full text (mandatory blind-review triggers + "每 4 片抽 1 片（从最近 4 片中选触及面最广者）" + OB-82 counting-anchor sentence): `docs/DELIVERY_DIRECTIVE{,_EN}.md`.
2. §12.4 proportional spot-check record block (header sentence with the same "只计已收尾" wording + P128 entry + P129 judgment row): `docs/DELIVERY_DIRECTIVE{,_EN}.md`.
3. ADR-056 (`P129` one-off blind-review record): `docs/ADR_REGISTER{,_EN}.md`.
4. P129 report §7 blind-review subsection: `docs/validation/p129-directive-s7.5-quota-recalibration{,_EN}.md`.
5. v110 snapshot §6 candidate ② (`docs/t027/CHECKLIST_v110{,_EN}.md`); ledger `docs/t027/REMAINING_SLICES{,_EN}.md` P129 section.
6. §5.2 selection matrix / §7.5 quota row (v1.98 governance row 1+4): expected zero change.
7. Governing disciplines: §11.1 (history not rewritten), §13.1.1 (step 0), §13.1.10 (00-briefing landing), §13.1.12 (evidence pack sync), §13.1.18 (doc sync), §11.2 (backfill), §13.3.9 (governance slice does not write back DEV_PLAN).
8. Window history inputs: P119 / P128 / P129 spot-check judgments and P119–P129 ledger status rows (for the historical window recalculation table).

## Step 0 anchor readings (disk-verified 2026-12-19)

- HEAD = `1eda20c`; origin/main = `1eda20c`; porcelain = 0.
- Directive version = v1.98; SELFTEST = `PASS 849/849`.
- Three scopes: index `changed=0 TOTAL_FAIL=0`; tree `changed=0 TOTAL_FAIL=0`; ci `changed=2 TOTAL_FAIL=0` (re-measured at step 0).
- tmp top-level = `.gitkeep` + `gates-cache`.
- Rolling window: v108=253 / v109=253 / v110=255 (LF count, no-tail caliber, CN = EN).
- Mechanism readings: ADR max = 56; OB max = 164; DR max = 23; pilot deferral independent registration slot = 33.
- Blind review determination (start-up, §7.7 current literal): mandatory triggers (ownership / shutdown / identity) do not hold; under "closed formal slices only", closed non-mandatory slices P119 / P122 / P128 = 3, below 4 ⇒ not drawn (the revised caliber takes effect from v1.99; this slice itself follows the v1.98 literal). Rationale recorded in report §7 and the §12.4 spot-check block.
- Environment: Windows local; no Ubuntu VM; no network proxy; no elevated leg; probes 0; elevated leg UNCOVERED cites the P124 caliber (not re-measured).
