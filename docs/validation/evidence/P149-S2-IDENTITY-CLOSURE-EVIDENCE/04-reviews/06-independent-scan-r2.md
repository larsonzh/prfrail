**Section A**

INDEPENDENT SCAN: PASS

**Section B**

无

**Section C**

- Medium 已闭合：`run.log` 已列为必需叶子并无条件加入固定 159 allow-list；staging 前断言为 159；缺失负例在双 shell 均返回 exit 1、无目标/残留并恢复源文件。[New-P149Evidence.ps1:200](tools/p149-rig/New-P149Evidence.ps1#L200) [New-P149Evidence.ps1:238](tools/p149-rig/New-P149Evidence.ps1#L238) [Test-P149Rig.ps1:1476](tools/p149-rig/Test-P149Rig.ps1#L1476)
- Low 已闭合：三个 round 叶子均改用 regular-leaf + ReparsePoint 双检；动态 symlink 因权限确实仍为 SKIP，但静态守卫和实际 helper 实现均已闭合。[New-P149Evidence.ps1:125](tools/p149-rig/New-P149Evidence.ps1#L125) [New-P149Evidence.ps1:219](tools/p149-rig/New-P149Evidence.ps1#L219) [Test-P149Rig.ps1:1565](tools/p149-rig/Test-P149Rig.ps1#L1565)
- 未发现回归：fixed 159 计数、无 store、双向 SHA-256、staging 清理和非覆盖发布均可验证；只读现场归档具有 50 round ×3 = 150 项加 9 顶层项 = 159 项、无 store。[New-P149Evidence.ps1:262](tools/p149-rig/New-P149Evidence.ps1#L262) [New-P149Evidence.ps1:296](tools/p149-rig/New-P149Evidence.ps1#L296)
- 双 shell 均为 `109/109`、`VERDICT proven`，BOM/LF、解析、无内联 `$(if ...)` 和非覆盖归档守卫全通过。[Test-P149Rig.ps1:1410](tools/p149-rig/Test-P149Rig.ps1#L1410)
- 变更范围和文档面无新越界：修复落点登记仅为 `New-P149Evidence.ps1` 与 `Test-P149Rig.ps1`；文档差异限 DEV_PLAN、台账与 P149 证据工件，未触 CONTRACTS、准则、门表、schema、fixture 或判据本体。

**Section D**

- 可证伪条件：缺失 `run.log` 仍被归档成功、缺失后留目标或 staging、round leaf symlink 被接受、归档出现 store 或非 159 件、任一 shell 输出不一致或编码/解析失败，即推翻 PASS。
- 未覆盖不变量：动态 symlink 因主机权限而未运行；未覆盖物理断电、长期保证、VM/代理/SMB 边界及 P150 生产接线、resolver 放行。
- 本轮结论只覆盖 fix1、归档脚本、双 shell 自测、原始门禁读数与只读现场载荷，不把证据级结果升格为生产或平台级 `proven`。

**Section E**

无法验证真实符号链接动态负例、物理断电恢复及生产端接线；本轮未执行修改、未执行验证命令或 claim 命令执行，所有结论均来自只读材料与磁盘现场。

若修复后的脚本在有权限主机接受 round leaf reparse、缺失 `run.log` 仍归档成功、或场景复算出现 corruption/store/159 计数漂移或双 shell 分歧，则应撤回 PASS。

INDEPENDENT SCAN: PASS
