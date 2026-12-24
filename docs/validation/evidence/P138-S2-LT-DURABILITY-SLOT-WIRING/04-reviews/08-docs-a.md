DOCS-A REVIEW: FINDINGS

只读复核完成（未写文件、未 commit/push）；按 §11.3 与门禁实测，列出发现如下。

DA-1 | Major | `docs/validation/p138-s2-lt-durability-slot-wiring.md:54` | CN 报告「P1.9 P138 行翻」被 G6-4 命中（`\d{2,}\s*行` 命中「138 行」，本机实测 `--check=G6-4 --scope=tree` FAIL）；EN 侧无此形态 | ⑧b 改为「P1.9 P138 条目翻 `[x]`」等非行计措辞，并重跑 G6-4。
DA-2 | Major | `docs/validation/p138-s2-lt-durability-slot-wiring.md:228` | §12「报告对：定稿后待授权回填」被 G2 命中（`待[^\n]{0,6}回填`，实测 `--check=G2 --scope=tree` FAIL，fence-exempt 68） | 改为「授权后回填」或「定稿后经同轮授权回填」，并重跑 G2。
DA-3 | Major | `docs/validation/p138-s2-lt-durability-slot-wiring.md:185`（EN:185） | §8(b) 授权例外登记不完整且括注失准：仅列两条改后串，缺第三条 `%w: replay slot <path> attributes unavailable: <err>`（`verifyReplaySlotHandle` 在 `agent_runner_replay_store_c6_windows.go:557` 实际返回 `ErrAgentRunnerReplayRootUnsafePath`）；括注称「属性探测不可用时保持原 `*os.PathError`」与代码不符（仅 `probeReplaySlotLeafUnsafe` 无法分类且实际 open 失败时才保留原 PathError） | 补齐第三条逐字串并改写括注，确保改前/改后串逐字、与停点 2 裁定登记义务一致。
DA-4 | Major | `docs/validation/p138-s2-lt-durability-slot-wiring.md`（§6–§9 间，路径级） | §11.3 报告结构链要求的「可证伪性（机械检查 + 变异检验）」小节缺失；全文仅在 ⑥ r3 `sixstage` 围栏内出现 Section D 的 UNCOVERED 清单，未给主控侧「回退守卫→哪条断言/证据会红」映射及变异检验（或未执行说明） | 补独立小节（正反例与断言映射，变异检验或写明原因）。
DA-5 | Minor | `docs/validation/p138-s2-lt-durability-slot-wiring.md:69`（EN:69） | §5「包自洽……G8 复验通过」为完成时表述，但 `MANIFEST.md`/`SHA256SUMS.txt` 尚未生成，实测 G8 当前 FAIL；属时点预期项 | ⑨ 生成后复核并改为「⑨ 生成 MANIFEST/SHA 后复验」；同步台账完成记录「（MANIFEST + SHA256SUMS）」的时点口径。
DA-6 | Minor | `docs/validation/p138-s2-lt-durability-slot-wiring.md:130`（EN:130）及 §15 artifacts 围栏 | ⑧a 自查第 1 条称回执与 §11 计数一致（含「⑧ 2」），但 `05-gates/docs-a-selfcheck.txt` 的 `count=23` 未含 `08-docs-a.json`，`08-docs-b` 回执未生成；§15 artifacts 未列已落盘的 `06-dispatch-receipts/08-docs-a.json`，也未列待生成的 `04-reviews/08-docs-a.md`、`08-docs-b.md`、`08-docs-b.json` | ⑧b 补全 artifacts 与回执计数时点口径（⑧a 已落盘、⑧b 待派）。
DA-7 | Minor | `docs/validation/p138-s2-lt-durability-slot-wiring.md:192`（EN:192） | §8(3) 对 Neon L-3 仅写「Race 覆盖面与 P139 前置」：未按 Neon 建议明确「Ubuntu Race 腿不编译 `//go:build windows && c6slot` 文件，仅对共享层提供 `-race` 覆盖」，也未登记 `openReplaySlot` 普通打开失败保持 `*os.PathError` 识别（`errors.Is`/`fs.ErrNotExist` 守恒）注记 | 在 §8/§12 补一小句覆盖面边界与 PathError 注记，防 Race 读数被过度解读。
DA-8 | Minor | `docs/validation/p138-s2-lt-durability-slot-wiring.md` §7 表 | §6 自查第 4 条称「逐项登记见 §7」，但 ⑦ r3 的 F-2 Low（重开 junction 实跑缺口，fix5/r4 闭合）未在 §7 单列；⑤ r2 的 Info 观察（`store.go:246`「The five hooks below」注释 hunk 归属）亦未单列 | §7 补两行或注明已在 §6/审阅档登记。

已核对通过：报告 §1–§15 覆盖变更概要、流水线（含异常观察/环境/返工）、审查摘要、⑥ r3 `sixstage`（A–E 按序、结论行闭集，与 `04-reviews/06-independent-scan-r3.md` 逐字一致，G7-f PASS）、⑧a 自查四条与 A-NN 无引用、审查输入包/盲审隔离（Neon 28 件输入，未含前序评审）、门禁/⑧c/计量/派单表五列（含 `prfrail-tester` ③ 行）/未执行/先例禁用/下一步/artifacts 围栏；G4b `unknown=[]`、G3(a)（numstat 对称 + 报告对六形状全等）与 G3(b)、G1、G6-1/G6-2/G6-3/G6-5–G6-8、G4a、G9 均 PASS；`02-stop1-ruling-2.md` 在包内；停点 1/2 要点、计数（①1/②9/③1/⑤2/⑥3/盲审1/⑦Sol5/Neon1/GLM0）、审查结论与 `05-gates` 日志读数一致；缺口仅时点项（⑨ 门禁、MANIFEST/SHA、⑧b 件）与 DA 所列项；无越界改动、无 L/T `proven`/解锁宣称；台账/DEV_PLAN 状态与 `[x]` 一致（G1 PASS）。D-A/D-B 与 ⑧a/⑧b 的派单后补记方式说明清楚（§5/§7 注/§8/§13）。

DOCS-A REVIEW: FINDINGS
