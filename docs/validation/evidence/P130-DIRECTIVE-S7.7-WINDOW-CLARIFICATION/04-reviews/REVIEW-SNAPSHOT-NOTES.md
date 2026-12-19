# P130 review snapshot notes (2026-12-19)

- ⑤ r1 saw the pre-fix state (⑧ P130 row with the mixed 3-slice wording; ledger status "停点 1 待用户裁定"); it reported 1 Medium + 3 Info.
- ⑤ r2 (in-place re-run, narrow) saw the directive after the ⑧-row fix (CN `07867a07…`, EN `7d32fc2f…`); ledger status was still the pre-⑦-r1 wording; it reported `PRE-REVIEW: PASS` with 2 Low + 1 Info.
- ⑥ r1 saw the post-⑤-r2 state (same directive hashes; ledger status pre-⑦-r1; evidence pack seed); it reported `INDEPENDENT SCAN: PASS`.
- ⑦ r1 (final review) saw the same directive hashes plus ledger status "停点 1 待用户裁定" at four places; it reported `FINAL REVIEW: PASS WITH FIXES` (1 Low).
- ⑦ r2 (narrow re-review) saw only the ledger status fix (4 lines) + r1 Low + mechanical readings (`precheck-fix1.txt`); it reported `RE-REVIEW: PASS`.
- GLM batch1 then ran on the directive + ledger; it reported F-1 Medium (ledger Budget disclosure still 3 slices) and F-2 Low (ledger ADR "expected zero").
- ⑦ r3 (narrow re-review) saw only the ledger F-1/F-2 fix + batch1 findings + readings (`precheck-ledgerfix.txt`); it reported `RE-REVIEW: PASS`.
- ⑧a report drafts were created after r3; the report pair is a strict positional mirror (423/423 lines at ⑧a draft, ⑧b final counts in report §8).
- The directive/ADR content was not changed after ⑦ r1 except the ⑧-row fix (seen by ⑤ r2 and ⑥ r1; re-confirmed by ⑦ r2/r3 context). No semantic change to the directive occurred after ⑥ r1.
