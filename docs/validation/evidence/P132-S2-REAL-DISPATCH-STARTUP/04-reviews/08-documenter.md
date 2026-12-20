# ⑧a 文档审阅（P132 S2-REAL-DISPATCH-STARTUP）

## 文档审阅

1. **必改项的齐备情况：通过** — 报告对（各 209 行，含 §12 回填槽）；台账 P132 段（26/26 行对称）；`DEV_PLAN{,_EN}.md` P1.9 各追加 1 行；`ADR_REGISTER{,_EN}.md` 各追加 ADR-058 1 行；`cjk-newwords` 按需项未触发（unknown=[]，文件零改动）；`s1-exit` 零改动声明在 §5/§9 与台账「文档同步」字段；证据包路径已在台账登记。
2. **不动清单零触碰：通过** — git status 仅必改路径；CONTRACTS、门表、v112、准则、schemas/fixtures、`tools/gates/**`、README、SECURITY、sessbridge 均无差异；重算 `s1-exit{,_EN}.md` 的 SHA256、字节数、LF 与 §5 表逐项命中。
3. **结构与双语镜像：通过** — mirror-shape 0 diff（209/209）；台账 P132 块逐行管道数全等；8 个文件均 UTF-8 BOM + LF；§ 引用可解析。
4. **术语/口径：通过** — ADR-058、ADR max 57→58、R = 0 / D = 1、步骤 0 违规已恢复、「拟定的两次推送」、SELFTEST 849/849、ci changed=2、停点 1 五项全采，在报告、台账、DEV_PLAN、ADR 四处一致。
5. **§13 artifacts 缺证据包：通过（已知后续）** — 补全要求见缺口 B。
6. **「进行中」时态：通过** — 台账标题 `🔄 进行中`、状态行、DEV_PLAN `- [ ]` + 「进行中（2026-12-20）」三处一致，⑧b 才翻转。

## 需修补项

- **缺口 A（⑧a）**：报告 §6 审查链表与 §14 派单表均缺 ⑧ 文档员行；`06-dispatch-receipts/` 无 `08-documenter.json`。修法：⑧a 收口时两表各加 1 行 + 回执件 + `04-reviews/08-documenter.md`。
- **缺口 B（⑧a，已知后续）**：证据包 `docs/validation/evidence/P132-S2-REAL-DISPATCH-STARTUP/` 尚未创建。补全要求：整包落盘（MANIFEST、SHA256SUMS + 00-step0/01-plan/02-stop1/03-verify/04-reviews/05-gates/06-glm/06-dispatch-receipts）；按 P131 体例在 §13 追加全量证据包路径（逐行 `path repo`，CN/EN 形状全等）；同轮生成 MANIFEST 与 SHA256SUMS。
- **缺口 C（⑧b）**：台账 P132 段无「完成记录」占位。修法：⑧b 追加 CN/EN 对称「完成记录（2026-12-20）：…」段，并翻转标题、状态行、DEV_PLAN 条目为完成态。

DOCS: FINDINGS
