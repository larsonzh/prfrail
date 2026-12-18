# P129 ③ tester findings disposition

- ③ dispatch: `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` (1 read, mandatory ≥1 per G7-g); verdict `TEST: FINDINGS`.
- Findings: Critical 0 / High 0 / Medium 1 / Low 3 / Info 7.

| Finding | Severity | Disposition |
|---|---|---|
| M-1: §12.4 P129 spot-check row asserted "widest reach ⇒ this slice drawn" without cross-slice comparison basis | Medium | **Fixed**: rewrote the CN/EN §12.4 spot-check P129 row to state the §7.7 proportional window count (P119 / P122 / P128 / P129, 4th non-mandatory slice ⇒ spot-check triggered) and that the stop-1 e ruling (user 2026-12-19) directs this slice's blind review once; removed the "widest reach" assertion and explicitly state no cross-slice reach comparison asserted, no retroactive draw on historical slices. Report §7 will record the same caliber. |
| L-1: ADR-055 CN "连续 5 片额度边界停报" overstated (P128 did not stop; P128 r4 was a within-quota narrowed PASS) and CN/EN not sentence-equivalent | Low | **Fixed**: CN → "连续 5 片触及额度边界：用满或例外 / 停报"; EN → "(five consecutive slices hit the quota boundary: full use or exception / stop)". |
| L-2: C.0bj lacked the "交付物 / Deliverables" row present in prior C blocks | Low | **Fixed**: added the Deliverables row (directive pair revision + report pair + evidence pack + ledger / ADR updates) in CN/EN. |
| L-3: ledger P129 status / closing line still said "stop point 1 pending ruling" | Low | **Fixed**: status = 🔄 started (2026-12-19 stop point 1 ruled, five items adopted; v1.98 / ADR-055 landed; completion record pending ⑧b); closing line updated in CN/EN. |
| Info: freedom-list F-3/F-4 approved-by pending | Info | **Fixed**: updated to the 2026-12-19 stop point 1 ruling (evidence pack re-synced). |
| Info: 02-stop1-candidates header date ambiguity | Info | **Fixed**: clarified start-up authorization date 2026-12-18 vs stop-1 ruling date 2026-12-19. |
| Info: C.0bj P108 note not explicit | Info | **Fixed**: appended the §12.4 first-line ⑦ label vs ADR-050 ⑤ class discrepancy note to the C.0bj Note cell in CN/EN. |
| Info: archived ① proposal keeps pre-correction facts | Info | **Recorded**: report and any citation must use `01-proposal-batch1-corrections.md` (C-1 / C-2) as the authoritative correction; the original proposal is archived verbatim by policy. |
| Info: G4b raw PASS evidence not yet in pack | Info | **Recorded**: ⑨ gate outputs (including G4b) will be archived in `05-gates/` at ⑧a / ⑨. |
| Info: P126 report internal r4 PASS/FINDINGS conflict | Info | **Recorded**: P129 adopts the FINDINGS caliber (OB-163 / P128 adjudication); P126 report and evidence pack stay frozen (no rewrite). |

Verdict after disposition: all Medium/Low findings resolved in text; Info items recorded.
