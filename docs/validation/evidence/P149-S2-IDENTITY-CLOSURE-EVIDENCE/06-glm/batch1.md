# P149 GLM 批量辅助 batch1 报告（独立枚举与数字核对）

- 角色：`deep-reasoner` + `GLM-5.3-Flash (glm)` · 切片 `S2-IDENTITY-CLOSURE-EVIDENCE`（P149）· 日期 2027-01-02
- 执行方式：纯只读（read_file / list_dir / grep_search / file_search）；**未执行任何命令、测试、构建；未 commit/push；未创建/修改/删除任何文件**。全部读数以磁盘文件为准，未采信任何自述替代。

## 1. 50 轮矩阵核对 — 全部吻合

- `fix2-matrix/matrix/plan.json` 全文通读：恰 **50** 条（`launch-identity` 25 + `terminal-closure` 25），每类 5 切点（`slot-created`/`slot-written`/`slot-data-synced`/`slot-header-written`/`slot-header-synced`）× index 1..5，`roundId`/`class`/`stage` 精确对应 `rounds/` 下 50 个目录名，无缺轮/多轮/跨类混排。
- 50 个 `round.json` 的 `reopen.state` 逐一抽取（grep 50/50）：**每类 15 `absent`（created/written/data-synced）+ 10 `dispatched-unknown`（header-written/header-synced）**，两类同构；任何轮次无 `corruption`。与 `reconcile.json`（每类 15/0/10）、`verdict.json`（roundsPlanned=Observed=25，neg 10/10，pos 5/5，mechHeaderWritten=5，mechHeaderSynced=5，A/B/C 全 true，`discriminationGate=true`，totalRounds=50、corruption=0、orphans=0、journalBindings=50、premiseSatisfied=true，`VERDICT proven`）一致。
- 与 `CONTRACTS.md` 附件 C（`docs/CONTRACTS.md:310-316`）进程 kill 列逐切点比对：created/written/data-synced → `{absent}`，header-written/header-synced → `{dispatched-unknown}`，与 50 轮实读分布逐格一致；corruption 不在允许集。三态句（`发布耐久等级与升级条件`：任一要件缺失即 `unresolved`、可归属反例即 `disproven`、proven 句式限定）与方案 §G 用语一致。
- 双 shell 独立复算（`07-final-review-r4/07-raw-gates/fix5-matrix-recompute.txt`）：`HOST=ps51 EXIT=0` 与 `HOST=pwsh EXIT=0` 两段输出逐行相同（每类 `rounds=25/25 A=true B=true C=true neg=10/10 pos=5/5 mech=5/5 counterexamples=0 verdict=proven`；GATE 行 `discriminationGate=true totalRounds=50 corruption=0 orphans=0 journalBindings=50 premiseSatisfied=true`；`VERDICT proven`），且与 `verdict.json` 语义字段一致。

## 2. 对照组与机制令牌 — 全部吻合

- 负对照（方案 §E：`slot-written`+`slot-data-synced` ×2 类）：**每类 10/10 全 `absent`**（实读状态分布即得：written 5 + data-synced 5）。正对照（`slot-header-synced` ×2 类）：**每类 5/5 全 `dispatched-unknown`**。
- 机制计数：每类 `mechanismHeaderWritten=5` ∧ `mechanismHeaderSynced=5`（复算输出 `mech=5/5`/类；verdict 字段同值）。
- 50 份 `marker.json` 逐一抽取（grep 50/50）：**均含 `slot-create-executed`**；五切点令牌序列与方案 §F 表逐格一致——created `[slot-create-executed]`、written `[slot-create-executed]`、data-synced `[…,flush-1-executed]`、header-written `[…,header-write-executed]`、header-synced `[…,flush-2-executed]`（两类 × 5 切点 × 5 轮全部命中，无缺令牌/乱序）。令牌语义与 CONTRACTS C6 发布管道（写 payload + 数据 flush + 头标志提交 + 头 flush）映射一致。
- `trace` 均为五切点前缀且止于本轮 `cut`；`marker.pid == round.pid == cut.pid == journal.pid`（50/50 抽验）。

## 3. 159 件归档与 journal 链 — 全部吻合

- `06-independent-scan/fix2-archive-test/` 逐目录枚举（50 个轮目录逐一 list_dir）：`premise.json`(1) + `journal.jsonl`(1) + `payload/`(2) + `matrix/`(5：plan/cut/reconcile/verdict/run.log) + 50 轮 × 3（marker.json/round.json/slot.bin）= **159 件规范文件**；store 目录未入归档（源 `fix2-matrix` 轮目录含 `store/`，归档轮目录恰 3 件无 store），与「排除 store」口径一致。归档 `premise.json`/`verdict.json` 与源逐字段相同；抽验归档 `round.json`（created-1）与 `journal.jsonl`（第 1、45–50 行）与源逐字节内容一致。
- `journal.jsonl` 恰 **50 行**：`seq` 1..50 连续无缺口；seq1 `prev` 为全零 genesis；其余 `prev` 均为 64 hex 且互异；50 条 `roundId` 与 plan/cut 顺序逐条一致；**50 个 PID 两两互异**（cut.json 全文枚举核得 50 个唯一 PID，journal 逐条同值）；`markerSha256`/`slotSha256`/`roundSha256` 与 cut/round 三处交叉一致（抽验多轮）。slotSha256 同类内恒等亦自洽（created 恒 16B 空槽；written/data-synced 同为头未提交字节；header-written/synced 同为头已提交字节）。

## 4. 固定值 — 全部吻合

- payload 字节数：`payload/launch-identity.bin` 磁盘内容逐字符计数 = **390 B**（canonical JSON + LF）；`payload/terminal-closure.bin` = **519 B**。SHA-256 记录值在 premise.json（源+归档两处）、复算基线（r4 复审引用）、方案 §D.2 四处同为 `80e573c7…` / `a2a83c10…`（本次只读约束下未重算摘要，方法见注 1）。
- 三条记录 hash `94675461…`/`f3f736a3…`/`f3e0ab26…`：同时出现在 premise.json 三字段、payload 自身字节（`intentRecordHash`/`completionHash`）与全部 50 轮 `reopen.prerequisiteIntentRecordHash`（按类对应）三处，交叉一致。
- `premise.json` 恰 **19 个顶层字段**；`prebuildShape=six-slot-contract-prebuild-rig`、`productionWiring=not-wired-evidence-only`、`powerLossCovered=false`、platform=windows、volume fixed/NTFS/local=true、injection=process-kill、roundsPerCell=5、classes/stages 闭集——逐字段与方案 §B/§D.2 冻结口径一致。
- 50 轮 `slotSize`/`headerPayloadLen` 全量抽取（grep 50/50）：created=16/0；written 与 data-synced=406 或 535 / 0（payload 尾在、头未提交）；header-written 与 header-synced=406 或 535 / 390 或 519。406=16+390、535=16+519，与载荷字节数精确自洽。

## 5. 双 shell / 自测 / 45.1% 边界 — 全部吻合

- 自测：`fix5-rig-ps51.txt:123` 与 `fix5-rig-pwsh.txt:123` 均为 **`CHECKS: 121/121`**；`fix5-rig-exitcodes.txt`：两端 exit 0、fail_lines=0、日志 identical=True（同 SHA256 `79979b37…`、各 123 行/5236 B）。
- 编码/解析：`fix5-encoding-parse.txt` 两脚本 BOM=True、cr=0（LF）、pwsh/PS5.1 parseErrors=0；行数 2447/1946 与 numstat 一致。
- 45.1%：方案 `07-proposal.md`（§B/:122）照录「独立同分布假设下单格 0/5 丢失的 95% 单侧上界约 **45.1%**；不得跨格或跨类合并外推」；本人独立复算 `1−0.05^(1/5)=0.4507≈45.1%` 成立；r2/r4 复审与 `08-cross-review-neon.md` 均同句照录，且 `VERDICT proven` 一律限定为「该前提、该装置、单格 N=5 统计分辨率内的证据级结论；生产解析器/判定面未接线，identity/closure 恒 `unproven`，不宣称门解锁/等级升级」。
- `07-impl.diff` 独立枚举 `diff --git` 头：恰 5 个代码文件（`internal/adapters/agent_runner_native_p149_windows_test.go` + `tools/p149-rig/` 四脚本），**零生产代码、零 CONTRACTS/准则/门表改动**，与「只取证不接线」一致。

## 注（方法边界，非发现）

1. 本批受只读约束未执行命令，故 payload/marker/slot/journal 的 SHA-256 与 journal `prev` 链哈希未做本机重算；核验方式 = ①直接字节计数（payload 390/519、slotSize/headerPayloadLen 算术自洽）+ ②同一值在 ≥3 处独立磁盘位置的交叉一致 + ③盘上双 shell 复算器与 121/121 自测（含 `negative-journal-chain-break`、`negative-journal-marker-sha-mismatch` 等负例）作为独立佐证。审计哈希若需最终自证，仍以已落盘的复算输出与 SHA256SUMS 为准。
2. 观察项（不计发现）：`tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/impl-matrix/` 为一同形 50 轮矩阵目录（verdict 亦 proven），在 batch1 枚举输入之外，疑为 fix1 中间产物；不影响已登记的 50 轮/159 件数字（归档以 fix2-matrix 为源已逐一吻合），建议主控在 ⑧c 清理时确认其处置。

## 发现

无

GLM-BATCH1: PASS
