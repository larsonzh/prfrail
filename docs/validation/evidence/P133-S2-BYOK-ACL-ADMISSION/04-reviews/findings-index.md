# P133 findings index (review chain dispositions)

> Scope: every finding reported by ③ / ⑤ / ⑥ / blind / ⑦ rounds. Evidence tree excluded from prose gates; this index is archived for traceability.

| Round | Severity / count | Finding summary | Disposition / evidence |
|---|---|---|---|
| ③ r1 | Medium ×1 (F-1) | restricted kind could reuse dedicated admission state | fixed by fix2; closed in ③ r2 |
| ③ r1 | Low ×5 (F-2..F-6) | duplicate keys, timestamp edge, preserveScene cleanup, residue enumeration, production parsing test | F-2/F-3 closed fix3/fix4; F-4/F-5/F-6 closed fix3; ③ r2 verified |
| ③ r1 | Info ×3 | built-in SID switch unreachable, PS reparse/readback/state thaw boundary, elevated probe caliber | documented in report §7 / ③ report |
| ③ r2 | Low ×3 (L-1..L-3) | Unicode simple-fold duplicate key, lower-z negative parity, cleanup preserveScene | L-1/L-2 fixed fix4; L-3 closed; ③ r3 confirmed |
| ③ r3 | Low notes ×2 | Unicode simple-fold duplicate key and missing script lower-z negative | fixed fix4; ③ r3 `TEST: DONE` |
| ⑤ r1 | Low ×4 (L-P1..L-P4) + Info ×2 | C1 malformed options, reparse read, Clear reparse parent, domain-less env, Go->PS direction, user legs | L-P1..L-P3 fixed fix5; L-P4/I-1/I-2 documented; ⑤ r2 `PRE-REVIEW: PASS` |
| ⑤ r2 | 0 | no new findings | PASS |
| ⑥ r1 | High ×1 + Medium ×2 | setter trust/elevation boundary; dedicated local account shape; local SAM SID proof | Mediums fixed fix6 and closed in ⑥ r2; High treated as approved trust-model boundary then re-raised in ⑥ r3 |
| ⑥ r2 | 0 | no findings | `INDEPENDENT SCAN: PASS` |
| ⑥ r3 | High ×1 | witness/state provenance can be forged by ordinary caller; setter lacks elevation/token verification | REGISTERED RESIDUAL by user ruling A′; no code change; not claimed as pass; stricter cross-model divergence retained; report §7 |
| Blind r1 | Major ×1 + Medium ×1 | setter proof-witness binding; PS duplicate-key rejection parity | fixed fix7; see `07-blind-input.md` / receipt |
| ⑦ r1 Sol | High ×3 + Medium ×4 + Low ×1 | witness snapshot/timing; ACL matrix test gap; path boundaries; strict schema parity; opt-in; rerun cleanup; refusal diagnostics/readback | fixed fix8 + fix9; see r2 verification |
| ⑦ r1 Neon | High ×2 + Medium ×5 + Low ×2 | File.Replace null; reparse/TOCTOU; Go case keys; PS7 DateTime; Ordinal SID; credential SKIP; cleanup; production test false positive; diagnostics | fixed across fix8..fix11; credential SKIP preserved as UNCOVERED user leg |
| ⑦ r2 Sol | High ×1 + Medium ×5 + Low ×2 | producer digest timing; PS handle binding; read bound; schema parity; overlapping runs; production test reason/control; refusal exact text; overwrite distinction | fixed fix10a/fix10b/fix11a; see r3 verification |
| ⑦ r3 Sol | Medium ×4 + Low ×3 | PS handle-bound ops; time/path parity; all cleanup marker checks; production full equality/control; FileStream buffer 1; producer capture regression; refusal exact equality | fixed fix11a/fix11b; r4 verified r3 closure |
| ⑦ r4 Sol | Medium ×4 + Low ×1 | parent creation before bind; validation after replace; PS -ceq not ordinal; cleanup ownership omissions; witness regression order | fixed fix12 class sweep A/B/C/D; r5 verified r4 five points closed |
| ⑦ r5 Sol | Medium ×3 + Low ×1 | init writes/artifact/anchor lack marker guard; Leg 1 per-call ICACLS guard only before first; marker not claimed O_EXCL; test `EqualFold` final-path assertions | REGISTERED RESIDUAL under user ruling A″ closeout path B; not fixed in this slice; report §7 |
| ⑦ r5 Sol | New category ×1 (residual only) | temp file handle allows shared write; concurrent writer isolation not guaranteed | REGISTERED RESIDUAL under user ruling A″; no new round; report §7 |
| User A′ | ruling | ⑥ r3 High = RESIDUAL; +1 narrowed Sol r4 authorized (not precedent) | report §7 / §11; ADR-060 |
| User A″ | ruling | +1 last narrowed Sol r5 authorized (case 2/3, not precedent); class sweep fix12; dual-track closeout B applied | report §7 / §11; ADR-060 |
