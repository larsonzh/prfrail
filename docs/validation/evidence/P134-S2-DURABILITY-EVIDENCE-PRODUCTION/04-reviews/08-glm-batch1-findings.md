# P134 GLM batch1 结论（2026-12-22，核 fix6 diff + 残余清单）

- 输入：`08-glm-batch1-input.md`、`07-r4.diff`（19 文件 / 2507 行）、`07-r3-review-findings.md`、暂存树（worktree == index）、`04-build-fix6/` 机械日志。
- 结论：CRITICAL none / HIGH none / MEDIUM none；r3 的 8 项（C1/H1/H2/M1/M2/M3/M4/LOW）全部 **CLOSED**；IDE 清理改动核查无新缺陷。

## 逐项闭合（摘要）

| # | 状态 | 关键证据 |
|---|---|---|
| 1 C1 | CLOSED | `Test-P134ReplaceWhitelistedTarget` 经句柄 canonical 终路径最后两分量精确为 `P134-S2-DURABILITY-EVIDENCE-PRODUCTION` + `05-evidence`；rig 14b 五个负例（含 `04-reviews` 保字节）全部 exit 1。 |
| 2 H1 | CLOSED | `P134BoundDirectory` 以 DELETE 访问/share 无 FILE_SHARE_DELETE 绑定；rename/disposition 走同一句柄；switch 前重验身份+canonical；回滚复验且失败明示 backup 位置；`Move-P134StagingIntoPlace` 不覆盖。 |
| 3 H2 | CLOSED | `Read-P134JsonFile` 拒 null；premise/plan/cut/reconcile/verdict/round/marker/journal/payload/prebuild-set null 或缺字段即失败；reopen 快照/条目缺失不跳过；rig 12e 全绿。 |
| 4 M1 | CLOSED | `Test-P134StrictAbsolutePath` 仅 `^[A-Za-z]:[\\/]`，拒 drive-relative/UNC/root-relative；用于 premise 与 marker 两处；rig 12g 实证。 |
| 5 M2 | CLOSED | 逐分量 Lstat+Stat，仅白名单 not-exist 上溯，悬空 reparse 与其它错误 fail-closed；新 windows 测试钉死。 |
| 6 M3 | CLOSED | `Test-P134JsonInteger` 仅精确整数 CLR 类型，拒 decimal/double/single；creationTime 范围检查；rig 12f 科学计数/小数点反例被拒。 |
| 7 M4 | CLOSED | `p134SnapshotFile` 单句柄同读 `file.Stat()` + `GetFileInformationByHandle(file.Fd())` + `io.ReadAll(file)`；路径式 `p134FileIdentityOf` 已删除。 |
| 8 LOW | CLOSED | `New-P134Evidence.ps1` 头注释与代码一致（无 `-Replace` 时已存在 `-Out` 一律早拒）。 |

## 残余 LOW（不阻断）

1. backup 清理非事务化：清理子项中途若被第三方独占锁定，已删子项不恢复、backup 半空并 loud 失败（无误删，源与已发布 -Out 完好）。
2. 宽整数 `[int]` cast 在篡改文档给出超 int 范围值时抛 terminating error（仍 exit 1 fail-closed，仅诊断非结构化）。
3. 范围外备注：`markerFile` 未约束为 round 目录内简单文件名（受 markerDigest/journal/cut/reconcile/verifier/pin 多重锚定）；`-Replace` 白名单未显式拒 UNC canonical（但精确双分量 + 绑定句柄防护生效）；`New-P134Evidence.ps1` 一处 catch 尾部裸 `throw` 不可达（死代码）。

GLM BATCH1: DONE
