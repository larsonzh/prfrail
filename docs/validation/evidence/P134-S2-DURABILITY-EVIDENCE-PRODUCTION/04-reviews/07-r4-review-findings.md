# P134 ⑦ r4 收窄复审结论（Sol Max 深度档 · 2026-12-22）

- 角色/模型：independent-reviewer / GPT-6.2 Sol (copilot)（Max 深度档；OB-165 例外额度最后一次收窄复审）
- 输入：`07-input-r4.md`、`07-r4.diff`（fix6 delta，19 文件 / 2,495 行）、`07-r3-review-findings.md`
- 结论：**FINAL REVIEW: FINDINGS**（r3 C1/H1 NOT CLOSED；C1/H1 以新增 HIGH 计；新增 2 MEDIUM、2 LOW；r3 其余 H2/M1–M4/LOW CLOSED）
- 后续：按用户 2026-12-21 停点裁定第四条「残余 Medium+ ⇒ 再次停报；不得自行加轮、不得自裁通过」→ 本片再次停点，不进入 ⑧a。

---

**r3 闭合表**
| 项目 | 裁决 | 证据 |
|---|---|---|
| C1 | NOT CLOSED | [归档脚本:597](tools/p134-rig/New-P134Evidence.ps1#L597) 拒绝直接指定 `04-reviews`，但[最终绑定:637](tools/p134-rig/New-P134Evidence.ps1#L637) 未在实际操作的句柄上重验白名单。 |
| H1 | NOT CLOSED | [归档脚本:647](tools/p134-rig/New-P134Evidence.ps1#L647) 和[最终删除:707](tools/p134-rig/New-P134Evidence.ps1#L707) 已绑定句柄，回滚错误不再吞掉；但[回滚:661](tools/p134-rig/New-P134Evidence.ps1#L661) 仍可能重命名未通过验证的对象。 |
| H2 | CLOSED | [验证器:80](tools/p134-rig/Get-P134Verdict.ps1#L80) 将 JSON `null` 记为失败；四份矩阵文件均不再静默跳过对账，双 shell 反例通过。 |
| M1 | CLOSED | [验证器:140](tools/p134-rig/Get-P134Verdict.ps1#L140) 只接受盘符绝对路径；[marker:1302](tools/p134-rig/Get-P134Verdict.ps1#L1302) 拒绝 drive-relative 路径。 |
| M2 | CLOSED | [卷探测:112](internal/adapters/p134_volume_premise_windows.go#L112) 逐级 `Lstat`/`Stat`；[祖先回退:143](internal/adapters/p134_volume_premise_windows.go#L143) 只接受不存在类错误。悬空 junction 不再借父目录通过。 |
| M3 | CLOSED | [验证器:647](tools/p134-rig/Get-P134Verdict.ps1#L647) 拒绝浮点 CLR 类型；[身份读取:657](tools/p134-rig/Get-P134Verdict.ps1#L657) 按范围精确转换。 |
| M4 | CLOSED | [原生快照:578](internal/adapters/agent_runner_native_p134_windows_test.go#L578) 的元数据、文件身份和摘要输入均来自同一打开句柄。 |
| LOW | CLOSED | [归档脚本:16](tools/p134-rig/New-P134Evidence.ps1#L16) 与[预检:593](tools/p134-rig/New-P134Evidence.ps1#L593) 一致：无 `-Replace` 时，预存在的空目录也早拒。 |

**发现**
- **CRITICAL：none。** 原 C1 的直接误删路径已挡住，剩余竞态按 High 计。
- **HIGH（C1）：白名单判定与实际操作对象脱节。** [归档脚本:551](tools/p134-rig/New-P134Evidence.ps1#L551) 保存初始身份，[白名单:597](tools/p134-rig/New-P134Evidence.ps1#L597) 另开句柄检查，最终只对账初始身份和路径。若并发路径变更使白名单检查看到另一目录，而最终绑定又看到初始目录，非白名单目录仍能进入清理。
- **HIGH（H1）：前置核验失败也可触发回滚重命名。** [归档脚本:640](tools/p134-rig/New-P134Evidence.ps1#L640) 拒绝身份不符后，[异常分支:661](tools/p134-rig/New-P134Evidence.ps1#L661) 只凭句柄存在及路径不同就尝试重命名。若 `-Out` 此时已空闲，脚本会移动未授权目录，尽管从未完成备份切换。
- **MEDIUM：默认构建的 fail-closed 测试会跳过待捕获的回归。** [adapters 测试:17](internal/adapters/agent_runner_publication_durability_default_windows_test.go#L17) 和 [console 测试:20](internal/console/agent_runner_identity_selection_root_default_windows_test.go#L20) 用被测的 `proven` 结果识别构建变体。默认构建若误变为 `proven`，测试会跳过而不是失败；[no-op 测试:65](internal/adapters/agent_runner_replay_store_c6_noop_test.go#L65) 同样跳过了原本要拒绝的状态。
- **MEDIUM：新增 Windows 测试依赖临时目录恰在固定 NTFS 卷。** [卷探测测试:28](internal/adapters/p134_volume_premise_windows_test.go#L28) 无条件要求 `t.TempDir()` 满足前提。Windows 将临时目录配置在 ReFS 时，默认、不带 `c6slot` 的测试也会失败，即使生产探测正确拒绝该卷。
- **LOW：** [验证器:1038](tools/p134-rig/Get-P134Verdict.ps1#L1038) 只检查 `verifier/` 下有文件，不能识别原始输出被无关文件替代；[整数调用点:977](tools/p134-rig/Get-P134Verdict.ps1#L977) 的超宽 `[int]` 转换会直接抛错，仍是拒绝，但没有结构化失败摘要。

**补项与护栏**
- 发布最多尝试 20 次、间隔 250 ms；[重试:514](tools/p134-rig/New-P134Evidence.ps1#L514) 仍用非覆盖移动，失败后见目标即停，未发现新的覆盖路径。[默认发布命令](.github/workflows/ci.yml#L150) 不带 `c6slot`；本片无解锁声明。[OB-165](docs/DELIVERY_DIRECTIVE.md#L1317) 与[停点台账](docs/t027/REMAINING_SLICES.md#L3453) 中英同步，既有违规记 `D=1`。死变量已移除，指定两条 PSScriptAnalyzer 规则零告警见[读数汇总](tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-build-fix6/107-readings-summary.md#L15)。
- 当前 `main` 仍为 `7d626bf`。[差量](tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-reviews/07-r4.numstat.txt)及 r3 路径清单未触及契约、S1 exit、schemas、fixtures（157）、门表或门禁代码。索引门禁记录 34 路径、编码通过，无暂存 JSON/JSONL。[v114 恢复记录](tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/08-ruling/01-v114-blob-after-restore.txt#L1)两份 blob 均为 `57e32e38cd093020e6ae1f6799feaa2f226749dc`；本轮未重新哈希。
- **“仅使用切片 tmp”不满足。** 正式矩阵记录 `probes=0`，但[诊断 85](tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-build-fix6/85-archive-probe-newout.txt#L1)和[诊断 87](tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/04-build-fix6/87-temp-archive-replace.txt#L1)证实曾向系统 `%TEMP%` 归档，未见清理证据。这与正式探针计数分开，是否另记违规交 Sol 裁定。
- **日志核对：** 矩阵 50 轮／10 单元，`proven`，负对照 20/20 丢失、正对照 10/10 存活；各不变量为真，损坏、孤立完成及反例均为 0。归档 309 文件，归档前后双 shell 复算 PASS；最终 rig 双 shell 各 73/73，adapters/console 默认和 `c6slot` 均通过。SELFTEST 849/849，index/tree/ci 均 `TOTAL_FAIL=0`（ci 范围为 4 路径）。本轮只读，未改文件、重跑长测、提交或推送。

按 OB-165 再次停报，不进入 ⑧a。

FINAL REVIEW: FINDINGS
