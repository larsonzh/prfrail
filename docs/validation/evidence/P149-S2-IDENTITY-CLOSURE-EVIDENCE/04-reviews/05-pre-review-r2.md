# P149 ⑤ 预审 r2 闭合复核回执（deep-reasoner · DeepSeek V4 Pro · 只读 · 1+1 第 2 读）

**复核范围**：`05-input-r2-list.md`（464 字节）+ `05-pre-review-r1.md`（14900 字节 / 87 行）+ `05-r1-low-closure.md`（2500 字节 / 22 行），并按需回看基础输入包（方案书、停点裁定、③ 报告、契约节选、原始门禁输出、Go/PS 实现原文）。全部结论基于磁盘原文独立读取，未引用报告自述作为真值。

**快照同一性机械核验**：基础包 11 件文档与 19 件 raw-gates 的字节数/行数与 `05-input-list.md` 逐项一致，且与 r1 时相同；`05-impl.diff`（444428 字节）等实现/方案/契约件均未变。**r1→r2 之间零实现变更，新增件仅两份审查文书** ⇒ 不存在因本轮变更引入新问题的可能。

## 逐条闭合结论

| 编号 | 复核结果 | 独立证据 |
|---|---|---|
| **L-1** | ✅ 闭合成立 | Go 侧 `:266-268` 三键确为 `omitempty`；Go 复算器 `:507` 列入 `p149RoundOptionalKeys`、`:2573-2574` 要求存在时空；PS 复算器 `:1378` `-Optional @('error','killError','reapError')`、`:1449` 缺键跳过/存在须空字符串。两套复算器「缺省 ≡ 空」语义完全等价，与方案 §D.4「error/killError/reapError 空」一致；③ 报告 `:162` 已同步登记（omitempty，见 L-1）。登记型处置正确，无需改码。 |
| **L-2** | ✅ 闭合成立 | `verdict-ps51.txt` / `verdict-pwsh.txt` 实际输出 4 行（`P149 VERDICT OK` + 2 条 `CLASS` + `GATE` + `VERDICT proven`），确为 P139 风格；§D.7 全部语义字段（A/B/C、neg、pos、mech、corruption、orphans、journalBindings、gate、totalRounds、premiseSatisfied）逐项在场，双 shell 逐字节一致（各 379 字节）。不改为单行的决定正确（避免破坏双 shell 逐字节一致性验证），登记差异即可。 |
| **L-3** | ✅ 闭合成立 | `matrix/plan.json` 首字节 `[`，权威形状确为数组根；PS `:1138` `-RootShape array` 且错误句「must be a JSON array of 50 entries」；负例 `plan-wrapped-array`（`Test-P149Rig.ps1:1024`）与 `cut-wrapped-array`（`:1003`）期望数组根，premise/reconcile/verdict/round/marker 负例期望对象根——实现按每文件权威形状执行且有负例钉住。§D.1 为一般性措辞；不改已裁定方案书、报告登记口径的处置与停点 1「采纳 r1 原样」裁定一致。 |
| **I-1** | ✅ 落位成立 | ② 报告 `:85-86` 确写 `-EvidenceDir`；`Get-P149Verdict.ps1:44` 仅 `-Root`；③ 报告 `:83` 已实测 `-EvidenceDir` 报「找不到与参数名称匹配的参数」退出 1，`:209-211` 登记 I-1 并按 `-Root` 双 shell 复跑逐字节一致。最终报告按 `-Root` 记录的落位正确。 |
| **I-2** | ✅ 落位成立 | `Get-P149Verdict.ps1` 头注（约 `:33-38`）已登记 `ConvertFrom-Json` 不拒重复键、Go `evidence.Canonicalize` 为严格权威；③ 报告 `:166` 同步登记。 |
| **I-3** | ✅ 落位成立 | `New-P149Evidence.ps1` 头注 `:11-16` 披露 store 排除边界，`:263-273` 强制（staging 出现 `store` 目录即抛错）；③ 报告 `:112/:141/:162` 记录 50 轮 store 独立核对 `bad=0`、归档 159 件 store=0。设计边界披露 + 强制排除 + 现场回读三方一致。 |
| **I-4** | ✅ 落位成立 | ③ 报告 `:153` 记 45.1% 统计分辨率注记与「不得跨格/跨类合并外推」PASS（`CONTRACTS.md:247` 照录、复算 `1-0.05^(1/5)=0.4507`）。闭合登记将其列为 A-10 最终报告对必照录项，属对 ⑧a 的前向义务，落位正确、无遗漏。 |
| **I-5** | ✅ 落位成立 | `04-gofmt.txt`（90 字节 / 2 行）仅命中 P135 tmp 两文件（与 P135 属 §M 只读复用清单一致）；`04-gofmt-p149.txt` 0 字节（本片新增 Go 文件 gofmt 干净）。「非本片引入」判定成立。 |

## 新发现

无。0 Critical / 0 High / 0 Medium，亦无新增 Low/Info。三个 Low 的「最终报告落盘口径登记」处置与方案书、契约及停点 1 裁定（采纳 r1 原样、e 轮次锁定不加轮）均无冲突；闭合登记已把统一落位（⑧a 最终报告对 §8 已知限制/口径节 + ⑧a 自查第 ④ 条逐条核对）写成前向义务，机制完整。I-1…I-5 均有明确落位或已登记前向义务，无悬空项。

**只读纪律**：本轮未修改、创建或删除任何文件（含 `tmp/`），仅执行了只读读取与 Get-Item/Get-FileHash 元数据核验，无 commit/push 痕迹。

PRE-REVIEW: PASS
