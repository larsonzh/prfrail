RE-REVIEW: FINDINGS

Medium | [README.md:78](tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md#L78) | **r3 #2 NOT CLOSED。** 报告 [§17](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L199) 已要求停止 ⑧c 并保留原路径，但 README 仍指示检查后手动删除失败副本再重试，未要求先确认回滚。照此操作可能删掉[回滚脚本要求保留在原绝对路径的恢复树](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L66)。 | 将重试说明与 §17 对齐：旧日志可归档；回滚未确认时，⑧a 不迁移恢复树，⑧c 不清理原目录，回停点处理。

Medium | [run-elevated.ps1:124](tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1#L124) | **r3 #3 NOT CLOSED。** 默认归档 `da971f2`，摘要也记录完整 SHA；但显式指定推进后的干净 `HEAD` 时，祖先和源码一致性检查仍可通过，三腿通过后可返回 `ok=true`，即使归档的不是 P124 报告基线。 | 归档前要求解析结果等于 `da971f294fe15f30b6d263e84313f25f70528d78`，否则拒绝。

**已闭环**
- **r3 #1 CLOSED**：四份旧输出均在[执行前的 exit 5 检查](tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1#L155)内，README 已要求重试前归档旧输出。
- **r3 #4 CLOSED**：[暂存快照](tmp/P124-S2-SG8-REVALIDATION-2/05-gates/make-scope-evidence.js#L94)按扩展名计算归一化哈希：`.txt`／`.json` 不加 BOM，`.md`／`.ps1` 带 BOM，`.raw` 保留原字节；另记原始哈希。

**新增 Low**
Low | [README.md:15](tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md#L15) | 清理 `tmp` 后不能照抄上方命令，因为 `-File` 仍指向 `tmp`。 | 给出证据包副本的 `-File` 路径。

本轮仅做只读静态复核，未执行命令、未写文件；提升腿实跑和 ⑨ 最终暂存快照未验证。