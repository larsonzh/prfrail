# P129 input-list

All items are read-only references; disk text is authoritative, line numbers are locating hints only.

1. Directive: `docs/DELIVERY_DIRECTIVE{,_EN}.md` §7.5 (quota table + "revision trigger after the quota tiers are breached" paragraph), §12.4 (P127 tail escalation ruling row; "同类额度例外处置记录" block entries P124 / P126 / P127 / P128; "按比例抽查记录" block P128 entry), §5.2 selection matrix / §8.2 tier mapping / §2.2 / §2.4 pointer check, §7.7 blind review, §11.1 / §11.2 / §13.1.18 doc sync.
2. Convergence evidence: P111 `docs/validation/s2-argv-evidence{,_EN}.md`, P113 `docs/validation/fix-agent-cli-exec-bound{,_EN}.md`, P115 `docs/validation/s2-managed-identity{,_EN}.md`, P124 `docs/validation/s2-sg8-revalidation-2{,_EN}.md`, P125 `docs/validation/s2-gate-reassessment{,_EN}.md`, P127 `docs/validation/s2-assembly-identity-wiring-2{,_EN}.md`, P128 `docs/validation/p128-candidate-topics-governance{,_EN}.md` (§7 convergence traces + dispatch tables).
3. P119 report: `docs/validation/directive-review-dispatch{,_EN}.md` (OB-157 disposition and revision-trigger landing background).
4. v109 snapshot: `docs/t027/CHECKLIST_v109{,_EN}.md` §2 (P128 fact pack) and §4/§6 (option ② and P119 disposition pointer).
5. Ledger: `docs/t027/REMAINING_SLICES{,_EN}.md` P128 section.
6. Additional context: P97 / P108 / P111 trigger chain; P124 / P125 / P127 / P128 quota-boundary stops and exception registrations; P126 ① dual-case exception (同类第 1 例).

## Step 0 anchor readings (disk-verified 2026-12-18)

- HEAD = `f62c9b8`; origin/main = `f62c9b8`; porcelain = 0.
- Directive version = v1.97; SELFTEST = `PASS 849/849`.
- Three scopes: index `changed=0 TOTAL_FAIL=0`; tree `changed=0 TOTAL_FAIL=0`; ci `changed=4 TOTAL_FAIL=0` (f62c9b8 commit set relative to base, re-measured at step 0).
- tmp top-level = `.gitkeep` + `gates-cache`.
- Rolling window: v107=250 / v108=253 / v109=253 (LF count, no-tail caliber, CN = EN).
- Mechanism readings: ADR max = 54; OB max = 164; DR max = 23; pilot deferral independent registration slot = 33.
- Blind review determination (start-up, §7.7): mandatory triggers (ownership / shutdown / identity) do not hold; proportional window per the P119 new-window-first-slice caliber: the non-mandatory slices in this window are P119 (not drawn), P122 (not drawn), P128 (not drawn), and P129 (this slice, 4th) ⇒ draw 1 blind review (before ⑦, no checklist attached, counted +1 separately, regular tier `GPT-5.3-Codex (copilot)`). Rationale is recorded in report §7 and the §12.4 spot-check block.
- Environment: Windows local; no Ubuntu VM; no network proxy; no elevated leg; probes 0; elevated leg UNCOVERED cites the P124 caliber (not re-measured).
