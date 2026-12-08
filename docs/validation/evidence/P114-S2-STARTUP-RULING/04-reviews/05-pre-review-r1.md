PRE-REVIEW: PASS WITH FIXES

## 1 核验清单

| # | 对象 | 核验动作 | 结果 |
|---|---|---|---|
| 1 | `01-arch-design.md` | 全文实读（F1–F18、§2–§8） | 通过（见发现表） |
| 2 | `02-stop1-candidates.md` | 全文实读 | 通过 |
| 3 | 台账 CN P114 段（`REMAINING_SLICES.md:2990`） | 实读至 3011 | 22 行；状态行含停点 1 裁定 |
| 4 | 台账 EN P114 段（`_EN.md:2977`） | 实读至 2998 | 22 行，与 CN 对称 |
| 5 | 裁定 a–e 三处一致性 | 逐条比对 §8 ↔ 裁定原文 ↔ 候选件 ↔ 台账 | BYOK 先行 / A1 优先 A2 备选 / B1 host-auth / C 仅验证宿主，四处全一致 |
| 6 | `CONTRACTS.md` VM 等价句 | 实读 :226–:234 | VM 等价句实际在 **:228**（:230=不得写源目录、:231=锚形状、:233=观测域四槽） |
| 7 | 方案书 F7 锚 `CONTRACTS:230/231/233` | 逐行比对 | 精确命中 |
| 8 | `DELIVERY_DIRECTIVE.md` | 实读 :580/:838/:842 | §5.2 角色启用矩阵含⑦选型矩阵；§7.4=一次做对无档位；§7.5=成本上限、⑦ M 档 1+2；勘误成立 |
| 9 | 执行指示 1（§7.4→§5.2/§7.5） | 实读方案书 §5 子片 3 行 | 已改，勘误条同步 |
| 10 | ADR 锚 `ADR_REGISTER:55/56/60` | 实读 :53–:62 | ADR-044/045/049 精确命中 |
| 11 | `s2-sg8-validation.md` §1/§3（P112） | 实读 | 存在；`sha256:3bc7b850…7fe5eb` 在 :36 |
| 12 | `s2-enforcement-hookup.md` §3.1/§4.3/§5（P108） | 实读 | 三节存在；§3.1 的 `runtime_agent.go:1488` 锚与磁盘不符（见发现 1） |
| 13 | `runtime_agent.go` | 实读 :1436–:1512 | **:1488 属 `agentRunnerEntryMismatches`（冻结签名 diff）；argv 注入面 `agentRunnerRunRequest` 实为 :1502、`AgentRunnerLaunchRequest` 构造 :1505** |
| 14 | `agent_runner_policy_write_guard.go:1-31` | 实读 | 与 F2 语义一致 |
| 15 | `sandbox_windows.go:1-17` | 实读 | alphaSandbox 恒 Unknown fail-closed |
| 16 | `process.go` ProcessSpec | 实读 :46–:81 | 无身份字段（F18） |
| 17 | `agent_runner_pinned_cli.go:294` | grep 实读 | `guard.StartManaged` |
| 18 | `agent_runner_policy.go:331` / `observeDomain` | grep | freeze :331；observeDomain 定义实为 :768（F6 写 :775，同函数内） |
| 19 | B2 §8.3/§8.4 | 实读 :150–:207 | 可解析（工作区不可访问 :162、WAF 403 :166） |
| 20 | `s1-exit.md:52-62`、`p57 §4.2` | 实读 | :52 核心链 BLOCKED；:88=S-G1、:95=S-G8 |
| 21 | 边界项（实现代码/宣称解锁/B2「已验证」） | 全文扫描 | 无实现代码、无解锁宣称；「可直接复用」措辞见发现 4 |

## 2 发现表

| # | 等级 | 位置 | 问题 | 建议 |
|---|---|---|---|---|
| 1 | Medium | `01-arch-design.md` F16、§4 P1、§5 子片 1（三处） | `runtime_agent.go:1488` 被标为 argv 注入面且声称「本片实读确认该区构造」，但磁盘 :1488 位于 `agentRunnerEntryMismatches`（冻结签名 diff）；注入面实为 :1502（函数）/ :1505（LaunchRequest 构造），漂移 ≥14 行且跨函数（疑 P108 §3.1 锚随后续 commit 过期） | 三处锚改为 `:1502/:1505`，并登记「P108 §3.1 原锚 :1488 已漂移」注记；② 落盘时同步校准 |
| 2 | Low | `01-arch-design.md` §8-a 正文 | 正文保留 `CONTRACTS.md:229`，校准条称实测 :228「按校准值记录」，但正文行号未回写，读者按正文锚定位落空 | 正文改为 `:228`（或 `:229（实测 :228）`），与校准条统一。校准方向本身正确 |
| 3 | Info | `02-stop1-candidates.md` 附段 | 「②③④…尚未开始，等待裁定」为裁定前快照（有时点标注，不算过期），但②已执行（§8 即②产物），易误读为当前状态 | 快照段加「历史快照，当前状态见方案书 §8」 |
| 4 | Info | 方案书 §2 方向 A/C、候选件 a 表 | 「enforcement-proxy 可直接复用」措辞与「不得写成已验证」边界有轻微张力（收尾声明已兜底为设计评估） | 改为「设计层面可直接复用（未在 A/B 下实测）」 |
| 5 | Info | 方案书 F3/F6 | F3 的 :304/:309/:326 与磁盘 :301/:308/:325 各差 ≤3 行；F6 `observeDomain`(:775) 定义实为 :768；均同区同语义，属 P112 报告行号轻微漂移 | 在 F3/F6 加「±N 行漂移（同区）」注记即可 |

## 3 口径判断

⑥ 可跳过：**可行**——本片只落 `tmp/` 临时件与台账文案，不含 `.go`/`.json`/schema/脚本语义，不涉状态机/门禁判据/证据模型/角色授权语义（最终确认权在 ⑦）。

## 4 结论

方案书、候选件、台账三处与用户裁定语义一致、锚点绝大多数可定位、校准处理恰当；仅需修正 `runtime_agent.go:1488` 注入面锚（Medium）及 2 条 Low/Info 措辞后即可交 ⑦。
