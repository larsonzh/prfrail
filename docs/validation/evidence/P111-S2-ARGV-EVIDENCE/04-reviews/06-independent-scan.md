# P111 ⑥ 独立扫描归档（`independent-reviewer` + `MAI Code 2 Flash (copilot)`，盲扫）

> 主控按序转录（摘要级，保留结论行、编号、等级与位置；非逐字全文）。

## 第 1 轮 · `INDEPENDENT SCAN: FINDINGS`

| 编号 | 等级 | 位置 | 现象 |
|---|---|---|---|
| 1 | **High** | `agent_runner_replay_dispatcher.go:204` / `agent_runner_pinned_cli.go:230` | `launch.Args` 为空时 dispatcher 以空 argv 生成 request 摘要，launcher 回落 `config.RunArgs` 实际启动 ⇒ 摘要与事实不符 |
| 2 | **Medium** | `agent_runner_run_args.go:156/275` | 非法 flag 值 / flag 状 prompt 被插入错误文本（明文入 CLI 错误） |
| 3 | **Medium** | `agent_runner_launch_receipt.go:50/100` | digest 存在即合法 ⇒ 删计数可伪装空 argv；建议以字段存在性（presence）区分缺失与零值 |
| 4 | **Medium** | 三个测试文件 | 计数篡改只改字段不重算 hash；缺「删计数后重算」；dispatcher 与 pinned 回落未集成 |

## 第 2 轮（原位重跑）· `INDEPENDENT SCAN: FINDINGS`

- #1 **CLOSED**：契约加「仅当请求显式携带 argv 时记录」；dispatcher 仅在 `len(Process.Args)>0` 时填 `requestArgv*`。
- #2 **CLOSED**：`run_args` 错误文本去值化（flag 名 + token 索引 + 稳定分类），哨兵用例覆盖五个位置。
- #3 **CLOSED**：六字段改为指针 presence；全缺合法 / 部分缺失必拒 / 全在齐整；旧形字节一致。
- #4 **STILL OPEN**：缺「删字段 + 重算 recordHash」用例。
- 新发现 **NEW-1（Medium）**：`AgentRunnerLaunchResult` 为普通值，dispatcher 以「digest 是否为空」推断 presence ⇒ 部分回报被静默丢弃。

## 第 3 轮（原位重跑）· `INDEPENDENT SCAN: PASS`

- #4 **CLOSED**：新增「删字段 + 独立重算 recordHash」六子用例，正控证明拒绝由缺字段造成。
- NEW-1 **CLOSED**：`AgentRunnerLaunchResult` 三字段改指针，dispatcher 按 presence 逐字段复制、不别名；部分回报走 `ErrAgentRunnerLaunchIdentityUnproven` + 回收路径且不写 identity。
- 前六项现状（明文泄漏 / 摘要与事实一致 / 存在性校验 / 旧记录兼容 / R-C 与 wire 隔离 / 契约等价）仍成立。
- 结论：**本轮不存在 Medium+**；⑥ 额度 ≤3 用尽。
