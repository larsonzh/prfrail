# freedom-list（P133 S2-BYOK-ACL-ADMISSION 执行自由度清单）

> 依据：准则 §1.7 执行自由度与升级边界。本清单在步骤 0 落盘（`tmp/` 内，⑧c 前只增不删），逐条标注是否 in-bounds。

| 编号 | 自由度 | 使用方式 | 是否 in-bounds |
|---|---|---|---|
| F-1 | 步骤 0 三件落盘物的写法 | 沿用 P132 先例（00-briefing / input-list / freedom-list），落在 `tmp/P133-S2-BYOK-ACL-ADMISSION/`；00-briefing 逐字落原起跑消息 | in-bounds（§13.1 步骤 0） |
| F-2 | 台账 P133 段的字段粒度 | 沿用 P132 段全字段（标识 / 状态 / 类型规模风险 / 目标 / 授权四要素 / 停点 1 / 步骤与产出 / 文档同步 / 编码纪律 / 执行要点 / 额度口径披露 / 起跑条件 / 分级 / 探针额度 / 执行自由度清单落盘路径 / R/D 基线 / 临时件落点声明）+ 完成记录由 ⑧b 回填 | in-bounds（台账既有形态） |
| F-3 | 机械性文件编写手段 | 编码 / 行尾归一（BOM+LF）、锚点断言与台账模板回写用原子化机械脚本完成，脚本置 `tmp/` 并在 ⑧c 前清除 | in-bounds（机械变换按工具处理） |
| F-4 | ① 方案书的呈现粒度 | 覆盖实现方案五子面（ACL 供给执行 / 准入证明采集 / BYOK 五键供给 / ② 转真落盘 / 成对回滚），并对停点 1 五项候选给推荐 + 风险标注，不自行裁定 | in-bounds（§1.7.5 停点 1 真实停点；待用户裁定） |
| F-5 | ② 实现面选择 | 在 `p116-acl-lib.ps1` 唯一 ACL 写入路径与 P116 四条复用口径内选择实现形态；新增或修改仅限 `tools/agent-probe/s2-acl/**` 与 `internal/**` 必要的生产 / 测试面 | 待停点 1 裁定（候选 a） |
| F-6 | 准入证明采集口径 | 以 guard 逐槽逐权观测 + `:1` 身份观测域摘要封存为准；A5 判据 = 目标 SID + 同一绑定受管令牌 + 适用 mutation rights 均被拒绝；`REFUSED` 仅作拒绝证据 | 待停点 1 裁定（候选 a） |
| F-7 | BYOK 五键供给时点与方式 | 按 P114 裁定 a 的 secret 腿先行口径；五键 = `COPILOT_PROVIDER_TYPE` / `COPILOT_PROVIDER_BASE_URL` / `COPILOT_PROVIDER_API_KEY` / `COPILOT_PROVIDER_MODEL` / `COPILOT_PROVIDER_WIRE_API`；不记录秘密值 | 待停点 1 裁定（候选 a） |
| F-8 | ② 转真落盘形态 | 结构式转真、以准入证明落盘为准；保持「必要非充分」（② 真后三前置 = 真/真/假，C1 门禁仍拒非 current，不宣称解锁） | 待停点 1 裁定（候选 a） |
| F-9 | 证据锚与既有读数 | 只读引用既有证据（P114 / P116 / P117 / P118 / P124 / P126 / P127 / P131 / P132），不新做外部探针；提升腿引用 P124 / P131 回传终态口径（不重测） | in-bounds（起跑消息六） |
| F-10 | 波及面与文档同步 | 报告对 + 证据包 + 台账 + DEV_PLAN P1.9 + ADR 按需（ADR-059）+ cjk-newwords（按需）；零契约、零 schema、零准则（v1.99 不动）、零门表、零 fixtures（157） | in-bounds（起跑消息七） |
| F-11 | 临时件与 Git 纪律 | 临时件仅 `tmp/P133-S2-BYOK-ACL-ADMISSION/`（⑧c 前只增不删）；不 commit / push，停于 ⑩ 报「2 commit + 2 push」授权，仅 origin SSH、绝不 gitee | in-bounds（§1.5.1 / 起跑消息八 / 九） |
| F-12 | 模型与审查链 | 起跑已一次性定死（主控 Flash Max、①⑤ V4 Pro 1+1、②③⑧ Flash 实派、⑥ MAI ≤3、盲审必抽 1、⑦ Sol Max 1+2 + Neon 交叉 1、GLM ×3），全程不升档、不加轮 | in-bounds（起跑消息二 / 八） |
| F-13 | 试点建议 | 推荐不挂 `[PILOT]`；试点候选按 P132 停点裁定口径推迟 A3；最终由用户停点 1 裁定 | 待停点 1 确认（候选 e） |
| F-14 | 探针与环境 | 探针 0；Windows 本机、不开 VM / 代理；A1 提升腿执行人 = 用户本人，不并入 ACL 成对 | in-bounds（起跑消息三 / 六） |
| F-15 | 停点 1 等待纪律 | 停点 1 必须等用户真实裁定；任何自动回复不构成裁定（P131 D-1 教训，§1.7.5 代裁禁令） | in-bounds（起跑消息〇 / 八） |
| F-16 | 停点 1 后的执行范围 | 按停点 1 裁定执行 ②→⑩ 无人值守；门表零改动、不宣称解锁；若发现需改准则 / CONTRACTS / schemas / fixtures / `tools/gates/**` ⇒ 即刻停报 | in-bounds（起跑消息六 / 八） |
