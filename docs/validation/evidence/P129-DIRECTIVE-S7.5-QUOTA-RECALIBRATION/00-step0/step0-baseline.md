# P129 step 0 baseline (2026-12-18)

- Slice: P129 `DIRECTIVE-S7.5-QUOTA-RECALIBRATION`; type = governance (docs-only; directive §7.5 quota-tier revision, touches rule semantics); size M; medium-high risk; `[SLICE]`.
- Controller: `DeepSeek V4.1 Flash (deepseek)` Max, one tier for the whole slice; safety valve = two consecutive behaviour drifts -> stop and report to upgrade to V4 Pro.
- R / D baseline: R = 0, D = 0.
- Temp workdir: `tmp/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/` (only add until ⑧c).
- Evidence pack: `docs/validation/evidence/P129-DIRECTIVE-S7.5-QUOTA-RECALIBRATION/` (seed at step 0: `00-briefing.md`, `input-list.md`, `freedom-list.md`, `00-step0/*`, `MANIFEST.md`, `SHA256SUMS.txt`).

## Anchor verification

| Item | Expected | Disk reading | Match |
|---|---|---|---|
| HEAD | `f62c9b8` | `f62c9b8` | yes |
| origin/main | `f62c9b8` | `f62c9b8` | yes |
| porcelain | 0 | 0 | yes |
| Directive version | v1.97 | v1.97 | yes |
| SELFTEST | 849/849 | `SELFTEST: PASS 849/849` | yes |
| scope=index | TOTAL_FAIL=0 | changed=0 / TOTAL_FAIL=0 | yes |
| scope=tree | TOTAL_FAIL=0 | changed=0 / TOTAL_FAIL=0 | yes |
| scope=ci | TOTAL_FAIL=0 (changed=4 = f62c9b8 commit set relative to base) | changed=4 / TOTAL_FAIL=0 | yes |
| tmp top-level | `.gitkeep` + `gates-cache` | `.gitkeep`, `gates-cache` | yes |
| rolling window v107 / v108 / v109 | 250 / 253 / 253 | 250 / 253 / 253 | yes |
| ADR max | 54 | 54 (ADR-054 last) | yes |
| OB max | 164 | 164 (OB-164 last) | yes |
| DR max | 23 | 23 (DR-23 last) | yes |
| pilot deferral slot | 33 | 33 (OB-156) | yes |

## Pre-start determinations

- Blind review (§7.7): mandatory triggers (ownership / shutdown / identity) do not hold. Proportional window per the P119 new-window-first-slice caliber: non-mandatory slices are P119 (not drawn), P122 (not drawn), P128 (not drawn), and P129 (this slice, the 4th) ⇒ draw 1 blind review (before ⑦, no checklist attached, counted +1 separately, regular tier `GPT-5.3-Codex (copilot)`). Rationale recorded in report §7 and the §12.4 spot-check block.
- ⑦ tier (locked): directive semantic change = high-risk round ⇒ `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max deep tier main read 1+3 + `Gemini 4 Neon (copilot)` Extra High cross-check 1 read (same ring, counted as two rounds).
- ① tier: `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 (single case; no dual-case comparison).
- Environment: Windows local; no Ubuntu VM; no network proxy; no elevated leg; probes 0; elevated leg UNCOVERED cites P124 caliber (not re-measured).
- Pilot: ADR-051 dual-track ① -> not a pilot, no deferral (deferral slot stays 33).
- Stop point 1 is a real stop (§1.7.5); after the ① proposal, report five candidates and wait for the user ruling.

## Baseline gate readings (files in this directory)

- `step0-index.txt`
- `step0-tree.txt`
- `step0-ci.txt`
- `step0-selftest.txt`
