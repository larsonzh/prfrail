# P107 架构设计方案书（① 方案书 · 含契约覆盖核查）

- 切片：`OB59-A-REPORT-INJECTION`（P107）· 分级 `[PILOT]` · 规模 M · 类型 = 行为变更实现片。
- 方案书版本：r1（2026-12-02）。落地依据 = 用户 2026-12-02 起跑消息 + 停点 1 预裁定五项 + P106 报告 §4 的 A 方向。
- 结论先行：写入点落在 `internal/adapters/agent_runner_run.go` 的 `AgentRunnerPinnedCLIRun.Run` 编排内；**契约覆盖核查判定为「不须动 CONTRACTS」**；消费侧与 harness 四读者零改动。

## 1. 目标与边界

- 目标：在 Run 编排内、启动成功且进程身份已知之后、等待与证据采集之前，恒定写子进程 pid 报告（不派生子进程时写 0 字节空报告）。
- 语义对齐 A6：恒定写；无子进程写空文件；写失败或写前中断 ⇒ 报告缺失 ⇒ 证据缺口 ⇒ fail-closed `uncertain`；空文件与缺失不得互推。
- 边界：只改 Run 编排的写入点与配套测试；不改消费侧四读者（`agent_runner_run.go` 读侧、`agent_runner_evidence.go`、`tools/b4-e2e/ports.go`、`agent_runner_postflight.go`、`runmap.go`）；不改 CONTRACTS / schemas / fixtures / 门禁 / CI。

## 2. 契约覆盖核查（对 `docs/CONTRACTS.md` 第 263 条所在 A6 段）

### 2.1 被核对的原句（摘录）

- 文件名句：「文件名是当前 pinned stub 的约定，不是 wire 契约；接入真实 CLI 候选时必须重新评估文件名，恒定写与空文件语义不变」。
- 写入口径句：「在执行到写入点时，无子进程写空文件（0 字节），有子进程写子 pid 列表（一行一个十进制 pid 的纯文本）；若在写入前遭遇外部中断或写入失败，报告可缺失且必须按证据缺口 fail-closed（`uncertain`）处理」。
- 消费三态句：「文件不存在即证据缺口；文件存在且为空即确实无子进程；文件存在且非空即按内容解析子 pid 列表；不得以『文件不存在』与『文件为空』互推」。

### 2.2 逐项判定

| 契约要素 | 本片改动是否改变该要素 | 判定依据 |
|---|---|---|
| 文件名 | 否 | 仍写 `stub-child.pid`；「必须重新评估文件名」的义务在本片执行，结论 = 维持现名（P106 已把该名定为 stub 约定而非 wire 契约） |
| 恒定写 | 否 | Run 编排每次启动成功后都执行一次写入尝试；已存在时不覆盖（保护候选 CLI 自写的非空列表） |
| 无子进程写 0 字节 | 否 | 无 prfrail 直接派生的额外子进程时写 0 字节空文件 |
| 写入失败留缺失 | 否 | 写失败不伪造文件、不中止采集；缺失由既有读取路径判为证据缺口 |
| 消费三态与互推禁令 | 否 | 四个读取侧零改动 |
| 写入方身份 | 是（由 CLI 换手为 prfrail Run 编排） | A6 只规定「执行到写入点时」的写入语义，未把写入方固定为 CLI；文件句明确其为 stub 约定 |

### 2.3 结论

- **判定：不须动 CONTRACTS。** A6 的规范性内容（文件名非 wire 契约、恒定写、0 字节语义、失败即缺失、三态不互推）全部保持不变；写入方换手落在「写入点」措辞内，且文件名重新评估义务已在本片执行并给出「维持现名」的结论。
- 因此停止条件 ①（契约覆盖核查判定须动 CONTRACTS）不命中，按预裁定 b 继续。
- 残余（**预裁定 b 已接受的已知限制，非新增 Medium+ 风险**）：注入面只覆盖 prfrail 直接派生的进程面；真实 CLI 若自行派生下级进程且不写报告，空报告会掩盖该下级进程。该限制正是 P106 推荐 C 为 S2 落点、A 为交接方案的理由；S2 接入真实 CLI 时必须重评，本片不扩大范围。

## 3. 写入点设计

### 3.1 位置与顺序

1. 前置校验与 pre-run manifest 捕获（不变）。
2. `StartAgentRunnerProcess` 成功，得到 `launchResult`（进程身份已知）。
3. `RunEvidenceDir` 取得证据目录。
4. **恒定写**：创建 0 字节 `stub-child.pid`；文件已存在则不改写。
5. `WaitAgentRunnerProcess`（不变）→ 分类 / 停机 / 采集（不变）。

### 3.2 写入实现

- helper：`writeEmptyAgentRunnerChildPIDReport(evidenceDir string) error`。
- 打开方式：`os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)`；`os.ErrExist` 视为成功（候选已写自己的报告）。
- 失败处理：不中止 Run；文件保持缺失，由既有 `collectAgentRunnerPidReports` 记为证据缺口，终局映射为 `uncertain`。
- 可测性：`AgentRunnerPinnedCLIRun` 增加未导出字段 `writeChildReport func(string) error`；为 nil 时取 helper。与既有 `Clock` 注入同构，公开 API 不变。

### 3.3 跨包共享契约（OB-60 第 6 项）

| 共享项 | 权威侧 | 核验方式 |
|---|---|---|
| 报告文件名 `stub-child.pid` | `agent_runner_evidence.go` 常量 `agentRunnerChildPIDReportFileName` | 写入点与读取侧共用同一常量 |
| 三态语义 | `CONTRACTS.md` A6 段 | 既有 `TestAgentRunnerChildPIDReportThreeStates` 回归 |
| 第六枚事实口径 | `AgentRunnerPidReportsDigest` | 既有 `TestAgentRunnerPidReportsDigestFollowsTheContractCaliber` 回归 |

### 3.4 失败路径枚举（OB-60 第 7 项）

| 失败操作 | 负责方 | 后果 | 如何证明 |
|---|---|---|---|
| 创建空报告失败 | Run 编排（记录缺失） | 报告缺失 ⇒ 树验证 false ⇒ 终局 `uncertain`，无冻结事实 | A-neg1：注入写失败，断言终局与树状态 |
| 写前中断（启动后立刻取消） | 调用方上下文 | 报告可能缺失 ⇒ 同上 | 与 A-neg1 同路径（缺失 ⇒ fail-closed） |
| 候选 CLI 自行写非空列表 | 候选 CLI（后写覆盖） | 以候选列表为准，树验证按列表检查 | 既有 `spawn` / `spawn-exit` 用例回归 |
| 证据目录不可写 | Run 编排 | 同创建失败 | 同上 |

## 4. 断言矩阵（TDD 红绿）

| 断言 | 场景 | 现码预期 | 实施后预期 |
|---|---|---|---|
| A-pos | 候选不写子报告、其余工件完整 | 报告缺失 ⇒ `uncertain`、无冻结事实（红） | 报告存在且 0 字节、树状态 `stopped`、`completed` 且带冻结事实（绿） |
| A-neg1 | 写函数注入失败 | 不适用（无写入点） | 报告缺失 ⇒ 树验证 false ⇒ 终局 `uncertain`、无冻结事实 |
| A-neg2 | 空文件 vs 缺失 | 既有三态用例已绿 | 注入产物仍是「存在且为空 ⇒ 无子进程」；删除后回到缺失 ⇒ 树验证 false；不互推 |

## 5. 测试与验证计划

- 定向：`go test ./internal/adapters -run 'AgentRunner' -count=1`。
- 全量：`go build ./...`、`go vet ./...`、`go test ./...`。
- 机械：`gofmt -l` 无输出；门禁 tree / index / ci 三作用域；`SELFTEST` 820/820 不变。
- VM：Ubuntu 10.0.0.199 上跑同三条 base 与定向 asserts 的 Linux 腿；读数只作 CI 前自查。

## 6. 文档与登记

- 报告对 `docs/validation/ob59-a-report-injection{,_EN}.md`；证据包本目录；台账 P107 段；准则 v1.92（头部 + §0.3 + OB-59 处置注记）。
- 预裁定 c 的「含实施提交号」在 ⑩ 停点（不提交）下无法取得；按 §11.2「完成行只写提交时已知事实」，提交号留待授权提交后的回填，报告如实登记该时点差异。
