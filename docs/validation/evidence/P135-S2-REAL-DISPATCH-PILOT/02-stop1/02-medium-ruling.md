# P135 ③ 阻断与 Medium 口径用户裁定（2026-12-22）

【P135 · ③ 阻断与 Medium 口径用户裁定 · 2026-12-22】

一 阻断项处置：用户附提升会话 secedit 导出转录（SeBatchLogonRight 含 pfrail-agent，〇.5 授予的复证）。③ 收到后归档片段（仅该行，不落盘策略全文）并复验：行内含 pfrail-agent 且 SID 组合与〇.5 记录一致 ⇒ 复验通过、进入 ②；不一致 ⇒ 停报、由用户重跑 〇.5 提升腿。

二 Medium-1（§12.4 抽查块欠账）：由本片主控补登 P131–P134 逐片判定行（事实型登记：各片是否触发必抽/按比例抽，从各片报告与盲审记录核实，CN/EN 对称）；补登后窗口计数以台账为准。**裁定**：本窗口欠账不追溯补抽；P135 不触发按比例抽位（「身份」触发词必抽盲审 1 次照常成立，独立于按比例窗口）；欠账在 §12.4 抽查块以注记如实登记（不新立 OB）；后续窗口自 P135 起按 §7.7 正常推进。本裁定属窗口计数欠账的例外处置、不得作先例。

三 Medium-2（结算可审计口径）：**采纳现状口径** = terminal-intent 记录 + 结算条目内嵌 R/C recordHash + usage.json 严格解码构成审计面；「结算未回写磁盘成本账本」如实登记为本片已知残余（与「真实计费」裁定一致：本地结算面成立、真实付费面不成立）；磁盘成本账本持久化另立议题、不属本片、不得静默扩实现。

四 Medium-3（准入状态 runRoot 指向已删 P133 目录）：**维持不校验**（C1 门禁卷前提走 kernel32 探针，不依赖状态文件 runRoot 等值）；如实登记残余、并入 P133 §7 R-8 键名对齐候选（不扩实现、不新立 OB）。

五 纪律：③ 复验通过后按原裁定继续 ② → ⑩ 停点；commit/push 逐次同轮授权；任何自动回复不构成裁定。

附：提升会话 secedit 转录片段（已归档于 `docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/03-preimpl/03-secedit-sebatchlogonright.txt`）：

    PS D:\LZProjects\prfrail> secedit /export /cfg "$env:TEMP\P135-secpol-export.cfg"
    任务成功结束。
    PS D:\LZProjects\prfrail> Select-String -Path "$env:TEMP\P135-secpol-export.cfg" -Pattern "SeBatchLogonRight"
    C:\Users\妙妙呜\AppData\Local\Temp\P135-secpol-export.cfg:99:SeBatchLogonRight = pfrail-agent,*S-1-5-32-544,*S-1-5-32-551,*S-1-5-32-559
    PS D:\LZProjects\prfrail> Remove-Item -LiteralPath "$env:TEMP\P135-secpol-export.cfg" -Force
