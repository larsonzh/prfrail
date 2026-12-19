# P130 step 0 baseline (2026-12-19)

- Slice: P130 `DIRECTIVE-S7.7-WINDOW-CLARIFICATION`; type = governance (docs-only; §7.7 counting-anchor caliber revision, touches rule semantics); size S-M; low-medium risk; `[SLICE]`.
- Controller: `DeepSeek V4.1 Flash (deepseek)` Max, one tier for the whole slice; safety valve = two consecutive behaviour drifts -> stop and report to upgrade to V4 Pro.
- R / D baseline: R = 0, D = 0.
- Temp workdir: `tmp/P130-DIRECTIVE-S7.7-WINDOW-CLARIFICATION/` (only add until ⑧c).
- Evidence pack: `docs/validation/evidence/P130-DIRECTIVE-S7.7-WINDOW-CLARIFICATION/` (seed at step 0: `00-briefing.md`, `input-list.md`, `freedom-list.md`, `00-step0/*`, `MANIFEST.md`, `SHA256SUMS.txt`).

## Anchor verification

| Item | Expected | Disk reading | Match |
|---|---|---|---|
| HEAD | `1eda20c` | `1eda20c` | yes |
| origin/main | `1eda20c` | `1eda20c` | yes |
| porcelain | 0 | 0 | yes |
| Directive version | v1.98 | v1.98 | yes |
| SELFTEST | 849/849 | `SELFTEST: PASS 849/849` | yes |
| scope=index | TOTAL_FAIL=0 | changed=0 / TOTAL_FAIL=0 | yes |
| scope=tree | TOTAL_FAIL=0 | changed=0 / TOTAL_FAIL=0 | yes |
| scope=ci | TOTAL_FAIL=0 (changed=2 measured) | changed=2 / TOTAL_FAIL=0 | yes |
| tmp top-level | `.gitkeep` + `gates-cache` | `.gitkeep`, `gates-cache` | yes |
| rolling window v108 / v109 / v110 | 253 / 253 / 255 | 253 / 253 / 255 | yes |
| ADR max | 56 | 56 (ADR-056 last) | yes |
| OB max | 164 | 164 (OB-164 last) | yes |
| DR max | 23 | 23 (DR-23 last) | yes |
| pilot deferral slot | 33 | 33 (OB-156) | yes |

## Pre-start determinations

- Blind review (§7.7, v1.98 literal): mandatory triggers (ownership / shutdown / identity) do not hold; under "closed formal slices only", closed non-mandatory P119 / P122 / P128 = 3 < 4 ⇒ not drawn. Rationale recorded in report §7 and the §12.4 spot-check block. The revised caliber applies from v1.99 and is not retroactive.
- ⑦ tier (locked): §5.2 selection matrix is the sole authority; this slice touches no security / machine-state / protocol semantics and is not a hard-gate / high-risk round ⇒ regular tier `GPT-5.3-Codex (copilot)` 1+4 (first slice under the v1.98 governance 1+4 quota); no Sol / Neon dispatch; no upgrade.
- ① tier: `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 (single case; no dual-case comparison).
- Environment: Windows local; no Ubuntu VM; no network proxy; no elevated leg; probes 0; elevated leg UNCOVERED cites the P124 caliber (not re-measured).
- Pilot: ADR-051 dual-track ① -> not a pilot, no deferral (deferral slot stays 33).
- Stop point 1 is a real stop (§1.7.5); after the ① proposal, report five candidates and wait for the user ruling.

## Baseline gate readings (files in this directory)

Raw readings were captured in a detached `HEAD` worktree at the same commit `1eda20c` (removed after capture) so that the baseline is not dirtied by the step 0 seed files. The main worktree readings before any edit were identical (`changed=0` / `changed=0` / `changed=2`, `TOTAL_FAIL=0`, `SELFTEST: PASS 849/849`).

- `step0-index.txt`
- `step0-tree.txt`
- `step0-ci.txt`
- `step0-selftest.txt`
