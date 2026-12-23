# P136 ③ 整改复验报告（r2 · prfrail-tester · DeepSeek V4.1 Flash）

范围：⑦ r1 十一项整改闭合核验 + 全链复跑（未改生产代码）。

## 一、十一项逐项闭合

| 项 | 结论 | 核验要点 |
|---|---|---|
| H1 停机护栏 | PASS（余 F-1） | 多处 SessionBlock 置位 + `p136RunMatrixRounds` 阻断 + 3 项负测 PASS；但 `p136SessionBlockReason` 未接线、marker 解码失败路径未置 SessionBlock（F-1） |
| H2 区分力标未建立 | PASS | Go/PS 双侧 `discriminationGate.{ok=false,established=false}` + `visibilityObservation`（负 10/10 丢、正 10/10 存）；verdict 恒 unresolved |
| H3 三分法 | PASS（余 F-2） | 仅 mechanismEvidence=true 才计 counterexample；否则归 visibilityAnomalies / invalidRounds；独立探针验证越集不输出 disproven |
| H4 只读生产解码 + 正负夹具 | PASS | 只读解码探针 + 生产解码器拒因断言；正夹具经生产构造器；负夹具破坏单一必需字段（authorizationHash）并断言拒因 |
| H5 盲审额度 | PASS（包内） | 3 份盲审回执原样保留、裁定 2 §三 登记「授权 1、越界 2、不追认」；ADR-063 待主控登记 |
| M1 轮次标识绑定 | PASS（余 F-3） | plan/cut/marker/stdout 对账 + 负测；stdout 逐轮行不核字段（F-3） |
| M2 载荷尺寸逐类 | PASS | premise 三尺寸（R=1091 / L=629 / T=2300）逐轮比对 |
| M3 后代 reparse 封闭 | PASS | 递归拒绝后代 reparse + 负测 |
| M4 有界稳定对 | PASS（余 F-5） | ≤4 读收敛稳定对，`inventoryReads` 入 round.json；实盘 400 条全 reads=2 converged |
| M5 夹具落 tmp 专属目录 | PASS（余 F-4） | `Test-P136Rig` scratch 迁至 `tmp/P136-S2-LAUNCH-TERMINAL-DURABILITY/selftest-*`；两处 `GetTempFileName()` 仍在 %TEMP%（F-4） |
| L1 MANIFEST 措辞 | PASS | 首行改为「L/T 可见性矩阵与 unproven 负验证」 |

## 二、复跑验证读数

- 双 shell `Test-P136Rig.ps1`：`checks=33 failures=0` PASS（清理 `existsAfter=False`）。
- 双 shell `Get-P136Verdict.ps1 -Root 07-evidence`：`SUMMARY rounds=50 cells=10 roundsPerCell=5 allowedSetOk=True decisionCellsMechanismOk=False gateOk=False visibilityObservation(negativeLost=10/10 positiveSurvived=10/10) visibilityAnomalies=0 invalidRounds=0 ... journalChainOk=True counterexamples=0 verdict=unresolved` / `GET-P136-VERDICT: PASS`。
- go test（default / c6slot / p136native,c6slot）全绿；B7 具名 default 与 c6slot PASS。
- SHA256SUMS：`entries=421 mismatches=0`；MANIFEST 421 行一致；gate tree `TOTAL_FAIL=0`；编码合规；git diff 仅 4 个文档 + 本片新增（无红线改动）。
- 矩阵：`rounds=50 ... verdict=unresolved`；journal 独立重算 `chainBad=0`。

## 三、发现（§4.3）

- **F-1 Medium** — `agent_runner_native_p136_windows_test.go:2108` 的 `p136SessionBlockReason` 仅被单测调用、未接入 `p136RunMatrixRounds:1649-1667`；marker 解码失败路径 `:1291-1294` 未置 `SessionBlock`（该路径 helper 已 kill 且 exitConfirmed，机器状态安全，但「未能确认切点即阻断」未闭合）。
- **F-2 Medium** — `Test-P136Rig.ps1:933` `negative-allowed-set-violation-rejected` 仅断言 exitCode=1，未断言 `verdict=unresolved` / `counterexamples=0` / `visibilityAnomalies=1`（不可证伪覆盖；实现本身已由独立探针证实）。
- **F-3 Low** — `Get-P136Verdict.ps1:1310-1312` 对 stdout 只验证子串，不核字段一致性；无单字段不一致负测（实盘 50/50 一致）。
- **F-4 Low** — `Test-P136Rig.ps1:795`、`Get-P136Verdict.ps1:625` 仍用 `GetTempFileName()` 写 codec 探针清单到 %TEMP%。
- **F-5 Low** — M4 不收敛路径无测试覆盖（实测全 reads=2）。
- **开放项**：ADR-063 未登记；配套报告待 ⑧a。

TEST: FINDINGS
