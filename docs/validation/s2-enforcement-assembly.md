# P109 报告：`S2-ENFORCEMENT-ASSEMBLY`（S2 enforcement 真实候选装配 · 行为变更实现）

- 切片：`S2-ENFORCEMENT-ASSEMBLY`（P109）· 分级 `[PILOT]` · 规模 M · 类型 = 行为变更实现
- 日期：2026-12-03 · 主控 = `DeepSeek V4 Pro (deepseek)` High（停点 1 e② 授权切换，起跑时 Flash）
- 停点：⑩ 停点，只暂存、不提交（提交授权请求见第 9 节）

## 1 结论

- **装配完成**：真实候选 argv 注入落在既有 `AgentRunnerCLIOptions.RunArgs` / `EnvAllow`，零新类型。
- **矩阵对账**：enforcement 矩阵是事实声明，run argv 是执法本身；装配期按侧双向对账。
- **KL-1 登记**：真实候选自写子 pid 报告的义务如实登记为已知限制，三态语义零改动。
- **KL-4 落地**：`O_EXCL` 写模式竞态三模式与并发 Start 单赢家落地进程级测试。
- **FrozenSpawn 全量对账**：装配期冻结，spawn 前逐元素比对，失配零工件。
- **契约零改动**：`CONTRACTS{,_EN}.md`、`schemas/**`、`testdata/contracts/**` 零触碰。
- **留验证片**：真实候选端到端与 S-G8 验证本体不在本片，探针额度 0。
- **⑦ 终审 `RE-REVIEW: PASS`**：r1 发现全部原位整改并复跑清零，R = 0、D = 0。

## 2 范围与边界

- 改动面：`internal/console/**`、`internal/adapters/**`、`tools/agent-stub/main.go`、报告对、证据包与台账对。
- **本片唯一范围扩展**：`tools/agent-stub/main.go` 新增惰性执法面旗标，由 ⑦ r1 H2 驱动，属测试工具解析面而非生产语义，如实登记于此。
- 零触碰清单：`docs/CONTRACTS{,_EN}.md`、`schemas/**`、`testdata/contracts/**`、`tools/gates/**`、`ci.yml`、workflows、`DEV_PLAN{,_EN}.md`、`s1-exit{,_EN}.md` 门表、`docs/t027/CHECKLIST_v92.md`。
- 不改准则版本，不新立 ADR，不做 gitee 操作，不执行任何 commit / push。

## 3 实现摘要

| # | 改动点 | 路径 | 内容 | 关键锚点 |
|---|---|---|---|---|
| ① | CLI 旗标与装配 | `internal/console/cli.go` | `--agent-run-args` 可重复（逐 token）、`--agent-env-allow` 可重复；`runUsage` 同步 | `:307-340`、`:351-356`、`:487`、`:716-729` |
| ② | 共用 argv 校验入口 | `internal/adapters/agent_runner_run_args.go` | 单一构造与校验：`--` 终止符、prompt 规则、enforcement 值类闭集 | `:100`、`:127`、`:195`、`:220`、`:257` |
| ③ | 矩阵与 argv 双向对账 | `internal/console/runtime_agent.go` | 按侧判定：verified 缺旗标拒绝、未声明而带旗标拒绝；先于 `requireProbePermit` | `:252`（先于 `:295`）、`:347-352`（冻结块）、`:1882` |
| ④ | FrozenSpawn 冻结对账 | `internal/adapters/agent_runner_pinned_cli.go` | 单次 env 快照；executable / argv / grace / env 键闭集逐元素比对；`PROOFRAIL_EVIDENCE_DIR` 必在闭集；失配零工件 | `:68`、`:175`、`:180`、`:969`、`:1026` |
| ⑤ | stub 惰性执法面旗标 | `tools/agent-stub/main.go` | `-p` / `--prompt` / `--deny-url` / `--available-tools` / `--deny-tool` 只解析不生效 | `:89-107` |
| ⑥ | 测试矩阵 | 五个测试文件 | A-pos1/2/3/4、A-neg1/2/3/4/6、KL-4 三模式竞态、终止符负例、程序化反例 | 见第 12 节 |

- **A-pos 覆盖**：argv 端到端到达 launch 请求、矩阵与旗标一致、冻结对账一致、`EnvAllow` 过滤且 `PROOFRAIL_EVIDENCE_DIR` 保留。
- **A-neg 覆盖**：缺旗标在额度认领前拒绝、未声明旗标拒绝、冻结失配拒绝且零工件、env 键溢出被过滤、并发 Start 单赢家。
- **终止符与程序化反例**：`--` 之后的 `-p` 与执法旗标不计入声明（⑦ r1 H1）；程序化装配走同一校验入口（⑥ r1 M2）。

## 4 审查链

- ① 架构：`DESIGN: DONE`，1 读；设计分叉交停点 1 裁定，主控未改写结论。
- ⑤ 预审：2 读；r1 `PASS WITH FIXES`（2 Medium + 1 Low + 4 Info）⇒ 整改 ⇒ r2 `RE-REVIEW: PASS`。
- ⑥ 独立扫描：2 读；r1 `INDEPENDENT SCAN: FINDINGS`（4 Medium + 1 Low）⇒ 整改 ⇒ r2 `INDEPENDENT SCAN: PASS`。
- ⑦ 终审：2 读；r1 `FINAL REVIEW: FINDINGS`（1 High + 1 Medium + 1 Info）⇒ 整改 ⇒ r2 `RE-REVIEW: PASS`。
- GLM 0 次（可选不设下限，F-7）；探针 0；各环整改均在该环原位重跑。

| r1 发现 | 修复轮 | 复跑结论 |
|---|---|---|
| ⑤ F1（Medium · `EnvAllow` 空时的闭集口径） | 修复轮 1 | ⑤ r2 `RE-REVIEW: PASS` |
| ⑤ F2（Medium · run argv 值类闭集与共用校验） | 修复轮 1 | ⑤ r2 `RE-REVIEW: PASS` |
| ⑤ Low 1 条与 Info 4 条（编号未留存） | 修复轮 1 | ⑤ r2 `RE-REVIEW: PASS` |
| ⑥ M1（Medium · 反向判定按侧） | 修复轮 2 | ⑥ r2 `INDEPENDENT SCAN: PASS` |
| ⑥ M2（Medium · 程序化装配共用入口） | 修复轮 2 | ⑥ r2 `INDEPENDENT SCAN: PASS` |
| ⑥ M4（Medium · env 单次快照） | 修复轮 2 | ⑥ r2 `INDEPENDENT SCAN: PASS` |
| ⑥ 第 4 条 Medium 与 Low 1 条（编号未留存） | 修复轮 2 | ⑥ r2 `INDEPENDENT SCAN: PASS` |
| ⑦ H1（High · `--` 终止符） | 修复轮 3 | ⑦ r2 `RE-REVIEW: PASS` |
| ⑦ H2（Medium · stub 惰性执法面旗标与 e2e 生产 argv） | 修复轮 3 | ⑦ r2 `RE-REVIEW: PASS` |
| ⑦ Info 1 条（编号未留存） | 修复轮 3 | ⑦ r2 `RE-REVIEW: PASS` |

- 编号说明：未在现盘留存编号的条目按 r1 计数登记并标注「历史缺失」，不补造编号。

## 5 契约覆盖核查

- 结论：**零契约改动**；`docs/CONTRACTS{,_EN}.md`、`schemas/**`、`testdata/contracts/**` 本片零触碰，由 ⑨ 的 diff 路径集断言复核。
- **看似要改其实不必（四项豁免论证）**：
  - 给 `chain.AgentRunnerLaunchRequest` 加 prompt 字段：`Args` 已存在且被消费，prompt 就是 argv token。
  - 给 enforcement schema 加 argv 字段：矩阵保持事实声明，argv 是 run 侧装配产物，不进 enforcement record。
  - 改 pid 报告文件名：A6 已预留「接入真实 CLI 候选时必须重新评估」，本片不换名。
  - 记录 argv 摘要：是真义务，但不是本片 argv 注入的前置，登记为遗留项。
- **真会触契约的条件（四项，防后续片误读）**：
  - request record 增字段：`CONTRACTS.md:212` 绑定句与 request schema 严格闭集、fixture、recordHash 域。
  - argv 摘要入 launch-intent 或 identity：`CONTRACTS.md:251` 二文件协议字段清单为描述性闭集。
  - KL-1「代写 ⇒ uncertain」：改 `CONTRACTS.md:263` 三态语义。
  - pid 报告文件名变更：`CONTRACTS.md:263` 与证据读取侧、六事实域、postflight 腿。
- **遗留项登记（停点 1 b 硬义务）**：`CONTRACTS.md:230` 的 run 侧 argv 摘要记录义务本片未实现；**承接触发 = 验证片起跑前必须处理（协议先行或并入验证片）**。
- 遗留项理由：三条落点全部触 `CONTRACTS.md:251` 的二文件协议字段清单，须协议先行，不属本片零契约口径。

## 6 KL-1 与 KL-4 结论

- KL-1：三态语义与终态映射零改动；prfrail 恒定写空报告，真实候选不写时仍按「确实无子进程」读取，CLI 下级进程可能被掩盖，属已知限制。
- KL-1 未选路径：按写入方区分「未写 ⇒ 显式 uncertain」须新增第四种可判状态，必然触 `CONTRACTS.md:263`，本片不选。
- KL-4：进程级并发测试落地，含 `O_TRUNC` / `O_APPEND` / `O_CREATE|O_EXCL` 三模式 × 20 轮与并发 Start 单赢家。
- KL-4 断言：prfrail 永不截断既有列表、败者无日志工件、身份镜像不被覆盖、并发 Start 仅一赢家且错误可由 `errors.Is` 识别。
- KL-4 边界：真实候选的写模式与崩溃半写实测留验证片。

## 7 FrozenSpawn 对账结论

- 冻结内容：executable、argv、env 键闭集、grace；时机 = console 装配层构造后不可变，经 `AgentRunnerPinnedCLIConfig` 传入 launcher。
- 比对时机：`StartAgentRunnerProcess` 内、`guard.StartManaged` 之前，且早于版本预检与日志创建；失配零工件，槽位由既有 defer 释放。
- env 只快照一次，核对与 spawn 共用同一 slice，避免两次读取之间的键逃出闭集。
- **闭集口径重读（⑤ r1 F1 采纳）**：`EnvAllow` 为空时冻结闭集 = 继承键闭集加 `PROOFRAIL_EVIDENCE_DIR`，而不是只有后者。
- 设计后果：装配之后新增的键不在闭集内，launcher 拒绝；生产必须显式声明 `--agent-env-allow` 才能得到可证的窄闭集。
- 设计后果的时机：该拒绝发生在版本预检、槽位、日志与 spawn 之前，但晚于 `requireProbePermit` 与 launch-intent 发布，故该 requestId 落「首派已记、spawn 失败」态。
- stub 兼容：未冻结（零值）路径保留，既有离线测试不受影响。

## 8 机械读数与门禁

- 三作用域（`--all --skip-base`）：`tree` / `index` / `ci` 均 `TOTAL_FAIL=0`；`ci` 作用域本次本地读数取上一提交的变更集（读数口径），真实 `ci` 读数由 CI 侧产生。
- `SELFTEST: PASS 820/820`（不变）。
- 门禁：`gofmt -l` 空、`go build ./...`、`go vet ./...`、`go test ./... -count=1` = 15 包 ok / 0 FAIL。
- 双语：报告对 186/186 逐行镜像（G3(a) OK）；numstat 报告对 +186/-0 对 +186/-0、台账对 +22/-0 对 +22/-0（以上为 ⑨ 暂存读数；⑧b 定稿增补本节后两文件同步增行，镜像仍逐行相等）。
- `G4b newCjk=470 unknown=[]`；`G8-a 7 路径 OK`；`G8-b 1 pack 一致`。
- 边界断言：暂存路径集中 `docs/CONTRACTS*`、`schemas/`、`testdata/contracts/` 零出现。
- **⑨ 首跑失败事件（如实登记）**：⑨ 全量 `go test ./...` 首跑时 `internal/adapters` 出现 37 条失败（`never published …/stub.pid` 与临时目录清理）；来源 = ② 修复轮 3 的 stub 运行实证在共用终端遗留环境变量 `PROOFRAIL_EVIDENCE_DIR`（目录已删除），测试子进程继承该变量后将 pid 报告写到失效路径；**环境问题、非代码缺陷**——清除该变量后全量复跑 15 ok / 0 FAIL。注记：测试子进程继承环境的实证方式不得在共用终端遗留状态变量，后续实证须在子 shell 或复原环境后执行。
- ④ 中态说明：证据包未成型时 tree 作用域曾报 1 条 G8-a（not a pack member），证据包落成后转绿；不构成判据缺陷。
- **提交与 CI（主提交）**：主提交 `97ebc52`；CI run `47087628802` 双腿 success（`Go ubuntu-latest` 2m47s / `Go windows-latest` 1m58s）；两腿 `Gates` 步日志实测 `SELFTEST: PASS 820/820`、`GATE REPORT scope=ci changed=21`、`TOTAL_FAIL=0`；Ubuntu 腿 `Test` 15 ok 与 `Race` 腿 ok；§11.2 回填见第 14 节。

## 9 暂存与提交授权请求

- 本片止步于 ⑩ 停点：**只暂存、不提交**；本片全程未执行任何 git 写操作。
- 建议提交信息（英文）：主提交 `feat: assemble the real-candidate run argv and enforcement reconciliation for S2 (P109)`；回填提交 `docs: backfill the P109 report and ledger with CI run id`。
- 建议 2 commit + 2 push，**均需用户同轮授权后方可执行**；只推 `origin`，不推 gitee。
- 授权后按 `git add <具体文件>` 精确暂存，避免 `git add -A`。

## 10 试点收尾

- §12.1 缺陷自捕获率：口径 = 审查链捕获的缺陷数 ÷ 总缺陷数；本片 ⑤ 2 加 ⑥ 4 加 ⑦ 2 = 8 条真实缺陷全部由审查链自查捕获，用户与外部新发现 0，**自捕获率 8/8**。
- 试点状态：本片以 `[PILOT]` 起跑；试点顺延已 33 次仍未作试点，仅记录样本，达标与否由用户按 §12.1 判定。
- DR-FIX 复评合并判定：按 §12.2 双轨③**仅建议**，本片样本支持「复评合并为记录项」，最终由用户判定。

## 11 派单表

| 环节 | 载体 | 模型 | 轮次 |
|---|---|---|---|
| ① 架构 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1 |
| ② 实现 | `prfrail-implementer` | `DeepSeek V4.1 Flash (deepseek)` | 4（首轮与 3 修复轮） |
| ③ 核对 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 1 |
| ⑤ 预审 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 2 |
| ⑥ 独立扫描 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | 2 |
| ⑦ 终审 | `independent-reviewer` | `GPT-5.3-Codex (copilot)` | 2（r2 首次派单遇网络错误重发，按 §7.2.2 重发不计） |
| ⑧a 与 ⑧b 文档 | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | 各 1 |

- 各环结论照录：
  - ① `DESIGN: DONE`（1 读）。
  - ⑤ r1 `PASS WITH FIXES`（2 Medium + 1 Low + 4 Info）→ r2 `RE-REVIEW: PASS`。
  - ⑥ r1 `INDEPENDENT SCAN: FINDINGS`（4 Medium + 1 Low）→ r2 `INDEPENDENT SCAN: PASS`。
  - ⑦ r1 `FINAL REVIEW: FINDINGS`（1 High + 1 Medium + 1 Info）→ r2 `RE-REVIEW: PASS`。

- R = 0、D = 0；主控模型切换 = 用户授权 Pro（F-9，升级非降级免 OB-37），会话实际模型以 UI 为准并如实记录。
- GLM 0 次，探针 0；全档未加轮。

## 12 变更清单（artifacts）

```artifacts
internal/console/cli.go	repo
internal/console/runtime_agent.go	repo
internal/adapters/agent_runner_run_args.go	repo
internal/adapters/agent_runner_pinned_cli.go	repo
tools/agent-stub/main.go	repo
internal/console/p109_s2_enforcement_assembly_test.go	repo
internal/console/runtime_agent_e2e_test.go	repo
internal/adapters/agent_runner_frozen_spawn_test.go	repo
internal/adapters/agent_runner_run_args_test.go	repo
internal/adapters/agent_runner_pinned_cli_env_snapshot_test.go	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/s2-enforcement-assembly.md	repo
docs/validation/s2-enforcement-assembly_EN.md	repo
docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/00-briefing.md	repo
docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/01-arch/01-arch-design.md	repo
docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/02-stop1-ruling.md	repo
docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/freedom-list.md	repo
docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/input-list.md	repo
docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/MANIFEST.md	repo
docs/validation/evidence/P109-S2-ENFORCEMENT-ASSEMBLY/SHA256SUMS.txt	repo
```

## 13 ⑥ 原文转录

- 转录口径：⑥ `independent-reviewer` / `MAI Code 2 Flash (copilot)` 第 2 轮输出按原序转录；围栏首段与块末取同一结论值，注记置于围栏之外。

```sixstage
## Section A
INDEPENDENT SCAN: PASS

## Section B
无

## Section C 证据与推理（逐条）
1. 报告对镜像闭合：`docs/validation/s2-enforcement-assembly.md` 与 `_EN.md` 逐行结构三元组相等，各节两侧同时落位。

2. 零契约闭合：`docs/CONTRACTS.md`、`schemas/`、`testdata/contracts/` 不出现在变更路径集内。

3. 矩阵与 argv 对账闭合：调用点位于额度认领之前，两个方向均 fail-closed，反向判定按侧进行。

4. 冻结启动闭合：单次环境快照，比对早于版本预检与日志创建，失配后 run root 保持原样。

5. KL-4 闭合：三模式写竞态与并发 Start 单赢家均有进程级测试。

## Section D 可证伪性审计
上述各项均可被现文逐句反驳；反例包括变更路径集出现契约文件、对账调用点落到额度认领之后、核对与启动之间再读一次环境、败者留下日志工件、报告对结构三元组失配。未发现新增 Medium+。

## Section E 无法验证部分 + 什么会推翻 PASS
本轮只读且无实时命令，无法在本次复核中重新执行门禁与 CI；上述内容依现盘材料核验。若实时复核发现新增 Medium+、变更路径集出现契约文件或报告对形状失配，即推翻当前 PASS。
INDEPENDENT SCAN: PASS
```

> 注记：围栏为 ⑥ 第 2 轮结论的按序转录，`## Section A` 至 `## Section E` 五段标题沿用原结构；G7-f 要求注记在围栏外，故本条紧随围栏之后。

## 14 提交与 CI（§11.2 回填）

- 主提交 `97ebc52`（`feat: assemble the real-candidate run argv and enforcement reconciliation for S2 (P109)`，21 路径，+2850/-5）已推 `origin/main`（SSH，未推 gitee）。
- CI run `47087628802` 双腿 success：`Go ubuntu-latest` 2m47s、`Go windows-latest` 1m58s；两腿 `Gates` 步 `SELFTEST: PASS 820/820`、`GATE REPORT scope=ci changed=21`、`TOTAL_FAIL=0`（日志逐条提取）。
- 追认注记（a）：`tools/agent-stub/main.go` 的范围扩展（⑦ H2 驱动的测试工具解析面）由用户事后追认、不得作先例；报告 §2 的登记不删改。
- 档位注记（b）：主控档位 High → Max（用户于 ⑤ 前手工切换，切换后主控回合实际按会话档 Max 执行），系 operator 环境设定、不记 D、不得作先例。
- 本节由 CI 双绿后的 docs-only 提交补入（§11.2）；该回填提交自身的 CI run 只作观察记录。
