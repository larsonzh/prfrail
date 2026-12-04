# P111 报告：`S2-ARGV-EVIDENCE`（run 侧 argv 脱敏摘要证据 · 协议先行 + 实现一体）

- 切片：`S2-ARGV-EVIDENCE`（P111）· 分级 `[SLICE]` · 规模 M · 高风险（触协议语义）
- 日期：2026-12-04 · 主控 = `DeepSeek V4.1 Flash (deepseek)` High
- 停点：⑩ 停点，只暂存、不提交（提交授权请求见第 13 节）

## 1 结论

- 终态：`docs/CONTRACTS.md:230` 的 run 侧 argv 脱敏摘要义务已兑现——契约双语四处改写落地，摘要域 `proofrail:agent-runner-launch-argv:1\n` 生效。
- **协议先行 + 实现一体**：先改 `docs/CONTRACTS{,_EN}.md`，再落 Go 实现与聚焦测试，`schemas/**` 与 `testdata/contracts/**` 零改动。
- **六字段双侧命名**：launch-intent 记 `requestArgv*`（仅请求显式携带 argv 时），process-identity 记 `spawnArgv*`（launcher 回报实际 spawn argv 摘要）。
- 兼容：两个既有摘要域保持 `:1`、`SchemaVersion` 不动，旧记录按指针 presence 的全缺形态继续可读可验。
- 明文纪律：argv 明文（含不可解码字节）不入 ProofRail 写入的记录、日志与错误文本；非法 UTF-8 直接拒绝。
- 审查链 ①③⑤⑥⑦ 全部通过、无 Medium+ 遗留；R = 0、D = 0、探针 0、GLM 0。
- 本片不含真实候选端到端、S-G8 验证本体与 S2 前重评（属验证片）。

## 2 范围与边界

- 改动面（代码）：`internal/adapters/**` 的实现与聚焦测试、`internal/chain/agent_runner_launcher.go`、`internal/console/cli.go` 与两份 console 聚焦测试。
- 改动面（文档）：`docs/CONTRACTS{,_EN}.md`、`docs/DELIVERY_DIRECTIVE{,_EN}.md`（§0.3 日志行与 §12.4 OB-157）、`docs/t027/REMAINING_SLICES{,_EN}.md` P111 段；新增报告对与证据包。
- 未触：`schemas/**`、`testdata/contracts/**`、`tools/gates/**`、`ci.yml`、workflow 文件，以及 `docs/CONTRACTS{,_EN}.md` 的其它段落。
- 停点 1 裁定 c：`schemas/**` 与 `testdata/contracts/**` 零改动，测试全落 Go 单测；两记录是 store-local，不进 wire、不参与 R/C 的 recordHash。
- 编码与行尾：变更 Markdown = UTF-8 with BOM + LF；Go 文件无 BOM + LF（G4a PASS）。

## 3 执行流水线

| 步骤 | 角色载体 | 模型 | 轮次 | 结果 |
|---|---|---|---|---|
| 步骤 0（主控） | 主控 | `DeepSeek V4.1 Flash (deepseek)` | 1 | 锚点核对、台账 P111 段、证据包初始件 |
| ① 架构 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 1 | `DESIGN: DONE` |
| 停点 1 | 用户 | — | — | 2026-12-04 裁定 a–e 全采纳 A（原文见证据包 `02-stop1-ruling.md`） |
| ② 实现 | `prfrail-implementer` | `DeepSeek V4.1 Flash (deepseek)` | 8 | ②a 契约 + ②b 代码（各 1）+ 审查链驱动的 6 轮整改 |
| ③ 锚点核对 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | 1 | PASS 36 / MOVED 11 / FAIL 1（FAIL = 方案书锚点错标，已更正） |
| ④ 门禁（主控） | 主控 | `DeepSeek V4.1 Flash (deepseek)` | 1 | `--all --skip-base --scope=tree`，`TOTAL_FAIL=0` |
| ⑤ 预审 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | 2 | r1 `FINDINGS`（1 Medium）→ r2 `PRE-REVIEW: PASS` |
| ⑥ 独立扫描 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | 3 | r1 1 High + 3 Medium → r2 新增 1 Medium → r3 `INDEPENDENT SCAN: PASS` |
| ⑦ 终审 | `independent-reviewer` | `GPT-6.2 Sol (copilot)` Max | 5 | r1 6 Medium → r2 4 Medium → r3 2 Medium → r4 2 Medium → r5 收窄读 `RE-REVIEW: PASS` |
| ⑧a 报告初稿 | `prfrail-documenter` | `DeepSeek V4.1 Flash (deepseek)` | 1 | 本报告对 |

- ⑨ 原生验证、⑧b 定稿、⑧c 收尾清洁：由主控在后续环节补记，本节写到 ⑦ 为止。

## 4 契约修订与实现

- 修订一（`:230` 义务口径）：`docs/CONTRACTS.md:230` 在义务句内插入摘要口径括注——摘要输入 `{"executable":…,"args":[…]}`、域 `proofrail:agent-runner-launch-argv:1\n`、计数只计 `args` 且字节为该 token 的 UTF-8 字节长度、三元组全缺或全在、计数上界 `0..2^53-1`、明文含不可解码字节不得入记录/日志/错误文本；EN 同位 `docs/CONTRACTS_EN.md:224`。
- 修订二（launch-intent 字段清单）：`docs/CONTRACTS.md:251` 在 intent 字段清单加入 `requestArgvDigest`/`requestArgvTokenCount`/`requestArgvBytes`，并限定**仅当请求显式携带 argv 时记录**；EN 同位 `docs/CONTRACTS_EN.md:245`。
- 修订三（process-identity 字段清单）：同一 `docs/CONTRACTS.md:251` 的 identity 句加入 `spawnArgvDigest`/`spawnArgvTokenCount`/`spawnArgvBytes`；EN 同位 `docs/CONTRACTS_EN.md:245`。
- 域决策（停点 1 b）：新域 `proofrail:agent-runner-launch-argv:1\n`（`internal/adapters/agent_runner_launch_receipt.go:21`）；`agent-runner-launch-receipt` 与 `agent-runner-process-identity` 两域保持 `:1`（`:16`/`:17`），`SchemaVersion` 不动——升域会让既有 launch 记录在重放时 recordHash 重算失败。
- 单一派生点：`newAgentRunnerLaunchArgvSummary`（`internal/adapters/agent_runner_launch_receipt.go:51`）是本包唯一的摘要派生入口；输入非 UTF-8 直接拒绝（`:33` 的固定分类），计数越界在 `:72` 前拒绝。
- 有效 argv 单点派生：launcher 在 `internal/adapters/agent_runner_pinned_cli.go:247` 取有效 argv（`launch.Args` 为空则回落 `config.RunArgs`），同一 slice 既喂 spawn 又喂摘要（`:254`），因此请求摘要与实际 spawn 摘要不会描述两条不同的 argv。
- 记录校验（presence）：`validateAgentRunnerLaunchArgvSummary`（`internal/adapters/agent_runner_launch_receipt.go:85`）按指针存在性判「全缺或全在」；`rejectNullArgvSummaryFields`（`:138`）对整份文档递归拒绝六键的显式 `null`，防止「写成旧形却实际声明了字段」。
- 回写路径：dispatcher 仅在 `len(Process.Args)>0` 时填 `requestArgv*`（`internal/adapters/agent_runner_replay_dispatcher.go:239`），identity 按 presence 逐字段复制 launcher 回报（`:119`，回填处 `:299`），部分回报 fail-closed。
- 错误面脱敏：`run_args.go` 的多处拒绝文本去掉值本身、只留旗标名与 token 序号（`internal/adapters/agent_runner_run_args.go:159`、`:280`）；console 的 `flagValueRedactor`（`internal/console/cli.go:978`）只替换 flag 包实际打印的 `%q` 引号形态（`:995`），不替换裸值，以免毁掉帮助文本。
- spawn 失败脱敏：`redactedLaunchFailure`（`internal/adapters/agent_runner_pinned_cli.go:44`）保留 `Unwrap`（`:54`），失败分类中性化而不回显 argv。

## 5 异常处理

- 异常一（③ 锚点错标，方案书侧，已更正）：方案书附录 A 把 `agent_runner_replay_dispatcher.go:60-66` 标为 `AgentRunnerProcessConfig`（实际 `:41-47`）；③ 判 FAIL 1，⑤ 复核再发现契约锚点差一行（标 `:232`、实际 `:233`）；两处均为方案书锚点、非实现缺陷，已在方案书更正并由本报告如实登记。
- 异常二 DEVIATION-1（Low，采纳实现口径）：设计 §8 #1 的「tokens>0 ⇒ bytes ≥ tokens」不可执行（token 可为空串），实现改为 `tokenCount==0 ⇒ bytes==0`。
- 异常三 DEVIATION-2（已终结）：设计的三字段「存在即齐整」与 `omitempty` 在空 argv 场景互斥（⑥ r1 Medium）⇒ 六字段改为指针 presence：全缺 = 旧形、部分缺失必拒、全在齐整，空 argv 显式写 `0/0`。
- 异常四 DEVIATION-3（已终结）：原 §5.2 认为 intent 可记录「空 argv 摘要」（⑥ r1 High）⇒ 契约加「仅当请求显式携带 argv 时记录」，dispatcher 仅在 `len(Process.Args)>0` 时填充。
- 观测一 OBS-1（Low，如实登记）：δ「单点同源」若以行号锚定并不精确（`args := launch.Args` 在 spawn 与对账两处各出现一次），单点性成立在「摘要与 spawn 共用同一 slice」这一层。
- 观测二 OBS-2（Info）：附录 C 与台账 P111 的状态行在 ⑧b 前属过程态，由 ⑧b 统一收口。
- 本机观测 flake 一：`TestP84T5h4C7HistoryDepthIsFailClosed` 首跑失败一次，隔离复跑与整包复跑均绿，属已登记 DR-17 的本机观测级 flake。
- 本机观测 flake 二：`TestAgentRunnerPinnedCLIChildEnvKeepsTheEvidenceDir` 一次 TempDir 清理竞态，单独与整包复跑均绿；如实登记为观测项，不新立 DR 号。
- ⑦ 额度裁定：§7.5 高风险 1+3 用尽后仍余 N-03（`:230` 兑现判定）与 N-02 残留，用户 2026-12-04 裁定追加单点收窄读；已按 OB-37 元规则登记 **OB-157**（准则 v1.95 §12.4 行），含四要素、收窄范围与「不得作为先例」。
- 异常五（⑧b 载体偏离，不记 R）：⑧b 定稿由主控承担、未派 `prfrail-documenter`；用户 2026-12-04 裁定如实登记于本节、不记 R（载体承接计 R 口径仅 ①②③），今后 ⑧b 按起跑消息口径派单。
- 异常六（CI 首跑红，DR-21）：主提交 `cb78927` 的 CI run `47349349524` ubuntu 腿 `Test` 步红（`TestAgentRunnerPinnedCLILauncherSpawnFailureIsRedacted` 的 `Path` 断言假定不成立，Windows 腿 success）；按 §6.4 与 DR 处置口径边界①登记 **DR-21**，测试断言改为平台中立（生产代码零改动）。
- 异常七（交叉复核收尾，不记 R）：交叉复核第 2 读后的整改（`syscall.Errno` 可证伪锚点 + DR-21 措辞对齐）未经第 3 读确认；用户 2026-12-04 裁定豁免（依据 = 逐字落地最小修法 + CI ubuntu 腿机械验证），**不得作先例**。
- 计数：**R = 0、D = 0、探针 0、GLM 0（可选不设下限）**；无中途中止。

## 6 环境与档位

- 主控 `DeepSeek V4.1 Flash (deepseek)` High：起跑一次性设定，全程未变。
- ①⑤ `DeepSeek V4 Pro (deepseek)`（UI 档 Max）；②③⑧ 为 Flash 载体；⑥ `MAI Code 2 Flash (copilot)`；⑦ 主读 `GPT-6.2 Sol (copilot)` Max。
- 停点 1 d 的 M 档裁定：⑦ 深度档 1+3；第 5 读按用户裁定收窄，不改常态额度定义。
- 起跑配置另列 `Gemini 4 Neon (copilot)` Extra High 交叉复核位；本报告不主张其调用次数，实测轮次只记 ⑦ 主读。
- 未开代理、未用 Ubuntu VM、未做 gitee；未执行 commit / push。

## 7 审查结论摘要（⑤⑥⑦）

- ⑤ 预审（`DeepSeek V4 Pro (deepseek)`，2 轮）：r1 报 1 Medium——冻结失配的错误路径回显 argv；整改后 r2 结论 `PRE-REVIEW: PASS`，无 Medium+ 遗留。原文归档 `04-reviews/05-pre-review-*.md`。
- ⑥ 独立扫描（`MAI Code 2 Flash (copilot)`，3 轮）：r1 报 1 High 与 3 Medium——请求摘要与回落不一致、`run_args` 错误回显值、digest-only 可伪造空 argv、测试缺口；r2 新增 1 Medium（`AgentRunnerLaunchResult` 无 presence）；r3 结论 `INDEPENDENT SCAN: PASS`。原文归档 `04-reviews/06-independent-scan-*.md`。
- ⑦ 终审（`GPT-6.2 Sol (copilot)` Max，5 读）：r1 6 Medium、r2 4 Medium、r3 2 Medium、r4 2 Medium；第 5 读按用户裁定只核 N-03 与 N-02 整改，结论 `RE-REVIEW: PASS`，N-03 与 N-02 均 CLOSED（N-03 = 正式 spawn 失败可携带 `argv[0]`，整改为 `redactedLaunchFailure` 中性分类并保留 `Unwrap`；N-02 = 残留项）。原文归档 `04-reviews/07-*.md`。
- ⑥ 结论行与五段标题按序转录如下，注记放在围栏之外。

```sixstage
## Section A 扫描范围与输入面
INDEPENDENT SCAN: PASS

本稿只转录第 3 轮的五段标题与两处结论行；正文原文由主控在 ⑧b 从轮次记录补入。

## Section B 发现清单

## Section C 证据与推理

## Section D 可证伪性审计

## Section E 无法验证部分 + 什么会推翻 PASS

INDEPENDENT SCAN: PASS
```

> 注记：围栏内为 ⑥ 第 3 轮的标题与结论行按序转录；正文未随本稿转录，原文由主控在 ⑧b 补入，本稿不代拟、不改写。

## 8 ⑧a 自查

- 成本表机械审计：有——本报告 §10 的轮次计数与 §3 表格逐项对应（①1 / ②8 / ③1 / ⑤2 / ⑥3 / ⑦5 / ⑧a1）。
- 「已处置」file:line：有——OB-157 的处置见 `docs/DELIVERY_DIRECTIVE.md:1291`（`已登记`），四要素与收窄范围齐备。
- 旧口径 grep：有——`git grep -n "agent-runner-launch-argv" -- docs internal` 只命中本片新增的契约句、摘要域常量、测试镜像常量与准则 v1.95 日志行，无他处旧口径。
- 六字段与「仅显式携带」短语双侧齐备：有——在契约对内，`requestArgv*` 与 `spawnArgv*` 只在 `docs/CONTRACTS.md:251` 与 `docs/CONTRACTS_EN.md:245` 出现，准则与台账只作指针。
- ⑥ / ⑦ 每轮发现落入报告：有——⑤ 1 Medium、⑥ 1 High + 4 Medium、⑦ 6 + 2 + 2 Medium 与收窄读均见 §5 与 §7。

## 9 门禁结果

- ④ 主控门禁：`node tools/gates/gate.js --all --skip-base --scope=tree` → `TOTAL_FAIL=0`。
- SELFTEST：`node tools/gates/gate.js --selftest` → `SELFTEST: PASS 820/820`（与片前一致，`tools/gates/**` 零改动）。
- 基础门禁：`go build ./...`、`go vet ./...` 通过；`go test -count=1 ./...` 全绿。
- G3(a) numstat 对称（CN = EN）：`docs/CONTRACTS{,_EN}.md` 各 `+2/-2`、`docs/DELIVERY_DIRECTIVE{,_EN}.md` 各 `+3/-1`、`docs/t027/REMAINING_SLICES{,_EN}.md` 各 `+22/-0`。
- 六形状：准则对与报告对的行数 / 标题位置 / 加粗 / 竖线 / 空行 / 反引号 全真（G3(a.2) PASS）；契约对与台账对按门禁口径只受 numstat 对称约束（G3(a) PASS）。
- G4b 新字预检：⑨ 读数为 `newCjk=538 unknown=[]`（whitelist=65，fence-exempt 30），PASS。
- G1-b：准则头 v1.95 与 §0.3 末行 v1.95 同源、日期 2026-12-04 双向一致。
- ⑨ 三作用域：index / tree / ci 三跑均 `TOTAL_FAIL=0`；G7-b 精确暂存后 `64 artifact row(s) OK`；G8-b `1 pack(s) self-consistent`。
- 证据包落点：已迁入 `docs/validation/evidence/P111-S2-ARGV-EVIDENCE/`（MANIFEST 与 SHA256SUMS 自洽，G8-b PASS）。
- G7-b 终态：精确暂存后 PASS（`64 artifact row(s) OK`）；⑧c 后复跑 tree / index 均为 `TOTAL_FAIL=0`。
- CI：主提交 `cb78927`（run `47349349524`）windows 腿 success、ubuntu 腿 `Test` 步红（DR-21）；修复提交 `131ebf1`（run `47370542581`）双腿 success——两腿 `SELFTEST: PASS 820/820`、`GATE REPORT scope=ci changed=5`、`TOTAL_FAIL=0`，ubuntu 腿 `internal/adapters ok`。
- 回填轮（本提交）自身 run 仅观察，不再为其新增提交（§11.2）。

## 10 成本与计量

- 子代理轮次：①1 / ②8 / ③1 / ⑤2 / ⑥3 / ⑦5 / ⑧a1；⑧b 定稿与步骤 0 / ④ / ⑧c 由主控承担，不计入子代理轮次。
- ② 的 8 次实现调用 = ②a 契约 1 次 + ②b 代码 1 次 + 整改 6 次（F-1 / ⑥ r1 / ⑥ r2 / ⑦ r1 / ⑦ r2 / N-03-N-02）。
- 探针 0；GLM 0（可选不设下限）。
- 额度：① 1 用 1、⑤ 1+1 用 2、⑥ ≤3 用 3、⑦ 1+3 用尽 + 用户裁定追加 1 读（OB-157）。
- credits 由 operator 侧计量，本报告不作估算。

## 11 明确未执行事项

- 真实候选端到端与 S-G8 验证本体：属验证片 `S2-SG8-VALIDATION`，本片不执行。
- S2 前重评：不在本片范围。
- commit / push：本片停于 ⑩，由用户同轮授权后执行（2 commit + 2 push，仅 origin）。
- ⑨ 三作用域与 SELFTEST 复核读数、⑧b 定稿、⑧c 收尾清洁的读数：由主控在后续环节补记。
- gitee：未执行；本片只涉及 `origin`。

## 12 先例禁用核对

- **OB-157 明写「不得作为先例」**：追加第 5 读仅限本片、只核 N-03 与 N-02 整改，不重审全片，不改变 §7.5 的常态额度定义。
- 「同类计数」按 ADR-050 口径：v1.72 起算，P97 第 1、P108 第 2、本片第 3，已达 §1.7.4 ⑤ 阈值 ⇒ 另立片正式修订 §7.5（排入后续治理队列、不阻断本片）。
- 本片未引用其它标注「不得作为先例」的条款作为授权依据；F-1 至 F-8 自由度均判 `in-bounds`。
- DEVIATION-1 的实现口径与 DEVIATION-2/3 的终结均属设计内部收敛，不构成先例性授权。

## 13 下一步建议

- 验证片 `S2-SG8-VALIDATION`：`docs/CONTRACTS.md:230` 的 run 侧义务已兑现，可在其起跑前直接消费本片证据。
- §7.5 修订片：由用户另行起草；本片不预置文本、不改准则额度条款。
- ⑩ 提交授权：2 commit + 2 push 显式声明，仅 origin（不推 gitee）。

## 14 ⑧c 收尾清洁记录

- 已删除 `tmp/P111-S2-ARGV-EVIDENCE/`：`tmp/` 递归文件读数 = 1（仅 `.gitkeep`；`gates-cache/` 按 §5.1 运行时缓存例外集排除），顶层 = `.gitkeep` + `gates-cache`；`git status --porcelain` 无未跟踪残留。
- 清理后复跑 `--all --skip-base`：tree / index 均 `TOTAL_FAIL=0`；证据包自洽与 G9 仍 PASS。

## 15 变更清单（artifacts）

```artifacts
docs/CONTRACTS.md	repo
docs/CONTRACTS_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
internal/adapters/agent_runner_frozen_spawn_test.go	repo
internal/adapters/agent_runner_launch_receipt.go	repo
internal/adapters/agent_runner_launch_receipt_test.go	repo
internal/adapters/agent_runner_pinned_cli.go	repo
internal/adapters/agent_runner_pinned_cli_test.go	repo
internal/adapters/agent_runner_replay_dispatcher.go	repo
internal/adapters/agent_runner_replay_dispatcher_test.go	repo
internal/adapters/agent_runner_run_args.go	repo
internal/adapters/agent_runner_run_args_test.go	repo
internal/chain/agent_runner_launcher.go	repo
internal/console/cli.go	repo
internal/console/p109_s2_enforcement_assembly_test.go	repo
internal/console/flag_value_redactor_test.go	repo
docs/validation/s2-argv-evidence.md	repo
docs/validation/s2-argv-evidence_EN.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/00-briefing.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/00-input-list.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/00-freedom-list.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/01-arch/01-arch-design.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/02-stop1-ruling.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/03-quota-ruling.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/04-reviews/05-pre-review.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/04-reviews/06-independent-scan.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/04-reviews/07-final-review.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/MANIFEST.md	repo
docs/validation/evidence/P111-S2-ARGV-EVIDENCE/SHA256SUMS.txt	repo
```

SLICE: READY_FOR_REVIEW
