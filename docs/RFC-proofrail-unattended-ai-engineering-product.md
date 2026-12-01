# ProofRail（证轨）项目建议书——AI 无人值守工程通用产品抽取方案

> 状态：项目建议书与历史综合设计来源（2026-09-07）。本文将 whois 项目中沉淀的
> AI 无人值守工程实践抽象为独立通用产品，并给出范围、领域模型、架构、安全边界与实施路线。
>
> 来源：基于对 whois 仓库 `tools/test/`（约 125 个无人值守脚本）、`testdata/`（V1/Vx 任务定义体系）
> 与 `docs/`（RFC 与操作流程文档）的实战资产盘点。本文档脱胎于 whois 仓库 RFC
> （github.com/larsonzh/whois · docs/RFC-proofrail-unattended-ai-engineering-product.md），
> whois 中的原始 RFC 保留不动；本文件名为兼容既有链接而保留，是本仓库的项目建议书版本。
>
> 本文已经按 R1–R22 完成合并审计，记录立项背景、范围、设计来源和路线。自 DG-02 起，产品需求、
> 业务流程、架构、协议、安全、验收和实施计划分别以 [文档权威矩阵](DOCUMENTATION_PLAN.md#1-权威与阅读顺序)
> 指定的专项文档为规范性来源；本文对应段落保留为迁移来源和设计理由，不再是全域唯一权威。
>
> 2026-09-06 产品完整性增补：第 19 节细化既有需求的产品闭环及生命周期约束，使用 PC-01–PC-06
> 追踪，不新增 R 编号。S1 最小增补列入第 14/17 节评审与验收；本次文档修订不等于 S1 实施授权。

## 0. 项目命名

### 0.1 正式名称（推荐）

**ProofRail**（紧凑标识：**PrfRail**；工程名称：`prfrail`；中文名：**证轨**）

- 标语（Tagline）：*Provable rails for unattended AI engineering* —— 为 AI 无人值守编程铺设可证明的轨道。
- 命名解读：
  - **Proof（证明）**：直指本体系最核心的差异化能力——哈希绑定产物、幂等 marker、
    精确断言、promotion receipt 构成的"可证明写入"模型。AI 的每一次代码变更都有
    机器可验证的证据链，而非"跑完即信"。
  - **Rail（轨道/护栏）**：双关语义。既是 *guardrail*（护栏）——编辑边界矩阵、停机门禁、
    fail-close 状态机对 AI 权限的最小化约束；也是 *rail*（轨道）——first-fail-stop 的
    顺序执行语义让 AI 只能沿预定义轨道推进，不能自由发挥。
  - 正式名称完整表达产品定位；工程名称短小，适合作为仓库名、CLI、包名和模块前缀。
  - 中文名"证轨"两字对应 Proof/Rail，紧凑且技术气质鲜明。

### 0.2 名称分层与使用规范

采用 **ProofRail / PrfRail / `prfrail`** 的三级命名组合：

| 使用场景 | 写法 | 说明 |
|----------|------|------|
| 正式品牌、标题、对外文档 | **ProofRail** | 保留 Proof + Rail 的完整语义与品牌辨识度 |
| 紧凑视觉标识、空间受限界面 | **PrfRail** | 由 ProofRail 压缩而来，不将 `PR` 突出为独立缩写 |
| 仓库、CLI、可执行文件、包名和模块前缀 | `prfrail` | 全小写、无连字符，便于跨平台使用与检索 |
| 中文文档与传播 | **证轨** | 对应“证明/证据链 + 轨道/护栏” |

推荐示例：

```text
正式名称：ProofRail
紧凑标识：PrfRail
仓库名称：prfrail
CLI：prfrail
Go 模块：github.com/<org>/prfrail
中文名称：证轨
```

CLI 命令示例：

```bash
prfrail check
prfrail apply
prfrail verify
prfrail guard
prfrail inspect
prfrail promote
```

不建议将 **PRail** 作为正式名称或主要简称：在软件工程语境中，`PR` 通常首先被理解为
*Pull Request*，容易让产品被误认为仅面向 PR 检查或 PR 流水线。`PrfRail` 保留了
Proof 的来源提示，同时通过工程名称 `prfrail` 降低重名与语义歧义风险。

命名一致性规则：

1. README、RFC、官网和发布说明首次出现时使用 **ProofRail**。
2. 紧凑界面可使用 **PrfRail**，但首次出现时应注明其为 ProofRail 的紧凑标识。
3. 代码、命令、目录、制品和配置键统一使用小写 `prfrail`，避免混用 `prail`、`proofrail`
   或不同大小写变体。
4. 名称可用性会随时间变化；正式创建独立项目或商业发布前，应再次检查 GitHub、域名、
   语言包注册表及目标市场商标。

### 0.3 备选名称

| 备选 | 解读 | 未选为首选的原因 |
|------|------|------------------|
| **Veritask**（真验任务） | veritas（真理）+ task，强调任务执行的可验证性 | 侧重"任务"层，未覆盖护栏/边界语义 |
| **AegisPilot**（神盾领航） | Aegis（宙斯之盾）+ Pilot（领航/autopilot） | "Pilot" 在 AI 编码领域已被高度占用（Copilot 等），易混淆 |
| **SentinelForge**（哨兵工坊） | 哨兵（guard/watchdog）+ 锻造（代码变更） | 偏向监控语义，弱化了"可证明"这一核心卖点 |
| **FailClose** | 直接取自体系的核心安全原则 | 作为原则名极佳，但作为产品名偏负面 |

### 0.4 子模块命名建议

沿用铁路隐喻，并统一使用 `prfrail` 工程前缀：

- `prfrail-switch`（taskdef）：任务定义 schema 与静态 checker——"道岔"决定轨道走向。
- `prfrail-track`（applier）：原子执行引擎——列车只能沿轨道行驶。
- `prfrail-signal`（tickets）：票据生命周期与状态机——"信号灯"控制放行与阻断。
- `prfrail-guard`（guard）：进程监控与停机门禁。
- `prfrail-depot`（repair）：Prepare/Inspect/Validate/Promote 候选事务——"检修库"。
- `prfrail-gates`（gates）：可插拔验证门禁。

## 1. 总体结论：可行，且价值明确

whois 项目中的无人值守工程已经沉淀了一套完整、经过实战验证的体系，其核心思想与
whois 业务本身高度解耦，具备抽取为通用产品的条件。它解决的是一个通用问题：
**如何让 AI 代理在无人值守条件下安全、可审计、可恢复地执行代码变更任务**。
目前市面上的 AI 编码代理普遍缺乏这一层"工程化护栏"，这正是 ProofRail 的差异化定位。

### 1.1 产品目标与首版边界

ProofRail 的目标用户是需要长时间运行 AI 工程任务、又必须保留审批权和审计证据的个人开发者、
项目维护者与小型工程团队。产品负责从工作区快照、任务链执行、代理投递、门禁验证、任务后评审，
直到结果归档的完整控制闭环。

首版必须做到：

- 任意长度的有序任务链可暂停、恢复，并从最后一个已接受快照继续；
- 默认不读取或修改 Git 历史，不执行提交、推送、分支切换或工作树回滚；
- 每次变更、门禁、评审、恢复均有版本化、哈希绑定、可离线核验的证据；
- 核心对语言、编辑器和 AI 提供方无感知，通过 harness 与 adapter 扩展；
- 无 AI、AI 不可用或人工拒绝时，系统可安全暂停而不是绕过门禁。

### 1.2 非目标

ProofRail 首版不是代码托管平台、CI 服务、通用项目管理工具、独立大模型、完整聊天产品，
也不承诺替代 IDE、编译器、语言运行时或项目自身测试设施。它编排并证明这些外部能力的执行，
但不把外部工具打包进核心二进制。需求分析到测试规划的前期工作流属于 S3 候选，不阻塞 S1。

### 1.3 独立产品需求与业务流程表达

ProofRail 的需求、业务规则和用户流程必须在不阅读 whois 文档、不理解 A/B、D/V 等历史术语的前提下
完整成立。whois 仅作为需求来源、影子迁移样例和验收夹具，不是产品正常流程的隐含规范；任何从 whois
继承但尚未写入分域权威文档或 Schema 的行为，均不得由实现自行推断。

产品需求说明回答“用户是谁、要完成什么结果、哪些规则可验收”；业务流程文档串联安装准备、初始化、
预览授权、baseline、任务执行、暂停恢复、评审接受、导出归档和停用等端到端场景；操作手册只描述
当前已实现且验证过的命令。安装部署在发行形态、发布信任证据、目录布局和升级兼容策略冻结前，只维护
显式待决项、候选方案和决策门禁，不把目标态示例写成可执行承诺。

## 2. 可抽取的核心资产盘点

从仓库现状看，与 whois 业务无关、可通用化的资产包括：

1. **任务定义 Schema（结构规范）与静态检查体系**
   - V1 单文件 / Vx 多文件任务定义模型（target registry、稳定 target id、lifecycle、
     operation 全局排序）。
   - 独立 checker 的顺序内存文本语义、first-fail-stop、幂等 marker、pattern 收敛、
     replay 稳定性、精确 postApplyAssertions。
   - 哈希绑定产物（manifest/payload/target_set_sha256）。

2. **原子执行引擎（code-step）**
   - "读 → 全量预验证 → journal → 逐文件原子写入 → 写后验证 → 失败整组回滚"的事务模型。
   - journal/receipt/state 协议（可恢复提交）。

3. **票据驱动的故障处理与自愈框架**
   - guard/trigger/dispatch 的事件产票、结构化 category（task-static / code-fix / noncode）、
     fail-close 门禁。
   - 相同指纹预算三段状态机（pending_review → override_window → hard_block）、
     有效修复证据判定、防无限循环保护。
   - Prepare → Inspect → Validate → Promote 的隔离候选事务（candidate + 哈希绑定 +
     原子提升 + promotion receipt）。

4. **权限与边界模型**
   - 停机后才允许故障动作、只读状态票、跨轮次修改边界矩阵、轮次归属不可转移、
     编辑工具白名单/黑名单。
   - 自愈开关（self-heal enabled、cross-round repair enabled）与人工解锁规则。

5. **运行编排与可观测性**
   - stage window（监控链启动器）/ session guard（已合并原 supervisor/companion 功能）/
     takeover trigger / terminal watchdog 的进程编排。
   - 工单轮询 V2 的生命周期状态机、账本持久化、重启屏障、drain/recovery-drain。
   - start-file 身份绑定、快照完整性校验、心跳与健康检查。

6. **方法论文档**
   - 操作流程、授权边界（用户确认门禁）、任务切片设计与合并原则、低成本模型操作
     清单——这些是产品"最佳实践手册"的雏形。

## 3. 需要剥离的 whois 耦合点

- D1–D4/V1–V4 轮次语义中与 whois 编译/黄金/Step47 验证绑定的部分 → 抽象为可插拔的
  "验证阶段"接口，由使用方注入自己的构建/测试命令。
- C 语法门禁、`src/core/.task-static-*.c` 等语言特定检查 → 抽象为按语言可扩展的
  syntax gate 插件。
- VS Code 聊天投递中的成熟 IPC 语义 → 抽象为本地“代理通道适配器”；AHK、剪贴板、键盘模拟
  与窗口焦点控制直接淘汰。IDE 与 CLI 代理使用同一票据/回执契约。
- Windows/PowerShell 强绑定 → 见语言选择。

## 4. 语言与技术选型建议

当前实现以 PowerShell 5.1 为主，存在跨平台、可测试性、类型安全的天花板。建议：

- **核心引擎：Go**。理由：单二进制分发（与 whois 项目自身的 BusyBox 兼容哲学一致）、
  跨平台（Windows/Linux/macOS）、强并发原语适合进程编排与 watchdog、标准库覆盖文件
  原子操作与哈希、生态中已有成熟的正则/JSON Schema 工具。Rust 也可行，但 Go 的开发
  迭代速度更适合这个以流程编排为主的领域。
- **任务定义格式：保留 JSON（JSON Schema 正式化）**，同时评估提供 YAML/TOML 前端以
  改善人工可读性，内部统一规范化为 canonical JSON 后再做哈希绑定。
- **代理接口：定义协议而非绑定实现**。首版仅提供本地 IPC 与文件队列，两者共享结构化
  票据、租约、回执和幂等语义；CLI 代理通过文件队列接入。MCP 或远程 API 仅作为后续 adapter
  候选，不进入 v1 核心协议与安全承诺。
- **保留 PowerShell 兼容层（过渡期）**：为现有 whois 流程提供薄封装，使 whois 成为
  ProofRail 的第一个 dogfooding 用户，验证等价性后逐步切换。

## 5. 产品形态与模块划分

建议建立名为 `prfrail` 的独立仓库，模块划分（括号内为 0.4 节的品牌化命名）：

1. `chain`：任务链调度、状态转换、暂停/恢复、锁与策略解析。
2. `taskdef`（switch）：任务定义 schema、解析、target registry、静态 checker。
3. `snapshot`：工作区捕获、内容寻址存储、恢复、保留与垃圾回收。
4. `applier`（track）：原子执行引擎（journal、原子写、回滚、receipt）。
5. `tickets`（signal）：票据生命周期、账本、去重、租约、指纹预算。
6. `guard`（guard）：进程监控、健康检查、停机门禁、watchdog。
7. `repair`（depot）：Prepare/Inspect/Validate/Promote 候选事务。
8. `gates`（gates）：可插拔验证门禁（syntax gate、构建、测试、黄金对比）。
9. `adapters`：本地 IPC、文件队列、AI/编辑器适配；不得被核心模块反向依赖。
10. `console`：CLI/TUI 与可选 Web 控制台，只调用控制面 API，不直接改运行状态文件。
11. `evidence`：事件日志、证据包、评审 receipt、签名/校验与报告导出。
12. `docs`：规范、用户与操作员手册、harness 示例和迁移指南。

## 6. 实施原则与迁移策略

第 14 节的 S0–S3 是本文唯一实施路线。本节只定义跨阶段都必须遵守的迁移原则：

1. **先规范、后实现**：先冻结领域模型、Schema、状态机和证据协议，再编写执行引擎。
2. **独立实现、等价验证**：Go 引擎不翻译 PowerShell 脚本；仅以既有行为和测试证据作为
  参照，通过同输入、同结果、同失败分类的契约测试验证。
3. **影子运行、显式切换**：whois 先作为只读观察的 dogfooding 样例；新旧判定一致且完成
  回滚演练后，才由用户显式选择 ProofRail 执行，禁止自动替换现有无人值守流程。
4. **核心不反向依赖样例**：whois 的 D/V 轮次、Step47、C 语法门禁和 PowerShell 兼容层
  只能存在于 harness 或迁移适配器中，不得进入核心领域模型。
5. **协议版本化**：持久化 Schema、票据、receipt 和快照 manifest 均带独立版本；读取器
  明确声明兼容范围，未知主版本必须 fail-close。

## 7. 关键风险与对策

- **规则复杂度过高吓退新用户**：现有体系为 whois 场景全量启用；产品化时应设计
  "分级模式"（基础原子应用 → 加票据自愈 → 加全套门禁），默认最小化配置。
- **双实现漂移**：阶段二/三必须以等价性测试为门禁，任何语义差异 fail-close，
  禁止"差不多就行"。
- **中文文档的国际化成本**：核心规范优先英文化，操作经验类文档可后置。
- **代理生态变化快**：把代理接口做成薄协议层，核心引擎不感知具体代理，降低生态
  变动冲击。
- **宿主 IPC 能力不稳定或不公开**：S0 必须验证 VS Code/Copilot 宿主可用接口；adapter 版本与宿主
  版本建立兼容矩阵。接口不可用时显式暂停或改用用户预授权的文件队列，不采用 GUI 注入兜底。
- **隔离能力跨平台不一致**：S1 不承诺强安全沙箱，只承诺独立运行工作区、进程与路径边界；
  容器/OS 沙箱能力必须探测并如实标级，不得把目录隔离宣传为恶意代码隔离。
- **大仓库快照成本**：内容去重、增量 manifest、配额预检和保留策略并用；性能优化不得牺牲
  baseline 不可变与证据完整性。
- **whois 自身演进冲突**：抽取期间 whois 的 Vx schema 处于冻结/慢改状态是有利窗口；
  建议在抽取仓库建立后，whois 侧新增无人值守能力一律先在 ProofRail 中实现再回灌。

## 8. 最有价值的独特卖点（产品定位参考）

- 首错即停 + 哈希绑定产物 + 原子提交回滚的"可证明写入"模型。
- 相同指纹预算与有效修复证据判定的"防 AI 无限循环"机制。
- 编辑边界矩阵与停机门禁的"AI 权限最小化"模型。
- 隔离候选事务（candidate 不污染正式定义）的自愈安全模型。

这四点在现有 AI 编码工具生态中均属稀缺，是 ProofRail 的核心竞争力所在，
也是"Proof + Rail"命名所直接指向的产品灵魂。

### 8.1 一句话定位（推荐措辞）

**主推（中英双语）**：
- 中文：ProofRail 为 AI 无人值守编程铺设可证明的轨道——代码变更、门禁、证据、回滚，全程可审计。
- 英文：*Provable rails for unattended AI engineering — every code change, gate, evidence and rollback is auditable.*

**价值主张（Pitch）**：
> ProofRail 让 AI 在无人值守下安全地改代码、跑验证、出证据：每一步都可验证、可回滚、
> 可审计，人的审批始终保留在关键节点。

**差异化一句话**：
> 不是又一个“帮我写代码”的助手——ProofRail 是 AI 编码的工程轨道：任务链、门禁、快照、
> 证据、回滚全部机器可验证，且不绑定任何语言、编辑器或模型。

### 8.2 分场景宣传说法（A–E）

| 场景 | 说法 |
|---|---|
| A 定位口号（README/官网首屏） | 为无人值守 AI 工程铺设可证明的轨道。 |
| B 一句话价值主张（Pitch/项目简介） | ProofRail 让 AI 在无人值守下安全地改代码、跑验证、出证据：每一步都可验证、可回滚、可审计，人的审批始终保留在关键节点。 |
| C 差异化一句话（突出护栏/证明/平台无关） | 不是又一个“帮我写代码”的助手——ProofRail 是 AI 编码的工程轨道：任务链、门禁、快照、证据、回滚全部机器可验证，且不绑定任何语言、编辑器或模型。 |
| D 痛点型（社区帖/广告位） | 你还在熬夜盯 AI 改代码？让 ProofRail 替你看着：它每改一步都留下哈希绑定的证据，失败能回滚，越界会阻断，无人值守也能安心过夜。 |
| E 安全/合规型（面向团队） | 给 AI 编程装上“可证明的安全带”：无 Git 写操作、默认最小权限、停机门禁、独立评审，导出证据可离线核验。 |

### 8.3 措辞红线（发布/推广时避免）

- 避免“代替人/替代工程师”“全自动无需人工”“AI 自己管理自己”：与“人保留审批权与审计权”、
  §12.2 职责分离原则相矛盾，会触发安全信任红线，并与“可证明”核心自相矛盾。
- 避免把自己表述为“又一个代码生成器/聊天助手”：会与 Copilot/Cursor/Cline 同质化竞争，
  掩盖真正的差异化（无人值守编排 + 可证明门禁 + 证据链 + 快照回滚）。
- 对外文案统一使用 **ProofRail**（首次出现可注明工程名 `prfrail`），避免大小写变体和 `PRail`
  歧义（见第 0.2 节）。
---

## 9. 需求评审（R1–R22，2026-08-28）

以下逐条评估用户提出的想法。总体原则：

- **产品域独立**：ProofRail 是面向“AI 无人值守工程”的通用产品，不承诺与 whois 的
  A/B 脚本、start-file、V1/Vx schema 保持接口兼容；whois 仅作为首个参考实现与
  dogfooding 场地（第 9.1 节）。
- **默认迁移语义**：现有 A/B 能力默认映射到“任务链 + 快照基线”新模型（第 10 节），
  不保留 A/B 命名作为产品概念。
- **可裁剪**：每项需求标注实施优先级 **P0（首版必备）/P1（重要，二期）/P2（可选，远期）**
  与保留（暂不纳入）。注意：**优先级（P）与实施阶段（S，见第 14 节）是两个独立维度**——
  例如某需求 Pri=P2，也可能按低成本在 S1 交付；P 只回答“重要性”，S 只回答“何时做”。

### 9.1 R1：独立通用产品，而非模仿 whois

- **评估**：合理，且是产品成立的前提。whois 的 A/B 是“单人、单仓库、C 语言、Windows 本地”
  的实例；ProofRail 应吸收其**通用机制**（可证明写入、票据状态机、编辑边界、门禁证据），
  而将 whois 特定语义（Step47、D1–D4、Preclass、CIDR）降级为“插件/示例”。
- **设计影响**：
  1. 领域模型以“**任务链（chain）**”“**基线快照（snapshot）**”“**门禁钩子（gate hook）**”
     “**代理会话（agent session）**”为一级概念，不再出现 A/B、stage、round 语义（可作为兼容别名）。
  2. whois 的 Phase/Gate/Round 命名仅用于 whois 示例包，不进入核心 schema。
  3. 产品 README/CLI/术语表一律通用化，禁止写死“A”“B”“D1”。
- **结论**：采纳（P0）。

### 9.2 R2：覆盖“任务定义设计 → 无人值守结束”全流程

- **评估**：合理。现有 A/B 已覆盖：任务定义编制（模板/校验）→ 启动预检 → 执行 →
  验证 → PASS/FAIL → 快照/基线恢复 → 下一任务。将这些固化为链运行时协议即可。
- **范围决策**：需求分析、产物规划、设计/测试方案等“产物前期要素”属于**产品管理的产物工程**，
  与“执行工程”耦合度低；纳入会显著增加复杂度（需求追踪、版本对齐、评审权限）。
  本轮**暂不纳入**（保留为 P2 候选：`prfrail-inception` 工作流，见第 14 节 S3）。
- **设计影响**：
  1. 任务定义 = “一次链内步骤的完整规格”：基线输入、变更目标、门禁钩子、评审要求、输出快照。
  2. 链文档 = 任务清单 + 全局默认 + 每任务覆盖。
  3. `start-file` 概念替换为 `chain-file`（见第 13 节），字段分层，不再要求用户维护庞杂键值。
- **结论**：采纳（P0，链内全流程）；产物前期要素暂缓（P2）。

### 9.3 R3：多任务自动排序执行（1、2、3…），不限数量

- **评估**：合理且低成本。将“一个 A + 一个 B”泛化为“一个有序任务列表 T1…Tn”。
- **设计影响**：
  1. `chain-file` 的 `tasks[]` 为有序数组；执行器按序调度，支持暂停/继续/从 Ti 重跑。
  2. 第 i 项默认依赖最近一个**已接受**快照；链级失败策略为 `stop-on-fail`（默认）。
    `skip-on-fail` 仅允许任务显式声明 `failureIndependent=true`，并从最近已接受快照继续，
    绝不能消费失败任务的工作目录或候选快照。
  3. 支持“里程碑任务”（不产生源码变化、只做审查/冻结，映射为最小 noop + 证据）。
  4. 历史语义：A≈T1（初始基线），B≈T2（前一任务快照基线）；保留兼容映射但不作为产品概念。
  5. “不限数量”指 schema 不设置固定任务数上限；运行仍受磁盘配额、证据保留策略、代理预算和
    管理员可配置的安全上限约束，超限时可恢复地暂停。
- **结论**：采纳（P0）。

### 9.4 R4：任务初始源码基线确立 + 与仓库隔离

- **评估**：合理，且是去除“仓库依赖”的关键。当前 A 从 git baseline 恢复，要求仓库干净且
  依赖 git；通用产品不应假设控制仓库操作权限（远程/只读/多分支）。
- **设计影响**：
  1. **初始基线确立（baseline-0）**：任务链开始时，对产物项目当前工作树做**快照**
    （内容寻址：规范化相对路径、文件类型/权限、内容哈希、包/锁文件与构建环境描述），写为
    `baseline-0`（版本固定、不可变）。确立动作**只读**产物项目（不 checkout/reset/reset --hard，
    不改仓库状态），并明确记录未提交文件；Git 仅可作为元数据来源，不作为恢复来源。
  2. **链内基线传播**：Ti 结束后若 PASS，固化为 `snapshot-i`；Ti+1 启动前恢复 `snapshot-i`
     （复制到工作目录/临时区），**不访问 git**。仓库操作（commit/push）由用户显式授权的外部动作，
     不进入链核心（与现有“无人值守期间禁止提交推送”一致并产品化）。
  3. 若用户明确要求“从仓库基线开始”，提供 `--baseline-mode=vcs` 高级选项（默认 `snapshot`）。
  4. 快照格式要可移植：规范 manifest + 内容对象；导出时可封装为 zip/tar。符号链接、大小写冲突、
    Windows 保留名、文件权限和超长路径必须在捕获时校验，无法无损恢复则 fail-close。
  5. 默认排除 `.git/`、ProofRail 自身 run/store 目录、构建缓存和用户声明的 secret 路径；排除规则、
    跳过原因和环境变量**名称**进入 manifest，秘密值不得进入快照、日志或证据包。
  6. baseline 建立后若源工作树发生外部变化，当前链不自动吸收；用户必须显式 rebase 为新链或放弃运行。
- **结论**：采纳（P0）。

### 9.5 R5：每个任务 PASS 时评审一次，取消 B 前评审

- **评估**：合理。现有 B 前评审是为了确认 A 快照可入链；链模型中“前一任务 PASS + 快照固化”
  即天然满足，无需单独评审点。
- **设计影响**：
  1. 每个任务的编译/测试/验证门禁全部成功后进入 `REVIEW_PENDING`，此时仅产生候选快照，
    尚未成为 PASS。评审门禁（gate kind=`review`）输入任务证据包（变更清单、门禁结果、
    产物哈希），输出 `approve` / `reject` / `waive`；只有接受后才原子发布 `snapshot-i`
    并把任务标记为 `PASSED`。拒绝进入修复或终止，不得供下一任务使用。
    2. 评审模式为 `review=manual|policy`：
      - `manual`：每任务要求独立用户批准；
      - `policy`：仅由预先批准且哈希绑定的确定性风险策略产生结论，不能由执行 agent 自批。
      配置向导可按 profile 建议模式，但 run manifest 必须展开为上述 wire 值，不保留 `auto|hybrid` 别名。
  3. 评审记录（review receipt）作为证据写入链档案，与任务快照捆绑；`waive` 必须记录授权主体、
    原因、策略依据和有效期，不得等价于匿名自动批准。
- **结论**：采纳（P0）。

### 9.6 R6：跨平台、多编辑器、多 harness、多 AI、按规则切换模型

- **评估**：方向正确；首版按“可移植核心 + 现有环境适配器”实现，避免一次性铺开。
- **设计影响（分层）**：
  1. **运行环境**：核心引擎与 CLI 按平台发布单二进制（建议 Go），桌面依赖（VS Code/聊天）
    通过适配器注入；S1 正式支持 Windows 11 amd64，同时在 Linux amd64 CI 验证核心可移植性；
    S2 将 Linux amd64 升为正式支持，macOS 视资源排期。
  2. **编辑器**：适配器接口 `editor-adapter`（VS Code 首版；CLI 为无编辑器模式）。
  3. **harness**：`harness` = 语言/项目模板，声明 build/test/verify 命令与产物约定；
     核心只消费 harness 结果证据（见 9.12）。
  4. **多 AI 接入**：`agent-adapter` 协议（票据 JSONL + 结果回执），首版：
     - `copilot-chat`（IPC 投递，见 9.7）；
     - `cli`（`prfrail agent run` 直连，供任何支持标准输入/输出的代理/模型）。
  5. **模型选择**：`model-policy`（任务、任务内阶段粒度的模型/档位映射与切换规则）：
     - 静态声明（初始）：`tasks[i].model=high|standard|lite` 或显式模型名；
     - 运行时切换（P1）：按结果质量/成本/失败指纹规则自动调整（如首错重现次数阈值），
       切换记录入证据；
     - 前端：策略存入 chain-file（用户可预设），模型详情由适配器解析。
     - 任何 fallback 必须预授权并满足数据驻留、工具能力和成本上限；无合规模型时暂停，
       不得静默改用另一提供方或降低评审等级。
- **结论**：采纳（P0 现有环境 + CLI；P1 多平台/多 AI/模型策略）。

### 9.7 R7：仅保留 IPC 投递，不引入 AHK 等兜底

- **评估**：同意。IPC 稳定成熟；AHK/剪贴板/编辑器注入属于 GUI 自动化，脆弱且不可审计。
- **设计影响**：
  1. 代理会话协议只定义两种通道：**IPC**（首版，VS Code 扩展内）与**文件队列**
     （跨进程、无 IDE 场景，结构化 JSONL + 回执，等价 IPC 语义）。
  2. 明确不支持：AHK、键盘模拟、剪贴板注入、窗口焦点控制；不再作为渠道进入 schema 或文档。
  3. IPC 与文件队列共享同一票据 ID/回执协议，可无缝互操作。
  4. IPC 指 ProofRail 与宿主 adapter 之间的有版本本地协议，不承诺调用未公开的编辑器内部 API；
    Copilot Chat 的具体接入须通过 S0 capability spike，失败时不降低到 GUI 自动化。
- **结论**：采纳（P0；文件队列作为跨平台通道纳入）。

### 9.8 R8：是否建立独立 AI 聊天系统？

- **评估结论**：**首版不需要独立聊天系统**。理由：
  - 聊天 UI/会话/身份/模型计费是独立工程域，重投入且与核心差异化（证明与护栏）无关；
  - 现有 VS Code Copilot Chat 已满足“人 + 代理”的交互载体；
  - 独立系统与“多编辑器、多 AI 接入”目标互相冲突（每接入一套就得再维护一个 UI）。
- **建议定位**：ProofRail 提供**代理会话协议**（adapters），聊天 UI 由宿主提供；
  只实现一个最小 CLI 会话工具（`prfrail agent`）作为无 IDE 场景的兜底入口。
- **上下文连续性**：不自建聊天系统不等于丢失任务上下文。引擎持久化版本化的 `context envelope`
  （任务契约、父快照、已确认决策、最新证据、未决票据、预算和允许工具），每次投递只传最小必要引用；
  adapter 可重建会话，模型更换或 IDE 重启不得改变事实来源。模型自由文本不作为权威状态。
- **后续候选**：若未来出现“无宿主、纯终端”市场，再评估 TUI/本地 Web 会话（P2，非承诺）。
- **结论**：不建独立聊天系统（P0）；保留 adapter 扩展点（P0）。

### 9.9 R9：可视化——三个独立终端窗口 vs 一体化设计

- **评估**：推荐**一体化优先，窗口化仅作诊断模式**。三窗口割裂、难审计、难回放；
  产品体验要求“一个入口看全局”。
- **设计影响**：
  1. 主形态：**单进程一体化工控台**：
     - `prfrail run`：前台 TUI（进度、当前任务、门禁结果、票据摘要、日志流）；
     - `prfrail serve`：本地 Web 控制台（可选，便于远端/多终端/复盘）；
     - 监控（guard/tickets/dispatch）为**内嵌后台服务**，不占独立窗口。
  2. 日志与证据：统一归档到链 run dir；TUI/Web 提供“时间线 + 证据链接”视图
     （任务 → 门禁 → 票据 → 评审 → 快照）。
  3. 兼容诊断模式：`--window-mode=legacy` 保留多窗口拆分（调试 only，非默认）。
  4. 首版（P0）：TUI 单窗口；Web（P1）；legacy（仅测试用）。
- **结论**：采纳（一体化；分步落地）。

### 9.10 R10：面向用户的可视化、低复杂度操作场景

- **评估**：合理。现有 start-file 键值庞杂（运行、监控、投递、恢复、预算等交错），
  不适宜用户手工维护。
- **设计影响**：
  1. 配置分层（可覆盖，schema 校验）：
     - `chain-file`（用户主视图：任务清单、每任务目标/门禁/评审要点）；
     - `workspace.toml`（环境适配：路径、工具链、远程主机、代理连接）；
     - `profiles/`（场景预设：`minimal`、`standard`、`strict`，封装批量默认键）；
     - `runtime-state/`（机器回填，用户不编辑）。
  2. 交互流程：`prfrail init`（向导生成链）→ `prfrail validate`（schema/预检）→ `prfrail run`
     （单命令）→ 控制台查看；高级字段仍可手改但默认隐藏。
  3. 派生键（心跳、投递、恢复）由引擎自动生成，不再放进用户配置；
     现 start-file 键值迁移到内部 state，仅保留少量公共可见键。
- **结论**：采纳（P0 配置分层 + 向导；P1 图形向导）。

### 9.11 R11：支持其它语言产品的开发

- **评估**：可行，是通用产品必然要求；核心与语言解耦，靠 harness 模板扩展。
- **设计影响**：
  1. 任务定义不含语言假设；语法/构建/测试/黄金均为钩子。
  2. S1 内置 `generic`、`c` 与 `go` harness：`generic` 提供任意命令式门禁，`c` 由 whois
    实践提炼，`go` 同时服务 ProofRail 自托管（R19）。
  3. 后续 harness（P1/P2）：`python`、`java`、`node`、`dotnet`——每个是
     “模板 + 门禁示例 + 文档”，不进入核心。
- **结论**：采纳（P0 generic + c + go；P1 更多语言包）。

### 9.12 R12：门禁/编译/验证采用钩子方式调用

- **评估**：必须。这是“验证阶段可插拔”的正式化，也是多语言支持的通道。
- **设计影响（gate hook 协议，v1）**：
  1. 钩子分类：`precheck`（环境）、`build`、`test`、`verify`（黄金/契约）、`review`、`cleanup`；
     每类可多钩子，按序执行。
  2. 钩子定义：`{id, kind, executable|container, args[], cwd, envAllowlist, onFail,
    artifactGlobs, timeout, resourceLimits, networkPolicy}`；禁止把未经转义的单字符串交给 shell。
    核心执行并收集：退出码、stdout/stderr 摘要、产物哈希；全部进入任务证据包。
  3. 失败策略：`fail-stop`（默认）、`warn`、`retry(n)`、`manual`。
  4. 钩子运行在快照恢复后的隔离工作区，不接触核心源码/状态库；继承环境变量采用显式白名单，
    标准输出和产物在归档前执行秘密扫描与大小限制。
  5. 与“可证明写入”一致：钩子产出文件亦做哈希并绑定。
  6. shell、容器与远程执行是不同 runner；每个 runner 声明能力，任务在启动前完成 capability preflight，
    不支持的隔离能力不得降级运行。
- **结论**：采纳（P0）。

### 9.13 R13：AI 按任务定义在前后编制生成门禁/验证脚本并自动挂载

- **评估**：可行且是较高级价值点，但**有安全边界**，需分级：
  - 场景 A（生成模板/命令拼装）：由 AI 从 harness 模板生成“参数化钩子命令”，低风险；
  - 场景 B（生成完整可执行脚本）：需沙箱、静态检查与人工/自动评审，高风险。
- **设计影响**：
  1. 任务定义钩子支持 `generated=true` + `template` + `spec`（需求描述、输入/输出约定、
     允许使用的工具白名单）；未生成/校验失败时任务不进入执行。
  2. 生成流程：代理任务（低风险档）→ 产物落 `generated/`（任务 run dir）→ **钩子校验**
    （语法检查、模板一致性、依赖锁定、危险能力扫描）→ 独立评审 → 挂载并绑定哈希。
  3. 安全约束：生成物只在隔离工作区执行；禁止网络出口（默认）；禁写核心源码与配置；
     产物全部进证据包；策略 `allow-generated-hooks=true|false`（默认 false）。
  4. 生成器、校验器与执行器必须是不同权限主体；禁止“生成自己的校验规则并自行批准”。
  5. 首版仅支持场景 A；场景 B 列入 P2（依赖沙箱与评审基础设施）。
- **结论**：采纳（P0 场景 A；P2 场景 B）。

### 9.14 R14：分阶段迭代实施

- **评估**：必须。依据依赖、风险与产品边界制定**实施阶段 S0–S3**（详见第 14 节，
  与本节“优先级 P0–P2”不同维度）：
  S0 规格与领域模型 → S1 核心任务链（可配置 step/基线/快照/评审/钩子/Go 自托管/TUI/配置分层） →
  S2 语言与平台扩展（多 harness、Linux CLI、Web 控制台、模型策略） →
  S3 高级能力（生成钩子场景 B、多编辑器适配、inception 工作流）。
- **结论**：采纳（详见第 14 节；该节是本文的正式实施路线图）。

### 9.15 R15：采用 Go 技术栈、TUI 与标准开发环境

- **评估**：合理。Go 的单二进制、交叉编译、并发与进程管理能力适合实现可移植核心；TUI 可作为
  首版一体化控制台，VS Code + `golang.go`、`gopls`、`dlv` 可组成标准维护环境。
- **边界**：跨平台交付仍按 `GOOS`/`GOARCH` 生成目标专属二进制；任务所需工具链由 harness 管理，
  不能把“ProofRail 无运行时依赖”误解为“被编排项目无工具依赖”。
- **结论**：采纳（P0/S1；详细技术与发布约束见第 16.1 节）。

### 9.16 R16：CLI 主产品、VS Code 扩展与 Web 控制台可选

- **评估**：合理，且与多编辑器、多 AI 目标一致。核心能力必须能在无 IDE 环境完整运行，编辑器和
  Web 只提供同一控制 API 的增强视图，不能形成独占执行路径。
- **设计影响**：S1 交付 CLI/TUI 单二进制和可选 VS Code 接入；Web 控制台按 S2 推进。安装、升级、
  schema 兼容与历史证据只读验证均由核心 CLI 负责。
- **结论**：采纳（P0/S1 核心 CLI；P1/S2 可选界面；详见第 16.2 节）。

### 9.17 R17：实施前建立完整文档基线

- **评估**：必须。ProofRail 把任务定义、状态机、安全边界和证据协议产品化，若先编码后补规范，
  将无法证明实现与既有约束等价。
- **设计影响**：S0 先完成产品、架构、Schema、快照/证据、钩子、票据/修复、代理、安全、操作、测试
  与迁移文档；每份规范提供机器可验证示例，并由第 17 节 readiness gate 阻断未就绪实现。
- **结论**：采纳（P0/S0；完整清单见第 16.3 节）。

### 9.18 R18：每个 D/V 轮次可配置编码、编译、验证或无操作

- **评估**：合理，是从 whois 固定 D/V 流程走向通用产品的必要能力；但 D/V 只作为 whois
  harness 的显示标签，不进入核心 schema。核心概念统一为有序 `steps[]`。
- **设计影响**：
  1. 每个 task 包含一个或多个 step；step 显式声明 `kind=code|build|verify|noop`，也可通过多个
    step 组合“编码后编译再验证”。数量与顺序由任务定义决定，不预设 D1–D4/V1–V4。
  2. `code` 调用 agent adapter 并产生候选变更；`build`、`verify` 调用 gate runner；`noop`
    不启动代理或命令，但必须声明 `reason`，并产生可审计 receipt。
  3. 每个 step 可独立配置 runner、模型策略、hook、超时、预算、失败策略和产物；task 级配置
    只提供默认值，step 显式值优先，最终有效配置写入 run manifest。
  4. 空 `steps[]`、未知 kind、隐式跳过以及用成功命令伪装 noop 均为 schema 错误。`warn` 结果不等于
    PASS；只有任务策略显式允许的非阻断 step 才可继续。
  5. whois 迁移包可把 D1–D4/V1–V4 映射为 step label，并为每轮选择 `code/build/verify/noop`；
    兼容映射不得改变通用状态机和证据协议。
- **结论**：采纳（P0/S1）。

### 9.19 R19：支持 Go 产物并由 ProofRail 构建/验证自身

- **评估**：可行且应实施。ProofRail 本身是 Go 项目，若不能可靠编排 Go 构建与验证，其通用性
  和产品可信度都不足；因此 Go harness 从 S2 提前到 S1，并作为第二个 dogfooding 场景。
- **设计影响**：
  1. S1 内置 `go` harness：`gofmt`/`go vet`（策略可选）、`go test`、`go build`、race test
    （支持的平台）、跨平台 `CGO_ENABLED=0` 构建、二进制启动冒烟与证据采集。
  2. ProofRail 仓库维护自己的 chain-file，用稳定已发布版本 `N`（seed/host）建立快照并执行任务，
    构建候选版本 `N+1`；候选不得覆盖正在运行的 host 二进制。
  3. 候选 `N+1` 必须在新进程和隔离 run/store 中重放固定验收链，并与 `N` 的规范结果做兼容比较；
    schema、receipt、恢复和 fail-close 黄金样例由独立测试程序或 Go 测试判定，不能由候选自报 PASS。
  4. 发布采用“两代信任”：`N` 编排并验证 `N+1`，固定 commit、GitHub CI 与人工发布门禁独立于候选；
    `N+1` 至少完成一次 clean-room 自托管重放后才可发布。首个 `N` 由常规构建与人工审计建立 bootstrap trust。
  5. 自托管失败只阻断候选发布，不得破坏 seed、当前正式二进制、baseline 或历史证据。
- **结论**：采纳（P0/S1，渐进自托管，不采用候选单独自证）。

### 9.20 R20：单个任务支持多种编程语言协同开发

- **范围澄清**：这里的“多语言”专指 C、C++、Go、JavaScript/TypeScript、Python、Java、C# 等
  **编程语言**，不是界面或文档的自然语言国际化。目标对象是由多种编程语言源码共同构成的同一个
  产品/仓库；这些源码既可以位于多个子工程，也可以混合存在于同一目录树。
- **评估**：可行，并且与 R11 不同。R11 解决“ProofRail 能分别服务 C、Go、Python 等单语言项目”；
  R20 解决“同一个 task 同时修改、构建和验证同一产品内的多种编程语言源码”。典型场景包括
  C 核心 + JavaScript 控制台 + Python 工具、Go 服务 + TypeScript 前端、C 核心 + Python 绑定。
- **阶段决策**：
  1. **S1 打基础（P0）**：核心 schema、快照、target、step、证据和回滚不得假设单一语言；允许
    一个 task 声明多个 component，每个 component 绑定自己的 harness。先完成 C+Go 双语言
    契约样例，证明核心不会阻止多语言任务，但不承诺完整产品体验。
  2. **S2 正式交付（P1）**：提供组合 harness、组件依赖图、按组件工具链预检、跨组件门禁编排、
    统一 UI 和正式多语言验收矩阵。S2 才将“单任务多语言”列为稳定支持能力。
- **设计影响**：
  1. workspace 定义 `components[]`：component 是产品的逻辑边界，不等同于语言。每项包含稳定 ID、
    相对 root、一个或多个 language scope/harness binding、工具链约束、输入/产物和依赖。多种语言
    可共享同一 component/root，但可写 target 必须由 glob 或显式文件集唯一归属；重叠写入 fail-close。
  2. step 通过 `components[]`、`languageScopes[]` 或 target 选择器声明作用域。一次 code step 可同时
    修改 `.c`、`.js`、`.py` 等文件，也可拆为多个有依赖的 code step；build/verify 根据依赖图拓扑
    排序，循环依赖在预检阶段 fail-close。
  3. 快照、候选、评审和回滚仍以整个 task 为事务边界：任一阻断型组件门禁失败，所有语言的候选
    都不得发布为后续基线，禁止只接受“通过的那一半”。
  4. 共享协议、生成代码和锁文件必须声明权威源与生成方向。例如先验证 OpenAPI/protobuf，再生成
    客户端，最后分别构建服务端与客户端；禁止两个 harness 同时拥有同一生成物。
  5. context envelope 按 step 提供涉及组件的最小上下文，同时保留跨组件接口契约；模型策略可按
    组件覆盖，但一次 task 的最终评审必须看到聚合 diff、全部门禁和依赖关系。
- **最小验收**：使用至少一个包含三种编程语言（建议 C + JavaScript + Python）的产品样例，在同一
  task 修改三类源码并运行各自门禁及产品级集成验证；验证依赖顺序、工具链缺失预检、单语言失败
  整任务阻断、整体恢复、聚合证据和任务后评审。
- **结论**：采纳（S1 架构预留与契约样例，P1/S2 正式支持）。

### 9.21 R21：任务执行中的交互式开发

- **范围澄清**：交互式开发是指某个代码步骤必须由人实时参与，例如使用调试器逐步执行、操作 GUI、
  在 REPL 中试验、观察硬件/设备反馈，或根据运行结果反复修改。它不同于普通命令偶然弹出确认、许可、
  密码或 MFA 提示；后者默认属于未声明输入，必须 fail-close，不能把无人值守进程无限挂起。
- **评估**：应支持，但必须是显式的人机协作模式，而不是无人值守流程的隐式旁路。完全自动化并非每类
  工程任务都现实；受控暂停和人工接管比模拟键盘、自动回答提示或让后台命令永久等待更安全。
- **执行模式**：保持 `kind="code"`，增加 `execution="autonomous|supervised|manual-handoff"`：
  1. `autonomous`（默认）：代理独立执行；任何未声明交互提示都停止当前 step。
  2. `supervised`：代理继续操作，人通过受控会话实时观察、回答非秘密问题或指导；S2 提供完整体验。
  3. `manual-handoff`：ProofRail 在原子边界暂停，将当前隔离 run-workspace 和 handoff pack 交给操作员；
     操作员可用 IDE、调试器、GUI 或 REPL 修改，完成后显式归还控制权。S1 必须支持此模式。
- **交接协议**：
  1. 进入交接前停止该 step 的受管写进程，刷新 journal，记录工作区 manifest，并把 task/step 转为
     `WAITING_FOR_OPERATOR`；不得在代理仍写入时授予人工写租约。
  2. handoff pack 至少包含目标、允许写入范围、当前 diff、复现/启动命令、已知失败、禁止事项、预算、
     到期时间和返回条件。操作员只获得 run-workspace，不直接修改 baseline、snapshot/store 或核心状态。
  3. 同一工作区同时只能有一个写租约。人工接管期间自动 agent/hook 不得写入；断线或租约到期只会
     暂停并要求重新确认，不能自动假定工作完成或把租约转给另一主体。
  4. 操作员以 `complete`、`abort` 或 `request-agent` 结束交接。`complete` 后引擎重新扫描 manifest、生成
     聚合 diff、检查越界/秘密/未知进程并运行该 step 规定的全部 build/verify；人工声明不等于 PASS。
  5. `request-agent` 产生新 attempt，并把人工确认的实验结论写入 context envelope；禁止把未经确认的
     REPL 历史、临时文件或自由文本直接提升为权威任务定义。
- **输入与秘密**：公开、有限选项的非秘密问题可由 TUI/Web 转为结构化 prompt receipt；密码、token、
  MFA 和私钥口令只能由用户直接输入受控终端或外部凭据提供方，ProofRail 不记录值、不经模型中转。
  需要秘密输入的命令必须声明 `inputPolicy="secret-direct"`；无安全终端能力时暂停，不降级为日志输入。
- **证据边界**：默认记录交接主体、时间、命令元数据、文件前后哈希、最终 diff 和门禁结果，不默认录制
  键击、屏幕、REPL 全量内容或秘密。若合规要求会话录制，必须单独授权、脱敏并声明保留期限。
- **阶段决策**：S1 交付 `manual-handoff`、结构化非秘密 prompt、租约/超时/恢复和 CLI/TUI 操作；S2
  交付 `supervised` 实时协作、IDE/Web 会话代理和远程 PTY。GUI/硬件自动化不进入核心，仍由项目 harness
  提供并受相同隔离和证据策略约束。
- **最小验收**：覆盖人工修改后成功归还、越界写入、未声明 prompt、秘密输入、操作员离席/断线、租约
  冲突、人工终止、归还后门禁失败和崩溃恢复；任何异常均不得发布候选快照或推进下一 task。
- **结论**：采纳（P0/S1 受控人工交接；P1/S2 实时监督协作）。

### 9.22 R22：同一任务协同修改代码与文档

- **评估**：可以且应作为基础能力支持。README、API 规范、架构决策、迁移说明、配置参考和发布说明
  往往是代码变更契约的一部分；把文档留到任务外处理会造成实现与说明漂移。文档不是特殊旁路，而是
  与源码、测试、配置并列的一等 target，进入同一 run-workspace、候选快照、证据包和任务后评审。
- **任务表达**：
  1. target 增加 `class="source|test|config|documentation|generated"`。一个 `code` step 可同时声明代码与
     文档 target，也可使用有序的多个 code step；无论怎样拆分，task 仍是原子接受和回滚边界。
  2. task 可声明 `documentationPolicy="required|if-affected|optional|forbidden"`。默认 `if-affected`：
     由显式 impact rule 判断，不依赖模型自由猜测；公共 API、CLI、配置 schema、输出契约和部署行为等
     变化必须绑定对应文档 target。`required` 要求产生有效文档 diff；`forbidden` 适用于纯生成/冻结任务。
  3. impact rule 使用稳定 target/tag 映射，例如 `public-api -> docs/api/**`、
     `cli-contract -> README.md + docs/usage/**`。规则命中而文档未更新时，checker 在构建前 fail-close；
     若确认无需更新，只能通过带主体、原因和有效范围的 review waiver 处理，不得静默跳过。
- **文档门禁**：按文档类型组合格式/lint、内部链接和锚点、引用文件存在性、代码片段编译或执行、
  CLI `--help`/schema 示例一致性、术语/版本号及生成物新鲜度检查。拼写与风格可为 warn；错误命令、
  失效链接、过期契约或生成文档漂移应为阻断项。文档门禁失败与代码门禁失败采用相同修复预算和证据协议。
- **权威源规则**：生成文档必须声明 source-of-truth、生成器和输出 target；代理修改权威源后执行生成 hook，
  不得手改生成物冒充同步。若文档本身是权威规范（如 OpenAPI/JSON Schema），则先改规范，再按依赖图生成
  代码并验证兼容性。双向都可支持，但同一关系必须只有一个权威方向，避免循环覆盖。
- **评审与证据**：任务评审展示按需求/影响规则分组的代码 diff、文档 diff、生成关系和全部门禁结果，
  而非把文档作为附件隐藏。任一阻断型代码或文档门禁失败，整个候选快照不得接受；下一 task 只能消费
  代码与文档一致的已接受快照。
- **阶段决策**：S1 交付 documentation target class、显式 impact rule、常用文档 hook、生成物新鲜度和
  聚合评审，属于 P0；S2 增加基于 AST/schema/diff 的影响规则助手和 AI 语义漂移提示，但提示不能单独
  判定 PASS，属于 P1。
- **最小验收**：覆盖同一步骤同步修改代码/文档、分步骤修改、代码已改但必需文档缺失、文档示例失效、
  手改生成文档、合法 waiver、文档失败整体回滚，以及恢复后代码与文档仍来自同一父/候选快照。
- **结论**：采纳（P0/S1 基础协同与强门禁；P1/S2 智能影响分析）。

### 9.23 暂不纳入清单（明确纪律）

以下内容在本轮明确**不纳入**首版设计，避免复杂度失控：

- 产物需求/规划/测试方案等前期要素（R2，P2 候选）。
- 独立 AI 聊天系统（R8）。
- AHK/剪贴板/键盘模拟等 GUI 兜底投递（R7）。
- 全自动跨仓库 CI 集成（保留手动触发与显式外部命令）。
- 任务执行中的实时模型热迁移（先支持静态/切换规则，不做运行时“自我换脑”重排）。

### 9.24 R1–R22 需求追踪矩阵

本表是范围审计入口；详细设计以“规范落点”为准。`P` 表示重要性，`S` 表示计划交付阶段。

| 需求 | 决策 | P/S | 规范落点 | 最小验收证据 |
|---|---|---|---|---|
| R1 独立通用产品 | 采纳 | P0/S0 | 1、9.1 | 核心 schema 无 whois/A/B/D/V 专名 |
| R2 全执行流程 | 链内全流程采纳，前期工程暂缓 | P0/S1；P2/S3 | 1.1、9.2、10 | 从 baseline 到最终报告可重放 |
| R3 任意任务数 | 采纳 | P0/S1 | 9.3、10 | 3 项以上任务链通过暂停/恢复测试 |
| R4 快照基线隔离 | 采纳 | P0/S1 | 9.4、10.4 | 无 Git 写操作完成基线传播与恢复 |
| R5 任务后评审 | 采纳 | P0/S1 | 9.5、10.2 | 拒绝评审不能发布快照或推进任务 |
| R6 跨平台/多端/多 AI/模型策略 | 分阶段采纳 | P0–P1/S1–S3 | 9.6、11、14 | adapter 契约测试；平台矩阵通过 |
| R7 IPC，不使用 GUI 注入 | 采纳 | P0/S1 | 9.7 | IPC/文件队列回执一致；无 AHK 路径 |
| R8 独立聊天系统 | 不采纳；持久上下文采纳 | P0/S1 | 9.8 | IDE 重启后可由 context envelope 恢复 |
| R9 一体化可视化 | 采纳 | P0/S1；P1/S2 | 9.9、13 | 单 TUI 展示任务/门禁/票据/日志 |
| R10 低复杂度配置 | 采纳 | P0/S1 | 9.10、13 | 向导生成最小配置且无运行时派生键 |
| R11 多语言 | 采纳 | P0/S1；P1/S2 | 9.11、14 | S1 generic/C/Go；S2 再加一种非 C 示例 |
| R12 门禁钩子 | 采纳 | P0/S1 | 9.12、12 | runner 契约、超时、隔离与证据测试 |
| R13 AI 生成钩子 | 模板化采纳，任意脚本暂缓 | P0/S1；P2/S3 | 9.13、12 | 生成/校验/批准职责分离 |
| R14 分阶段实施 | 采纳 | P0/S0 | 6、14 | 每阶段满足 exit gate 后才能推进 |
| R15 Go/TUI/开发环境 | 采纳 | P0/S1 | 4、9.15、16.1 | 纯 Go 构建、测试与 TUI 原型通过 |
| R16 CLI 主产品、扩展可选 | 采纳 | P0/S1；P1/S2 | 9.16、13、16.2 | 无 VS Code 可完成全流程 |
| R17 实施前文档 | 采纳 | P0/S0 | 9.17、16.3、17 | S0 readiness gate 全部通过 |
| R18 step 操作可配置 | 采纳 | P0/S1 | 9.18、10.1、13、16.4 | 混合 step 链及显式 noop 契约测试通过 |
| R19 Go 与安全自托管 | 采纳 | P0/S1 | 9.19、14、16.5 | seed 构建候选并完成 clean-room 重放 |
| R20 单任务多种编程语言 | 分阶段采纳 | P0/S1 基础；P1/S2 正式 | 9.20、13、14、16.6 | 三语言产品任务的编排、整体验收与回滚通过 |
| R21 交互式开发 | 分阶段采纳 | P0/S1 交接；P1/S2 实时协作 | 9.21、10.3、13、14、16.7 | 人工接管、归还复检、秘密输入和断线恢复通过 |
| R22 代码与文档协同变更 | 分阶段采纳 | P0/S1 基础；P1/S2 智能分析 | 9.22、10、13、14、16.8 | 必需文档缺失阻断，代码/文档整体评审与回滚通过 |

---

## 10. 核心领域模型：任务链 + 快照基线

### 10.1 领域词汇表

本节只列核心领域对象及 whois 映射；通用工程术语、缩略语和推荐中文译法统一见第 18 节。

| ProofRail 概念 | 定义 | whois 对应（仅示例） |
|---|---|---|
| `chain` | 有序任务列表（T1…Tn）与全局配置 | A/B 会话 |
| `task` | 链内执行单元（输入快照 → 有序 steps → 评审 → 输出快照） | 一个 A 或 B |
| `step` | task 内有序操作单元，kind 为 code/build/verify/noop | 一个 D/V 轮次的操作 |
| `component` | 产品内具有逻辑边界、源码作用域和依赖的工程组件；不等同于一种语言 | whois 无直接对应 |
| `target class` | source/test/config/documentation/generated 等目标类别，决定适用的所有权与门禁 | whois target kind 的泛化 |
| `baseline-0` | 链启动时对产物项目当前源码树的内容寻址快照（与仓库隔离） | A 的仓库基线恢复 |
| `snapshot-i` | Ti PASS 后固化的源码/产物快照 | B 启动所用 A 成功快照 |
| `gate hook` | 可插拔验证（环境/编译/测试/契约/评审），返回结构化证据 | Step47/CIDR/Golden |
| `evidence pack` | 任务证据包（变更、门禁结果、产物哈希、票据、评审receipt） | artifact 目录 + summary |
| `agent session` | 代理通道与回执协议（IPC / 文件队列 / CLI） | chat sender + dispatch |
| `chain state` | 运行期状态（引擎自动维护，用户不直接编辑） | start-file run 字段 |

### 10.2 链执行协议

```text
prfrail init <workspace>          # 向导：生成 chain-file + workspace 配置
prfrail baseline snapshot        # 确立 baseline-0（只读产物项目）
prfrail run <chain-file>          # 顺序执行 T1..Tn
  ┌─ Ti 开始：恢复 snapshot-(i-1)
  ├─ 执行：按序运行 steps[]（code/build/verify/noop）
  ├─ 技术通过：生成候选快照 → 评审(manual/policy)
  ├─ 评审接受：原子发布 snapshot-i + PASS receipt
  │    FAIL：证据包 + 票据（修复循环，遵守预算/边界，fail-close）
  └─ Ti+1 …
prfrail report <run-dir>          # 汇总链结果与证据链接
```

关键不变式：

1. 任何 Ti 只操作“快照工作区”，不触碰产物仓库状态（默认）；仓库写入仅由用户显式外部动作。
2. 每任务输出（源码+产物+证据）以哈希绑定；已发布快照与 receipt 不可变，候选快照不可被后续任务引用。
3. 首错即停 + 单任务边界 + 编辑边界矩阵 + 停机门禁继续生效，仅作用域从“D 轮”变为“任务内步骤”。
4. 取消“B 前评审”；每任务 PASS 评审一次（9.5）。

### 10.3 状态机与恢复设计来源（规范已迁移至契约 §2.1）

链状态：`CREATED → BASELINED → RUNNING ↔ PAUSED → COMPLETED|FAILED|CANCELLED`。任务状态：

```text
PENDING → PRECHECK → STEPS_RUNNING ↔ WAITING_FOR_OPERATOR → REVIEW_PENDING → PASSED
         ↘ FAILED → REPAIR_PENDING → STEPS_RUNNING
         ↘ CANCELLED
```

每个 step 独立记录 `PENDING → RUNNING ↔ WAITING_FOR_OPERATOR → PASSED|FAILED|CANCELLED`；`noop`
不进入 `RUNNING`，而是 `PENDING → NOOP_RECORDED`。`code` 可细分代理投递、人工交接、应用和变更捕获，
`build/verify` 可细分各 hook，但这些是 step 内部事件。只有全部阻断型 step 达到成功终态，task 才能评审。

- 每次状态转换以 append-only event 先落盘，再更新可重建的状态投影；事件含 run/task ID、前后状态、
  单调序号、时间、主体、输入证据哈希和原因。
- 每个 run 仅允许一个持锁写者；锁带进程身份与租约。接管前必须证明旧写者失效，并记录 takeover receipt。
- 崩溃恢复从事件日志和 journal 重放：未完成的原子写按 journal 完成或回滚；结果不确定时进入
  `PAUSED`/`REPAIR_PENDING`，禁止猜测成功、重复投递代理请求或发布候选快照。
- `pause` 在当前原子步骤边界生效；`cancel` 先停止受管进程，再归档证据。强制终止必须标为
  非正常取消并在下次运行前通过工作区一致性检查。
- 人工交接是一种带写租约的可恢复暂停，不是脱离状态机的外部编辑。归还后必须重新捕获工作区 manifest
  并执行越界检查和既定门禁；无法证明独占写入或工作区一致性时保持 `PAUSED`。
- 恢复与重跑必须复用原 task ID 并增加 attempt；每次 attempt 独立计费、留证和计算失败指纹。

### 10.4 快照、存储与保留

- `baseline-0`、已接受任务快照和证据包采用内容寻址对象 + 不可变 manifest；状态数据库只存引用。
- 写入使用临时对象、校验、原子重命名三步；发布 receipt 必须绑定父快照、任务、候选和证据根哈希。
- 默认保留 baseline、全部已接受快照、最终报告和失败证据；中间构建产物与候选快照按 profile 设置 TTL。
- 垃圾回收只能删除无引用且超过保留期的对象，先生成 dry-run 清单；审计保留锁定对象不可删除。
- `prfrail verify-store` 定期校验哈希与引用完整性；损坏对象隔离并阻断依赖它的恢复或后续任务。
- 存储配额在任务开始前估算、运行中观测；空间不足必须在安全边界暂停，不得静默裁剪证据。

### 10.5 运行工作区与变更模型

`baseline-0` 的来源目录默认只读；引擎从父快照物化独立 `run-workspace`，AI、hook 和构建进程只在其中
工作。任务失败可丢弃该目录，任务接受后才把其规范化内容发布为新快照。VS Code adapter 应打开该运行
工作区，而不是让代理直接编辑用户原始目录。

ProofRail 支持两种明确标注的变更模式：

1. **managed-change-set**：代理提交版本化 change-set，由 checker 完整预验证后经 journal 原子应用；
  适用于可结构化表达的确定性修改，提供最强的逐写入证明。
2. **isolated-workspace**：代理工具可直接修改可丢弃的运行工作区；引擎记录文件系统前后 manifest、
  完整 diff、进程与门禁证据。它证明“候选与接受过程”，不虚假声称每次 IDE 写入都是原子操作。

S1 两种模式都可用，默认按 adapter 能力选择并在 run manifest 固化。`in-place` 编辑原始目录不属于
标准流程；若未来提供兼容模式，必须显式高风险确认、预制可恢复快照且不得用于 strict profile。

---

## 11. 系统架构

```mermaid
flowchart LR
  U[用户] -->|init/run/console| CC[prfrail CLI/TUI]
  CC --> CORE[Chain Engine 核心]
  CORE --> TD[任务定义 schema + checker]
  CORE --> BS[基线/快照存储 snapshot-store]
  CORE --> GH[Gate Hook 运行器]
  CORE --> TK[Ticket/状态机 + 修复事务]
  CORE --> AD[Agent Adapter 层]
  AD -->|IPC| VSC[VS Code/Copilot Chat]
  AD -->|文件队列| CLI[_任何代理/CLI]
  CC --> WEB[prfrail serve（可选 Web 控制台）]
  CORE --> EV[证据/评审归档]
```

- **Chain Engine**：单写者持久协调器（状态机、进程、锁、租约、恢复），不感知语言与编辑器。
- **Gate Hook 运行器**：消费任务定义的钩子声明，执行并归一化证据（9.12）。
- **Taskdef**：schema 校验与静态 checker（继承现有 Vx 检查器设计：顺序语义、幂等、断言），
  语言无关。
- **Snapshot Store**：内容寻址存储（默认本地 `out/prfrail/snapshots/`，后续支持远端/对象存储）。
- **Agent Adapter**：协议化（票据 + 回执），IPC/文件队列/CLI 三通道，首版 IPC + 文件队列。
- **Tickets/修复事务**：按现有候选事务模型提炼，但 `candidate/validate/promote` 对象从
  “任务定义”泛化为“任务产物（含任务定义、生成钩子、补丁）”。

架构边界：CLI/TUI/Web 属于控制面，只能经 Chain Engine 命令 API 改变状态；hook、agent 与受管
进程属于执行面，只能写各自隔离的工作目录和 outbox。事件日志、对象存储和 receipt 属于证据面，
执行面无权覆写。首版为单机单用户，但 run/workspace ID、主体与协议中不得假设单用户，给后续远程
控制和多用户授权保留升级空间。

---

## 12. 安全、信任与证据模型

### 12.1 信任边界与威胁

默认不信任 AI 输出、任务仓库内容、第三方 hook、远程主机返回值和外部 adapter；本地操作系统与
ProofRail 核心二进制是首版信任根。主要威胁包括提示注入、越权文件写入、命令/参数注入、秘密泄漏、
hook 供应链替换、伪造 PASS/receipt、重放旧票据、符号链接逃逸、失控子进程、资源耗尽和日志篡改。
“本地单用户”仅简化身份部署，不取消这些边界。

### 12.2 强制不变式

1. **哈希绑定**：快照、证据包、评审 receipt、hook 和生成物均以 SHA-256/Merkle 根绑定；
  哈希证明完整性而非身份，跨主机或发布场景再叠加签名与可信时间。
2. **最小权限**：AI 只能获得 `context envelope` 与任务声明的工具；工作目录、可执行文件、网络、
  CPU/内存/时长和输出大小均受策略限制，核心状态目录不可写。
3. **停机门禁**：任何修复、恢复或快照发布前，必须用受管进程身份和新鲜终态证据确认相关进程停止；
  PID、退出码或状态文字中的任一项都不能单独证明离线。
4. **预算与指纹**：相同失败指纹、attempt、代理调用成本和墙钟预算共同限制循环；预算耗尽进入人工等待。
5. **fail-close**：证据缺失、协议版本未知、哈希/租约不一致、评审未通过或隔离能力不可用时，
  不得执行、降级、发布快照或进入下一任务。
6. **职责分离**：产生变更的主体不能单独批准自己的变更；自动评审必须使用独立规则/模型并保留策略版本。

### 12.3 凭据、隐私与供应链

- 凭据仅通过 OS 凭据库、环境注入或外部 secret provider 以引用传递；chain-file、context、日志、快照、
  crash dump 和报告不得保存秘密值。脱敏失败阻断证据外发。
- hook/adapter/harness 必须锁定版本与摘要，安装和更新显示来源、权限与校验结果；未知插件默认禁用。
- 网络默认拒绝，按 host/port/purpose 临时授权并记录；代理提供方的数据保留与训练策略由用户 profile 明示。
- 审计日志 append-only、序号连续、前后事件哈希链接；导出验证器必须能在离线环境检测缺失、重排与篡改。

### 12.4 安全验收

S1 前必须具有路径穿越/符号链接逃逸、命令注入、票据重放、receipt 篡改、锁接管、崩溃恢复、秘密脱敏、
失控子进程和磁盘耗尽测试。任何可绕过 fail-close 或让失败候选成为后续基线的问题均按发布阻断处理。

---

## 13. 用户体验与配置

### 13.1 主入口

```text
prfrail init        # 向导：语言/项目类型 → 任务链模板 → 环境 → 生成 chain-file
prfrail validate    # schema + 预检（进程/锁/工具链/远程）
prfrail run         # 单命令执行，TUI 实时进度
prfrail report      # 链报告
prfrail serve       # 本地 Web 控制台（S2）
```

### 13.2 用户可见配置（默认隐藏派生键）

```toml
[proofrail]
schemaVersion = "1.0.0"
profile = "standard"

[chain]
id = "example-chain"
name = "example-chain"

[documentation]
policy = "if-affected"

[[tasks]]
id = "task-1"
name = "实现 XX"
model = "standard"
review = "manual"

[[tasks.steps]]
id = "implement"
kind = "code"

[[tasks.steps]]
id = "verify"
kind = "verify"
hooks = ["go-test", "go-build", "cli-smoke"]

[[tasks.steps]]
id = "platform-check"
kind = "noop"
reason = "No platform-specific verification in this task"

[workspace]
agent = { channel = "ipc" }

[[workspace.components]]
id = "core"
root = "src/core"

[[workspace.components.languageScopes]]
id = "core-go"
language = "go"
harness = "go"
targets = ["core-source", "core-test"]
```

`code` step 未声明 `execution` 时默认为 `autonomous`；S1 仅在任务确有人工接管需求时显式使用
`manual-handoff`（见第 16.7 节），不作为普通链的默认配置。`supervised` 留到 S2，不进入 S1 Schema。

自 2026-09-06 的 T002 冻结起，持久对象统一使用 `schemaVersion = "1.0.0"` 形式的语义版本字符串；
解析器不得接受整数别名，避免同一输入产生不同 canonical manifest。详细兼容与 canonical 规则见
第 16.9 节。

文档协同策略位于顶层 `[documentation]` 命名空间；`policy` 给出链级默认值，任务可用
`documentationPolicy` 覆盖。`[[documentation.impactRules]]` 按 source/config target 或 tag 的变化，
确定性映射必须同步的 documentation/generated target 与验证 hook；规则必须在运行前校验并随
canonical run manifest 冻结。完整示例和生成文档的权威方向见第 16.8 节。

机器派生键（心跳、票据域、恢复预算、投递细节等）全部由引擎维护在 `chain state`，
用户无需了解（对比现有 start-file：见 9.10）。

配置权威关系：`proofrail.toml` 是用户入口；详细任务定义和 hook 使用版本化 JSON Schema；
`init/validate` 将两者解析为 canonical JSON run manifest，再绑定哈希。profile 只能提供默认值，
任务显式值优先；最终有效配置必须可由 `prfrail config explain` 展示来源。运行时状态、凭据和机器探测值
不得回写用户配置。未知字段报错，废弃字段给出迁移建议，禁止静默忽略。

### 13.3 控制台体验要求

- 默认首页直接显示当前链、任务、attempt、门禁、评审、票据和预算，不模拟多个终端窗口。
- 所有破坏性动作展示影响范围并要求显式确认；暂停、取消、接管和 waive 必须留下 receipt。
- `WAITING_FOR_OPERATOR` 视图必须显示交接目标、允许写入范围、租约剩余时间、当前 diff，以及
  `complete`、`abort`、`request-agent` 三个明确动作；不得用普通聊天消息暗示交接已完成。
- 变更与评审视图必须按 source/test/config/documentation/generated target class 分组，并显示命中的
  impact rule、未满足的文档义务和生成关系；不得把文档 diff 折叠为不可见的附属产物。
- 日志视图区分业务输出、诊断与秘密已脱敏提示；原始证据通过只读引用打开。
- TUI 必须支持键盘操作、非彩色模式、窄终端降级和机器可读 `--json` 输出；Web/VS Code 只是同一
  控制 API 的视图，不得拥有 CLI 没有的隐式执行路径。

---

## 14. 分阶段路线图

> 术语：本节 **S0–S3 为实施阶段**（何时交付）；第 9 节的 **P0–P2 为优先级**（多重要）。
> 两者正交：阶段划分按依赖与风险，优先级按价值；排程时用“优先级 × 阶段”矩阵决策。

| 阶段 | 目标 | 关键交付 | 验收标准 |
|---|---|---|---|
| **S0 规格化** | 领域模型与协议定稿 | 第 16.3 节 P0 文档包、JSON Schema、威胁模型、ADR、whois 映射样例 | 第 17 节 readiness gate 全通过；规范示例可由 validator 校验 |
| **S1 核心任务链** | 可运行的 MVP | Chain Engine、可配置 step、checker、gate runner、IPC+文件队列 adapter、快照/评审/恢复、受控人工交接、代码/文档协同门禁、generic/C/Go harness、多组件 schema、TUI、配置分层；Windows amd64 正式版 | 至少 3 个任务顺序执行；混合 step/noop、人工交接、代码+文档变更、拒评、崩溃、回滚、预算耗尽均 fail-close；必需文档缺失被阻断；双语言契约样例证明核心无单语言假设；seed 完成一次 ProofRail 候选自托管重放；全程无 Git 写操作 |
| **S2 平台与语言扩展** | 走向通用 | Linux amd64 正式支持、Python 等 harness、组合 harness、组件依赖图与正式多语言任务、实时监督协作、代码/文档影响分析助手、Web/VS Code 控制台、模型策略、远程执行抽象 | 至少一个 C+JavaScript+Python 产品任务通过各语言门禁和产品级集成验证；语义漂移提示可追溯且不自批 PASS；监督会话断线可恢复；单语言/跨组件失败均整体阻断并回滚；Windows/Linux 契约与升级测试通过 |
| **S3 高级能力** | 产品化完整闭环 | 生成钩子场景 B（沙箱+评审）、多编辑器适配、inception 工作流（需求→规划→测试要素）、多语言文档 | 独立开源发布；dogfood 与示例仓库全部接入 |

阶段门禁：每阶段结束时输出“阶段报告”（能力清单、未决项、下一步），并保持向后兼容的
协议冻结；任何跨阶段语义漂移以“等价性/契约测试”为准，禁止口头对齐。

2026-09-06 范围细化：S0 同时冻结第 19 节的演练、导出、授权、副作用、预算和生命周期契约；
S1 exit 增加该节 PC-01–PC-06 的最小验收（AT-16–AT-21），不得只完成原执行链便宣称产品可用。
S2 扩展审批/通知集成、报表和数据迁移；S3 商业化服务仅在需求验证后独立决策，不影响本地 CLI。
新增 S1 工作量须在 §17.8 重新确认预算；无授权只推进文档/规格，不自动开展实现。

范围或协议变更必须通过 ADR 更新本 RFC、追踪矩阵和测试；未满足当前阶段 exit gate 时只能继续
修复或经书面决策缩减范围，不能用“后续补齐”标记为阶段完成。

---

## 15. 治理与下一步

1. 评审本文后，将 **S0/S1 范围**固化为 v0 实施计划（含 schema 草案与
   示例 chain-file）。
2. 建立 `prfrail` 独立仓库骨架（Go 模块 + CLI 起步，含 snapshot-store 与 gate hook 原型）。
3. whois 侧保持冻结；仅当 ProofRail **S1** 可对 whois 场景产生等价证据后，再启动 shadow 迁移。
4. 对 R6 的“模型切换规则”与 R13 的“生成钩子场景 B”单独做安全评审后再进入 **S2/S3**。

设计决策采用 ADR，协议与 schema 遵循语义化版本；兼容窗口、迁移工具和废弃日期必须随发行说明公布。
核心维护者批准协议变更，安全负责人批准权限扩大，项目所有者批准阶段 exit。本文获批前不得创建
正式实现仓库或将 whois 生产流程切换到 ProofRail。

---

## 16. 专题决策：R15–R22

### 16.1 R15：Go 技术栈——编译、终端界面与 VS Code 开发环境

**评估**：可行且适合本产品；三个子问题逐一说明。

1. **需要编译吗？**
   - Go 是**编译型语言**：`go build` 为当前目标产出**单一可执行文件**；纯 Go 且关闭 cgo 时，
     Go 运行时已链接进二进制，目标机器无需另装 Go。项目 hook 所需工具仍按 harness 安装。
   - 开发期常用：`go run ./cmd/prfrail`（快速试验）、`go test`（测试）、
     `go build ./...`（产出）、`go install`（装到 PATH）。
   - 跨平台发布：交叉编译 `GOOS=windows/linux/darwin GOARCH=amd64/arm64 go build`，
     无需目标机器。
2. **能开发终端界面吗？**
   - 可以，且生态成熟：
     - 最简单的 ANSI 进度/表格可用标准库实现；
     - 成熟 TUI 框架：`charmbracelet/bubbletea`（事件驱动终端 UI，适合进度/日志流/菜单）、
       `lipgloss`（样式）、`bubbles`（输入框/列表/表格等组件）；
     - 可选本地 Web 控制台：`net/http` + `embed`（内嵌静态资源），`prfrail serve` 只需浏览器。
   - 结论：TUI（P0）与 Web（P1）都有成熟路径，不构成风险。
3. **VS Code 开发需要安装什么？**
   - **必需**（开发机）：
     - Go 工具链（[go.dev/dl](https://go.dev/dl)，或 `winget install GoLang.Go` / `choco install golang`）；
     - VS Code 官方扩展 **`golang.go`**（含 `gopls` 语言服务器、`dlv` 调试器、`gofmt`、
       `go test` 集成；首次使用按提示自动安装缺失 CLI 工具）。
   - 可选（开发/调试）：Git、Docker（构建归一化/CI）、VS Code Remote-SSH（若在远端开发）。
   - 不要求：用户目标机器安装 Go；运行时只需发行版二进制。
4. **二进制矩阵与运行时依赖（发布约定，澄清）**：
   - **交叉编译 ≠ 单文件通吃**：Go 按 `GOOS`+`GOARCH` 交叉编译，每个目标平台产出**一个专属二进制**
     （如 `prfrail-windows-amd64.exe`、`prfrail-linux-amd64`、`prfrail-linux-arm64`）。
     发布物与 whois 的“多架构静态产物矩阵”同理，按“平台 × 架构”绘制发布矩阵
    （建议 S1：windows-amd64 正式版 + linux-amd64 可移植性预览；S2：linux-amd64 正式版、
    linux-arm64 预览；后续 macOS-amd64/arm64）。
   - **每个二进制自包含 Go 运行时**：纯 Go 且 `CGO_ENABLED=0` 时，二进制内含 Go 代码、依赖与
     Go 运行时，目标机器**无需安装 Go 或语言解释器**；仍依赖目标 OS 提供的文件、网络、终端、
     证书等系统能力，任务 hook 也可能依赖项目工具链。
   - **保持纯静态的工程约束**：核心模块只使用标准库与纯 Go 依赖（避免 `cgo`）；若确需 cgo，
    该产物将依赖目标系统 libc/动态链接器，不再满足“无额外动态库依赖”。发布时默认
     `CGO_ENABLED=0` 编译，并用 `ldd`/等价工具在 CI 中校验“not a dynamic executable”。
   - **平台限定**：Windows `.exe` 仅 Windows 可运行、Linux 二进制仅 Linux 可运行（反之亦然）；
     “跨平台”指开发/编译的便利与发布矩阵覆盖，而非单个二进制跨 OS 运行。
   - 用户侧表述：拿到与自身平台对应的一个二进制即可使用，无需安装其它支撑软件（Go 之外零依赖）。
5. **构建基础设施（交叉编译与平台验证，回答“是否需要为每平台装编译器”）**：
   - **无需目标平台编译器**：Go 工具链自带完整的目标平台编译能力（切换 `GOOS`/`GOARCH` 即可），
     标准库按平台随工具链分发；在**单一构建机/CI**（如一台 Ubuntu VM 或 GitHub Actions）上
     按平台 × 架构循环构建，即可一次产出全部平台二进制——**不需要**像 whois C 交叉编译那样
     为每个平台安装 `mingw`、`aarch64-linux-gnu-gcc` 等目标工具链与目标 libc。
   - **前提**：坚持纯 Go + `CGO_ENABLED=0`（第 4 条），否则需要目标平台 C 交叉工具链。
   - **仍须平台级结果验证**：交叉编译只保证“产出目标平台可执行文件”，不保证该平台行为正确；
     发布矩阵仍须在对应平台/模拟器上冒烟（Windows→Wine/原生、Linux→原生/QEMU、macOS→原生或
     CI runner），与 whois 现有多平台冒烟同理。
   - **可复现性约定**：发布构建固定 Go 版本/`GOTOOLCHAIN`、模块下载来源，使用 `-trimpath` 等标志，
     并在 CI 中断言“非动态可执行文件”（`file`/`ldd` 等价校验）。
   - 附加收益：发布矩阵维护只需一个“矩阵构建脚本”（平台 × 架构循环）+ 目标平台冒烟，
     无需维持 whois 现在那套按平台组织的远程编译器矩阵。

**设计影响**：核心引擎以 Go 实现并保留 CLI 为第一交付物；TUI 依赖 bubbletea 系；
文档需面向“无 Go 经验用户”说明“运行时只需二进制、开发才需要 Go”。

**结论**：采纳（P0）。

### 16.2 R16：产品封装与用户使用方式

**评估**：采用“**核心 CLI 单二进制为主，VS Code 扩展为可选增强**”的分层封装，
不把产品绑定为单一 VS Code 扩展；这是多编辑器、多 AI 接入目标（R6）的自然结果。

1. **封装形态（三层）**：
   - **核心 CLI**（`prfrail`，唯一必需交付物）：可独立在终端使用，无编辑器依赖；
   - **VS Code 扩展**（`prfrail-vscode`，可选）：命令面板（`ProofRail: Init/Run/Report`）、
     任务链视图（当前任务/门禁/票据状态）、Webview 控制台、IPC 代理通道（Copilot Chat 投递）；
   - **Web 控制台**（`prfrail serve`，P1，可选）：浏览器查看链时间线与证据，方便远端/复盘。
2. **启动与调用方式**：
   - 终端（所有用户）：
     ```text
     prfrail init <workspace>    # 向导生成 chain-file（语言/任务模板/环境）
     prfrail validate             # schema + 预检（进程/锁/工具链/远程）
     prfrail run <chain-file>     # 执行任务链（TUI 实时进度）
     prfrail report <run-dir>     # 链结果与证据
     prfrail serve                # 本地 Web 控制台（可选）
     ```
   - VS Code 用户：安装扩展后从命令面板或侧边栏触发等价操作；AI 代理经扩展 IPC 通道接入
     （Copilot Chat / 其他支持协议的代理）。
   - 无 IDE 场景：`prfrail agent` 子命令或文件队列通道接入任意 CLI 代理。
3. **系统环境要求**：
   - **运行时（用户）**：
     - Windows 10/11 x64（P0）/ Linux x64（P1，CI 可跑）/ macOS（后续）；
     - ProofRail 本身无需 Go、Node.js 或 PowerShell 专用运行时；单二进制即用；
     - 任务自身的编译器、解释器、容器、SSH 和 AI 账号/凭据仍按所选 harness/adapter 安装，
       `prfrail validate` 必须逐项列出缺失能力；
     - 远程构建/测试时：SSH 可达的目标主机 + 目标工具链（交叉编译器/构建镜像，可用 Docker）；
     - 网络：目标产物仓库、远程主机、AI 通道；磁盘与内存按项目规模（建议 ≥8GB 内存、≥20GB 空闲磁盘起步）；
   - **开发/打包（维护者）**：Go 工具链、Git、可选 Docker/CI。
4. **支撑软件与工具（用户侧默认零安装）**：CLI 之外，可选安装 VS Code + 扩展以获得可视化；
   AI 代理接入依赖用户已有的 AI 工具（Copilot Chat 等），ProofRail 不自带聊天系统（见 R8）。

**设计影响**：发布物 = 各平台二进制 + 可选 VS Code 扩展（vsix）；安装文档按“纯 CLI 用户”
与“VS Code 用户”两条路径编写；`init` 向导负责生成用户可编辑的 chain-file（R10）。

**安装、更新与兼容**：提供压缩包与校验和/签名，后续可增加 winget/Homebrew/系统包；自更新不是 S1
必备能力。升级前备份状态元数据并运行兼容预检，旧 run 保持只读可验证；未知 schema 主版本拒绝写入。
降级只有在存储格式明确兼容时允许，禁止新二进制自动改写尚未备份的历史证据。

**结论**：采纳（P0 CLI + P1 扩展/Web）。

### 16.3 R17：落地实施前需要编制的文档

**评估**：按“规范先行、文档与代码同版本”原则，把现有散落在仓库各处的硬规则产品化为
documentation set。以下为清单与优先级（P0 为 S0/S1 前必须）。

| 类别 | 文档 | 内容要点 | 优先级 |
|---|---|---|---|
| 产品 | 产品需求文档（PRD） | 目标用户、问题域、范围（含 R2 界线）、非目标 | P0 |
| 产品 | 用户角色与用例 | 项目所有者、运维、AI 代理；用例与验收场景 | P0 |
| 产品 | 非功能性需求 | 安全（fail-close 不变式）、可审计、性能预算、可移植性 | P0 |
| 设计 | 总体架构设计 | 分层图、模块职责、数据流（对应第 11 节） | P0 |
| 设计 | 领域模型与术语表 | chain/task/snapshot/hook/evidence/agent 定义（第 10.1 节） | P0 |
| 设计 | 任务链/任务定义 Schema 规范 | JSON Schema（tasks[]、steps[]、targets/target class、documentation policy、impact rules、hooks、review、model-policy） | P0 |
| 设计 | 快照与证据协议规范 | baseline-0、snapshot-i 格式、哈希绑定、receipt | P0 |
| 设计 | Gate Hook 插件协议 | 钩子分类/定义/失败策略/证据格式（第 9.12 节） | P0 |
| 设计 | 票据与修复事务状态机 | 生命周期、预算、指纹、candidate/validate/promote | P0 |
| 设计 | 代理适配器协议 | IPC/文件队列/CLI 三通道、票据与回执格式 | P0 |
| 设计 | 安全与权限边界规范 | 编辑边界矩阵、停机门禁、允许工具白名单、生成钩子策略 | P0 |
| 操作 | 安装与快速上手 | 二进制获取、`init/validate/run` 三步走、故障排查 | P0 |
| 操作 | 用户手册 | chain-file/workspace/profiles 各字段语义与示例 | P0 |
| 操作 | 操作员手册 | 监控、票据处置、失败恢复、人工评审操作 | P0 |
| 工程 | 测试策略与验收标准 | 单元/契约/代码-文档一致性/等价性（whois 影子）/Go 自托管/跨平台 CI | P0 |
| 工程 | 自托管与可信发布规范 | seed 来源、外部 oracle、两代信任、签名、bootstrap 与回滚 | P0 |
| 工程 | 发布与版本策略 | 语义化版本、产物矩阵、发布检查清单 | P1 |
| 工程 | 贡献指南与编码规范 | Go 风格、提交信息、评审流程、文档双语要求 | P1 |
| 示例 | whois C 场景迁移指南 | 第一步 dogfood 场景：任务定义、钩子、基线映射 | P0 |
| 示例 | 扩展语言示例模板 | python/java/node/dotnet 等 harness 示例（随 S2/S3） | P2 |
| 交付 | 审计与合规说明 | 日志脱敏、证据保留期限、第三方依赖清单 | P1 |
| 文档 | 中英双语规范 | 核心规范英文优先，操作经验类中文优先 | P1 |

**落地顺序建议**：先完成表中全部 P0 文档，并将高度耦合内容组织成 9 个可独立评审的文档包
（产品需求、架构/领域、Schema、快照/证据、钩子、票据/修复、代理、安全、使用/测试与迁移），
形成 v0 文档基线后再开 S1 编码；
每份文档给出“机器可验证示例”（示例 chain-file、hook 定义、票据样例），避免纯文字空谈。

**结论**：采纳（P0 清单先行；P1 项随对应阶段交付）。

### 16.4 R18 配置示例与约束

step 的详细定义使用 JSON Schema，TOML 仅作为低复杂度用户入口。下例表示同一 task 依次编码、
编译、验证，并显式声明一个不执行操作的兼容轮次：

```toml
[[tasks.steps]]
id = "D1"
kind = "code"
model = "standard"

[[tasks.steps]]
id = "D2"
kind = "build"
hooks = ["go-build"]

[[tasks.steps]]
id = "V1"
kind = "verify"
hooks = ["go-test", "cli-smoke"]

[[tasks.steps]]
id = "V2"
kind = "noop"
reason = "Reserved compatibility round; no target-platform delta"
```

配置 UI 应以可排序步骤列表呈现，用下拉框选择操作类型；选择 `noop` 时强制填写原因，选择
`build/verify` 时强制选择至少一个 hook，选择 `code` 时校验可用 agent adapter。运行开始后冻结
canonical step plan；修改计划必须创建新 run 或经暂停、重基线和审批产生新 manifest，禁止热改历史步骤。

### 16.5 R19 自托管成熟度

ProofRail 的自托管按三个级别推进，避免在首版制造循环信任：

| 级别 | 含义 | 阶段门禁 |
|---|---|---|
| L0 外部构建 | 常规 Go/CI 构建和测试 ProofRail | S0 技术原型 |
| L1 seed-hosted | 已发布 seed 运行 ProofRail chain，构建并验证候选 | S1 必须 |
| L2 clean-room self-hosted | 候选在隔离环境重放固定链，结果由外部 oracle 与 seed 比较 | S1 exit/S2 持续门禁 |

自托管用于增强证据，不替代常规 `go test`、静态分析、平台 CI、安全评审和人工发布批准。
任何版本都不得以“ProofRail 说自己通过”作为唯一发布依据。

### 16.6 R20 多种编程语言任务配置示例

多语言任务显式定义产品组件，并在组件内绑定一个或多个语言作用域。下面的 `desktop-product` 是
同一个产品组件，其 C、JavaScript、Python 源码都可由同一 task 处理；每种语言仍使用独立 harness
和工具链，而 task 保持统一事务边界：

```toml
[[workspace.components]]
id = "desktop-product"
root = "."

[[workspace.components.languageScopes]]
id = "native-core"
language = "c"
harness = "c"
targets = ["native-source", "native-headers"]

[[workspace.components.languageScopes]]
id = "control-ui"
language = "javascript"
harness = "node"
targets = ["control-ui-source", "control-ui-lock"]
dependsOn = ["native-core"]

[[workspace.components.languageScopes]]
id = "automation"
language = "python"
harness = "python"
targets = ["automation-source", "automation-config"]
dependsOn = ["native-core"]

[[tasks.steps]]
id = "implement-product-change"
kind = "code"
components = ["desktop-product"]
languageScopes = ["native-core", "control-ui", "automation"]

[[tasks.steps]]
id = "build-all"
kind = "build"
components = ["desktop-product"]
languageScopes = ["native-core", "control-ui", "automation"]
order = "dependency"

[[tasks.steps]]
id = "verify-product"
kind = "verify"
components = ["desktop-product"]
languageScopes = ["native-core", "control-ui", "automation"]
hooks = ["c-test", "node-test", "python-test", "product-integration-smoke"]
```

S1 validator 至少检查 component/language scope ID 唯一、root/target 不越界、可写 target 无重叠、
harness 可用和依赖无环；S2 再提供图形化组件编排、组合 harness 模板、并行调度（仅无依赖作用域）
和跨语言示例包。并行执行不得改变 first-fail-stop、证据排序和整体回滚语义。

### 16.7 R21 交互式开发配置与操作

`manual-handoff` 是 S1 的标准方案。它不新增可绕过门禁的 step kind，而是改变 `code` step 的执行主体：

```toml
[[tasks.steps]]
id = "debug-device-integration"
kind = "code"
execution = "manual-handoff"
components = ["device-adapter"]
allowedTargets = ["src/device/**", "tests/device/**"]
inputPolicy = "secret-direct"
handoffTimeout = "4h"
returnActions = ["complete", "abort", "request-agent"]
hooksAfterReturn = ["format-check", "build", "device-smoke"]
```

推荐操作流为：`prfrail handoff open` 创建交接并显示只读说明 → 操作员在指定 run-workspace 开发 →
`prfrail handoff complete` 归还写租约并触发完整复检。`abort` 丢弃本次人工变更并保留证据；
`request-agent` 只归还控制权和结构化结论，由代理开启新 attempt。若命令本身需要直接终端交互，runner
必须使用声明的 PTY 能力；无 PTY、提示类型未知或命令尝试关闭回显捕获秘密时，进入人工等待而非猜答。

S1 不实现远程桌面、屏幕录制或通用 GUI 自动点击。需要 GUI/硬件的项目仍由操作员直接使用相应工具，
ProofRail 只管理隔离工作区、租约、交接状态和归还后的证据/门禁。S2 的 `supervised` 模式复用同一协议，
增加实时代理会话和远程 PTY，但不得改变“单写者、显式归还、归还后复检”的不变式。

### 16.8 R22 代码与文档协同配置示例

文档 target 与代码 target 使用同一注册表和快照，但通过 target class 选择不同门禁：

```toml
[[targets]]
id = "cli-source"
class = "source"
paths = ["cmd/**", "internal/cli/**"]
tags = ["cli-contract"]

[[targets]]
id = "cli-docs"
class = "documentation"
paths = ["README.md", "docs/usage/**"]

[[documentation.impactRules]]
id = "cli-contract-docs"
whenTargetTags = ["cli-contract"]
requireTargets = ["cli-docs"]
requiredHooks = ["markdownlint", "link-check", "cli-help-example-check"]

[[tasks]]
id = "add-export-command"
documentationPolicy = "if-affected"

[[tasks.steps]]
id = "implement-and-document"
kind = "code"
targets = ["cli-source", "cli-docs"]

[[tasks.steps]]
id = "verify-code-and-docs"
kind = "verify"
hooks = ["go-test", "markdownlint", "link-check", "cli-help-example-check"]
```

若 `cli-source` 的 diff 命中 `cli-contract`，checker 必须证明 `cli-docs` 有对应有效变更且文档 hook 通过。
“文件时间变化”或无语义空白改动不能满足义务。若 CLI 帮助文档由程序生成，则 `cli-source`/schema 是
source-of-truth，生成 hook 产出 `class="generated"` 的文档；新鲜度检查必须证明重新生成后工作区无差异。

S1 的 impact rule 是显式、确定性的 target/tag 映射。S2 可由 AST、schema diff 或 AI 提议新增映射和
潜在漂移，但提议必须可解释并由规则/评审确认；AI 既不能以“无需更新文档”自行解除义务，也不能仅凭
自然语言相似度把候选判为一致。

### 16.9 T002 机器契约基础冻结

本节冻结所有持久 JSON 对象的共同表示，以及 chain/task/step 第一组机器 Schema。后续 receipt、snapshot、
ticket、hook、handoff 与第 19 节记录只能引用这些基础定义，不得另创版本、ID、时间或哈希编码。

#### 16.9.1 Schema 身份与兼容

1. JSON Schema 使用 Draft 2020-12；仓库路径为 `schemas/*.schema.json`，`$id` 固定使用
   `https://proofrail.dev/schemas/v1/<name>.schema.json`。该 URL 是稳定标识，不承诺在线托管。
2. 每个持久对象必须有 `schemaVersion`，格式为无前缀 SemVer `MAJOR.MINOR.PATCH`；S0 首版为 `1.0.0`。
   写入器只写自己精确版本；读取器必须拒绝未知 major。未知 minor/patch 默认只读拒绝，只有发布说明和
   兼容测试明确声明可读范围后才放宽。不得静默删除未知字段后重新写入。
3. Schema 默认 `additionalProperties: false`。扩展只能通过新版本中的显式字段，不能使用任意
   `x-*` 逃逸口；实验数据放独立、非权威文件，不能进入哈希绑定对象。
4. 仓库、运行时新写和 wire JSON 统一使用 UTF-8 无 BOM + LF；canonical 与哈希输入同样无 BOM，
  且不含格式空白或尾随换行。仅明确验证 BOM 输入兼容性的 fixture 可带 BOM，不得复用为业务对象。

#### 16.9.2 基础值

- ID 使用小写 ASCII：`^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`，长度 1–64；显示名称另存 `name`，不能参与引用。
- SHA-256 文本统一为 `sha256:` 加 64 位小写十六进制；禁止裸摘要、大写或算法猜测。
- 时间戳统一为 UTC RFC 3339，固定三位毫秒和 `Z`，例如 `2026-09-06T12:34:56.789Z`；持续时间和配额
  使用显式整数单位字段（如 `timeoutMs`、`maxBytes`），禁止自由文本 duration/size。
- 有序业务序列（tasks、steps、hooks）保持数组顺序；集合型字符串数组在 Schema 中声明唯一，并在
  canonical manifest 构建前按 Unicode code point 升序。路径排序只对已完成第 16.9.4 规范化的文本进行。
- 数量、序号和配额仅允许 JSON integer，范围由各对象收紧；金额不得使用二进制浮点，采用
  `amountMinor` 整数配合 ISO 4217 `currency`，或明确 `unknown` 计量状态。

#### 16.9.3 Canonical JSON 与摘要

采用 RFC 8785 JSON Canonicalization Scheme（JCS），编码为 UTF-8、无 BOM/空白/尾随换行。对象字段按
JCS 排序，数组顺序保持；字符串不得在 canonical 前自行 Unicode 归一化。Schema 对所有进入哈希边界的
数值限制为整数，从而避免跨实现浮点舍入差异。摘要输入为 canonical 字节本身，输出按第 16.9.2 的
`sha256:<hex>` 表示；不得哈希缩进 JSON、TOML 原文、Go map 临时输出或平台换行。

一个对象的自摘要字段不能参与自身摘要。需要摘要时使用外层引用，或由对象 Schema 明确列出
`hashExcludes`；S1 核心对象禁止运行期动态排除列表。签名覆盖域为 ASCII 域分隔符
`proofrail:<object-type>:<schema-major>\n` 后接 canonical 字节，避免不同对象类型间重放；具体签名
receipt 在后续 T002 切片冻结。

##### 16.9.3.1 Canonical 测试向量

以下代码块为展示格式；结束围栏前的换行不属于 canonical 字节。向量 `jcs-001` 的逻辑输入为：

```json
{
  "z": [3, 2, 1],
  "a": {"β": "值", "quote": "\"\\\n"}
}
```

其唯一 canonical UTF-8 文本（无 BOM、无尾随换行）为：

```json
{"a":{"quote":"\"\\\n","β":"值"},"z":[3,2,1]}
```

对上述 canonical 字节直接计算 SHA-256，结果必须为
`sha256:d902fc6bb80d7028836660afd1da1edbfdc6876608f8c456dd653c8f4186e0b1`。

向量 `state-event-001` 的内层 event canonical UTF-8 文本为：

```json
{"actor":{"id":"proofrail","type":"system"},"entity":{"kind":"chain","runId":"run-001"},"eventId":"event-001","fromState":"NONE","inputEvidence":[],"occurredAt":"2026-09-06T12:34:56.789Z","previousEventHash":null,"reason":{"code":"run-created"},"runId":"run-001","sequence":1,"toState":"CREATED"}
```

SHA-256 输入必须严格为 ASCII `proofrail:state-event:1\n`（其中 `\n` 是单个 LF 字节 `0x0a`）后接
上述 canonical UTF-8 字节，不得插入 BOM、空格或额外换行；`eventHash` 必须为
`sha256:522dd307620e8aad5598045aba6a29d5bcbf60c8ff2d0945c70c4b480aa9502e`。

#### 16.9.4 路径与平台边界

Schema 中受管相对路径使用 `/`、不得为空/绝对、不得含 `.`/`..` 段、NUL、反斜杠或 URI；先按输入字符
保留，不做大小写或 Unicode 折叠。捕获时必须由平台实现解析真实路径并检查 symlink/reparse/hardlink；
manifest 记录规范相对路径及文件类型。Windows 保留名、尾随点/空格、大小写碰撞和 Unicode 等价碰撞
在跨平台模式下拒绝。绝对 source/run/store 路径只存在于本机 workspace 配置和运行诊断，不进入可移植
chain 定义或内容 manifest。

#### 16.9.5 Chain/task/step 第一组结构

- `chain.schema.json` 根对象只接受 `schemaVersion`、`chain`、`documentation`、`tasks`、`workspace`。
  `chain.id` 是稳定引用，`chain.name` 仅显示；`profile` 为 `minimal|standard|strict`。
- `tasks` 必须至少一个且按执行顺序排列。每个 task 必须有唯一 `id` 和非空 `steps`；跨 task 唯一性、
  引用、target 所有权和依赖无环由语义 checker 判定，不能伪称 JSON Schema 已完成。
- step `kind` 仅为 `code|build|verify|noop`。`code` 的 `execution` 为
  `autonomous|manual-handoff`，缺省 `autonomous`；`supervised` 留 S2，S1 Schema 不接受。
  `build/verify` 必须有至少一个唯一 hook ID；`noop` 必须有非空 `reason` 且禁止 hooks/model/execution；
  `code` 禁止 hooks，防止把验证命令隐藏在代理步骤。未知组合在 Schema 层拒绝。
- task 的 `review` 为 `manual|policy`；`policy` 仅表示由已批准的确定性策略生成评审结论，不能由执行
  agent 自批。早期示例的 `auto|hybrid` 不再是 wire 值：向导迁移为 `policy|manual`，歧义时拒绝。
- `documentationPolicy` 为 `required|if-affected|optional|forbidden`。模型、target、hook、component 等引用
  仅使用 ID；配置合并完成后 run manifest 必须展开默认值和来源，不再依赖隐式 profile。
- `execution="manual-handoff"` 的 `code` step 是独立判别分支，必须额外提供 `handoffPolicy`；
  `autonomous`（缺省）分支禁止出现该字段，两者由 Schema `oneOf` 互斥，不能混填。`handoffPolicy` 含
  `allowedTargets/inputPolicy/handoffTimeoutMs/returnActions/hooksAfterReturn`：`allowedTargets` 引用
  target 注册表中 `access="read-write"` 的 ID（取代第 16.7 节示例中的原始 glob 写法，避免与 target
  注册表出现两套写范围定义）；`inputPolicy` 为 `structured|secret-direct`；`handoffTimeoutMs` 为正整数，
  不设上限（人工调试可能跨越多日）；`returnActions` 是至少一项、互不重复的
  `complete|abort|request-agent` 子集，声明该 handoff 允许的归还方式；`hooksAfterReturn` 是至少一项唯一
  hook ID，因为 `code` step 本身禁止 hooks，归还后的强制复检只能由此声明。

第一组 Schema 不包含运行状态、attempt、receipt 或探测结果；它们属于引擎持久对象，不能由用户 chain
伪造。T002 余下切片继续冻结 hook/target/workspace 细节和各持久记录；T003 才以独立 validator 判定
完整正反黄金样例。仅通过本节 Schema 不代表 AT-01 或 S0 §17.2 已完成。

#### 16.9.6 Hook 与 target 静态注册表

`hook.schema.json` 与 `target.schema.json` 是独立、可哈希的注册表；chain、step、component 和 impact rule
只保存 ID 引用。注册表根对象仅接受 `schemaVersion` 与对应的 `hooks`/`targets` 非空数组。数组内 ID 唯一、
所有引用存在、target 写范围不重叠及生成关系无环由语义 checker 判定。

Hook v1 规则：

1. hook 必须包含 `id`、`kind`、`runner`、`onFail`、`timeoutMs`、`resourceLimits` 和
  `networkPolicy`；`kind` 为 `precheck|build|test|verify|review|cleanup`。
2. `runner` 是带判别字段 `type` 的严格联合：
  - `process`：必须提供 `executable`，可提供逐项参数 `args`；禁止 shell 命令字符串。相对 executable
    必须是受管路径，PATH 名称仅允许单段工具名；是否存在及摘要锁定由 preflight/checker 判定。
  - `container`：必须提供不可变 `imageDigest`（`sha256:<hex>`）和 `entrypoint[]`，可另存显示用
    `imageReference`；执行不得仅依赖可变 tag。
  S1 Schema 不接受 `shell` 或 `remote`。远程 runner 必须先冻结身份、传输、重放与证据契约；未知类型拒绝。
3. `args`/`entrypoint` 是字符串数组，按原顺序传给进程 API；不得拼接后交给 shell。`cwd` 缺省为
  run-workspace 根，显式值必须是第 16.9.4 的受管相对路径。`envAllowlist` 是唯一环境变量名集合，
  仅允许 `[A-Za-z_][A-Za-z0-9_]*`；未列出的宿主环境不继承。
4. `onFail` 为严格对象：`action=fail-stop|warn|retry|manual`；仅 `retry` 必须且只能带
  `maxAttempts`（2–10，包含首次执行），其他 action 禁止该字段。`warn` 仍生成失败证据且不能产生 PASS；
  `manual` 进入显式人工决策，不等于忽略失败。
5. `timeoutMs` 为 1–86,400,000 的整数。`resourceLimits` 必须给出正整数 `memoryBytes`、`outputBytes`、
  `processCount`；可给出 `cpuTimeMs`。超限与超时均由 runner 终止进程树并产生失败结果。
6. `networkPolicy` 为严格对象，`mode=deny|loopback|allowlist`；仅 `allowlist` 必须且只能带非空、唯一的
  `hosts`。host 是小写 DNS 名或规范 IP 文本，不包含 scheme、路径、凭据或端口；端口另以唯一
  `ports` 整数数组（1–65535）声明。Schema 只判文本结构，DNS/IP 规范化和实际隔离能力由 checker/preflight
  fail-close。
7. `artifactGlobs` 是唯一的受管 glob 数组，可为空；glob 使用 `/`，禁止绝对路径、反斜杠、URI、NUL、
  `.`/`..` 段和否定前缀 `!`。匹配结果仍须通过真实路径与链接检查，不能越出 run-workspace。

Target v1 规则：

1. target 必须包含 `id`、`class`、`access` 与非空 `paths`；`class` 为
  `source|test|config|documentation|generated`，`access` 为 `read-only|read-write`。
2. `paths` 是唯一的受管 glob 数组，采用与 hook artifact 相同的语法；数组顺序不表达优先级，匹配集合
  先规范化再参与所有权与摘要。`tags` 是唯一 ID 集合，可为空。
3. `generated` target 必须包含非空 `generatedFrom` target ID 集合和 `generatorHook` hook ID；其他 class
  禁止这两个字段。生成方向只从 `generatedFrom` 指向 generated target，checker 拒绝自引用、循环、
  不存在引用和多个可写 target 对同一路径的所有权。
4. `read-only` target 可进入上下文、快照和门禁，但 code/handoff/applier 不得写；`read-write` 才能授予
  写范围。target 声明不能覆盖第 16.9.4 的真实路径、链接、保留名和碰撞检查。

这两个 Schema 只描述可信配置中的静态声明，不包含探测结果、执行状态、实际网络连接、产物清单或
hook receipt。`warn`、重试消耗、进程树终止和 artifact 捕获是否真实发生，只能由后续运行证据证明。

#### 16.9.7 Workspace、component 与 language scope

`workspace.schema.json` 冻结可移植工作区拓扑；本机 source/run/store 绝对路径仍属于本机配置，不进入该
对象。chain 的 `workspace` 字段引用此 Schema 的 workspace 定义，不得维护另一份近似结构。

1. workspace 必须包含非空 `components`；可选 `agent.channel=ipc|file-queue`。channel 只选择已授权的
  SessionBridge `silent` 传输，不表示可回退到 visible/GUI/剪贴板。
2. component 必须包含 `id`、`root` 与非空 `languageScopes`。`root` 通常遵循第 16.9.4 的受管相对路径；
  字面量 `.` 是唯一例外，明确表示 run-workspace 根。禁止空字符串、绝对路径、`..`、反斜杠和 URI。
3. language scope 必须包含 `id`、`language`、`harness` 与非空 `targets`。三者均使用稳定 ID；language
  不做封闭枚举，以允许外置 harness 扩展，但 S1 随附支持仍仅为 generic/C/Go。`toolchain` 是可选的
  toolchain 注册表 ID，具体版本、来源与 probe 由第 16.9.23 节注册表冻结。
4. `targets` 仅保存 `target.schema.json` 注册表 ID，不能内嵌 glob；component 可选 `dependsOn` 引用其他
  component，language scope 可选 `dependsOn` 引用同一 workspace 的其他 language scope。ID 唯一、引用
  存在、无自引用/环、target 属于 component root 且可写所有权不重叠，由语义 checker 判定。
5. code/build/verify step 均可选 `components`、`languageScopes`、`targets` 非空唯一 ID 数组以收窄作用域。
  未声明时继承 task/chain 解析后的显式有效范围；run manifest 必须展开来源。显式 scope 必须同时满足
  component、language scope 和 target 的交集，空交集拒绝，不能将多种选择器解释为并集扩大权限。
6. build/verify 可选 `order=declared|dependency`，缺省 `declared`；`dependency` 按已验证的 component/scope
  DAG 稳定拓扑排序，同层以配置声明顺序打破平局。code step 不接受 `order`，S1 不并行调度写步骤。

Workspace Schema 只冻结拓扑和引用形状，不证明 harness/toolchain 已安装、target 实际匹配文件、依赖图
无环或传输可用；这些分别属于 checker 和 capability preflight。多语言事务仍以整个 task 接受或回滚，
不能按 component/language scope 部分发布。

#### 16.9.8 状态事件与转换表（规范已迁移至契约 §2.1）

`state-event.schema.json` 冻结 append-only 状态日志的单条记录。记录根对象只含 `schemaVersion`、`event`
和 `eventHash`；`eventHash` 是对内层 `event` 按第 16.9.3 节 canonical 后，以域分隔符
`proofrail:state-event:1\n` 计算的 SHA-256。它不参与自身摘要；下一条记录在内层引用该值。

内层 event 必须包含：

- `eventId`、`runId`、run 全局 `sequence`（从 1 开始严格递增）、`occurredAt`、`actor`、`entity`、
  `fromState`、`toState`、`previousEventHash`、`inputEvidence` 和 `reason`；未知字段拒绝。
- `eventId`/`runId` 使用基础 ID。`sequence=1` 时 `previousEventHash` 必须为 null，且只能表示 chain
  `NONE→CREATED`；后续序号必须引用前一记录的 `eventHash`。`inputEvidence` 是唯一摘要数组，可为空。
- `actor={type,id}`，type 为 `system|operator|agent|policy`；id 是稳定 ID，不存显示名或秘密。
  `reason={code,message?}`，code 使用稳定 ID，message 仅供诊断且最长 1024 字符，不能作为状态判定依据。
- `entity` 是严格判别联合：chain 含 `kind=chain,runId`；task 另含 `taskId,attempt`；step 再含
  `stepId`。attempt 为从 1 开始的整数；runId 必须与事件顶层 runId 相同，由 checker 判定。

Schema 只接受以下单步转换；未列出的转换全部拒绝：

| 实体 | 合法转换 |
|---|---|
| chain | `NONE→CREATED`；`CREATED→BASELINED\|FAILED\|CANCELLED`；`BASELINED→RUNNING\|FAILED\|CANCELLED`；`RUNNING→PAUSED\|COMPLETED\|FAILED\|CANCELLED`；`PAUSED→RUNNING\|FAILED\|CANCELLED` |
| task | `NONE→PENDING`；`PENDING→PRECHECK\|FAILED\|CANCELLED`；`PRECHECK→STEPS_RUNNING\|FAILED\|CANCELLED`；`STEPS_RUNNING→WAITING_FOR_OPERATOR\|REVIEW_PENDING\|FAILED\|CANCELLED`；`WAITING_FOR_OPERATOR→STEPS_RUNNING\|FAILED\|CANCELLED`；`REVIEW_PENDING→PASSED\|REPAIR_PENDING\|FAILED\|CANCELLED`；`FAILED→REPAIR_PENDING`；`REPAIR_PENDING→STEPS_RUNNING\|FAILED\|CANCELLED` |
| step | `NONE→PENDING`；`PENDING→RUNNING\|NOOP_RECORDED\|FAILED\|CANCELLED`；`RUNNING→WAITING_FOR_OPERATOR\|PASSED\|FAILED\|CANCELLED`；`WAITING_FOR_OPERATOR→RUNNING\|FAILED\|CANCELLED` |

`NONE` 只是事件创建哨兵，不是投影可停留状态。`COMPLETED`、`PASSED`、`NOOP_RECORDED` 和
`CANCELLED` 是终态；chain/task 的 `FAILED` 只有表中明确列出的 repair 转换可离开，step `FAILED` 不原地
重跑，修复必须创建新 attempt 的 step 投影。相同状态的自转换禁止；心跳、进度和诊断是其他事件类型，
不得伪装为状态转换。

JSON Schema 可判单条记录的实体形状、首事件约束和合法状态对，但不能证明 sequence 无缺口、previous
哈希指向紧邻记录、投影当前状态等于 fromState、同一 run 只有一个 genesis，或 actor 有权执行转换；
这些由独立日志 checker 重放判定。状态 event 不等于 review、handoff、takeover 或 promotion receipt，
后者必须提供各自授权与对象绑定字段。

#### 16.9.9 错误记录与 CLI 退出码

`error.schema.json` 冻结可持久化、可嵌入 receipt/result 的错误记录。根对象只含
`schemaVersion="1.0.0"` 与 `error`；内层字段全部必填且未知字段拒绝：

- `errorId`、`occurredAt` 使用第 16.9.2 节基础格式。
- `category` 只能为 `schema|static|policy|capability|transport|execution|integrity|storage|review|operator|internal`。
- `code` 使用下表首版封闭目录且前缀必须与 category 相同；稳定 code 用于机器判定，不得匹配 message。
  新增 code 是协议变更，必须先修订 RFC/Schema/正反 fixture；旧读取方必须按版本 fail-close，不能把
  未知 code 当成功。
- `subject={kind,id,runId?,attempt?}` 标识失败对象；kind 只能为
  `system|chain|task|step|hook|adapter|store`。id/runId 使用基础 ID，attempt 从 1 开始；对象层级、引用存在
  与 attempt 一致性由 checker 判定。
- `evidence` 是唯一 SHA-256 摘要数组，可为空；`message` 为 1–1024 字符的已脱敏诊断文本，不能作为控制流。
- `retryMode` 只能为 `never|same-request|new-attempt|after-reconcile|after-operator`；
  `suggestedAction` 只能为 `fix-input|fix-contract|grant-policy|install-capability|retry|reconcile|repair|restore-storage|review|operator-action|report-bug`。
  retryMode 是许可上限而非自动重试命令，仍受预算、租约、幂等和授权约束。

首版 code 目录及允许的 `retryMode/suggestedAction`：

| category | code | retryMode | suggestedAction |
|---|---|---|---|
| schema | `schema.invalid-document` | never | fix-input |
| schema | `schema.unsupported-version` | never | fix-contract |
| static | `static.unresolved-reference`、`static.dependency-cycle`、`static.path-invalid`、`static.target-conflict` | never | fix-contract |
| policy | `policy.authorization-denied` | after-operator | grant-policy |
| policy | `policy.budget-exhausted` | after-operator | operator-action |
| policy | `policy.boundary-violation` | never | fix-input |
| capability | `capability.unavailable`、`capability.isolation-unavailable` | after-operator | install-capability |
| capability | `capability.unsupported-runner` | never | fix-contract |
| transport | `transport.rejected` | same-request | retry |
| transport | `transport.timeout`、`transport.result-uncertain` | after-reconcile | reconcile |
| execution | `execution.start-failed`、`execution.exit-nonzero`、`execution.timed-out`、`execution.resource-limited`、`execution.artifact-missing` | new-attempt | repair |
| execution | `execution.termination-uncertain` | after-reconcile | reconcile |
| execution | `execution.scan-failed` | after-operator | operator-action |
| integrity | `integrity.hash-mismatch`、`integrity.reference-missing`、`integrity.sequence-invalid`、`integrity.signature-invalid` | never | reconcile |
| integrity | `integrity.publication-conflict` | after-reconcile | reconcile |
| storage | `storage.write-failed`、`storage.durability-uncertain` | after-reconcile | reconcile |
| storage | `storage.capacity-exhausted` | after-operator | restore-storage |
| review | `review.rejected` | new-attempt | repair |
| review | `review.waiver-invalid`、`review.separation-violated` | after-operator | review |
| operator | `operator.cancelled` | never | operator-action |
| operator | `operator.action-required` | after-operator | operator-action |
| internal | `internal.invariant-violated`、`internal.unexpected` | never | report-bug |

`transport` 的 timeout、poll_timeout、断线或未知结果必须使用 `after-reconcile`，禁止标成 `same-request`
后盲重发；只有已证明未受理或幂等契约允许的暂态失败才能使用 `same-request`。`integrity`、`review` 和
`internal` 默认 `never`；若具体 code 允许其他模式，必须由后续 RFC 条款和正反 fixture 明确放宽。
错误记录不得包含 secret、完整模型输出、未脱敏 stdout/stderr 或绝对主机路径；这些只可进入受控证据对象。

CLI 进程退出码按主错误 category 固定映射，不透传 hook、操作系统或 SessionBridge 的原始退出码：

| 退出码 | 结果/category |
|---:|---|
| 0 | 命令成功（不等于 task 已通过评审） |
| 2 | CLI 用法错误；尚未创建持久错误记录 |
| 10 | schema |
| 11 | static |
| 12 | policy |
| 13 | capability |
| 14 | transport |
| 15 | execution |
| 16 | integrity |
| 17 | storage |
| 18 | review |
| 19 | operator |
| 20 | internal |

命令结果若含多个错误，必须通过第 16.9.20 节的 error-set 显式选择 `primaryErrorId`，退出码只由该错误
决定；其余错误仍保留在证据中。禁止按 map 遍历、最后一个错误或 cleanup 结果碰巧覆盖原始失败。

#### 16.9.10 Adapter 信封与文件队列

`adapter-envelope.schema.json` 冻结 IPC 与文件队列共用的 ProofRail 业务信封，严格区分三种记录：

- `request`：`requestId/runId/taskId/attempt/createdAt/adapter/contextHash`。requestId 是 ProofRail 幂等键，
  使用第 16.9.2 节 ID，不等同于 SessionBridge 的 `sess-<uuid>`；具体 adapter 的传输 ID 必须由后续
  dispatch receipt 显式映射。contextHash 指向已持久化、已脱敏的完整 context envelope。
- `claim`：另含 `claimId/consumerId/claimedAt/leaseExpiresAt/generation/requestHash/takeoverReceiptHash`。
  generation 从 1 开始，每次获授权接管严格递增；`(claimId,generation)` 二元组是 fencing token，结果
  提交必须匹配当前值。初始领取和同 claimId 续租时 takeoverReceiptHash 为 null；更换 claimId 的接管
  必须引用对应 takeover receipt，由 checker 对照前一 claim 判定。
- `result`：另含 `claimId/generation/completedAt/requestHash/status/outputEvidence/errorEvidence`。
  status 只能为 `completed|failed|uncertain`；completed 至少一个 outputEvidence 且 errorEvidence 为空，
  failed 至少一个 errorEvidence，uncertain 至少一个 errorEvidence 且只能在 reconcile 后转为新事实。
  completed 仅表示 adapter 产生完整候选输出，不表示 step/task 通过。

三种记录根对象只含 `schemaVersion="1.0.0"`、`message` 与 `recordHash`，未知字段拒绝。recordHash 不参与
自身摘要：按 message.type 取 ASCII 域 `proofrail:adapter-request:1\n`、`proofrail:adapter-claim:1\n` 或
`proofrail:adapter-result:1\n`，后接内层 message 的 JCS canonical 字节计算 SHA-256。requestHash 必须等于
对应 request 记录的 recordHash；重复 result 的“相同 resultHash”指 result 记录的 recordHash。
所有摘要均为内容寻址引用；Schema 可判单条形状，checker 负责 requestHash 指向对应 request、时间顺序、租约/generation 单调、当前
claim 匹配、证据存在及同 requestId 结果唯一性。重投同一业务 attempt 必须复用 requestId/contextHash；
改变上下文、授权或预算必须创建新 attempt/requestId，不能借重试替换请求内容。

S1 文件队列固定在单个已配置 queue root 下，目录为 `requests/`、`inflight/`、`results/`、`archive/`：

1. 每个正式文件恰好包含一条 JCS canonical JSON 记录和一个结尾 LF，不是可追加日志。待领取请求为
  `requests/<requestId>.request.jsonl`；领取后请求为 `inflight/<requestId>.request.jsonl`，claim 为
  `inflight/<requestId>.<generation>.<claimId>.claim.jsonl`，result 为
  `results/<requestId>.result.jsonl`。generation 使用无前导零十进制。
2. 写入必须在同目录创建唯一临时文件，flush 文件，并在支持时 flush 父目录，再以 no-replace 原子发布；
  已存在的正式文件不得覆盖。Windows 不保证目录 flush 时，必须记录 capability 并在崩溃测试中证明
  可恢复边界，不能宣称不存在丢失窗口。
3. 初始 claim 通过将 request 从 `requests/` 原子 no-replace 移至 `inflight/` 获得；只有一个消费者能
  成功，随后以 create-new 发布 generation=1 的 claim。移动后尚未发布 claim 的崩溃窗口必须由协调器
  reconcile，不能由消费者自行复制请求。续租仅由当前 claimId 持有者发布同 claimId、递增 generation
  的不可变 claim；接管必须先证明旧 writer 失效并写 takeover receipt，再以新 claimId 和更高
  generation 发布。仅凭到期、PID 不存在或机器重启均不足以接管。
4. result 只允许当前 fencing token 提交，且以 no-replace 发布。重复的相同 resultHash 返回既有结果；
  不同内容冲突归为 integrity 错误并暂停。崩溃发生在外部执行后、result 发布前时标记 uncertain 并
  reconcile，不能假设未执行后盲重发。
5. 消费成功后 request/claim/result 作为一组移入 archive 必须由单写协调器 journal 化；移动失败不删除
  事实。清理只按 retention/disposition 契约进行，不能把队列清空当作确认。

文件队列与 IPC 使用同一 envelope Schema 和幂等判定；IPC 可以不落上述目录，但必须产生等价持久
dispatch/claim/result 事实。SessionBridge `cmd_<pid>.json`/`res_<pid>.json` 是外部 adapter wire，不能
直接充当 ProofRail 队列文件或持久 receipt，也不得复用其单槽成功缓存声称 exactly-once。

#### 16.9.11 Adapter dispatch/takeover receipt

`adapter-receipt.schema.json` 只承载 adapter 生命周期的 `dispatch` 与 `takeover`，不混入 review、handoff、
hook 或 promotion。根对象只含 `schemaVersion="1.0.0"`、`receipt` 和 `receiptHash`；receiptHash 不参与自身
摘要，按 receipt.type 取 ASCII 域 `proofrail:adapter-dispatch-receipt:1\n` 或
`proofrail:adapter-takeover-receipt:1\n`，后接内层 receipt 的 JCS canonical 字节计算 SHA-256。

两类 receipt 共享 `receiptId/occurredAt/recordedBy/requestId/requestHash/evidence/errorEvidence`：

- `recordedBy={type,id}`，type 仅为 `system|operator`，表示谁写下事实，不等于获得授权；evidence 与
  errorEvidence 均为唯一摘要数组。receipt 只能引用已经持久化的证据。
- dispatch 另含 `adapter/transport/transportRequestId/outcome`。transport 为
  `ipc|file-queue|sessbridge`，outcome 为 `accepted|rejected|uncertain`。sessbridge 必须记录非空
  transportRequestId，以显式映射其 `sess-<uuid>`；file-queue 必须为 null；IPC 是否有 transportRequestId
  由其冻结的 transport 契约决定。accepted 要求 errorEvidence 为空；rejected/uncertain 至少一项错误证据。
  accepted 只证明 transport 已受理，不证明 agent 执行、result 完整或 task PASS。
- takeover 另含 `previousClaimId/previousGeneration/newClaimId/newGeneration/oldWriterEvidence/authorizationEvidence/reason/outcome`，
  outcome 只能为 `granted|rejected`。granted 要求 errorEvidence 为空；rejected 至少一项错误证据。
  两个 evidence 数组均至少一项；reason 使用稳定 code 与可选脱敏 message。newClaimId 必须不同于旧值，
  newGeneration 必须大于旧值，且 requestHash/旧 claim/新 claim 与 receiptHash 的引用闭包一致；这些跨记录
  条件由 checker 判定。仅租约过期、PID 消失或机器重启的单一证据不足，checker 必须要求已冻结策略中的
  writer 身份、进程树/句柄或协调器 journal 等组合证明及独立授权。

同一 requestHash、transport 与 transportRequestId 的重复 dispatch 若 canonical receipt 内容相同则返回
既有 receipt；映射或 outcome 冲突归为 integrity 错误。outcome=granted 的 takeover receipt 必须先于新
claim 发布；发布后不可撤销或覆盖，rejected receipt 只保留失败事实且不得授予或被新 claim 引用。receipt
的哈希证明完整性，不证明主体身份；跨主机
或发布场景的签名仍按后续签名 receipt 契约处理。

#### 16.9.12 Snapshot manifest

`snapshot-manifest.schema.json` 冻结 baseline 和候选快照的可移植内容清单，不编码“已接受”状态。根对象只含
`schemaVersion="1.0.0"`、`manifest` 与 `manifestHash`；manifestHash 不参与自身摘要，以 ASCII 域
`proofrail:snapshot-manifest:1\n` 后接内层 manifest 的 JCS canonical 字节计算 SHA-256。

内层 manifest 必须包含：

- `snapshotId/kind/capturedAt/runId/parentSnapshotHash/task/entries/exclusions/environment`。kind 只能为
  `baseline|candidate`。baseline 的 parentSnapshotHash 与 task 必须为 null；candidate 必须引用父
  snapshot，并以 `task={taskId,attempt}` 绑定产出任务。manifest 不能通过 kind 自行升级信任。
- entries 是按规范相对路径的 Unicode code point 严格升序数组，不得重复，也不得包含 manifest 自身、
  ProofRail store/run 目录或被 exclusions 命中的路径。空目录必须显式记录，不能靠内容对象推断。
- regular-file 记录 `path/type=regular-file/contentHash/sizeBytes/executable/readOnly/role/hardlinkGroup`，role 为
  `regular|package-manifest|lockfile|generated`，用原始文件而非路径猜测保存包/锁文件事实。
  contentHash 对原始文件字节直接计算 SHA-256，不转换 BOM、行尾或文本编码；sizeBytes 是同一字节串长度。
  hardlinkGroup 可为 null；非空组内条目必须有相同 contentHash，目标平台不能无损恢复时 fail-close。
  S1 可移植权限只保留 executable/readOnly；ACL、owner、xattr、ADS 或其他必须保真的元数据存在时，
  能力不足即 fail-close。
- directory 记录 `path/type=directory/readOnly`。symbolic-link 记录
  `path/type=symbolic-link/target/targetHash`；target 按链接中保存的 UTF-8 文本计算 SHA-256，不跟随目标
  读取内容。绝对、越界、反斜杠、NUL 或不可无损解码的链接 target 拒绝；平台不能安全重建链接时拒绝
  捕获/恢复。reparse point 与 junction 在 S1 不作为可移植链接类型：检测到即 fail-close，不得静默解引用。
- exclusions 每项为 `pattern/source/reason`；source 只能为 `default|user|secret-policy`，reason 是稳定 ID。
  默认至少排除 `.git/`、当前 ProofRail run/store 根和已声明 secret 路径；实际展开的排除结果由 checker
  记录为证据，manifest 中规则顺序保持声明顺序，不能依赖文件系统枚举顺序。
- environment 仅记录重建提示：`os/arch/caseSensitive/environmentVariableNames/toolchainEvidence`。
  环境变量只存名称并按 Unicode code point 排序，不存值；toolchainEvidence 为唯一摘要数组。环境描述
  不等于可重建保证，恢复后仍须 capability preflight。

Schema 只检查单条记录形状；checker 负责路径规范化/排序/唯一、父目录闭包、内容对象存在与 size/hash
一致、排除规则命中、大小写与 Unicode 等价冲突，以及 manifestHash/parentSnapshotHash 引用。snapshot
发布采用临时对象、完整闭包验证、原子 no-replace 落位；candidate 只有被有效 review 与后续 promotion
receipt 共同引用后，才成为下一任务可消费的父快照。Git 状态只可作为显式证据引用，不进入恢复来源。

#### 16.9.13 Evidence manifest 与评审前证据根

`evidence-manifest.schema.json` 冻结单个 task attempt 在进入 `REVIEW_PENDING` 前的不可变证据索引。根对象
只含 `schemaVersion="1.0.0"`、`manifest` 与 `evidenceRootHash`；evidenceRootHash 不参与自身摘要，以
ASCII 域 `proofrail:evidence-manifest:1\n` 后接内层 manifest 的 JCS canonical 字节计算 SHA-256。

内层 manifest 必须包含 `evidenceId/createdAt/runId/taskId/attempt/taskDefinitionHash/policyHash/
parentSnapshotHash/candidateSnapshotHash/items`。父与候选 snapshot 摘要必须不同；它们、任务定义和已解析
策略共同固定“对什么、按什么规则评审”。items 至少一项，每项只含：

- `id`：在该 manifest 内唯一的稳定 ID；
- `kind`：`state-event|error|adapter-request|adapter-result|adapter-receipt|hook-result|artifact|change-set|
  diff|ticket|repair-transaction|authorization-record|effect-record|cost-ledger|handoff-receipt`；
- `objectHash`：已持久化对象或原始 artifact 字节的 SHA-256；
- `mediaType`：IANA 风格小写 media type，不附带 charset 等参数；
- `redaction`：`not-required|passed`。可能含 stdout/stderr、模型输出、人工输入或环境信息的对象必须先经
  secret scan/脱敏并标为 passed；扫描失败的对象不得进入 manifest。

items 按 `(kind,id)` 的 Unicode code point 升序排列；ID 唯一、排序、objectHash 存在与匹配、所有记录均
属于同一 run/task/attempt、阻断 step/hook 的必需证据齐全，以及父/候选 snapshot 引用闭包，由语义
checker 判定。Schema 不从“存在某个 hook-result”推断成功，gate/step 的结果语义属于其各自 receipt。

为避免摘要环，evidence manifest 不得包含 review、waiver 或 promotion receipt；review receipt 引用
evidenceRootHash，promotion receipt 再共同绑定 review、evidence root、父 snapshot 与 candidate snapshot。
最终 evidence pack/导出归档可以并列引用这些对象，但不得重写评审前 evidence manifest。缺少、重复、
跨 attempt 或摘要不一致的 item 一律阻断评审和发布；哈希只证明完整性，不证明采集者或批准者身份。

#### 16.9.14 Review receipt

`review-receipt.schema.json` 冻结任务后评审的唯一机器结论；它必须直接引用 `evidenceRootHash`，
promotion receipt 同时绑定该根与本 receipt，但不得重复或改写评审判断。根对象只含 `schemaVersion="1.0.0"`、`receipt`
与 `receiptHash`；receiptHash 不参与自身摘要，以 ASCII 域 `proofrail:review-receipt:1\n` 后接内层
receipt 的 JCS canonical 字节计算 SHA-256。

内层 receipt 必含 `receiptId/occurredAt/recordedBy/runId/taskId/attempt/evidenceRootHash/reviewMode/
policyHash/outcome/evidence/errorEvidence/reason/waiverAuthorization`。`recordedBy.type` 只能为
`operator|policy`，禁止 `agent|system`：执行 agent 不得记录自己的评审结论。`reviewMode=manual` 要求
`policyHash=null`；`reviewMode=policy` 要求 `policyHash` 引用已批准、哈希绑定的确定性风险策略文档。

`outcome` 只能为 `approve|reject|waive`：

- `approve`：`reason`/`waiverAuthorization` 必须为 null，`errorEvidence` 必须为空；approve 或经 checker
  验证仍有效的 waive 才允许进入 promotion，并在 promotion 完成后把任务标记 `PASSED`。
- `reject`：`reason` 必须非空，`errorEvidence` 至少一项；拒绝的候选快照不可被后续任务引用，任务转入
  修复或终止。
- `waive`：`reason` 与 `errorEvidence`（至少一项）必须非空，且必须提供 `waiverAuthorization`，含
  `authorizedBy`（`type=operator` 的人工授权主体）、`policyBasisHash`（引用批准的风险政策文档）、
  `scope`（至少一项稳定 ID，指明被豁免的具体 check/hook）和 `expiresAt`（非空时间戳，界定有效期）。
  waiver 不能等价于匿名自动批准，也不得豁免第 12.2 节的完整性、停机、独占写或秘密保护等强制不变式。

Schema 只检查单条 receipt 的判别分支形状；checker 负责核实 `evidenceRootHash` 指向真实持久化且
attempt 匹配的 evidence manifest、`policyHash`/`policyBasisHash` 指向已批准文档、`waiverAuthorization.
scope` 命中 evidence root 中真实存在的失败项、`expiresAt` 到期后不得被后续 attempt 复用为豁免，以及
`recordedBy` 与产生候选变更的主体不是同一身份（跨记录职责分离）。哈希证明完整性，不证明评审者
身份或专业判断正确。

#### 16.9.15 Promotion receipt

`promotion-receipt.schema.json` 是将候选快照发布为下游可消费快照的唯一持久完成事实。根对象只含
`schemaVersion="1.0.0"`、`receipt` 与 `receiptHash`；receiptHash 不参与自身摘要，以 ASCII 域
`proofrail:promotion-receipt:1\n` 后接内层 receipt 的 JCS canonical 字节计算 SHA-256。

内层 receipt 必含 `receiptId/occurredAt/recordedBy/runId/taskId/attempt/parentSnapshotHash/
candidateSnapshotHash/evidenceRootHash/reviewReceiptHash/writerStopEvidence/leaseEvidence/outcome/
acceptedSnapshotHash/evidence/errorEvidence`。`recordedBy.type` 固定为 `system`，表示只有持锁核心发布路径
可生成该事实；人工授权体现在已引用的 review receipt，不能通过手写 promotion receipt 替代。
writerStopEvidence 与 leaseEvidence 均为至少一项的唯一摘要数组，分别证明相关写者已停止及发布租约有效。

`outcome` 只能为 `completed|failed|uncertain`：

- `completed` 要求 `acceptedSnapshotHash` 为 SHA-256、`errorEvidence` 为空；checker 必须验证它等于
  candidateSnapshotHash，且 review outcome 为 `approve` 或仍有效的 `waive`。只有 completed receipt
  可使候选成为下一任务父快照并允许随后追加 `REVIEW_PENDING→PASSED` 状态事件。
- `failed|uncertain` 要求 `acceptedSnapshotHash=null` 且 `errorEvidence` 至少一项；两者均不得发布、推进
  task 或供下游读取。uncertain 必须先依据 journal、目标路径与对象摘要 reconcile，禁止盲目重试。

发布事务必须在 receipt 前重新验证父/候选/evidence/review 引用、职责分离、waiver 有效期、停机证明、
当前租约与内容闭包；随后以临时写、flush、原子 no-replace 发布 accepted 引用，再持久化 promotion
receipt，最后追加 PASSED event 并重建投影。崩溃时 reader 只有在 completed receipt、accepted 引用和
所有摘要一致时才读取；部分写入隔离为 uncertain，不能猜测成功。同一
`runId/taskId/attempt/candidateSnapshotHash` 最多一个 completed receipt；重复相同请求返回既有 receipt，
冲突结果归为 integrity 错误。Schema 只检查单记录形状，上述顺序、唯一性和跨记录闭包由 checker/journal
重放验证；哈希仍不证明发布主体身份。

#### 16.9.16 Handoff receipt

`handoff-receipt.schema.json` 冻结一次 `manual-handoff` 从 `WAITING_FOR_OPERATOR` 到显式归还的持久完成
事实；未能定型归还（越界、秘密暴露、租约冲突或未知进程）不产生本 receipt，只产生 `error` 记录并保持
暂停。根对象只含 `schemaVersion="1.0.0"`、`receipt` 与 `receiptHash`；receiptHash 不参与自身摘要，以
ASCII 域 `proofrail:handoff-receipt:1\n` 后接内层 receipt 的 JCS canonical 字节计算 SHA-256。

内层 receipt 必含 `receiptId/recordedBy/operator/runId/taskId/stepId/attempt/handoffPolicyHash/
openedAt/closedAt/beforeManifestHash/afterManifestHash/diffHash/leaseEvidence/outcome/
hookResultEvidence/evidence`。`recordedBy.type` 固定为 `system`：只有核心引擎能持久化该事实；`operator`
是 `type=operator` 的人工主体，记录谁持有了写租约，二者不得混同。`handoffPolicyHash` 引用触发本次
交接的 `handoffPolicy` 对象，使 checker 能核对归还是否落在 `allowedTargets/inputPolicy/returnActions`
声明范围内。`leaseEvidence` 是至少一项的唯一摘要数组，证明写租约在整个交接期间独占且已正常释放，
不是到期或转租。`beforeManifestHash/afterManifestHash/diffHash` 对应进入交接前、归还后重新捕获的工作区
manifest 和二者之间的最终 diff；三者对全部 outcome 均必填，因为归还即触发越界/秘密/未知进程复检，
不论最终选择哪种归还方式。

`outcome` 只能为 `complete|abort|request-agent`，与 `handoffPolicy.returnActions` 声明的允许集合一致：

- `complete`：`hookResultEvidence` 至少一项，绑定该 step 通过 `hooksAfterReturn` 声明的钩子结果；只有
  complete 才允许把人工变更视为该 step 的候选产出并继续 build/verify 后的评审流程。
- `abort|request-agent`：`hookResultEvidence` 必须为空；abort 丢弃本次人工变更并只保留证据，
  request-agent 把已确认结论转交新 attempt，两者都不得让 hooksAfterReturn 结果冒充已发生。

`evidence` 至少一项，绑定归还时执行的越界/秘密/未知进程扫描证据；扫描发现问题时不产生本 receipt，
只能在整改或改选 `abort` 后重试。Schema 只检查单记录形状；`handoffPolicyHash` 引用存在性、
`returnActions` 集合命中、租约与 manifest 的时间顺序、以及 `hookResultEvidence` 对应的 hook 是否确实
属于该 step 的 `hooksAfterReturn`，均由 checker 判定。哈希只证明完整性，不证明操作员身份或人工判断
正确性。

#### 16.9.17 Hook result

`hook-result.schema.json` 冻结一次 hook 执行及其门禁判断，不把进程退出、门禁通过与后续控制流混为一个
状态。根对象只含 `schemaVersion="1.0.0"`、`result` 与 `resultHash`；resultHash 不参与自身摘要，以
ASCII 域 `proofrail:hook-result:1\n` 后接内层 result 的 JCS canonical 字节计算 SHA-256。

内层 result 必含 `resultId/recordedBy/runId/taskId/stepId/attempt/hookId/hookDefinitionHash/
executionAttempt/attemptedAt/startedAt/finishedAt/executionOutcome/exitCode/assessment/failureKind/
policyDisposition/stdout/stderr/artifacts/runnerEvidence/terminationEvidence/errorEvidence`。
`recordedBy.type` 固定为 `system`；`hookDefinitionHash` 绑定本次实际采用的完整 hook 定义，
`executionAttempt` 从 1 开始且只表示同一 task attempt 内该 hook 的首次运行或策略重试，不能重置任务级
共享预算。attemptedAt 记录启动尝试，startedAt 在进程或容器未成功启动时为 null，finishedAt 记录核心
完成结果定型的时间。

`executionOutcome` 只描述 runner 可观察事实：`exited|start-failed|timed-out|resource-limited|
termination-uncertain`。只有 exited 可携带整数 `exitCode`，其余 outcome 必须为 null；timed-out 与
resource-limited 即使停止后可观察到平台退出码，也不得伪装成正常 exited。termination-uncertain 表示
无法证明进程树或容器已经停止，必须暂停并隔离工作区。`runnerEvidence` 至少一项，绑定实际 runner
身份/镜像摘要、规范化 argv/entrypoint、cwd、环境 allowlist、网络与资源策略及平台能力证据；
`terminationEvidence` 对 timed-out/resource-limited/termination-uncertain 必须至少一项，对 exited/
start-failed 必须为空。

`assessment` 只为 `passed|failed`，`failureKind` 与 `policyDisposition` 由它判别：

- passed 要求 executionOutcome=exited、exitCode=0、failureKind=null、policyDisposition=pass、
  errorEvidence 为空，stdout/stderr 均有已完成 secret scan/脱敏的对象引用，并且所有声明的必需产物均已
  收集、扫描和哈希。
- failed 要求 failureKind 为 `exit-nonzero|start-failed|timed-out|resource-limited|
  termination-uncertain|artifact-missing|scan-failed` 之一，policyDisposition 为
  `fail-stop|warn|manual|retry` 之一，errorEvidence 至少一项。failureKind 必须与 executionOutcome、
  exitCode 及后处理事实一致；例如 exited/0 仍可因 artifact-missing 或 scan-failed 而失败。

stdout/stderr 各为 null 或含 `objectHash/byteLength/capture/redaction` 的严格对象；capture 为
`complete|truncated`，redaction 为 `not-required|passed`。不能安全归档或扫描未完成的流必须为 null，
并以 scan-failed 错误证据说明，不得把原始秘密写入 result/error。每个 artifact 含稳定 `id`、
`objectHash/mediaType/byteLength/redaction`；数组为空表示本次没有可归档产物，而不是自动证明声明产物
已满足。`warn` 只允许失败后继续调度，assessment 仍为 failed 且不得用于 PASS；retry 只表示已批准
再次运行该 hook，不能证明重试已发生；cleanup 的失败 result 独立追加，不能覆盖先前主失败。

Schema 只检查单条 result 的判别形状。checker 负责验证时间顺序、hookDefinitionHash 与 task/step 的
hook 引用、runnerEvidence 对实际 runner 与策略的闭包、声明产物与 artifacts 的匹配、输出大小限制、
扫描证明、terminationEvidence 的平台充分性、onFail 与 policyDisposition 的一致性、重试序号及共享
预算，以及同一 `runId/taskId/attempt/hookId/executionAttempt` 只有一个 resultHash。哈希只证明内容
完整性，不证明 runner 真正执行或证据采集可信。

#### 16.9.18 Run manifest

`run-manifest.schema.json` 冻结一次 run 开始前的完整有效配置、每个默认/覆盖值的来源及实际运行依赖；
运行中的心跳、凭据、绝对 source/run/store 路径和可变机器探测值不得进入本对象。根对象只含
`schemaVersion="1.0.0"`、`manifest` 与 `manifestHash`；manifestHash 不参与自身摘要，以 ASCII 域
`proofrail:run-manifest:1\n` 后接内层 manifest 的 JCS canonical 字节计算 SHA-256。

内层 manifest 必含 `manifestId/createdAt/runId/chainId/chainDefinitionHash/effectiveChainHash/
sourceConfigEvidence/resolution/policyHash/parentSnapshotHash/bindings`。`chainDefinitionHash` 引用通过结构与
静态检查的 canonical chain definition；`effectiveChainHash` 引用另一份同版本 chain 对象，其中 profile、
chain、task、step 和内建默认均已展开，不再依赖缺省解释。两者可相等，但只有在输入本来已完整展开时
才允许相等。`sourceConfigEvidence` 是至少一项的唯一摘要数组，绑定 TOML、版本化 JSON 及批准的 profile
等解析输入；它们只作为不可变证据，不把本机路径写入 manifest。

`resolution` 是至少一项的严格数组，每项含 `effectivePointer/sourceKind/sourceHash/sourcePointer`。
pointer 使用 RFC 6901 JSON Pointer（空串表示文档根）；effectivePointer 必须唯一并指向 effective chain
中的一个最终叶值。sourceKind 为 `builtin-default|profile|chain|task|step`：builtin-default 要求
sourceHash/sourcePointer 均为 null；其余来源要求二者均非 null，sourceHash 命中 sourceConfigEvidence，
sourcePointer 指向该来源文档中实际提供值的位置。继承值记录最终提供它的层级，不记录中间拷贝；数组
整体替换或合并规则必须在解析前由协议固定，不能通过多条 resolution 暗示额外权限。

`policyHash` 是本次 run 的完整有效政策集合摘要，后续 evidence/review/receipt 只能引用它或其内已批准
的专用策略；`parentSnapshotHash` 绑定 run 启动时只读物化的已接受父快照。`bindings` 是至少一项的严格
数组，每项含 `kind/id/version/objectHash/capabilityEvidence`；kind 为
`adapter|harness|toolchain|hook|policy`，同一 kind/id 组合唯一。version 是该依赖报告并被策略接受的
非空版本字符串，objectHash 绑定实际加载的可执行文件、镜像、模板或策略对象，capabilityEvidence 至少
一项并引用启动前能力预检结果。绑定只含稳定身份和证据摘要，不含 token、环境变量值或宿主绝对路径。

manifest 一经被首个 run state-event 引用即不可改写。配置、profile、policy、父快照或任一 binding
发生变化必须创建新 run manifest；若已有副作用，则还必须暂停并走批准/恢复规则，不能仅替换摘要继续
旧 run。Schema 只检查单对象形状；checker 负责验证 chainId 与两个 chain 对象、sourceConfigEvidence
闭包、JSON Pointer 存在性和叶值覆盖完整性、默认/覆盖优先级、binding 唯一性、版本/摘要与实际加载对象
一致、能力证据满足声明需求、policy/父快照已批准，以及 runId 只绑定一个 manifestHash。哈希证明冻结
内容完整性，不证明配置来源可信、依赖安全或能力仍然可用；恢复前仍须重新 preflight，但不得覆写本
manifest。

#### 16.9.19 Signature receipt

`signature-receipt.schema.json` 为跨主机 adapter 记录、bootstrap 产物和发布校验和清单提供独立 detached
Ed25519 签名对象；它不向被签对象添加字段，也不把内容摘要本身误当身份认证。根对象只含
`schemaVersion="1.0.0"`、`receipt` 与 `receiptHash`。receiptHash 不参与自身摘要，以 ASCII 域
`proofrail:signature-receipt:1\n` 后接完整内层 receipt 的 JCS canonical 字节计算 SHA-256。

内层 receipt 必含 `receiptId/statement/signature`。statement 必含
`issuedAt/purpose/subjectKind/subjectHash/signer/keyId/algorithm/publicKeyFingerprint/trustPolicyHash`；
`algorithm` 固定为 `ed25519`：

- `purpose` 只能为 `cross-host|bootstrap|release`；`subjectKind` 只能为
  `adapter-record|bootstrap-artifact|release-checksum-manifest`，并按相同顺序一一对应，禁止用 release key
  给普通运行记录制造授权，或用在线 adapter key 冒充发布者。
- `subjectHash` 是被签对象已有的 canonical 内容摘要；statement 的签名输入为 ASCII 域
  `proofrail:signature-statement:1\n` 后接 statement 的 JCS canonical UTF-8 字节。签名只覆盖该输入，
  不覆盖 receiptHash，也不直接签宿主路径、文件名或传输包装。
- `signer` 是严格的 `{type,id}`，type 为 `system|operator|maintainer`；cross-host 要求 system，bootstrap
  要求 operator 或 maintainer，release 固定 maintainer。主体声明仍须由 trustPolicyHash 指向的批准信任
  策略验证，不能仅凭字符串自证。
- `keyId` 是信任策略中的稳定 ID；`publicKeyFingerprint` 使用本协议 SHA-256 wire 形式，计算对象是原始
  32 字节 Ed25519 公钥，不是 PEM 文本或显示字符串。私钥、公钥原文和密钥保管位置均不得进入 receipt。
- `signature` 是 64 字节 Ed25519 签名的 RFC 4648 base64url 无 padding 编码，固定 86 个字符；拒绝标准
  base64 的 `+`、`/`、`=` 别名，避免同一签名产生多种 wire 表示。

receipt 发布前必须验证 subjectHash 指向允许 kind 的真实对象、statement/signature 匹配、keyId 与指纹
处于 trustPolicyHash 声明的用途/有效期/状态内，并记录验证证据；验证证据作为独立 evidence/error 对象
引用 receiptHash，不反向写入 receipt，避免摘要环。密钥轮换或撤销不删除历史 receipt：checker 按
issuedAt 与策略的生效/撤销语义判断历史有效性；无可信时间源时不得把“签名数学有效”提升为“当时授权
有效”。同一 purpose/subjectKind/subjectHash/signer/keyId 可有多个不同 issuedAt 的 receipt，但相同
statement/signature 必须得到相同 receiptHash，冲突内容不可覆盖。

Schema 只检查单对象形状、用途/对象/主体判别和签名编码；checker/独立 crypto validator 负责 Ed25519
验签、subject 内容摘要、key fingerprint、信任链、时间与撤销、用途隔离和验证证据。本 Schema 不生成
密钥、不授权发布，也不表示 S1 已实现密码学验证。2026-09-08 简化策略将该 receipt 保留为跨主机或
后续签名/attestation 的可选能力，不作为 T017/T018 或 S1 exit 的强制门禁。

#### 16.9.20 Error set 与主错误

`error-set.schema.json` 冻结一次命令或持久操作返回的非空错误集合及唯一主错误，避免各调用方以不同顺序
选择 CLI 退出码。根对象只含 `schemaVersion="1.0.0"`、`errorSet` 与 `errorSetHash`；errorSetHash 不参与
自身摘要，以 ASCII 域 `proofrail:error-set:1\n` 后接内层 errorSet 的 JCS canonical 字节计算 SHA-256。

内层 errorSet 必含 `errorSetId/createdAt/operation/errors/primaryErrorId`。operation 是稳定 ID，标识产生
这组结果的命令或持久操作，不存自由文本命令行。errors 至少一项，每项严格包含
`errorId/errorHash/occurredAt/category/code`：errorHash 引用 `error.schema.json` 对象，其他字段复制其主错误
排序所需的不可变索引；checker 必须验证复制值与被引用 error 完全一致，errorId 与 errorHash 均不得重复。

primaryErrorId 必须命中 errors，且等于以下升序元组的唯一最小项：

1. `occurredAt`（最早观察到的失败优先，因此后续 cleanup/storage 报错不能覆盖原始失败）；
2. category 固定次序 `schema < static < policy < capability < transport < execution < integrity < storage < review < operator < internal`；
3. `code` 按 ASCII 字节字典序；
4. `errorId` 按 ASCII 字节字典序。

聚合器必须先持久化全部 error，再计算 error-set；不得为改变退出码而修改 occurredAt。若操作本身无法可靠
确定错误发生时间，使用核心首次观察该错误的 UTC 毫秒时间，而非远端未验证时间。CLI 按 primaryErrorId
对应 category 映射第 16.9.9 节退出码，报告仍展示全部错误。Schema 只检查集合形状和 code/category
分支；primary 命中、引用一致性、唯一性和排序由 checker 验证。error-set 不改变单个错误的 retryMode，
也不授权对整组错误自动重试。

#### 16.9.21 Ticket ledger、失败指纹与修复预算

`ticket-ledger.schema.json` 冻结同一 run 内、同一失败指纹的 append-only 票据账本。根对象只含
`schemaVersion="1.0.0"`、`ticketLedger` 与 `ticketLedgerHash`；ticketLedgerHash 不参与自身摘要，以
ASCII 域 `proofrail:ticket-ledger:1\n` 后接内层 ticketLedger 的 JCS canonical 字节计算 SHA-256。

内层 ticketLedger 必含 `ledgerId/runId/fingerprint/fingerprintInput/policy/entries/currentBudgetState`：

- `fingerprintInput={code,subject,failurePoint}` 是唯一指纹输入。code 必须来自第 16.9.9 节封闭目录；
  subject 严格包含 `kind/id`；failurePoint 是 checker 产生的稳定 ID，表示 step、hook、gate 或协议检查点。
  message、时间、attempt、绝对路径、原始 stdout/stderr、模型文本和证据摘要不得进入指纹，避免不稳定值
  绕过预算。fingerprint 以 ASCII 域 `proofrail:failure-fingerprint:1\n` 后接 fingerprintInput 的 JCS
  canonical 字节计算 SHA-256。
- `policy={policyHash,reviewThreshold,hardBlockThreshold}` 绑定 run manifest 已解析策略；两个阈值均为正整数，
  且 hardBlockThreshold 必须大于 reviewThreshold。账本创建后策略和阈值不可改变；恢复或修复不能扩大预算。
- entries 至少一项，按 `sequence` 从 1 严格递增。每项包含唯一 `ticketId`、sequence、recordedAt、attempt、
  fingerprint、`kind=failure|override-granted|resolved`、actor、evidence。failure 另含 errorHash 并必须引用同指纹错误；
  override-granted 必须由 operator/policy 主体签发并额外包含 `authorizationHash/expiresAt/maxAdditionalAttempts`；
  resolved 必须包含 `resolutionEvidence`，只能关闭待处理票据，不删除历史记录或重置 failure 计数。

failureCount 是 entries 中 `kind=failure` 的累计数量，跨 task attempt、进程重启和恢复单调增加。同一 errorHash
不得重复计数。`currentBudgetState` 必须按以下规则派生，不能由 writer 自由选择：

1. `failureCount < reviewThreshold`：`pending-review`；允许既定 self-heal 策略发起新 attempt，但仍消耗共享预算；
2. `reviewThreshold <= failureCount < hardBlockThreshold`：仅当存在未过期、未耗尽且晚于最近 failure 的有效
   override-granted 时为 `override-window`，否则保持 `pending-review` 并进入人工等待；
3. `failureCount >= hardBlockThreshold`：`hard-block`，在该 run 内不可回退、不可由 override 解锁，也不得通过
   新建 ledger、改变 failurePoint 或新 attempt 绕过。

override 只授权最多 maxAdditionalAttempts 次新的 repair attempt，不能改变 hardBlockThreshold；每次 attempt
至多消耗一次窗口。checker 必须拒绝 sequence 缺口、重复 ticketId/errorHash、指纹复制不一致、阈值非法、
无授权窗口、过期/超量 override、状态回退和同一 `(runId,fingerprint)` 的第二本账。Schema 只判单对象形状与
判别联合；计数、时间、引用、授权、唯一账本及状态派生由 checker 判定。任何 repair transaction 必须引用
ledgerId、fingerprint 和发起时的 ledger hash；不得仅凭 ticket 文本启动修复。

#### 16.9.22 Repair transaction

`repair-transaction.schema.json` 冻结一次受限修复的不可变 Prepare→Inspect→Validate→Promote 阶段链。
根对象只含 `schemaVersion="1.0.0"`、`transaction` 与 `transactionHash`；transactionHash 不参与自身摘要，
以 ASCII 域 `proofrail:repair-transaction:1\n` 后接内层 transaction 的 JCS canonical 字节计算 SHA-256。

内层 transaction 必含 `transactionId/createdAt/runId/taskId/sourceAttempt/nextAttempt/ledgerId/
ticketLedgerHash/fingerprint/policyHash/stages/status`。nextAttempt 必须大于 sourceAttempt；ledger/hash/fingerprint
必须匹配发起时的 ticket ledger，且 budget state 必须允许一次新 attempt。stages 为 1–4 项有序数组，阶段
只能依次为 prepare、inspect、validate、promote；每项包含 `stageId/stage/startedAt/completedAt/actor/
previousStageHash/outcome/evidence/errorEvidence/stageHash`。首阶段 previousStageHash 为 null，后续阶段必须
引用紧邻前一项 stageHash。stageHash 以 ASCII 域 `proofrail:repair-stage:1\n` 后接不含 stageHash 的阶段
statement JCS 字节计算 SHA-256。

- **Prepare** 绑定 parentSnapshotHash、beforeManifestHash、目标 targetIds、停机与写租约证据；成功时必须
  产生隔离的 candidateManifestHash，失败/不确定时为 null。
- **Inspect** 绑定同一 candidateManifestHash、diffHash、scopeEvidence 和 ownershipEvidence；只有
  `outcome=passed` 才允许 Validate，`failed|uncertain` 必须含错误证据。
- **Validate** 绑定同一 candidateManifestHash、validationPlanHash 与非空 hookResultEvidence；只有
  `outcome=passed` 才允许 Promote，`failed|uncertain` 必须含错误证据。candidate 或 plan 变化使结果陈旧。
- **Promote** 在再次验证停机、写租约、ticketLedgerHash 和 validateStageHash 后，将候选原子装入
  nextAttempt 的隔离工作区。`outcome=completed` 必须产生 resultingManifestHash；`failed|uncertain` 时该字段
  为 null 且必须含错误证据。不确定结果必须 reconcile，不能重放 Promote。

status 只能为 `in-progress|failed|uncertain|completed`：最后阶段成功但尚未到 Promote 时为 in-progress；
任一阶段 failed/uncertain 后不得追加阶段；completed 仅允许四阶段全部成功。Schema 通过 prefixItems 与
判别联合限制阶段形状和最大长度；checker 验证相邻摘要、时间、引用、候选不变、授权预算、目标边界、
实际停机/租约、门禁充分性及原子替换。repair Promote 不产生 accepted snapshot，不进入 PASSED，也不替代
第 16.9.14–16.9.15 节的独立 review 与 snapshot promotion；它只为 nextAttempt 提供起始工作区。

#### 16.9.23 Harness 与 toolchain 注册表

`harness.schema.json` 与 `toolchain.schema.json` 冻结 workspace language scope 所引用的工程适配和工具能力，
两者都是用户配置输入，不是运行时探测结果。根对象分别只含 `schemaVersion="1.0.0"` 与非空
`harnesses`/`toolchains` 数组；数组内 ID 必须唯一，未知字段拒绝。

harness 条目必含 `id/version/languages/toolchains/parameters/hooks/artifactGlobs`：

- languages 是非空稳定 ID 集合；首版随附 `generic|c|go` 只是发行支持范围，不形成核心封闭枚举；
- toolchains 是非空 toolchain ID 集合；引用必须存在，且 language scope 显式 toolchain 若存在必须属于该集合；
- parameters 是声明式参数定义，含稳定 id、`type=string|integer|boolean`、required 和可选 default；default
  必须匹配 type。参数只参与配置解析，不得拼接成单字符串 shell；最终值及来源进入 run manifest；
- hooks 是非空有序绑定，含 `phase=format|build|test|verify|integration`、hookId、required。hookId 只能引用
  `hook.schema.json` 注册项；harness 不复制 runner/命令/权限，避免形成第二套 hook 协议；
- artifactGlobs 使用第 16.9.4 节 managed glob，只描述待收集产物，不授予额外写权限。

toolchain 条目必含 `id/versionRequirement/source/platforms/probe/evidencePolicy`：source 只能为
`system-path|managed|container`；platforms 是非空 `{os,arch}` 集合，不含“任意主机路径”。probe 严格分离
`executable` 与 args，禁止隐式 shell；`versionRequirement` 是 1–128 字节可打印 ASCII 的工具原生约束文本，
不假装所有工具都遵循 SemVer。evidencePolicy 声明是否必须记录 executableHash、versionOutputHash 和
sourceEvidence；至少一项必须为 true，S1 随附 toolchain 必须三项全开。

Schema 判单条结构、参数 default 类型和 probe 参数形状；checker 验证 ID 唯一、harness/toolchain/hook 引用、
platform 唯一、artifact 边界及 S1 内置项策略。capability preflight 在任何执行前，经授权运行 probe 并验证
版本约束、来源、摘要与隔离能力；配置存在不证明工具已安装。探测输出只以脱敏摘要进入 run manifest
capabilityEvidence，环境变量值、绝对主机路径和凭据不得进入注册表或 manifest。harness/toolchain 版本或
对象摘要变化必须产生新 run manifest，不能修改活动 run 的既有绑定。

#### 16.9.24 配置所有权与确定性合并

人工配置只有两个 TOML 前端：`proofrail.toml` 拥有 chain/profile/task/step、documentation、policy 与注册表
引用；`workspace.toml` 拥有 source/run/store 位置、component/language scope 拓扑、平台选择及
adapter/harness/toolchain 选择。任一逻辑叶只能有一个文件所有；重复声明、未知键或把运行时 state、receipt、
探测结果写入配置均拒绝。解析器先分别严格校验，再转换为第 16.9 节版本化 JSON 对象；TOML 不是第三套
wire 契约。

有效配置按 `builtin-default < profile < chain < task < step` 从低到高解析，规则固定如下：

1. 缺失键表示继承；TOML 中不存在 JSON null 形式的“清除继承”，也不支持删除低层 map 键。
2. scalar 整值替换；object 仅对 Schema 已知键递归合并；array 整体替换，绝不拼接、去重合并或按 ID
  隐式 merge。显式空数组只在目标 Schema 允许空时表示“明确无项”，不等于继承。
3. 空字符串是实际值；凡目标字段要求非空即拒绝，不能把空字符串解释为 unset。类型变化、未知 enum、
  越界数值在生成 run manifest 前拒绝。
4. 权限、target、工具、网络、预算、waiver 与 secret 引用同样遵循整体替换；高层不得通过数组合并意外
  扩权。后置 checker 仍验证最终值未超过 owner authorization/policy 上限。
5. 每个最终叶必须在 run manifest `resolution` 中恰有一项 RFC 6901 pointer 来源。builtin-default 的
  sourceHash/sourcePointer 为 null；其余来源绑定对应输入对象摘要与 pointer。无来源、多来源或指向容器而
  非叶值均拒绝。

用户可读 TOML、严格中间对象、完全展开的 effective chain 与 resolution 表都进入 sourceConfigEvidence
引用闭包；摘要变化创建新 run。`config explain <pointer>` 只读输出最终值（秘密仅显示引用/脱敏状态）、
来源层、sourceHash/pointer 和覆盖链，不执行 probe/hook/agent，不回写配置。环境注入只解析 secret reference
或本机位置，值不进入 canonical 配置；运行时心跳、预算消耗和能力证据永不反向合并到用户文件。

#### 16.9.25 Managed change-set

`change-set.schema.json` 冻结 `managed-change-set` 的输入事实：单个 task attempt、父 snapshot、写前/写后
manifest 及 1–10000 个全局有序 operation。操作封闭为 `create-file|delete-file|replace-exact|insert-before|
insert-after`；每项绑定相对 path、sequence、beforeHash/afterHash 和至少一个精确 assertion。create 要求
beforeHash=null 并显式选择 lf/crlf；delete 要求 afterHash=null；已有文本只能 `preserve-existing`。所有
文本载荷内部只用 LF 且不含 NUL；目标有混合行尾、不可解码或声明外编码时拒绝，不猜测转换。

replace/insert 只按完整字节解码后的 exact text 匹配，不接受 regex、模糊定位或“首个即可”；调用方声明
expectedMatches，insert 固定为 1。insert 必须带稳定 marker，写前该 marker 文本出现 0 次、写后恰好 1 次；
replace 可选 marker，但提供时同样遵守 0→1。markerId 在 change-set 内唯一，marker 文本必须包含于该操作
产生的 replacement/content，任何重复、碰撞或已存在均 first-fail-stop。assertion 在指定 before/after
阶段判 exact-occurrences 或 absent；空匹配文本拒绝。

checker 先读取并锁定全部目标，校验 managed target、路径/链接、父与写前 manifest、operationId/sequence
从 1 连续唯一，再按数组顺序仅在内存模拟；同一路径可多次操作，但每项 beforeHash 必须等于前一模拟结果，
最终 afterHash/afterManifestHash 必须逐字节一致。任一失败不得写文件。全部通过后，applier 把 changeSetHash、
旧/新字节摘要和写入计划持久化到 journal，再逐文件临时写、校验、原子替换并全量后验；外部改动、崩溃或
回滚不确定进入暂停/隔离，禁止部分成功。changeSetHash 覆盖除自身外的 JCS 对象；正文/manifest 摘要覆盖
实际文件字节，不规范化 BOM、编码或行尾。

#### 16.9.26 跨记录与信任链 checker

`verification-report.schema.json` 是独立 checker 的可审计输出，不替代各对象 Schema。输入是明确 subject、
trustPolicyHash 和按对象摘要去重的闭包；checker 必须从内容存储重新读取每个对象、验证 JCS 摘要和版本，
不得信任调用方提供的已解析字段或投影。检查按固定次序执行：event-chain、reference-closure、identity-binding、
attempt-binding、snapshot-lineage、evidence-completeness、review-authorization、promotion-reader、config-resolution、
registry-reference、change-set-transaction、repair-stage-chain、ticket-budget、queue-fencing、signature-trust、
lifecycle-authorization。只执行 subject 适用的子序列，report 内 checkId 唯一且保持该相对顺序。

每项结果只可为 passed/failed/incomplete。passed 要求非空独立 evidence 且无 errorEvidence；结构/语义冲突为
failed，缺对象、无法取得撤销新鲜度或平台事实为 incomplete，两者均带 error 证据并 fail closed。总 outcome
为最严重结果：任一 failed 即 failed，否则任一 incomplete 即 incomplete，否则才 passed；空检查集、跳过适用
检查、重复记录摘要或记录未进入闭包均拒绝。报告只陈述验证事实，不改变状态、授权、review 或 promotion。

信任链检查须验证 detached signature、purpose/subject 配对、keyId 与公钥指纹、授权时刻的 policy、签发者
范围、撤销/到期和完整前序摘要；哈希完整不等于身份可信。跨记录时间只验证明确的因果下界，不把不同时钟
的墙钟顺序当唯一依据。T003 独立 oracle 必须对每个检查至少提供一正一反 fixture，并验证不同记录排列产生
同一决定；T004 才提供 OS 原子性、进程和 capability 的实测事实。

#### 16.9.27 PC-01 计划预览记录

`plan-preview.schema.json` 冻结纯离线只读预览：绑定 chain/workspace/effective-config/policy 摘要，并列出
逻辑 source/run/store 引用、读写 target、网络需求、step/阻断 gate、review 点、预算、空间估算、排除项和
能力状态。持久记录不含绝对主机路径；渲染器可在本机解析 location ref，但不得写回记录。

mode 恒为 `offline-read-only`；生成路径禁止启动 agent/hook/probe、访问网络/credential provider、安装插件
或取得写租约。planned/unknown/unavailable 不得带伪造证据；observed/verified 必须引用既有独立证据，且
记录生成本身不能产生该证据。ready 要求无 blockingEvidence；任何静态缺失或能力不确定导致 blocked 并引用
错误证据。`--json` 与终端展示必须来自同一 previewHash，报告写文件是调用者另行授权的外层动作。

#### 16.9.28 PC-02 导出记录

`export-record.schema.json` 把交付导出与 task PASSED、chain COMPLETED、外部发布分离。记录绑定已接受
snapshot、review、completed promotion 和 passed verification report，以及 task attempt、目标逻辑引用与
解析后 destinationIdentityHash。目标前置恒为 absent；目标已存在、与 source/run/store 发生 canonical
identity/ancestor/alias 冲突或引用闭包不完整时拒绝，绝不覆盖。

completed 必须有非空导出 entries、packageManifestHash 和完成证据且无 errorEvidence；failed/uncertain
必须保持 entries 为空、packageManifestHash=null 并带错误证据。条目路径、类型、原始字节摘要与大小需同
source snapshot 一致，排除项按 secret/cache/machine-environment/unsupported-type 明列。实现先在同目标文件
系统临时目录构造、逐项复核，再发布完成记录；临时失败或无法证明原子发布时不得留下可被 reader 接受的包。
重试只可在相同 export identity 下核验已知临时对象，不可覆盖未知内容。导出记录不改变任何既有状态或 receipt。

#### 16.9.29 PC-03 授权与撤销记录

`authorization-record.schema.json` 是 append-only 的 grant/revocation 判别联合。grant 只能由 operator 或已
信任 policy 签发，绑定 authorizationId、runId/runManifestHash、policyHash、task/step/tool/target/network/
effect 范围、调用/token/时长/attempt/货币预算和 expiresAt；聊天文本、仓库内容、agent 输出不是授权来源。
checker 验证签发者权限、签名（需要时）、issuedAt < expiresAt、范围是 manifest/policy 的收窄且 S1 不含
external-write。空列表表示未授权该类能力，不表示不限。

revocation 引用原 authorizationId/hash，立即阻断新 agent/hook 投递、新副作用与 snapshot acceptance；活动
进程进入受控停止。stopDisposition 区分 not-required/requested/completed/uncertain：只有 completed 可证明
已经停止，requested/uncertain 必须保留 residualRiskEvidence。撤销记录不删除或改写 grant，也不声称撤销
已有外部副作用。每个副作用前及 acceptance 前，checker 均以当时时间和完整撤销链重新求有效授权；过期、
撤销状态不明或能力隔离不足均 fail closed 到 PAUSED。waiver 不能扩大授权，也不能绕过完整性、秘密保护、
单写者、写者停机或独占租约不变式。

#### 16.9.30 PC-04 副作用与恢复记录

`effect-record.schema.json` 用 classification/observation/recovery-diagnosis 三类不可变记录区分可信策略声明、
实际一次动作和只读诊断。classification 绑定 hook/adapter/manual-action 定义摘要、policyHash、effectClass
（read-only/local-discardable/external-write）、外部系统与恢复保证；模型自报或命令名/dry-run 文本不能作为
分类证据。S1 checker 对 external-write 一律拒绝执行，read-only 网络仍须 PC-03 精确授权和可实施隔离。

observation 绑定 run/task/attempt、classification、authorization、稳定 operationKey 和 completed/failed/
uncertain 结果；每次潜在副作用在执行前持久化身份，崩溃或响应未知保留 uncertain，不得更换 key 后盲目
重试。文件 rollback 只覆盖 local-discardable 工作区；外部动作至多 reconcile 或补偿，不得标为原子回滚。

recovery-diagnosis 恒为 `read-only-redacted` 且 mutationsPerformed=false，列出最后 accepted snapshot、journal、
受管进程、未知副作用证据和允许的人工动作。clear 要求没有未知副作用或错误；blocked 不自动选择 resume，
也不删除锁、截断日志、停止进程或发送模型。任何写操作必须成为后续独立授权动作及新记录。

#### 16.9.31 PC-05 成本账本

`cost-ledger.schema.json` 是 owner/project/run 范围的 append-only allocation/reservation/settlement 账本。
金额统一用非负整数 amountMicros 和 ISO 4217 三字母 currency，禁止二进制浮点；pricingMode 为 documented/
subscription/unknown，并保留 pricingVersion 和证据。allocation 必须引用新 authorization 及前一 limits 摘要，
只追加不改写；共享 owner/project 上限跨 run 计算，创建新 run 不能重置。

每次模型调用发送前先持久化 reservation，绑定 requestId、稳定 idempotencyKey、授权和最坏可界定金额、调用
数/token。settlement 一对一引用 reservation：observed/estimated 要给 amount 和 provider evidence；unknown
允许 amount=null，但原预留继续占用且不得再次花费。失败、超时、取消和重试均须结算；同 requestId 或
idempotencyKey 的重复回执不得重复计费。entries 的 sequence 从 1 连续，summary 是可重建投影，checker
逐项复算金额/调用/token、币种、授权时点和 hard limit；不一致阻断新调用。

subscription/unknown 定价可令货币金额为 null，但 modelCalls/tokens/wallClock/attempt 等本地可执行上限仍
必须生效；报告明确“货币账单不保证”，不得把供应商不可控超额宣称为已阻止。离线无模型运行仍建立零调用
预算事实，以便收益报告区分无费用与未知费用。账本不含 prompt、仓库内容、凭据或供应商秘密。

#### 16.9.32 PC-06 生命周期记录

`lifecycle-record.schema.json` 是 release/backup/retirement 判别联合。release 绑定精确版本、二进制摘要、
依赖版本/摘要/许可证、SBOM、校验和清单、支持矩阵、能力、平台和已知限制；signature receipt 可为 null。
无签名时 revocationFreshness=unknown 且无撤销核验证据；有签名时仍须严格验证其摘要、授权和撤销证据。
SHA256SUMS 只证明内容与清单一致，不证明发布者身份。

backup 绑定 source store/schema、目标逻辑引用与 identity 摘要、写者停机证据、全部 object/event segment/
reference root、secret 扫描、verification report 和在新隔离 store 的 restore evidence。completed 只允许
closureStatus=complete、秘密 excluded、非空对象/根/恢复证据及 backupManifestHash；failed/uncertain 不得
发布完成 manifest。未知 schema、活动写者状态不明或闭包不全均拒绝，保留原 store 且不做就地迁移。

retirement 记录 deactivate/uninstall/delete-data/quarantine-secret，先绑定进程停机、adapter 撤销和保留/
删除 inventory。共享 SessionBridge 与用户 toolchain 恒为 preserved；默认 retentionDisposition=retain。
delete-authorized 必须引用独立人工删除授权；审计锁或引用冲突须有人工策略决定，否则失败。秘密事故只隔离
对象、限制访问、撤销凭据并阻止外发，历史摘要/签名不得静默重写；处置记录只含证据摘要，不含秘密值。

---

## 17. S0 实施就绪门禁

只有以下条件全部满足，才允许进入 S1 编码：

1. 第 16.3 节全部 P0 文档完成评审，术语、状态名、错误分类和所有权无冲突。
2. chain/task/step/hook/ticket/receipt/snapshot manifest 的 JSON Schema 有合法与非法黄金样例，
  并通过独立 validator；协议包含版本与兼容规则。
3. 威胁模型完成 STRIDE 等结构化评审，S1 强制安全测试已映射到风险与责任模块。
4. whois 仅作为映射样例；至少再用一个小型非 C 示例证明核心模型没有语言或仓库依赖。
5. Go/TUI、原子文件操作、进程树停止、IPC/文件队列和跨平台路径规则均有短周期技术原型结论。
6. S1 backlog 的每项工作都映射到 R1–R22、模块、验收测试与明确非目标，并给出依赖顺序。
7. 发布平台、Go 版本、第三方依赖许可、支持周期、漏洞响应和发布信任方案已形成 ADR。
8. 用户明确批准 S1 范围、风险、资源预算与 whois 影子验证方案。
9. R18 step schema 与 UI 原型覆盖 code/build/verify/noop，R19 bootstrap ADR 明确 seed 固定 commit/摘要、
  外部 oracle、候选隔离、批准主体和失败回滚。
10. R20 component/language scope schema 明确 target 所有权、harness 绑定、依赖图、共享生成物和
  整任务回滚；C+Go 与 C+JavaScript+Python 黄金配置可由 S0 validator 校验。真实任务执行分别是
  S1、S2 的 exit gate，不构成进入 S1 编码的前置条件。
11. R21 handoff schema、状态机和威胁模型明确单写租约、允许写入范围、秘密输入、超时/断线、归还复检
  与证据最小化；合法和非法交接黄金配置可由 S0 validator 校验。
12. R22 target class、documentation policy、impact rule、生成物权威方向和 waiver 结构已进入 schema；
  合法协同变更、必需文档缺失和循环生成关系黄金配置可由 S0 validator 判定。
13. 第 19 节 PC-01–PC-06 的 S1 最小范围有对应契约、正反样例、责任模块和预算评审：只读演练无
  隐式执行、已接受结果只导出不回写、授权撤销阻断新副作用、外部副作用可识别、费用预留不重用、
  备份/恢复/停用不丢证据。其运行验收属于 S1 exit；S0 只要求规范与独立样例验证。

任一项失败时状态为 `NOT_READY`；允许继续完善文档或原型，但不得以试写生产代码替代设计门禁。

---

## 18. 术语与缩略语

本节给出本文英文词汇的推荐中文译法和在 ProofRail 中的特定含义。代码、配置键、协议字段与命令
保留英文；中文说明优先使用本表译法。未特别说明时，术语不代表某个特定厂商或实现。

### 18.1 领域与配置

| 英文/缩写 | 推荐中文 | 本文含义 |
|---|---|---|
| Schema / JSON Schema | 结构规范 / JSON 结构规范 | 对配置或协议数据的字段、类型、必填项和约束进行机器可验证的定义；不是数据库表结构。 |
| chain | 任务链 | 按顺序执行的 task 集合及其全局策略。 |
| task | 任务 | 以一个父快照为输入，经若干 step、评审后产生新快照的执行单元。 |
| step | 步骤 | task 内的有序操作单元，类型为 `code`、`build`、`verify` 或 `noop`。 |
| harness | 工程适配包 | 面向某种语言或项目类型的一组模板、默认 hook、工具探测和证据规则；如 C、Go harness。 |
| composite harness | 组合工程适配包 | 为同一任务中的多个 language scope 或 component 组合各自 harness，并编排跨语言/跨组件门禁与证据。 |
| component | 工程组件 | 产品内具有稳定 ID、相对 root、源码作用域和依赖关系的逻辑模块；一个 component 可含多种编程语言。 |
| language scope | 编程语言作用域 | component 内由编程语言、target 集合、harness、工具链和依赖共同定义的执行边界。 |
| polyglot task | 多编程语言任务 | 在同一 task 中修改并验证两种或更多编程语言的源码，最终整体接受或整体拒绝；与自然语言国际化无关。 |
| interactive development | 交互式开发 | 需要操作员实时使用调试器、GUI、REPL、设备或根据反馈迭代代码的开发方式。 |
| handoff pack | 交接包 | 人工接管前冻结的目标、写入边界、当前证据、复现命令、预算、期限和返回条件。 |
| manual handoff | 人工交接 | 引擎在安全边界暂停，将隔离工作区的唯一写租约临时交给操作员，归还后强制复检。 |
| supervised execution | 监督执行 | 代理继续执行时由人实时观察和指导的模式；仍受结构化输入、租约和证据策略约束。 |
| execution mode | 执行模式 | `code` step 的执行主体策略：`autonomous`（默认，代理自主执行）、`supervised`（人监督代理）或 `manual-handoff`（人工接管写租约）。 |
| profile | 配置预设 | `minimal`、`standard`、`strict` 等成组默认策略；可被显式 task/step 配置覆盖。 |
| adapter | 适配器 | 将外部 AI、编辑器或通信通道转换为 ProofRail 内部协议的边界组件。 |
| runner | 执行器 | 按声明运行本地命令、容器或远程命令，并归一化退出状态和证据的组件。 |
| canonical JSON | 规范化 JSON | 按固定编码、字段与排序规则生成的唯一 JSON 表示，用于稳定哈希和签名。 |
| manifest | 清单 | 描述文件、对象、配置或证据及其哈希、关系和版本的机器可读索引。 |
| payload | 载荷 | 清单或票据所引用、需要传输或实际应用的结构化内容。 |
| lifecycle | 生命周期 | 对象从创建、运行到终态所允许的状态和转换规则。 |
| target registry | 目标注册表 | 任务定义中目标 ID、路径、类型和生命周期的权威映射。 |
| target class | 目标类别 | `source`、`test`、`config`、`documentation`、`generated` 等分类，用于选择所有权规则和门禁。 |
| documentation policy | 文档策略 | 规定任务是否必须、按影响、可选或禁止修改文档的显式策略。 |
| impact rule | 影响规则 | 将代码/配置 target 或标签的变化确定性映射到必须同步的文档 target 和门禁。 |
| source-of-truth | 权威源 | 某组派生代码或文档唯一允许被直接编辑、并据此生成其他文件的规范来源。 |

### 18.2 执行、门禁与证据

| 英文/缩写 | 推荐中文 | 本文含义 |
|---|---|---|
| baseline / `baseline-0` | 初始基线 | 链开始时从当前工作树捕获的不可变内容寻址快照。 |
| snapshot | 快照 | 某个已接受任务输出的不可变源码/产物状态，作为后续任务输入。 |
| gate | 门禁 | 决定流程能否推进的机器或人工判定点。 |
| hook / gate hook | 钩子 / 门禁钩子 | 挂载到指定步骤的构建、测试、验证、清理或评审动作。 |
| PTY | 伪终端 | *Pseudo Terminal*；为需要真实终端语义的交互命令提供输入、回显和信号处理能力。 |
| REPL | 交互式解释环境 | *Read-Eval-Print Loop*；逐条读取、执行并显示结果的开发或调试环境。 |
| checker | 静态检查器 | 在实际写入或执行前校验任务定义、操作唯一性、幂等性和断言的组件。 |
| applier | 应用器 | 将已验证 change-set 按 journal 协议写入隔离工作区的组件。 |
| change-set | 变更集 | 一组有版本、可验证并可整体应用或回滚的文件修改。 |
| journal | 事务日志 | 原子写入前记录计划和旧状态、用于崩溃恢复或回滚的持久记录。 |
| receipt | 回执 | 对一次状态转换、评审、发布或恢复结果的结构化机器事实。 |
| ticket | 票据 | 描述待处理事件、故障、授权范围和下一动作的结构化工作项。 |
| evidence pack | 证据包 | 汇集变更、日志摘要、门禁结果、产物哈希、票据和回执的任务档案。 |
| artifact | 产物 | 构建输出、报告、日志、清单、证据或其它由流程产生的文件/对象。 |
| golden test/sample | 黄金测试/样例 | 以冻结的期望输入输出作为比较基准的回归测试。 |
| replay | 重放 | 用相同输入和协议事实重新执行或重建状态，以验证幂等性和可恢复性。 |
| attempt | 尝试次 | 同一 task 的一次独立执行；重试增加 attempt，但不改变 task ID。 |
| first-fail-stop | 首错即停 | 遇到第一个阻断错误立即停止，不继续执行后续操作以免扩大污染。 |
| noop / no-op | 无操作 | 经明确声明且带原因、不运行代理或命令但仍产生回执的步骤。 |
| `WAITING_FOR_OPERATOR` | 等待操作员 | task/step 已在安全边界暂停，等待人工输入、接管、归还或决策的非终态；不得视为失败、通过或离线证明。 |
| Prepare / Inspect / Validate / Promote | 准备 / 检视 / 验证 / 提升 | 在隔离候选上依次建立事务、检查效果、执行门禁并原子替换正式对象的四阶段修复流程。 |

### 18.3 安全与可靠性

| 英文/缩写 | 推荐中文 | 本文含义 |
|---|---|---|
| fail-close | 失败关闭 | 证据不足、状态不明或校验失败时拒绝继续，默认进入安全阻断状态。 |
| idempotent / idempotency | 幂等 / 幂等性 | 同一操作重复执行不会产生额外变化或不同结果。 |
| marker | 标记 | 由特定操作产生、用于证明该操作已应用且可唯一识别的稳定文本或事实。 |
| fingerprint | 故障指纹 | 从错误类别、位置和关键证据归一化得到的故障身份，用于去重和重试预算。 |
| lease | 租约 | 带有效期的执行权；过期不自动等于可接管，仍须验证旧写者失效。 |
| watchdog | 看护器 | 监测进程、心跳和超时并触发受控状态转换的组件。 |
| Merkle root | Merkle 根哈希 | 由分层内容哈希汇总得到的根值，用于证明一组对象的整体完整性。 |
| TTL | 存活期限 | *Time To Live*；候选快照或临时产物可保留的时长。 |
| STRIDE | 威胁建模分类 | 冒充、篡改、抵赖、信息泄露、拒绝服务、权限提升六类威胁。 |
| secret | 秘密信息 | 密码、令牌、私钥等不得写入配置、日志、快照或证据包的敏感值。 |
| sandbox | 沙箱 | 由 OS、容器或等价机制实施的权限/资源隔离；单独目录不等同于安全沙箱。 |

### 18.4 接口、界面与文件格式

| 英文/缩写 | 推荐中文 | 本文含义 |
|---|---|---|
| CLI | 命令行界面 | *Command-Line Interface*；通过命令和参数操作 ProofRail。 |
| TUI | 终端用户界面 | *Terminal User Interface*；在一个终端内提供交互式状态、日志和操作视图。 |
| IPC | 进程间通信 | *Inter-Process Communication*；ProofRail 与本地宿主 adapter 之间的版本化通信通道。 |
| API | 应用程序接口 | 模块或进程之间约定的调用与数据契约。 |
| MCP | 模型上下文协议 | *Model Context Protocol*；后续可选 AI adapter 协议，不属于 v1 核心承诺。 |
| JSON / JSONL | JSON / 逐行 JSON | 结构化数据格式；JSONL 每行一个独立 JSON 对象，适合队列和事件流。 |
| YAML / TOML | YAML / TOML 配置格式 | 面向人工编辑的可选前端格式，运行前统一转换为 canonical JSON。 |
| chain-file | 任务链文件 | 用户维护的任务顺序、目标与策略入口。 |
| run / run directory | 运行实例 / 运行目录 | 某次链执行及其状态、日志、候选和证据的独立归档目录。 |
| run manifest | 运行清单 | 一次运行开始时冻结并哈希绑定的最终有效配置。 |
| context envelope | 上下文信封 | 投递给 AI 的最小、版本化任务事实集合及证据引用。 |
| capability preflight | 能力预检 | 启动前确认 runner、工具链、隔离、网络和 adapter 能力满足声明要求的检查。 |
| outbox | 发件箱 | 执行面只能追加写入、由控制面读取确认的消息或结果队列。 |
| control plane / execution plane / evidence plane | 控制面 / 执行面 / 证据面 | 分别负责状态命令、实际动作和不可变审计事实的架构边界。 |

### 18.5 开发、发布与演进

| 英文/缩写 | 推荐中文 | 本文含义 |
|---|---|---|
| dogfooding | 自用验证 | 使用 ProofRail 执行真实 ProofRail 或 whois 工程任务，以验证产品能力。 |
| shadow mode | 影子模式 | 新系统只观察和比较判定，旧系统仍负责实际执行。 |
| bootstrap | 初始引导 | 在尚无可信上一版本时，通过常规构建、测试和人工审计建立首个可信 seed。 |
| seed / host | 种子版本 / 宿主版本 | 用于编排和验证下一候选版本的已发布可信 ProofRail 二进制。 |
| candidate | 候选版本/候选产物 | 尚未获准发布或提升、必须保持隔离的待验证结果。 |
| clean-room self-hosted | 洁净环境自托管 | 候选在隔离的新进程、工作区和存储中重放固定验收链。 |
| oracle | 外部判定器 | 独立于候选实现、用于判定规范结果的测试程序、旧版引擎或人工门禁。 |
| self-hosting | 自托管 | 使用已发布 ProofRail 构建和验证下一版本 ProofRail 的开发方式。 |
| ADR | 架构决策记录 | *Architecture Decision Record*；记录重要设计选择、背景、取舍和后果。 |
| CI | 持续集成 | *Continuous Integration*；在受控环境自动执行构建和测试。 |
| race test | 竞态检测测试 | 检测并发程序数据竞争的测试；Go 通常使用 `go test -race`，仅在支持的平台运行。 |
| S0–S3 | 实施阶段 | 表示交付时序与依赖，不表示优先级。 |
| P0–P2 | 优先级 | 表示需求重要性，不表示实施阶段。 |
| MVP | 最小可用产品 | *Minimum Viable Product*；满足 S1 验收标准的首个可运行产品范围。 |
| cgo / `CGO_ENABLED=0` | Go 调用 C 机制 / 禁用 cgo | 是否允许 Go 构建依赖 C 工具链和动态库；核心发布默认禁用。 |

## 19. 产品闭环与生命周期细化（2026-09-06）

本节是 R2/R4–R6/R9/R10/R12/R14/R16/R17/R19 的细化，不改变任务状态名、默认无 Git 写入、
SessionBridge silent 边界或两代信任原则。具体 wire 字段以第 16.9.27–16.9.32 节 Schema 为准。
以下 S1 是建议纳入首版的最小范围；对应 wire 字段已在第 16.9.27–16.9.32 节冻结，但 T003 独立样例、
T004 能力实测及后续门禁完成前仍保持 NOT_READY。

### 19.1 PC-01：从首次试用到可解释运行

- S1 提供离线、无 AI、非秘密的小型示例和只读执行计划预览，复用 init/validate/config explain。
  显示源目录/运行目录、读取/写入/网络范围、步骤/阻断门禁、评审点、预算、空间估算、排除项与缺失能力。
- 预览不得调用 AI、hook、插件安装、凭据提供方或网络；连版本探测命令也属于执行，须单独明确授权。
  静态检查不能确定的能力标为“未探测”，不能伪称已通过。显式请求的报告写入只允许到用户指定输出。
- minimal/standard/strict 仅改变可选默认，不可关闭哈希、独立接受、单写者等强制不变式。
  报告明确 planned/observed/verified/unknown，提供失败原因和一个可执行的下一步，不只给状态码。
- S1 接受标准：新用户用随附夹具不花模型费用完成预览；恶意配置中的 hook 不被启动；无色/窄终端
  与 --json 均能得到同一决策事实。S2 再扩展图形向导和终端自然语言本地化。

### 19.2 PC-02：可交付的成果，而非只有内部快照

- S1 支持将已接受快照的源码/文档、变更清单、父/目标摘要、验证与评审引用导出为独立交付包。
  明确区分 task PASSED、chain COMPLETED、交付包已导出和外部产品已发布，四者不可互相推断。
- 交付包写到显式指定、与源/run/store 不重叠的新目标目录；目标已存在或发生别名冲突时拒绝覆盖。
  引擎不自动回写源工作树、不 commit/push，不将 candidate 伪装为可交付结果。
- 导出预先核验对象完整性、版本、秘密与路径；临时写入失败不出现“完成”包。重试校验包身份，不覆盖未知内容。
  排除的 secret、缓存、机器环境和不支持文件类型必须列出，导出不保证这些外部状态可重建。
- 在空白隔离目录离线核验交付包；缺失/篡改拒绝。交付记录是独立新证据，不改写原 review 或已接受快照。
  S2 可评估补丁/外部 PR 集成，仍需外部显式授权，不能引入核心 Git 写权限。

### 19.3 PC-03：授权、撤销与审批可达性

- S1 将运行授权明确绑定主体、run/manifest 摘要、工具/路径/网络范围、预算和有效期；内容来自人批准的策略，
  不能把聊天文本、仓库文件或模型回复提升为授权。先有授权，再允许 agent/hook 执行。
- 每次新副作用和接受前重新检查授权；撤销/过期阻断新投递和发布，并进入既有 PAUSED 流程。
  进行中的进程请求受控停止，不能把撤销描述成已经瞬间停止，须保留停止结果与残余风险。
- S1 单用户使用本机可信操作身份和授权记录，不假称不同模型即独立安全主体；写权限无法分离时按能力拒绝。
  waiver 不能绕过完整性、独占写、进程停机或秘密保护等强制安全不变式。
- S1 TUI/CLI 提供待审批队列和原因/到期/下一动作；重启后可恢复。等待不会自动批准。
  S2 通知/webhook 只传脱敏摘要，失败不改变任务状态；远程审批和 RBAC 另做身份认证设计。

### 19.4 PC-04：外部副作用与恢复真实性

- 文件回滚仅恢复受控文件，不能撤销网络发布、邮件、数据库写入、包上传或设备操作。
  S0 hook/adapter 能力声明必须区分只读、本地可丢弃写和外部/不可逆副作用；声明来自可信策略而非模型自报。
- S1 默认拒绝部署/上传/外部变更；必要只读网络访问须明确 host/port/purpose 与可实施的策略。
  无法证明所需限制可执行则拒绝，不能靠命令名或 dry-run 字样判断安全。
- 已有旧系统/人工外部动作只记录观察与关联引用，不纳入“已回滚”保证。副作用结果不确定时暂停对账，
  不盲目重试，不以换 requestId 避开幂等控制。后续补偿动作也不是原子回滚。
- S1 提供恢复计划与诊断摘要：最后已接受快照、未完成 journal、受管进程证据、未知项和可允许动作。
  诊断默认只读脱敏，不发送模型；活动 run 的检查不得偷删锁/截断日志。备份一致性或清理要求停机时必须先证明。
- S2 经独立 ADR 才支持外部写 runner、幂等外部 API 和补偿协议；S1 不承诺通用部署引擎。

### 19.5 PC-05：成本账本与可解释收益

- S1 在 run 级预算内为每次模型调用预留最坏可界定成本，同时限制调用数、token、墙钟与 attempt。
  费用有币种、价格版本/来源和 estimated/observed/unknown 标识；计费条款不明不能默认为免费。
- 发起调用前持久化预留；成功、失败、超时及重试均可产生费用。超时/崩溃后的未知结算保留占用，
  未对账不得再次使用同一额度；预算增加要新授权并留证，不能重新开 run 偷绕过所有者配置的共享上限。
- 支持无需模型的离线模式；已订阅产品无法获精确单次价格时明确计量限制，采用用户批准的调用/token
  硬上限而不声称保证货币账单。不可控的供应商计费超额不得被宣传为已技术阻止。
- 本地报告至少有已接受任务数、拒评/修复次数、人工介入、等待/执行时长、估算/实际费用及未知余额。
  无默认遥测，不上传仓库或提示。S2 再加跨 run 成本趋势；S3 收费/账户/云管理须单独商业验证。

### 19.6 PC-06：安装到退役的生命周期

- S1 发行物附能力/支持矩阵、固定 commit、GitHub CI 结果、精确依赖版本、SBOM/许可证、SHA256SUMS 和
  已知限制。SHA256SUMS 只证明内容与清单一致，不证明发布者身份；签名/attestation 为后续增强。
- 升级/恢复先检查支持的 schema 范围、停止相关写者、备份并核验完整引用闭包；密钥/凭据不入备份。
  S1 对未知格式拒绝迁移、保留原件，提供在新隔离 store 的恢复演练；不能仅备份 state 引用却遗漏对象。
- S1 停用/卸载先停进程、撤销适配器授权并展示保留/删除清单，默认保留 run/store 和审计证据。
  数据删除是独立显式确认动作，审计锁定或有引用的对象不可绕过 GC；不删除共享 SessionBridge 或用户工具链。
- secret 误入不可变证据时，隔离并限制访问、撤销凭据、阻止外发；不得静默改写并重新签名历史。
  依法或依用户要求删除与审计保留冲突时需人工策略决策及不含秘密的处置记录，不承诺绝对永久保留。
- S2 提供显式版本迁移工具、支持期/废弃提醒和经用户确认的更新流程；无人值守静默自更新不是 S1 必需。

### 19.7 成本与范围纪律

上述最小能力扩展现有 console/chain/taskdef/snapshot/evidence/gates/tickets/adapters，不增加商业后台、
账号计费系统、云存储或独立聊天产品。优先使用确定性夹具验证业务结果，不为产品分析调用额外模型。
阶段是否可用要看“安全完成用户目标”，而非功能条目数量；产品收益必须由已接受任务成本和人工介入实测证明。
