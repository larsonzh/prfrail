# freedom-list（P136 S2-LAUNCH-TERMINAL-DURABILITY 执行自由度清单）

> 依据：准则 §1.7 执行自由度与升级边界。本清单在步骤 0 落盘（`docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/`，⑧c 前只增不删），逐条标注是否 in-bounds。

| 编号 | 自由度 | 使用方式 | 是否 in-bounds |
|---|---|---|---|
| F-1 | 步骤 0 三件落盘物的写法 | 沿用 P134 / P135 先例（00-briefing / input-list / freedom-list），落在证据包目录；00-briefing 逐字落原起跑消息 | in-bounds（§13.1 步骤 0） |
| F-2 | 台账 P136 段的字段粒度 | 沿用 P135 段全字段（标识 / 状态 / 类型规模风险 / 目标 / 授权来源四要素 / 停点 1 / 步骤与产出 / 文档同步 / 编码纪律 / 执行要点 / 额度口径披露 / 起跑条件 / 分级 / 探针额度 / 执行自由度清单落盘路径 / R/D 基线 / 临时件落点声明）+ 完成记录由 ⑧b 回填 | in-bounds（台账既有形态） |
| F-3 | 机械性文件编写手段 | 编码 / 行尾归一（BOM+LF）、锚点断言与台账模板回写用原子化机械脚本完成，脚本置 `tmp/` 并在 ⑧c 前清除 | in-bounds（机械变换按工具处理） |
| F-4 | ① 方案书的呈现粒度 | 覆盖：L/T 两矩阵规模与五条件 / 解析器接线形态 / ③ 扩展落盘判定，并对停点 1 五项候选给推荐 + 风险标注，不自行裁定 | in-bounds（§1.7.5 停点 1 真实停点；待用户裁定） |
| F-5 | 证据装置形态 | 按 A7 先例形态（前提 P + kill 矩阵 + 允许集 + 五条件）生产 launch/terminal 两类（windows × 前提 × L/T 记录类）真实耐久证据；机制 / 矩阵口径由停点 1 a 裁定 | 待停点 1 裁定（候选 a） |
| F-6 | 解析器接线 | `publicationDurabilityProductionEvidence` 仅增填 `{windows,"",L}` 与 `{windows,"",T}` 两条（严格平台 / 前提 / 记录类匹配）；不改 resolve 判定逻辑本体；默认构建恒 unproven 反外推守恒；B7 钉住测试随证据集同步扩展为 L/T/launch/terminal 全反例 | 待停点 1 裁定（候选 a） |
| F-7 | ③ 覆盖扩展落盘判定 | 机械可验 = `PublicationDurabilityFor(windows,"",Launch)==proven` 且 `Terminal==proven`，允许集可逐轮复算 + 无反例；③ 扩展 = 机械判定 proven、不自行宣称解锁 | 待停点 1 裁定（候选 a） |
| F-8 | 波及面与文档同步 | 报告对 + 证据包 + 台账 + DEV_PLAN P1.9 + ADR 按需（ADR-063）+ 解析器代码（仅证据接线面）+ cjk-newwords（按需）；零契约、零 schema、零准则（v1.99 不动）、零门表、零 fixtures（157）、零 `tools/gates/**` 判据本体 | in-bounds（起跑消息七） |
| F-9 | 临时件与 Git 纪律 | 临时件仅 `tmp/P136-S2-LAUNCH-TERMINAL-DURABILITY/`（⑧c 前只增不删）；不 commit / push，停于 ⑩ 报授权，仅 origin SSH、绝不 gitee | in-bounds（§1.5.1 / 起跑消息八 / 九） |
| F-10 | 模型与审查链 | 起跑已一次性定死（主控 Flash Max、①⑤ V4 Pro 1+1、②③⑧ Flash 实派、⑥ MAI ≤3、盲审必抽 1、⑦ Sol Max 深度档高风险 1+4 + Neon 交叉 1、GLM ×3），全程不升档、不加轮（② 升级条款为唯一例外且须 ADR 登记） | in-bounds（起跑消息二 / 八） |
| F-11 | 环境与探针 | Windows 本机；kill 矩阵本机执行（A7 / P134 先例）；不开 Ubuntu VM、不开网络代理；探针 0；提升腿由用户本人执行（P135 先例，时点由用户定；本片不代执行、不代裁） | in-bounds（起跑消息三 / 〇.5） |
| F-12 | 承接项复用 | 〇.5 复用 `tmp/P135-S2-REAL-DISPATCH-PILOT/`（gen 生成器 / inputs 7 件输入 / bin 双 exe / acl-state 基线 / baseline-store / real-tree）只读复用；不属本片临时件、⑧c 不清除；P135 试点结论维持 pending 用户腿、不写 PASS、不宣称 S-G1/S-G8 解锁 | in-bounds（〇.5） |
| F-13 | 停点 1 等待纪律 | 停点 1 必须等用户真实裁定；任何自动回复不构成裁定（P131 D-1 教训，§1.7.5 代裁禁令） | in-bounds（起跑消息〇 / 八） |
| F-14 | 停点 1 后的执行范围 | 按停点 1 裁定执行 ②→⑩ 无人值守；门表零改动、不宣称解锁；若发现需改准则 / CONTRACTS / schemas / fixtures / `tools/gates/**` ⇒ 即刻停报 | in-bounds（起跑消息六 / 八） |
| F-15 | OB-161 六字段回执件 | 每次派单即时落盘 `docs/validation/evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/06-dispatch-receipts/<stage>.json`（`{role, model, stage, startedAt, reason, retryOf}`） | in-bounds（起跑消息四 / OB-161 候选修复） |
