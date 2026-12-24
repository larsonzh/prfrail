## P137 文档同步面交叉核对（只读，未写文件）

**① ADR-064（各 1 处）**
- CN `docs/ADR_REGISTER.md` **L75**：`| ADR-064 | **P137 停点 1 裁定（S2-LT-DURABILITY-CONTRACT-AMENDME`
- EN `docs/ADR_REGISTER_EN.md` **L76**：`| ADR-064 | **P137 stop-point-1 ruling (S2-LT-DURABILITY-CON`
- **两侧不同行号**（CN 134 行 vs EN 135 行，存量偏移 1 行；两侧新增 numstat 对称 1+/0-）。

**② REMAINING_SLICES（CN 3780 行 / EN 3767 行，存量差 13）**
- CN：`### P137` **L3532**；停点 1 裁定记录 **L3556**；P138 候选登记 **L3558**（同一行内含 P139 候选登记「L/T 槽取证证据片」）；P139 首现 L3556（裁定文本）。
- EN：`### P137` **L3519**；Stop point 1 ruling **L3543**；P138 wiring-slice 候选登记 **L3545**（同一行内含 P139）；P139 首现 L3543。
- 结构对称；**numstat 对称 29+/1-**。

**③ DEV_PLAN（各 1 处，numstat 对称 2+/0-）**
- CN **L241**：`- [ ] S2-LT-DURABILITY-CONTRACT-AMENDMENT（P137）[Plan:P1.9]：L/T 发`
- EN **L242**：`- [ ] S2-LT-DURABILITY-CONTRACT-AMENDMENT (P137) [Plan:P1.9]: L/`

**④ 证据包 `docs/validation/evidence/P137-…/`：22 件，共 266,497 B**
- 00-briefing.md 12757B；01-plan/01-proposal-r1.md 21732B
- 02-contract：contract-revision-record.md 8389B、contracts.diff 83089B
- 02-stop1：candidates 4363B、ruling 3169B
- 03-verify：tester-report.md 7314B；04-reviews：4 件（4516–7314B）
- 05-gates：4 件（gate-baseline-ci/index/tree + selftest-baseline.txt 82878B）
- 06-dispatch-receipts：5 件 JSON（268–333B）；freedom-list.md 3786B；input-list.md 2626B
- **MANIFEST.md＝无、SHA256SUMS.txt＝无 ⇒ 符合 ⑧a 待建预期 ✓**

**⑤ 零改动确认（相对 HEAD）**
`docs/DELIVERY_DIRECTIVE.md`、`docs/validation/s1-exit.md`、`schemas/`、`testdata/`、`internal/`、`tools/gates/`：`git status --porcelain` 与 `git diff HEAD --numstat` **均为空 ⇒ 零改动 ✓**。

**结论**：两侧同步齐备且 numstat 对称；唯一注意点 = ADR 行号两侧差 1（存量偏移，非本片引入）。
