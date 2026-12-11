# ProofRail 文档导航与维护计划

[English](DOCUMENTATION_PLAN_EN.md)

日期：2026-09-07；持续维护的文档基线。本文是低成本模型的第一阅读入口，不要求每次读完整 RFC。

## 1. 权威与阅读顺序

原 `RFC-proofrail-unattended-ai-engineering-product.md` 定位为[项目建议书与历史设计来源](RFC-proofrail-unattended-ai-engineering-product.md)，不再承担全域唯一权威。规范按下表分域；实现前先修改并评审对应中文权威文档，再同步英文、Schema/黄金样例、测试、实现和使用文档。双语或跨域内容冲突一律阻断并修订，不让模型任选一种解释。

| 领域 | 规范性权威 | 建议书的作用 |
|---|---|---|
| 产品范围、角色、需求与验收目标 | [产品需求](PRODUCT_REQUIREMENTS.md) | 立项背景、问题来源和阶段愿景 |
| 端到端业务规则与用户流程 | [业务流程](BUSINESS_WORKFLOWS.md) | whois 经验来源和早期流程草案 |
| 模块边界、依赖方向与部署拓扑 | [架构](ARCHITECTURE.md) | 架构取舍理由与候选方向 |
| wire、Schema、状态机、事件、receipt 与跨记录不变式 | [架构契约](CONTRACTS.md)；机器结构以 `schemas/` 为准 | 历史综合设计与迁移来源 |
| 权限、威胁与硬安全门禁 | [安全设计](SECURITY.md) | 风险背景与原则来源 |
| AT、平台和故障注入验收 | [测试策略](TEST_STRATEGY.md) | 阶段目标来源 |
| 当前可执行行为 | 已验证实现及 [操作手册](OPERATIONS.md) | 不作为可用性证据 |
| 实施顺序、依赖与完成状态 | [开发计划](DEV_PLAN.md) | 原始路线来源 |
| 交付执行纪律（切片模型、角色与模型白名单、门禁、审查、成本） | [交付执行准则](DELIVERY_DIRECTIVE.md) | 不适用（工程纪律，非产品设计来源） |
| 尚未冻结的跨域决策 | [ADR 登记](ADR_REGISTER.md) | 候选方案来源 |

**跨层指针**：构建纪律层（`DELIVERY_DIRECTIVE{,_EN}.md`）与产品定义层（`RFC-proofrail-unattended-ai-engineering-product.md`）之间以本行互指——纪律层引用产品定义时，以 RFC 为项目建议书与历史设计来源（定位见本页首段）；产品定义层中的纪律性要求一律指向 `DELIVERY_DIRECTIVE{,_EN}.md`。

先读本页→[开发计划](DEV_PLAN.md) 中当前 T 编号→该任务所属权威文档的小节和 AT→相关源文件/测试。仅为追溯设计理由或处理尚未迁移内容时读取项目建议书；不要每轮读整套中英文。

> **跨会话交接入口**：以 `docs/t027/` 下最新版本的 CHECKLIST 快照（当前 = v102）作为跨会话交接起点；项目全景（P36 战略方向 / R-08·R-09 裁定全文 / AT-23·AT-24 分层执行方案）分别见 `docs/validation/strategic-planning-2026-10-31{,_EN}.md` / `docs/validation/r08-r09-ruling{,_EN}.md` / `docs/validation/at23-restricted-candidate{,_EN}.md` 与 `docs/validation/at24-supervised-black-box{,_EN}.md`。

## 2. 文档交付目录与职责覆盖

| 文档包 | 中文/English | 覆盖内容 | 维护触发/责任 |
|---|---|---|---|
| 产品需求 | [需求](PRODUCT_REQUIREMENTS.md) / [Requirements](PRODUCT_REQUIREMENTS_EN.md) | 调研、角色、用例、范围、28 项功能/NFR | 范围变化；产品所有者 |
| 业务流程 | [流程](BUSINESS_WORKFLOWS.md) / [Workflows](BUSINESS_WORKFLOWS_EN.md) | 独立产品主流程、失败/恢复、交接、交付与生命周期 | 业务规则/状态流变化；产品所有者/架构维护者 |
| 概要架构 | [架构](ARCHITECTURE.md) / [Architecture](ARCHITECTURE_EN.md) | 分层、模块、领域引用、数据流/事务/存储 | 责任/依赖变化；架构维护者 |
| 协议包 | [契约](CONTRACTS.md) / [Contracts](CONTRACTS_EN.md) | Schema、快照/证据、hook、票据/修复、adapter、handoff/docs | wire/行为变化；契约维护者 |
| 安全 | [安全](SECURITY.md) / [Security](SECURITY_EN.md) | STRIDE、权限矩阵、秘密、审计、供应链 | 新权限/风险；独立安全评审 |
| 使用与迁移 | [操作](OPERATIONS.md) / [Operations](OPERATIONS_EN.md) | 安装/上手、配置用户手册、操作员/排错、whois 映射、自托管/发布 | CLI/部署变化；实施者/发布维护者 |
| 安装与发行 | [安装指南](INSTALLATION.md) / [Installation guide](INSTALLATION_EN.md)；[安装规划](INSTALLATION_PLAN.md) / [Installation plan](INSTALLATION_PLAN_EN.md)；[支持矩阵](S1_SUPPORT_MATRIX.md) / [Support](S1_SUPPORT_MATRIX_EN.md)；[发行说明](S1_RELEASE_NOTES.md) / [Release notes](S1_RELEASE_NOTES_EN.md) | 可执行便携 ZIP 流程、待决发行绑定、升级/卸载门禁、候选支持与限制 | 发行/目录/签名/支持决策；发布维护者 |
| 测试 | [验证](TEST_STRATEGY.md) / [Testing](TEST_STRATEGY_EN.md) | 24 组 AT、分层、平台、故障注入、证据 | 每项需求/契约变更；测试维护者 |
| 工程规则 | [规范](CODING_CONVENTIONS.md) / [Conventions](CODING_CONVENTIONS_EN.md) | 编码、Go、Git、低成本模型流程 | 工具/约定变化；维护者 |
| 实施 | [计划](DEV_PLAN.md) / [Plan](DEV_PLAN_EN.md) | 28 个任务、依赖、范围、需求追踪 | 每次任务/阶段验收；实施负责人 |
| 决策 | [ADR/readiness](ADR_REGISTER.md) / [Decisions](ADR_REGISTER_EN.md) | 技术取舍、bootstrap、发布/支持、13 项就绪缺口 | 每次决策/证据获得；对应审批者 |
| 文档治理 | 本文 / [Documentation](DOCUMENTATION_PLAN_EN.md) | 双语、按需阅读、变更门禁和后续文档 | 每轮文档变更；文档维护者 |
| 结项报告模板 | [模板](SLICE-CLOSEOUT-TEMPLATE.md) / [Template](SLICE-CLOSEOUT-TEMPLATE_EN.md) | 任务包 / 阶段结项报告的结构母版（回看 = 主控撰写；前瞻 = 主控起草待决问题清单 + 用户裁决）；不含规则实体，冲突以准则为准 | 阶段收尾；首个锚点 = T027 结束；主控 |

术语在迁出项目建议书 §10/18 前继续引用原定义，不另造同义词；每次实施任务把直接依赖的规范迁入对应权威文档。操作/测试/迁移合并组织降低阅读成本。Schema 与机器样例的实际完成状态以开发计划和验证报告为准，不能由文档标题推断。审计说明位于安全文档，发布策略位于操作+ADR；正式外部政策需在发布前获批。

## 3. 分阶段文档计划

| 阶段 | 交付/维护 | 完成门禁 |
|---|---|---|
| 文档基线 | 12 对中英文文档、README 入口、需求/任务追踪记录 | 链接/编码/编号/映射通过；状态如实标注 |
| S0 T001-T004 | 人审签署、RFC 字段修订、schemas/机器正反例、探针报告、依赖/签名 ADR | RFC §17 全部满足；独立 validator 通过 |
| S1 每个任务 | 源/测试/Schema 与中英受影响段同步；将已实现命令从“规划”改为实测示例 | 无失效链接/命令、generated freshness、相关 AT |
| S1 exit | 正式安装包教程、可运行 generic/C/Go 样例、操作恢复录像或文字证据、自托管/影子/支持矩阵、发行说明 | 独立评审、真实平台执行、用户批准 |
| S2/S3 | 新平台/组合语言/supervised/Web/生成 hook B 的文档和迁移说明；按需求补完整英文 RFC | 先更新契约与测试，不用推广文案代替支持矩阵 |

## 4. 低成本模型执行卡

每个 T 任务开始前，由实施者在会话中填入真实值，不创建充满占位符的任务文件：

```text
任务: Txxx；REQ: 列明；AT: 列明；授权范围: 具体路径
输入: 分域权威小节 + 必要的建议书来源段落 + 当前测试；禁止事项: 复制任务行
当前假设: 一条可证伪原因；最小检查: 一条实际命令
预算: 本轮时长/调用数/费用上限；未授权则无付费调用
完成证据: 命令/cwd/退出码/用例数/产物摘要/未验证项
```

一次只改能由最小检查验证的切片；失败先分析首错，禁止递归全仓扫描、重复粘贴长日志、凭空增加框架。上下文保留任务契约/父摘要/已确认决策/最新失败，不带整段聊天历史。token 用量缺失标估算；不得为节省 token 丢掉安全约束。

升级给维护者：契约歧义、权限扩大、需改非授权路径、同错误两次无新证据、预算耗尽、不可恢复状态。交接只提供改动、验证和下一步，不反复描述整个项目。

## 5. 文档审查规则

中文保留原名，英文采用 `_EN`，首部互链；REQ/AT/T/ADR/SEC 和 wire 标识完全一致；所有表中的数字代表需求/任务计数而非产品完成率。两版同一变更一起提交评审，不能只更新摘要译本。冲突按第 1 节定位对应中文权威文档修订，再同步英文、Schema 和引用方。

区分事实、提案、测量与计划；未实跑例子写“规划”。本地链接只指向已存在文件，未来路径用代码文字并说明拟建。文档 UTF-8 BOM+LF；机器 canonical/wire 不继承 Markdown 编码。冻结片段由独立 validator/示例执行检查；本轮文字契约不冒充机器验证。

验收留痕：本轮检查由终端执行；后续 T003 将文档/契约检查收敛到可入库工具，T017 接 CI。每阶段保留报告和未决项，不把 checkbox 一次全部勾选。追踪 checkpoint 只证明计划映射，不是人工批准或实现验收。

产品完整性增补从 [需求 §8](PRODUCT_REQUIREMENTS.md#8-产品完整性评审2026-09-06) 进入；项目建议书 §19 保留来源追踪，对应契约 §9、架构 §6、安全 §6、操作 §8、ADR-008、P1.7 与 AT-16–AT-21。保留 28 个 REQ 和 13 对文档；PC-01–PC-06 的映射必须与主映射取并集。S1 exit 文档增加上手、交付包、授权撤销、费用说明、备份/恢复/卸载和 SBOM；S2/S3 增强仅列候选，不冒充首版已支持。
