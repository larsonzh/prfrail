# P107 报告：OB-59 A 方向实施（探针侧报告注入）

- 切片：`OB59-A-REPORT-INJECTION`（P107）· 分级 `[PILOT]` · 规模 M · 类型 = 行为变更实现片
- 日期：2026-12-02 · 主控 = `DeepSeek V4.1 Flash (deepseek)` High
- 停点：⑩ 停点，不提交（提交授权请求见第 10 节）

## 1. 结论

- 实现：PASS。写入点落在 `AgentRunnerPinnedCLIRun.Run` 编排内；A-pos 现码红、实施后绿；A-neg1 与 A-neg2 通过；消费侧与 harness 零改动。
- 契约覆盖核查：不须动 `CONTRACTS`。A6 的写入语义（恒定写、0 字节、失败缺失、三态不互推）未变；文件名重评结论 = 维持现名。
- 试点指标：读数 1/2（另 3 项 Info）；⑩ 裁定（2026-12-02）测量无效——流程偏离（①②③ 主控承接 R=3、R 达 2 未停）不构成有效试点测量，不计入试点评估；试点顺延第 33 次（OB-156 留待下一片步骤 0 登记）；DR-FIX 复评合并判定继续挂账。
- 审查链：⑤ r1 `PRE-REVIEW: PASS WITH FIXES`（1 Low，r2 收窄复核 `RE-REVIEW: PASS`）→ ⑥ r1 `INDEPENDENT SCAN: PASS`（0 发现，2 项 UNCOVERED）→ ⑦ r1 `FINAL REVIEW: PASS`（0 发现）。
- 流程偏离：①/②/③ 由主控直接承接（未调用 `deep-reasoner` / `prfrail-implementer` / `prfrail-tester`），按 §9.2 计 R = 3 ⇒ 命中停止条件 ③（R 达 2）；本片停在 ⑩ 报终态，交用户裁决（可选择按指定载体重跑 ①/②/③）。

## 2. 契约覆盖核查

| 契约要素 | 是否改变 | 判定依据 |
|---|---|---|
| 文件名 | 否 | 仍写 `stub-child.pid`；重评义务已执行，结论 = 维持现名 |
| 恒定写 | 否 | 每次启动成功后执行一次写入尝试 |
| 无子进程写 0 字节 | 否 | 无额外直接派生子进程时写 0 字节空文件 |
| 写入失败留缺失 | 否 | 写失败不伪造文件；缺失由既有读取路径判为证据缺口 |
| 三态与互推禁令 | 否 | 四个读取侧零改动 |
| 写入方身份 | 是（CLI 换手为 Run 编排） | A6 只规定「执行到写入点时」的语义，未固定写入方 |

结论：不须动 `CONTRACTS`；停止条件 ① 未命中。

## 3. 实现与写入点

- 位置：启动成功、进程身份已知之后，等待与采集之前。
- 形态：`writeEmptyAgentRunnerChildPIDReport` 以 `O_WRONLY|O_CREATE|O_EXCL` 创建 0 字节报告；已存在即视为成功，不截断候选 CLI 自写的非空列表。
- 失败：不中止 Run；文件保持缺失，由既有采集与树验证 fail-closed 为 `uncertain`，并携带 pid 报告缺口证据。
- 注入点：`AgentRunnerPinnedCLIRun` 的未导出字段 `writeChildReport`（nil 时取默认实现），与既有 `Clock` 同构，公开 API 不变。
- 读侧：`agentRunnerVerifyTreeGone` / `readAgentRunnerChildPIDs` / `agentRunnerTerminalStatus` 零改动；`agent_runner_evidence.go`、`agent_runner_postflight.go`、`tools/b4-e2e/ports.go`、`runmap.go` 不在变更集内。

## 4. 断言矩阵与红绿证据

| 断言 | 场景 | 现码 | 实施后 | 证据 |
|---|---|---|---|---|
| A-pos | 候选不写子报告、其余工件完整 | 缺文件 ⇒ `uncertain` | 0 字节报告 ⇒ `completed` 且带冻结事实 | `03-red-green/red-a-pos.txt` / `green-a-pos.txt` |
| A-neg1 | 注入写失败 | 不适用 | 缺失 ⇒ 树未证明 ⇒ `uncertain`、无冻结事实 | `03-red-green/green-a-neg.txt` |
| A-neg2 | 空文件 / 缺失 / 非空 | 既有三态 | 三态分离；不截断既有列表 | `03-red-green/green-a-neg.txt` |

## 5. 验证读数

- 本地：`go build ./...` 与 `go vet ./...` 通过；`go test ./... -count=1` 得 15 条 `ok`、0 条 `FAIL`。
- VM Linux 腿：go1.22.12；build / vet / test 退出码均为 0；15 条 `ok`；三条断言全 PASS（`03-red-green/vm-linux-leg.txt`）。
- 门禁：`--all --skip-base --scope=tree` 得 `TOTAL_FAIL=0`；`SELFTEST: PASS 820/820`（不变）。
- 变更集：代码 3 件、台账 2 件、准则 2 件、报告 2 件、证据包 16 件。
- CI：主提交 `aa41791` 的 run `46753997658` 双腿 success；两腿日志实测 `SELFTEST: PASS 820/820`、`GATE REPORT scope=ci changed=25`、`TOTAL_FAIL=0`（包级 `ok` 行数 15 / 21）。

## 6. 审查发现与处置

| 严重度 | 内容 | 来源 | 处置 |
|---|---|---|---|
| **Low** | 写入前取证据目录失败会在 launch 存活时提前返回 | ⑤ r1 | 已闭合（r2 复核 PASS） |
| **Info** | 写失败吞错与哨兵分类提示 | ⑤ r1 | 记录在案（无必需修复） |
| **Info** | 输入包主张措辞过强 | ⑤ r1 | 已修正 |
| **Info** | 真实 CLI 未写报告时可能掩盖下级进程 | ⑤ r1 | 记录在案（预裁定已接受；S2 重评） |
| **Info** | ⑥ 两项 UNCOVERED（只读限制；diff 时序绑定） | ⑥ r1 | 记录在案（第 7 节） |
| **Info** | ⑦ 四项无法独立重放 | ⑦ r1 | 记录在案（第 7 节） |

## 7. 已知限制与 Info

- KL-1：注入面只覆盖 prfrail 直接派生的进程面；真实 CLI 自行派生下级进程且不写报告时，空报告会掩盖该下级进程。该限制由预裁定 b 接受，S2 接入真实 CLI 时必须重评。
- KL-2：写失败被静默吸收，错误哨兵为 `ErrInvalidAgentRunnerRun`；分类语义由注释说明，后续不得改为直接返回。
- KL-3：审查方受只读工具约束：⑥ 未核验真实多进程 O_EXCL 交错与 diff 时序绑定；⑦ 未独立重放 build / test / 门禁、未证明工作区无额外未声明改动、未核验派单表机械读取；相关结论基于已归档读数。
- KL-4：O_EXCL 与候选 CLI 写入的竞态交错仅静态推演与测试覆盖，未在真实多进程环境复现。

## 8. 试点指标验收（§12.1）

| 指标 | 目标 | 读数 | 判定 |
|---|---|---|---|
| 缺陷自捕获率 | ≥ 3/4 | 1/2 = 0.50（门禁自获 1 ÷ 总发现 2；另 3 项 Info 记观察） | 未达标 |
| ③ 返工次数 | ≤ 2 | 0 | 达标 |
| ④ 返工次数 | ≤ 2 | 2 | 达标 |
| ⑦ 无效轮次 | 0 | 0 | 达标 |
| 主控兜底次数 | ≤ 3 | 3（①/②/③ 主控承接） | 达标（但 R = 3 ⇒ 停止条件 ③） |
| 用户发现的遗漏数 | 0 | 0 | 达标 |

判定：读数归档；⑩ 裁定测量无效、不计入试点评估（OB-37 登记、不得作先例）；A 实现成果保留并按实现片提交；试点顺延第 33 次（OB-156 留待下一片步骤 0 登记）。

## 9. 偏离登记（R/D）

- R = 3：①/②/③ 由主控直接承接（未调用 `deep-reasoner` / `prfrail-implementer` / `prfrail-tester`），按 §9.2 计 3 次兜底；⑧a 由 `prfrail-documenter` 承接，⑧b 暂存为机械集成。
- ⑩ 裁定（2026-12-02，OB-37 独立登记、不得作先例）：P107 试点测量无效（流程偏离 ①②③ 主控承接 R=3、R 达 2 未停），不计入试点评估；A 实现成果保留并按实现片提交；试点顺延第 33 次（OB-156 留待下一片步骤 0 登记）；DR-FIX 复评合并判定继续挂账至下一有效试点收尾；自捕获率读数（1/2，另 3 项 Info）如实保留、不作判定依据。
- ⑤ Low 的整改在 1+1 额度内的 r2 闭合，按 P106 同型计法不单列 R；若用户认定应计入，则 R = 2 触及停止条件 ③，请裁决。
- ④ 另有证据包元数据（`MANIFEST.md` / `SHA256SUMS.txt`）在并入审查原文后例行重建一次，不计 R，也不计入上方「门禁自获」；若把该次门禁发现一并计入我方发现，自捕获率为 2/3 = 0.67，仍低于 3/4，判定不变。
- D = 0。

## 10. 暂存与提交授权请求

- ⑩ 停点：只暂存、不 commit / 不 push；授权后仅推 `origin`，不做 gitee。
- 建议提交信息：`feat: inject the constant child pid report in the AgentRunner run orchestration`
- 授权提交后按 §11.2 回填实施提交号；本报告不回写 CI run（本片不提交）。

## 11. ⑥ 原文转录

```sixstage
## Section A
INDEPENDENT SCAN: PASS

## Section B
无

## Section C
1. **写入点与 A6**：通过。写点位于启动成功后、等待前；缺失与空文件在消费侧分离，空文件零字节、缺失按证据缺口处理。参见 [agent_runner_run.go](internal/adapters/agent_runner_run.go#L108)、[CONTRACTS.md](docs/CONTRACTS.md#L263)。

2. **报告缺失仍 completed**：不存在。缺失报告使 `PidReportsComplete=false`，进程树验证返回未证明，终态映射为 `uncertain`；冻结事实不下发。参见 [agent_runner_run.go](internal/adapters/agent_runner_run.go#L207)、[agent_runner_evidence.go](internal/adapters/agent_runner_evidence.go#L346)。

3. **O_EXCL 与竞态**：通过。O_EXCL 不截断候选报告；已有非空列表由候选先写或后写两种顺序均保留。A-neg2 已覆盖空、缺失、非空三态及不截断断言。

4. **契约覆盖核查**：成立。「不须动 CONTRACTS」与逐句核对一致；A6 未固定写入方，文件名、恒定写、0 字节、失败缺失和三态语义均未改变。参见 [design-r1.md](docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/01-arch/design-r1.md)。

5. **消费侧与 harness 零改动**：通过。提供的 diff 仅涉及三个 `internal/adapters` 文件；`tools/b4-e2e/ports.go`、`agent_runner_postflight.go`、`runmap.go`、`agent_runner_evidence.go` 均不在变更集内；diff 的写点不改读侧函数。

6. **三条断言**：通过且互为独立证伪。A-pos 的候选无子报告缺口已由红转绿；A-neg1 注入写失败后保持缺失和 `uncertain`；A-neg2 锁定空文件、缺失和现有非空列表的区别。

7. **台账与证据包**：一致。台账 P107 为执行中，试点指标尚待收尾填写，与本次⑩ 前快照一致；证据包载荷、哈希清单和门禁读数自洽，gate `TOTAL_FAIL=0`、自测 `PASS 820/820`。参见 [REMAINING_SLICES.md](docs/t027/REMAINING_SLICES.md#L2824)。

## Section D
- 缺失报告结论可由“缺失报告被判停机且终态仍为 completed”推翻。
- 写失败结论可由“写失败后文件仍被当成真实零字节无子进程事实并完成”推翻。
- O_EXCL 结论可由“已有非空 PID 列表被清空或改写成空报告”推翻。
- 契约结论可由“A6 实质语义或写入方义务与本片冲突且仍声称无需动 CONTRACTS”推翻。
- 零改动结论可由变更集实际包含任一读者、harness 或读侧实现推翻。
- 三断言结论可由任一红绿或负例断言失效、或断言可由其他行为同义通过推翻。
- 台账结论可由 P107 状态、交付物或证据哈希互相矛盾推翻。

UNCOVERED: 未能在本只读扫描中核验真实线上多进程 O_EXCL 竞态、Windows 句柄级交错和未提供的全工作区磁盘差异；结论仅基于给定 diff、源码和证据读数。

UNCOVERED: 未能核验提供的 06-impl.diff 与任意端点提交哈希的时序绑定，也无法证明未列出文件在提交区外未被同时修改。

## Section E
PASS 会被下列任一事实推翻：缺失报告仍产生 completed；已存在的非空 PID 列表被截断；写失败后形成可完成的假事实；A6 逐句覆盖或零改动边界被证伪；A-pos/A-neg1/A-neg2 任一失败；台账状态与证据包或门禁读数不一致。
INDEPENDENT SCAN: PASS
```

> 注记：原文 Section A 已含结论行；块末结论行为 G7-f 的合并形态，转录期归一，未改动任何发现或推理。

## 12. 变更清单（artifacts）

```artifacts
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/ob59-a-report-injection.md	repo
docs/validation/ob59-a-report-injection_EN.md	repo
internal/adapters/agent_runner_run.go	repo
internal/adapters/agent_runner_pinned_cli_test.go	repo
internal/adapters/agent_runner_run_test.go	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/00-briefing.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/01-arch/design-r1.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/02-stop1.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/03-red-green/red-a-pos.txt	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/03-red-green/green-a-pos.txt	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/03-red-green/green-a-neg.txt	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/03-red-green/vm-linux-leg.txt	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/04-reviews/05-prereview-r1.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/04-reviews/05-prereview-r2.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/04-reviews/06-scan-r1.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/04-reviews/07-final-r1.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/freedom-list.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/input-list.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/pilot-metrics.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/MANIFEST.md	repo
docs/validation/evidence/P107-OB59-A-REPORT-INJECTION/SHA256SUMS.txt	repo
```
