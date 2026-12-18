# P129 ① proposal — GLM batch1 factual corrections (controller fact-fix note)

The archived ① proposal (`01-proposal.md`) is kept verbatim. The GLM batch1 clause/ledger check returned `BATCH 1: FINDINGS` with two Medium factual corrections that are adopted for the stop point 1 candidate package:

## C-1 (Medium): P126 ⑦ r4 outcome

- ① proposal §1 P126 row and key reading ② said r4 = `RE-REVIEW: PASS`.
- Disk-authoritative record: P126 report §6 / review chain and §12.4 OB-163 record r4 = `RE-REVIEW: FINDINGS` (Medium-1 residual: evidence-archive timing; main-read 1+3 exhausted, no extra round; user 2026-12-17 stop ruling). The P128 report already adjudicated the `FINDINGS` caliber (P126 report §7.1 table conflict recorded).
- P115 r4 did reach `PASS` within 1+3 (`docs/validation/s2-managed-identity.md:45`), so "only P126 reached PASS" is false in both directions.
- Corrected reading: within P97–P128, P115 r4 reached PASS inside 1+3; P125 / P126 / P127 exhausted 1+3 without reaching PASS (P125: r4 FINDINGS, R4-02 accepted via OB-161; P126: r4 FINDINGS, OB-163; P127: r4 all FINDINGS, then r5 exception and ② V4 Pro single-task per ADR-054). This correction strengthens the case for Option A.

## C-2 (Medium): out-of-quota ⑦ reads count

- ① proposal key reading ① said "5 out-of-quota narrowed ⑦ reads (P111/P113/P115/P124/P127)".
- Disk-authoritative count for P97–P128: 7 out-of-quota ⑦ reads — P97 (Hydrogen pilot read, OB-146; 1st), P111 r5 (3rd), P113 Neon supplement 1 read (§7.8.3 user-authorized row exception; OB-158; 4th), P115 Sol +1 (5th), P117 ⑦ +1 narrowed extra read (9th; `validation-report-P117.md` §4), P124 r5 (new window 1st), P127 r5 (new window 2nd). The same-class count chain in §12.4 records the 6th–8th instances as "待核" (suspected P112 / P114, not verified).
- Precision: P113 is a Neon cross supplement (not a narrowed main read); P115's +1 is a post-PASS fix-round re-review (not a residual-Medium closure read). Strictly, the "residual Medium closure-path" shape holds for P111 r5 / P124 r5 / P127 r5.
- The four instances cited in the ① proposal's revision-basis paragraph (P111/P115/P124/P127) remain accurate; the recommendation is unchanged.

## C-3 (Low): P108 attribution precision

- The "⑦ 第 2 例" label exists only in the §12.4 same-class exception block's first line ("P97 / P108 / P111：⑦ 额度加轮例外第 1 / 2 / 3 例"). The trigger paragraph and OB-157 row use role-neutral wording ("P108 第 2 例") and §1.7.4 (i) defines the exception class as "审查额度加轮（§7.5 任一角色）". Therefore the trigger chain P97(1)/P108(2)/P111(3) is compliant; even a strict ⑦-only recount reaches the threshold at P113 (P97=1 / P111=2 / P113=3, OB-158). The revision obligation is valid; the observation note should attribute the label issue precisely to the §12.4 same-class block entry.

## C-4 (Info): pointer location precision

- The `§7.5 R7.1` call-receipt resend-count pointer is in §5.4's S2 row (`docs/DELIVERY_DIRECTIVE.md:642`), not §5.2. No substantive impact.
- §2.2 / §5.2 / §8.2 pointers are pointer-only; §2.4 has no §7.5 reference; §6.3 / `tools/gates/**` contain no hard-coded §7.5 quota numbers.

## C-5 (Info): minor label drift

- P124 header risk is "M · 中高风险" (the 1+3 row usage is unchanged); the ① proposal's "高风险" label is a wording drift.
- ① proposal §5(e) says "GLM 批量 ≥2" while the start-up message / ledger say "×3"; the start-up message's ×3 controls.
