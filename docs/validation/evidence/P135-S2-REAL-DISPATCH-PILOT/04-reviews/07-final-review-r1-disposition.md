# P135 ⑦ r1 FINDINGS 处置记录（2026-12-22）

## High-1（③ 放行依据不完整）

- 事实：磁盘无任何历史 SeBatchLogonRight SID 枚举记录（全仓检索 `S-1-5-32-544/551/559` 与 `SeBatchLogonRight` 均未见〇.5 记录枚举）；`00-briefing.md` 〇.5 仅记「批登录权已授（secedit 复核）」。
- 用户 2026-12-22 消息原文：「本消息附提升会话 secedit 导出转录（SeBatchLogonRight 含 pfrail-agent，〇.5 授予的复证）」；转录行 = `SeBatchLogonRight = pfrail-agent,*S-1-5-32-544,*S-1-5-32-551,*S-1-5-32-559`（已归档 `03-preimpl/03-secedit-sebatchlogonright.txt`）。
- 处置：按用户消息，该转录即用户提交的「〇.5 授予的复证」；行内含 `pfrail-agent`，SID 组合为 Windows 批登录默认成员集合，无冲突记录。记录诚实限制：磁盘无历史 SID 枚举记录，故「与〇.5 记录一致」不能作机械对照，只能依据用户提交的转录 + 默认策略一致性。若 ⑦ r2 要求用户独立明示，则提请用户在下一轮确认「现有转录足以放行」。
- 附注：仓库根 `prfrail.exe` 的 `go version -m` 无 `c6slot` tag，确认非 P135 c6slot 构建产物。

## High-2（D=0 不能确认）

- 核查：仓库根 `prfrail.exe`（9,433,088 B，mtime 2026-12-22 10:29:54）早于 P135 步骤 0（receipt 01-proposal startedAt 12:46:37），`go version -m` 显示 commit `9af1840`、无 `c6slot` tag ⇒ 非本片 ③ 构建产物，且被 .gitignore 忽略。
- ③ r1 报告记 `go build -tags c6slot ./cmd/prfrail ⇒ exit 0（9,465,856 B，产物已清理）`，未记录 `-o`/输出路径 ⇒ 清理无法机械证明。复测：c6slot 构建至 tmp 大小 9,470,976 B、默认构建 9,439,232 B（均与 ③ 读数近似不等，说明 ③ 的构建产物不在仓库根）。
- 处置：按 ⑦ r1「若命令记录无误，须计 D」——如实计 **D = 1**（D-1：③ 实现前核查 build 命令/输出路径未留证，清理不可证；无 P135 残留；仓库根 `prfrail.exe` 非本片产物）。不删既有 `prfrail.exe`（非本片、非授权范围）。

## Medium-1（无旗标调用非逐字节守恒）

- 处置：② fix1（`02-implement-fix1`）已将 `runUsage` 逐字节恢复为 HEAD 原常量；新增 `TestRunUsageUnchangedByAgentIdentityFlag`（逐字节钉住基线）与 `TestRunUsageErrorJSONUnchangedByAgentIdentityFlag`（`run --json unexpected` 的 `usage` 字段逐字节等于基线）。旗标帮助描述保留（`set.String(... "closed set: restricted | dedicated:<account>; default current")`）。
- 结果：缺旗标错误输出与既有一致（字节级回归断言）。

## Medium-2（盲审边界整改未闭合）

- 处置：统一台账 P135 段（CN/EN）三处与 ADR-062（CN/EN）硬边界为「准则规则正文与版本（v1.99）零改动；仅 §12.4 记录态追加 P131–P134 判定行 + Medium-1 注记（用户裁定）」。
- 校验：`REMAINING_SLICES{,_EN}` 与 `ADR_REGISTER{,_EN}` 已复核无残留旧措辞。

## Medium-3（R=0 只能作为起跑基线）

- 处置：按 §9.2 逐次记账，R = 3（R-1 ③ 阻断后补证复验（主控兜底）；R-2 盲审 2 Medium 文档口径返工；R-3 ⑦ r1 FINDINGS 整改（2 High + 5 Medium，原位整改））；D = 1；R≥2 已标高风险（本片本身高风险）；R 阈值 §9.2 未达 R>3 暂停线。

## Medium-4（台账缺少逐字硬边界句）

- 处置：台账 P135 段（CN/EN）目标字段与执行要点字段、ADR-062（CN/EN）硬边界均已写入原句「试点通过不代表 S2 其余门禁（S-G8 等）通过」（EN mirror: "pilot pass does not mean the rest of the S2 gates (S-G8 etc.) pass"）。

## Medium-5（证据编码未过仓规）

- 处置：`02-stop1/02-medium-ruling.md` 补 BOM + LF；`06-dispatch-receipts/*.json` 全部 CRLF→LF（保持无 BOM）。已复验证据包全部 .md = BOM+LF、.txt/.json = 无 BOM+LF。

## Low

- stale comment `runtime_agent.go:69-71`：零改动边界内不改；报告 / ADR-062 / 残余登记。
