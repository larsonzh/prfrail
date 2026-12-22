# P134 ⑦ r5 收窄复审结论（Sol Max 深度档 · 2026-12-22）

- 角色/模型：independent-reviewer / GPT-6.2 Sol (copilot)（Max 深度档；OB-166 例外额度第 4 次、最后一次收窄复审）
- 输入：`07-input-r5.md`、`07-r5.diff`、`07-r4-review-findings.md`、`03-verify-r2-findings.md`、`05-pre-review-r3-findings.md`、`04-build-fix7/` 日志
- 结论：**FINAL REVIEW: FINDINGS**（r4 的 C1/H1/M1/M2/L1/L2 全部 CLOSED；新增 2 MEDIUM + 1 LOW，均为测试覆盖/诊断健壮性缺口；无 CRITICAL/HIGH）
- 后续：按用户 2026-12-22 裁定第四条「仍余 Medium+ ⇒ 再次停报，不得自行加轮、不得自裁通过；届时按 P116 终止形态或残余登记收尾二选一，由用户另行裁定」→ 本片再次停点，不进入 ⑧a；不追加复审轮次。

---

**r4 闭合表**

| 项目 | 裁定 | 证据 |
|---|---|---|
| C1 | CLOSED | [归档入口:30](tools/p134-rig/New-P134Evidence.ps1#L30) 已移除替换参数、白名单和绑定句柄操作；[拒绝点:431](tools/p134-rig/New-P134Evidence.ps1#L431) 在创建父目录和 staging 前拒绝既有目标。 |
| H1 | CLOSED | [发布:350](tools/p134-rig/New-P134Evidence.ps1#L350) 只用非覆盖 `Directory.Move`；[清理:467](tools/p134-rig/New-P134Evidence.ps1#L467) 只指向本次 staging。没有既有目标的回滚、重命名或删除分支。 |
| M1 | CLOSED | [adapters:27](internal/adapters/agent_runner_publication_durability_default_windows_test.go#L27)、[no-op:68](internal/adapters/agent_runner_replay_store_c6_noop_test.go#L68)、[console Windows:31](internal/console/agent_runner_identity_selection_root_default_windows_test.go#L31)、[console 通用:20](internal/console/agent_runner_p134_durability_default_test.go#L20) 按构建标签选入并直接断言，不再用被测结果跳过；`c6slot` 正对照保留。 |
| M2 | CLOSED | [独立卷探针:28](internal/adapters/p134_volume_premise_windows_test.go#L28) 直调 kernel32；非固定 NTFS 的临时卷显式跳过，固定 NTFS 上保留原断言。 |
| L1 | CLOSED | [声明清单:1042](tools/p134-rig/Get-P134Verdict.ps1#L1042) 逐件检查三份原始输出，要求 stdout 非空、退出码为 0、每单元轮数一致；[异名替换反例:1175](tools/p134-rig/Test-P134Rig.ps1#L1175) 命中缺件诊断。 |
| L2 | CLOSED | [范围检查:157](tools/p134-rig/Get-P134Verdict.ps1#L157) 在 `[int]` 转换前限制 Int32 范围；[超宽整数反例:1227](tools/p134-rig/Test-P134Rig.ps1#L1227) 验证结构化失败。 |

**发现**
- **CRITICAL：** none。
- **HIGH：** none。
- **MEDIUM：** [参数反例:1402](tools/p134-rig/Test-P134Rig.ps1#L1402) 不能证明 `-Replace` 被绑定拒绝。[归档入口:30](tools/p134-rig/New-P134Evidence.ps1#L30) 使用普通参数绑定，也不检查 `$args`；旧开关可能被忽略，目标不存在时仍可新建归档。测试使用既有目标，只凭退出码和内容不变即通过，无法区分两种拒绝原因。此缺口不恢复覆盖能力。
- **MEDIUM：** [残留断言:1427](tools/p134-rig/Test-P134Rig.ps1#L1427) 移除了 r4 对识别目录父级的单独检查，只扫描 `$work` 顶层。若拒绝路径在该子目录内留下 staging，测试仍会通过。两项均是已声明验收行为的覆盖缺口，按[准则 §4.3](docs/DELIVERY_DIRECTIVE.md#L518) 定级。
- **LOW：** [原始输出读取:1055](tools/p134-rig/Get-P134Verdict.ps1#L1055) 和[退出记录读取:1061](tools/p134-rig/Get-P134Verdict.ps1#L1061) 未捕获读取异常；文件存在但不可读时仍会拒绝，不过不会输出结构化失败摘要。

**护栏与读数**
- 护栏问题：none。12 路径差量与 ③ 的 34 路径索引核对均未触及 CONTRACTS、S1 exit、schemas、157 个契约 fixtures 或门禁工具。[默认发布命令](.github/workflows/ci.yml#L150) 不带 `c6slot`；中英准则各仅追加 OB-166 和挂账记录，未改规则或版本。
- PS5.1、pwsh 7 的终态 rig 各 70/70；首轮 3 个失败是已纠正的总轮数与每单元轮数混用。矩阵 50 轮、10 单元、0 反例；归档 309 文件，归档前后双 shell 复算均 PASS。三作用域门禁均 `TOTAL_FAIL=0`，编码通过，SELFTEST 849/849，契约 4/4。
- `main` 与本地 `origin/main` 均指向 `7d626bf`。[v114 恢复回执](tmp/P134-S2-DURABILITY-EVIDENCE-PRODUCTION/08-ruling/01-v114-blob-after-restore.txt#L1) 两条 blob 均为 `57e32e38cd093020e6ae1f6799feaa2f226749dc`，fix7 路径清单未含冻结件；本轮未重新哈希。未改文件、重跑测试、提交或推送。

按 OB-166 在 r5 停报，不进入 ⑧a，不追加复审。

FINAL REVIEW: FINDINGS
