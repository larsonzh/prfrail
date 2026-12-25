核查已收敛：生产侧确实保持 H-1-A（L/T 未接线），并发/读窗相关短回归也通过。唯一实质问题集中在证据链一致性：integration-evidence 与 integration-matrix2 不是同一批次拷贝（可复算都通过，但归档来源错位）。我将按阻断与非阻断格式给出最终盲审结论与修复建议。

## 发现清单

### 阻断项（High/Medium）

1. [Medium] 归档副本与当前用于复核的原始批次不一致（证据链错位）

文件定位：
- 最新矩阵运行写入的是 [tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/matrix2-invoke.txt](tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/matrix2-invoke.txt#L1)（输出目录为 integration-matrix2）。
- 归档日志是 [tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/new-evidence.txt](tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/new-evidence.txt#L1)（输出目录为 integration-evidence）。
- 更早一批矩阵运行是 [tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/matrix-invoke.txt](tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/04-integration/matrix-invoke.txt#L1)（输出目录为 integration-matrix）。

独立核查证据：
- 我做了两组哈希对比（排除 rounds 下的 store 目录）：
  - integration-matrix2 vs integration-evidence：157 文件中 103 个哈希不一致。
  - integration-matrix vs integration-evidence：157 文件全部一致（0 差异）。
- 目录修改时间也显示 integration-evidence 早于 integration-matrix2，说明当前归档不是从 matrix2 这批生成。

影响：
- 虽然两套数据各自都能被判决器复算通过（我已独立运行 Get-P139Verdict，两边均 exit 0），但“归档副本是否对应当前主批次”这一点不成立，会造成审计链条歧义。

建议修复：
- 用 integration-matrix2 重新执行一次归档，生成与当前主批次一一对应的 integration-evidence。
- 归档后重跑一次两端复算并记录日志（至少包含 new-evidence 与 verdict 输出），确保“原始批次 ↔ 归档副本”可逐文件哈希对齐。

### 非阻断项（Low/Info）

1. 未发现其他 Low/Info 级缺陷。  
我重点核过的内容均正常：H-1-A 下生产接线保持不变（生产文件无差异）、L-1/F-4 相关短回归通过、matrix2 的 50 轮 round 不变量（killed/pid 绑定/cut 绑定/状态分布）一致。

## 结论

当前不建议直接进入 ⑦。  
需要先修复“归档副本批次错位”这一项 Medium 问题；修复后我建议再做一次简短盲审复核（主要检查归档与 matrix2 的哈希一致性即可）。除该项外，本次未发现新的 High/Medium 行为缺陷。

BLIND REVIEW: FINDINGS
