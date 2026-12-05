# P113 report: `FIX-AGENT-CLI-EXEC-BOUND` (executable-binding cap fix · stops at ⑩, no commit)

- Slice: `FIX-AGENT-CLI-EXEC-BOUND` (P113) · class `[SLICE]` · size M · medium-high risk (security semantics / machine state / probe path)
- Date: 2026-12-05 · controller at start = `DeepSeek V4 Pro (deepseek)` Max · ⑧a carrier = `DeepSeek V4.1 Flash (deepseek)` High
- Baseline: HEAD = origin = `b95b4be` · directive v1.95 unchanged · probes 0 · GLM 0

## 1 Conclusion

- Fix complete: `CopilotCLIExecutableMaxBytes` (`internal/adapters/ai_probe_copilot_executor.go`, exported) and `managedExecutableMaxBytes` (`internal/guard/executable_binding.go`) move from `64 << 20` to `256 << 20` (268435456 bytes); the real pinned CLI at 144,796,448 bytes is back inside the admission range.
- Sync surface: the constant references at `ai_install_proof.go:431` and in the two P83 tests follow the rename; the over-cap assertion in `internal/console/ai_test.go` now uses `adapters.CopilotCLIExecutableMaxBytes + 1`, so another constant drift turns that subtest red instead of testing a stale bound.
- Regression: two-sided tests in both packages - cap ±1, exactly at the boundary, a literal sentinel, the open-phase refusal wording with a nil handle, and a Windows rename control for handle release.
- **fail-closed and anti-DoS semantics preserved verbatim**: `allowTruncation=false`, the open-time refusal on `size > bound`, and a digest over the whole object; raising the cap only widens which objects may take part in identity proof.
- **Zero contract change**: `docs/CONTRACTS{,_EN}.md` and `schemas/**` untouched; the P112 structural block is lifted and C1 can be re-run.
- The review chain ①②③⑤⑥⑦ and the Neon cross-check are all closed; R = 0, D = 0, drift count 0.

## 2 Scope and boundaries

- Code surface: `internal/adapters/ai_probe_copilot_executor.go`, `internal/adapters/ai_install_proof.go`, `internal/guard/executable_binding.go`, `internal/console/ai_test.go`, the two P83 tests and the two new P113 tests.
- Document surface: the P113 section of `docs/t027/REMAINING_SLICES{,_EN}.md`, this report pair and the evidence pack `docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/`; `.go` plus the report pair together = 8 code files + 2 document files (full list in section 11).
- Untouched: `docs/CONTRACTS{,_EN}.md`, `schemas/**`, `tools/gates/**`, directive v1.95, the gate table, the CHECKLIST, and the 27 pending P112 items.
- Encoding and line endings: this report pair = UTF-8 with BOM + LF; `.go` = UTF-8 without BOM + LF (G4a PASS).

## 3 Implementation summary

- Cap value (stop 1 A): a fixed 256 MiB, covering the 144 MiB real image with about 1.85x headroom; no parameterised branch, so no new configurable surface.
- Exported constant: `CopilotCLIExecutableMaxBytes` replaces the package-private `copilotCLIExecutableMaxBytes`, so the console over-cap assertion can reference the same bound instead of copying a literal.
- Guard side: `managedExecutableMaxBytes` moves to 256 MiB in step, and the guard comment states that only the admission set widens while refusal and no-truncation stay unchanged.
- New tests (adapters): `TestP113ExecBoundConstantsArePinned`, `TestP113ExecBoundAdmitsAtCap` (cap minus one / exactly at the cap), `TestP113ExecBoundRefusesOverCap`.
- New tests (guard): `TestP113GuardExecBoundConstantIsPinned`, `TestP113GuardAdmitsAtCap`, `TestP113GuardRefusesOverCap` (open-phase wording plus nil handle, with a Windows rename control appended).
- Factual note: the literal sentinel is the only falsifiable point for drift - the two-sided boundary tests derive both the image size and the bound from the constant, so they stay green when it drifts.

## 4 Review chain and stops

| Step | Role carrier | Model | Rounds | Result |
|---|---|---|---|---|
| ① design | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` UI Max | 1 | `DESIGN: DONE` |
| Stop 1 | the user | — | — | the 2026-12-05 ruling adopted a–e as one batch (A fixed 256 MiB + exported constant + no blind sample + anti-drift clause) |
| ② implementation | `prfrail-implementer` | `DeepSeek V4.1 Flash (deepseek)` | 4 | main round + fix round 1 (three ⑥ findings) + fix round 2 (four ⑦ r1 findings) + comment fix round |
| ③ check | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 1 | 7 items all PASS, mutation samples reverted |
| ⑤ pre-review | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1 | `PRE-REVIEW: PASS` (no Medium+; several Info/Low) |
| ⑥ independent scan | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | 3 | r1 `FINDINGS` → r2 `PASS` → r3 compliance re-issue `PASS` |
| ⑦ final review | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 4 | r1 `FINDINGS` → r2/r3 `PARTIAL` → r4 `FINDINGS` (M3.2 open, quota exhausted, escalated to the user) |
| ⑦ Neon | `independent-reviewer` | `Gemini 4 Neon (copilot)` Extra High | 1 | one authorised read: M3.1/M3.2/M3.3 all closed (`CROSS-CHECK: PASS`), with Low-CC1 / Low-CC2 noted |

- All five stop-1 candidates a–e landed in the ruling: cap option, sync surface, contract-first determination, size and ⑦ tier, and the anti-drift clause.
- Every ② mutation self-check ran red → revert → green again; the seven ③ PASS items cover the constants, both boundary directions, the refusal wording, the handle and the rename control.
- ⑦ four reads: r1 reported M1/M2/M3 (Medium) and L1/L2/L3 (Low) plus I1 (Info); r2 and r3 were `PARTIAL`; r4 judged M3.2 still open and triggered stop condition ⑤ (quota exhausted).
- User ruling (2026-12-05): the ⑥ compliance re-issue (3rd call, inside the §7.5 quota, zero exception) and the one extra Neon read (§7.8.3 user-authorization row exception; four elements = adjudicator the user / date 2026-12-05 / reason the mandatory Neon duty / basis ruling item 2.2.b) were authorised together.
- That exception **must not be used as a precedent**; the same-class count = the 4th ⑦ quota exception (§7.5 revision duty still awaits user scheduling, triggered by OB-157).
- Anti-drift (stop 1 e): ②③⑤⑥, the four Sol reads and Neon all judged "not triggered" - digest / FileID comparison, `requireSameExecutableFile` and the stop mechanism are unchanged verbatim.
- Blind review = not sampled: P112 already ruled one sample and will honour it on its re-run; this slice changes a byte cap rather than decision logic, and ① judged that no §7.7 trigger word is hit.
- The ⑥ round-3 conclusion lines and five section headings are transcribed in order below; the body is filled in by the controller at ⑧b from the archive, with no drafting here.

```sixstage
## Section A
INDEPENDENT SCAN: PASS
审查对象：P113 最终形态，6 个改动文件与 2 个新测试。

## Section B
无 Medium+ 发现

## Section C
- 两个常量均锁定为 `256 << 20`（256 MiB）；同步面均已切到新常量。
- 越界哨兵覆盖恰好上限、上限减一字节及上限加一字节。
- fail-closed、拒绝截断及无句柄泄漏保持成立。
- P83 两向回归中只有常量引用同步，无身份判定逻辑改动。

## Section D
- `05-snapshot/` 六件快照齐全。
- 快照记录 8 文件 SHA-256 独立复算，`mismatch_total=0`。
- 定向回归 `go test -run 'TestP113|TestP83' ./internal/adapters ./internal/console ./internal/guard` 全绿。
- P113 新测试与快照中的聚焦测试均通过。

## Section E
结论范围与上一轮 PASS 一致：256 MiB 常量、同步面、哨兵、两向回归及 fail-closed 均成立。

INDEPENDENT SCAN: PASS
```

> Note: the fence holds the verbatim ⑥ round-3 text (archive `04-reviews/06-independent-scan-r3.md`); not a single word was altered in this draft.

## 5 Deviations and registrations

- Deviation a (two ② Minimal items): the guard refusal test gained a "byte bound" wording assertion and a small-image contrast = a stronger assertion shape; the literal mutation named in the brief is not realisable, so two genuinely falsifiable mutations replaced it.
- Deviation b (archive discipline): the ⑦ r2/r3/r4 receipts were not written to disk immediately (§13.1.13); they were back-filled verbatim and registered as-is; no dispatch-model drift in this slice (drift count 0).
- Deviation c (gate mid-state): ④ tree-scope G8-a is red mid-flight because the two evidence packs have no MANIFEST yet; ⑨ closes it by building MANIFEST + SHA256SUMS.
- Deviation d (quota exception): the extra Neon read is recorded in the §4 user ruling and in `04-ruling-7-stop-neon.md`.
- Counts: **R = 0, D = 0**; no mid-flight abort.

## 6 Contracts and security

- Contract surface: zero change under `docs/CONTRACTS{,_EN}.md` and `schemas/**`; the contract-first determination (stop 1 c) concludes §1.4 is not triggered.
- Contract wording line (⑦ L3): 不改变协议约束，但改变部分输入的可观察准入结果。
- EN counterpart: `The protocol constraints are unchanged, but the observable admission outcome changes for some inputs.`
- I1 erratum (the ③ original is kept; this report adds the note): the ③ wording "`requireSameExecutableFile` zero diff" is imprecise; what is true is that the decision logic is unchanged while the bounded-open call's argument follows the constant rename.
- EN erratum counterpart: `The comparison logic is unchanged; the bounded-open call now uses the exported limit constant.`
- Security semantics preserved: the open-time refusal on `size > bound`, `allowTruncation=false` never degrading to a prefix digest, and a digest over the whole object; the refusal path returns no handle.

## 7 Low risks and observations

- Low-CC1 (Linux install-source verification): `bound.ReadAll()` pulls the whole file into memory; with the cap at 256 MiB a 144.8 MiB CLI peaks at roughly 280–320 MiB. fail-closed is unchanged; P112's Linux VM run should watch memory headroom, and a separate slice should switch to a bounded ELF-header read if needed.
- Low-CC2 (review depth): ⑥ r3's Section D/E is thin, compensated by the four Sol reads and the Neon cross-check.
- Error-text number change: 67108864 → 268435456, with the error classification closed set unchanged.
- Test time increase: about 45–77 s for adapters and 8–16 s for guard; sparse streaming reads, no in-memory materialisation.

## 8 Mechanical readings

- Three scopes (`--all --skip-base`, ⑨ measured): tree / index / ci all `TOTAL_FAIL=0`.
- SELFTEST: `PASS 820/820` (unchanged; this slice never touched `tools/gates/**`).
- Base: `go build ./...` / `go vet ./...` / `go test -count=1 ./...` all green (15 packages ok, 0 FAIL).
- Mirror shapes and numstat: ledger pair +46/-0 vs +46/-0, report pair +194/-0 vs +194/-0, per-line shapes all equal.
- G4a OK (67 changed items, 55 excluded as the evidence tree); G4b `newCjk=474 unknown=[]` (zero whitelist additions).
- G6 all PASS; G7-b 134 artifact rows OK; G7-f 2 sixstage fences complete; G8-a 55 paths OK; G8-b 2 packs self-consistent (the P112 suspended pack and this pack).
- The three scopes under `--all --skip-base`, the SELFTEST value, the G4b new-character reading, numstat symmetry and the six shapes are all backfilled from the ⑨ actual reads; this draft pre-fills no numbers.

## 9 Commit and CI

- The main commit `dac8a33` (`feat: raise the agent executable binding cap to 256 MiB (P113)`, 67 items +3807/-14) is pushed to `origin/main` (SSH, `b95b4be..dac8a33`; not to gitee).
- CI run `47497447057` (head `dac8a33`, attempt 1): conclusion `success`; `Go ubuntu-latest` => success, `Go windows-latest` => success; the three dispatch-only jobs skipped as usual.
- The `Gates` step on both legs: `SELFTEST: PASS 820/820`, `GATE REPORT scope=ci changed=67`, `TOTAL_FAIL=0`.
- Package `ok`: ubuntu `Test` 15 ok + `Race` 6 ok; windows `Test` 15 ok; `FAIL` 0 (the target packages `internal/adapters` and `internal/guard` actually ran and passed on both legs).

## 10 Next steps

- Re-run P112 from C1: the a–e ruling, one blind sample, 8 paid runs / 190 premium are carried forward.
- Secondary block = the admin-only read-only install directory, to be prepared by the user as needed.
- The §7.5 revision duty (triggered by OB-157) still awaits user scheduling.

## 11 Change list (artifacts)

```artifacts
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/fix-agent-cli-exec-bound.md	repo
docs/validation/fix-agent-cli-exec-bound_EN.md	repo
internal/adapters/ai_install_proof.go	repo
internal/adapters/ai_probe_copilot_executor.go	repo
internal/adapters/p83_fixround5_tester_test.go	repo
internal/adapters/p83_fixround6_tester_test.go	repo
internal/adapters/p113_exec_bound_tester_test.go	repo
internal/console/ai_test.go	repo
internal/guard/executable_binding.go	repo
internal/guard/p113_exec_bound_tester_test.go	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/00-briefing.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/input-list.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/freedom-list.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/01-arch/01-arch-design.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/02-stop1-candidates.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/03-ruling.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-ruling-7-stop-neon.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/02-impl/02-implementer-receipt.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/03-checks/03-tester-receipt.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/07-final-review-r1.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/07-final-review-r2.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/07-final-review-r3.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/07-final-review-r4.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/04-reviews/07-neon-cross-check.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/05-snapshot/01-final-diff.txt	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/05-snapshot/02-mech-readings.txt	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/05-snapshot/03-tests.txt	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/05-snapshot/04-change-list.txt	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/05-snapshot/05-p112-baseline.txt	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/05-snapshot/06-hash-recheck.txt	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/MANIFEST.md	repo
docs/validation/evidence/P113-FIX-AGENT-CLI-EXEC-BOUND/SHA256SUMS.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/MANIFEST.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/SHA256SUMS.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/00-briefing.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/01-arch/01-arch-design.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-stop1-candidates.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-vm/00-step0/00-step0-transcript.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-vm/00-step0/01-probe-scripts.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-vm/02-execution-notes.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-vm/02-probe-ledger.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-vm/03-carrier-drift-impact.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-vm/04-blocked-2-adjudication.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-vm/replay.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-step0/00-step0.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-step0/01-pinned-cli-identity.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-step0/02-install-source-verifier.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-step0/03-acl-capability-probe.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/00-step0/04-cli-flags.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-execution-notes.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/02-probe-ledger.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1/01-stdout.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1/02-stderr.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c1/03-out-record-absent.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/c2/00-credential-probe.txt	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/chain-host.json	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/02-win/replay.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/03-ruling.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/04-ruling-blocked.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/freedom-list.md	repo
docs/validation/evidence/P112-S2-SG8-VALIDATION/input-list.md	repo
```

SLICE: READY_FOR_REVIEW
