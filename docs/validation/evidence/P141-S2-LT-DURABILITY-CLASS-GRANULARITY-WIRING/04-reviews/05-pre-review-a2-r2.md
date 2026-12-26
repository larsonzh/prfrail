# P141 门 A2 ⑤ 预审报告（r2）

- 角色：⑤ 预审 r2（deep-reasoner · V4 Pro，1+1 第二读，额度用尽）；只读审查，零文件改动、零暂存、零提交。
- 基线：`HEAD = fd66f086`；`git diff --cached` 为空；审查对象 = `internal/adapters/**` 21 文件（`+1136/-268`）+ 冻结契约（CN `157e0337…` / EN `c12d31f5…`，磁盘哈希已独立复算一致、BOM=1 保留）。
- 独立复核：`gofmt -l internal/adapters`（空）、`go build ./...`（0）、`go vet ./internal/adapters`（0）、`git diff --check`（0），均通过。

## 一、逐项核验表（对应预审重点 1–9）

| # | 预审重点 | 结论 | 核验要点 |
|---|---|---|---|
| 1 | 实现↔契约逐句对应、fail-closed | PASS | CN :257/:263 追加句与代码逐项对应：identity/closure 独立门控、intent proven 不联动、回收路径维持既有纪律；四条发布点 + publisher 三门全部为仅收紧方向，无新增放行面；dispatcher 生产文件零改动 |
| 2 | 兼容层 C1 正确性 | PASS | 旧字段注释显式收窄为 intent 门并注明 P136/P139 rig 接缝保留原因；旧聚合访问器持 `mu` + locked helper 严格 AND、nil 安全；四个发布点均持锁调用本类 locked helper；`RecordRequest` 快路径 + locked 重检；identity/closure 字段在生产代码无任何 lift 路径；旧聚合加锁化后无持锁调用点 ⇒ 无死锁、无竞态、无双源 |
| 3 | c6slot 证据三条目 | PASS | 3 条固定顺序、字段逐项正确；P134 needle 逐字保留；P139 注释含前提 P/632 B/2312 B/N=5/对照/机制/corruption/orphans/`NOT covered`；`p139EvidenceBundlePath` 常量 + traceability 测试；默认构建证据集空；Unix 五类 proven |
| 4 | prebuild 三门降级 / activate 仅 lift 三门 | PASS | 起始降 R/C + intent×2；卷前提 P 满足仅 lift 三门，不满足三门 unproven；identity/closure 全程不触；预建失败/卷不符保持 unproven |
| 5 | 四发布点串 + publisher 三门 | PASS | 四条拒绝串逐字不变；pre-settlement Intent→Closure 新串→R/C；完整链无写重放三条件 AND；恢复 Intent→Closure 新串→R/C；两新串以 `ErrAgentRunnerReplayStoreDurabilityUnproven` 包装；三构建守恒；「不得记录无法闭合的结算」成立 |
| 6 | 行为守恒矩阵 | PASS | 默认 Windows 全 unproven/串不变；c6slot 唯一预期变化 = 两 intent 经 prebuild+卷 P 由 unproven→proven；R/C 路径与条目零变化；identity/closure 恒 unproven；Unix 五类 proven；测试 helper 变更为语义守恒 |
| 7 | B7 改钉与新臂 | PASS | TestP136 intent 两值仅 other-premise/linux unproven、identity/closure 三前提恒 unproven；TestP134 len==3 + 三 proven + identity/closure 反例 + other-premise/linux 全 unproven；新臂齐备（c6slot 正反例、default 四串、publisher 三新串、traceability、resolver 跨类）；无测试删除/放宽/跳过 |
| 8 | ③ r2 Low/Info 处置意见 | 见发现表 | F-1/F-2 属实且 Low，不阻断 ⑦；建议随 ② fix 轮闭合 |
| 9 | 边界 | PASS | 改动面 = 21 adapters 文件 + 2 契约（②a 既有）+ 6 步骤 0 登记文档 + 未跟踪 P141 证据目录；无冻结件/准则/门表/schemas/fixtures/gates/console/sessbridge 改动；无越界宣称 |

## 二、发现表

| 编号 | 级别 | 位置 | 说明 | 建议 |
|---|---|---|---|---|
| F-1 | Low（承接 ③） | `agent_runner_publication_durability_c6slot_windows_test.go:84`；`agent_runner_replay_store_c6_lt_active_windows_test.go:14` | 注释仍写「R/C only; launch/terminal stay unproven」等与 P141 后事实不符；代码与断言正确 | ② fix 轮同步改两处注释；冻结 rig 内同型注释不改、回执注明 |
| F-2 | Low（承接 ③） | `agent_runner_replay_store_c6_enable.go:151-153`；`TestP134C6SlotDurabilityReadsAndDowngradesAreLocked` | 失败重验降级 intent 两门仅有代码审查证据（可证伪性缺口） | 在该测试失败重验后补两 intent unproven 断言，随 ② fix 轮闭合 |
| F-3 | Info（承接 ③） | 聚合 AND 正例无 Windows 直证 | 正例仅由 Unix console 探针间接覆盖 | 可补一条正例断言，非必需 |
| F-⑤1 | Info | `agent_runner_replay_store_windows.go:64-95` | identity/closure initial helper 带 c6slot 特判，与方案文字略异，行为逐位等价 | 不处理 |
| F-⑤2 | Info | `agent_runner_replay_store_unix.go:11-35` | Unix 五类 proven 依赖起跑裁定与拆前行为守恒 | 交 ⑦ 交叉读关注；无需改动 |
| F-⑤3 | Info | P136/P139 native rig | 仅编译核对；锚点级核验显示聚合断言均期望 unproven、C1 下逐位成立 | ⑨ 以聚焦运行闭合 |

## 三、对 ③ r2 发现项的意见

- F-1（Low）：不阻断 ⑦；建议随 ② fix 轮 2 行级注释闭合。
- F-2（Low）：不阻断 ⑦；建议随 ② fix 轮补两条确定性断言。
- F-3（Info）：无需处理。
- 新发现 Medium+ 风险：无。

## 四、末行闭集结论

本门 ⑤ r2 独立复核确认：无 Medium+ 未闭合项；Low F-1/F-2 为需修项（注释同步 + 可证伪断言，建议随 ② fix 轮闭合，不阻断 ⑦ 排期）。

PRE-REVIEW: PASS WITH FIXES
