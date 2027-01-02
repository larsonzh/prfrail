# P149 ③ 契约事实核对任务包（prfrail-tester，r1，G7-g）

工作区 `D:\LZProjects\prfrail`，日期 2027-01-02。角色：③ 契约事实核对（必派 ≥1）。不得 commit / push；不得修改任何生产代码、`docs/CONTRACTS*`、准则、门表、schemas/fixtures、`tools/gates/**`、P134/P136/P139 rig 或冻结证据；不得改动实现文件（只报告，不就地修复；如需修复写清最小修复建议）。仅可写本任务报告与 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/03-verify/` 下的复核输出目录。

## 必读输入（磁盘为准）
1. `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/01-plan/01-proposal-r1.md`
2. `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-stop1/02-stop1-ruling.md`
3. `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/02-role1-r2.md`
4. `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-task.md`
5. `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-report.md`
6. 新增实现（只读）：`internal/adapters/agent_runner_native_p149_windows_test.go`、`tools/p149-rig/{Invoke-P149Matrix.ps1,Get-P149Verdict.ps1,New-P149Evidence.ps1,Test-P149Rig.ps1}`
7. 生产代码（只读）：`internal/adapters/agent_runner_replay_store*.go`、`agent_runner_replay_store_c6_evidence.go`、`agent_runner_publication_durability_c6slot_windows_test.go`、`agent_runner_publication_durability_default_windows_test.go`、`agent_runner_launch_receipt.go`、`agent_runner_terminal_record.go` 等。
8. 契约（只读）：`docs/CONTRACTS.md` 的发布耐久等级与升级条件、C6 判定路径、附件 C 允许集、记录类闭集/独立门控、`launch-identity` / `terminal-closure` 槽路径与载荷要求。

## 必须核对的事实（G7-g：契约事实核对）
1. 零越界与编码
   - `git status --porcelain` / `git diff --name-only HEAD`：本片实现仅新增上述 5 个文件；无生产代码、CONTRACTS、准则、门表、schemas/fixtures、`tools/gates/**`、P134/P136/P139 rig 或冻结证据改动。
   - 编码与行尾：`.go` 无 BOM + LF；四个 `.ps1` 有 BOM + LF；行数与 ② 报告一致（208 / 2240 / 330 / 1517）；`gofmt -l` 为空。
2. 只取证不接线（硬）
   - c6slot 构建下 `publicationDurabilityProductionEvidence` 恰为 3 条（顺序 = request-completion / launch-intent / terminal-intent；identity/closure 0 条）；默认构建为 0 条。
   - `LaunchIdentityPublicationDurability()` / `TerminalClosurePublicationDurability()` 在预建后仍恒 `unproven`；`RecordLaunchIdentity` / `RecordTerminalClosure` 既有拒绝语义与拒绝串逐字不变；`PrebuildReplaySlots` 仍只建/核四槽，`prebuild-set.jsonl` 现行格式不变。
   - rig 侧通过生产 `createReplaySlotWindows` 预建两份合同槽（六槽前提）；`premise.json` 的 `prebuildShape=six-slot-contract-prebuild-rig`、`productionWiring=not-wired-evidence-only` 如实。
3. 合同事实
   - 槽路径：`launches/identity.<launchId>.jsonl`（`launchId=launch-<requestId>` 且通过 `ValidID`）与 `terminals/terminal-closure.<requestId>.jsonl`。
   - 固定 requestId/launchId：`request-p149-li` / `launch-request-p149-li` / `request-p149-tc`；五切点与允许集：前 3 个 `{absent}`，后 2 个 `{dispatched-unknown}`；corruption 不在允许集。
   - 记录级载荷：由生产构造器生成，canonical JSON + LF；实测长度 390 / 519 字节；SHA-256 与 premise 一致；与生产 wire 字节同构；两类互异且 >16B；不得沿用 P139 632/2312。
   - `launchIdentityIntentRecordHash` / `terminalClosureIntentRecordHash` / `terminalClosureCompletionHash` 与固定播种记录一致；目标载荷与前置记录交叉绑定一致。
4. 矩阵与独立复算
   - 独立读取 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/impl-matrix`：共 159 件规范证据载荷（排除 `store`）；`rounds` 50 轮、每轮 `round.json`/`marker.json`/`slot.bin`；`premise.json`、`journal.jsonl`、`payload/*.bin`、`matrix/{plan,cut,reconcile,verdict}.json`、`matrix/run.log`。
   - 50 轮 = 2 类 × 5 切点 × 5；每类 25/25；每类 neg 10/10 absent、pos 5/5 dispatched-unknown、mech 5/5（header-written + header-synced）；corruption=0、orphans=0、journalBindings=50、premiseSatisfied=true、discriminationGate=true；两态各自 proven。
   - 双 shell（pwsh 7.7.1 与 Windows PowerShell 5.1）运行 `Get-P149Verdict.ps1 -Root <impl-matrix>`，输出逐字节一致、退出 0、`VERDICT proven`。
   - `Get-P149Verdict.ps1` 不读 `verdict.json` 自证：独立解析 premise/plan/round/marker/slot/journal/payload，最后才比对 stored verdict；检验分类次序：magic/长度/总长/仅已提交才严格 JSON/类字段与字节 fixture（失败=corruption）→ 跨记录前置绑定（缺失/不符=orphan）；未提交中间态（payloadLen=0 且总长>16）一律 absent 而非 corruption；corruption fail-closed 且不判 disproven。
   - 运行 `Test-P149Rig.ps1` 双 shell，报告 check 数与退出码（预期 107/107）；抽查其负例/变异覆盖与静态检查；检查 `New-P149Evidence.ps1` 归档排除 `store`、非覆盖、SHA-256 双向校验，且归档产物可被复算器验证。
   - 运行 Go 聚焦测试（至少 `TestP149VerdictStateRules`、`TestP149MechanismDegradeFlushNotExecuted`、`TestP149ReopenPrecheckRejectsMissingPrebuild`）并报告输出；可另跑完整 50 轮矩阵到 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/03-verify/matrix-recheck`（不得覆盖 `impl-matrix`）验证可重复性并核对核心计数（PIDs/时间戳可不同，判定字段须一致）。
5. 数值/统计口径
   - 核对 45.1% 统计分辨率注记（N=5 单格 0/5 的 95% 单侧上界）与「不得跨格/跨类合并外推」在报告/方案中的口径。
   - 核对无禁止句式（断电安全/永久耐久/长期保证/跨前提普遍耐久/生产 identity/closure proven/S-G1/S-G8 解锁/平台等级升级）进入交付文本。
6. 验收断言
   - 对照方案书 §N A-1…A-10 逐条给出「当前证据是否支持」的结论；尤其 A-1/A-2/A-3/A-4/A-5/A-6/A-7/A-8。

## 运行要求
- 只用实际运行结果与磁盘字节作为证据，不信任 ② 报告自述；命令输出粘关键行。
- 可写临时脚本/输出到 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/03-verify/`；不要写仓库其它位置；不要覆盖 `impl-matrix`。
- 若发现问题，按严重度（Critical/High/Medium/Low/Info）列出 `file:line`、事实、最小修复、是否阻断进入 ④。
- 不得自行修改生产代码或契约；不得 commit/push；不得启动 gitee。

## 返回格式
简洁中文报告并落盘到 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/03-verify/03-contract-verify-report.md`：
1. 结论行：`CONTRACT VERIFY: PASS` 或 `CONTRACT VERIFY: FINDINGS`；
2. 实际运行命令与关键输出（含双 shell 复算/自测/聚焦测试/gofmt/vet 的退出码与摘要）；
3. 事实核对表（每项 PASS/FAIL + 证据）；
4. A-1…A-10 支持度清单；
5. 发现清单（无则写「无」）与是否阻断 ④；
6. 临时产物清单（路径 + 是否已清理，保留给主控的除外）。
