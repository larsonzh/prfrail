# P133 exception registration draft (user rulings A′ + A″, 2026-12-21)

## 1.7.4 five elements

1. User same-turn authorization: user real ruling messages 2026-12-21 (A′ and A″), verbatim authorization for one additional Sol Max narrowed re-review r4 (A′) and a second and final one r5 (A″).
2. Independent record: ADR-060 (bilingual ADR register) plus report §11/§12 and this evidence record; decision-maker / date / reason / basis recorded.
3. Nature truthfully stated: exceeds the §7.5 M-tier ⑦ quota 1+2 by two narrowed re-reviews; contains a rule-semantics boundary; directly ruled by the user; the extra rounds are limited to P133; A″ is explicitly the last extra round.
4. Not precedent: these authorizations apply only to P133 and must not be cited as precedent.
5. Threshold: v1.98 window reset; r4 is case 1/3 and r5 is case 2/3 in the new window (below the 3-case threshold; no §7.5 revision slice triggered).

## 7.8.5 stop-decision five fields (r4 + r5)

- Object: ⑦ Sol Max narrowed re-review additional rounds r4 and r5 for P133.
- Round: 4 (A′), 5 (A″, last).
- Basis: §1.7.4 + §7.5 post-table escalation clause + user real rulings 2026-12-21 (A′/A″).
- Conclusion lines: r4 `RE-REVIEW: FINDINGS` (4 Medium + 1 Low; fixed by fix12 class sweep); r5 `RE-REVIEW: FINDINGS` (r4 five points closed; 3 Medium + 1 Low + 1 new-category residual; user ruling A″ item 4 => closeout path B, residuals registered, no pass/unlock claim, no new round).
- Quota accounting (R7.1):
  - ① `deep-reasoner` + DeepSeek V4 Pro: r1 (1 read; 1+1 budget).
  - ② `prfrail-implementer` + Flash: r1 + fix1..fix12 (mandatory implementation; production/script/test fixes; fix12 = class sweep under A″).
  - ③ `prfrail-tester` + Flash: r1–r3 (mandatory; G7-g).
  - ⑤ `deep-reasoner` + V4 Pro: r1–r2 (2/2 in budget; final PASS).
  - ⑥ `independent-reviewer` + MAI Code 2 Flash: r1–r3 (3/3 quota exhausted; r2 PASS; r3 FINDINGS HIGH registered RESIDUAL by user ruling).
  - Blind review: `independent-reviewer` + GPT-5.3-Codex regular 1 (mandatory; separate +1; FINDINGS remediated).
  - ⑦ Sol Max deep tier: r1–r3 (1+2 in budget; r3 FINDINGS); r4 (quota-exception narrowed re-review, new window case 1); r5 (quota-exception narrowed re-review, new window case 2; last).
  - ⑦ Neon cross: r1 (1 in budget; CROSS-REVIEW: FINDINGS; no additional round per user ruling).
  - ⑧ `prfrail-documenter` + Flash: pending (⑧a).
  - GLM batch assists: pending (⑧a).
  - Probes: 0.

## User ruling A′ (transcription)

- Disposition = A′: same-turn authorization for +1 narrowed re-review + HIGH registered RESIDUAL.
- ⑦ quota exception: one extra Sol Max narrowed r4 (input = fix diff + prior findings + mechanical readings; M-tier second re-review narrowed style). Neon no additional; ⑥ no additional (3/3 exhausted; r3 HIGH handled by next item).
- Fix list: Medium r2#2 handle-bound write/replace/delete (refuse if unable to bind); r2#4 timezone offset + comparison closed-set parity both ends + boundary cases; r2#5 all cleanup entries unified marker/ownership check; r2#6 production entry full-equality assertion + operator SID toggle accept/reject control + each successful bounded read assertion; Low r2#1 digest capture regression reuses real Step 3→Step 7 path; r2#3 FileStream explicit buffer 1; r2#7 refusal proof error case-sensitive full equality.
- ⑥ r3 HIGH (witness/state provenance): registered RESIDUAL; no code change; no pass claim. Threat-model statement (operator trusted executor; SECURITY.md trust boundary; state file write surface elevated-only, defend non-elevated forgery); ② true not unlock (③ false, C1 refuses non-current); "state != per-run tree provisioning" semantics and R6/A3 boundary pinned; report §7/§11 explicitly records RESIDUAL and cross-model divergence (stricter side retained); state file DACL/machine-level placement hardening is a candidate topic, not in this slice.
- r4 criterion: Medium+ zero => ⑧a → ⑨ → ⑧b → ⑧c → ⑩ request authorization (2 commit + 2 push); still Medium+ => stop and report again (no self-authorized extra rounds, no self-certified pass).
- Other boundaries unchanged: probes 0; elevated/secret legs user-executed (UNCOVERED truthfully recorded; formal state file and ② true per stop-1 ruling, missing credential = R-1 fail-closed); gate table/CONTRACTS/directive/schemas/fixtures/gates zero change; ⑧c keeps declarative persistent state list (admission state file + BYOK credentials); R/D summarized at ⑩ authorization report.
- Observation: new file `internal/adapters/managed_agent_local_account_proof_windows.go` (production package, not _test) is outside the ① plan file list — ⑧a report must state its responsibility and test coverage; remove or complete coverage if uncovered.
- Any automatic reply does not constitute a ruling.

## User ruling A″ (transcription, 2026-12-21)

- ⑦ quota exception (2nd and last): one additional Sol Max narrowed re-review r5. Registration = §1.7.4 five elements + §7.8.5 five fields + OB exception block (new window after v1.98 reset, case 2/3, below 3 threshold so no §7.5 revision-slice obligation) + "not precedent". Neon / ⑥ no extra.
- Fix scope = class-level full sweep (not point fixes); each class includes class sweep list + diff + test evidence; classes A (handle binding), B (comparison closed set), C (cleanup ownership), D (regression timing).
- r5 scope: narrowed input = fix diff (r4→r5) + r4 five findings + class sweep lists + mechanical readings; only verify five closures and class sweep coverage; any brand-new category => register as residual, no new round.
- Dual-track closeout (pre-authorized, no second stop): r5 Medium+ zero => ⑧a → ⑨ → ⑧b → ⑧c → ⑩ request authorization (2 commit + 2 push); r5 still Medium+ => closeout path B: residual item-by-item registration (report §7/§11 explicit list + r5 FINDINGS status truthfully recorded + no pass claim / no unlock claim), then same ⑧a → ⑩ flow; residual list attached to ⑩ authorization request.
- Boundaries unchanged: probes 0; elevated ACL/admission proof leg and BYOK secret leg user-executed, UNCOVERED truthfully; formal admission state not installed and ② production remains false; gate table/CONTRACTS/directive/schemas/fixtures/gates criteria zero change; ⑧c retains declarative persistent state list (admission state file + BYOK credentials); R/D summarized at ⑩; `managed_agent_local_account_proof_windows.go` responsibility and test coverage explained in ⑧a report.
- Any automatic reply does not constitute a ruling.
