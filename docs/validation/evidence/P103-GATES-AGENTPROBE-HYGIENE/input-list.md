# P103 审查输入清单（OB-93 时序说明：逐件断言申报输入存在）

| # | 输入（路径；LF 行数 / 字节） | 用途 |
|---|---|---|
| 1 | `docs/t027/CHECKLIST_v86.md`（215 / 29,444）· `_EN`（215 / 32,736） | 步骤 0 锚点、§四 层 3 候选登记位、§五 观察项（OB-150） |
| 2 | `docs/DELIVERY_DIRECTIVE.md`（2,700 / 563,624）§12.4 OB-150 行 / OB-151 行 | OB-150 现象与处置列、顺延登记范式（OB-152 复刻） |
| 3 | `docs/DELIVERY_DIRECTIVE.md` §6.3 G1-a 文本（含两条机械判据） | 列数比对脚本化的判据语义边界（只补实现、不放宽收窄） |
| 4 | `docs/DELIVERY_DIRECTIVE.md` §2.4「链配置 `model` 禁令」段 | 判定 OB-150 修法是否需触及 §2.4 文本（推荐方向 a 的边界） |
| 5 | `docs/DELIVERY_DIRECTIVE.md` §7.5 / §13.1.10 / §13.2.2 | ⑦ 额度档位、起跑原文落盘、派单表机械读取 |
| 6 | `tools/agent-probe/Invoke-AgentProbe.ps1`（1,305 / 68,373） | github 分支 `model = 'auto'`、`$CommonFlags`、`-Run` 闸、`Test-ExePin` 预检 |
| 7 | `tools/agent-probe/Invoke-CandidateProbe.ps1`（345 / 16,150） | `[string]$Model = 'auto'`、`$common` argv、`-Run` 闸与版本采样、主 spawn |
| 8 | `tools/agent-probe/Test-AgentProbe.ps1`（394 / 24,570）· `Test-CandidateProbe.ps1`（276 / 15,866） | 现有 AST 解析式测试框架（新增正反例断言的落点） |
| 9 | `tools/gates/lib/criteria/g1a.js`（102 / 4,089） | 现值仅两条判据中的第 1 条（`||` 拼接），列数比对缺失 |
| 10 | `tools/gates/selftest.js`（8,562 / 433,897） | T166–T169 体例与 `check(...)` / `gateApi()` / ctx 模拟设施；T170+ 追加位 |
| 11 | `docs/t027/REMAINING_SLICES.md`（2,963 / 478,506）· `_EN`（2,950 / 542,029） | P103 登记位与完成记录体例 |
| 12 | `docs/validation/gates-base-cache.md`（P96，119 / 5,960）· `_EN`（119 / 6,398）；`gates-hygiene.md`（P100，156 / 11,590）· `_EN`（156 / 13,034） | 工具片先例（判据零语义改动 + A/B 逐字对照体例） |
| 13 | `docs/CODING_CONVENTIONS.md`（88 / 6,523） | 编码与行尾硬规则（`.md` / `.ps1` = BOM + LF；`.js` = 无 BOM + LF） |
| 14 | `00-briefing.md`（190 / 14,206） | 起跑消息原文（本目录） |

> 生成器要求：包内清单与申报输入一一对应；缺件即停止派发（OB-93）。
