# P135 ⑦ r2 停报点用户裁定（2026-12-22）

【P135 · ⑦ r2 停报点用户裁定 · 2026-12-22 · 两项全裁 · 附条件续行】

一 High-1（③ 放行依据）：**现有转录足以放行，不重跑 〇.5 提升腿**。
  依据：① ③ 的放行判据 = 提升会话 secedit 导出证明「SeBatchLogonRight 现时含 pfrail-agent」——在案转录（命令 + stdout + exit 0，行 = `pfrail-agent,*S-1-5-32-544,*S-1-5-32-551,*S-1-5-32-559`）逐字满足：SID 组合 = pfrail-agent + Windows 默认持有者（Administrators / Backup Operators / Performance Log Users），与〇.5 授予口径（LsaAddAccountRights 在既有默认集上追加）一致；② 〇.5 历史 SID 枚举缺盘存记录 = **审计缺口**，如实登记（报告「异常处理」章 + 台账注记，不追溯补证、不新立 OB）；③ 补强义务：真实 dispatch 用户执行腿的同一提升会话中，再取一次 secedit 导出片段并归档证据包（与 03-preimpl/03-secedit-sebatchlogonright.txt 形成本片内可比对双记录，两读均须含 pfrail-agent）。

二 R≥2 停报线：**确认 R = 3，续行**（§9.2：R≥2 高风险、R>3 暂停）。
  ① R 口径 = R-1（③ 阻断后补证复验，主控兜底）/ R-2（盲审 2 Medium 返工）/ R-3（⑦ r1 FINDINGS 整改）如实登记；**续行后任何新增 R ⇒ 立即停报**；② ⑦ 继续按起跑锁定的高风险 1+4 额度执行：r3 = 第 2 次复审（收窄输入，只核 High-1 PARTIAL / M-2 PARTIAL 整改闭合 + r2 新增 High 处置与 DEV_PLAN 同步修复）；**Neon 交叉 1 与 r3 同环派发**（§5.2 组合条款、双腿同环排期 P113 教训；独立读、独立记录）；r3 后仍余 Medium+ ⇒ r4 只核 r3 Medium+ 闭合路径（§7.5 v1.98 第 4 次口径）；r4 后仍余 ⇒ ⑦ 额度用尽停报，若缺口大且属实现整改面 ⇒ 可触发起跑消息 ② 升级条款（② 临时 V4 Pro，ADR-054/061 比照登记、下不为例）；③ 台账类型/规模/风险字段（M-L / 高风险 / 1+4）已由用户核对与起跑锁定一致，无档位漂移；④ D = 1 已登记；D 累计达 3 ⇒ 停报（§5.1）。

三 纪律：本裁定授权续行 ⑦ r3 + Neon 交叉 → ⑧a → ⑨ → ⑧b → ⑧c → 停于 ⑩；commit / push 逐次同轮授权（仅 origin SSH、绝不 gitee）；任何自动回复不构成裁定。
