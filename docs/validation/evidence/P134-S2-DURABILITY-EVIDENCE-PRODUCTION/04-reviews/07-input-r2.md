# P134 ⑦ 复审输入包 r2（Sol Max 深度档 · 2026-12-21，r1 FINDINGS 整改后）

- r1 结论：`FINAL REVIEW: FINDINGS`（1 Critical + 2 High + 3 Medium）；已由 fix4 逐项整改。
- 当前暂存 27 路径（新增 `internal/adapters/p134_volume_premise_windows.go` 等）；完整快照：`07-r2.diff`（331,168 字节）与 `07-r2.numstat.txt`；无未暂存/未跟踪；未 commit/push。
- fix4 闭合要点（详见实现回报与 `04-build-fix4/`）：
  1. **Critical（rig 目录安全）**：`Invoke-P134Matrix.ps1:22-52/:84-108` 拒绝重解析点、仓库根/祖先、rig 目录、盘符根、已存在非空目录，只允许新建或空目录，无递归删除；`New-P134Evidence.ps1:124-147` 复制前拒绝源/目标相等/互为包含/祖先/别名/重解析点，`:172-205` 同父临时目录暂存→清单校验→备份旧目标→切换→仅删备份（源从不删除）；`Test-P134Rig.ps1:903-968` 增 5 矩阵目录负例 + 6 归档负例 + 1 归档正向用例。
  2. **High（前提卷实测与激活门）**：新 `p134_volume_premise_windows.go:73-156` 用 kernel32 实测卷根/盘型/文件系统；native 测试 `:1416-1473` 采集前实测并固化 `premise.json`；`Get-P134Verdict.ps1:663-677` 强制 `volumeRoot`/`driveType=fixed`/`fileSystem=NTFS`；`agent_runner_replay_store_c6_enable.go:89-126` 新增 c6slot 卷前提探测接缝，`activateReplaySlotsLocked` 在前提不满足（含探测失败）时保持 `unproven`；测试 `agent_runner_publication_durability_c6slot_windows_test.go:222-311`（真实探测 + remote/exFAT/空卷根/探测错误 4 分支）。
  3. **High（复算防假绿）**：`Get-P134Verdict.ps1:287/:348/:935/:982-1040/:1044-1105` 复算 prebuild-set 字段与绑定、C 轮 R 槽已提交 payload 与 C.requestHash→R.recordHash 绑定、重开前后摘要/目录清单对照当前磁盘；Go 侧 `agent_runner_native_p134_windows_test.go:545/:1065/:1114/:363-395` 固化摘要/大小/目录清单；`Test-P134Rig.ps1:819-864` 新增 3 个「仅改单磁盘工件、journal 不动」负例（均 exit 1）。
  4. **Medium（耐久状态锁内判定）**：`agent_runner_replay_store.go:416-437` `PublicationDurability()` 加锁；`:532` `RecordRequest` 取得 store.mu 后复核 `publicationDurabilityLocked()`；`:616` `RecordCompletion` 锁内读取；回归测试 `...c6slot_windows_test.go:319-370`（激活后失败重验降级 → RecordRequest 拒绝首写零写入）。
  5. **Medium（退出确认与时间对账）**：native `:68/:707/:955-1035/:1215-1225` 30s 退出确认超时即 fail，写 `stageHitAt`/`cutAt`/`exitConfirmedAt`/`roundCompletedAt`/`exitConfirmed`；复算器 `:739-765/:1200-1214/:1342-1345` 校验非降序与 journal 一致；负例 `Test-P134Rig.ps1:866-900`。
  6. **Medium（console 三态）**：`runtime_agent_e2e_test.go:560-700` 区分 `zeroSpawnBeforePrebuild`（c6slot 也要求空）、`zeroSpawnAfterPrebuild`（合法空槽）、`zeroSpawnLaunchDurabilityRefusal`（1 committed R + C 未提交）；默认断言不变。
- fix4 验证（`04-build-fix4/`）：gofmt 空 / build / vet / linux vet / linux c6slot vet exit 0；默认 console 19.839s、c6slot console 17.585s exit 0；默认 adapters 全量 322.888s exit 0；c6slot adapters 全量 331.393s exit 0；`Test-P134Rig.ps1` PS5.1/pwsh7 均 `checks=35 failures=0`；矩阵重跑（新空目录）`verdict=proven rounds=50`；`Get-P134Verdict.ps1` PS5.1/pwsh7 PASS；`New-P134Evidence.ps1 -Replace` 归档后最终 `05-evidence`（309 文件）复算双 PASS。
- 最终 `05-evidence`：`premise.json`（volumeRoot=`D:\`、driveType=fixed、fileSystem=NTFS、rounds=50、cells=10、payloadBytes=1091）；`matrix/verdict.json` verdict=`proven`、counterexamples=0；50 轮全部允许集/机制/区分力门/全局不变量/journal 通过。
- 已知限制：本机无 gcc，`go test -race` 无法运行（`04-race-attempt.txt` 如实登记；已用并发回归测试 + 锁内复核覆盖该路径，未取得 race 读数）。

## 请复审
- 核对 r1 的 Critical/High/Medium 是否全部闭合、fix4 是否引入新回归（尤其共享 `RecordRequest`/`PublicationDurability` 锁内语义对默认构建与既有 C 只读重放的影响；premise 实测与激活门；复算器新增校验的独立性与可证伪性；rig 路径保护；console 三态断言）。
- 输出：发现清单 + 末行闭集结论行：`FINAL REVIEW: PASS` / `FINAL REVIEW: PASS WITH FIXES` / `FINAL REVIEW: PARTIAL` / `FINAL REVIEW: FINDINGS`。只读，不改文件。
