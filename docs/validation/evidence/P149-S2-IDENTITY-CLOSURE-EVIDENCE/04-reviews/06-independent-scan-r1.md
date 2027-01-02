**Section A**

INDEPENDENT SCAN: FINDINGS

**Section B**

Medium | [tools/p149-rig/New-P149Evidence.ps1:200](tools/p149-rig/New-P149Evidence.ps1#L200) | “归档：50 轮 ×3 件 + premise + journal + matrix + run.log + payload = 159 件规范证据载荷”逐字需有 run.log | run.log 改为必需，并在归档后断言规范载荷总数等于 159。

Low | [tools/p149-rig/New-P149Evidence.ps1:219](tools/p149-rig/New-P149Evidence.ps1#L219) | “证据归档（staging + 双向 SHA-256 校验 + 非覆盖发布 + 路径安全）”逐字要求路径安全 | 轮次叶子逐项拒绝 reparse point，最小修复为复用 `Assert-P149SourceRegularLeaf`。

**Section C**

1. 确认方案硬要求：[06-proposal.md:143](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-independent-scan/06-proposal.md#L143) 与 [06-proposal.md:176](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-independent-scan/06-proposal.md#L176) 将归档锁为 159 件且包含 `matrix/run.log`。脚本却把 run.log 视为可选，并仅比较 staged 文件数与源映射数；源码映射缺少日志时仍可 158 件归档并返回成功。独立复算也不读取 run.log，[Test-P149Rig.ps1:380](tools/p149-rig/Test-P149Rig.ps1#L380) 的正例固定写入 run.log，[Test-P149Rig.ps1:1465](tools/p149-rig/Test-P149Rig.ps1#L1465) 的正例也未提供缺失日志负例。

2. 轮次目录已拒绝 reparse，但 [New-P149Evidence.ps1:219](tools/p149-rig/New-P149Evidence.ps1#L219) 的 `round.json`、`marker.json`、`slot.bin` 仅检查是否为 leaf，未拒绝 leaf reparse。复制后 staged leaf 已变为普通文件，后续 staged reparse 检查无法追溯源路径；这与方案在 [06-proposal.md:48](tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-independent-scan/06-proposal.md#L48) 声明的路径安全要求不完全一致。

**Section D**

- 删除 run.log 必需守卫：缺少日志的源可产生 158 件归档并得到成功状态；现有正例仍计数 159，缺失日志负例未使现有 107/107 自测红掉。
- 删除 round leaf reparse 守卫：reparse 指向的有效三件只要内容可验证，就可能经复制归档为普通文件；已有自测未覆盖该变异，canonical count 与无 store 检查仍可绿。
- 未覆盖不变量：真实 Windows 固定 NTFS 本机卷、真实子进程 kill、进程回收、无断电恢复、无 VM/代理/SMB、无长期保证，以及生产端接线/P150 六槽持久化与 resolver 放行。
- 未覆盖不变量：本输入包没有 50 轮真实 `round.json`/`marker.json`/`slot.bin` 原始证据树，因此不能独立复跑和复核实际 kill 次序。

**Section E**

无法验证真实矩阵重跑、主机前提探针、物理断电边界、实际生产接线及完整归档树；本次结论仅来自读取输入包、双 shell 原始门禁读数与磁盘原文。

若修复上述归档守卫并补充缺失 run.log/reparse leaf 负例，再在真实 Windows 环境复跑并仍得到 zero corruption/orphans、双 shell 同判、159 件归档且每轮机制令牌完整，现有 FINDINGS 可消除；反之若实际出现负例、corruption 或机制缺段，结论应保持或升级为更严重 FINDINGS。

INDEPENDENT SCAN: FINDINGS
