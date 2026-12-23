# P136「S2-LAUNCH-TERMINAL-DURABILITY」架构设计方案书（① deep-reasoner · 只读 · 供停点 1 裁定）

## 1 分析结论

- **可行性**：装置与代码接缝全部在位——阶段钩子对 L/T 同样触发（`agent_runner_replay_store.go` 钩子注释明示 launch/terminal 各记录均在列）、解析器已按 (平台×前提×记录类) 参数化、P134 rig 有 4 脚本 A7 形态先例。**矩阵与证据生产可行**。
- **核心张力**：目标 ②③④ 预设「L/T 增填两条后 c6slot 构建 proven」，但 CONTRACTS 现状使其**不可机械达成**：C6 接缝范围（CN `:247` 段）明令「仅 R/C 记录采用槽容器…显式禁止把其它记录迁入槽容器，若后续评估认为必须迁，停下升级用户裁决」；B1 升级前置 (ii)「允许集按附件 C 逐轮可复算」的附件 C 只有 C6 槽阶段表；B3b 纪律 C1 基线臂决定格 ∅、永不 proven。⇒ **机制裁决必须先于接线设计**（见 §8-a）。
- **复杂度**：高（机制语义裁定未决 + 崩溃注入 + 生产解析器深水轮）；**工作量**：M-L，50–100 轮矩阵（每轮分钟级）+ rig fork + 接线/测试 + 全链审查，与 P134 同量级。本机执行、探针 0、无 VM/代理。

## 2 改动点清单（文件级）

| 路径 | 操作 | 描述 | 影响范围 |
|---|---|---|---|
| `internal/adapters/agent_runner_replay_store_c6_evidence.go` | 修改（仅 A） | init 增填 `{windows,"",Launch}`、`{windows,"",Terminal}` 两条（三旗 true、Counterexample=false） | 仅 windows && c6slot 构建 |
| `internal/adapters/agent_runner_replay_store_c6_enable.go` | 修改（仅 A+c-ii） | L/T 激活门与 R/C 同点置 proven（含卷前提探针） | 仅 c6slot 构建 |
| `internal/adapters/agent_runner_replay_store_windows.go` | 零/微改（仅 A） | 访问器已按 record class 参数化，本体零改动 | 默认构建逐字节不变 |
| `internal/adapters/agent_runner_replay_store_launches.go` / `_terminals.go` | 修改（仅 A） | `RecordLaunchReceipt`/`RecordTerminalIntent` 锁内耐久复检（对齐 RecordRequest fix-round-4 口径） | 生产写入门 |
| `internal/adapters/agent_runner_publication_durability_c6slot_windows_test.go` | 修改（仅 A） | 钉住 len 1→3 + 逐条断言 + 反外推断言（L 不覆盖 T、T 不覆盖 L、linux L/T 恒 unproven） | c6slot 测试 |
| 新增 `internal/adapters/agent_runner_publication_durability_l_t_c6slot_windows_test.go`（仅 A） | 新增 | L/T 证据钉住 + store 级激活门正反例 | c6slot 测试 |
| `agent_runner_publication_durability_windows_test.go` / `_default_windows_test.go` | **零改动** | 默认构建钉住（len==0 恒 unproven）天然保持绿——反外推守恒 | 默认/CI |
| 新增 `tools/p136-rig/`（4 脚本 fork 自 P134） | 新增 | L/T 载荷 + 允许集 + 阶段参数化；`tools/p134-rig/` 冻结件零改动 | 证据装置 |
| 新增 `docs/validation/p136-s2-launch-terminal-durability{,_EN}.md` + 证据包 | 新增 | 报告对 + `evidence/P136-S2-LAUNCH-TERMINAL-DURABILITY/` | 文档 |
| `docs/t027/REMAINING_SLICES{,_EN}.md`、`docs/DEV_PLAN{,_EN}.md`、`ADR_REGISTER{,_EN}.md`（如需） | 修改 | P136 台账段 / P1.9 / ADR | 记录态 |

**零改动（停报边界）**：CONTRACTS、`s1-exit{,_EN}.md`、DELIVERY_DIRECTIVE 规则正文与 v1.99、schemas、fixtures(157)、`tools/gates/**` 判据本体、`tools/p134-rig/`、sessbridge。

## 3 测试点清单

| # | 描述 | 类别 | 优先级 |
|---|---|---|---|
| T1 | resolve 三要件/反例优先/跨类跨平台（既有 falsifiable matrix 不动） | 正+反+边界 | P0 |
| T2 | c6slot 钉住：条目数/逐字段；L↔T↔linux 反外推 | 正+反 | P0 |
| T3 | 默认构建钉住不变绿：len==0、全类 unproven、RecordRequest 拒绝零写 | 反例守恒 | P0 |
| T4 | store 级 `Launch/TerminalPublicationDurability`（c6slot 激活门正反例；默认恒 unproven） | 正+反 | P0 |
| T5 | `RecordLaunchReceipt` c6slot 正例（first-launch + 落盘）；T6 默认反例（durability-unproven、零写、不 spawn）——P135 提升腿阻断同型 | 正+反 | P0 |
| T7 | `RecordTerminalIntent`/`AgentRunnerTerminalPublisher` 正反例同型 | 正+反 | P0 |
| T8 | 激活门反例：未预建/卷前提不符 ⇒ L/T 恒 unproven（仅 c-ii） | 反+边界 | P0 |
| T9 | rig 自检双 shell（PS5.1/pwsh7）断言 | 正+反 | P0 |
| T10 | verdict verifier pin：premise.json 逐字段 | 正 | P1 |
| T11 | kill 矩阵 verdict + 允许集逐轮复算 + journal 全链（50/100 轮） | 崩溃注入 | P0 |
| T12 | 并发：launch 槽单赢家收敛（既有收敛测试扩展） | 并发 | P1 |
| T13 | 门禁：gofmt / `go vet` 双 tag / `GOOS=linux go vet`（§13.1.6 对向）/ SELFTEST 849 / `npm test` fixtures 157 | 机械 | P0 |
| T14 | 门表 SHA256 恒等五件证据（P134 §5 同型） | 边界 | P0 |

每点必须可「删守卫⇒变红」（§7.7 A11 抽查面）。

## 4 风险与缓解

1. **机制裁决悬置**（最高）：A/D 未裁前不动接线；矩阵与接线解耦，先产证据后定案。
2. **附件 C 字面冲突**：若裁 A，须同时裁定「附件 C 不绑定 L/T、L/T 允许集以切片装置表为准（A7 先例）」；否则按 B1 前置 (ii) 未满足 ⇒ 停报升级。
3. **区分力门只能判别「发布 vs 未发布」**：进程 kill + 页缓存保留下，record-linked 可见性=耐久边界，门无法判别「耐久 vs 仅可见」（B3b 正对照口径「只标定装置」）——若审查方判为「以可见性冒充耐久性」，证据作废；须在方案书/停点 1 明示。
4. **崩溃注入机器状态**：killed 进程仅装置写入器（D3 门禁绕过臂），不触用户其它进程（A7/P134 同型）。
5. **P134 rig 回归**：fork 不修改冻结件；P134 证据包 SHA256 守恒。
6. **⑦ 额度例外历史**：P134 已连开 2 例（OB-165/166）；本片起跑预设不例外、超出即升级。
7. **临时件/脏缓冲**（P134 D-1/D-3 先例）：`tmp/P136-…/` 闭集 + ⑧c 后回读。
8. **DR-6 c6slot flake**：全量测试首轮红按已知 flake 处置、隔离复跑。

## 5 特殊注意事项

- **跨平台**：证据条目仅 `windows`；Unix/Linux 构建证据集空、恒 unproven；`GOOS=linux go vet` 覆盖编译面；不得出现跨平台结论句式。
- **兼容性**：默认构建（生产形态）零行为变化（P134 方案 X 同型）；c6slot 构建仅 R/C 行为不变、L/T 按裁决变化。
- **性能**：矩阵每轮分钟级（P134 实测口径），50 轮方案墙钟可接受；Go 侧零热路径改动（解析器为构造期调用）。

## 6 跨包共享契约（权威侧 / 核验方式）

| 共享项 | 权威侧 | 机械核验 |
|---|---|---|
| `publicationDurabilityEvidence` 三旗语义 + 条目形态 | `agent_runner_replay_store.go:74-89` 注释 + CONTRACTS 三要件 | c6slot 钉住逐字段断言（T2） |
| 解析判定顺序（先反例、后三旗） | `resolvePublicationDurability` 本体注释 | `TestResolvePublicationDurabilityFalsifiableMatrix`（T1） |
| 记录类闭集三分 + 覆盖边界 | `RecordClass*` 常量注释 + CONTRACTS B1 记录类覆盖边界句 | 反外推测试（T2/T3） |
| 访问器 `replayStore{Launch,Terminal}PublicationDurability` | `agent_runner_replay_store_windows.go` | store 级钉住（T4） |
| 错误分类 `ErrAgentRunnerReplayStoreDurabilityUnproven`（errors.Is 判据） | 错误常量 + CONTRACTS 拒绝句 | T6/T7 断言 |
| 前提 P 单一权威 | `evidence/P136-…/premise.json`（逐字段冻结） | verifier pin（T10）+ PS 复算器 |
| 允许集表（切片装置表，非契约） | `tools/p136-rig/` 设计文档 | `Get-P136Verdict` 逐轮复算 + 无反例断言 |

## 7 失败路径枚举

| 失败 | 负责 | 后果 | 证明 |
|---|---|---|---|
| kill 未命中目标阶段（逃逸） | 装置（fail-closed） | sessionBlock | marker-transcript 归档比对 |
| 决定格轮机制令牌缺失（r77 同型） | 装置判定 | 该格 notEligible ⇒ unresolved | journal/trace 原文 |
| 盘点晚到（R33 型） | 装置 | 稳定对协议 + 有界 4 读 | inventory-reads 存档 |
| 允许集外结果（record-linked 丢失） | 装置判定 | 可归属反例 ⇒ disproven，如实登记 | round 记录 + verdict |
| verdict 与解析器条目不一致 | ③ 检出 | c6slot 钉住红、阻断提交 | 测试输出 |
| 默认构建被注入条目 | ③ 检出 | 默认钉住红（反外推守恒证明） | 测试输出 |
| 激活门缺失（c-ii 时） | ③ 检出 | store 级测试红 | 测试输出 |
| 门表/契约误触 | 主控停报 | 停点升级 | git diff 五件证据 + SHA256 |
| 证据包哈希失配 | ⑧a 重建 | G8-b 复算自洽 | SHA256SUMS |
| ⑦ 额度用尽 | 主控停报 | 升级用户裁决（§7.5 表后句） | 派单回执计数 |

## 8 设计问题答复（分析 + 候选 + 推荐，不自行裁定）

**(a) 机制**：L/T 发布走 `writeReplayRecordNoReplace` 普通路径（C6 槽发布钩子只接 R/C，契约接缝范围句），Windows 上父目录步为 no-op、`os.Link` 后无任何已执行机制。候选：
- **A（基线 link + 页缓存保留边界）**：主张「前提 P（进程 kill、页缓存保留）下 link 可见即达本前提耐久边界」，机制令牌 = link 执行 trace，决定格 = record-linked。契约冲突：B1 前置 (ii)「附件 C 逐轮复算」与「当前契约形态 = C6 槽容器」两处字面可能拒绝；B3b「C1 永不 proven」为断电前提设计冻结、不直接外推，但构成强先例反对。风险：区分力门不判别耐久本身。
- **B（L/T 迁入槽容器）**：契约明令禁止，须停片升级 + 协议先行修订（前置 (i)）⇒ 超出本片。
- **C（C2 型 WRITE_THROUGH 等新机制）**：生产实现变更 + 契约修订 + B3b C2 前提不同不可迁移 ⇒ 超出本片。
- **D（honest unresolved）**：两矩阵照产、定案 unresolved（机制证据缺失，CP4≡CP5）；解析器零改动、L/T 恒 unproven、P135 维持阻断；② 字面目标须用户重述。
- **推荐**：矩阵设计与机制裁决正交——先产证据；停点 1 在 A/D 间裁定，B/C 列为超出本片的升级裁决项。

**(b) 矩阵**：前提 P 同 P134 口径（Windows 本机、本地 NTFS、进程 kill 页缓存保留、~1 KiB 载荷、N=5/格、单主机）。允许集（切片装置表）：temp-*→{absent}；record-linked→{可见且完整}（丢失=反例）；parent-synced 同 record-linked 且不作决定格；corruption 恒不允许。负对照=temp-written kill（5/5 absent）；正对照=句柄 flush 装置（B3b 口径）。规模：i) 每类 2 记录种 ×5 阶段×5=50 轮/类，L+T=100 轮；ii) 每类仅首记录（receipt/intent）25 轮/类=50 轮，identity/closure 显式 UNCOVERED。**推荐 ii**（定案不受轮数影响、反外推纪律更诚实），i 备选。journal 全链对齐 P134（plan/cut/reconcile/verdict + rounds + premise.json + 允许集逐轮复算器）。

**(c) 接线**：A ⇒ 仅 `agent_runner_replay_store_c6_evidence.go`（windows && c6slot）增 2 条；resolve 本体、访问器零改；`TestP134PublicationDurabilityWiringC6Slot` len 1→3 + 新钉住（=「B7 钉住随证据集同步」落点）；默认构建钉住不动保持绿（反外推守恒）；激活门候选 c-i（构造即 proven，无卷探针）vs c-ii（与 R/C 同激活点，含卷前提探针）——**推荐 c-ii**；锁内复检入 L/T 写入门。D ⇒ 全零改动。

**(d) ③ 机械验证**：`PublicationDurabilityFor("windows","",Launch)==proven && Terminal==proven`（c6slot 构建）+ 默认构建两者 unproven + store 级同口径 + RecordLaunchReceipt/Publisher 正反例；`go test` 双 tag、`go vet` 双 tag + GOOS=linux、rig 双 shell、gate.js 三作用域 + SELFTEST 849。

**(e) 边界句**：本片不构成平台等级升级（B1 前置 (i) 协议先行修订不在本片）；结论仅在 c6slot 构建 + 前提 P 下成立；生产默认构建恒 unproven、逐字节不变；S-G1 维持不通过、S-G8 维持 blocked（判定式 false 不重裁）；门表零改动（SHA256 五件证据）；P135 提升腿由用户重跑、本片不代执行、不写 PASS、不宣称解锁、不豁免 AT-23。

## 9 停点 1 五项候选回执建议（风险标注）

- **a 方案书**：裁定机制 A/D（推荐 D 为契约零风险兜底、A 为达成目标 ④ 的唯一通道），若 A 须同时裁「附件 C 范围 + 激活门 c-ii + identity/closure UNCOVERED」；B/C 转升级裁决项。⚠️ 若裁 A，存在审查方否决「可见性=耐久性」主张的实质风险。
- **b 双语守恒**：报告对/台账对/DEV_PLAN 双侧镜像、G3/G4b/G6-4 规避、证据包 MANIFEST+SHA256SUMS 同轮生成。
- **c 波及面**：§2 清单 + 零触清单（CONTRACTS/门表/准则 v1.99/schemas/fixtures 157/判据本体/冻结件）为停报边界；ADR 按需。
- **d 环境**：Windows 本机非提升、kill 矩阵本机、探针 0、无 VM/代理；② 前 c6slot 现有测试面预跑自证。
- **e 轮次**：①⑤ V4 Pro 1+1；② Flash 必派；③ Flash ≥1；⑥ MAI ≤3；盲审 Codex 必抽 1（停机/崩溃语义 §7.7）；⑦ Sol Max 1+2（M 档 §7.5）+ Neon 交叉可选；GLM ×3；⑧ Flash。⚠️ 预设零额度例外（P134 OB-165/166 先例不延伸）；主控全程 Max（§13.1.8 第 1 类触发）。

DESIGN: DONE
