# ⑦ 终审 r2 发现与处置登记（GPT-6.2 Sol · Max）

- ⑦ r2 报告：`07-final-review-sol-r2.md`（结论 `FINAL REVIEW: FINDINGS`：新增 R2-01 Medium / R2-02 Medium / R2-03 Low；r1 遗留 M-01 / M-02 / M-04 仍 OPEN；H-01 / M-03 / L-01 / L-02 CLOSED）。
- 用户 ⑦ r2 停点裁定：`07-r2-ruling.md`（M-01 取证口径 = 选项 A 子口径 b 正式 + 子口径 a 补充；授权 R2-01/R2-02/R2-03/M-02 整改；后续 ⑥ r3 → ⑦ r3 收窄复审 → Neon Extra High 交叉 1 → GLM ×3 → ⑧a/⑨/⑧b/⑧c → ⑩）。

| 编号 | 级别 | 摘要 | 处置 | 证据 / 复核位 |
|---|---|---|---|---|
| M-01 | Medium | `gofmt -l .` 原始输出含 gitignored 冻结 P135 两文件；base 硬门未闭合 | 按用户裁定登记正式口径（选项 A-b）：486 tracked `.go` 全量 gofmt 空 + 盘上字节 == HEAD（0 mismatch）+ 本片零 Go 改动；补充证据（A-a）：干净同字节隔离工作树真跑原 `gofmt -l .` → 空输出；前提照录（不改 P135 冻结、不删 tmp） | `04-integration/gofmt-isolated.txt` §1–§10（新增 §9 隔离工作树读数、§10 裁定登记） |
| M-02 | Medium | ⑥ r2 Section D 未逐条给「删掉某守卫 → 哪些检查红 / 仍绿」+ 未覆盖不变量（§7.2.2-D）；r1 附读前序结论的偏离 | ⑥ r3（额度 3/3）盲态重发并补 Section D（逐条守卫表 + 未覆盖不变量）；r1 偏离如实登记、不追认（同 P143 R1-M2 先例：仅登记、不得作先例） | `06-input-r3.md` + `06-input-gates-r3.txt` + `06-independent-scan-r3.md`（结论 `INDEPENDENT SCAN: PASS`） |
| M-04 | Medium | V-3/V-10 断言弱、G6-7 不识别 P144/ADR-070 | 随 R2-01 重写：`05-input-package.md` §3 V-3/V-4/V-10 行 + §7 全量重写（固定基线 101 门禁路径逐路径 SHA256 口径、保护路径单列、内容断言双侧、G6-7 不作完整性判据） | `05-input-package.md` §3 / §7 |
| R2-01 | Medium | 输入包 §7 指错路径（`00-step0/pre-change-sha256.txt` 不存在）且缺 `tools/gates/**` 逐路径基线；V-3 不能按文执行 | §7 重写：固定基线 `HEAD = d2683e6` 枚举 `tools/gates/**` 101 条路径，逐路径比对 `SHA256(git show HEAD:<path>)` 与交付工作树字节全等 + `git status --porcelain -- tools/gates` 空；注明 `00-step0/tools-gates-baseline-sha256.txt` 为 blob ID 清单、`02-directive/pre-change-sha256.txt` 仅含四变更文档 + 保护文档基线；V-3 行同步；V-4 单列保护路径（门表对/CONTRACTS 对基线复算 + INSTALLATION/schemas 路径核对 + fixtures 157 由 contracts 断言） | `05-input-package.md` §3 V-3/V-4 + §7 |
| R2-02 | Medium | §7.5 触发段（第 873 行）仍写「新窗口 4 例」/「the 4 cases of the new window」；未区分销项范围与全窗计数 | 双语逐句等价改写为「本次挂账的四例」/「the four charge-account cases of this revision」，并注明该枚举仅指本次销项范围、全窗同类计数按 §1.7.4 (ii) 以 §12.4 台账与 ADR 登记表合并去重为准；`1+4`、四条销项、归零规则与历史登记不变 | 准则第 873 行 CN/EN（`docs/DELIVERY_DIRECTIVE{,_EN}.md`）；`02-directive/directive-revision-record.md`「⑦ r2 复核后原位措辞修订」节 |
| R2-03 | Low | L-02 归属措辞「与 I-01 读数一致」范围过宽 | 改为「编码形态及换行计数与 ⑥ r1 I-01 的 BOM=0、CR=70、LF=70 一致；8544 字节与历史 SHA256 为回推读数、未获独立印证」 | `07-r1-findings-disposition.md` L-02 行；`05-input-package.md` §7 编码归一记录 |

## 复核闭环

- ⑥ r3：`06-independent-scan-r3.md`（含 Section D 逐条守卫表 + 未覆盖不变量；`INDEPENDENT SCAN: PASS`）。
- ⑦ r3：收窄复审（只核本文件六项闭合路径 + M-02 ⑥ r3 补段）→ `07-final-review-sol-r3.md`。
- 其后 Neon 交叉 1、GLM ×3、⑧a/⑨/⑧b/⑧c。
