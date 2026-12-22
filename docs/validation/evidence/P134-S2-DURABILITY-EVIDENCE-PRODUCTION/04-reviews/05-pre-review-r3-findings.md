# P134 fix7 ⑤ 预检（r3 · V4 Pro 1 读 · 只读）

## 1. HIGH 面移除完整性结论：**C1/H1 攻击面已整体移除，完整**

**`-Replace` / 覆盖模式移除**
- 参数块只剩 `$Root` / `$Out`：`tools/p134-rig/New-P134Evidence.ps1:31-34`。
- 绑定句柄删除/重命名/回滚面全删：`P134BoundDirectory` 类、`OpenForReplace`、`SetRename`、`SetDeleteDisposition`、`FileRenameInfo`、`FileDispositionInfo`、`SetFileInformationByHandle` P/Invoke、`DELETE` 常量均已从 Add-Type 块移除（`:57-60`、`:89-93` 区域）；`Test-P134ReplaceWhitelistedTarget`、`Test-P134SameCanonicalPath` 同步删除，`:246-254` 注释说明保留的身份检查仅用于重叠防护。

**任何预存在 `-Out` 在任何目标变更前被拒**
- `New-P134Evidence.ps1:419-432`：`$outExistedAtStart` 检查 → 统一抛「refusing to archive into a pre-existing target（single-writer discipline）」。该拒绝先于父目录创建（`:434-437`）与 staging 创建（`:439-440`）；此前所有步骤（`Resolve-P134SafePath`、身份读取、重叠判定）均只读。仓库根/rig/盘根的拒绝（`:398-409`）同样先于任何写操作。

**发布路径非覆盖**
- `Move-P134StagingIntoPlace`（`:376-397`）用 `[System.IO.Directory]::Move`（目标存在即抛），每次重试边界 `Test-Path $Out` 存在即停；外层 catch 再核 `:456-463` 拒绝覆盖。TOCTOU 窗口内最坏情况是 Move 失败后被发现并拒绝，无覆盖可能。

**staging 清理不删/不改任何预存在目标**
- 清理只删脚本自建的 GUID 命名 staging（`:468-472`）；GUID 128 位随机，与预存在对象碰撞不可行（记 LOW 注，见下）。

**单写者纪律文档化**：头部 `:23-27` + 拒绝消息 `:431`（「先显式删除或重命名旧目录再重跑」）。

**静态断言 + 反例测试**
- `Test-P134Rig.ps1:723-728` `archive-replace-surface-removed`（7 个删除面 token 全缺）。
- 反例：recognized P134 目录 / 04-reviews / 无关目录 / 空目录预存在均 exit 1 且字节不变（`:1382-1449`）；传 `-Replace` 走参数绑定拒绝、目标不变（`:1400-1403`）；无 staging/backup 残留（`:1448-1449`）。
- 全仓检索：除 `Test-P134Rig.ps1` 测试点外，无任何脚本以 `-Replace` 调用 `New-P134Evidence`。

## 2. 新 HIGH 发现：**HIGH: none**

其余级别备注（均不阻断）：
- **LOW/信息**：staging 清理理论上可删除同名 GUID 预建目录——128 位随机不可预测，不可行，非攻击路径。
- **信息**：首个 rig 运行（`01-rig-ps51.txt`）因中间态 fixture 不一致（exit.txt `rounds=5` vs premise `roundsPerCell=50`）有 3 FAIL；已在 run 02 前修复，当前暂存树一致（fixture `roundsPerCell = $Rounds` 与 exit.txt 同源，`Test-P134Rig.ps1:330/584`），终态双 shell 70/70。
- M1 闭合：`windows && !c6slot` / `!windows || !c6slot` 按 tag 分文件、显式断言 unproven、`t.Fatal` 替代被测结果 skip；c6slot 对照文件均存在（`agent_runner_publication_durability_c6slot_windows_test.go`、`agent_runner_identity_selection_root_c6slot_windows_test.go`）；`replayStoreSlotEnabled` 定义于无 tag 的 `agent_runner_replay_store.go:244`，编译安全。
- M2 闭合：`p134_volume_premise_windows_test.go:22-72` 直调 kernel32，不复用被测生产探测，仅非固定 NTFS 显式 SKIP。
- L1 闭合：`Get-P134Verdict.ps1:1040-1078` 声明清单逐件校验；与 `Invoke-P134Matrix.ps1:144-147` 实际产出文件名/格式一致。
- L2 闭合：`Get-P134Verdict.ps1:147-163` Int32 界化，超宽整数值产结构化失败（fixture 断言 `premise roundsPerCell is out of range: 2147483648` 通过）。

## 3. 机械读数与日志一致性：**全部一致**
- 双 shell rig：`02-rig-ps51.txt` / `03-rig-pwsh.txt` 均 `checks=70 failures=0`；
- 50 轮矩阵 `10-matrix-fix7.txt`：`verdict=proven rounds=50 cells=10`，负对照 20/20 丢失、正对照 10/10 存活，corruption/orphan/counterexamples=0；
- verdict 复算 PASS 双 shell：fix7 源 `11/12`、归档后 `14/15` 均 `GET-P134-VERDICT: PASS verdict=proven`；
- clean `-Out` 归档 `13-archive-fix7.txt`：`files=309`（脚本 exit 0 即证明发布前目标不存在）；
- 三作用域门禁 `20/21/22`：index/tree（changed=34）、ci（changed=4）均 `TOTAL_FAIL=0`；
- `23-selftest.txt`：`SELFTEST: PASS 849/849`；`24-contracts-npm-test.txt`：4/4 pass、0 fail。

## 4. 结论
r5 阻断：**N**。

PRE-REVIEW: PASS
