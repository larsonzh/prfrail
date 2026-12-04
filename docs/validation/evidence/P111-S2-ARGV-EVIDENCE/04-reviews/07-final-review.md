# P111 ⑦ 终审归档（`independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 主读；`Gemini 4 Neon (copilot)` Extra High 交叉已按深度档列入额度口径）

> 主控按序转录（摘要级，保留结论行、编号、等级与位置；非逐字全文）。

## 第 1 读（终审）· `FINAL REVIEW: FINDINGS` · 6 项 Medium

| 编号 | 等级 | 位置 | 现象 |
|---|---|---|---|
| F-01 | Medium | `internal/console/cli.go:313` | Go `flag` 包在拒绝值时会自行输出 `invalid value %q for flag …`，把原始 token 写入输出面 |
| F-02 | Medium | `agent_runner_pinned_cli.go:964/970` | 版本预检失败回显 executable（`exec.LookPath` 错误）与未验证版本 stdout |
| F-03 | Medium | `agent_runner_launch_receipt.go:33` | 非法 UTF-8 经 `json.Marshal` 被改写为 `U+FFFD`，摘要不能证明原始 argv；两个不同非法单字节可得同一三元组 |
| F-04 | Medium | `agent_runner_launch_receipt.go:162/228` | 显式 JSON `null` 可冒充「旧记录缺字段」，沿全 nil 分支通过 |
| F-05 | Medium | `agent_runner_launch_receipt.go:66` | 计数可超出可精确往返范围，通过校验却读不回 |
| F-06 | Medium | `CONTRACTS.md:230` / `_EN.md:224` | 契约未固定摘要输入 `{executable,args}`、计数范围与字节单位，无法独立复算 |
| L-01 | Low | 设计附录 C / 台账 | 偏差登记与台账状态行陈旧 |

## 第 2 读（原位复审）· `RE-REVIEW: FINDINGS` · 4 项 Medium

- F-01 **CLOSED**（FlagSet 输出面脱敏，原值与 `%q` 转义形式替换为 `<redacted>`）。
- F-02 **CLOSED**（预检错误只报稳定分类，不回显路径与 stdout）。
- F-03 **CLOSED**（摘要入口拒绝非法 UTF-8，错误文本固定）。
- F-04 **STILL OPEN**：raw null 检查按精确键名匹配，Go 结构体解码大小写不敏感 ⇒ `"RequestArgvDigest": null` 绕过。
- F-05 **CLOSED**（计数上限 `1<<53-1`，派生与校验双侧拒绝越界）。
- F-06 **STILL OPEN**：契约未写死 `2^53-1`。
- 新发现 **N-01（Medium）**：脱敏替换作用于整块诊断，被拒值为单空格时会破坏文本与其它 flag 帮助。
- 新发现 **N-02（Medium）**：`checkPinnedVersion` 把所有 `RunManaged` 错误归为「无法解析或启动」。

## 第 3 读（原位复审）· `RE-REVIEW: FINDINGS` · 2 项 Medium

- F-04 **CLOSED**（递归 null 扫描……**注**：本轮仅覆盖内层六字段）。
- F-06 **CLOSED**（契约写明 `0` 至 `2^53-1`）。
- N-01 **CLOSED**（只替换 `%q` 引号形态；单空格值不再破坏文本）。
- N-02 **STILL OPEN**：`Started` 语义与「已启动」不等价。
- F-04 残留（Medium）：外层键大小写变体（`"Receipt"`）使 null 扫描整体跳过。

## 第 4 读（原位复审）· `RE-REVIEW: FINDINGS` · 2 项 Medium

- F-04 **CLOSED**（文档级递归扫描，覆盖外层大小写变体、两层嵌套、数组元素）。
- N-02 **STILL OPEN**：Linux `cmd.Start()` 成功后身份读取失败并清理成功时，`RunManaged` 早退返回 `Started=false` + `ErrSpawnOwnership`，分类仍误报。
- 新发现 **N-03（Medium）**：正式 spawn 失败时 `guard.StartManaged` 的错误（Windows `LookPath` / Linux `cmd.Start`）可携带 `argv[0]`，被 launcher 原样返回并写入运行日志。
- 结论：⑦ 额度 1+3 用尽 ⇒ 停下升级用户裁决。

## 第 5 读（用户 2026-12-04 裁定的单点收窄读）· `RE-REVIEW: PASS`

- **N-03 CLOSED**：新增 `redactedLaunchFailure`（`Error()` 固定句 `the pinned executable could not be started`、无插值；`Unwrap()` 返回原错误 ⇒ `errors.Is/As` 不变）；spawn 失败分支改返回该包装，清理动作顺序未变；同文件无 `StartManaged` 原始错误文本的返回旁路。
- **N-02 CLOSED**：版本预检失败统一为中性句 `the version precheck did not complete`，不再宣称「未启动」或「已启动」任一事实；`errors.Is(err, ErrAgentRunnerLaunchVersion)` 保留。
- 收窄面 Medium+ = **否**；未改文件、未执行 Git 写操作、未跑付费探针。
