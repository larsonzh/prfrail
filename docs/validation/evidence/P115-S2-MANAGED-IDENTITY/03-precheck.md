# P115 `S2-MANAGED-IDENTITY` · 03-precheck（② 前本机预检清单，只读）

> 裁定 c 要求「② 开始前先跑本机预检清单（密码策略 / LogonUser 许可 / CredRead / SE_IMPERSONATE）」。2026-12-08 实跑，全部只读。

## 实测读数

| 项 | 实测 | 结论 |
|---|---|---|
| 当前用户 | `lzhpsx360\妙妙呜`；`whoami /groups` 显示 `BUILTIN\Administrators` = **deny-only（只用于拒绝的组）** | 非提升（UAC 过滤）令牌 |
| 密码策略（`net accounts`） | 最小长度 0、最长期限 42 天、无复杂性要求显示、锁定阈值从不 | 随机长密码不受约束；测试账户可建 |
| 特权面（`whoami /priv`） | 仅 SeShutdown/SeChangeNotify/SeUndock/SeIncreaseWorkingSet/SeTimeZone；**SeImpersonatePrivilege / SeBatchLogonRight / SeAssignPrimaryTokenPrivilege / SeIncreaseQuotaPrivilege 全缺** | 受限：A1 LogonUser BATCH 与跨会话 impersonate 需提升令牌；B1 派生 + 同会话 impersonate 无需特权 |
| 测试账户残留 | `pfrail_t_*` 本地账户 0 个 | 干净 |
| CredReadW | advapi32 标准 API（Windows 恒有） | 可用；测试经 CredWriteW/CredDeleteW 成对 |

## 影响与处置

- B1 全链（受限令牌派生、CreateProcessAsUserW 实跑、正例 ACCEPT、守恒 REFUSED、impersonate/revert 故障注入）**本机全部实跑**（FIX-3 T-1 起不再依赖特权闸）。
- A1 双腿（dedicated 派生成功面、A-neg(A1) 守恒反例）在本机按**真实原因** skip（`the operator token is not an elevated local administrator`）；如需实跑须以提升权限执行 `go test`——本片不自行提升（无同轮授权），如实登记，待用户裁定是否以提升权限补跑。
- 密码策略无最小值 ⇒ 测试随机密码取 32+ 字符，不落盘、不回显。
- 此环境事实同时覆盖 R4 缓解（预检 + 明确报分类）。
