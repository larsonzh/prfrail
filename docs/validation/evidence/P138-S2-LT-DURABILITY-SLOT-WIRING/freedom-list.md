# freedom-list（P138 S2-LT-DURABILITY-SLOT-WIRING 执行自由度清单）

> 依据：准则 §1.7 执行自由度与升级边界。本清单在步骤 0 落盘，逐条标注是否 in-bounds。

| 编号 | 自由度 | 使用方式 | 是否 in-bounds |
|---|---|---|---|
| F-1 | 步骤 0 三件落盘物的写法 | 沿用 P137 先例（00-briefing / input-list / freedom-list），落在 `docs/validation/evidence/P138-S2-LT-DURABILITY-SLOT-WIRING/`；00-briefing 逐字落原起跑消息 | in-bounds（§13.1 步骤 0） |
| F-2 | 台账 P138 段的字段粒度 | 沿用 P137 段全字段（标识 / 状态 / 类型规模风险 / 目标 / 授权四要素 / 停点 1 / 步骤与产出 / 文档同步 / 编码纪律 / 执行要点 / 额度口径披露 / 起跑条件 / 分级 / 探针额度 / 执行自由度清单落盘路径 / R/D 基线 / 临时件落点声明）+ 完成记录由 ⑧b 回填 | in-bounds（台账既有形态） |
| F-3 | 机械性文件编写手段 | 编码 / 行尾归一（BOM+LF）、锚点断言与台账模板回写用原子化机械脚本完成，脚本置 `tmp/P138-S2-LT-DURABILITY-SLOT-WIRING/` 并在 ⑧c 前清除 | in-bounds（机械变换按工具处理） |
| F-4 | ① 实现方案书的呈现粒度 | ① 单案（`deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 读）覆盖接线点映射、预建全集扩展形态（F-4）、读取分派点、行为守恒论证与钉住测试矩阵、F-3 / F-7 落地口径；停点 1 五项候选只给推荐 + 风险标注，不自行裁定 | in-bounds（§1.7.5 停点 1 真实停点；待用户裁定） |
| F-5 | 接线方案与字段形态 | 槽发布函数族扩展、预建全集与 `prebuild-set.jsonl` 字段形态、读取分派方案待停点 1 用户裁定；主控只给方案对照 + 推荐 + 风险标注 | 待停点 1 裁定（候选 a） |
| F-6 | 双语守恒计划 | 报告对 CN/EN 逐句等价；G3(a.1) 镜像；G6-4/G4b 规避；既有行为 / 判定值 / 拒绝串逐字守恒 | 待停点 1 裁定（候选 b） |
| F-7 | 波及面与文档同步 | 报告对 + 证据包 + 台账 + DEV_PLAN + ADR-065（按需：② 升级条款触发时比照登记）+ cjk-newwords（按需）；零 CONTRACTS 改动声明 | 待停点 1 裁定（候选 c） |
| F-8 | 临时件与 Git 纪律 | 临时件仅 `tmp/P138-S2-LT-DURABILITY-SLOT-WIRING/`（⑧c 前只增不删）；不 commit / push，停于 ⑩ 报「N commit + N push」授权，仅 origin SSH、绝不 gitee | in-bounds（§1.5.1 / 起跑消息八 / 九） |
| F-9 | 模型与审查链 | 起跑已一次性定死（主控 Flash Max、① V4 Pro 1+1、② Flash 必派、③ Flash ≥1、⑤ V4 Pro 1+1、⑥ MAI ≤3 必做、盲审 1、⑦ Sol Max 深度档高风险 1+4 + Neon 交叉 1、⑧ 实派、GLM ×3），停点 1 只确认不升档、全程不加轮（② 升级条款为唯一例外且须 ADR 登记） | in-bounds（起跑消息二 / 八） |
| F-10 | ② 实现必派 | ② = `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 必派；槽实现仅在 c6slot 构建面启用 | in-bounds（起跑消息二 / 六） |
| F-11 | ② 整改角色临时升级条款 | 仅当 ⑦ 复审额度用尽且残余问题缺口较大时，② 整改角色可由 Flash 临时升 `DeepSeek V4 Pro (deepseek)`；下不为例、须 ADR 登记（比照 ADR-061 / ADR-063 / ADR-064）、回执如实标注、不得作先例；其余角色与档位不变 | in-bounds（起跑消息二预授权） |
| F-12 | 探针与环境 | 探针 0；Windows 本机、不开 VM / 代理（`GOOS=linux go vet` 对向覆盖编译面）；提升腿由用户本人执行（P135 先例），本片不代执行 | in-bounds（起跑消息三 / 四） |
| F-13 | 回执件逐次落盘（OB-161 连带） | 每次 runSubagent 后即时落盘六字段回执件 `{role, model, stage, startedAt, reason, retryOf}` 至 `06-dispatch-receipts/`（⑧a 归档进证据包） | in-bounds（起跑消息四） |
| F-14 | 行为守恒为硬验收 | 本片只接槽、不加证据、不改判定值；默认构建逐字节不变、c6slot 构建 L/T 仍恒 unproven、`RecordLaunchReceipt` fail-closed 拒绝串逐字不变；任何判定值改变 = 越界停报 | in-bounds（起跑消息六） |
