# ⑥ 独立扫描 r1 无效输出登记（格式偏差）

- 环节：⑥ 独立扫描 r1（`independent-reviewer` + `MAI Code 2 Flash (copilot)`；预设额度 ≤3 的第 1 次）。
- 产出件：`06-independent-scan-r1.md`（原样保留，不修改、不删行、不改结论；3217 字节；SHA256 `a773997a715190d914e9bc3cd2e3b08dc09fd152f5f2c1d42fe65d840c9d7930`）。
- 无效原因（输出契约偏差）：
  1. Section B「发现」表含一行严重度行 `| I-01 | Low | …`，Section E 结论行却是 `INDEPENDENT SCAN: PASS`；
  2. G7-f「sixstage transcript contract」把 sixstage 围栏内出现的严重度行 + 非 `FINDINGS` 结论判 FAIL（`tools/gates/lib/criteria/g7.js` 的 `sixstageSeverityRow` 判定）；原文若被逐字转录进报告即命中 FAIL。
- 另登记输入隔离偏差：r1 派单附带了 ⑤ 预审清单与前序结论，不满足盲态/隔离要求（详见 `07-r1-findings-disposition.md` M-02 行）。
- 处置（依 §7.2.2 格式偏差口径）：
  - r1 记为**无效输出**，不计入有效独立扫描；不代改原文、不代改结论、不删行；
  - 在既定额度（≤3）内重发 r2：盲态输入（仅当前变更事实与当前原始门禁读数，不附 ⑤/⑥/⑦ 任何前序结论，见 `06-input-r2.md` 与 `06-input-gates-r2.txt`）；
  - r2 指令明确：Section B 无发现写「无」（不写严重度行）；结论与 Section B 严重度一致（闭集 `INDEPENDENT SCAN: PASS` / `INDEPENDENT SCAN: FINDINGS`）；Section D 给可证伪反例；Section E 给「何种证据可推翻 PASS」条件；
  - r2 派单回执：`06-dispatch-receipts/06-independent-scan-r2.json`；产出件 `04-reviews/06-independent-scan-r2.md`。
