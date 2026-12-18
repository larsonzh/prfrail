# P128 step 0 baseline (2026-12-18)

- Slice: P128 `CANDIDATE-TOPICS-GOVERNANCE`; type = governance + assessment; size M-L; medium-low risk (topic ① touches directive semantics); `[SLICE]`.
- Controller: `DeepSeek V4.1 Flash (deepseek)` Max, one tier for the whole slice; safety valve = two consecutive behaviour drifts -> stop and report to upgrade to V4 Pro.
- R / D baseline: R = 0, D = 0.
- Deviations recorded after ①: **D = 1** — formal `docs/validation/evidence/P128-CANDIDATE-TOPICS-GOVERNANCE/00-briefing.md` was missing at step 0 (only tmp copy existed; §13.1.10), discovered by the ① comparison read; self-healed before stop point 1 with initial MANIFEST + SHA256SUMS; same precedent as P119 D-1. Not claimed as complete before ①.
- Temp workdir: `tmp/P128-CANDIDATE-TOPICS-GOVERNANCE/` (only add until ⑧c).

## Anchor verification

| Item | Expected | Disk reading | Match |
|---|---|---|---|
| HEAD | `32547bd` | `32547bd` | yes |
| origin/main | `32547bd` | `32547bd` | yes |
| porcelain | 0 | 0 | yes |
| Directive version | v1.96 | v1.96 | yes |
| SELFTEST | 849/849 | `SELFTEST: PASS 849/849` | yes |
| scope=index | TOTAL_FAIL=0 | changed=0 / TOTAL_FAIL=0 | yes |
| scope=tree | TOTAL_FAIL=0 | changed=0 / TOTAL_FAIL=0 | yes |
| scope=ci | TOTAL_FAIL=0 (changed=2 = v108 line-count fix commit set) | changed=2 / TOTAL_FAIL=0 | yes |
| tmp top-level | `.gitkeep` + `gates-cache` | `.gitkeep`, `gates-cache` | yes |
| rolling window v106 / v107 / v108 | 253 / 250 / 253 | 253 / 250 / 253 | yes |
| ADR max | 54 | 54 (ADR-054 last) | yes |
| OB max | 163 | 163 (OB-163 last) | yes |
| DR max | 23 | 23 (DR-23 last) | yes |
| pilot deferral slot | 33 | 33 (OB-156) | yes |

## Pre-start determinations

- Blind review (§7.7): not mandatory (ownership / shutdown / identity triggers do not hold). Two classes are separated per §7.7 ("apart from mandatory cases, 1 in every 4 slices"): the 7 blind reviews in P120 / P121 / P123–P127 are all identity-semantics mandatory reviews and do not count toward the proportional numerator; the latest four closed formal slices P124–P127 are all mandatory (0 proportional candidates); under the P119 new-window-first-slice caliber the non-mandatory slices are P119 (not drawn), P122 (not drawn), P128 (this slice, the 3rd), fewer than 4 ⇒ not drawn. Rationale recorded in report §7. (⑦ r1 correction: the earlier "7 blind reviews far above 1-in-4" rationale is withdrawn.)
- ⑦ tier: locked at stop point 1 (directive semantic change -> Sol Max 1+3 + Neon Extra High cross 1; pure assessment record -> Codex regular 1+1).
- Environment: Windows local; no Ubuntu VM; no network proxy; no elevated leg; probes 0; elevated leg UNCOVERED cites P124 caliber (not re-measured).
- Pilot: ADR-051 dual-track ① -> not a pilot, no deferral (deferral slot stays 33).

## Baseline gate readings (files in this directory)

- `step0-index.txt`
- `step0-tree.txt`
- `step0-ci.txt`

Raw step-0 gate logs are archived in this directory (copied from the temporary `09-gates/` workdir before cleanup).
