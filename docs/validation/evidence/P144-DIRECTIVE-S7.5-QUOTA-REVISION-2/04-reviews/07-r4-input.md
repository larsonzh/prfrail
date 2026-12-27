# ⑦ 终审 r4 输入（收窄复审：只核 R3 三项闭合路径 + ② 整改 diff）

- 切片：P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2`（§7.5 额度分层第二次修订 · 治理片 docs-only · M · 中高风险 · `[SLICE]` · 探针 0）
- 基线：`HEAD = d2683e61e1921cb549ea24320cbc21be3c1e6e09`；准则 v1.100（2026-12-27）
- 依据：用户 2026-12-28 ⑦ r3 停点裁定（`04-reviews/07-r3-ruling.md`）——② 升级授权（`prfrail-implementer` + `DeepSeek V4 Pro (deepseek)`，自 Flash 升级、下不为例、整改完成即回退）承担 R3-01/R3-02/R3-03 整改与 R3-01 反例制作；⑦ 追加第 4 读（收窄复审；仍处治理片行 1+4 字面内、不构成额度例外、不占 OB 号；如实标注「低于字面、系用户 2026-12-28 裁定、不得作先例」）。
- 本轮范围：只核 ⑦ r3 三项（R3-01 / R3-02 / R3-03）的闭合路径 + ② 整改 diff，及整改是否引入新问题（双语/门禁/语义/边界/哈希自洽）；不要求重审全文规则设计。

## ② 整改内容（2026-12-28）

1. **R3-01（G4b 覆盖缺口 + 反例）**：接受「记录覆盖缺口 + 保留 ⑥ r3 原文」；② 制作可复现未知字反例 `04-integration/g4b-guard-counterexample.txt`：
   - probe 自包含 git 仓库（复制 `tools/gates/**` 101 路径 + base 语料 `docs/probe.md`），未知字 `龘`（U+9F98，白名单与基线语料均不含）；
   - ① 基线：`PASS G4b ... newCjk=0 unknown=[]`、`TOTAL_FAIL=0`、EXIT=0；
   - ② 追加 `未知字探针：龘`：`FAIL G4b ... newCjk=6 unknown=["龘"]`、`TOTAL_FAIL=1`、EXIT=1；
   - ③ 撤回：`PASS ... unknown=[]`、`TOTAL_FAIL=0`、EXIT=0；probe 已删除，主仓库 porcelain 未受影响。
   - 结论：本变更集 G4b PASS 且白名单非触发态（覆盖缺口，⑥ r3 Section D 的 G4b 行按覆盖缺口记录、原文不改）；反例证明真实未知 CJK 字输入时 G4b 会红（守卫有效，确定性自证）。
2. **R3-02（V-4 夹具恢复）**：`04-reviews/05-input-package.md` §3 V-4 行与 §7 V-4 bullet 已恢复 `testdata/contracts/**` 相对固定基线 `HEAD = d2683e6` 的路径清单 + 逐路径字节 SHA256 核对（`git ls-tree -r --name-only HEAD testdata/contracts` 逐路径比对 `SHA256(git show HEAD:<path>)` 与交付工作树字节）+ `git status --porcelain -- testdata/contracts` 空（含未跟踪检查）；`npm test --prefix tools/contracts`（4/4）单列为契约行为证据（不替代字节核对）。
3. **R3-03（台账起跑条件行双语现行注记）**：
   - `docs/t027/REMAINING_SLICES.md` P144「起跑条件」行（3755）行尾追加：`（现行注记（2026-12-28）：本行所记「新窗口 4 例」仅指本次销项范围；全窗同类计数按 §1.7.4 (ii) 以 §12.4 台账与 ADR 登记表合并去重为准。）`
   - `docs/t027/REMAINING_SLICES_EN.md` P144「Start condition」行（3742）行尾追加对应英文现行注记（`Current note (2026-12-28): … merged and de-duplicated.`）。
4. **ADR-070 补登记**：`docs/ADR_REGISTER{,_EN}.md` ADR-070 行内：② 升级条款「已触发（用户 2026-12-28 ⑦ r3 停点裁定）」，含四要素 + 如实标注「系用户 2026-12-28 裁定、不得作先例」+ ② 模型（`prfrail-implementer` + `DeepSeek V4 Pro (deepseek)`，下不为例、整改完成即回退 Flash）；并记 ⑦ 追加第 4 读（仍在 1+4 字面内、不构成额度例外、不占 OB 号）。
5. **刷新件**：`04-reviews/07-r3-findings-disposition.md`（新建）；`02-directive/directive-revision-record.md`（ADR 改后哈希更新 + 「⑦ r3 停点裁定后补充（2026-12-28）」节）；`04-reviews/05-input-package.md` 哈希行 ADR 短哈希更新；三份 diff（`directive-changes.diff` / `05-input-docs.diff` / `05-input-changes.diff`）已按当前字节刷新。

## 当前读数（2026-12-28）

- `git diff --numstat HEAD`：ADR 对 `+1/-0`、准则对 `+23/-4`、台账对 `+26/-0`（三对均对称；行内替换，无净增行）。
- ADR-070 改后哈希：CN 112144 B / `8da6169eea62a452e7c1c583483d2df3ab0889922b15b8069734b4ef1cacad0a`；EN 132751 B / `912c36705b054286684d75191bb133f8723fcdbedf7acb2914d7d8386864edfc`。
- 门禁（`07-input-gates-r4.txt`）：tree 仅 G8-a FAIL（预期，待 ⑧a 封包）、index 仅 G5(f) FAIL（预期，未暂存）、ci `TOTAL_FAIL=0`；SELFTEST 849/849；G3(a) 对称 OK；G4b `newCjk=481 unknown=[]`；G4a BOM+LF OK。
- ② 派单回执：`06-dispatch-receipts/02-remediation.json`（已归档实件；派单时临时位置 = `tmp/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/06-dispatch-receipts/02-remediation.json`；role ② / `DeepSeek V4 Pro (deepseek)`）。
