# freedom-list（P141 S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING 执行自由度清单）

> 依据：准则 §1.7 执行自由度与升级边界。本清单在步骤 0 落盘（随证据包留痕，⑧c 不清除证据包），逐条标注是否 in-bounds。

| 编号 | 自由度 | 使用方式 | 是否 in-bounds |
|---|---|---|---|
| F-1 | 步骤 0 三件落盘物的写法 | 沿用 P140 先例（00-briefing / input-list / freedom-list），落在证据包根；00-briefing 逐字落原起跑消息；另落 `00-step0/` 基线读数 | in-bounds（§13.1） |
| F-2 | 台账 P141 段的字段粒度 | 沿用 P140 段全字段（标识 / 状态 / 类型规模风险 / 目标 / 授权四要素 / 停点 1 / 步骤与产出 / 文档同步 / 编码纪律 / 执行要点 / 额度口径披露 / 起跑条件 / 分级 / 探针额度 / 执行自由度清单落盘路径 / R/D 基线 / 临时件落点声明）+ 起跑登记；完成记录由 ⑧b 回填 | in-bounds（台账既有形态） |
| F-3 | 机械性文件编写手段 | 编码 / 行尾归一（BOM+LF）、锚点断言与台账模板回写用原子化机械脚本完成，脚本置 `tmp/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/` 并在 ⑧c 前清除 | in-bounds（机械变换按工具处理） |
| F-4 | ① 实现方案书的呈现粒度 | ① 单案（`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`，1+1 单案不双打）覆盖枚举拆分形态选型、门控重映射表（四发布点 + publisher 三门 + 结算不变式）、证据条目形态、行为守恒论证与钉住测试矩阵、耦合契约修订形态选型（单片内协议先行 / 拆片）、修订草案全文 CN/EN 与独立评审计划；停点 1 五项候选只给推荐 + 风险标注，不自行裁定 | in-bounds（§1.7.5 停点 1 真实停点；待用户裁定） |
| F-5 | 枚举拆分形态与门控映射裁决 | 枚举拆五值 / resolver 子粒度键与门控重映射由停点 1 用户裁定；主控只给选型对照 + 推荐 + 风险标注 | 待停点 1 裁定（候选 a） |
| F-6 | 耦合契约修订形态 | 单片内协议先行 / 拆片由停点 1 用户裁定；修订面仅 CONTRACTS{,_EN}.md 相关既有句的最小扩展，P140 五名闭集句与 R2 兜底句逐字不动 | 待停点 1 裁定（候选 a / b） |
| F-7 | 双语等价与守恒计划 | CONTRACTS CN/EN 逐句等价；G3(a.1) 镜像；G6-4/G4b 规避；P140 五名闭集句与 R2 兜底句逐字不动 | 待停点 1 裁定（候选 b） |
| F-8 | 波及面与文档同步 | 报告对 + 证据包 + 台账 + DEV_PLAN + ADR-067（必登记）+ CONTRACTS 修订 + `internal/adapters/**` 接线 + cjk-newwords（按需） | 待停点 1 裁定（候选 c） |
| F-9 | 临时件与 Git 纪律 | 临时件仅 `tmp/P141-S2-LT-DURABILITY-CLASS-GRANULARITY-WIRING/`（⑧c 前只增不删）；不 commit / push，停于 ⑩ 报「N commit + N push」授权，仅 origin SSH、绝不 gitee | in-bounds（§1.5.1 / 起跑消息八 / 九） |
| F-10 | 模型与审查链 | 起跑已一次性定死（主控 Flash Max、① V4 Pro 1+1、② Flash 必派、③ Flash 必派 ≥1、⑤ V4 Pro 1+1、⑥ MAI ≤3 必做、盲审必抽 1、⑦ Sol Max 深度档高风险 1+4 + Neon Extra High 交叉 1 同环、⑧ 实派、GLM ×3 实派），停点 1 只确认不升档、全程不加轮 | in-bounds（起跑消息二 / 八） |
| F-11 | ② 整改角色临时升级条款 | 仅当 ⑦ 复审额度用尽且残余问题缺口较大且裁定需派 ② 时，② 整改角色可由 Flash 临时升 `DeepSeek V4 Pro (deepseek)`；下不为例、须 ADR-067 登记（比照 ADR-061 / ADR-063 / ADR-064 / ADR-065 / ADR-066）、回执如实标注、不得作先例；其余角色与档位不变 | in-bounds（起跑消息二预授权） |
| F-12 | 探针与环境 | 探针 0；Windows 本机、不开 VM / 代理；`GOOS=linux go vet` 对向覆盖编译面、CI ubuntu 腿（含 Race 腿）补真实测试；提升腿由用户执行、本片不代执行 | in-bounds（起跑消息三 / 四 / 八） |
| F-13 | 回执件逐次落盘（OB-161 连带） | 每次 runSubagent 后即时落盘六字段回执件 `{role, model, stage, startedAt, reason, retryOf}` 至 `06-dispatch-receipts/` | in-bounds（起跑消息四） |
| F-14 | 协议先行子门（若停点 1 裁定单片内协议先行） | 契约修订先落盘并冻结 SHA256/差异快照，经 ③ 契约事实核对 + ⑤/⑥ 独立评审通过后再启动接线实现；契约文件在接线阶段保持字节不变，⑨ 复核 | 待停点 1 裁定（候选 a） |
| F-15 | 遗留 rig 测试文件的兼容处理 | 通过兼容层（旧字段名保留为 intent 字段 + 旧聚合访问器为双门 AND）保持 `agent_runner_native_p136_windows_test.go` / `agent_runner_native_p139_windows_test.go` 零改动且可按其标签编译；生产门只用粒度访问器 | 待停点 1 裁定（候选 a，方案书列明） |
