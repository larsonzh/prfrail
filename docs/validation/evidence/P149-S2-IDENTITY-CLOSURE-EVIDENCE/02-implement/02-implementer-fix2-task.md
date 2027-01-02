# P149 ② 实现者修复任务包（fix2；对应 ⑦ Sol r1 的 1 High + 5 Medium + 2 Low）

工作区 `D:\LZProjects\prfrail`，日期 2027-01-02。角色：② prfrail-implementer（DeepSeek V4.1 Flash (deepseek)）。不得 commit/push；不得改生产代码 / CONTRACTS / 准则 / 门表 / schemas / fixtures / `tools/gates/**` / P134·P136·P139 rig 或冻结证据；不得改 `New-P149Evidence.ps1`；不得改 `01-plan/01-proposal-r1.md`（主控已同步方案书）。可修改文件仅：`internal/adapters/agent_runner_native_p149_windows_test.go`、`tools/p149-rig/Get-P149Verdict.ps1`、`tools/p149-rig/Test-P149Rig.ps1`、`tools/p149-rig/Invoke-P149Matrix.ps1`；写修复报告到 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix2-report.md`。

## 输入
- `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-final-review-sol-r1.md`（必须逐条闭合）
- 修订后的 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/01-plan/01-proposal-r1.md`（§C.1/C.2、§D.1/2/4/6、§F 已更新；以磁盘原文为准）
- `docs/CONTRACTS.md`（C6 逐项取证与机制令牌：槽创建原语、flush 调用位置与次数、头提交写；记录类独立复算/三态）

## 必须修复与验证

### H-1（High）：每轮补 `slot-create-executed` 机制令牌（契约 §C6(c)）
- Go helper：在目标槽 `createReplaySlotWindows` **成功返回后**立即把令牌 `slot-create-executed` 加入 mechanisms（仅目标槽；非目标槽不加入；创建失败 fatal 不产令牌；不得从 trace 补造）。mechanisms 初始包含该令牌，随后实际头写/两次 flush 成功再追加既有令牌。先在创建前确定目标路径（identity 或 closure），再在 creation loop 里按目标路径成功追加。
- Go `p149ExpectedMechanisms` 与 PS `Get-P149ExpectedMechanisms` 同步为（所有切点首项都是创建令牌）：
  - `slot-created` / `slot-written`: `['slot-create-executed']`
  - `slot-data-synced`: `['slot-create-executed','flush-1-executed']`
  - `slot-header-written`: `['slot-create-executed','flush-1-executed','header-write-executed']`
  - `slot-header-synced`: `['slot-create-executed','flush-1-executed','header-write-executed','flush-2-executed']`
- 所有 Go 状态规则夹具、`Test-P149Rig.ps1` 合成夹具与负例中的 mechanisms 期望/篡改样本同步更新；保留负例语义（缺令牌/乱序仍被拒）。
- 修复降级臂（见 L-2）时，其 mechanisms 也须含 `slot-create-executed` + 前两个真实操作令牌（缺 flush-2）。
- 用**新目录**重新取证（例如 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/fix2-matrix`；不得覆盖 `impl-matrix`）：运行 `Invoke-P149Matrix.ps1 -Out <新目录>`；真实 50 轮全部产生新 marker；双 shell `Get-P149Verdict.ps1 -Root <新目录>` 均 `VERDICT proven`，且新 marker mechanisms 含 `slot-create-executed`。

### M-1（Medium）：PS 复算器包外基线锚定
- `Get-P149Verdict.ps1` 内新增固定基线常量（脚本级）：
  - `launchIdentityPayloadBytes=390`，SHA-256 `80e573c7ebc3ec1dceea9c624289481ee8bd83401b39c69d04203a44cc272a10`
  - `terminalClosurePayloadBytes=519`，SHA-256 `a2a83c10e9d63dc69a4ed84faf3b6d2b372bbc60051e908dc686da17d49501ca`
  - `launchIdentityIntentRecordHash=sha256:94675461166389a7e32fe9da1e642c1e123e107f2ea941cbda416ab8dd51b53e`
  - `terminalClosureIntentRecordHash=sha256:f3f736a38e833b80b59d5b53e90dc4f16cf24607e05fffec10159445464be824`
  - `terminalClosureCompletionHash=sha256:f3e0ab26f8750ba637c6b03bb954babc37d53715538838b5d88c2e60b736b33c`
- 校验 premise 的 payload bytes/SHA、payload fixture 的 bytes/SHA/字段（identity 的 intentHash；closure 的 intentHash 与 completionHash）以及 premise 三条记录 hash 必须等于上述基线；任何仅在包内自洽但偏离基线的夹具/前提必须失败（`premiseSatisfied=false` 并 `Add-P149Failure`）。
- `Test-P149Rig.ps1` 正面合成夹具改用真实基线 payload 字节（可从 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/impl-matrix/payload/{launch-identity,terminal-closure}.bin` 读取并把字节作为常量/Base64 嵌入自测脚本，避免依赖 tmp 运行期），premise/夹具/round slot 使用一致真实值；不要再用占位 `recordHash`。
- 补负例：构造一个内部完全自洽（fixture/premise/round slot 彼此一致）但 payload/记录 hash 偏离基线的合成夹具 → `Get-P149Verdict.ps1` 必须 exit 1（基线失败）。

### M-2（Medium）：直接 native 入口安全 + 独占创建
- `TestP149NativeDurabilityMatrix` 直接入口（无 Invoke 包装）：
  - 对 `out` 及其已存在父目录做组件级 reparse 检查（可用包内 `rejectUnsafeReplayPathComponents(out)` 或等效实现；out 为 symlink/junction/含 reparse 祖先均拒绝）。
  - `out` 已存在时必须为空目录（任何既有条目：`premise.json`、`payload`、`journal.jsonl`、`rounds`、`matrix`、`run.log` 等一律拒绝）；不存在则创建；拒绝时不改动既有文件。为此可把输出目录校验抽为可测函数。
  - 直接入口写证据文件使用独占创建（`O_CREATE|O_EXCL`，不截断已有文件）；`Invoke-P149Matrix.ps1` 的 `matrix/run.log` 也改独占创建（`FileMode.CreateNew`/等效），且 Invoke 在 go test 前只创建空的 `$Out`（不要预建 `matrix` 目录，执行完后再建并写 run.log）以配合直接入口「空目录」规则。
  - 新增 Go 测试（可直接测提取出的校验函数）：非空 out（含 payload 文件等）被拒绝且原件字节/SHA 不变；reparse 路径（可用 Windows junction，无需管理员）被拒绝且无写入。
  - 更新 `Invoke-P149Matrix.ps1` 兼容：不要预建 `matrix` 导致直接入口拒绝；确保现有 50 轮正常跑通。

### M-3（Medium）：orphan 空值 + 跨类优先级（Go/PS 同构）
- Go 端 `p149DecodeReopenStrict` / `p149ReopenObservation` 保留 `prerequisiteIntentPresent` 与 `prerequisiteIntentRecordHash` 的**字段有效性**；仅当字段类型有效（非 null、正确类型）且 `rawState==dispatched-unknown && decodeOK` 时才计算 orphan（present=false 或 hash 不符）；字段 null/类型错只记结构错误、不得因零值计 orphan。
- Go 与 PS 共同规则：一类真 orphan 只使该类 `structurallyValid=false`（及 requirementA/orphans 失败）并阻止全局 `proven`，但**不把另一类拖成结构无效**；另一类若结构有效且有可归属反例，顶层应为 `disproven`。corruption 仍全局最高优先级（corruption>0 ⇒ unresolved，覆盖反例）。相应从 `globalStructureOK` / `$globalStructOk` 移除 totalOrphans 条件，保留 per-class `orphans==0` 与顶层 `proven` 对 `global.Orphans==0` 的要求。
- 补负例（Go `TestP149VerdictStateRules` + `Test-P149Rig.ps1` 双 shell）：① committed 轮 `prerequisiteIntentPresent:null` → 结构失败且 `orphans` 不增加（不按 orphan 计）；② 混合负例：一类真 orphan + 另一类可归属反例 → 顶层 `disproven`（非 unresolved）；③ 既有 corruption+反例仍 unresolved。

### M-4（Medium）：Go 元数据严格 JSON（重复键）
- 在 `p149RawJSONObject`（premise、volume/reopen、round、marker、journal 行等共用）先对原始 JSON 做严格校验（`evidence.Canonicalize` 或等效重复键检测/UTF-8/尾随数据检查）再解 map；重复键、非法 UTF-8、尾随数据必须失败。确认 journal 行与嵌套对象覆盖。
- 新增 Go 负例：premise 写入重复 `powerLossCovered` 键（前值/后值相反）且其余合法 → 必须失败，不得被后值掩盖；可另加 round 或 marker 重复键样本。

### M-5（Medium）：Invoke-P149Matrix 零匹配防护
- `Invoke-P149Matrix.ps1` 仅在 go test exit 0 时仍须核验本次产物存在：`premise.json`、`journal.jsonl`、`payload/launch-identity.bin`、`payload/terminal-closure.bin`、`matrix/{plan,cut,reconcile,verdict}.json`、`rounds` 恰 50 个轮目录且每轮有 `round.json`/`marker.json`/`slot.bin`；任一缺失即视为失败（非零退出、清晰错误信息）。
- 补 `Test-P149Rig.ps1` 负例：合法但不匹配任何测试的 `-TestName`（如 `^TestP149NoSuchTest$`）运行后必须非零退出、无成功结果；注意该负例会真实调用 `go test`（可接受，须清理临时输出）。
- 同步 `New-P149Evidence.ps1` 不变（159 固定）。

### L-1（Low）：PS 复算器 `unresolved` 输出区分
- `Get-P149Verdict.ps1` 完成复算后：若 `topVerdict == 'unresolved'` 且非「输入不足/无法解析」，打印失败诊断 + `Write-P149VerdictReport`（含 `VERDICT unresolved`）并 exit 1；输入不足/不可复算仍打印 `VERDICT: FAIL (n failures)` 并 exit 1。至少让「缺机制令牌」样本双 shell 输出含明确 `VERDICT unresolved`（同时保留 FAIL 诊断）；更新 `Test-P149Rig.ps1` 相关期望并新增双 shell 断言（可在自测中比较 pwsh/PS 5.1 输出一致）。

### L-2（Low）：降级臂移入独立 helper 进程
- `TestP149MechanismDegradeFlushNotExecuted` 改为父测试 spawn 同一 test binary 的 helper 子进程（如 env `PROOFRAIL_P149_DEGRADE=flush2`，ROOT/MARKER/OUT/CLASS/STAGE/REQUEST_ID/ROUNDS 按 helper 契约设置；helper 检测 degrade 后走独立降级分支：prebuild 四槽 + create 目标槽并记录 `slot-create-executed` + 安装第 2 次 flush 返回错误的 `slotFlushFn` + 调用 `writeReplaySlotNoReplace`，记录 trace/mechanisms/error 到结果文件后正常退出）。父测试读取结果并断言：trace 止于 `slot-header-written`、mechanisms 为 `[slot-create-executed, flush-1-executed, header-write-executed]`（缺 `flush-2-executed`）、`p149MechanismEvidenceOK(header-written)` 真、`p149MechanismEvidenceOK(header-synced)` 假；并把该缺令牌证据注入/复算夹具断言证据复算不能通过（保持 `unresolved`）。确保子进程有超时与清理，不影响主矩阵 50 轮与 helper 正常路径。

## 验证要求（实际运行并报告命令/退出码/关键输出）
- `gofmt -l internal\adapters\agent_runner_native_p149_windows_test.go` 空；`go vet -tags "p149native c6slot" ./internal/adapters` 通过；`go build ./...` 通过。
- Go 聚焦测试：`TestP149VerdictStateRules`、`TestP149MechanismDegradeFlushNotExecuted`、`TestP149ReopenPrecheckRejectsMissingPrebuild`、新增直接入口安全测试全 PASS。
- 重跑 50 轮矩阵到**新目录** `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/fix2-matrix`（独立于旧 impl-matrix），断言 50 轮全成、新 marker 含 `slot-create-executed`、非 store 159 件、双 shell `Get-P149Verdict.ps1 -Root <fix2-matrix>` 均 exit 0、输出逐字节一致 `VERDICT proven`；旧 `impl-matrix` 不被修改。
- `Test-P149Rig.ps1` 双 shell（pwsh 7.7.1 + Windows PowerShell 5.1）全过；报告 `CHECKS: n/n` 与退出码（预计 >109）；`New-P149Evidence.ps1` 用 fix2-matrix 归档到新目录（如 `tmp/.../06-independent-scan/fix2-archive-test`）再核 159 件/无 store/双 shell 复算 proven（或说明自测已覆盖）。
- 保留 fix2-matrix 供主控复核；不在 tmp 外加写任何文件；若产生临时文件必须放 `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/` 内，**严禁使用 `$env:TEMP`**（此前 fix1 有 TEMP 残留 D-1，本次须避免）。
- 编码：`.go` 无 BOM+LF；`.ps1` UTF-8 BOM+LF；注释/输出英文；PS 5.1/pwsh 兼容；禁内联 `$(if...)`。
- 报告：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/02-implement/02-implementer-fix2-report.md`（逐条闭合表 + 实际命令输出 + 新证据路径与摘要）。

返回格式：修复摘要（逐条 High/Medium/Low）、文件行数、实际命令与关键输出、未解决项（无则写「无」）。
