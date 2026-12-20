# P133 ⑦ final review input r2 (re-review after fix8 + fix9)

- Input package version: 2026-12-21 post-fix9 working-tree snapshot.
- Repo: `d:\LZProjects\prfrail`.
- Latest raw diff: `tmp/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-diff-r2.patch` (285268 bytes, LF).
- Slice definition and hard boundaries remain as in `tmp/P133-S2-BYOK-ACL-ADMISSION/04-reviews/08-final-input.md` (same 13 changed paths; no contract/schema/gate/frozen file changes).

## Changed files (read directly; sha256)

```text
docs/t027/REMAINING_SLICES.md	(ledger; not core code)
docs/t027/REMAINING_SLICES_EN.md	(ledger; not core code)
internal/adapters/managed_agent_local_account_proof_windows.go
internal/adapters/p133_admission_proof_windows_test.go	1769DD2C36BD1D86B7F655927AA2E5E05238E6B9B10CC6058A19031D8259F86A
internal/console/agent_runner_admission_state_other_test.go
internal/console/agent_runner_admission_state_other.go
internal/console/agent_runner_admission_state_test.go	727108738AC650766C618D690AAA0FFDAB65B57C75503D000363F02836EA9684
internal/console/agent_runner_admission_state_windows_test.go	2E531B891953218808F4BBF940DB4B7C60D0AC50322B2E0EED7C7F09879D4271
internal/console/agent_runner_admission_state_windows.go
internal/console/agent_runner_admission_state.go	AA2F0871E9A72E6B4CE2156784E59CBA66B3268F61B9C3A0B08D7D09680850A4
internal/console/agent_runner_identity_selection_test.go
internal/console/agent_runner_identity_selection.go
tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1	5FD0C9068FA868FD3EC7C3631BAE69C0E1E2C2CEB2EEAF3055D6C040FE286003
```

## Prior ⑦ r1 findings (读清单前须先完成独立扫描并对照最新 diff 复核闭合)

Sol 主读 r1（`FINAL REVIEW: FINDINGS`）：
1. High：witness 绑定与实际安装对象非同一快照（proof 校验后二次读盘算 hash）。
2. High：witness 在最终清理/残留/输出对账前生成，失败后仍可被 `-Set` 消费。
3. High：提升腿正向通过不能证明四槽 deny 实际施加；二次 apply 只查 `unchanged`。
4. Medium：`-Set` 先建目录后查 reparse 且缺祖父级；`-Clear` 缺祖父级与非普通文件检查；`-Status` 缺父/祖父级；路径边界与 Go 读取器不一致。
5. Medium：严格 schema 在 Go/PS 上非同一闭集（Go 单次大小写/折叠键仍可过；PS 单元素顶层数组可展开；四槽路径未校验同根关系）。
6. Medium：提升腿未要求显式用户 opt-in；任意派生错误都被当作凭证不可用 SKIP。
7. Medium：重跑会无校验删除上轮 real-tree/outDir 现场；应保留旧现场并每轮使用独立输出目录。
8. Low：拒绝原因断言未细分 refusal 专属错误；正向回读未对账 subject/SID/kind。

Neon 交叉 r1（`CROSS-REVIEW: FINDINGS`）：
- F-1 High：PS 5.1 下 `File.Replace(..., $null)` 被绑定为空字符串，已存在状态覆盖写入必败。
- F-2 High：reparse 防线与 Go 读侧不一致；`-Set` 校验与 hash 二次读盘 TOCTOU。
- F-3 Medium：Go 单次大小写/Unicode 折叠键可过，违背严格 schema 并与 PS 分裂。
- F-4 Medium：PS 7 的 `ConvertFrom-Json` 把 RFC3339 `takenAtUtc` 转 DateTime，导致合法证明/状态被拒。
- F-5 Low：`Get-LocalUser` SID 比较用 `Ordinal` 与其余三处/Go 不一致。
- F-6 Medium：已存在凭证时派生/登录失败或空句柄被 `t.Skipf` 伪装为 SKIP。
- F-7 Medium：清理链非 preserveScene 失败路径遗留 real-tree；正常路径重建无标记骨架有死锁风险。
- F-8 High：`TestAgentRunnerAdmissionProductionParsingChainWindows` 用含 `\` 账户名命中形态短路，未走到操作员 SID 拒斥即假绿。
- F-9 Low：`verifyRefusal` 未对 `:1` 错误做槽位诊断断言；拒绝证明脚本拒斥未断言错误文本含 `refusal`。

## Fix8 + Fix9 remediation summary (materialized by main agent)

- Go `agent_runner_admission_state.go`: strict exact-key closures at root/tokenBinding/slot contexts (single uppercase/fold variants rejected), context-aware strict scanner, platform-neutral Windows absolute path helper and four-slot same-root relation validation (RunRoot==parent, policy direct child, artifact/anchor distinct direct children of policy).
- PS `Set-P133AdmissionState.ps1`: custom recursive JSON parser builds real PowerShell values (no `ConvertFrom-Json`; `takenAtUtc` stays string on PS 5.1/7), top-level object required, duplicate keys rejected; proof single bounded read + same-byte SHA-256 witness check; `File.Replace` uses `[System.Management.Automation.Language.NullString]::Value`; `Assert-P133StateChainNotReparse` checks state/parent/grandparent before creation/removal/status with leaf assertions; PS slot path relation checks; `Get-LocalUser` SID comparison `OrdinalIgnoreCase`; `-Set` requires witness and strict witness schema.
- Elevated test: explicit `PROOFRAIL_P133_ELEVATED_ADMISSION=1` opt-in before any machine operation; `p133CredentialPresent` CredReadW precheck (blob cleared before CredFree); SKIP only when credential absent; derive errors/nil handle are failures; old real-tree refused (never deleted); unique `04-admission/run-<UTC>` output dir; witness transient in `t.TempDir()` only at Step 7 after all cleanup/residue/output reconciliation and removed afterward (not in declared outputs); cleanup chain restructured (outer remove only when !preserveScene and tree exists; seal cleanup skips missing tree; no rebuild hook; failure revert leaves removal to outer cleanup); four-slot `Test-P116OnlyExpectedDeny` matrix assertion after first and second apply + explicit DACL SDDL snapshot equality; `:1` mutation refusal diagnostic assertion; status readback subject/SID/kind assertions.
- Production parsing chain test: short local account without `\`/`@`, verified SID roundtrip, read counter assertion (`reads == 1`).
- Contract tests: second `-Set` over existing state succeeds (covers `File.Replace` + no temp residue); parent/grandparent junction rejection for Set/Status/Clear; directory target Clear refused; top-level array and single-element object array refused; four-slot path relation negatives; refusal error text contains refusal; valid proof status readback fields; lowercase SID case test; pwsh 7.7.1 real `-Set`/`-Status`/second `-Set`/`-Clear` pass (as reported by ②).

## Materialized final local readings (main agent runs after fix9)

- `gofmt -l .`: empty; `go build ./...`, `go vet ./...`, `GOOS=linux go vet ./...`: exit 0.
- `go test -count=1 ./...`: exit 0; log `tmp/P133-S2-BYOK-ACL-ADMISSION/05-gates/04-go-test-final.txt` (adapters ok 267.704s, console ok 41.799s).
- `tools/contracts npm test`: exit 0, 4/4 pass, fixtureCount=157 assertion; log `04-npm-contracts-final.txt`.
- `go test ./internal/adapters -run TestP133AdmissionProofWindows -count=1 -v`: SKIP because opt-in unset (non-elevated session); log `04-p133-elevated-skip-final.txt`. Elevated leg remains UNCOVERED and requires user execution.

## Contract original sentences

Read `docs/CONTRACTS.md` A5 (`:237`) and C1 (`:239`) (and `docs/CONTRACTS_EN.md` if needed).

## Task

Re-review the latest diff after fix8/fix9. Verify all prior High/Medium/Low findings closure, check for regressions, bypasses, test false positives, scope violations, and remaining UNCOVERED boundaries. Read-only; do not modify files or execute/claim commands.

Each finding: severity (Critical/High/Medium/Low) + `file:line` + verbatim quote + reason + actionable minimal fix. Explicitly mark verified-correct points as `已核查、非问题`. End with one line from closed set: `RE-REVIEW: PASS` / `RE-REVIEW: PASS WITH FIXES` / `RE-REVIEW: PARTIAL` / `RE-REVIEW: FINDINGS`.
