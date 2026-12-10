# P119 `DIRECTIVE-REVIEW-DISPATCH` 证据包 MANIFEST

- 切片：P119；日期：2026-12-10；性质：§7.5 审查与派单纪律修订（治理片，M-L）。
- 证据根：`docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/`；配套报告：`docs/validation/directive-review-dispatch{,_EN}.md`。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`）；包内 `.md` 一律 UTF-8 with BOM + LF。

## 1 关键结论

- 六项义务全部落盘：§7.5「额度分层被突破后的修订触发」段 + 三条派单纪律（派单表缺件结构缺陷判 / G7-g ③ 派单存在性判据 / 子代理结果正文落盘）+ §1.7.5 停点代裁禁令 + 审计形态证据规则（记录态）+ DEV_PLAN 产品任务口径与 P1.9 + OB-158 与同类额度例外处置块；版本 v1.95→v1.96（附录 C.0bh）。
- G7-g 判据实现：四态 + 全文读取面 + 五列行 + 围栏感知（行与标题双侧）+ 双语豁免别名；selftest 820→**849**（T180–T189 与五枚 load-bearing 变异针）。
- 审查链：⑤ V4 Pro 1+1（r2 `RE-PREVIEW: PASS`）；⑥ MAI 3 读（r3 `INDEPENDENT SCAN: PASS`）；⑦ Codex 常规档 1+2（r2 `RE-REVIEW: PASS`，额度余 2 未用）；③ 实派 2 次（初测 + ⑦ 整改刷新，G7-g 首判自证）。

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 10529 | 起跑消息逐字原文（步骤 0 遗漏、⑨ 前自愈补落，见报告 §3 偏离登记 D-1） |
| `01-proposal/01-proposal.md` | 34228 | ① 方案书 v0.1（六项义务落点 + G7-g 判据设计 + 停点 1 十项裁定请求） |
| `03-tester/03-tester-report.md` | 16598 | ③ 测试报告（最终快照 849/849，T180–T189，报告头被测文件哈希） |
| `04-reviews/05-prereview-r1.md` | 7462 | ⑤ 预审第 1 读回执（V4 Pro，`PRE-REVIEW: FINDINGS`：1 Medium + 3 Low + 3 OBS） |
| `04-reviews/05-prereview-r2.md` | 3209 | ⑤ 预审第 2 读回执（V4 Pro，`RE-PREVIEW: PASS`） |
| `04-reviews/06-scan-r1.md` | 3062 | ⑥ 独立扫描第 1 读回执（MAI，`INDEPENDENT SCAN: FINDINGS`：1 High + 3 Medium + 2 Low） |
| `04-reviews/06-scan-r2.md` | 2567 | ⑥ 独立扫描第 2 读回执（MAI，`INDEPENDENT SCAN: FINDINGS`：r1-4/r1-6 未闭合） |
| `04-reviews/06-scan-r3.md` | 1889 | ⑥ 独立扫描第 3 读回执（MAI，`INDEPENDENT SCAN: PASS`） |
| `04-reviews/07-final-r1.md` | 4164 | ⑦ 终审第 1 读回执（Codex，`FINAL REVIEW: FINDINGS`：2 Medium + 1 Low） |
| `04-reviews/07-final-r2.md` | 4943 | ⑦ 终审第 2 读回执（Codex，`RE-REVIEW: PASS`：三闭合、无新 Medium+） |
