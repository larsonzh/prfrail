# P134 review chain index (2026-12-21/22)

> Every dispatched round maps to a six-field receipt under ../06-dispatch-receipts/. Workflow: 0 → ① → stop 1 → ② → ③ (G7-g mandatory) → ④ → ⑤ 1+1 → ⑥ ≤3 → blind 1 → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩.

| Round | Role / model | Receipt | Conclusion | Key findings / disposition |
|---|---|---|---|---|
| ① r1 | deep-reasoner / DeepSeek V4 Pro (deepseek) | 01-proposal-r1.json | DESIGN: DONE | plan r1 (apparatus and matrix, resolver wiring, mechanical criterion, stop-1 five candidates) |
| ② r1 | prfrail-implementer / DeepSeek V4.1 Flash (deepseek) | 02-implement-r1.json | IMPLEMENT: DONE | scheme X wiring; C6 process-kill matrix tests and PS rig |
| ② fix1 | prfrail-implementer / Flash | 02-implement-fix1.json | IMPLEMENT: DONE | ③ r1 seven Low disposed |
| ② fix2 | prfrail-implementer / Flash | 02-implement-fix2.json | IMPLEMENT: DONE | ⑤ r1 Low disposed |
| ② fix3 | prfrail-implementer / Flash | 02-implement-fix3.json | IMPLEMENT: DONE | ⑥ r1 Medium + two Low disposed |
| ② fix4 | prfrail-implementer / Flash | 02-implement-fix4.json | IMPLEMENT: DONE | ⑦ r1 Critical + 2 High + 3 Medium disposed |
| ② fix5 | prfrail-implementer / Flash | 02-implement-fix5.json | IMPLEMENT: DONE | ⑦ r2 Critical + 2 High + 3 Medium + 1 Low disposed |
| ② fix6 | prfrail-implementer / Flash | 02-implement-fix6.json | IMPLEMENT: DONE | ⑦ r3 class-level sweep (class A/B/C + LOW); IDE warning cleanup and publish retry follow-up |
| ② fix7 | coordinator + implementer / Flash | (no separate receipt; plan A′ applied by controller) | IMPLEMENT: DONE | remove -Replace and rollback rename surface; M1/M2/L1/L2 closed |
| ② fix8 | prfrail-implementer / DeepSeek V4 Pro (deepseek) | 02-implement-fix8.json | IMPLEMENT: DONE | r5 M1/M2/L1 closed under ADR-061 (temporary upgrade, not a precedent) |
| ③ r1 | prfrail-tester / DeepSeek V4.1 Flash (deepseek) | 03-verify-r1.json | TEST: PASS WITH FINDINGS | Low ×7 (F-1..F-7) → fix1 |
| ③ r2 | prfrail-tester / Flash | 03-verify-r2.json | TEST: DONE | fix7 re-verification: r4 six items CLOSED; Low ×3 non-blocking |
| ③ r3 | prfrail-tester / Flash | 03-verify-r3.json | TEST: DONE | fix8 re-verification: M1/M2/L1 CLOSED; conclusion PASS WITH FINDINGS (0 C/H/M, Low ×4 non-blocking) |
| ⑤ r1 | deep-reasoner / DeepSeek V4 Pro (deepseek) | 05-pre-review-r1.json | PRE-REVIEW: PASS WITH FIXES | Low ×3 + Info ×4 → fix2 |
| ⑤ r2 | deep-reasoner / V4 Pro | 05-pre-review-r2.json | PRE-REVIEW: PASS | three Low closed, no regression |
| ⑤ r3 | deep-reasoner / V4 Pro | 05-pre-review-r3.json | PRE-REVIEW: PASS | fix7 HIGH surface removal complete; High none; Low/info non-blocking |
| ⑤ r4 | deep-reasoner / V4 Pro | 05-pre-review-r4.json | PRE-REVIEW: PASS WITH NOTES | fix8 M1/M2/L1 CLOSED; 0 C/H/M; Low ×1 non-blocking |
| ⑥ r1 | independent-reviewer / MAI Code 2 Flash (copilot) | 06-independent-scan-r1.json | INDEPENDENT SCAN: FINDINGS | Medium ×1 + Low ×2 → fix3 |
| ⑥ r2 | independent-reviewer / MAI Code 2 Flash (copilot) | 06-independent-scan-r2.json | INDEPENDENT SCAN: PASS | Medium and Low closed |
| Blind r1 | independent-reviewer / GPT-5.3-Codex (copilot) regular tier | 07-blind-review.json | BLIND REVIEW: PASS WITH FIXES | Low ×1 (gate snapshot timing drift) → gate re-run on final staged set |
| ⑦ r1 Sol | independent-reviewer / GPT-6.2 Sol (copilot) Max | 07-final-review-r1-sol.json | FINAL REVIEW: FINDINGS | Critical ×1 + High ×2 + Medium ×3 → fix4 |
| ⑦ r2 Sol | independent-reviewer / GPT-6.2 Sol Max | 07-final-review-r2-sol.json | FINAL REVIEW: FINDINGS | Critical ×1 + High ×2 + Medium ×3 + Low ×1 → fix5 |
| ⑦ r3 Sol | independent-reviewer / GPT-6.2 Sol Max | 07-final-review-r3-sol.json | FINAL REVIEW: FINDINGS | Critical ×1 + High ×2 + Medium ×4 + Low ×1; quota 1+2 exhausted → stopped and reported |
| ⑦ r4 Sol | independent-reviewer / GPT-6.2 Sol Max | 07-final-review-r4-sol.json | FINAL REVIEW: FINDINGS | OB-165 extra narrowed read: r3 C1/H1 not closed (counted High ×2) + Medium ×2 + Low ×2 → fix7 |
| ⑦ r5 Sol | independent-reviewer / GPT-6.2 Sol Max | 07-final-review-r5-sol.json | FINAL REVIEW: FINDINGS | OB-166 last narrowed read: r4 six items CLOSED; Medium ×2 + Low ×1 → fix8 (ADR-061); no ⑦ re-read |
| ⑦ cross Neon | independent-reviewer / Gemini 4 Neon (copilot) Extra High | not dispatched | not dispatched | recorded truthfully: optional cross-review was not dispatched in this slice |
| GLM batch1 | deep-reasoner / GLM-5.3-Flash (glm) | 08-glm-batch1.json | GLM BATCH1: DONE | fix6 diff and residual list checked; 0 C/H/M; 3 residual Low non-blocking |
| ⑧a doc | prfrail-documenter / DeepSeek V4.1 Flash (deepseek) | 08-documenter.json | DOCS: DONE | report pair and evidence pack (this run) |

## Omitted verbose artifacts (size control)

The following delta diffs are not copied into this pack because of size; their numstat records are archived and the source path under the slice tmp directory is named here for traceability: 05-r1.diff (206,869 B), 05-r2.diff (212,096 B), 05-r2-delta.dat (1,510 B), 06-r2.diff (240,242 B), 07-r2.diff (331,168 B), 07-r3.diff (401,345 B). The fix6 delta 07-r4.diff, fix7 delta 07-r5.diff and fix8 delta 08-fix8.diff ARE archived. 03-verify rerun-matrix artifact tree (306 files) is likewise omitted; the final 05-evidence matrix archive is included verbatim.

## Residual / divergence

- r5 findings (Medium ×2 + Low ×1) closed by fix8 per ADR-061; ③ r3 and ⑤ r4 re-checked; ⑦ did not re-read (user ruling). No pass claim, no unlock claim.
- ③ r3 Low ×4 and ⑤ r4 Low ×1: non-blocking, registered in report §7.
- 〇.5 user execution legs (BYOK secret leg, elevated ACL/admission proof leg, Set-P133AdmissionState -Set) unfinished: ② production remains false (fail-closed).
