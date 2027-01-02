# P149 GLM 批量辅助 batch1 任务（证据矩阵数字与枚举核对）

- 切片：`S2-IDENTITY-CLOSURE-EVIDENCE`（P149）· 角色：`deep-reasoner` + `GLM-5.3-Flash (glm)` · 日期 2027-01-02
- 只读：禁止修改、创建或删除任何文件；禁止执行命令/测试/构建；不得 commit/push。
- 输入（磁盘为准，只读）：
  - `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/fix2-matrix/`（50 轮矩阵 + premise + payload + matrix/{plan,cut,reconcile,verdict}.json + run.log）
  - `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/06-independent-scan/fix2-archive-test/`（159 件归档，排除 store）
  - `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/07-final-review-r4/07-impl.diff`、`07-proposal.md`、`07-raw-gates/*`
  - `tmp/P149-S2-IDENTITY-CLOSURE-EVIDENCE/04-reviews/07-re-review-sol-r4.md`（以及 r4 前闭合登记）
  - `docs/CONTRACTS.md`（附件 C 进程 kill 列与三要件/三态句）
- 任务（只做独立枚举与数字核对，不重审全文）：
  1. 核对 50 轮：两类各 25（5 切点 × N=5）；每类状态分布 15 `absent` + 10 `dispatched-unknown`；`corruption=0`、`orphans=0`、`journalBindings=50`、`discriminationGate=true`、`premiseSatisfied=true`、`VERDICT proven`（证据级）。
  2. 核对每类负对照 10/10、正对照 5/5、机制 5/5；50 份 `marker.json` 均含 `slot-create-executed` 且五切点机制令牌序列与方案/CONTRACTS 一致。
  3. 核对 159 件规范文件（premise/journal/payloads/matrix 五件/50×3 轮三件套；排除 store）；核对 50 条 journal 行、`seq` 1..50、`prev` 链与 50 个互异 PID。
  4. 核对固定值：payload 390 B / `80e573c7…`、519 B / `a2a83c10…`；三条记录 hash `94675461…` / `f3f736a3…` / `f3e0ab26…`；premise 19 个字段；`prebuildShape=six-slot-contract-prebuild-rig`、`productionWiring=not-wired-evidence-only`、`powerLossCovered=false`。
  5. 核对双 shell 复算输出一致、自测 `CHECKS: 121/121`；核对方案/报告口径中的 45.1% 与不跨格/跨类外推边界。
  6. 不得把自述当读数；所有数字须与磁盘文件一致或给出差异。
- 输出：发现格式 `SEVERITY | file:line | 问题 | 最小修复`；无发现写「无」。最后一行必须为 `GLM-BATCH1: PASS` 或 `GLM-BATCH1: FINDINGS`（二选一闭集）。最终消息由主控逐字转录落盘。
