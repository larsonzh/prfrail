**fix4 实施完成（② 范围）**

**改动文件与行数**
- `internal/adapters/agent_runner_native_p139_windows_test.go`（2646→2842）
  - R2-3：helper 入口即启动 2 分钟 `time.AfterFunc` 自退保护（stderr 诊断 + `os.Exit(3)`，正常路径 defer Stop）；marker 后改为受该定时器约束的阻塞；`killAndReap` 仅在 `!reaped && !childExited && Process.Kill()==nil` 时记 `killed=true`，已退出/`os.ErrProcessDone`/Kill 错误一律 `killed=false` 并记录 `killErr`，marker 存在也按无效轮处理，`round.error` 记录原因。
  - R2-2：新增 `p139DecodeJSONObject`/`p139IsLowerHex64`；round/marker/premise/journal 根对象校验；journal 增加与 PS 对齐的 id 非空、pid>0、hex64 校验；新增 `p139ValidateDiskPlan` 逐项比对落盘 `matrix/plan.json`（50 条、字段/顺序完全一致）并纳入 `globalStructureOK`；状态 fixture 写入 plan.json；新增 missing/wrong plan、null round、null-T+L 反例（disproven、49/49）、wrong-plan+L 反例（unresolved）、killed=false/error 用例。
- `tools/p139-rig/Get-P139Verdict.ps1`（1674→1747）
  - R2-1：新增 `Get-P139JsonRootKind`；重写 `Read-P139JsonFile`，解析前按原始字节（去 BOM/空白）校验根形状（object/array、拒绝 null/标量/多根/嵌套数组），PS7 用 `-NoEnumerate`、PS5.1 变量直取并以 `,$array` 返回；plan/cut 按 array、premise/reconcile/verdict 按 object；round/marker/journal/槽 payload 增加根形状前置校验；null/坏 round 计未观测并置结构失败；plan label 统一为 `matrix/plan.json`。
- `tools/p139-rig/Test-P139Rig.ps1`（1044→1159）
  - 新增 13 项检查：`cut-wrapped-array`、`reconcile-single-element-array`、`verdict-single-element-array`、`plan-wrapped-array`、`premise-single-element-array`、`round-single-element-array`、`marker-single-element-array`、`missing-plan`、`wrong-plan`、`null-round`、`killed-false`、`round-error-nonempty`、`negative-cross-class-mix-disproven`。

**验证读数**
- `gofmt -l` → 空；3 个脚本 BOM+LF、双宿主 parseErrors=0、无 inline `$(if ...)`。
- `Test-P139Rig.ps1`：PS 5.1 与 pwsh 均 exit 0，`CHECKS: 76/76`（原 63/63）。
- Go 指定测试：`ok github.com/larsonzh/prfrail/internal/adapters 6.064s`（state/degrade/precheck 全 PASS）。
- 新矩阵 `tmp\...\fix4-matrix`：`Invoke-P139Matrix.ps1` exit 0（9.693s）；PS 5.1 与 pwsh 复算均 exit 0、`VERDICT proven`；`GATE discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true`；两宿主 `CLASS L/T: rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0`；载荷 L=632B（`9cae4ed9…`）、T=2312B（`8b9f69fa…`）；50 个互异 PID、全部 killed、exitCode 全非 0（最小 1）、error/killError 全空。
- 归档 `tmp\...\fix4-evidence`：`New-P139Evidence OK files=157 bytes=155505`；归档双宿主复算 exit 0 `VERDICT proven`；与 fix4-matrix 157/157 SHA-256 一致。
- fix4 真实布局负对照拷贝（PS 5.1）：missing-plan / wrong-plan / null-round / killed-false 均 exit 1 且诊断命中；其中 null-round 重算 totalRounds=49。跨类混合（T null 轮 + L 可归属反例）Go 状态测试与 PS 实跑均得 `disproven`（L disproven / T unresolved / 49）；wrong-plan + L 反例在 Go 为 `unresolved`（结构门阻止 disproven）。
- 已清理 fix3 旧目录与临时探针，保留 `fix4-matrix`/`fix4-evidence` 于 tmp；未改文档/证据/台账，未触碰 `sessbridge`，未做任何 git 写操作。

**残余**
- 无新增阻断项；保留既有已登记限制（PS `ConvertFrom-Json` 不拒绝重复键；PS 7.0–7.4 无 `-DateKind`）。

IMPLEMENT: DONE