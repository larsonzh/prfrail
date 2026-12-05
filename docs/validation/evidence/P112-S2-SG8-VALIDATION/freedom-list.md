# P112 S2-SG8-VALIDATION freedom-list（§1.7.3 固定路径 · 2026-12-05）

> 本清单是执行自由度声明（主控在起跑时自报的授权边界），不属于对准则的变更；逐项标注 in-bounds / out-of-bounds 与出处。

| # | 自由度条目 | 出处 | 判定 |
|---|---|---|---|
| F-1 | 停点 1 为真实停点：探针额度与验收口径裁定在停点 1 交用户，主控不自行决定 | 起跑消息 〇 / 九；§7.6 | in-bounds |
| F-2 | 探针额度 = 停点 1 裁定：8 次付费调用（C1–C8）+ 上界 181 + 冗余 9 = 190 premium credits（裁 C8 ⇒ 151）；额度用尽即停、重试计入 | 停点 1 裁定 b；§7.6 | in-bounds |
| F-3 | 七项验收口径 → 执行矩阵由 ① 方案书给出，主控不改动 P108 §4.3 的验收口径原文 | 起跑消息 〇 a | in-bounds |
| F-4 | 盲审 = 停点 1 裁定：抽 1 次（⑦ 前、不附清单、另计 +1 不占 1+3；模型 = §2.2 ⑦ 载体 + 常规档 GPT-5.3-Codex (copilot)；理由 = 本片同时履行 §7.7 必抽（停机 + 身份双语义命中）与按比例抽查窗口义务） | §7.5 盲审行 / §7.7 | in-bounds |
| F-5 | 每次真实候选调用先记账（次数 / 付费数 / 结论）后执行；premium credit 计量如实登记 | §7.6 | in-bounds |
| F-6 | 负例（timeout / 外部 stop / 日志截断）终局必须落在非 completed 闭集；三态注入按 A6 三态口径（缺失 / 空 / 非空）互不推 | P108 §4.1 / §4.3；CONTRACTS A6 | in-bounds |
| F-7 | 主控档位 = DeepSeek V4 Pro (deepseek) Max（§13.1.8 同轮授权升级，本片全程不降档） | 起跑消息 〇；§13.1.8 | in-bounds |
| F-8 | 报告对命名 `docs/validation/s2-sg8-validation{,_EN}.md`；证据包 `docs/validation/evidence/P112-S2-SG8-VALIDATION/` | 起跑消息 七 | in-bounds |
| F-9 | 不改门表 / 判据本体 / CONTRACTS / schemas / fixtures；生产代码零改动（除非停点 1 裁定的缺陷修复） | 起跑消息 六 / 八 | in-bounds |
| F-10 | ⑩ 停于暂存、报授权（2 commit + 2 push 显式声明，仅 origin）；不 commit/push；不做 gitee | 起跑消息 三 / 九；§1.5 / Git 纪律 | in-bounds |
| F-11 | 证据捕获保真：捕获件 `COMMAND:` 行与真实 argv 一致；漂移类输入件给出可重放重建步骤 | §13.1.20 | in-bounds |
| F-12 | 若 BYOK 凭据在 VM 不可得，该项验收如实标注不可执行并给出证据缺口，不伪造读数 | P108 §4.3；ADR-045 理由链 | in-bounds |
| F-13 | 环境迁移 = Windows 本机（2026-12-05 裁定 b：10.0.0.199 VM 退役本片角色）；命令适配 Stop-Process/taskkill、Remove-Item/Set-Content、Get-CimInstance；注入时序与 30 分钟超时口径不变 | ② BLOCKED 裁定 | in-bounds |
| F-14 | 漂移登记 D = 1（② 执行载体偏离：裁定 Flash High、实际 V4 Pro Max，§13.3.18）；② 附独立影响评估；台账与报告对如实登记；本片主控漂移计数 1 | ② BLOCKED 裁定；§13.3.18 | in-bounds |

> 判定汇总：F-1..F-12 全部 in-bounds；无 out-of-bounds 项。本清单随片推进只增不改（⑧c 前）。
