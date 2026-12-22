# P135 `S2-REAL-DISPATCH-PILOT` — ③ 实现前核查复验报告（只读）

- 角色：③ `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)`，只读（未改仓库文件）
- 日期：2026-12-22；仓库根 `d:\LZProjects\prfrail`
- 输入：`03-preimpl/03-precheck-r1.md`、`03-preimpl/03-secedit-sebatchlogonright.txt`、`00-briefing.md`（〇.5 登记）

## 1. 复验结果要点

1. **权利且含账户**：`03-secedit-sebatchlogonright.txt:10` 显示
   `SeBatchLogonRight = pfrail-agent,*S-1-5-32-544,*S-1-5-32-551,*S-1-5-32-559`
   ⇒ `pfrail-agent` 在授予列表中；与准入状态 `subjectAccount=pfrail-agent` 一致。以本地账户名（可解析）呈现，无未解析 SID 冲突。
2. **SID 组合一致性**：`*S-1-5-32-544`（Administrators）、`*S-1-5-32-551`（Backup Operators）、`*S-1-5-32-559`（Performance Log Users）恰为 Windows「作为批处理作业登录」默认成员集合。全仓库检索 `S-1-5-32-(544|551|559)`：docs 命中仅见无关用途（P115 限制 SID / P118 icacls / P121–P123 测试 / P133 测试与判定脚本），**无任何 SeBatchLogonRight SID 组合记录**；磁盘〇.5 记录（`00-briefing.md:28,74-79`）仅记「批登录权已授（secedit 复核）」、未枚举 SID ⇒ 摘录与〇.5 陈述及 Windows 默认策略一致，无冲突记录。
3. **归档唯一性**：`docs/.../03-preimpl/` 仅 `03-precheck-r1.md` 与 `03-secedit-sebatchlogonright.txt`；全仓文件名扫描 `secpol|secedit|P135-secpol` 仅命中该摘录；`tmp/P135-S2-REAL-DISPATCH-PILOT/` 仅 `00-step0/*.txt` ⇒ **无 `secpol-export.cfg` 或完整策略残留**（只报告，未删）。
4. **其余机器状态项（未重读秘密）**：`%LOCALAPPDATA%\ProofRail\agent-runner-admission.json` 在位（2315 B，mtime `2026-12-22T03:57:18Z`，与 r1 记录一致）；`tmp/byok-chain.json` 在位（1128 B，mtime `2026-12-22T03:12:20Z`）；`tmp` 顶层仍为 `.gitkeep / byok-chain.json / gates-cache / P135-S2-REAL-DISPATCH-PILOT`（无 P133 残留）。
5. **工作树**：`git status --porcelain` 仅见步骤 0 既有项（6 个已改跟踪文档 + 未跟踪的 P135 证据目录），本次复验零改动。

## 发现表

| 严重度 | 项 | 证据 | 处置 |
|---|---|---|---|
| Info | `SeBatchLogonRight` 含 `pfrail-agent` | 摘录 `:10` 授予行含 `pfrail-agent` | 原 High 阻断闭合 |
| Info | SID 组合无冲突 | 544/551/559 = Windows 默认批登录成员；全仓无 SeBatchLogonRight SID 记录；〇.5 仅记「已授」 | 一致，接受 |
| Info | 完整策略无残留 | 仓库与 `tmp` 均无 `secpol` 文件，仅摘录 1 份 | 合规（只报告） |
| Info | 准入文件 / `byok-chain.json` 在位形态不变 | 长度与 r1 相同（2315 B / 1128 B）；tmp 顶层一致 | 维持既有判定 |
| Low | 证据来源不可由 ③ 复现 | 摘录为用户提升会话转录；非提升会话 `secedit` exit 740 / LSA winerr=5（r1 实测）；完整导出已删 | 作为闭合证据，如实登记来源 |

- 不可测项：非提升会话无法独立重跑 `secedit`（同 r1）；本次依据 = 用户转录 + 默认策略一致性 + 无冲突记录。
- 结论：阻断项闭合，可按流程进入 ②（实现）。

TEST: DONE
