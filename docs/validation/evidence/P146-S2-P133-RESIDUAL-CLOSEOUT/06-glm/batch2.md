GLM-BATCH2: PASS

GLM batch2（只读审查）· P146 `S2-P133-RESIDUAL-CLOSEOUT` · 2026-12-29
审查对象：报告对 `docs/validation/p146-s2-p133-residual-closeout{,_EN}.md`、证据包
`docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/`、代码事实
`tools/agent-probe/s2-acl/Set-P133AdmissionState.ps1` /
`internal/adapters/p133_admission_proof_windows_test.go`（另核 `p116-acl-lib.ps1`）。
基线：HEAD = origin/main = `b9ad6658c864de887225e1dd1d37ddbb224fb988`（rev-parse 实测相等）；
索引 = 工作区（porcelain 无未暂存改动，另有 05-gates 9 件未跟踪）。本审查全程只读，
唯一写入件为本文件（UTF-8 无 BOM + LF）。核对方法：node 机械脚本（六形状计数、围栏
逐字节比对、git status 对照、SHA256 实算、证据原文行级摘录），非肉眼判断。

## 1 双语镜像机械核对 — PASS（数值全等）

| 指标 | CN | EN | 结果 |
|---|---|---|---|
| 行数（split 计，含尾随换行空元素） | 285 | 285 | 相等 |
| 物理 LF 字节 | 284 | 284 | 相等 |
| 标题行号与级别（25 条序列） | 1:1, 2:8/15/22/33/42/50/76/80/83/94/103/110/148/155/167/173/183/194/216, 3:52/71/112/140/196 | 同左 | 逐行同位相等 |
| `**` 计数 | 23 | 23 | 相等 |
| `|` 计数 | 400 | 400 | 相等 |
| 空行数 | 43 | 43 | 相等 |
| 反引号计数 | 502 | 502 | 相等 |
| BOM / CR | 1 / 0 | 1 / 0 | 相等 |

- `artifacts` 围栏：两侧起始行均 218，围栏内容逐字节相同 = true。
- `sixstage` 围栏：CN/EN 逐字节相同；与 `04-reviews/06-independent-scan-r1.md` 自
  `## Section A` 至末行 `INDEPENDENT SCAN: PASS` 的原文逐字一致（围栏内容 4062 B =
  原文 4061 B（LF、无 CRLF）+ 围栏结构性末换行 1 B）——原文未改写。围栏内 `INDEPENDENT
  SCAN: PASS` 出现 2 次（Section A 体内 + 末行）系 ⑥ 原文本然，⑧a tree 读数
  `PASS G7-f sixstage transcript contract :: 2 changed fence(s) complete`（修订版判据）。
- 关键 token 计数 CN/EN 全等（38 项抽查全过）：M-1 9/9、M-2 9/9、M-3 9/9、L-1 22/22、
  F-6 4/4、XR-1 6/6、XR-2 2/2、XR-3 5/5、XI-1 4/4、XI-2 1/1、XI-3 4/4、
  CRED_TYPE_GENERIC=1 4/4、LegacyGeneric:target= 3/3、N-2a 4/4、N-2b 13/13、N-3 6/6、
  N-4 17/17、runRoot 6/6、R-8 6/6、ADR-072 5/5、b9ad665 2/2、+127/-2 2/2、+494/-87 2/2、
  125 7/7、157 2/2、849 3/3；八条结论行 token（PRE-REVIEW / TEST: PASS WITH FINDINGS /
  INDEPENDENT SCAN: PASS / BLIND REVIEW: PASS / RE-REVIEW 系列 / CROSS-REVIEW: PASS /
  GLM-BATCH1: PASS / TOTAL_FAIL=0）计数全等。

## 2 内容事实核对（报告 §1–§14 vs 证据包/磁盘） — PASS（1 Low 见 §5）

- §1/§13 基线与环境：HEAD = origin/main = `b9ad6658…` 实测相等；准则文件头
  `版本：v1.100。日期：2026-12-27` 实测一致。
- §2 停点 1 裁定：`02-stop1-ruling.md` 原文含 a–e 全采、R-1 = 案 A、
  `LegacyGeneric:target=` 前缀归一硬锚（「本裁定补充」）、绑定拒绝串建议措辞逐字、
  R-8 维持并登记销项、runRoot 维持不校验、⑦ 预设（Sol Max 1 终审 + 2 复审 + Neon Extra
  High 1，低于 §7.5 M 档行 1+4 字面、OB-37 元规则 ADR-072、不得作先例）、盲审必抽 1
  （「身份」触发词、⑦ 前、不附清单、Codex 常规档）、管线顺序、停于 ⑩ 报「N commit + N
  push」同轮授权（仅 origin SSH、绝不 gitee）——报告 §2 转录一致。
- §3 实现事实（代码直查，非转引）：
  - Gate 1：setter :1618 `Test-P116Elevated`（lib :94 定义）；提升拒绝串 setter :1620/:1623
    = lib :115 = 测试常量 :48 逐字守恒。
  - Gate 2：setter :507 `CRED_TYPE_GENERIC = 1u`（:506 注释 wincred.h 1 vs DOMAIN_PASSWORD 2
    ——勘误落实）；:509 `LegacyGenericTargetPrefix` + :556-557 StartsWith(OrdinalIgnoreCase)
    + Substring 只剥一次；:508 目标常量 `proofrail/agent-runner`；:541 UserName 与
    subjectAccount OrdinalIgnoreCase；绑定拒绝串 setter :1628/:1631 = 测试常量 :49 逐字；
    `CredRead` 全文件仅出现在「never CredRead」注释（仅枚举）；:517 枚举失败 fail-closed。
  - witness：11 字段闭集 setter :1486-1489 未变；写门交叉核对 :1630（managedTokenBound）。
  - 测试：:915 `installAllowed := elevated && boundOK` 条件化；:443/:466 拒绝 helper；
    :456 `ok=false` 断言（F-2 闭合）；:1619 `t.Skipf`（F-1 闭合）；:2613 N-2b、:2640 N-4、
    :2751 子测失败门（M-2 闭合）；首写读回在盘（M-3 闭合）；:1488/:1723 临时残留零 Glob 断言。
- §4/§9 机械读数 vs 证据文件：gofmt 仅 `tmp/P135…` 两文件；build / vet / c6slot vet /
  Linux vet（`./internal/...`）exit 0；contracts 4/4；`go test` 15 包 ok / 0 FAIL；
  gate-tree `changed=21`、`TOTAL_FAIL=0`；integrity `PROTECTED_BASELINE_MATCH=true`、
  `P133_EVIDENCE_FILES=125 DIFFS=0`、`SCHEMAS_JSON=38`、`TESTDATA_CONTRACTS_FILES=17`、
  `ENCODING_SCANNED=21 VIOLATIONS=0`、`GOFMT_SLICE=""`；PS parser `parseErrors=0`；
  SELFTEST 基线 849/849（05-gates/selftest-final.txt 同值）——逐项相符。
- §5 零改动与哈希：六个保护面哈希（s1-exit 对 / CONTRACTS 对 / DIRECTIVE 对）与磁盘实算
  全六逐字相等；`tools-gates-baseline-sha256.txt` = 101 项；`p116-acl-lib.ps1`、生产 Go
  读取面、`schemas/`、`testdata/contracts/` 均不在 git status（零 diff 实证）；numstat
  实测 setter +127/-2、测试 +494/-87（索引 = 工作区）；编码：报告对 BOM=1/CR=0，setter
  BOM=1/CR=0/LF=1727，测试 BOM=0/CR=0/LF=2807——与 §5 声明一致。
- §6 审查链与逐字转录：⑥ 围栏与原文件逐字节一致（§1）；③ `TEST: PASS WITH FINDINGS`
  （F-1..F-6 在盘）；⑤ `PRE-REVIEW: PASS`（L-1..L-4 / I-1..I-6 在盘；I-6「③ 原文入库」
  已由 03-verify/tester-report-r1.md 归档闭合）；⑦ Sol r1 `FINAL REVIEW: FINDINGS`
  （M-1/L-1）→ r2 `RE-REVIEW: FINDINGS`（M-2/M-3/L-1 尾项）→ r3 `RE-REVIEW: PASS`
  （「额度已用尽」自述一致）；Neon `CROSS-REVIEW: PASS`（无 Medium；XR-1..XR-3 Low /
  XI-1..XI-3 Info 逐条在盘）；盲审 `BLIND REVIEW: PASS`（无 Medium+）；GLM batch1
  `GLM-BATCH1: PASS`（0 findings、3 备注——报告 §7.1 GLM 行备注转录一致）。
- §7.1/§7.2 残余与 UNCOVERED 未弱化：F-6 同用户预植入、XR-1 `CredEnumerateW` Win32 堆层
  载入 Generic blob 且 `CredFree` 不清零（应用层未解引用）、XR-2 any-match vs 生产
  `CredReadW` exact-match、`-Clear` 无提升门（L-4，P133 既定）、witness 两条复检防御性
  不可达、生产 Go 读取面零改动 ⇒ 不防御同用户绕过 setter 直接写状态文件（不得夸大）、
  N-2a 以 CI 实际日志定性（不预设 CI 必为非提升；§12 CI 结论行同口径）、N-2b/N-3/N-4
  需用户提升会话按 P133 `05-elevated/run-elevated.ps1`、`CredEnumerateW`/Add-Type
  故障注入未覆盖——均与 ③⑤⑥⑦/Neon/盲审原文对应，无删改、无新增强化措辞。
- §8/回执：15 份回执、每份恰含六字段（role/model/stage/startedAt/reason/retryOf）；
  各回执 model 与 §6.1/§13 表逐行一致（DeepSeek V4 Pro / DeepSeek V4.1 Flash /
  MAI Code 2 Flash / GPT-5.3-Codex / GPT-6.2 Sol / Gemini 4 Neon / GLM-5.3-Flash）；
  表内「Max」「Extra High」档位标注来源 = 停点裁定原文（回执 schema 无档位字段，不冲突）；
  「GLM ×3（batch1 PASS，batch2/batch3 在 ⑧b 前补入）」与当前状态一致。
- §10/§11 登记：DEV_PLAN.md P146 行在盘；ADR-072 在盘（含 `type=2` 笔误 + wincred、
  XR-1..XR-3 区间写法、UNCOVERED N-2a..N-4、fix2/fix3、RE-REVIEW、CROSS-REVIEW、盲审、
  残余、前瞻、OB-37、不得作先例、99% 预算背景）；`cjk-newwords.txt` / `g6-whitelist.txt`
  不在 git status（未扩白名单实证）；REMAINING_SLICES.md P146 小节在盘（+26 行双侧对称）。
- §12/§14：停于 ⑩ 报授权、未提交未推送（HEAD 仍 = 基线 commit、origin/main = HEAD）。

## 3 结构门 — PASS

- `版本：` 行：CN 0 / EN 0（应为 0，满足）。
- G6-4 禁用形态：`\d{2,}\s*行` 两侧各命中 4 行（CN/EN L85–L88，各 9 处 match、合计 18 处；
  形态如 `第 1634 行`/`第 113 行`/`第 477/517/527/541/551 行`/`第 1483/1621 行`）；
  `\d{2,}\s*个?\s*文件` 与 `共\s*\d{2,}` 两侧均 0 命中。全部命中行均位于 `sixstage`
  逐字转录围栏内：`tools/gates/lib/criteria/g6.js` v1.76（P93）scope sub-rule 明文豁免
  CLOSED `sixstage` transcript fence（`sixstageExemptSet`，与 G7 同源解析、fail-closed：
  UNCLOSED 围栏不豁免、缺 Section A–E 顺序的装饰性围栏不豁免）。⑧a tree 自检读数：
  `PASS G6-4 expiring literal :: no expiring literal on added lines (scanned 560,
  fence-exempt 66)`（tmp/_gate-check.txt）。
- `||` 表格拼接：CN 0 / EN 0；G1-a 读数 `no || on added rows` PASS（同上读数文件）。
- `§` 引用可解析：全文引用闭集 = {§7, §7.7, §11.2}（CN/EN 同集）。§7 → 本报告
  `## 7 残余、未覆盖与边界登记`；§7.7 → 准则 `### 7.7 残差治理（A11 / A12）`（正文含
  「必抽盲审：切片触及所有权 / 停机 / 身份语义时，⑦ 之前追加 1 次盲审」，与裁定
  「命中『身份』触发词 ⇒ 必抽 1」语义一致）；§11.2 → 准则 `### 11.2 回写口径`。
  三者均可解析。

## 4 artifacts 围栏 vs `git status --porcelain=v1 -uall` — PASS（含 1 Info）

- 围栏 65 行全部 `repo`、排序正确（sorted = true）、CN/EN 逐字节相同。
- status 非 tmp 路径 74 条；`in fence not in status` = 0（围栏 ⊆ status）；
  `in status not in fence` = 9 条，全部为 `??` 未跟踪的
  `docs/validation/evidence/P146-S2-P133-RESIDUAL-CLOSEOUT/05-gates/*-final.txt`
  （build / contracts / gofmt / gofmt-slice / selftest / test-default-all / vet /
  vet-c6slot / vet-linux）。
- Info（⑧b 定稿刷新，不阻断）：05-gates 9 件尚未并入围栏 / MANIFEST / SHA256SUMS
  （当前载荷 53 = MANIFEST 表行 53 = SHA256SUMS 行 53，恰不含 MANIFEST 与校验件自身）。
  与报告 §1「⑧b 定稿重算」、§9「⑨ 终态读数见 05-gates/，并在 ⑧b 回填本节」、
  §11「⑧b 定稿时再次重算」的声明一致，属预期中间态；⑧b 须围栏补行 +
  MANIFEST/SHA256SUMS 重算 + §9 回填（届时围栏行数由 65 增至 74）。

## 5 发现清单（0 Critical / 0 Medium / 1 Low / 3 Info）

| # | 级别 | 位置 | 描述 | 建议 |
|---|---|---|---|---|
| GLM-1 | Low | 报告 §7.1 ③ F-6 行 | 级别转录漂移：证据 `03-verify/tester-report-r1.md` F-6 级别格为 `Info / 残余`，报告写 `Low/残余`。残余实质未变（两处均登记为残余、§7.2 未弱化、非提升仍被 Gate 1 拒），但报告呈现的严重级别与其引用源不一致 | ⑧b 定稿时对齐为证据原文级别，或在该行注明升档理由 |
| GLM-I1 | Info | §14 围栏 / 证据包 | 05-gates 9 件未进围栏/MANIFEST/SHA256SUMS——⑧b 定稿刷新预期态（见 §4） | ⑧b 一并处理 |
| GLM-I2 | Info | §9 ⑨ 行 | ⑨ 终态读数尚未回填（05-gates 已落 9 件、selftest-final 849/849 与基线同值；tools-gates「改后比对」与 integrity 复跑件尚未见于 05-gates） | ⑧b 按 §5/§9 声明补齐 |
| GLM-I3 | Info | ⑧a tree 读数 | ⑧a 自检 G8-a/G8-d 计 55 path(s)（当时证据树尚无 05-gates）；并入后为 64 件 | ⑧b 重跑自然覆盖，无需动作 |

## 6 结论

- 双语镜像：行数 / 标题位 / 加粗 / 竖线 / 空行 / 反引号六形状全等；artifacts 围栏逐字节
  相同；sixstage 围栏与 ⑥ 原文逐字一致。
- 内容事实：§1–§14 断言与证据包/磁盘一致；审查链五层结论行、F/L/M/XR/XI 清单、勘误、
  硬锚、回执六字段、保护面哈希、numstat 全部实证相符；未发现残余弱化、CI 预设、
  生产读取面防御夸大。
- 结构门：`版本：` 0；G6-4 命中全部位于豁免的 sixstage 转录围栏（门禁读数 PASS）；
  无 `||`；§ 引用闭集可解析。
- 围栏 vs git status：子集关系成立；9 条差集全部为 ⑨ 追加中的 05-gates 件（Info，⑧b 刷新）。

GLM-BATCH2: PASS
