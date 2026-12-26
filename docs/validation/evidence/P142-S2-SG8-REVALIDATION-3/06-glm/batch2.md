# P142 GLM batch2 · 报告对双语镜像比对

- 角色：GLM batch2 协助者（deep-reasoner，只读）。全程仅 read/search：未改任何文件、未写 `tmp/`、未 commit/push。
- 对象：CN 权威 `docs/validation/p142-s2-sg8-revalidation-3.md` / EN 镜像 `docs/validation/p142-s2-sg8-revalidation-3_EN.md`；参照证据按任务清单（③ 核对件、槽位对账件、MANIFEST、SHA256SUMS、r1/r2 围栏源、登记文档对、门禁日志、freedom-list、batch1 归档件）。
- 方法与独立性：无脚本落盘条件，逐行形状以两侧全文并读 + 关键行号同位抽查完成（如两侧 `:49` P1 行、`:141` 勘误行、`:224` r2 围栏 A2 行、`:241-244` 围栏尾部、`:281` GLM-O-1 行均同位）；判定依据限任务给定参照件与磁盘原文，⑤/盲审/⑦/Neon 报告未作判定输入（仅围栏比对使用 r1/r2 归档原件）。

## 核对表

| # | 核对项 | 结论（PASS / FAIL / 观察） | 依据 |
|---|---|---|---|
| 1 | 行数与逐行形状 | PASS | 两侧全文并读逐段对齐：终行同为 ⑧a 初稿注记（474 = 474）；行首结构（`#`/`|`/`-`/空行/围栏）、表格列形逐段一致；`**` 对（真/假/成立/未命中/命中/通过/未通过/未执行/部分 ↔ true/false/holds/not hit/hit/passed/not passed/not executed/partial）与反引号内容逐行对应；artifacts 围栏两侧同构（101 个条目，与 §9 changed=101 相符）；未检出形状失配或黏连 |
| 2 | 章节结构与序号 | PASS | §1..§14 及 3.1-3.4 / 4.1-4.5 / 5.1 / ⑥ r1、r2 逐字转录 / 13 派单表两侧一一对应，无缺节、无重号；§6 审查链表两侧各 20 个环节、§7 发现表两侧各 31 个条目（CN `盲审-M-x` ↔ EN `BLIND-M-x` 等译名一一对应）、§9 门禁表两侧各 14 个条目、§12 表两侧各 6 个槽位、§13 派单表两侧各 17 个环节；未见列数破损或 `||` 黏连 |
| 3 | 语义抽样：§1 / §2 | PASS | 判定式 false（P1 真 / P2 假 / P3 假）、④ 首命中且依据限 ② R-1、即便逐因子全真仅进可重评面、案 B 落点与 CONTRACTS 零改动、OB-167 范围仅 `SeAssignPrimaryTokenPrivilege`——两侧逐句语义等价，无数值一多一少 |
| 4 | 语义抽样：§3.1-§3.4 | PASS（SHA 例外见 B2-F-1） | 因子/反例/推翻条件/七项逐行对照一致；数字与证据一致：payloadLen 1125/815/0/0（对账件 §1）、R 槽 1141 B / L 槽 831 B、pid 3060、state-events 11 条终态 FAILED、`usage.json` `{"calls":2,"tokens":123,"durationMs":5}`、`settledAmountMicros=0` / `unknownReservedAmountMicros=1000`、终局串逐字同 ③；三锚行号 `cli.go:350` / `:364-376` / `:421` / `:535` / `:664` / `:806`、`cli_agent_identity_test.go:259` 与 ③ A1 逐项一致；`s1-exit.md:52` BLOCKED 在盘核实 |
| 5 | 语义抽样：§4 登记表 | PASS | numstat 与落点逐一在盘核实：`INSTALLATION{,_EN}.md` §1.2 标题 `:58` / 空行 `:59` / 段落 `:60` / 直连 `:61` `## 2.`（CN/EN 同构，段落文本与方案书案 B 口径一致，`numstat 3 0` 见 ③ §5.1）；`OB-167` CN/EN 均在 `:1319`、紧接 `:1318` OB-166、CN `**已登记**` / EN `**Registered**`、内容仅 `SeAssignPrimaryTokenPrivilege` + 入库副本路径 + SHA `4CCF8B69…37CE1`；ADR-068 CN `:79` / EN `:80`（含口径修正注记与硬边界）；台账停点 1 裁定 CN `:3706` / EN `:3693`（`+26/-0` 见 ③ §5.1）；DEV_PLAN P142 条目 CN `:247` / EN `:248`（均 `- [ ]` 🔄 态） |
| 6 | 语义抽样：§5 / §5.1 | PASS | payload 87 件、完整包 89 件与 `SHA256SUMS.txt` 行格式（`<64 位小写 hex>  <相对路径>`、升序）实测相符；四处瑕疵 (i)–(iv)、rerun6 残留与 rerun7 基线口径、probe 更名（5023 B、SHA `2E08FB5F…732F6`）、34→32 去重、对账件 `11453 B` 初验时点（③ `:103` 原文在位）、⑥ r2 `…CBV?` 勘误（真值与 §3.1 应取值同串）、freedom-list F-11 起 `:17` OB-37 旧口径被裁定替代——逐条与证据一致 |
| 7 | 语义抽样：§7-§9 / §11-§14 | PASS | §7 处置叙述与 ⑦/Neon 整改记录语义一致；§8/§11 额度口径两侧一致（① 1/2 · ② 6 · ③ 1 · ⑤ 1/2 · ⑥ 2/3 · 盲审 1 另计 · ⑦ Sol 3/3 + Neon 1/1 · 回执 ⑧a 时点 17 件）；§9 读数与 `05-gates` 日志逐项一致（15 包 `ok` + 4 个 `[no test files]`；`internal/adapters 302.261s` / `internal/console 39.486s`；c6slot 280.649s / 37.297s；contracts tests 4 / pass 4 / fail 0、duration_ms 1371.5761；`SELFTEST: PASS 849/849`）；05-gates 9 件、回执 17 件（另 08-docs-a 为 ⑧a 后新增、⑧b 定稿重建口径相符） |
| 8 | ⑥ r1 围栏逐字性 | PASS | 与 `04-reviews/06-independent-scan-r1.md` 逐段一致：Section A 标题后空行、Section B 长 discovery 行（含 `probe-main.go` → `probe-main.raw.txt` 表述）、C/D/E 各 bullet、末行 `INDEPENDENT SCAN: FINDINGS`；CN/EN 两份围栏彼此同文 |
| 9 | ⑥ r2 围栏逐字性 | PASS | 与 `04-reviews/06-independent-scan-r2.md` 逐段一致：Section A 无空行、`(no findings)`、C 段 8 条 bullet（含 `…CBV?` 原样保留）、D 段、E 段末两条、末行 `INDEPENDENT SCAN: PASS`；`A2 哈希已订正` 行与源件 `:12` 逐字同（grep 交叉验证）；CN/EN 两份围栏彼此同文 |
| 10 | 相对链接与目标存在性 | 观察（B2-O-2） | 报告对内无 `](evidence/…` 形态的活链接：全对仅 6 处 markdown 链接，全部位于 r2 围栏内（仓库根相对、代码块内不渲染）；§5/§7 以反引号路径引用证据，目标全部存在（02-stop1-ruling、对账件、③ 报告、r1/r2、MANIFEST、SHA256SUMS、freedom-list、9 件门禁日志、17 件回执、batch1 归档件均亲读或在清单/哈希表在册） |
| 11 | 事实一致性（SHA256 片段） | FAIL（B2-F-1） | §3.1 锚 SHA 与证据包真值不符，详见发现表 |
| 12 | 只读纪律 | PASS | 全程未改文件、未写 tmp、未 commit/push；本报告为待归档正文 |

## 发现表

| 编号 | 级别 | 位置 | 说明 |
|---|---|---|---|
| B2-F-1 | Medium | 报告对 §3.1 P1 行（CN `:49` / EN `:49`） | 锚 SHA 记为 `6B601A2A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333`（66 个十六进制字符、多写 `2A`），与真值 `6B601A2AC14BADEA04B641B1F07DB7AEB3687C5CB7E63E45C979796AB82A2333` 矛盾——真值由 `SHA256SUMS.txt:31`（policy-anchor.json）、③ A2（blindfix 订正后）、方案书 `:175`、对账件 §1/§4 复制表共同锚定；并与本报告 §5.1 勘误行（`:141`「正确 64 字符值…核对以该值为准」）自相矛盾。CN/EN 两侧同串，镜像形状不受影响；该 66 字符串与整改前快照（`05-input-changes*.diff` `:3395` 保留的旧 A2 期望串）同形，疑为缩写形 `6B601A2A…A2333` 展开时沿用了旧快照串。其余锚字段（`identityWriteProof` 71 字符、`managedWriteProofShape=creation`、533 B）均与证据一致。建议 ⑧b 以 64 字符真值订正 §3.1（CN/EN 同步） |
| B2-O-1 | Info（观察） | §7 GLM-O-1 行（CN/EN `:281`） | 括注「本报告 §3.4 采用 `:276` / `:2005` 定位」与实文不符：全文检索 `:276`/`:2005` 仅命中 GLM-O-1 行本身，§3.4 七项表无此锚（该锚在 ③ 报告 §3）。定位归属表述失准，语义无损 |
| B2-O-2 | Info（观察） | §7 Sol-r2-L-5 行 | 「本报告 §5/§6/§7 提供从 `docs/validation/` 出发可解析的相对链接（`evidence/...`）」按字面未兑现：报告对无 `evidence/...` 形态的 markdown 链接，路径引用为反引号内联码（证据根全路径 + 证据根相对片段）；引用目标全部存在、可经证据根解析。属措辞与实现形态的偏差，非目标缺失 |
| B2-O-3 | Info（观察） | §3.2 反例①（同表述见于 §7 Sol-r1-H-1 行、§8.4） | 判据头部写作「受保护域任一 mutation right 获授」并标注「P114 §4 原文」；P114 `:69` 原文为「给受管主体授予任一 mutation right ⇒ REFUSED、零 dispatch」——尾部「⇒ REFUSED、零 dispatch」逐字一致（H-1 整改核心已恢复），头部为改述，「受保护域」不见于 P114 §4；语义等价，但「原文」标注在该头部短语上非逐字 |
| B2-O-4 | Info（观察，对账件侧） | 对账件 §4（非报告对） | 对账件写 dacl「原文以 `D:\` 前缀起」，`acl-baseline.json:15` 实文为 `D:(D;;DCLCDTCRSDWDWO;;;S-1-5-21-…)`；报告对 §7 Sol-r3-R3-3 行（CN/EN）写 `D:` 与实文一致——笔误在对账件侧，报告对正确 |

## 补充说明（不构成 FAIL）

1. 围栏逐字性为 read 级比对 + 特征行 grep 交叉验证；源件按仓库约定带 BOM，围栏内容不含 BOM，与「去 BOM 后逐字节一致」声明口径相符，未检出内容级差异。
2. `06-glm-batch1.json` CRLF 归一、SHA256SUMS 原始字节哈希等纯字节级声明未重算（无脚本落盘条件），以清单在册与对账件复制核对表（32/32 相等）为间接佐证。
3. 08-docs-a.json、GLM batch2/batch3 产物为 ⑧a 定稿后新增，与报告「⑧a 时点」计数及 ⑧b 定稿重建口径相符，不计偏差。
4. B2-F-1 为 batch2 首报：batch1（判定式/门表/台账面）与在链审查均未覆盖该 §3.1 哈希串的展开形态。

GLM-BATCH2: FINDINGS
