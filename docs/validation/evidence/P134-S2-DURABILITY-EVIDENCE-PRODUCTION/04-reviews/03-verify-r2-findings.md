# P134 S2-DURABILITY-EVIDENCE-PRODUCTION · ③ fix7 复验（只读）

对象：fix7 暂存树（HEAD `7d626bf` + 34 路径，`07-r5.diff` 12 文件 / 1,119 行）。以下所有结论均基于当前磁盘/暂存文件实读与 `04-build-fix7` 现有日志，未修改任何文件，未重跑长矩阵。

---

## 1. r4 项闭合表

| 项目 | 裁决 | 证据（file:line） |
|---|---|---|
| **C1** | **CLOSED** | `tools/p134-rig/New-P134Evidence.ps1:30-33` 仅 `param([string]$Root, [string]$Out)`（无 `-Replace`，`grep` 全文件无 `BoundDirectory/OpenForReplace/SetRename/SetDeleteDisposition/FileRenameInfo/FileDispositionInfo/[switch]$Replace` 残留；仅注释与 `String.Replace` 方法调用）；`New-P134Evidence.ps1:417-431` 任何 `$outExistedAtStart`（含空目录、识别出的 `…\05-evidence`、`04-reviews`、任意目录）在创建 staging/父目录**之前**直接 `throw` 退出 1，目标无任何写/删/重命名；`:458-463` 发布仅 `Move-P134StagingIntoPlace`（`Directory.Move` 非覆盖，目标存在即 `throw '…refusing to overwrite'`），`:467` 仅清理本次创建的 `$staging`；无回滚/备份分支。静态+反例测试：`Test-P134Rig.ps1:723-728`（`archive-replace-surface-removed`）、`:1348`（空目录）、`:1398`（识别路径 `…\05-evidence`）、`:1403`（`-Replace` 参数已移除，绑定失败 exit 1、目标字节不变）、`:1414`（`04-reviews`）、`:1425`（任意目录）；`:1428` 无 staging/backup 残留。单写者纪律：`New-P134Evidence.ps1:23-26` + 拒绝消息 `:431`。双 shell 日志 `02-rig-ps51.txt`/`03-rig-pwsh.txt` 均 `checks=70 failures=0`。实机归档 `13-archive-fix7.txt`（无 `replacedIdentity`，309 文件），`05-evidence` 与 `05-evidence-fix7` 各 309 文件，无残留 staging/backup 目录（仅 `04-build-fix6/d2,d3` 的 fix6 诊断夹具为旧物）。 |
| **H1** | **CLOSED** | 回滚重命名分支随 `-Replace` 整体移除：`New-P134Evidence.ps1:246-249` 说明并删除了白名单判定 + 句柄绑定重命名/删除辅助；`:429-431` 无任何对既有目标的 rename/delete-on-close；`:456-464` 仅单一路径发布并失败即停。`Test-P134Rig.ps1:728` 静态禁止上述全部符号，`:1398`/`:1403`/`:1414`/`:1425` 反例确认拒绝时目标与源字节不变。 |
| **M1** | **CLOSED** | 默认构建 fail-closed 测试按 build tag 拆分：`internal/adapters/agent_runner_publication_durability_default_windows_test.go:1` `windows && !c6slot`；`internal/adapters/agent_runner_replay_store_c6_noop_test.go:1` `!windows \|\| !c6slot`；`internal/console/agent_runner_identity_selection_root_default_windows_test.go:1` `windows && !c6slot`；`internal/console/agent_runner_p134_durability_default_test.go:1` `!windows \|\| !c6slot`。四文件均无 `t.Skip`（grep 空）；显式断言：`…default_windows_test.go:18-31`、`c6_noop_test.go:68-69`（`t.Fatal "this build must not carry the C6 slot implementation"`）、`…root_default_windows_test.go:29-33`、`…durability_default_test.go:20-22`。c6slot 侧仍覆盖：`agent_runner_publication_durability_c6slot_windows_test.go:17/57`、`agent_runner_replay_store_c6_windows_test.go`（28 个 `Test*`）、`internal/console/agent_runner_identity_selection_root_c6slot_windows_test.go:18/50`（均 `windows && c6slot`）。实跑：默认构建定向测试 `ok`；`go vet` 在默认 / `-tags c6slot` / `GOOS=linux` 三变体均 exit 0。 |
| **M2** | **CLOSED** | `internal/adapters/p134_volume_premise_windows_test.go:29-68` 新增 `requireP134TempFixedNTFSVolume`，直接调 kernel32 `GetVolumePathNameW`/`GetDriveTypeW`/`GetVolumeInformationW`（不经过被测的 `p134NearestExistingPath`/生产卷探测），仅当非 fixed 或非 NTFS 时 `t.Skipf`（说明中登记）；三处测试入口 `:78`、`:118`、`:146` 均先调用该探针；固定 NTFS 上原有 premise P 断言全部保留（`:83`、`:97`、`:105-116`、`:134-141`、`:156-180`）。定向实跑 `TestP134NearestExistingPath*` `ok`。 |
| **L1** | **CLOSED** | `tools/p134-rig/Get-P134Verdict.ps1:1042` 声明清单 `invoke-matrix.stdout.txt / invoke-matrix.stderr.txt / invoke-matrix.exit.txt`；`:1046-1051` 逐件缺件失败；`:1052-1057` stdout 非空；`:1058-1076` exit 行按 `^exitCode=0 rounds=([0-9]+) out=.+` 校验，并与 premise `roundsPerCell` 比对（`:1074`）。反例测试：`Test-P134Rig.ps1:1170-1175`（stdout 被无关文件替代 → `verifier raw output missing: invoke-matrix.stdout.txt`）、`:1178-1182`（exit 行 `exitCode=1` 篡改 → `must start with exitCode=0`）、`:1163-1168`（verifier 目录缺失）；夹具 `:582-584` 现按真实格式生成三件。实机证据 `05-evidence/verifier/invoke-matrix.exit.txt` = `exitCode=0 rounds=5 out=…\05-evidence-fix7`，`roundsPerCell=5`，双 shell `GET-P134-VERDICT: PASS`（`11`/`12`/`14`/`15` 日志）。 |
| **L2** | **CLOSED** | `Get-P134Verdict.ps1:151-175` `Read-P134JsonIntegerField` 默认 `Min/Max` 收紧为 `[int]::MinValue/MaxValue`，越界走 `Add-P134Failure ('…is out of range: …')`（`:173`）而非调用点 `[int]` 抛错；28 个 `[int](Read-P134JsonIntegerField …)` 全部覆盖；其它 `[int]` 转换均已先做范围校验（`:565-571` count、`:860-867` payloadLen、`:360` char）。反例 `Test-P134Rig.ps1:1218-1227`（`roundsPerCell=2147483648` → exit 1 + `premise roundsPerCell is out of range: 2147483648` + stderr 无 `Cannot convert value\|OverflowException`），双 shell PASS。 |

---

## 2. 发现

**CRITICAL：none**

**HIGH：none**

**MEDIUM：none**

**LOW**
- **LOW-1（测试覆盖）** `tools/p134-rig/Test-P134Rig.ps1:1427-1428`：残留扫描 `Get-ChildItem -LiteralPath $work -Force` 为**非递归**，只覆盖 `$work` 顶层。识别的 P134 目标 `…\P134-S2-DURABILITY-EVIDENCE-PRODUCTION\05-evidence`（`:1395-1396`）的 staging 目录会落在其父目录 `$work\P134-S2-DURABILITY-EVIDENCE-PRODUCTION\`，若回归在拒绝前创建并遗留 staging，本项检查看不到。失效场景：仅当实现回归为“先建 staging 再拒绝”时漏检；当前实现拒绝发生在建 staging 之前（`New-P134Evidence.ps1:417-431`），故无实际残留。非阻断。
- **LOW-2（验证器口径，属设计权衡）** `tools/p134-rig/Get-P134Verdict.ps1:1052-1057`、`:1060-1067`：`invoke-matrix.stdout.txt` 仅校验非空、exit 行 `out=` 不与该 `-Root` 对账；因此用另一同轮次根的原始输出替换可被接受。注意**不可**简单要求 `out == -Root`：归档件 `05-evidence/verifier/invoke-matrix.exit.txt` 的 `out=` 仍指 `…\05-evidence-fix7`（实测），强制相等会令归档复算失败。非阻断。
- **LOW-3（测试覆盖）** `tools/p134-rig/Get-P134Verdict.ps1:1069-1075`：`rounds != roundsPerCell` 分支无对应用例（仅测了 `exitCode!=0` 篡改与 stdout 缺件）；该分支未被“删掉守卫⇒变红”覆盖。非阻断。

---

## 3. 护栏检查

- **范畴**：暂存 34 路径，未触及 `docs/CONTRACTS*`、`docs/validation/s1-exit*`、`schemas/`、fixtures（`testdata/` 未动，157 不变）、`tools/gates/**`、`.github/workflows/**`。`git diff --name-only` 为空（工作树=索引）。
- **准则文件**：`docs/DELIVERY_DIRECTIVE{,_EN}.md` 仅记录态追加（OB-166 行 + P134 同类额度挂账行），无规则条文/版本改动；`docs/t027/REMAINING_SLICES{,_EN}.md` 同步状态/裁定/D 累计（中英对齐）。
- **c6slot 默认不启用**：激活文件 `agent_runner_replay_store_c6_{enable,evidence,windows_create}.go` 均 `//go:build windows && c6slot`；`.github/**` 无 `c6slot` 引用；`tools/gates/**` 无 `c6slot|p134native`。
- **编码**：34 个暂存文件逐个校验 BOM/LF —— `.md`/`.ps1` = BOM+LF，`.go`/`.json` = 无 BOM+LF，`bad=0`。
- **构建**：`go vet`（默认 / `-tags c6slot` / `GOOS=linux`）均 exit 0；默认构建定向测试（M1/M2 四文件涉及用例）均 `ok`。
- **机械读数核对**（实读 `04-build-fix7`）：rig 双 shell `checks=70 failures=0`；`01-rig-ps51.txt` 的 3 项失败为已修正的夹具 `rounds=` 误用（保留为历史日志）；矩阵 `verdict=proven rounds=50 cells=10 roundsPerCell=5 … counterexamples=0`；双 shell verdict PASS；归档日志 309 文件无 `replacedIdentity`；三作用域门禁 `TOTAL_FAIL=0`；SELFTEST `PASS 849/849`；contracts npm test 4/4。
- **观察（非本片回归）**：`tmp/.../04-build-fix6/d2-*`、`d3-*` 各含一个 `.05-evidence.p134-backup-bbbb…` 夹具目录，为 fix6 诊断遗留（位于切片 tmp，未入库），非 fix7 产物；建议 ⑧c 清理时一并确认。
- **护栏问题：none**

---

## 4. 结论

`PASS WITH FINDINGS`

⑦ r5 是否阻断：**否**（r4 的 C1/H1/M1/M2/L1/L2 全部 CLOSED；无 CRITICAL/HIGH/MEDIUM，仅 3 项 LOW 观察与测试覆盖建议，不构成停点）。⑦ r5 可进入（OB-166，第 4 次/最后一次收窄复审），由用户既定额度口径决定。

---

**覆盖矩阵（本次实测/实读）**
| 编号 | 检查对象 | 方式 | 结果 |
|---|---|---|---|
| 1 | `New-P134Evidence.ps1` 攻击面移除 | 全文读取 + grep + 静态用例 + 反例日志 | OK（C1/H1 CLOSED） |
| 2 | build tag 四分 + 显式 unproven 断言 | 源码读取 + grep `t.Skip` + 默认/c6slot/linux `go vet` + 默认定向测试 | OK（M1 CLOSED） |
| 3 | 独立 kernel32 卷探针 | 源码读取 + 定点测试运行 | OK（M2 CLOSED） |
| 4 | verifier 声明清单 + 负例 | 源码读取 + 反例日志 + 实机 exit 文件 | OK（L1 CLOSED） |
| 5 | 超宽整数结构化失败 | 源码读取 + 反例日志 | OK（L2 CLOSED） |
| 6 | 护栏（范畴/编码/c6slot/门禁/构建） | git 状态 + 34 文件编码扫描 + 日志核对 | OK |

不可测项：无（长矩阵 50 轮未重跑，按要求引用既有日志 `10-matrix-fix7.txt` / `11`–`15`）。

TEST: DONE
