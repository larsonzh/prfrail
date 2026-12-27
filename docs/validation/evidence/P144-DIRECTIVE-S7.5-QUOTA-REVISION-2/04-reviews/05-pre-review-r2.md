# P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2` · ⑤ 预审 r2 报告（deep-reasoner + DeepSeek V4 Pro；1+1 第 2 次）

**审查对象与只读声明**：本报告复核 ⑦ r1 原位整改后、当前磁盘字节上的 P144 准则修订变更面（`docs/DELIVERY_DIRECTIVE{,_EN}.md`、`docs/ADR_REGISTER{,_EN}.md`、`docs/t027/REMAINING_SLICES{,_EN}.md` 六受跟踪文件 + 证据包未跟踪件）。全程只读：未修改任何文件，未暂存/提交/推送；仅执行 node 只读脚本与 git 只读命令（复算 SHA256、重跑 G1-b/G3-a/G4b/G6-4/G6-5/G6-7 与 SELFTEST、重放 gofmt 隔离链、`git diff`/`git status` 比对）。

## 一、逐项核对表

### 1. 修订后准则 CN/EN 双语六形状与门禁（任务 1）

| 核验项 | 实测结果 | 结论 |
|---|---|---|
| 六形状·行数 | 2869 / 2869 | ✅ |
| 六形状·加粗 | 6814 / 6814（= 修订记录"加粗由 6810 增至 6814"） | ✅ |
| 六形状·竖线 | 4981 / 4981 | ✅ |
| 六形状·空行 | 643 / 643 | ✅ |
| 六形状·反引号 | 7826 / 7826 | ✅ |
| 六形状·标题行号序列 | 逐行 `^#{2,4} ` 同位比对漂移 = 0 | ✅ |
| G1-b | 重跑 PASS：CN/EN header=v1.100、last=v1.100、2026-12-27/2026-12-27、rows=101 | ✅ |
| G4b | 重跑 PASS：newCjk=474、unknown=[]、白名单 65 不变 | ✅ |
| G6-4 / G6-5 / G6-7 | 重跑均 PASS（G6-4 无过期字面量；G6-5 34 行 refs 40 全可解析；G6-7 声明 0 无失配） | ✅ |
| §7.5 与 §0.3 v1.100 行一致 | §0.3 v1.100 行 CN/EN 均 148 行、四栏、末栏 = 本片；G1-b 头部=最新行闭环 | ✅ |
| `1+4` 档位与四条销项 | M 档行 863 行 `1（终审）+ 4（复审）` 未变；P144 销项条目 1368 行点名 P133 r4/r5（ADR-060）+ P134 r4/r5（OB-165/OB-166）四条、保留不计数；⑬ 判定行 1349 行在位 | ✅ |

### 2. 新措辞与停点 1 裁定/方案书一致性（任务 2）

| 措辞 | 核对结论 |
|---|---|
| M-03（§7.5 871 行 + C.0bl 2796 行，CN/EN 同） | 「本次挂账四例…**仅以其中 Medium+ 闭合路径佐证新收窄形态**（四例为本次挂账样本，不整轮视为同型、**不替代 §1.7.4 (ii) 的计数真值源**）」：① 与裁定"1+4 为唯一完全覆盖实证轮次的行值"不矛盾（收敛轮次事实与逐轮发现数仍在位）；② 未扩大也未缩小裁定——仅把"佐证对象"收窄为 Medium+ 闭合路径，与 v1.98 先例句式「不整轮视为同型样本」同构；③ 明确保留 §12.4 挂账块为计数真值源，不引入新计数口径；④ 无越界、无歧义 | ✅ |
| L-01（§12.4 ⑬ 行 1349 行，CN/EN 同） | 改为「P135–P143 均属必抽类（不计入按比例分子）」：① 移除"1 次"次数断言，消除 P136 实得 3 次的误读；② 类别断言抽查 P135–P143 九片报告全部成立（P135「盲审（必抽）」；P136 盲审 3 次授权 1 越界 2；P137 盲审 1；P138 盲审 1；P139 盲审件在位；P140/P141「盲审 1 另计 +1」；P142/P143「盲审必抽 1 触身份」）⇒ "P144 为窗口第 1 个非必抽正式切片（1 < 4）⇒ 不抽"推理成立 | ✅ |
| 收窄约束语义 | 第 3/4 次复审适用前提（前轮仍余 Medium+）、收窄输入、档位不得中途升档、超上限升级裁决——四条均未因整改改动 | ✅ |

### 3. gofmt 等价隔离验证链（任务 3，M-01）

| 步骤 | 重放实测 | 结论 |
|---|---|---|
| `gofmt -l .` 原始输出 | 仍列出 `tmp/P135-S2-REAL-DISPATCH-PILOT/{gen,probe}/main.go` 两文件（冻结工作集） | ✅ |
| 作用域命令 `gofmt -l cmd internal tools examples` | 空输出 | ✅ |
| tracked .go 全量 | `git ls-files "*.go"` = 486；盘上字节 SHA256 与 `git show HEAD:<path>` 比对 0 mismatch；`git status --porcelain -- '*.go'` 与 `git diff --name-only HEAD -- '*.go'` 均空 | ✅ |
| 忽略来源 | `.gitignore:11:/tmp/*` 逐文件命中；两文件 mtime 早于 P144 | ✅ |
| base 红态如实登记 | `gofmt-isolated.txt` 结论段明示"不掩盖、不改判 base 结果"；`06-input-gates-r2.txt` 头注与 `06-input-r2.md` §6 均披露 `--skip-base` 跳过原因与原始读数 | ✅ |
| 记录哈希 | `gofmt-isolated.txt` SHA256 = `f84451fb…f9d`，与处置登记 M-01 一致 | ✅ |

### 4. 哈希/字节/形状数字与磁盘实测（任务 4）

| 文件 | 记录值 → 实测 | 结论 |
|---|---|---|
| 准则 CN | 622372 B / `2f762c67…98cb` | ✅ 全等 |
| 准则 EN | 758244 B / `fb55312e…b2a1` | ✅ 全等 |
| ADR CN | 111444 B / `97b0b7ac…e544` | ✅ 全等 |
| ADR EN | 131989 B / `992319d0…bb39` | ✅ 全等 |
| numstat 三对 | 准则 +23/-4、ADR +1/-0、台账 +26/-0 均 CN/EN 对称（G3-a 重跑确认） | ✅ |
| 三个 diff 快照 | `directive-changes.diff` 73184 B、`05-input-changes.diff` 107877 B、`05-input-docs.diff` 73184 B——均与现场 `git diff HEAD` 同源字节全等 | ✅ |
| 处置登记哈希 | `06-independent-scan-r1.md` = `a773997a…930`（H-01）✅；`gofmt-isolated.txt` 见上 | ✅ |
| `05-input-package.md` | 现行 9887 B、BOM=true、CR=0、LF=76（§7 归一记录所载"BOM+LF"性质成立）；§3 V-3/V-10 已改写并指向 §7；§7 编码归一记录（8544 B CRLF→8477 B LF 及两枚回推 SHA256）为历史字节、当前态与其性质一致，最终哈希按 §7 口径留待 MANIFEST（MANIFEST/SHA256SUMS 尚未落盘，与 G8-a 预期 FAIL 及 ⑧a 阶段一致） | ✅ |
| V-2 | SELFTEST 重跑 = `PASS 849/849` | ✅ |
| V-3 / V-4 边界 | `git diff HEAD` 仅 6 个受跟踪文件 + 证据包未跟踪件；`tools/gates/`、门表、CONTRACTS、INSTALLATION、schemas、testdata、README、DEV_PLAN、`internal`/`cmd` 全部零 diff | ✅ |

### 5. r1 `PRE-REVIEW: PASS` 是否仍成立（任务 5）

r1 的全部 PASS 依据已在整改后字节上复验：六形状全等（加粗读数由 6810 更新为 6814 且双侧守恒）、G1-b/G3-a/G4b/G6 全绿、`1+4` 与四条销项/⑬ 行未受损、M-03/L-01 措辞与裁定/方案书一致且无歧义越界、M-01 隔离链闭环且 base 红态未掩盖、M-04/L-02 输入包补记与磁盘一致。**未发现新的 Medium+ 阻断项 ⇒ r1 结论仍成立。**

## 二、阻断发现

**无。** 无 Critical / High / Medium / Low 阻断项。

正文要点（Info 级观察，不构成发现）：① `05-input-package.md` 现行哈希 `050b2e07…` 待 MANIFEST/SHA256SUMS 生成时入账（§7 已声明口径，属 ⑧a 前阶段态）；② `05-pre-review-r1.md` 仍载整改前加粗读数 6810（历史快照，修订记录已标注增至 6814，非矛盾）；③ r1 的 P5R-I1/I2/I3 三项 Info 维持"无需处置"；④ `06-input-gates-r2.txt` 中 G8-a FAIL 与 index 作用域 G5-f FAIL 均为 ⑧a 封包前/未暂存阶段预期态，已在文件中如实标注。

## 三、未覆盖声明

- 未重跑全量 `--all` 门禁三作用域（仅重跑 G1-b/G3-a/G4b/G6-4/5/7 与 SELFTEST）；原始三作用域读数以 `06-input-gates-r2.txt` 为准。
- 未重跑 `go build/vet/test`、npm contracts——依据 ④ `local-validation.txt` 记录与"Go 文件零改动（盘上==HEAD）"的机械证明，不构成缺口。
- 未复算 `05-input-package.md` 归一前 CRLF 历史字节（已被覆盖，不可从磁盘重建）。
- 未核 ⑥ r2 / ⑦ r2 / Neon 交叉（尚未产出，本审查位于其前）。
- 双语等价为 G3(a) 六形状 + hunk 级镜像比对，未做 EN 全文逐句翻译质量审查。

PRE-REVIEW: PASS
