RE-REVIEW: FINDINGS

Medium | [run-elevated.ps1:108](tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1#L108) | **r2 第 2 项未闭环。** 拒绝覆盖检查只涵盖隔离目录、压缩包和搬移目标。按 [README](tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/README.md#L64) 移除失败副本后重试，仍会截断上轮三份日志并覆盖摘要。 | 把四个输出路径纳入执行前的拒绝覆盖检查，并在 README 明确重试前须归档旧输出。

Medium | [report-draft-zh.md:198](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L198) | **整改新增。** ⑧c 仍计划删除整个 P124 临时目录；若回滚失败，留在其中的原路径恢复树也会被删，而恢复脚本[校验原绝对路径](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L66)。 | 回滚未确认时停住 ⑧c，保留原路径并回停点处理，不迁移或清除该副本。

Medium | [run-elevated.ps1:115](tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1#L115) | **整改新增。** 延后执行时归档的是当时的 `HEAD`；源码区干净不代表仍是[报告基线](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L124)，摘要也未记录实际归档的提交。干净但已推进的 `HEAD` 仍可回传 `ok=true`。 | 归档经核对的基线提交，并在摘要中记录完整提交 SHA。

**r2 四项闭环**
1. **CLOSED**：三腿运行前已切入隔离副本；硬编码的 P116 路径解析到副本，真实工作区的 P116 路径及既有父目录不再是操作目标。
2. **NOT CLOSED**：guard 须退出 0、命中指定 PASS 且无 SKIP 才搬移；guard 失败保留原树，清理失败使 `ok=false`。但旧日志和摘要仍可能被覆盖。
3. **CLOSED**：review 的清单、hunk、统计和哈希统一为 `HEAD` 对工作树；`--staged` 统一为 `HEAD` 对索引，暂存不会再使 hunk 消失。
4. **CLOSED**：host-auth 与 BYOK 都不转录 `cmdkey` 命中行；报告 §14 与脚本一致。

**Low**
Low | [make-scope-evidence.js:91](tmp/P124-S2-SG8-REVALIDATION-2/05-gates/make-scope-evidence.js#L91) | `--staged` 也对 `.txt`、`.json` 计算带 BOM 的归一化摘要，与仓库编码约定不符；新增文件的原始索引哈希仍可用。 | 按文件类型归一化，或对新增文件仅记录整文件原始索引哈希。

本轮只读，未执行命令、未写文件、未重算哈希。已读验证记录仅覆盖解析、非提升拒绝和隔离副本内的预期 SKIP；提升实跑与 ⑨ 暂存快照仍未验证。