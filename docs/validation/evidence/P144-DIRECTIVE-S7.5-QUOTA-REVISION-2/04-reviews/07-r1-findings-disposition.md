# ⑦ 终审 r1 发现与处置登记（GPT-6.2 Sol · Max）

- ⑦ r1 报告：`04-reviews/07-final-review-sol-r1.md`（结论 `FINAL REVIEW: FINDINGS`：High 1 / Medium 4 / Low 2）。
- 处置口径：全部原位整改（片内可闭合，不触停点条件 ①③④⑤⑥⑦；停点条件 ②「⑤⑥⑦ 报 Medium+ 且原位重跑后未清零」由 ⑦ r2 复判）。

| 编号 | 级别 | 摘要 | 处置 | 证据 / 复核位 |
|---|---|---|---|---|
| H-01 | High | ⑥ r1 Section B 含 Low 行但结论为 PASS，逐字转录将触 G7-f | ⑥ r1 登记无效（原文保留，SHA256 `a773997a715190d914e9bc3cd2e3b08dc09fd152f5f2c1d42fe65d840c9d7930`）；按 §7.2.2 在额度内重发 ⑥ r2（盲态输入、契约完整） | `06-independent-scan-r1-invalid-note.md`；`06-independent-scan-r2.md`（待落盘） |
| M-01 | Medium | `gofmt -l .` 列出冻结的 gitignored P135 工作集两文件，base 门禁红态未消 | 保持 P135 冻结、不掩盖 base 红态；按 P142/P143 先例做等价隔离验证并留原始读数：作用域命令空输出、486 个 tracked `.go` 全量 gofmt 空、盘上字节 == HEAD（0 mismatch）、`git status/diff -- '*.go'` 空；未触及任何 Go 文件 | `04-integration/gofmt-isolated.txt`（SHA256 `f84451fbedf35444169d72880a49eb7f3abdb7fc7d46e510b10e9c425ca00f9d`） |
| M-02 | Medium | ⑥ r1 非盲（读了 ⑤ 清单）；⑦ r1 也附读 ⑤⑥；⑥ D/E 缺可证伪性；修订后门禁原始读数未随输入就绪 | ⑥ r2 改盲态输入（`06-input-r2.md`，不含前序审查结论）；物化当前门禁原始读数 `06-input-gates-r2.txt`；指令要求 Section D/E 可证伪；⑨ 另做 A12 正反例实验（「前轮无 Medium+ 不得开第 3/4 次」与「归零不改史」） | `06-input-r2.md`、`06-input-gates-r2.txt`；⑨ 日志（待落盘） |
| M-03 | Medium | §7.5 校准段与 C.0bl 实证行「全部为…」过度概括（P133 r5 另核类级整扫与新类别；P134 r5 明列 L1/L2） | 已原位改双语措辞：本次挂账四例；仅以其中 Medium+ 闭合路径佐证新收窄形态（四例为本次挂账样本，不整轮视为同型、不替代 §1.7.4 (ii) 计数真值源）；`1+4` 与四条销项不变；六形状复算全等（加粗 6814） | 准则第 871 行 / 附录 C.0bl 第 2796 行（CN/EN 同）；`02-directive/directive-revision-record.md` |
| M-04 | Medium | V-3/V-10 断言弱：`ls-tree` 为 blob ID；numstat 不含未跟踪；G6-7 不识别 P144/ADR-070 | 已补口径：`05-input-package.md` §3 V-3/V-10 行改写 + §7 补记（基线/交付字节逐路径 SHA256、新增/删除/未跟踪路径核对、内容断言双侧；G6-7 不作完整性判据） | `05-input-package.md` §3/§7 |
| L-01 | Low | ⑬ P144 判定行「均为必抽盲审 1 次」易误读为实得轮数（P136 实为 3 次） | 已改双语为「P135–P143 均属必抽类（不计入按比例分子）」；报告 §7 记录 P136 实得 3 次（不追改冻结报告） | 准则第 1349 行（CN/EN 同） |
| L-02 | Low | 输入包编码归一后缺修后字节证据 | 已复测并补记：原无 BOM+CRLF（编码形态及换行计数与 ⑥ r1 I-01 的 BOM=0、CR=70、LF=70 一致；8544 字节与历史 SHA256 `bb38dfa0715a3f34cdda7d2710648cadc86f4386d89d7c431588040cee22becf` 为回推读数、未获独立印证）→ 现 BOM+LF（8477 字节，SHA256 `f019d0a7e7990f6ff5a31a1b0306d9f281b79bf36494b09a10ec26a7e7adf9e9`），仅归一不改正文；最终哈希见 MANIFEST | `05-input-package.md` §7 |

## 复核链条

- ⑤ r2：对修订后字节的预审复核（`05-pre-review-r2.md`）。
- ⑥ r2：盲态独立扫描（`06-independent-scan-r2.md`）。
- ⑦ r2：Sol 复审（`07-final-review-sol-r2.md`）；若仍余 Medium+ 则按预设 ⑦ r3 收窄复审；其后 Neon 交叉 1（`07-cross-review-neon.md`）。
- ⑨：按 `05-input-package.md` §7 口径补齐 M-04 原始读数与 A12 实验。
