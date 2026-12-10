# P119 ④ 回执转录 · 06-scan-r2.md（⑥ 独立扫描第 2 读 · MAI Code 2 Flash · INDEPENDENT SCAN: FINDINGS）

## Section A
数据来源仅为磁盘原文读取；收窄复核 r1-1 至 r1-6，未扩审全片。

## Section B
- r1-1：已闭合。CN 原文逐字：`带固定豁免声明 - ③ 豁免：<非空理由>（理由的 §13.1.9 例外依据由 ⑤/⑦ 人工核验）`；见 `docs/DELIVERY_DIRECTIVE.md` L774。EN 对应原文逐字：`the reason's §13.1.9 exception basis is verified manually by ⑤/⑦`；见 `docs/DELIVERY_DIRECTIVE_EN.md` L774。实现仅要求非空理由：`const DISPATCH_SKIP_RE = /^-\s*③\s*(?:豁免|exempt)\s*[：:]\s*\S/;`，见 `tools/gates/lib/criteria/g7.js` L1039。

- r1-2：已闭合。实现逐字含 `if (cells.length >= 5) rows.push({ line: k + 1, cells });`，见 `tools/gates/lib/criteria/g7.js` L1085。T187 否定和变异断言已落地，见 `tools/gates/selftest.js` L8680 与 L8687。

- r1-3：已闭合。围栏实现逐字含 `if (/^```/.test(s.trim())) {`、`inFence = !inFence;` 与 `if (inFence) continue;`，见 `tools/gates/lib/criteria/g7.js` L1075。T188 正反例及变异针已落地，见 `tools/gates/selftest.js` L8705 与 L8720。

## Section C
- r1-4：**未闭合，Medium**。
  - **Severity**：Medium。
  - **Location**：`tmp/P119-DIRECTIVE-REVIEW-DISPATCH/06-scan/selftest.txt` L841。
  - **Evidence**：落盘原文逐字为 `SELFTEST: PASS 836/836`；磁盘未落盘 `845/845`。T187/T188 与变异针已存在于 `tools/gates/selftest.js` L719，但旧读数载体未同步更新。
  - **Fix**：更新落盘读数载体并使主控声明与磁盘读数一致为 `845/845`。

## Section D
- r1-5：已闭合。CN 逐字含 `P114–P118 先于 P1.9 登记，按 §11.1 不追溯补加，自下一子片起执行`，见 `docs/DEV_PLAN.md` L222。EN 对应逐字含 `P114-P118 were registered before P1.9 and are not retrofitted per §11.1; it applies from the next sub-slice onward`，见 `docs/DEV_PLAN_EN.md` L223。与 `docs/DELIVERY_DIRECTIVE.md` L304 的新切片生效口径一致。

- r1-6：未闭合（Low）。CN/EN 现行逐字均为 `SELFTEST 820→836`，见 `docs/DELIVERY_DIRECTIVE.md` L144 与 `docs/DELIVERY_DIRECTIVE_EN.md` L144。该行记录的是 P119 v1.96 时点快照；若新读数为 `845/845`，应另行注明后续时点差异，不应按 §11.1 追改 v1.96 历史行。

## Section E
| SEVERITY | Medium |

复核闭集：r1-1/r1-2/r1-3/r1-5 闭合；r1-4 保留 Medium，r1-6 保留 Low 时点差异。

INDEPENDENT SCAN: FINDINGS
