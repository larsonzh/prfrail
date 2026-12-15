RE-REVIEW: FINDINGS

Medium | [run-elevated.ps1:74](tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1#L74) | **r1 P116 隔离：NOT CLOSED。** 提升前只检查旧子目录，测试仍在原工作区写入硬编码的 P116 路径；事后搬移不能替代运行前隔离。若 P116 父目录原先存在且为空，脚本还会[删除该既有目录](tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1#L106)。 | 在 P124 专属隔离副本中运行；无法隔离则保持待执行，回停点裁定，不删除既有父目录。

Medium | [run-elevated.ps1:101](tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1#L101) | **整改新增。** 搬移不区分 guard 成败。P116 在[回滚失败时特意保留原树](tools/agent-probe/s2-acl/Invoke-P116AclRehearsal.ps1#L278)，而[恢复脚本校验原绝对路径](tools/agent-probe/s2-acl/revert-policy-acl.ps1#L66)；搬移会使原恢复基线无法直接使用。 | 只搬移已确认回滚成功的产物；失败时保留原路径并回传错误，不覆盖既有证据。

Medium | [make-scope-evidence.js:63](tmp/P124-S2-SG8-REVALIDATION-2/05-gates/make-scope-evidence.js#L63) | **整改新增。** 路径清单和前后哈希按 HEAD 对工作树取值，hunk 和 `numstat` 却按索引对工作树取值。当前未暂存快照能对上；按报告约定在 ⑨ 暂存后刷新时，两份台账仍会列为变更，但 hunk 会消失。 | 保留当前快照；⑨ 用同一组 HEAD 和暂存版本生成清单、hunk、统计和哈希。

**其余 r1 项**
- High · P1 判定：**CLOSED**。[§1](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L12) 和 [§3](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L35) 均写明仅装配半面已证，P1 整体不成立，判定式仍为 `false`，不解锁 S-G8。
- Medium · 提升腿清理错误：**CLOSED**。目录和用户枚举异常、`cmdkey` 非零退出均记入 `cleanupErrors`，并阻止 [`ok=true`](tmp/P124-S2-SG8-REVALIDATION-2/05-elevated/run-elevated.ps1#L172)。现有验证只覆盖解析及非提升拒绝。
- Medium · tracked 范围证据：**CLOSED（仅审查时点）**。[快照](tmp/P124-S2-SG8-REVALIDATION-2/05-gates/scope-evidence.md#L7)仅列双语台账，各 `+17/-0`；前后 hunk、统一差异和归一化哈希已列出，改后文本与台账实读一致。暂存后刷新另见上方发现。
- Medium · Go 工具链：**CLOSED**。[版本证据](tmp/P124-S2-SG8-REVALIDATION-2/05-gates/04b-go-toolchain-evidence.txt#L3)区分模块声明 `1.22`、本机 `1.27.0` 与 CI `1.22.12`；两份验证日志各有 15 包 `ok`、Linux vet/build 退出 0、契约测试 4 过 0 败。
- Medium · 头部模型混写：**CLOSED**。[报告头部](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L6)分列盲审、⑦ 主读与交叉角色；已派两项的模型与机械读数一致。
- Medium · host-auth 凭据消毒：**CLOSED**。两份预检产物均仅保留 `MATCHES=3`，无账户或目标标识；[host-auth 分支](tmp/P124-S2-SG8-REVALIDATION-2/03-precheck/precheck.ps1#L38)不再输出命中行。
- Medium · §11.3 结构：**CLOSED（审查稿）**。缺章已补，§11 的 `sixstage` 与归档正文逐行一致，[§19](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L211)为规定五列，现有十条派单与机械读数一致；⑨ 成稿读数未冒充已完成。

**Low**
- r1 单条授权：**CLOSED**。[报告](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L57)限定为单条 `Everyone (OI)(CI)W` ACE，不外推到逐权测试或 dedicated ACL 供给。
- r1 Step 6b：**CLOSED**。[报告](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L69)明确未提交 run、未执行 Step 6b，不记作运行失败。
- 新增：[§14](tmp/P124-S2-SG8-REVALIDATION-2/06-report/report-draft-zh.md#L171)的「`cmdkey` 仅计数」应限定为 host-auth；[BYOK 分支](tmp/P124-S2-SG8-REVALIDATION-2/03-precheck/precheck.ps1#L81)有命中时仍会输出原行。本次零命中，不影响现有 host-auth 消毒结论。

本轮只读，未执行命令、未写文件、未重算 SHA256。提升腿实跑和 ⑨ 成稿门禁仍待验证。