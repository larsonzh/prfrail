# P121 `S2-SG8-REVALIDATION` 证据包 MANIFEST

- 切片：P121；日期：2026-12-11；性质：S-G8 复验（判定式 false）+ 四反例全量 + 死代码删除。
- 证据根：`docs/validation/evidence/P121-S2-SG8-REVALIDATION/`；配套报告：`docs/validation/s2-sg8-revalidation.md`（+ `_EN.md`）。
- 校验：`SHA256SUMS.txt`（每行 `<sha256>  <相对路径>`；口径照 P118：原始字节哈希，不含 `MANIFEST.md` 与校验件自身；本包载荷 53 件，故校验条目 53）。

## 1 关键结论

- 判定式 `S-G8-unlockable := P1 ∧ P2 ∧ P3` = **false**；S-G8 维持 blocked，本片不宣称解锁。
- ① host-auth 可用性：`exit=0`、`ok=true`、`status=available`、`requestsUsed=1`、DURATION_MS=20821、`profileConfigHash=sha256:a718e384…379a67c`；付费 1、剩 19。
- ② BYOK 四必需键与 `COPILOT_PROVIDER_WIRE_API` 全 `PRESENT=False`、`ProofRail` 凭据 0 ⇒ R-1；③–⑦ 结构性不可执行（fail-closed 归因，P112 §3 / P85 T2/F01 / `docs/SECURITY.md` 信任边界 / 装配零 Identity）。
- 四反例：① 守恒 = 提升腿 `TestP116AclRehearsalWindows` PASS 42.67s、无 SKIP；② 身份回归 = 非提升 19 PASS / 2 SKIP（均因非提升而跳过）+ 提升 A1 两腿 PASS（0.30s / 0.40s，绝不回落）；③ S1 同身份对照 = name/handle 两形态 REFUSED、各 5 项 mutation rights，摘要跨实例不恒等（根因件 `03-ce/ce3/ce3-03-digest-root-cause.md`）；④ 平台等价 = 全部证据件 Windows 本机面。
- 死代码删除：删除面 19（文档注释 4 行 + 函数体 14 + 空行 1）、−906 B；改前 SHA256 `281DDD24B8…` / 改后 `9B41DF1C99…`；gofmt / build / vet / test 全绿（15 包 ok）+ `GOOS=linux` vet 绿。

## 归档条目清单

| 路径 | 字节 | 说明 |
|---|---|---|
| `00-briefing.md` | 11723 | 步骤 0 简报（锚点核对、范围、停止条件） |
| `01-arch/01-arch-design.md` | 22766 | ① 复验执行计划书（七项口径 + 四反例 + 风险 R-1～R-5） |
| `02-impl/deadcode-removal.md` | 7276 | ② 死代码删除交付（范围声明 + 固化 hunk + 改前改后 SHA256 + 验证读数） |
| `03-byok/00-byok-credential-recheck.raw` | 285 | ② BYOK 凭据预检原始捕获 |
| `03-byok/00-byok-credential-recheck.txt` | 1043 | ② BYOK 凭据预检可读件（四键 + WIRE_API 全 False） |
| `03-ce/ce2/ce2-adapters-leg.raw` | 1089 | 反例② 非提升 adapters 腿原始捕获 |
| `03-ce/ce2/ce2-guard-leg.raw` | 2390 | 反例② 非提升 guard 腿原始捕获 |
| `03-ce/ce2/ce2-nonElevated.txt` | 3896 | 反例② 非提升汇总（19 PASS / 2 SKIP 与 skip 归因） |
| `03-ce/ce3/01-guard-probe-source.go.txt` | 2255 | 反例③ guardprobe 探针源码留档 |
| `03-ce/ce3/ce3-00-guard-precheck.raw` | 1362 | 反例③ 首跑原始捕获 |
| `03-ce/ce3/ce3-00-guard-precheck.txt` | 2710 | 反例③ 首跑可读件（name/handle 两形态 REFUSED） |
| `03-ce/ce3/ce3-00b-guard-precheck-rerun.raw` | 1362 | 反例③ 同实例复跑原始捕获 |
| `03-ce/ce3/ce3-00c-guard-precheck-altpath.raw` | 1382 | 反例③ 异路径重建原始捕获 |
| `03-ce/ce3/ce3-01-digest-compare.txt` | 2172 | 反例③ 摘要对照（与 P112 冻结值比较） |
| `03-ce/ce3/ce3-02-samelayout.raw` | 1294 | 主控同布局重建试验原始捕获 |
| `03-ce/ce3/ce3-02b-sameinstance.raw` | 1294 | 主控同实例复跑原始捕获 |
| `03-ce/ce3/ce3-03-digest-root-cause.md` | 3176 | 摘要不恒等权威根因件（观测行含 FileID ⇒ 跨实例结构性不可行） |
| `03-ce/ce4/ce4-platform-check.md` | 3066 | 反例④ 平台等价逐件核对 |
| `03-precheck/01-pinned-cli-recheck.raw` | 187 | 预检 1 pinned CLI 原始捕获 |
| `03-precheck/01-pinned-cli-recheck.txt` | 794 | 预检 1 pinned CLI（SHA256 命中 DR-1 pin） |
| `03-precheck/02-host-auth-credential-recheck.raw` | 293 | 预检 2 host-auth 凭据原始捕获 |
| `03-precheck/02-host-auth-credential-recheck.txt` | 921 | 预检 2 host-auth 凭据可读件 |
| `03-precheck/03-install-source-precheck.raw` | 711 | 预检 3 安装源原始捕获 |
| `03-precheck/03-install-source-precheck.txt` | 1307 | 预检 3 安装源可读件 |
| `03-precheck/04-admin-install-dir-precheck.raw` | 711 | 预检 4 安装目录 ACL 原始捕获 |
| `03-precheck/04-admin-install-dir-precheck.txt` | 1331 | 预检 4 安装目录（admin-owned 只读） |
| `03-precheck/05-connectivity-precheck.raw` | 1357 | 预检 5 连通性原始捕获 |
| `03-precheck/05-connectivity-precheck.txt` | 1754 | 预检 5 连通性（HTTP 200） |
| `03-precheck/compose.ps1` | 5835 | 预检合流脚本 |
| `03-precheck/precheck.ps1` | 3589 | 预检执行脚本 |
| `03-run/01-stdout.raw` | 790 | ① 探针 stdout 原始捕获 |
| `03-run/01-stdout.txt` | 1616 | ① 探针 stdout 可读件 |
| `03-run/02-stderr.raw` | 0 | ① 探针 stderr 原始捕获（空件） |
| `03-run/02-stderr.txt` | 649 | ① 探针 stderr 可读件（空捕获留档） |
| `03-run/03-tester-report.md` | 1919 | ③ 测试回执（TEST: PASS WITH FINDINGS + 主控根因注记） |
| `03-run/ai-install-source-proof.json` | 546 | ① 安装源证明 |
| `03-run/availability.json` | 597 | ① 可用性记录（SHA256 352B04FA…B7945） |
| `03-run/chain-host.json` | 1104 | ① 探针链配置 |
| `03-run/probe-ledger.md` | 1898 | 探针台账（登记 + 结算，付费 1 / 剩 19） |
| `03-run/seven-items.md` | 5608 | 七项口径逐项证据行（四列 + 结构性归因） |
| `04-reviews/05-pre-review-r1.md` | 3640 | ⑤ 预审第 1 读（PRE-REVIEW: PASS WITH FIXES） |
| `04-reviews/05-pre-review-r2.md` | 1668 | ⑤ 复审第 2 读（RE-REVIEW: PASS） |
| `04-reviews/06-independent-scan-r1.md` | 2221 | ⑥ 独立扫描（INDEPENDENT SCAN: PASS，五段原文） |
| `04-reviews/07-blind-review-01.md` | 2479 | 盲审（BLIND: PASS WITH FIXES） |
| `04-reviews/07-final-review-r1.md` | 2308 | ⑦ 终审第 1 读（FINAL REVIEW: PASS WITH FIXES） |
| `04-reviews/07-final-review-r2.md` | 1404 | ⑦ 复审第 2 读（RE-REVIEW: PASS） |
| `05-elevated/README.md` | 2495 | 提升腿说明与预期读数表 |
| `05-elevated/elevated-a1-tests.txt` | 399 | 提升 A1 两腿原文（0.30s / 0.40s，均 PASS） |
| `05-elevated/elevated-guard-test.txt` | 149 | 提升守卫腿原文（PASS 42.67s，无 SKIP） |
| `05-elevated/elevated-summary.json` | 1335 | 提升终态（ok=true / guardExit=0 / a1Exit=0 / skipFound=false / residue 空） |
| `05-elevated/run-elevated.ps1` | 7354 | 提升 runner（守卫腿 + A1 两腿） |
| `freedom-list.md` | 2110 | 执行自由度清单 |
| `input-list.md` | 2588 | 步骤 0 输入清单与关键事实摘录 |

## 2 自描述件

| 路径 | 字节 | 说明 |
|---|---|---|
| `MANIFEST.md` | — | 本清单（自描述件；字节数不入本表以避免自引用；不入归档条目集，与 P118 同口径） |
| `SHA256SUMS.txt` | 5210 | 校验清单（原始字节 SHA-256，条目 53，排除本清单与自身） |

## 3 编码与自洽

- `.md` / `.ps1` = UTF-8 with BOM + LF；`.json` / `.txt` / `.js` / `.raw` / `.go.txt` = UTF-8 without BOM + LF。
- 载荷条目 53 + `MANIFEST.md` + `SHA256SUMS.txt` = 55，与磁盘树逐一对应；校验条目 53（自描述件不入校验，与 P118 同口径）。

## 4 主控亲修件登记（归档复核 · 补充纪律 2026-12-11）

> 迁移 tmp 证据件入库时的归档复核清单：主控亲修过的件逐件列明 + 修复性质；口径见 `freedom-list.md`「主控亲修登记」段。表内修复均在入库前完成，入库后载荷未再改动（`freedom-list.md` 本段登记除外，其校验和已同步重算）。

| 载荷 | 修复性质 | 触发发现 |
|---|---|---|
| `freedom-list.md` | 新增「主控亲修登记」段 | 补充纪律（用户 2026-12-11） |
| `03-run/seven-items.md` | ③ 行根因指针改 ce3-03 + FileID 行号 + 显式措辞 | ⑤ r1 F1（Medium，机械纠错类，不追记 D） |
| `02-impl/deadcode-removal.md` | §1 函数体行数 13→14 | ⑤ r1 F2 |
| `03-ce/ce3/ce3-03-digest-root-cause.md` | 锚点行号纠错；本件创作主体 = 主控 | ⑤ r1 F3 |
| `03-run/03-tester-report.md` | 追加主控覆盖注记（原文逐字不动） | ⑦ r1 L1 |
| `03-ce/ce4/ce4-platform-check.md` | 结论句状态同步（提升腿全绿） | ⑦ r1 L2 |
