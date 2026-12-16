# freedom-list（P126 S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL 执行自由度清单）

> 依据：准则 §1.7 执行自由度与升级边界。本清单在步骤 0 落盘（`tmp/` 内，⑧c 前只增不删），逐条标注是否 in-bounds。

| 编号 | 自由度 | 使用方式 | 是否 in-bounds |
|---|---|---|---|
| F-1 | 步骤 0 三件落盘物的写法 | 沿用 P124/P125 先例（00-briefing / input-list / freedom-list），落在 `tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/`；00-briefing 逐字落原起跑消息 | in-bounds（§13.1 步骤 0） |
| F-2 | 台账 P126 段的字段粒度 | 沿用 P125 段全字段（标识 / 状态 / 类型规模风险 / 目标 / 授权四要素 / 停点 1 / 步骤与产出 / 文档同步 / 编码纪律 / 执行要点 / 额度口径披露 / 起跑条件）+ 完成记录由 ⑧b 回填 | in-bounds（台账既有形态） |
| F-3 | 机械性文件编写手段 | 编码 / 行尾归一（BOM+LF）、锚点断言与台账模板回写用原子化机械脚本完成，脚本置 `tmp/` 并在 ⑧c 前清除 | in-bounds（机械变换按工具处理） |
| F-4 | ① 双案方案书的呈现粒度 | ①-主（V4 Pro）与 ①-对照（K3.1 Pro）各 1 读、独立产出、互不见对方输出；覆盖三缺口修订形状、域版本与守恒、波及面、环境、试点与模型，并对停点 1 五项候选给推荐 + 风险标注，不自行裁定 | in-bounds（§1.7.5 停点 1 真实停点；待用户裁定） |
| F-5 | 契约修订面与采用案 | 修订面 + 双案采用裁定待停点 1 用户裁定；主控只给差异点清单 + 推荐 + 风险标注 | 待停点 1 裁定（候选 a） |
| F-6 | 双语等价与守恒计划 | CN/EN 逐句等价；四槽域 :2 / 身份域 :1 恒等句、跨版本摘要不等式、fail-closed 句逐字守恒；G6-4/G4b 规避 | 待停点 1 裁定（候选 b） |
| F-7 | 波及面与文档同步 | 报告对 + 证据包 + 台账 + DEV_PLAN + 准则 §12.4（OB-162 + ① 例外块）+ ADR_REGISTER（按裁定）+ schemas/fixtures（按裁定，预计 schemas 零）+ cjk-newwords（按需） | 待停点 1 裁定（候选 c） |
| F-8 | 临时件与 Git 纪律 | 临时件仅 `tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/`（⑧c 前只增不删）；不 commit / push，停于 ⑩ 报「2 commit + 2 push」授权，仅 origin SSH、绝不 gitee | in-bounds（§1.5.1 / 起跑消息八 / 九） |
| F-9 | 模型与审查链 | 起跑已一次性定死（主控 Flash Max、① 双案 2 读、⑤ V4 Pro 1+1、⑥ MAI ≤3、⑦ Sol 1+3 + Neon 交叉 1、盲审 1、GLM ×3、②③⑧ 实派），停点 1 只确认不升档、全程不加轮 | in-bounds（起跑消息二 / 八） |
| F-10 | 试点确认 | ADR-051 双轨① 已终结顺延序列 ⇒ 本片非试点、无顺延；候选 e 仅确认 | in-bounds（§12.1；待停点 1 确认） |
| F-11 | 探针与环境 | 探针 0（协议先行 docs-only）；Windows 本机、不开 VM / 代理、无提升腿；提升腿 UNCOVERED 引用 P124 口径不重测 | in-bounds（起跑消息三 / 六；待停点 1 确认） |
| F-12 | K3.1 Pro 临时授权 | ①-对照位 1 读；§1.7.4 五要素登记为 OB-162；不得作为先例、不入白名单；不扩展 ⑤⑥⑦；对照案输出偏离/事实错误/结构缺陷如实记录、不重派 | in-bounds（起跑消息二 / 六） |
| F-13 | 回执件逐次落盘（OB-161 连带） | 每次 runSubagent 后即时落盘六字段回执件 `{role, model, stage, startedAt, reason, retryOf}` 至 `06-dispatch-receipts/`（⑧a 归档进证据包） | in-bounds（起跑消息四） |
| F-14 | Neon 交叉 FINDINGS 逐项编号修复 | 逐项编号（N-1…N-7）修复、免复读（P124 裁定 B 先例）、独立性降低、机械核验 + 顾问复核 + ⑨ 门禁覆盖、不得作先例；用户 2026-12-17 裁定 | in-bounds（用户 2026-12-17 停止裁定；不得作先例） |
| F-15 | ⑦ r4 第 4 读的额度边界 | 1+3 额度内（非额度例外）；输入收窄 = 四项残余修复 diff + r3 原文 + 机械读数 | in-bounds（起跑锁定 1+3；额度内） |
| F-16 | r4 Medium-1 残留处置 | 用户 2026-12-17 直接裁定：不授权额度外 r5；机械修复证据归档件 + 重算 MANIFEST/SHA256SUMS + 顾问独立复核 + ⑨ 门禁覆盖；独立性降低、不得作先例 | in-bounds（用户裁定） |
