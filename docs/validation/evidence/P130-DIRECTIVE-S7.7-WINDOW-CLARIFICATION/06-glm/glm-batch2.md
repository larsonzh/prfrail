`GLM-BATCH2: COMPLETE`（镜像奇偶校验已确认；仅有信息级观察结果，无需修复）

**结构性检查读数**（均为只读终端检查）：
- 两者均为 UTF-8 with BOM（前 3 字节 239,187,191）+ 仅 LF（CRLF=0/0）— 符合仓库 `.md` 规则
- 行数 423/423；标题 36/36，位于相同的行号（seqEqual=True）；每行的形状（空白/`|`/`**`/反引号）shapeMismatch=0
- 围栏：`sixstage` 在两者中的 L184–217 打开/关闭，内容字节相同（32 行）；`artifacts` 在 L359–423，字节相同（63 行），所有行均为 `path<TAB>repo`，0 个格式错误行
- 两个文件中引用的 8 个类似 SHA256 的字符串在多集上完全相同；所有事实 token 计数均相等（v1.98 22/22，v1.99 18/18，56→57 8/8，849/849 5/5，157 11/11，`1eda20c` 2/2，253/253/255 2/2，P119 21/21，P122 5/5，P128 8/8，P129 21/21，P130 94/94，ADR-056 21/21，ADR-057 18/18，GLM 27/27，1+4 14/14，1+2 4/4，fixtureCount 5/5）

**发现**（均为信息级；无奇偶校验失败）：

- `[Info] #1` L4：中文标题项目符号“来源 = v110 快照 §六 候选②”渲染为“source = v110 snapshot §6 candidate ②”（§六→§6）。指代物相同（v110 快照第 6 节）；无声明变更。建议：无需修复（可选：统一 § 样式）。
- `[Info] #2` L121：中文引用了两个陈旧的账本字面量「停点 1 待用户裁定」/「stop point 1 awaiting the user ruling」；英文仅引用了英文部分。计数“两处”→"Two spots"以及修复（"ruled (all five adopted)"）均已保留——纯属引用材料中的不对称，无数字/否定/结论变更。建议：无需修复。
- `[Info] #3` L122/L104/L154：“expected zero”（en=3）/「预期零」（cn=3）计数差异仅反映了每个文件引用了哪种语言的陈旧字面量；所有提及均标记为已修复（“已过期 → 改为…”/"was stale → changed to"）。预期零/expected-zero/待用户裁定均为已解决发现的描述，而非活动占位符。无需修复。

**事实/语义对齐**：所有数字和结论均与中文一致 — v1.98→v1.99（MINOR），ADR max 56→57，确定的窗口 P119/P122/P128/P129 = 4 个切片 + a-1 解析（P130 新窗口，未抽取），盲审 0，⑦ 常规档 1+4 使用 1+2（剩余 2 个），⑥ 1/3，⑤ 2/2，GLM ×3，R=0/D=0，收据六字段/解析 0/retryOf 非空 0，六种形状 2839/165/6770/4928/639/7770，numstat +25/-3、+1/-0、+24/-0；哈希值在 §3.2 中字节相同；否定/情态（“claims no gate unlock”，“never gitee”，“not retroactively rewritten”，“no conflict with ADR-056”）均已忠实保留。

**术语**：proportional spot-check / counting anchor / window / mandatory blind review / closed formal slices / in-flight / caliber note / stop point 1 (stop-1) / §1.7.4 exception sequence / ADR-056 / ADR-057 / P119 preservation — 在英文版中全部保持一致。`registry-free` 在**两个**文件中出现 0 次（此报告中不存在该术语 → 无漂移可能）。

**占位符/围栏备注**：待回填/尚未提交/TODO/占位/待补充 = 0/0（无门控失败）。§12 回填槽和 §16 “⑩ 回执机械读取后实填 / Filled after the ⑩ receipt”是声明的停止于⑩设计（§8 第 3 项 G2 规避），将在⑩授权的回填提交中刷新 — 符合预期。`sixstage` 围栏内的“planned ⑧b dispositions”措辞以及“separate-口径 accounting”中的 CJK token 是冻结的逐字⑥转录（两个文件字节相同）；根据 §5/§7.4，这些⑧b项目已关闭。Batch2/3 “见 §5 / §15”行符合⑧b刷新的最终草案状态。
