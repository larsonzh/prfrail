# freedom-list（P123 S2-ASSEMBLY-IDENTITY-WIRING 执行自由度清单）

> 依据：准则 §1.7 执行自由度与升级边界。本清单在步骤 0 落盘（`tmp/` 内，⑧c 前只增不删），逐条标注是否 in-bounds。

| 编号 | 自由度 | 使用方式 | 是否 in-bounds |
|---|---|---|---|
| F-1 | 步骤 0 三件落盘物的写法 | 沿用 P121 / P122 先例（00-briefing / input-list / freedom-list），落在 `tmp/P123-S2-ASSEMBLY-IDENTITY-WIRING/`；00-briefing 逐字落原起跑消息 | in-bounds（§13.1 步骤 0） |
| F-2 | 台账 P123 段的字段粒度 | 沿用 P122 段全字段（标识 / 状态 / 类型规模风险 / 目标 / 授权四要素 / 停点 1 / 步骤与产出 / 文档同步 / 编码纪律 / 执行要点 / 额度口径披露 / 起跑条件）+ 完成记录由 ⑧b 回填 | in-bounds（台账既有形态） |
| F-3 | 机制性文件编写的实现手段 | 编码 / 行尾归一（BOM+LF）、锚点断言与台账模板回写用原子化机械脚本完成，脚本置 `tmp/` 并在 ⑧c 前清除 | in-bounds（议题 2 口径：机械变换按工具处理） |
| F-4 | ① 接线方案书的呈现粒度 | 覆盖注入面设计（身份配置入口与向下传递路径）/ 测试面 / 波及面（`internal/**` 文件闭集）/ 风险，并对停点 1 五项候选给推荐 + 风险标注，不自行裁定 | in-bounds（§1.7.5 停点 1 真实停点；待用户裁定） |
| F-5 | 接线设计形态选择 | `AgentRunnerProcessConfig` 身份字段与 `agent_runner_pinned_cli.go:294` 字面量传 `Identity` 的具体嫁接路径（含是否触及 `chain.AgentRunnerLaunchRequest` / `AgentRunnerPinnedCLIConfig` / `FrozenSpawn` / 版本预检）在 ① 方案书对比并给推荐，采纳权在用户（停点 1 候选 a） | 待停点 1 裁定 |
| F-6 | 测试面与提升腿承接 | A1 dedicated / B1 restricted 复用 P115 件 + 装配单测 + guard 双平台 + `GOOS=linux` 编译面；A1 提升腿由用户一次执行回传（P115 先例） | 待停点 1 裁定（候选 b / d） |
| F-7 | 波及面与边界 | 零契约、零 schema、零准则（v1.96 不动）、零门表、零 S-G 断言改写；不改 guard 派生 / 观测 / 拒绝语义；不宣称 S-G8 解锁；探针 0；不开 Ubuntu VM、不开网络代理 | in-bounds（起跑消息六 / 七 / 八） |
| F-8 | 临时件与 Git 纪律 | 临时件仅 `tmp/P123-S2-ASSEMBLY-IDENTITY-WIRING/`（⑧c 前只增不删）；不 commit / push，停于 ⑩ 报「2 commit + 2 push」授权，仅 origin SSH、绝不 gitee | in-bounds（§1.5.1 / 起跑消息八 / 九） |
| F-9 | 模型与审查链 | 起跑已一次性定死（主控 Flash Max、①⑤ V4 Pro、⑥ MAI ≤3、⑦ Sol 1+3 + Neon 交叉 1、盲审 1、GLM ×3、③ 实派、⑧ 实派），停点 1 只确认不升档、全程不加轮 | in-bounds（起跑消息二 / 八） |
| F-10 | 试点确认 | ADR-051 双轨① 已终结顺延序列 ⇒ 本片非试点、无顺延；候选 e 仅确认 | in-bounds（§12.1；待停点 1 确认） |

## 实施期自由度与过程登记（⑧b 定稿）

| 编号 | 自由度 | 使用方式 | 是否 in-bounds |
|---|---|---|---|
| F-11 | T-C3 可选实现 | 按停点 1 裁定 b 由实现轮按可行性定；本机 Windows durability 未证明，经 ExecuteAgentRunnerRun 注入 appcontainer 只会在 RecordRequest 拒绝、无法判别身份接线，决定不实现并如实登记 | in-bounds（裁定 b） |
| F-12 | ③ 测试补漏 | 测试工程师在批准的新测试文件内增补 TestP123IdentityReachesBoundTaskProcessThroughAssembly，覆盖 agentRunnerBindTasks 真实绑定缝；未改生产或既有测试 | in-bounds（同一测试文件内补齐，经 ⑤/⑥/盲审/⑦ 复核） |
| F-13 | ⑦ r1 整改 | 按 ⑦ r1 两项 Medium 整改 T-L1/T-L2（等待管道/句柄与判别链），由 prfrail-tester 修改测试件并经 ⑦ r2 关闭 | in-bounds（§5.3 整改重跑） |
| F-14 | 提升腿命令包 | run-a1-elevated.ps1 落 tmp/ 由用户提升 PowerShell 执行一次，输出证据化归档；未新增 dedicated 装配级测试 | in-bounds（裁定 d） |
