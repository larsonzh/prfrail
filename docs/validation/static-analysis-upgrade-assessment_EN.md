# P102 Static Analysis Upgrade Assessment (STATIC-ANALYSIS-UPGRADE-ASSESSMENT)

Date: 2026-11-29. Slice ID: `STATIC-ANALYSIS-UPGRADE-ASSESSMENT`. Grade `[SLICE]`. Type: assessment (three-in-one).

## 1. Conclusion Summary

- OB-61: do not implement the AST upgrade; keep the text-level invariants and the semantic-equivalence test (semantic twin).
- OB-99: accept the ⑧c record-state close-out as the long-term plan; the premise for AST data-flow analysis does not hold.
- OB-100: keep the §5.1 three-tier disposition frame; do not establish `G9-d`.
- This slice changes no rule clause or criterion implementation; it only flips three disposition-column status words and adds annotations.

## 2. OB-61 Argument

### 2.1 Current State

- T-1 (`internal/console/runtime_agent_e2e_test.go:1077`) uses text counting to judge "bare failure returns exactly once" and "the number of `return fail(` equals the constant".
- T-2 (`internal/console/runtime_supervised_test.go:1380`) uses token-substring scanning to judge "no supervised marker on the AgentRunner side".
- The comment in T-2 itself states: this is a lexical check, an equivalent rewrite can evade it, so it serves as a guard rather than a proof of impossibility.

### 2.2 Failure Surface

- Lawful refactoring produces false red: extracting the return expression into a local variable, using an alias, or hoisting the closure all change the text count while the semantics stay unchanged.
- Comments or string literals can pollute the count and make the criterion miss.
- Tokens concatenated at runtime can evade the lexical scan.
- The constant in T-1 is itself a guard reminding humans to pay attention, not a proof.

### 2.3 Two Options

- Option A (AST structural assertion): eliminates format and comment noise; but without type resolution, aliases and indirect calls can still evade it; making object-level judgment requires introducing type checking, raising cost and coupling to the CI environment.
- Option B (do not implement): keep the text-level criterion and rely on the existing semantic-equivalence test `TestSupervisedPathNeverRoutesThroughAgentRunner` to carry the highest-value invariant; that test asserts the object graph and persistent state and does not read source code.

### 2.4 Conclusion and Revival Triggers

- Conclusion: Option B. The reason is that the benefit-to-cost ratio does not hold, and the repository has already declared the boundary of text criteria truthfully.
- Revival triggers: a new security or authorization invariant without a semantic-equivalence test; or an actual undetected event.

## 3. OB-99 Two-Option Comparison

### 3.1 Option A Premise Does Not Hold

- Sources of ordering violations are runtime temporary commands and ignored scripts inside `tmp/`; neither enters the CI input.
- Static analysis of repository source code cannot, in principle, cover these sources; this is missing input rather than insufficient criterion strength.
- Cross-language data-flow analysis also needs three parsers and an exemption list, with high maintenance cost.

### 3.2 Option B Existing Frame

- The §5.1 three-tier disposition frame: self-healing tier, non-self-healing tier, cumulative upper bound.
- The three readings of ⑧c: recursive count of the temporary directory, top-level names, untracked-item list.
- The report's exception-handling chapter records the temporary-file count, and there is a separate sub-clause for self-healing of create-and-delete by the same command outside the repository.

### 3.3 Uncovered Surface and Revival Triggers

- Uncovered surface: temporary writes self-deleted before ⑧c and not declared, equivalent to trust plus manual review; declared truthfully.
- This slice must not claim that v1.39 already covers the ordering form; that limitation is preserved verbatim in the disposition column.
- Revival trigger: runtime command logs can serve as CI input and be parsed mechanically.

## 4. OB-100 Argument

### 4.1 None of the Three Candidate Forms Holds

- Narrow form using only untracked items: cannot cover the `tmp/` root because that directory is ignored.
- Broad form enumerating ignored items: the allowlist necessarily drifts, and it is time-consuming in a large repository.
- Precise form requires the active slice ID: that information is not in the repository, so the gate cannot derive it.
- There are two further structural obstacles: the criterion is undecidable in the version interval and in the CI scope; and it would duplicate the §5.1 disposition.

### 4.2 Conclusion and Triggers

- Conclusion: keep the §5.1 three-tier disposition frame; do not establish `G9-d`.
- Keep the existing trigger sentence: if untracked items are again greater than zero after ⑧c, re-evaluate, preferring the narrow form at that time.

## 5. Stop Point 1 and Landing

- User ruling of 2026-11-29 adopts all four items: a do not implement the AST upgrade; b accept the ⑧c record-state close-out; c do not establish `G9-d`; d confirm v1.87.
- Landing: in §12.4 flip the three disposition columns to "Disposed (P102 assessment)" and add annotations plus revival triggers; change the v1.87 log line to record the ruling outcome.
- Deferral: step 0 registers OB-151 (pilot deferred for the 28th consecutive time); the four elements and the not-a-precedent clause have both been written.

## 6. Review Chain

- ②③: documentation-type degradation; per the ruling, only flip disposition columns and add annotations.
- ⑤ pre-review: two rounds (r1 FINDINGS: 2 High + 3 Medium + 3 Low; r2 FINDINGS: pack metadata gaps N-1 / N-2); the 1+1 quota is exhausted, the gaps are mechanically closed and handed to ⑦ for confirmation.
- ⑥ skipped: this slice touches no `gate.js` or `selftest.js` criterion implementation, confirmed by ⑦ (P72 precedent).
- ⑦ independent final review: round 1 PASS WITH FIXES (2 Low, no Medium+); the ⑥ skip is confirmed and N-1 / N-2 are closed.
- Batch assistance: two batches of structural audit; summary in the evidence pack.

## 7. Gates and Verification

- Three scopes: tree and index are locally measured at `TOTAL_FAIL=0`; the CI scope reading is observed in the run after the push and recorded in the receipt (section 11.2).
- Self-test: `SELFTEST` 810/810 unchanged.
- Bilingual: the directive is fully equal across six shapes; the ledger is symmetric for the changed line count.
- Encoding and abnormal characters: all `.md` in the change set are BOM and LF; the abnormal-character diff set is empty.

## 8. Boundaries and Not Done

- Not changed: §2.2, §2.4, the §5.2 matrix, the §7.5 figures, the §6.3 criterion body, the §5.1 main text, the G5-b closed set.
- Not touched: `tools/gates/**`, `internal/**`, `ci.yml`, contracts, schemas, fixtures, workflows.
- Not done: no new ADR; no gitee; 0 probes.

## 9. Commit and CI

- Main commit: `cf4cdf4` (message `docs: close the P102 static-analysis upgrade assessment (v1.87)`).
- CI run `46282697567` (head `cf4cdf4`) is green on both legs on the first attempt; both `Gates` steps measured: `SELFTEST: PASS 810/810`, `GATE REPORT scope=ci changed=18`, `TOTAL_FAIL=0`; package-level `ok` ubuntu 21 / windows 15, `FAIL` 0; the three dispatch-only jobs are skipped as normal.
- This section was added by the docs-only backfill commit after CI went double green (section 11.2); that backfill commit's own run is observation only, and no commit is added for it.

```artifacts
docs/validation/static-analysis-upgrade-assessment.md	repo
docs/validation/static-analysis-upgrade-assessment_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/00-briefing.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/input-list.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/freedom-list.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/01-arch/01-arch-assessment.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/02-stop1-candidates.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/03-ruling-stop1.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/MANIFEST.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/SHA256SUMS.txt	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/04-reviews/05-pre-review-r1.txt	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/04-reviews/05-pre-review-r2.txt	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/04-reviews/batch-1-glm.txt	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/04-reviews/batch-2-glm.txt	repo
```
