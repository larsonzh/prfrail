# P122 report: S2-PRE-REASSESSMENT (S-G1/S-G8 reassessment advice · advice only, no self-judgement · stopping at ⑩ without committing)

- Slice: `S2-PRE-REASSESSMENT` (P122; P114 roadmap sub-slice 5) · class [SLICE] · assessment (reassessment advice) · size S · low risk
- Date 2026-12-11 · orchestrator = `DeepSeek V4.1 Flash (deepseek)` High, one tier throughout
- Baseline: HEAD = origin = `a2fd2a5` · directive v1.96 not bumped
- Role chain: ①⑤ `DeepSeek V4 Pro (deepseek)` · ③⑧ `DeepSeek V4.1 Flash (deepseek)` · ⑥ `MAI Code 2 Flash (copilot)` · ⑦ `GPT-5.3-Codex (copilot)` standard tier · GLM `GLM-5.3-Flash (glm)` ×2 · no blind review · probes 0

## 1 Conclusion summary

- Advice only, no self-judgement: S-G1 stays "not passed" and S-G8 stays blocked; the gate table is not rewritten and no gate unlock is claimed.
- The predicate `S-G8-unlockable := P1 ∧ P2 ∧ P3` = **false**, with the P121 caliber quoted verbatim: the P1 half "the assembly path really uses it" does not hold, the P2 dispatch face is unreachable, and P3 is ① passed / ② R-1 / ③–⑦ structurally not executable.
- The assembly-identity wiring slice proposal is complete (name candidates, scope, size, ⑦ tier, probe face, step chain, risk list), every item marked "advice, awaiting the user's explicit naming and ruling".
- The three candidate topics each carry a disposal advice: two advised to be fixed in the directive, one advised to be fixed in the contract or criteria and to require protocol first.
- Gate-table zero change is fixed by five mechanical evidence items: the declared commit scope, an empty cached diff, name-only free of both paths, equal SHA256 and line counts before and after, and the boundary no-touch list.
- The S-G8 unlock path has three steps: wiring slice → revalidation again → reassessment before S2; none of the three constitutes an unlock claim by this slice.
- Boundary: zero gate table, zero directive, zero contract, zero schema, zero probes, zero VM, zero proxy.
- Metering: probes 0; R = 0 and D = 0; BYOK not supplied and therefore not applicable.
- Close-out: stopping at ⑩ to report for authorization (no commit), plan = 2 commits plus 2 pushes, origin SSH only, never gitee.

## 2 Stop-1 ruling transcription (user, 2026-12-11)

| Candidate | Ruling content |
|---|---|
| a report outline | adopt the fifteen-chapter outline of plan §7, covering all five blocks: S-G1 advice, S-G8 advice, the wiring-slice proposal, the three topics and the gate-table zero-change proof; any chapter added or removed must move the ② text and the G3/G7 shape together |
| b blind-review trigger recheck | confirm no blind review by default: an assessment slice has zero implementation change face and does not touch the implementation face of "ownership / shutdown / identity", following the P114 assessment-slice precedent; the proportional sampling window caliber is recorded truthfully in the ⑩ report |
| c environment confirmation | confirm probes 0, no VM, no network proxy; code anchors verified by read-only disk reads, anchor drift only registered and never patched into files |
| d pilot confirmation | confirm not a pilot (P114 roadmap L82 says assessment slices cannot be pilots, plus ADR-051 dual track ①), with no pilot metric attached |
| e model and round confirmation | confirm no tier upgrade: orchestrator Flash High; ①⑤ V4 Pro 1+1; ③ dispatched once; ⑥ MAI one read; ⑦ Codex standard tier 1+1; GLM ×2; ⑧ dispatched; ② not dispatched |
| additional ruling | the Medium+ risks in plan §4.7 (missing permissions and privileges, credential arrival and the like) are candidate path risks of a future wiring slice and are not part of this slice's design face, so stop condition ① is not triggered; the report must mark every such row "a wiring-slice candidate risk, to be ruled item by item when the wiring slice starts", and the proposal keeps the full risk list |

Discipline: this slice does not judge S-G1 or S-G8 by itself, keeps the gate table unchanged (five mechanical evidence items), and changes neither the directive, the contract nor the schema; ⑩ reports the "2 commits + 2 pushes" authorization, origin SSH only, never gitee.

## 3 Predicate and P121 caliber restatement

Predicate: `S-G8-unlockable := P1 ∧ P2 ∧ P3` (adopted by P114 stop-1 ruling b); the P121 revalidation conclusion = **false**, and S-G8 stays blocked.

| Factor | Status | Evidence anchor (locating hint, the on-disk text governs) |
|---|---|---|
| P1 the assembly path really uses it | **does not hold on one half** | the `ProcessSpec` literal at `internal/adapters/agent_runner_pinned_cli.go:294` carries no `Identity` (zero value = current); `AgentRunnerProcessConfig` has no identity field (`internal/adapters/agent_runner_replay_dispatcher.go:41`); the P115 report already recorded "production assembly still calls as current" |
| P2 the real dispatch face | **unreachable** | the Step 6b policy freeze (`internal/console/runtime_agent.go:376`) precedes the Step 8 engine (`:465`); this slice claims 0 permits and has no run directory |
| P3 the seven acceptance items | **partially executed** | ① host-auth `ai check` passed (`exit=0`, `ok=true`, `status=available`, `requestsUsed=1`); ② BYOK confinement and injection = R-1 (credentials not supplied); ③–⑦ structurally not executable (fail-closed attribution) |

Four counterexamples (P121 §4):

- ① conservation: the elevated leg PASS, `elevated-summary.json` all green, zero residue.
- ② identity regression: non-elevated 19 PASS / 2 SKIP, the elevated legs green, derivation failure means refusal and never a fallback to the operator token.
- ③ S1 same-identity control: both the name and the handle form REFUSED, the digest not equal across instances, root cause = the observation line carries the FileID (authoritative root-cause file `03-ce/ce3/ce3-03-digest-root-cause.md`).
- ④ platform equivalence: all evidence is Windows local-host, with no cross-host equivalence claim.

Overturn conditions (P121 §5):

- ① the managed process still uses the operator token: not applicable, the process never starts.
- ② judges the operator token yet returns nil: no triggering evidence.
- ③ REFUSED after ACL provisioning with irreproducible attribution: no triggering evidence, both forms REFUSED with constant attribution.
- ④ Step 6b passes but any of the seven items is not executable: no triggering evidence, the premise does not hold.

Line-number caliber: the line numbers of `internal/adapters/agent_runner_replay_dispatcher.go:41`, `internal/adapters/agent_runner_pinned_cli.go:294`, `internal/console/runtime_agent.go:376` and `:465` are locating hints only, and the on-disk text governs.

## 4 S-G1 reassessment advice

Current state: the gate table S-G1 = "the CLI can really start an admitted AI candidate and bill it", status not passed, the criterion taken from the Q2=(a) literal, basis = P76 §4 and ADR-046.

- **Maintain**: in the P121 predicate, P2 "the real dispatch face is unreachable" directly negates the antecedent "really start and bill", no new evidence supports a change, so not passed stands unchanged.
- **Reassessment trigger**: once the assembly-identity wiring slice lands and a further S-G8 revalidation shows a real dispatch (permit claimed, R published, launch-intent→identity) together with completed and a billing record, S-G1 enters the reassessment face.
- **Evidence needed for reassessment**: all seven P3 items executable and passing, including a forward run end-to-end completed with the six facts, metering decoding, matrix comparison and the three negative cases; the `ai check` availability record does not substitute for the run-level contract.

## 5 S-G8 reassessment advice and unlock path

Basis for keeping it blocked:

- The predicate `S-G8-unlockable := P1 ∧ P2 ∧ P3` = **false** (P121 §1 and §5 caliber, see the table in chapter 3).
- The P112 direction 2 close-out caliber continues: S-G8 is structurally blocked on a Windows S1 same-identity host, and fail-closed is the intended design (P85 T2/F01 and the `docs/SECURITY.md` trust boundary).
- Gate-table basis chain: P75 A2 and ADR-045, P76 §6, P108 unchanged, P109 assembled, P110 and P111 unchanged, P112 direction 2 close-out, P121 predicate false.

Three-step path: the wiring slice (filling the P1 half) → a further S-G8 revalidation (input = the wiring-slice artifacts plus the P114 predicate, the four counterexamples and the P121 seven-item four-column evidence template) → reassessment before S2 (the conclusion ruled separately).

| Factor | Minimal sufficient condition (P114 §4 definition) | Current gap |
|---|---|---|
| P1 | the managed identity or restricted token mechanism implemented in guard, and really used by the assembly path | the guard side landed in P115; the assembly side lacks the wiring: `AgentRunnerProcessConfig` has no identity field and the `ProcessSpec` literal at `agent_runner_pinned_cli.go:294` carries no `Identity` |
| P2 | a guard precheck run under the managed identity yields 0 rights and returns nil, Step 6b passes, a real dispatch happens | the Step 6b freeze (`runtime_agent.go:376`) precedes the Step 8 engine (`:465`); 0 permits claimed and no run directory |
| P3 | the seven acceptance items executable and each passing | ② BYOK credentials not supplied (R-1); ③–⑦ depend on real run artifacts and are structurally not executable |

This slice does not claim an unlock of S-G8 and does not rewrite the S-G8 gate-table status; the gaps above can only be closed by a later implementation slice and revalidation slice.

## 6 Assembly-identity wiring slice proposal (advice, awaiting the user's explicit naming and ruling)

Three name candidates, recommending `S2-ASSEMBLY-IDENTITY-WIRING`:

- `S2-ASSEMBLY-IDENTITY-WIRING` (assembly identity wiring), consistent with the P121 wording "the wiring gap = the P1 half", recommended.
- `S2-RUNTIME-IDENTITY-INJECTION` (runtime identity injection wiring), highlighting the `runtime_agent.go` injection face.
- `S2-CONSOLE-IDENTITY-HOOKUP` (console injection-face identity hookup), highlighting the `internal/console` side.

Scope (four steps):

1. On the `internal/console/runtime_agent.go` injection face at `:1502` and `:1505`, the assembly side reads the managed identity configuration and passes it down.
2. `AgentRunnerProcessConfig` gains an identity field, reusing the `IdentityKind` closed set already landed in P115, with the zero value = current.
3. The `ProcessSpec` literal at `internal/adapters/agent_runner_pinned_cli.go:294` passes `Identity` through, with a non-zero value only when the assembly supplies it explicitly.
4. No new guard mechanism (P115 landed it) and no contract or schema change (the frozen anchor still goes through the four-slot domain `:2`).

Size: M–L, spanning the `internal/console` and `internal/adapters` packages; if launch-intent chain identity recording is involved it leans to L, so declare the M-tier quota at start and keep room for an upgrade.

⑦ tier: deep tier candidate (`gpt-6.2-sol` Max main read with `gemini-4-neon` Extra High cross-check, the combination requires same-turn authorization); this slice touches identity and handle semantics, which is the §5.2 deep-tier criterion, and the applicability-exclusion sentence states explicitly that `gpt-5.3-codex` and `gemini-4-carbon` must not carry a deep-water final review alone. Cost caliber = Sol 200/1000, Neon 300/1500 Credits/1M tokens, with the count taken from the §7.5 slice-tier row (M tier 1+2, or 1+3 if ruled high risk or L tier).

Probe face: the wiring slice is advised at probes 0, with wiring correctness covered by unit tests and the full-chain test; the follow-up "S-G8 revalidation again" slice needs real candidate probes, with its quota ruled separately when that slice starts.

Step chain: `0 → ① → stop-1 → ② → ③ → ④ → ⑤ → ⑥ → ⑦ → ⑧a → ⑨ → ⑧b → ⑧c → ⑩` (stopping at ⑩ to report for authorization, no commit).

Per the user's additional ruling, every risk in the last column of the table below is a wiring-slice candidate risk, to be ruled item by item when the wiring slice starts:

| Risk | Level | Description and mitigation | Attribution |
|---|---|---|---|
| Missing permissions and privileges | Medium+ | the local non-elevated token lacks four privileges such as `SeAssignPrimaryTokenPrivilege`; A1 needs the `proofrail/agent-runner` credential and `LogonUserW(BATCH)`; the elevated leg must be run by the user personally | a wiring-slice candidate risk (属接线片候选风险、待接线片起跑时逐条裁定) |
| Token lifecycle and orphan processes | Medium | the dedicated principal is persistent; the existing Job `KILL_ON_JOB_CLOSE` discipline is unchanged; cleanup enumerates by principal | a wiring-slice candidate risk (属接线片候选风险、待接线片起跑时逐条裁定) |
| Rollback and machine change | Medium | ACL provisioning is a paired apply and revert with a baseline; rollback = the current S1 refusal state, safety not lowered and availability unchanged | a wiring-slice candidate risk (属接线片候选风险、待接线片起跑时逐条裁定) |
| Evidence revisitable | Medium | before the dedicated principal SID enters the frozen anchor, a per-run restricted SID vanishes with the process and the evidence chain is weak; the A1 persistent principal is preferred | a wiring-slice candidate risk (属接线片候选风险、待接线片起跑时逐条裁定) |
| Assembly regression face | Medium | "zero value = current, behavior unchanged" must be pinned; console full-chain unit tests regress | a wiring-slice candidate risk (属接线片候选风险、待接线片起跑时逐条裁定) |
| fail-closed regression | Medium | derivation failure refuses via an `ErrSpawnOwnership`-class error and never falls back to the operator token, pinned by the counterexample unit test, and the wiring must not break it | a wiring-slice candidate risk (属接线片候选风险、待接线片起跑时逐条裁定) |

## 7 Disposal advice on the three P121 candidate topics

| Topic | Advice | Reason | Cost |
|---|---|---|---|
| ① three-way classification caliber for ⑤⑥⑦ remediation subjects (orchestration artifacts / sub-agent output artifacts / hard-boundary list) | advise fixing it in the directive text, tightening §3.2 and §3.3 | it has run under the same caliber for two consecutive slices and reached maturity; the remediation-subject register column can be mechanized into the §11.3 dispatch and remediation record face | needs a governance slice, a ⑦ review and a version bump; wording ambiguity introduces a new criteria face |
| ② adjudicating orchestrator script means (read-only query and mechanical transform versus semantic authoring) | advise fixing it in the directive text | the criteria boundary is clear: read-only queries and mechanical transforms are handled as tools and placed in `tmp/` for deletion after use; output carrying semantic content is dispatched to the matching role; a script that must be committed goes through ② and the review chain | mechanical transform versus semantic authoring still has a blurred boundary on edit-type scripts, so fixing it needs an enumerated closed set |
| ③ counterexample ③ cross-instance digest caliber correction | advise fixing it in the contract or criteria: the digest-equality criterion should become "determinism on the same directory instance plus a constant refusal reason" | the observation line carries the FileID, so cross-instance byte equality is structurally impossible (`ce3-03` authoritative root-cause file) while per-instance determinism is empirically proven; the current caliber will inevitably be hit again at the next revalidation | this is a contract revision, so it needs a protocol-first standalone slice, costing more than an ordinary directive fix |

This slice changes neither the directive nor the contract; the above is registered as disposal advice only, and the user rules whether to start a slice.

## 8 Gate-table zero-change proof

Five mechanical evidence items:

1. Declared commit scope: the `artifacts` fence contains neither path; the ledger P122 section names the two files only inside the zero-touch boundary clause (a negative mention, not a change surface).
2. Empty cached diff: `git diff --cached -- docs/validation/s1-exit.md docs/validation/s1-exit_EN.md` prints nothing.
3. name-only free of both paths: neither `git diff --name-only` nor numstat contains the two paths above.
4. Equality before and after: at step 0 and at the ⑨ and ⑧b time points the SHA256 and the LF line count are taken for both files and are equal before and after.
5. Boundary no-touch list: both files are on this slice's boundary no-touch list, mechanically re-read before ⑧b to confirm no change, with the gate-table status rows cited read-only and never rewritten.

Current readings:

- `docs/validation/s1-exit.md` SHA256 = `0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC`, bytes 10221, LF line count is 76.
- `docs/validation/s1-exit_EN.md` SHA256 = `6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A`, bytes 11792, LF line count is 76.
- For both files, `git diff` and `git diff --cached` are both empty.

## 9 Review chain record

| Step | Carrier | Rounds | Conclusion |
|---|---|---|---|
| ③ fact check | `DeepSeek V4.1 Flash (deepseek)` | r1 | `TEST: DONE`; all 4 Low findings remediated and confirmed by ⑤ r1 |
| ⑤ pre-review | `DeepSeek V4 Pro (deepseek)` | r1 and r2 | r1 `PRE-REVIEW: PASS WITH FIXES` (3 Low) → r2 `PRE-REVIEW: PASS` |
| ⑥ independent scan | `MAI Code 2 Flash (copilot)` | r1 and r2 and r3 | r1 `FINDINGS` (2) → r2 `FINDINGS` (3 downstream time-point dependencies) → r3 `INDEPENDENT SCAN: PASS`; final transcript in the fence of this section |
| blind review | not sampled | 0 | an assessment slice has zero implementation change face, not sampled per stop-1 ruling b |
| ⑦ final review | `GPT-5.3-Codex (copilot)` standard tier | r1 and r2 | r1 `FINAL REVIEW: PASS WITH FIXES` (2 Medium) → r2 `RE-REVIEW: PASS` |

The conclusion rows and the remediation mapping are backfilled by the orchestrator after the reviews finish.

> ⑥ independent-scan original text (r1, transcribed verbatim; the fence body is not rewritten):

```sixstage
## Section A 范围

- 盲隔离只读复扫；未读取或复核 ⑤/⑦结论，未修改文件。
- 输入覆盖：[P122 CN 报告](docs/validation/s2-pre-reassessment.md)、[P122 EN 报告](docs/validation/s2-pre-reassessment_EN.md)、证据包、[P121 报告](docs/validation/s2-sg8-revalidation.md)、只读 gate/status/diff 命令。
- 扫描对象：切片证据是否自洽成立，不自行改判或宣称解锁。

## Section B 发现

- 本轮结论：`PASS`；未发现需升为新 FINDINGS 的切片内容缺陷。
- 唯一红项 `G7-c` 是时点说明：报告 §9 的上一轮嵌入转录在 [CN L170](docs/validation/s2-pre-reassessment.md#L170)、[CN L171](docs/validation/s2-pre-reassessment.md#L171)、[CN L172](docs/validation/s2-pre-reassessment.md#L172) 保留三行缺 `disposition` 的 finding；EN 同位。该围栏将由本轮 r3 终版替换，故不计为新实质发现。
- `G7-b`、`G7-f`、`G8-b` 均已现地通过；本轮未出现解锁或门表改写证据。

## Section C 证据与推理

- 判定式与 P121 一致：`S-G8-unlockable := P1 ∧ P2 ∧ P3 = false`，见 [P122 判定式](docs/validation/s2-pre-reassessment.md#L11)。
- 四反例引用：[①守恒](docs/validation/s2-sg8-revalidation.md#L46)、[②身份回归](docs/validation/s2-sg8-revalidation.md#L47)、[③ S1 同身份对照](docs/validation/s2-sg8-revalidation.md#L48)、[④平台等价](docs/validation/s2-sg8-revalidation.md#L49)均与 P121 原文一致。
- 代码锚点实测：`AgentRunnerProcessConfig` 在 [L41](internal/adapters/agent_runner_replay_dispatcher.go#L41) 无身份字段；[Pinned CLI ProcessSpec](internal/adapters/agent_runner_pinned_cli.go#L294) 无 `Identity`；[Step 6b](internal/console/runtime_agent.go#L376) 先于 [Step 8](internal/console/runtime_agent.go#L465)。
- 门禁现地读数：`SELFTEST PASS 849/849`；tree `changed=22`、`TOTAL_FAIL=1`；唯一红项为 `G7-c`，`G7-b/G7-f/G7-g/G8-a/G8-b` 均 PASS。
- 门表零改动五件证据：
  1. 暂存范围仅台账、报告对与 P122 evidence，22 件中无门表件。
  2. 两受保护门表文件的 unstaged/cached diff 均为空。
  3. `name-only` 不含两受保护路径。
  4. CN [L141](docs/validation/s2-pre-reassessment.md#L141) 与 EN [L142](docs/validation/s2-pre-reassessment.md#L142) 声明的 Hash、字节数与实际复核一致；LF 均为 76、BOM true、CR0。
  5. 无准则、契约、schema、`internal/`、VM、代理或门表状态改动。
- 受保护 Hash：`0786414927BE3685B725F4C49AD1C7AD2AE6B88A3F21850954ABD62F5E20A4FC`、`6CF72DCA8DC4EB633EF07E4136E4DF0BBC245A2330287DBE13708851B4339C8A`。
- CN/EN：G3(a) PASS；复核 LF 均为 279、BOM 均 true、CR 均为 0，镜像门通过。
- 证据包：[MANIFEST](docs/validation/evidence/P122-S2-PRE-REASSESSMENT/MANIFEST.md#L1) 与 `SHA256SUMS` 为 14/14；14 项载荷逐件匹配，无缺失、额外、字节或编码不符；G8-a/G8-b 均 PASS。

## Section D 可证伪性审计

- r3 替换报告 §9 后若 `G7-c` 仍红，时点说明转为 FINDINGS。
- 若证据包任一 SHA、字节数、载荷集合或 G8-b 出现不符，PASS 转为 FINDINGS。
- 若受保护门表出现工作区/暂存 diff 或 Hash 变化，五件零改动证据立即推翻。
- 若 P1/P2/P3 有任一实质转真、出现真实 dispatch/completed/计费或报告改称解锁，当前 S-G1/S-G8 建议结论失效。
- 若 CN/EN 镜像、六段围栏或边界零改动回归红，证据包结论不得成立。

## Section E 无法验证与推翻条件

- 按盲隔离未核验 ⑤/⑦结论正文，无法证明其转审结论在隔离外无独立缺口。
- 未重跑真实 permit/run、BYOK、VM 或 CI；本轮结论仅覆盖当前磁盘、暂存范围、本机 gate 与已归档证据。
- 步骤 0、⑧b、⑨ 的历史原始快照不能追溯式完全复验；[09-gate-readings](docs/validation/evidence/P122-S2-PRE-REASSESSMENT/05-gates/09-gate-readings.txt#L1) 只能作为时点工件读取。
- 推翻条件为 r3 替换未落地、G7-c 持续红、门表或边界变化、证据包不自洽、P121 判定式前提改变，或报告改写门表状态。

INDEPENDENT SCAN: PASS
```

Proportional sampling: not sampled in this slice, with the window caliber recorded in the ⑩ receipt.

## 10 Metering and accounts

- Probes 0: this slice makes no real external call, starts no VM and opens no proxy.
- ⑥ independent scan: 3 reads (quota 3 exhausted; r1 and r2 returned FINDINGS, r3 PASS).
- ⑦ standard tier: 1 final review and 1 re-review (S-tier row quota 1+1).
- GLM cross-check ×2 (batch1 and batch2 both OK).
- R = 0 and D = 0.
- BYOK not supplied, therefore not applicable: this slice has zero external calls and no confinement or injection execution face.

## 11 Mechanical readings and gates

- SELFTEST: `SELFTEST: PASS 849/849`.
- Three scopes (⑨ final): tree `changed=23` `TOTAL_FAIL=0`; index `changed=23` `TOTAL_FAIL=0`; ci `changed=4` `TOTAL_FAIL=0`.
- G3(a) bilingual symmetry: DEV_PLAN pair `+1/-1` against `+1/-1`; ledger pair `+19/-0` against `+19/-0`; report pair `+284/-0` against `+284/-0`.
- G4b (⑨ final): `newCjk=514 unknown=[]` (fence-exempt 90).
- G7-b 46 artifact rows all resolvable; G7-f 2 `sixstage` fences compliant; G7-g ③ dispatch row present; G8-a 17 paths OK; G8-b 1 pack self-consistent.
- G5(d) all 23 declared paths touched; G6-4 PASS; G1-a PASS.
- The expected reds during landing (`G7-b` final-review artifacts absent, `G7-f` upstream transcript lacking severity rows) flipped green after the ⑦ artifacts and the final transcript; the two lines above are the final values.

## 12 Boundary no-touch statement

- Zero gate table: `docs/validation/s1-exit{,_EN}.md` unchanged, and no gate unlock is claimed.
- Zero directive: `docs/DELIVERY_DIRECTIVE{,_EN}.md` unchanged, still version v1.96, with no ADR, OB or DR added.
- Zero contract and zero schema: `docs/CONTRACTS{,_EN}.md`, `schemas/` and the fixtures are unchanged.
- Zero probes, zero VM, zero proxy.
- P112 to P121 frozen items unchanged, including reports, evidence packs and ledger completion records.
- The sessbridge repository is unchanged.

## 13 Commit and CI

- Main commit `f20ced1` (docs, 23 files) pushed to origin (a2fd2a5..f20ced1, SSH, not to gitee).
- CI run `49411429961` (head `f20ced1`, attempt 1) success on both legs: both legs `SELFTEST: PASS 849/849`, `GATE REPORT scope=ci changed=23`, `TOTAL_FAIL=0`.
- Package-level ok: ubuntu Test 15 packages and Race 6 packages, windows Test 15 packages, FAIL 0 (windows Race and Contract fixtures skipped as usual per runner.os).
- The backfill commit is this commit (4 docs-only files: report pair §13 and ledger pair completion records); its own CI run is observed per §11.2 with no further commit.

## 14 Change list (artifacts)

```artifacts
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/s2-pre-reassessment.md	repo
docs/validation/s2-pre-reassessment_EN.md	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/00-briefing.md	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/input-list.md	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/freedom-list.md	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/01-proposal/01-proposal.md	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/02-stop1/02-stop1-ruling.md	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/03-verify/03-tester-report.md	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/04-reviews/05-pre-review-r1.md	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/04-reviews/05-pre-review-r2.md	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/04-reviews/06-independent-scan-r1.md	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/04-reviews/06-independent-scan-r2.md	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/04-reviews/06-independent-scan-r3.md	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/04-reviews/07-final-review-r1.md	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/04-reviews/07-final-review-r2.md	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/05-gates/08-gate-table-zero-change.txt	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/05-gates/09-gate-readings.txt	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/MANIFEST.md	repo
docs/validation/evidence/P122-S2-PRE-REASSESSMENT/SHA256SUMS.txt	repo
```

## 15 Dispatch record

### Dispatch table

| Step | agentName | Qualified name | Conclusion | transcript offset |
|---|---|---|---|---|
| ① architecture | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | DESIGN: DONE | backfilled from the ⑩ receipt after a mechanical read |
| ③ test | prfrail-tester | `DeepSeek V4.1 Flash (deepseek)` | TEST: DONE | backfilled from the ⑩ receipt after a mechanical read |
| ⑤ pre-review | deep-reasoner | `DeepSeek V4 Pro (deepseek)` | PRE-REVIEW | backfilled from the ⑩ receipt after a mechanical read |
| ⑥ independent scan | independent-reviewer | `MAI Code 2 Flash (copilot)` | INDEPENDENT SCAN | backfilled from the ⑩ receipt after a mechanical read |
| ⑦ final review | independent-reviewer | `GPT-5.3-Codex (copilot)` | FINAL REVIEW | backfilled from the ⑩ receipt after a mechanical read |
| ⑧ documentation | prfrail-documenter | `DeepSeek V4.1 Flash (deepseek)` | DOCS: DONE | backfilled from the ⑩ receipt after a mechanical read |
| GLM cross-check | deep-reasoner | `GLM-5.3-Flash (glm)` | ×2 | backfilled from the ⑩ receipt after a mechanical read |

DOCS: DONE
