fix5 已完成，仅改动允许的 3 个文件；未触碰 `sessbridge`、文档/证据/台账/ADR/生产代码，未执行 git add/commit/push。

**变更**
- `internal/adapters/agent_runner_native_p139_windows_test.go`
  - R3-1：新增 `p139RawJSONObject`/`p139ExactKeyProblem`（L421/L437），对 `matrix/plan.json` 条目、`premise.json`、`premise.volume`、`marker.json`、`round.json`(+`reopen`，允许可选 `error`/`killError`/`reapError`)、`journal.jsonl` 条目执行精确大小写键集校验；槽载荷 `receipt/intent.requestId` 绑定改为精确键查找（L607 起）。
  - R3-2：将“根对象判定”与“字段类型解码”分离（L1700 起）；对象轮字段/类型错误计为已观测并判结构失败；只要 `slot.bin` 存在即独立分类原始槽损坏并计入 corruption；`p139TopVerdict` 增加 corruption 优先 `unresolved`（L1486）。
  - 新增状态测试（L2525-2620）：`plan-key-case-mismatch`、`round-field-type-error`、`round-field-type-error-plus-l-counterexample`、`round-field-type-error-plus-slot-corruption`，并补 corruption 覆盖反例单测。
- `tools/p139-rig/Get-P139Verdict.ps1`
  - 新增 `Test-P139ExactObjectKeys`（L174）并应用于 journal/premise/volume/plan/round/reopen/marker；plan 键名大小写不匹配输出显式诊断（L886）。
  - 新增 `Test-P139IndependentSlotCorruption`（L498）并在 round.json 缺失/空/non-object/解析失败分支独立分类槽损坏（L1030-1076）；顶层判定增加 `$totalCorruption -gt 0` 优先 `unresolved`（L1647）。
- `tools/p139-rig/Test-P139Rig.ps1`
  - `Test-P139NegativeCase` 支持 `-ExpectAll`/`-NotExpect`；新增 4 个负例夹具（L971-1035）：`plan-key-case-mismatch`、`round-field-type-error`、`round-field-type-error-plus-L-counterexample`、`round-field-type-error-plus-slot-corruption`。

**验证读数**
- `gofmt -l internal/adapters/agent_runner_native_p139_windows_test.go`：空（clean）。
- PS 两脚本：BOM=True、CR=0（仅 LF）、Parse OK、无内联 `$(if ...)`。
- Go 定向测试：`ok github.com/larsonzh/prfrail/internal/adapters 8.073s`（`TestP139VerdictStateRules`、`TestP139MechanismDegradeFlushNotExecuted`、`TestP139ReopenPrecheckRejectsMissingPrebuild` 全通过）。
- `Test-P139Rig.ps1`：PS5.1 与 pwsh 均 `CHECKS: 80/80`（基线 76，新增 4 项；脚本计数通过即 exit 0）。
- 矩阵 `fix5-matrix`：`INVOKE-P139-MATRIX exitCode=0`，`ok ... 20.358s`；`Get-P139Verdict.ps1` PS5.1/pwsh 均 exit 0、`VERDICT proven`（L/T 25/25、A/B/C=true、gate=true、total=50、corruption=0、orphans=0、journalBindings=50）。
- 归档 `fix5-evidence`：`NEW-P139-EVIDENCE OK files=157 bytes=155498`；归档验证两宿主 exit 0 `VERDICT proven`；源/归档哈希 `157/157` 一致；归档 157 文件、0 个 `store` 目录、50 个轮目录。
- 已删除 `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/fix4-matrix` 与 `fix4-evidence`；保留 `fix5-matrix`/`fix5-evidence` 供 ⑦ r4。

**残余**
- Go `p139RecomputeVerdict` 不读取 `cut/reconcile/verdict`（仅矩阵测试写出），故不存在这些文件的 Go 读取路径需键集校验。
- PS `ConvertFrom-Json` 不拒绝重复键的既有限制保持并在脚本头登记；本轮未做 ⑧/⑨ 或任何提交动作。

IMPLEMENT: DONE