# P149 ⑦ r1 发现闭合登记（主控，2027-01-02）

- 输入：`04-reviews/07-final-review-sol-r1.md`（结论 `FINAL REVIEW: FINDINGS`：1 High + 5 Medium + 2 Low）。
- 修复：② 实现者 fix2（`02-implement/02-implementer-fix2-report.md`）修改 `internal/adapters/agent_runner_native_p149_windows_test.go`、`tools/p149-rig/Get-P149Verdict.ps1`、`tools/p149-rig/Test-P149Rig.ps1`、`tools/p149-rig/Invoke-P149Matrix.ps1`；方案书 `01-plan/01-proposal-r1.md` 由主控同步更新（§C.1/C.2/C.6、§D.1/2/4/6、§F）；主控复核期 fix3（`02-implement/02-implementer-fix3-report.md`）仅加固 `tools/p149-rig/New-P149Evidence.ps1`（非覆盖发布 10 次 × 150ms 有界重试，351 行）。

## 逐条闭合

| 编号 | 发现摘要 | 修复与证据 | 状态 |
|---|---|---|---|
| H-1 | 50 marker 缺槽创建原语令牌 | Go helper 仅在目标槽 `createReplaySlotWindows` 成功返回后追加 `slot-create-executed`（非目标槽不追加、失败不产令牌、不从 trace 补造；`agent_runner_native_p149_windows_test.go:101,1533-1545`）；Go/PS 期望令牌表同步为创建令牌首位（`:161-174`、`Get-P149Verdict.ps1:134-141`）；全部夹具/负例更新；新目录 `fix2-matrix` 50/50 marker 含新令牌（逐切点分布正确），双 shell 复算 `VERDICT proven` | 已闭合 |
| M-1 | PS 期望值取自同包 fixture，未锚定固定载荷/记录 hash | `Get-P149Verdict.ps1:66-72` 固定基线（390/519 B、`80e573c7…` / `a2a83c10…`、三条记录 hash `94675461…` / `f3f736a3…` / `f3e0ab26…`）；fixture 与 premise 均锚定（`:1068-1095,1148-1208`）；`Test-P149Rig.ps1:46-50` 嵌入真实 payload Base64，新增 `:982-988` 内部自洽但偏离基线负例（双 shell exit 1） | 已闭合 |
| M-2 | 直接入口路径/非覆盖/截断缺口 | `p149PrepareOutputDir`（`:2131-2174`）组件级 reparse 拒绝 + 必须新建或空目录；直接入口证据文件 O_EXCL 独占写（`:380-465,4997-5019`）；marker 原子 no-replace 发布；`Invoke-P149Matrix.ps1:149,205-211` 只建空 `$Out`、`matrix\run.log` `CreateNew`；`TestP149DirectEntryRejectsUnsafeOutput` 4 子测（非空/既有 run.log/junction/嵌套 junction）拒绝且原件不变 | 已闭合 |
| M-3 | 已提交轮前置字段为 null 时 Go 用零值计 orphan；一类真 orphan 压掉另一类有效反例 | Go 保留 prerequisite 字段 validity（`:249-256,757-775`），orphan 仅字段有效时计算（`:2688-2702`）；Go/PS 从全局结构条件移除 `totalOrphans`（`:2845-2851`、`Get-P149Verdict.ps1:1813-1823,2067-2070`），保留 per-class `orphans==0`、顶层 proven 的 `global.Orphans==0`、corruption 全局优先；Go/PS 负例：null 不计 orphan、混合 orphan+反例 ⇒ `disproven`、corruption+反例仍 `unresolved` | 已闭合 |
| M-4 | Go 元数据先解 map，重复键可被末值覆盖 | `p149RawJSONObject` 先 `evidence.Canonicalize` 严格校验再解 map（`:505-524`），覆盖 premise/round/marker/journal/nested；新增 top-level/nested 重复键、非法 UTF-8、尾随数据单元样例与 premise 重复 `powerLossCovered`、round 重复 `killed` 夹具负例（`:3519-3545,4160-4215`） | 已闭合 |
| M-5 | 合法但不匹配测试的 `-TestName` 可让驱动返回 0 | `Invoke-P149Matrix.ps1:221-269` 在 go test exit 0 后仍核验 premise/journal/两 payload/四 matrix JSON/50 轮三件套，缺失即非零退出并输出 `missing required matrix artifact: ...`；`Test-P149Rig.ps1:1760-1771` 零匹配负例双 shell PASS | 已闭合 |
| L-1 | 缺机制令牌的 unresolved 仅打印通用 FAIL | `Get-P149Verdict.ps1:79,660-663,2340-2360` 区分输入不足与已复算 unresolved：保留 FAIL 诊断与 exit 1，同时打印 `VERDICT unresolved`；`Test-P149Rig.ps1:1530-1555` 双 shell 逐字节一致断言 PASS | 已闭合 |
| L-2 | 降级臂未在独立 helper 进程内 | `TestP149MechanismDegradeFlushNotExecuted` 改为父测试 spawn 独立 helper 子进程（`:4464-4605`），断言 trace 止于 `slot-header-written`、缺 `flush-2-executed`、header-written 真/header-synced 假；缺令牌注入复算夹具保持 `unresolved`（`:4618-4715`） | 已闭合 |

## 主控复核读数（原始日志见 `04-integration/04-fix2-*.txt`）
- 编码/行数：Go 5231 行无 BOM+LF；`Get-P149Verdict.ps1` 2370 行、`Test-P149Rig.ps1` 1784 行、`Invoke-P149Matrix.ps1` 269 行、`New-P149Evidence.ps1` 351 行（fix3 后；fix2 前 329 行），均 BOM+LF；PS 5.1/pwsh 解析 0 错误。
- `gofmt -l internal cmd` 空；`go build ./...` exit 0；`go vet ./...` exit 0；`go vet -tags "p149native c6slot" ./internal/adapters` exit 0。
- 聚焦测试 4 项 PASS（`04-fix2-focused-tests.txt`）。
- `fix2-matrix`：50 markers 全部含 `slot-create-executed`（`markers=50 bad=0`）、规范 159 件/总 509 文件；双 shell `Get-P149Verdict.ps1` exit 0、输出逐字节一致、`VERDICT proven`（`04-fix2-verdict-pwsh.txt` / `-ps51.txt`）；旧 `impl-matrix` 未改。
- 归档 `06-independent-scan/fix2-archive-test`：159 件/0 store/双 shell 复算 proven。
- `Test-P149Rig.ps1` 双 shell（fix3 后）：pwsh `CHECKS: 115/115` exit 0；Windows PowerShell 5.1 `CHECKS: 115/115` exit 0（`04-integration/04-fix3-rig-selftest-pwsh.txt`、`02-implement/fix3-rig-ps51.txt`）。
- 主控复核期瞬态与 fix3：fix2 复核 PS 5.1 自测首跑 111/115（`new-evidence-archives-positive-fixture` 的 `Directory.Move` 瞬态「访问被拒绝」，`04-fix2-rig-selftest-ps51-run1-flake.txt`）；立即重跑 115/115；连续归档即删压力 6/10 失败、不删目标 10/10 通过（`04-fix2-archive-loop10-ps51-churn-fail.txt` / `-nodelete.txt`）。fix3 在 `New-P149Evidence.ps1:312-340` 加 10 次 × 150ms 有界重试（每次先确认目标不存在，全败抛最后异常）；fix3 后 `04-fix3-archive-loop10-churn-ps51.txt` 10/10 通过且双 shell 自测 115/115。

## 结论
- 1 High + 5 Medium + 2 Low 均已闭合；旧 `impl-matrix` 保留为历史步骤快照，最终规范证据以 `fix2-matrix` 为准（后续 ⑧a/⑨打包采用新矩阵；若迭代再产生新矩阵以最终一版为准并登记）。重生成 ⑦ r2 输入包（含更新 diff、r1 发现与闭合登记、fix2 机械读数）并派 ⑦ Sol r2。
