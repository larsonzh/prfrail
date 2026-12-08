# P114 report: `S2-STARTUP-RULING` (S2 startup ruling option selection · design complete · stopped at 10 without committing)

- Slice: `S2-STARTUP-RULING` (P114) · tier `[SLICE]` · size M · type = assessment / planning (docs-only) · low risk
- Date: 2026-12-06 · control = `DeepSeek V4.1 Flash (deepseek)` High · stop 1 ruled
- Chain: 1 and 5 `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1 · 2, 3, 8 Flash carriers · 6 skipped after 7 confirmation · 7 `independent-reviewer` + `GPT-5.3-Codex (copilot)` regular tier 1+2 · no blind review · zero probes
- Baseline: HEAD = origin = `a02365b` · directive v1.95 unchanged · working-tree changes only the ledger pair and the new evidence pack

## 1 Summary

- **Result**: the option selection, the S-G8 unlock predicate and the five-sub-slice roadmap are final; stop 1 was ruled by the user with a-e adopted in full (including BYOK-first).
- **Not implemented**: this slice changes no code, contract, schema, gate table or directive text; S-G1 / S-G8 stay `blocked`.
- **6**: skipped because the three section 7.2 conditions hold, independently confirmed `YES` by 7, quota untouched.
- **7**: one final review plus one re-review used (`PASS WITH FIXES` -> `RE-REVIEW: PASS`), zero Medium or higher.
- **R / D**: R = 0, D = 0; anchor drift is recorded as calibrated values, not counted as D (see section 7).

## 2 Stop-1 ruling transcription

| Item | Ruling | Landing |
|---|---|---|
| a | Option selection | Adopt A as primary (A1 first, A2 fallback) + B1 for the host-auth leg + C only as a Linux control; BYOK secret leg first as an addendum |
| b | Falsifiable assertion | Adopt `S-G8-unlockable := P1 ∧ P2 ∧ P3` and the four counter-examples as sub-slice 4 criteria input |
| c | Roadmap | Adopt the five sub-slices; the pilot status of sub-slices 1 and 4 is ruled when each is named; question 7 goes to the sub-slice 3 protocol-first review |
| d | Size and 7 tier | This slice stays M / Codex regular tier 1+2; sub-slices 1 and 3 keep `gpt-5.3-codex` |
| e | Models and rounds | This slice configuration is unchanged; the sub-slice 1 control upgrade is pre-registered only and grants nothing |
| Instruction | Execution | The ruling lands in design note section 8; the sub-slice 3 "section 7.4" typo becomes `docs/DELIVERY_DIRECTIVE.md` sections 5.2/7.5 |

## 3 Option selection

| Direction | Mechanism | Unlock proof | B2 link | Cost | Top risk | Outcome |
|---|---|---|---|---|---|---|
| A Dedicated managed identity | A persistent dedicated OS principal (A1 local account / A2 AppContainer) | Observe the managed principal token; the DACL denies every mutation right | Machine-discipline partial reuse; A2 inherits section 8.3 | Medium-high | Credentials reaching the managed identity (host-auth leg) | **Primary** |
| B Per-run restricted token | The operator identity plus a per-run restricted token (B1) | Derive T per run and judge with T measured directly | B1 barely reuses appcontainer-b2 | Medium | ACL automation and owner implicit-right semantics unproven | Host-auth leg and hardening layer |
| C S2 isolated host | A dedicated non-root uid on an isolated host or VM | The Linux half already suffices today | appcontainer-b2 not reusable | Low-medium | Cross-host evidence equivalence; does not unlock Windows S-G8 | Control host only |

- Primary: A1 first, A2 fallback; the BYOK secret leg unlocks the minimum S-G8 path and the host-auth leg lands with B1 (the verbatim ruling is in the evidence pack `03-stop1-ruling.md`).

## 4 Falsifiable S-G8 unlock assertion

**Predicate**: `S-G8-unlockable := P1 ∧ P2 ∧ P3`

| Precondition | Definition and evidence anchor |
|---|---|
| P1 | The managed identity or restricted token mechanism is implemented in the guard and the assembly injection surface and is really used by the assembly path |
| P2 | The managed identity yields 0 rights and nil from the guard precheck; Step 6b passes; a real dispatch happens |
| P3 | The seven P108 section 4.3 acceptance criteria are executable and each passes |

| Counter-example | Expectation |
|---|---|
| Conservation | Granting the managed principal any mutation right still yields REFUSED and zero dispatch |
| Identity regression | An unusable managed token is refused by both the spawn and the guard, never falling back to the operator token |
| S1 same-identity control | Re-testing with the operator token still yields REFUSED and the same digest |
| Platform equivalence | C-host evidence must never be written as Windows evidence, otherwise the assertion is void |

- This slice never claims S-G8 is unlocked; the disproof conditions are in design note section 4 (the managed process still runs as the operator, the guard judges the operator token yet returns nil, ACL provisioning still refuses with an unreproducible cause, Step 6b passes but any of the seven criteria is unexecutable).

## 5 S2 implementation sub-slice roadmap

| Order | Sub-slice | Size | Dependency | Pilot annotation |
|---|---|---|---|---|
| 1 | `S2-MANAGED-IDENTITY` | M | Stop-1 ruling + ADR-049 | Meets medium complexity, behaviour change, real gates and real review; pilot status ruled at naming time |
| 2 | `S2-ACL-PROVISION` | S/M | Sub-slice 1 | Not an implementation surface; pilot undecided |
| 3 | `S2-IDENTITY-EVIDENCE` | M | Sub-slice 2 | Touches contract semantics; 7 keeps `gpt-5.3-codex` |
| 4 | `S2-SG8-REVALIDATION` | M | Sub-slices 1, 2, 3 | Criteria land here; pilot status ruled at naming time |
| 5 | `S2-PRE-REASSESSMENT` | S | Sub-slice 4 | Assessment class, never a pilot |

- Dependency: 1 -> 2 -> 3 -> 4 -> 5; the sub-slice 3 contract revision goes through protocol-first review (the domain and vector extension of `CONTRACTS.md:231` and `:233`).

## 6 Status and boundaries

- **S-G1 / S-G8**: stay `blocked`; the unlock entry is the real S2 enforcement hookup followed by the pre-S2 reassessment (not executed here).
- **Gate table / directive / contracts / schemas**: untouched; no new ADR; `docs/validation/s1-exit.md` untouched.
- **Code**: untouched; the code anchors cited by the design note are design evidence only, not implementation.
- **Temporary files**: `tmp/P114-S2-STARTUP-RULING/`, append-only before 8c, cleared at wrap-up.
- **Commit**: this slice stops at 10, staging only and never committing; no push, no gitee.

## 7 Review chain

| Ring | Carrier | Rounds | Outcome |
|---|---|---|---|
| 5 | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` | 1+1 | r1 `PASS WITH FIXES` (1 Medium + 2 Low + 2 Info) -> r2 `RE-PREVIEW: PASS` |
| 6 | - | - | The three section 7.2 conditions hold; 7 confirmed `YES` to skip; the single-line record follows below |
| 7 | `independent-reviewer` + `GPT-5.3-Codex (copilot)` | 1+1 | r1 `PASS WITH FIXES` (1 Low + 1 Info) -> r2 `RE-REVIEW: PASS` |

- ⑥ skipped: the three section 7.2 conditions hold (documents and ledger only, no code/schema/script semantics, no state machine, gate criteria, evidence model or role authorization semantics), independently confirmed `YES` by 7, quota untouched.
- After the 5 quota was exhausted the control applied the two r2 Low/Info items itself (adding the `docs/DELIVERY_DIRECTIVE.md` prefix and the BYOK reference line) and handed them to 7 for confirmation; 7 r1 additionally calibrated `:326` to `:325-:327` from the disk.
- Anchor calibration (3): the P108 section 3.1 `runtime_agent.go:1488` drifted to `:1502/:1505`; the ruling `CONTRACTS:229` measures `:228`; F6 `observeDomain` `:775` calibrates to `:768`; the F3 refusal chain kept `:295/:304/:309/:325-:327/:376` across two independent measurements.
- Verbatim review receipts: four files under the evidence pack `04-reviews/` (5 r1/r2, 7 r1/r2); the verbatim ruling is `03-stop1-ruling.md`.

## 8 Mechanical readings and gates

- `SELFTEST`: `PASS 820/820` (this slice does not touch `tools/gates/**`).
- Three scopes (`--all --skip-base`): `tree` / `index` / `ci` all `TOTAL_FAIL=0`; the local `ci` reading applies to the previous commit and the real ci range appears after the push.
- Six-shape bilingual parity: the report pair is written by a generator with paired lines, so line count, heading line numbers, bold count, pipe count, blank count and backtick count all match.
- numstat symmetry: the ledger pair matches per file and the main-commit change set had the report pair at `123/0` vs `123/0`; `G4b` reports `newCjk=403` and `unknown=[]`.
- 8c whole-tree encoding: `tracked=5878`, `text=5779`, `binary=90`, `violations=48` (all inside frozen evidence packs; the non-frozen main tree and the P114 additions are both 0).
- Commit and CI: the main commit `5bd493e` with CI run `48040465765` is green on both legs; both legs `SELFTEST: PASS 820/820`, `GATE REPORT scope=ci changed=16`, `TOTAL_FAIL=0`; package ok: ubuntu 21 (15 Test + 6 Race), windows 15; `FAIL` 0.
- Boundary zero-touch: the changed path set is limited to the ledger pair, this report pair and the P114 evidence pack; `internal/**`, `docs/DELIVERY_DIRECTIVE{,_EN}.md`, `docs/CONTRACTS{,_EN}.md`, `schemas/`, `tools/gates/**`, `docs/validation/s1-exit{,_EN}.md`, `docs/ADR_REGISTER{,_EN}.md` and `docs/t027/CHECKLIST_v96.md` never appear.

## 9 Conclusion

- The stop-1 ruling is fully landed; the option selection and roadmap are reusable when sub-slice 1 starts; S-G8 stays `blocked` and the unlock predicate is sub-slice 4 criteria input.

DOCS: DONE

## artifacts

```artifacts
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/s2-startup-ruling.md	repo
docs/validation/s2-startup-ruling_EN.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/00-briefing.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/01-arch/01-arch-design.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/02-stop1-candidates.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/03-stop1-ruling.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/04-reviews/07-final-review-r1.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/04-reviews/07-final-review-r2.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/MANIFEST.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/SHA256SUMS.txt	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/freedom-list.md	repo
docs/validation/evidence/P114-S2-STARTUP-RULING/input-list.md	repo
```
