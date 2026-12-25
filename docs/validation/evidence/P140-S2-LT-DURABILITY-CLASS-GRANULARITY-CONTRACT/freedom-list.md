# freedom-list（P140 S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT 执行自由度清单）

> 依据：准则 §1.7 执行自由度与升级边界。本清单在步骤 0 落盘（`tmp/` 内，⑧c 前只增不删），逐条标注是否 in-bounds。

| 编号 | 自由度 | 使用方式 | 是否 in-bounds |
|---|---|---|---|
| F-1 | 步骤 0 三件落盘物的写法 | 沿用 P137 先例（00-briefing / input-list / freedom-list），落在证据包根；00-briefing 逐字落原起跑消息；另落 `00-step0/` 基线读数 | in-bounds（§13.1 步骤 0） |
| F-2 | 台账 P140 段的字段粒度 | 沿用 P137 段全字段（标识 / 状态 / 类型规模风险 / 目标 / 授权四要素 / 停点 1 / 步骤与产出 / 文档同步 / 编码纪律 / 执行要点 / 额度口径披露 / 起跑条件 / 分级 / 探针额度 / 执行自由度清单落盘路径 / R/D 基线 / 临时件落点声明）+ 起跑登记 + P141 候选登记；完成记录由 ⑧b 回填 | in-bounds（台账既有形态） |
| F-3 | 机械性文件编写手段 | 编码 / 行尾归一（BOM+LF）、锚点断言与台账模板回写用原子化机械脚本完成，脚本置 `tmp/` 并在 ⑧c 前清除 | in-bounds（机械变换按工具处理） |
| F-4 | ① 修订方案书的呈现粒度 | ① 单案（`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`，1+1 单案不双打）覆盖粒度/作用句选型（粒度拆分 / intent-only 作用句 / 其它）、允许集表形态（附件 C 扩展 / 新附件 / 不改）、三要件映射、独立评审计划与修订草案全文；停点 1 五项候选只给推荐 + 风险标注，不自行裁定 | in-bounds（§1.7.5 停点 1 真实停点；待用户裁定） |
| F-5 | 粒度/作用句裁决与契约修订面 | 机制裁决、允许集表形态与修订草案采用案待停点 1 用户裁定；主控只给选型对照 + 推荐 + 风险标注 | 待停点 1 裁定（候选 a） |
| F-6 | 双语等价与守恒计划 | CONTRACTS CN/EN 逐句等价；G3(a.1) 镜像；G6-4/G4b 规避；P139 结论既有句与守恒句逐字不动 | 待停点 1 裁定（候选 b） |
| F-7 | 波及面与文档同步 | 报告对 + 证据包 + 台账 + DEV_PLAN + ADR-066（按需）+ CONTRACTS 修订 + schemas/fixtures 按裁定（预计零）+ cjk-newwords（按需） | 待停点 1 裁定（候选 c） |
| F-8 | 临时件与 Git 纪律 | 临时件仅 `tmp/P140-S2-LT-DURABILITY-CLASS-GRANULARITY-CONTRACT/`（⑧c 前只增不删）；不 commit / push，停于 ⑩ 报「N commit + N push」授权，仅 origin SSH、绝不 gitee | in-bounds（§1.5.1 / 起跑消息八 / 九） |
| F-9 | 模型与审查链 | 起跑已一次性定死（主控 Flash Max、① V4 Pro 1+1、② 默认不派、③ Flash 必派 ≥1、⑤ V4 Pro 1+1、⑥ MAI ≤3 必做、盲审必抽 1、⑦ Sol Max 深度档 M 档 1+2 + Neon 交叉 1、⑧ 实派、GLM ×3），停点 1 只确认不升档、全程不加轮 | in-bounds（起跑消息二 / 八） |
| F-10 | ② 默认不派 | docs-only 先例 P137：修订执行由主控承担、⑧ 把关；② 仅在停点 1 裁定要求时派 | in-bounds（起跑消息〇 / 二） |
| F-11 | ② 整改角色临时升级条款 | 仅当 ⑦ 复审额度用尽且残余问题缺口较大时（如裁定需派 ②），② 可由 Flash 临时升 `DeepSeek V4 Pro (deepseek)`；下不为例、须 ADR-066 登记（比照 ADR-061 / ADR-063 / ADR-064 / ADR-065）、回执如实标注、不得作先例；其余角色与档位不变 | in-bounds（起跑消息二预授权） |
| F-12 | 探针与环境 | 探针 0（协议修订 docs-only）；Windows 本机、不开 VM / 代理；`GOOS=linux go vet` 对向覆盖编译面、CI ubuntu 腿补真实测试 | in-bounds（起跑消息三 / 四） |
| F-13 | 回执件逐次落盘（OB-161 连带） | 每次 runSubagent 后即时落盘六字段回执件 `{role, model, stage, startedAt, reason, retryOf}` 至 `06-dispatch-receipts/`（⑧a 归档进证据包） | in-bounds（起跑消息四） |
