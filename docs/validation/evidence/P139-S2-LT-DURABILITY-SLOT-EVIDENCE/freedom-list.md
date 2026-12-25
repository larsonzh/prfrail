# freedom-list（P139 S2-LT-DURABILITY-SLOT-EVIDENCE 执行自由度清单）

> 依据：准则 §1.7 执行自由度与升级边界。本清单在步骤 0 落盘，逐条标注是否 in-bounds；后续阶段仅在需要时追加。

| 编号 | 自由度 | 使用方式 | 是否 in-bounds |
|---|---|---|---|
| F-1 | 步骤 0 三件落盘物的写法 | 沿用 P138 先例（00-briefing / input-list / freedom-list），落在 `docs/validation/evidence/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`；00-briefing 从本会话 transcript 逐字提取并归一为 BOM+LF | in-bounds（§13.1 步骤 0） |
| F-2 | 台账 P139 段的字段粒度 | 沿用 P137/P138 段全字段（标识 / 状态 / 类型规模风险 / 目标 / 授权四要素 / 停点 1 / 步骤与产出 / 文档同步 / 编码纪律 / 执行要点 / 额度口径披露 / 起跑条件 / 分级 / 探针额度 / 执行自由度清单落盘路径 / R/D 基线 / 临时件落点声明）；完成记录由 ⑧b 回填 | in-bounds（台账既有形态） |
| F-3 | 机械性文件编写手段 | 编码 / 行尾归一、manifest / SHA256SUMS 生成、锚点断言与台账回写使用原子化机械脚本，脚本置 `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/` 并在 ⑧c 前清除 | in-bounds（机械变换按工具处理） |
| F-4 | 步骤 0 基线作用域 | 为取得不受步骤 0 写入影响的干净基线，使用 HEAD 的 detached worktree 运行三作用域门禁；主工作区锚点在起跑前实测 porcelain 0；worktree 位于 `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/baseline-wt/`，⑧c 一并清理 | in-bounds（§13.1 基线留痕；不改仓库内容） |
| F-5 | ① 证据方案书的呈现粒度 | ① 单案（`deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1 读）覆盖场景矩阵与装置形态、允许集逐轮复算器、区分力门正负对照、机制证据采集口径、解析器接线与达标口径、提升腿解除口径；停点 1 五项候选只给推荐 + 风险标注，不自行裁定 | in-bounds（§1.7.5 停点 1 真实停点；待用户裁定） |
| F-6 | 断电恢复场景取舍 | 进程 kill（页缓存仍在）按硬要求必做；断电恢复（页缓存丢失）是否覆盖作为停点 1 方案书候选交用户裁定；不得把进程 kill 证据表述为断电安全 | 待停点 1 裁定（候选 a） |
| F-7 | 装置形态与接线口径 | 证据装置落点、允许集逐轮复算、机制证据采集与解析器接线条件均待停点 1 用户裁定；未达标不接线、如实 unresolved 收口 | 待停点 1 裁定（候选 a） |
| F-8 | 双语守恒计划 | 报告对 CN/EN 逐句等价；G3(a.1) 镜像；G6-4/G4b 规避；`sixstage` 围栏与 `artifacts` 围栏逐字节相同；既有证据与契约零改动 | 待停点 1 裁定（候选 b） |
| F-9 | 波及面与文档同步 | 报告对 + 证据包 + 台账 + DEV_PLAN + ADR-065（按需）+ cjk-newwords（按需）；零 CONTRACTS / 准则 / 门表 / schemas / fixtures / `tools/gates/**` 改动声明 | 待停点 1 裁定（候选 c） |
| F-10 | 临时件与 Git 纪律 | 临时件仅 `tmp/P139-S2-LT-DURABILITY-SLOT-EVIDENCE/`（⑧c 前只增不删）；不 commit / push，停于 ⑩ 报「N commit + N push」授权，仅 origin SSH、绝不 gitee | in-bounds（§1.5.1 / 起跑消息八 / 九） |
| F-11 | 模型与审查链 | 起跑已一次性定死（主控 Flash Max、① V4 Pro 1+1、② Flash 必派、③ Flash ≥1、⑤ V4 Pro 1+1、⑥ MAI ≤3 必做、盲审 1、⑦ Sol Max 深度档高风险 1+4 + Neon 交叉 1、⑧ 实派、GLM ×3），停点 1 只确认不升档、全程不加轮（② 升级条款为唯一例外且须 ADR 登记） | in-bounds（起跑消息二 / 八） |
| F-12 | ② 证据装置与实现必派 | ② = `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 必派；取证装置、复算器与接线实现由 ② 产出 | in-bounds（起跑消息二 / 六） |
| F-13 | ② 整改角色临时升级条款 | 仅当 ⑦ 复审额度用尽且残余问题缺口较大时，② 整改角色可由 Flash 临时升 `DeepSeek V4 Pro (deepseek)`；下不为例、须 ADR 登记（比照 ADR-061 / ADR-063 / ADR-064）、回执如实标注、不得作先例；其余角色与档位不变 | in-bounds（起跑消息二授权条款） |
| F-14 | 探针与环境 | 探针 0；Windows 本机、kill/crash 注入本机执行；不开 Ubuntu VM、不开网络代理（`GOOS=linux go vet` 对向覆盖编译面）；提升腿由用户本人执行（P135 先例），本片不代执行 | in-bounds（起跑消息三 / 四） |
| F-15 | 回执件逐次落盘（OB-161 连带） | 每次 runSubagent 后即时落盘六字段回执件 `{role, model, stage, startedAt, reason, retryOf}` 至 `06-dispatch-receipts/`（⑧a 归档进证据包） | in-bounds（起跑消息四） |
| F-16 | 三要件硬口径 | 任一缺失即 `unresolved`（只表示未建立主张，不得读作不耐久/被证伪）；存在可归属反例即 `disproven`；不得以“未观测到丢失/某轮成功”兑现 `proven`；L/T/R/C 三类互不外推、各自独立复算；corruption 一律 fail-closed | in-bounds（起跑消息六） |
| F-17 | 临时件 D 与 R 基线 | R = 0、D = 0；临时件仅本片目录，逐次回执登记；发现任何误放按 §5.1 自愈档 / 非自愈档处置 | in-bounds（起跑消息四 / 准则 §5.1） |
| F-18 | 停点 1 裁定（H-1-A） | 用户 2026-12-25 真实裁定：采 H-1-A（仅取证、暂不接线）；断电恢复不覆盖；目标 ③ 解析器零改动、④ 提升腿维持阻断不代执行、⑤ P138 残余照裁定收口；P140 候选登记；ADR-065 登记 | in-bounds（用户停点 1 裁定原文） |
| F-19 | P138 残余分工 | L-1 由 ② 收口（`c6RunCommitWindowReadRace` 协程回收）；F-4 由 ③ 补专测/收口（② 可交付测试草稿，③ 拥有最终专测结论）；L-3 本片不动；M-2 维持 | in-bounds（用户停点 1 裁定 + P138 §8） |
| F-20 | ② 装置形态与落点 | 采纳 `01-proposal-r1`：`tools/p139-rig/` 四脚本 + `agent_runner_native_p139_windows_test.go`；原始证据包暂存 tmp、最终以 `05-evidence` 归档并重建 MANIFEST/SHA256SUMS | in-bounds（方案书 §C + 用户裁定 a） |
| F-21 | ⑦ r5 停止点收口（方案 A） | 用户 2026-12-25 裁定：不追加 ⑦ 第 6 读；② 最小整改 PS 空 `reopen.state` 拒绝 + 负例；确定性复核（双 shell fix6 归档不回归 + 自证 PS/Go 对齐 + PSScriptAnalyzer 0 告警）；额度例外第 5 例并入 ADR-065（不得作先例、§7.5 挂账 +1） | in-bounds（用户 2026-12-25 r5 停止点裁定原文） |
| F-22 | IDE 告警清理（用户同轮请求） | 移除 `$prebuildConsistent` 未使用赋值；`Flip-P139FirstHexChar` → `Convert-P139FirstHexChar`；本地 gitignored `.vscode/settings.json` 的 gopls buildFlags 加入 `p139native` | in-bounds（用户同轮请求；无语义变更） |
