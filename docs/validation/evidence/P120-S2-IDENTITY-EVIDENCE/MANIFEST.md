# P120 `S2-IDENTITY-EVIDENCE` 证据包 MANIFEST

- 包名 / 证据根：`docs/validation/evidence/P120-S2-IDENTITY-EVIDENCE/`
- 切片：`P120` `S2-IDENTITY-EVIDENCE`；性质：契约修订 + 条件实现（中高风险，M）
- 日期：2026-12-11（起跑 2026-12-10）
- HEAD 锚：`04a0661`（origin/main，`docs: add the v100 checklist snapshot after P119 closes`）
- 提交状态：工作区未提交（⑩ 停点只暂存，不提交、不 push）
- 配套报告：`docs/validation/s2-identity-evidence{,_EN}.md`
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`，两空格分隔；共 21 行 = 归档条目数）
- 编码：包内 `.md` = UTF-8 with BOM + LF；`.txt` = UTF-8 without BOM + LF；全包 CR=false
- 哈希口径：node `crypto.createHash('sha256')` 对 `fs.readFileSync` 的 Buffer 逐字节计算（含 BOM 状态），小写 hex

## 归档条目清单

| 路径 | 字节 | sha256 | 说明 |
|---|---|---|---|
| `00-briefing.md` | 1547 | `985bf32b75c0ce5bd3ffd99977fefb078a64147ff0707cceeeac676cafa9f88b` | 步骤 0 起跑简报（链 / 基线 / 停点 1 五项候选 / 停止条件） |
| `01-proposal/01-proposal.md` | 22407 | `23f951eda0b4e614faaeaf12bfe78bec1472d7b9b743d0f0acf8fd11d08eb015` | ① 前置设计方案书（域与向量扩法推荐、实现波及面、fixtures 波及面、试点与模型确认） |
| `02-stop1-ruling.md` | 2543 | `d91417c4ed38980bbc2159b18fc2f8b74a577cb1dc2e6779d1bb5d9ef10174cc` | 停点 1 裁定转录（用户 2026-12-10 对 a–e 的裁定逐字 + 纪律重申） |
| `03-test/03-tester-report.txt` | 3680 | `e2902949c4cae1c6cfaac533ecc245cb4a63685c564ed87f06031f5b13455aac` | ③ 实测报告全文（TEST: PASS WITH FINDINGS，5 条 Info/Low） |
| `04-reviews/05-pre-review-r1.txt` | 2634 | `277f6aac8cb4607db183611b1d97a47c8839c2e5e1a8916a1876ad47a0cf82f3` | ⑤ 预审第 1 读回执（PRE-REVIEW: PASS） |
| `04-reviews/06-scan-r1.txt` | 2428 | `ed2fefae7bb181ae2a34ff228164468629451cf169a8056716f9a640304d004a` | ⑥ 独立扫描第 1 读（FINDINGS，2 条 Low） |
| `04-reviews/06-scan-r2.txt` | 1640 | `c1e54b204c54d3d7a9d00fa45a3c0fc98ecb0368ff9c4e6e756d1f0e5caf78e4` | ⑥ 独立扫描第 2 读（FINDINGS，1 条 Low：显式 null 绕过） |
| `04-reviews/06-scan-r3.txt` | 1534 | `03858cd8ba1696c30433cd83f88eb6025a36c1554d9f7b04ea2b64113e8ac37b` | ⑥ 独立扫描第 3 读（INDEPENDENT SCAN: PASS，五段全文） |
| `04-reviews/06-blind-review.txt` | 2349 | `7c8c4c48a134a99184d4da445e0aeaedf709da065c7254ae1d5d1bfe8fd29d3c` | 盲审回执（BLIND: FINDINGS；1 High + 1 Medium + 1 Low） |
| `04-reviews/07-sol-r1.txt` | 3073 | `4a170e9b2dbf6a02e88cb7869394e7a4a7aba806a50d740513eddcaecd7be400` | ⑦ 主读第 1 读（FINAL REVIEW: FINDINGS；4 Medium + 2 Low） |
| `04-reviews/07-sol-r2.txt` | 1849 | `4be56f24fc2f3f23e722e310dd2f8b8113e2463003ab83625be54afb3c8a2cf1` | ⑦ 主读第 2 读（RE-REVIEW: FINDINGS；1 Medium + 1 Low） |
| `04-reviews/07-sol-r3.txt` | 1009 | `54c2514badf3f1a5354619f86ca983299ad36112fa12ef69b798e43f506150c4` | ⑦ 主读第 3 读（RE-REVIEW: FINDINGS；1 Low） |
| `04-reviews/07-sol-r4.txt` | 766 | `63b58df5a5b1f2a4da2ca776c7d06ff6bb7ca3ebc8c4ff62979b714e18e26a9c` | ⑦ 主读第 4 读收窄读（RE-REVIEW: PASS；NONE） |
| `04-reviews/07-neon-cross.txt` | 3331 | `305a690c4535e5897283a3a9adfa50c319ab340cdef891f28eecb9362f8c1776` | Neon 交叉复核（CROSS-REVIEW: FINDINGS；3 条 Low） |
| `05-mechanical/gates-selftest.txt` | 82878 | `698075c1105bdcd52131b96ea88dbf0322ecbed849a221662fe80b2e9338b7af` | 门禁自检全文（末行 SELFTEST: PASS 849/849） |
| `05-mechanical/gates-tree11.txt` | 4351 | `87fa186ec0a446caf3da5478412a2d5931a24dd4bb88b59a22337c66b4b8a4ac` | 末轮 tree 门禁读数（changed=12、TOTAL_FAIL=0） |
| `05-mechanical/go-test.txt` | 1149 | `315d18adba3de2e9a3b736f702cf134fc7f4cd169aedf7230b9474688418158e` | go test ./... 终值（15 包 ok、FAIL 0） |
| `05-mechanical/npm-test.txt` | 513 | `5fce8e63705aab9c581d18b601e206f3783ae3fbac2a7c5aa21b2f72645e958c` | npm test 终值（契约套件 4/4 通过） |
| `05-mechanical/verify4-out3.txt` | 1345 | `4c77a08b75c1362e290ef7b9a54741ea5c48c8c45874f872f7d02793525e07d8` | verify-4 终检 JSON（frozen 六锚 true；fixtureCount=157；semanticPin.domainConst=false 已登记） |
| `freedom-list.md` | 1006 | `f825af526f97a1fbcbb0f4687540f628c89975e12f7a7331a51f07aa113f63cf` | 步骤 0 自由度清单（F-1–F-8） |
| `input-list.md` | 1554 | `c386c50240b5c040cc489b004d92c7eb907223f10cd329dbf51a26c32e05ebd4` | 步骤 0 输入清单（14 项输入 + 基线锚点） |

## 自引用与核对口径

- `MANIFEST.md` 与 `SHA256SUMS.txt` 为登记件本身，不进上表；表格条目数 = `SHA256SUMS.txt` 行数 = payload 件数 = 21。
- 三者一致（G8-b）：上表行集、`SHA256SUMS.txt` 行集、包内实际文件集（除两件登记件）逐项对齐；哈希按上表字节列与文件字节重算一致。
- 编码归一在算哈希之前完成：`.md` 补 BOM、`.txt` 去 CR；归一不改内容一字，仅改编码与行尾。
- 与草案的差异（⑧ 定稿实测）：草案列出的 `05-mechanical/gofmt-build-vet.txt` 未落盘，改由 `05-mechanical/gates-selftest.txt` 与既有四项机械件构成 payload；草案的 `verify-4.json` / `gates-tree.txt` 实际落盘名为 `verify4-out3.txt` / `gates-tree11.txt`；以磁盘为准。
