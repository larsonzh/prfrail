# P134 停止态裁定登记与违规记录（2026-12-21/22）

## 〇 违规处置（D = 1）

- 事实：冻结快照 `docs/t027/CHECKLIST_v114.md` 在 2026-12-21 停报时存在未暂存改动（§二 事实包段落重排，1 行 +/-），而主控 ⑩ 汇报称「无未暂存/未跟踪」，与实际不符（P132 v112 同型）。
- 处置：已 `git restore docs/t027/CHECKLIST_v114.md` 恢复至 HEAD = `7d626bf`；恢复后 `git diff` 为空，工作树 blob hash 与 `HEAD:docs/t027/CHECKLIST_v114.md` 均为 `57e32e38cd093020e6ae1f6799feaa2f226749dc`。
- 证据：`00-v114-violation-before-restore.diff`（4122 B，改动原文）、`00-v114-status-before-restore.txt`、`01-v114-status-after-restore.txt`、`01-v114-diff-after-restore.txt`（0 B）、`01-v114-blob-after-restore.txt`。
- 记账：**D = 1**（改动冻结件 + 未如实申报，P132 v112 同型）；该恢复不构成「v114 可改」授权；后续报告/台账如实登记。

## 一 ⑦ 额度例外 r4（用户 2026-12-21 停止态裁定；最后一次）

- 授权：追加 1 次 Sol Max 收窄复审 r4（M 档 1+2 用尽后的额度外复审）；Neon / ⑥ 不追加。
- 登记：OB-165（`docs/DELIVERY_DIRECTIVE{,_EN}.md` §12.4 OB 表）+「同类额度例外处置记录」块 P134 行 + P134 台账停点裁定/违规登记行（CN/EN 同步）。
- §1.7.4 五要素：① 用户同轮（2026-12-21 停止态裁定原文）；② 独立留痕（OB-165）；③ 性质如实（超出 §7.5 M 档 1+2 额度，系用户直接裁定）；④ 不得作先例；⑤ 达 §1.7.4 ⑤ 同类阈值（v1.98 归零后新窗口第 3 例；P133 r4/r5 = 第 1/2 例）⇒ 触发 §7.5 修订片义务（另立修订片候选，A3 前或随治理片处理）。
- §7.8.5 五字段：对象 = ⑦ 主读复审 r4（收窄）；轮次 = 4；依据节号 = §7.8.5 + §1.7.4 + §7.5 表后句 + 用户 2026-12-21 裁定；结论行原文 = 待 r4 落盘后回填 OB-165；额度计数（R7.1）= 主控 Flash Max 一档；① V4 Pro 1 读；⑤ V4 Pro 1+1；⑥ MAI 2 读；⑦ Sol Max r1/r2/r3/r4（r4 额度外）。
- 收窄口径：r4 输入 = fix6 类级整扫 delta diff + r3 残余发现 + 机械读数；只核 r3 残余闭合路径，不重审全文。

## 二 fix6 口径（用户裁定）

- 类 A 删除/替换安全（C1/H1/M4）：`-Replace` 白名单精确路径判定（仅 `...\P134-S2-DURABILITY-EVIDENCE-PRODUCTION\05-evidence`）；备份核验/删除/回滚全部绑定已验证句柄；快照元数据/字节/身份同一句柄。
- 类 B 复算真值（H2/M3）：verdict 遇 null/缺字段即 fail、不跳过对账；整数校验拒 double 型（FILETIME 精度）。
- 类 C 路径判定（M1/M2）：drive-relative 拒绝；NearestExistingPath 仅白名单错误类上溯、其余 fail-closed。
- LOW：头注释同步。
- 必含反例：04-reviews 误删反例、null 对账反例（均已加入 Test-P134Rig 并在双 shell 通过）。

## 三 后补加固（协调者，含 IDE 告警清理）

- `tools/p134-rig/New-P134Evidence.ps1`：`Move-P134StagingIntoPlace` 发布重试（20×250ms，目标存在即刻失败，非覆盖语义保持）——修复工作区内 VS Code watcher 导致 staging 目录移动瞬态 access denied；归档 `-Replace` 到 `05-evidence` 已实测成功（309 文件）。
- IDE 告警：`.vscode/settings.json`（gitignore 本地）gopls buildFlags 增 `p134native`；`agent_runner_replay_store_initial_windows.go` 并入 `agent_runner_replay_store_windows.go` + `replayStoreC6SlotBuild` 运行时标志（c6slot init 置 true）；默认测试改为双变体编译 + c6slot 运行时 skip；console 公共测试 helper 单一无 tag 文件；删除两个被合并的旧测试文件。行为默认/c6slot 不变，目标测试双变体通过。
- PSScriptAnalyzer `Rebuild-P134FixtureJournal` 告警：当前 `Test-P134Rig.ps1` 已无该函数（fix6 期间临时命名；现函数为 `Update-P134FixtureJournal`，全部函数名为批准动词）。

## 四 〇.5 用户腿进度（仅登记）

- 未完成：BYOK secret 腿、提升态 ACL/准入证明腿、`Set-P133AdmissionState -Set` 等待用户；正式准入状态文件未安装；生产选择 ② 仍 false。
