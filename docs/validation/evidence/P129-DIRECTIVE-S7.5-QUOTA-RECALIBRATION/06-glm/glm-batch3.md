## P129 batch3 台账/快照/证据一致性核查结论

**计数：Critical 0 · High 0 · Medium 1 · Low 1 · Info 2**

| 级别 | 位置 | 问题 | 建议修法 |
|---|---|---|---|
| **Medium**（合并 1 条：⑧a 自述计数滞后于磁盘终态） | 报告对：CN `p129-…recalibration.md` L10/L21/L93/L120/L277/L278/L283/L286/L305/L314/L331/L340/L356/L416（EN 同位行） | 磁盘实测：MANIFEST **45** 行 = SHA256SUMS **45** 行 = 磁盘载荷 **45** 件（证据文件总 **47** 件）；artifacts 围栏 **55** 条；回执 **14** 件。报告自述为「43 载荷 / 45 证据文件 / 清单 43 条 / 围栏 53 条 / 回执当前 13 件」。差 2 件 = ⑧a 回执归档件（`04-reviews/08a-documenter.md` + `06-dispatch-receipts/08a-documenter.json`）落盘后未回刷「当前」读数。报告虽多处标注「⑧b 终态重建 / 终态以 ⑧b 审计为准」，但 §13「MANIFEST.md 43 条与 SHA256SUMS.txt 43 条一致（对应 43 件载荷）」在当前盘面即为不实；若 ⑧b 重建遗漏任一处，G8-b/§20 审计将直接矛盾 | ⑧b 终态重建时一次性回刷全部计数（载荷/清单条数/围栏条数/回执件数——batch2/3 与 ⑧b 回执归档后还需再 +2/+1，取回填后实跑值），勿沿用回填前快照 |
| **Low** | `docs/t027/REMAINING_SLICES.md` L3306 / `_EN.md` L3293（文档同步行）；报告 §7.4（CN L266 附近 Neon L1 整改描述） | ① 文档同步行投影「若新增则 ADR max 54→55」已被事实超越：实际新增 **2** 条（ADR-055+ADR-056），`docs/ADR_REGISTER{,_EN}.md` 实测 max = **56**，台账全文无「54→56」字样。② 报告 §7.4 称整改「台账状态行加入 ADR-056 与 ADR max 54→56 口径」——状态行已含 ADR-056，但**无**「54→56」字样，整改描述与台账实文不完全相符（注：报告 §2.1 L33 的「54→55」系停点裁定转录照录，不动） | ⑧b 完成记录按 §19 计划显式写「ADR max 54→56」（台账状态行/完成记录补字样即可，不改 ADR 正文、不改转录）；或修正报告 §7.4 该句措辞，二选一对齐 |
| Info | CN 报告 L74（§3.2 预检行）「留待 ⑨ 终态门禁」 | 含 `待 ⑨` 相邻形态（G6-1 PENDING 家族）。已按 `tools/gates/lib/criteria/g6.js` 实现逐条精确模拟：同块无完成标记（实得/已闭合/✅ 已完成）共现 ⇒ **不判红**，非缺陷 | ⑧b 回稿时顺手改为「⑨ 终态门禁复核」类无 `待` 相邻形态更稳，非必须 |
| Info | 报告 §5/§7.1 已自登记项 | ③ 声明 Info 7 与处置明细 6 项之差、Neon L2/L3 报告说明界限、ADR-056 计数归类待用户裁定——均为报告已如实自登记的既有项，无新问题 | 无需动作 |

**各核查项结论**

1. **台账 P129 段（CN/EN）**：✅ 17 字段双语同构齐全；状态行与裁定一致（五项全采、v1.98 / ADR-055 / ADR-056 已落地、完成记录待 ⑧b）、报告/freedom-list 路径正确、探针 0、`[SLICE]` 非试点、顺延 33 未动、起跑登记（HEAD `f62c9b8` / v1.97 / SELFTEST 849/849 / ci changed=4 / ADR max 54 / OB 164 / DR 23）与 `00-step0/step0-baseline.md` 逐项一致、CN/EN 字段语义一致（唯一 Low 见上）。
2. **报告对 vs 台账/证据**：✅ 审查计数逐一对上归档件（③ 声明 0/0/1/3/7；⑤ r1 0M+2L、r2 `RE-PREVIEW: PASS`；⑥ r1 1M+2L、r2 `INDEPENDENT SCAN: PASS` 无 SEVERITY 行；盲审 1M+0L；Sol r1–r4 = 3M+4L / 4M+2L / 1M+1L / PASS 逐字核实；Neon 0M+3L+3I）；读次数与 14 件回执账目自洽；R/D = 0/0；「batch2/3 ⑧a 后派、⑧b 归档」与实际阶段相符（⑧a 初稿已落盘、06-glm 仅 batch1）；§12 回填槽为「停于 ⑩ 报授权」口径、无假 commit/CI（G2 四字面 0 命中）。
3. **证据包自洽**：✅ MANIFEST 45 = SHA256SUMS 45 = 载荷 45，三集合逐一相等；SHA256 全量复算 **0 失配**；回执 14 件全可解析、六字段（`role/model/stage/startedAt/reason/retryOf`）齐全；`retryOf` 非空 = 1（`06-independent-scan-r2.json`）与报告一致。仅报告自述计数滞后（上表 Medium）。
4. **保护面零改动**：✅ prfrail `git status --porcelain -uall` = 55 条且全部为围栏内路径（6 M + 49 A，全部已暂存、索引=磁盘）；CONTRACTS 对、门表、`schemas/**`、`testdata/**`、`tools/gates/**`、P124–P128 报告/证据包、`DEV_PLAN{,_EN}`、`README.md`、`SECURITY.md`、生产代码零改动；sessbridge 工作树 **0 条**。
5. **artifacts 围栏**：✅ CN/EN 各 55 条、逐字节相等、`<路径>\t<repo>` 格式合规（0 异常行）、ASCII 排序；与变更集**集合完全相等**（无缺、无多余）；G2 四字面 0 命中、G6-4 四形态 0 命中；G6-1 按实现模拟 CLEAN。

**无 High 阻断项；存在 1 条 Medium（⑧b 终态重建时必须回刷的计数自述）与 1 条 Low。**

GLM-BATCH3: FINDINGS
