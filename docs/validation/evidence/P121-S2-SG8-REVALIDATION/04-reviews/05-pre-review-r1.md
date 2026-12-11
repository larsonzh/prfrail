# 05-pre-review-r1（⑤ 预审第 1 读 · 逐字归档）

> 性质：⑤ 预审回执原文（§13.1.13 审查方归档纪律：逐字，主控不按要点重建）。本件为归档件，不改写。

**结论行：`PRE-REVIEW: PASS WITH FIXES`**

## ⑤ 预审发现（逐条，含等级与锚点）

**[Medium] F1 — 反例③根因携带面不完整（用户 2026-12-11 明确要求措辞不得含糊）**
`03-run/seven-items.md` ③行判定仅写 `digest sha256:fa9d96f1...e41f72 is path-bound and therefore differs from the P112 frozen value (root cause and empirical checks in 03-ce/ce3/ce3-01-digest-compare.txt)`——根因指针只指向 path-only 的 ce3-01；FileID 权威根因仅在 `03-ce/ce3/ce3-03-digest-root-cause.md`。`03-run/03-tester-report.md` FINDINGS #1 同态（`根因为摘要含 lower(path) 路径输入`）。建议：⑧a 报告反例③段以 ce3-03 为权威根因，显式写「跨实例逐字节恒等结构性不可行、同实例确定性已实证」，并将「跨实例摘要口径修正」列为子片 5 重评候选议题；seven-items ③行与 tester-report F#1 补 FileID 指针。

**[Low] F2 — 删除面描述算术差 1**
`02-impl/deadcode-removal.md` §1 表：`227–244 | 文档注释 4 行 + func identityTestSealDirectory 全函数（13 行）`——实际函数体 231–244 = 14 行（4+13+1=18≠合计19）。hunk（§2.1）与总数（999→980）实测正确：磁盘行数=980、SHA256=9B41DF1C…（实测同）、porcelain 仅 3 件（台账对 +17/+17、测试件 −19/0）。建议：括号 13→14。

**[Low] F3 — ce3-03 锚点微偏**
`ce3-03-digest-root-cause.md` 引 `(:800–:806/:845–:848)`——实读 FileIDAt 调用在 ~:807 / ~:835（`before, err := evidence.FileIDAt(slot.path)`）；`:654`（digest join）与 `:845–:851`（观测行含 `"id:"+identity`）精确命中。方向正确，建议报告引用实测行号。

**[Info] I1 — 探针三要件满足**
ai check 命令面无 `--max-ai-credits`，但该旗标由 `ai_probe_copilot.go:338`（`"--max-ai-credits", strconv.Itoa(max(copilotCLICreditFloor, maximumRequests))`）构造，floor=30 恒成立；pinned SHA=D3F3BB7B 命中 DR-1 pin、模型 `gpt-6-luna` 非 auto。probe-ledger 记账 1/剩19 ✓。

**[Info] I2 — 子片 5 议题措辞**
ce3-03 末段为「冻结锚口径建议（交子片 5 与用户参考…）」，未用「重评候选议题」字样；语义等价，⑧a 建议照用户原措辞。

## 已核通过面（简列）
- **A**：保留面五对象全在且被引用（56/57/199/232/273/926，含 `p116_acl_rehearsal_windows_test.go:195`）；gofmt/build/vet/test 15 包绿与 GOOS=linux vet 读数如实。
- **B**：四列齐备；③–⑦ 全部 `Structurally not executable (fail-closed)`、无一冒充通过；①读数（exit=0/ok=true/available/requestsUsed=1/DUR=20821）与 availability.json（SHA=352B04FA…实测同）/stdout 一致；②五键 PRESENT=False + ProofRail=0 ✓。
- **C**：反例② 19 PASS/2 SKIP（2 SKIP 转提升包）；反例③两形态 REFUSED+各 5 rights、同实例两次复跑恒等、异路径 69dd8664 实证；反例④清单齐全、无跨主机声称；提升三腿全 PASS 无 SKIP、summary ok=true/residue=[] ✓。
- **E**：A 分支 P1∧P2∧P3=false 推演链成立（pinned_cli.go:294 零值 Identity ⇒ P1「装配真实使用」假）；「不宣称解锁 / S-G8 维持 blocked」在 arch §2.4、seven-items 尾段、台账 P121 目标行三处一致；零门表/准则/CONTRACTS/SECURITY 改动由 porcelain 实证 ✓。

F1–F3 属报告装配前可修项，不推翻本片结论；零写入。
