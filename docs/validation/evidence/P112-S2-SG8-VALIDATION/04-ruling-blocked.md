# P112 S2-SG8-VALIDATION ② BLOCKED 裁定（04-ruling-blocked · 用户 2026-12-05）

> 本件为 ② BLOCKED 裁定原文落盘（环境迁移 + 漂移登记）。其余裁定（停点 1 的 a–e + 盲审抽 1 次）不因环境变更而改。

## 裁定原文（逐条）

- 环境：采纳 b——执行环境改 Windows 本机（10.0.0.199 VM 退役本片角色）。C1–C8 按原验收口径在本机执行；方案书环境段（§1/§3）与台账 P112 段同步修订，命令适配：pkill→Stop-Process/taskkill；rm/printf→Remove-Item/Set-Content；/proc/<pid>/cmdline→Get-CimInstance Win32_Process CommandLine 快照；注入时序与 30 分钟超时口径不变。本裁定原文落盘为证据件。
- 漂移登记：D = 1（② 模型偏离：裁定 Flash High，实际 V4 Pro Max；§2.2/§8.3/§13.3.18），② 附独立影响评估（② 无代码改动、付费 0，影响 = 成本 + 独立性表述），台账与报告对如实登记，不得省略。本片主控漂移计数 = 1（再 1 次触发停止条件⑥）。
- 账目：付费 0/8、premium 0/190 维持不变；C1 先记账后执行、失败即停并升级。
- R-1 维持：BYOK 凭据主机可用性由 ② 探查后如实标注；R-3 的 C8 保留，降级条件照旧。
- 其余裁定（a–e 原裁定 + 盲审抽 1 次）不因环境变更而改。

## 主控落地清单（裁定后）

- [x] 方案书 §1 环境段改 Windows 本机；矩阵 C4/C5/C6/C7 命令适配（Remove-Item / Set-Content / Get-CimInstance / taskkill）；§3.2 外部 stop 适配；§8 风险 2 改本机网络；§9 追加本裁定记录。
- [x] 台账 P112 段双语同步（状态 / 目标 / R/D 基线三行；D = 1 登记，§13.3.18）。
- [x] freedom-list 追加 F-13（环境迁移）与 F-14（漂移登记 D = 1）。
- [ ] ② 附独立影响评估（重派 ② 落盘 `02-vm/03-carrier-drift-impact.md`）。
- [ ] 报告对 `s2-sg8-validation{,_EN}.md`（⑧ 阶段）如实登记漂移与影响评估。
