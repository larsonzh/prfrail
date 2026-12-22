# freedom-list（P135 S2-REAL-DISPATCH-PILOT 执行自由度清单）

> 依据：准则 §1.7 执行自由度与升级边界。本清单在步骤 0 落盘（`docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/`，⑧c 前只增不删），逐条标注是否 in-bounds。

| 编号 | 自由度 | 使用方式 | 是否 in-bounds |
|---|---|---|---|
| F-1 | 步骤 0 三件落盘物的写法 | 沿用 P132 / P133 / P134 先例（00-briefing / input-list / freedom-list），落在证据包目录；00-briefing 逐字落原起跑消息 | in-bounds（§13.1 步骤 0） |
| F-2 | 台账 P135 段的字段粒度 | 沿用 P134 段全字段（标识 / 状态 / 类型规模风险 / 目标 / 授权四要素 / 停点 1 / 步骤与产出 / 文档同步 / 编码纪律 / 执行要点 / 额度口径披露 / 起跑条件 / 分级 / 探针额度 / 执行自由度清单落盘路径 / R/D 基线 / 临时件落点声明）+ 完成记录由 ⑧b 回填 | in-bounds（台账既有形态） |
| F-3 | 机械性文件编写手段 | 编码 / 行尾归一（BOM+LF）、锚点断言与台账模板回写用原子化机械脚本完成，脚本置 `tmp/` 并在 ⑧c 前清除 | in-bounds（机械变换按工具处理） |
| F-4 | ① 方案书的呈现粒度 | 覆盖：生产选择面启用形态重裁 + 受管身份真实 dispatch 试点 + 全链证据 + 成对回滚，并对停点 1 五项候选给推荐 + 风险标注，不自行裁定 | in-bounds（§1.7.5 停点 1 真实停点；待用户裁定） |
| F-5 | 生产选择面启用形态 | 按 P132 停点裁定 a：`cli.go` 生产构造保持零值 current、命令面 / 旗标面移交 A2/A3 届时重裁；含 ADR-053 a-i 前提变化后再裁定与 ADR-052 ③ 冲突消解；form 形态由停点 1 a/b 裁定 | 待停点 1 裁定（候选 a / b） |
| F-6 | 受管身份真实 run | 账户 pfrail-agent + 正式准入状态已安装（② 真）+ SeBatchLogonRight 已授；dispatch 走受管凭据派生路径；permit Claimed 线性化、R first-dispatch、completed 六事实互异 | 待停点 1 裁定（候选 a） |
| F-7 | 全链证据与 usage 口径 | usage 严格解码 + 结算可审计、completed + 六事实互异；任一缺口 ⇒ uncertain 不得 completed | 待停点 1 裁定（候选 a） |
| F-8 | 成对回滚面 | ACL 成对 + 基线零差异、回滚残留零；回退态 = S1 现拒绝态 | 待停点 1 裁定（候选 a） |
| F-9 | 真实候选构建口径 | 试点候选构建 = c6slot；默认构建保持 fail-closed unproven 不动；通过后默认构建是否启用 c6slot 另行裁定、不随本片 | 待停点 1 裁定（候选 e / 裁定一） |
| F-10 | 波及面与文档同步 | 报告对 + 证据包 + 台账 + DEV_PLAN P1.9 + ADR 按需（ADR-062）+ 生产选择面代码（仅停点 1 裁定面）+ cjk-newwords（按需）；零契约、零 schema、零准则（v1.99 不动）、零门表、零 fixtures（157）、零 `tools/gates/**` 判据本体 | in-bounds（起跑消息七） |
| F-11 | 临时件与 Git 纪律 | 临时件仅 `tmp/P135-S2-REAL-DISPATCH-PILOT/`（⑧c 前只增不删）；不 commit / push，停于 ⑩ 报授权，仅 origin SSH、绝不 gitee | in-bounds（§1.5.1 / 起跑消息八 / 九） |
| F-12 | 模型与审查链 | 起跑已一次性定死（主控 Flash Max、①⑤ V4 Pro 1+1、②③⑧ Flash 实派、⑥ MAI ≤3、盲审必抽 1、⑦ Sol Max 深度档高风险 1+4 + Neon 交叉 1、GLM ×3），全程不升档、不加轮 | in-bounds（起跑消息二 / 八） |
| F-13 | 试点形态 | 单轨 `[PILOT]`（裁定二）；指标按 §12.1、观察期 / 通过判据由停点 1 锁定；试点通过 ≠ S-G8 解锁（ADR-051 硬边界句） | 待停点 1 裁定（候选 e） |
| F-14 | 探针与环境 | 探针 0；Windows 本机、不开 VM / 代理；是否需提升腿由停点 1 d 裁定（提升腿由用户本人执行） | 待停点 1 裁定（候选 d） |
| F-15 | 停点 1 等待纪律 | 停点 1 必须等用户真实裁定；任何自动回复不构成裁定（P131 D-1 教训，§1.7.5 代裁禁令） | in-bounds（起跑消息〇 / 八） |
| F-16 | 停点 1 后的执行范围 | 按停点 1 裁定执行 ②→⑩ 无人值守；门表零改动、不宣称解锁；若发现需改准则 / CONTRACTS / schemas / fixtures / `tools/gates/**` ⇒ 即刻停报 | in-bounds（起跑消息六 / 八） |
| F-17 | ② 整改角色临时升级授权 | 仅 ⑦ 复审额度用尽且残余问题缺口较大时，② 可由 Flash 临时升级为 DeepSeek V4 Pro（下不为例，须 ADR 登记、不得作先例） | 待触发（起跑消息二，预授权） |
| F-18 | 〇.5 用户执行腿承接 | 如实复述（② 真 / ③ proven），不代执行、不代裁；byok-chain.json 本片消费、⑧c 清理 | in-bounds（起跑消息〇.5 / 四） |
