# P133 review chain index (2026-12-20/21)

| Round | Role / model | Conclusion | Key findings / disposition |
|---|---|---|---|
| ① r1 | deep-reasoner / DeepSeek V4 Pro (deepseek) | DESIGN: DONE | plan r1; stop point 1 real ruling 2026-12-20 (option a + subject binding) |
| ③ r1 | prfrail-tester / DeepSeek V4.1 Flash | TEST: BLOCKED | F-1 Medium: restricted+Account could reuse dedicated state -> fixed fix2 |
| ③ r2 | prfrail-tester / Flash | TEST: DONE | F-1..F-6 closed; Low notes |
| ③ r3 | prfrail-tester / Flash | TEST: DONE | L-1 Unicode fold, L-2 lower-z negative -> fixed fix4 |
| ⑤ r1 | deep-reasoner / V4 Pro | PRE-REVIEW: PASS WITH FIXES | 0 Medium+; 4 Low (L-P1 dedicated SID options, L-P2 reparse read, L-P3 clear parent, L-P4 domain test env) + 2 Info |
| ⑤ r2 | deep-reasoner / V4 Pro | PRE-REVIEW: PASS | L-P1..L-P3 closed; L-P4/I-1/I-2 retained |
| ⑥ r1 | independent-reviewer / MAI Code 2 Flash | INDEPENDENT SCAN: FINDINGS | 1 High (setter trust/observation boundary), 2 Medium (dedicated account, local SAM SID proof) |
| ⑥ r2 | MAI Code 2 Flash | INDEPENDENT SCAN: PASS | Mediums closed; High accepted as approved plan trust-model boundary |
| Blind r1 | independent-reviewer / GPT-5.3-Codex | BLIND REVIEW: FINDINGS | 1 Major (setter witness binding), 1 Medium (PS duplicate-key scan) |
| ⑥ r3 | MAI Code 2 Flash | INDEPENDENT SCAN: FINDINGS | 1 High (witness/state provenance trust boundary; ⑥ quota 3/3 exhausted; registered RESIDUAL by user A′ ruling) |
| ⑦ r1 Sol | independent-reviewer / GPT-6.2 Sol Max | FINAL REVIEW: FINDINGS | 3 High + 4 Medium + 1 Low (witness snapshot/timing, ACL matrix test gap, path boundaries, strict schema parity, opt-in, rerun cleanup, refusal diagnostics/readback) |
| ⑦ r1 Neon | independent-reviewer / Gemini 4 Neon Extra High | CROSS-REVIEW: FINDINGS | 2 High + 5 Medium + 2 Low (File.Replace null, reparse/TOCTOU, Go case keys, PS7 DateTime, Ordinal SID, credential SKIP, cleanup, production test false positive, diagnostics) |
| ⑦ r2 Sol | GPT-6.2 Sol Max | RE-REVIEW: FINDINGS | 1 High + 5 Medium + 2 Low (producer digest timing, PS handle binding, read bound, schema parity, overlapping runs, production test reason/control, refusal exact text, overwrite distinction) |
| ⑦ r3 Sol | GPT-6.2 Sol Max | RE-REVIEW: FINDINGS | 4 Medium + 3 Low (PS handle-bound ops, time/path parity, all cleanup marker checks, production full equality/control, FileStream buffer 1, producer capture regression, refusal exact equality); ⑦ quota 1+2 exhausted |
| User ruling | user (real) 2026-12-21 | A′ | extra 1 Sol Max narrowed r4 authorized; fix list 4 Medium + 3 Low; ⑥ r3 HIGH = RESIDUAL trust-model declaration, no code, no pass claim; r4 Medium+ zero -> ⑧a→⑨→⑧b→⑧c→⑩ (2 commit + 2 push authorization request) |
| ⑦ r4 Sol | GPT-6.2 Sol Max | RE-REVIEW: FINDINGS | 4 Medium + 1 Low (parent creation before bind, validation after replace, PS -ceq not ordinal, cleanup ownership omissions, witness regression order); fixed by fix12 class sweep |
| User ruling | user (real) 2026-12-21 | A″ | last extra 1 Sol Max narrowed r5 authorized (quota exception case 2/3, not precedent); Neon/⑥ no extra; fix = class-level sweep A/B/C/D; r5 Medium+ zero => closeout A, remaining => closeout B residual registration and same ⑧a→⑩ flow |
| ⑦ r5 Sol | GPT-6.2 Sol Max | RE-REVIEW: FINDINGS | r4 five points closed; r5: 3 Medium (Marker ownership omissions: init writes, per-call ICACLS, marker O_EXCL claim), 1 Low (test EqualFold path assertions), 1 new-category residual (shared-write temp handle concurrency). Quota exception case 2/3; quota 1+2+2 exhausted; B closeout => residuals registered, no pass/unlock claim |

## Residual / divergence
- ⑥ r3 HIGH: witness/state provenance trust (operator is trusted execution party; state file write surface elevated-only; ② true is not unlock because ③ remains false and C1 refuses non-current). Registered RESIDUAL; not closed by code, not claimed as pass.
- Elevated ACL/admission proof leg and BYOK secret leg: user-executed; UNCOVERED in this session; formal state file absent; ② production remains false (fail-closed).
