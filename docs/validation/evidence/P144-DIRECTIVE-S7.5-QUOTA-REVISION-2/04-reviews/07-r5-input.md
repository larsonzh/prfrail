# ⑦ 终审 r5 输入（收窄复审：只核 R4-01 / R4-02 / R4-03 闭合路径 + 最终 diff）

- 切片：P144 `DIRECTIVE-S7.5-QUOTA-REVISION-2`（§7.5 额度分层第二次修订 · 治理片 docs-only · M · 中高风险 · `[SLICE]` · 探针 0）
- 基线：`HEAD = d2683e61e1921cb549ea24320cbc21be3c1e6e09`；准则 v1.100（2026-12-27）
- 依据：用户 2026-12-28 ⑦ r4 停点裁定（`04-reviews/07-r4-ruling.md`）——R4-01/R4-02/R4-03 主控自执行原位修复（② 不再升级）；⑦ r5 为治理片行 1+4 字面内最后一读（收窄复审；不构成额度例外、不占 OB 号；如实标注「系用户 2026-12-28 裁定、不得作先例」）。
- 本轮范围：只核 R4-01 / R4-02 / R4-03 三项闭合路径 + 最终 diff（自 ⑦ r4 起受跟踪工作树字节未变）；不要求重审全文规则设计。
- 受跟踪工作树自 r4 起未变：`git diff --numstat HEAD` = ADR 对 `+1/-0`、准则对 `+23/-4`、台账对 `+26/-0`（三对对称）；本轮 R4 整改均在证据包内。

## 主控修复内容（2026-12-28）

1. **R4-01（完整三态重取证，缓存操作逐步留痕）**：新建 `04-integration/g4b-guard-counterexample-v2.txt`：
   - probe：`tmp/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/g4b-probe-v2/`（自包含 git 仓库：复制 `tools/gates/**` 101 路径 + base 语料 `docs/probe.md`；`.gitignore` = `tmp/`；`core.autocrlf=false`；基线 commit `ac0d7332d19781617bc880a8a2abe32416299e32`）；
   - **State 1**（缓存目录不存在）：`miss c9a4eabc147e corpus=14`、`changed=0`、`PASS newCjk=0 unknown=[]`、`TOTAL_FAIL=0`、EXIT=0；运行后缓存文件 `c9a4eabc147e589c03d8a8fd9d48a27c782021c3442bc3e1cee669fd82fd86d5.json`（sha256 `302996e8…582e`）生成；
   - **State 2**（`docs/probe.md` 追加单字 `龘`（U+9F98），`git diff --stat` = 1 insertion）：`hit c9a4eabc147e corpus=14`、`changed=1`、`FAIL newCjk=1 unknown=["龘"]`、`TOTAL_FAIL=1`、EXIT=1；缓存条目 sha 不变；
   - **State 3**（`git checkout -- docs/probe.md` 还原至基线字节（sha256 与 State 1 相同）= true；随即 `fs.rmSync(probe/tmp/gates-cache)` 删除缓存目录）：`miss c9a4eabc147e corpus=14`、`changed=0`、`PASS newCjk=0 unknown=[]`、`TOTAL_FAIL=0`、EXIT=0；缓存条目以同名同 SHA 重建；
   - 推导表逐字段给出「缓存操作 → hit/miss / changed / EXIT」的可追溯链；probe 已删除，主仓库 porcelain 未受影响。
   - v1 原文（`04-integration/g4b-guard-counterexample.txt`）保留不改，末尾附「作废注记（2026-12-28，R4-01）」。
2. **R4-02（读数同步）**：`02-directive/directive-revision-record.md`：`directive-changes.diff` 由 `73510` 改为 `74972` 字节；补充节 ADR CN 短哈希尾码 `cad0` → `ad0a`；三份 diff 未改。
3. **R4-03（回执归档与引用更新）**：tmp 12 件派单回执已归档实件至本证据包 `06-dispatch-receipts/`（含 `02-remediation.json`）；`04-reviews/07-r4-input.md` 末行引用更新为已归档实件并标注派单时临时位置（`tmp/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/06-dispatch-receipts/02-remediation.json`）。
4. **刷新件**：`04-reviews/07-r4-findings-disposition.md`（新建）；`04-reviews/07-r4-ruling.md`（新建）。

## 当前读数（2026-12-28）

- `07-input-gates-r5.txt`：tree 仅 G8-a FAIL（预期，待 ⑧a 封包）、index 仅 G5(f) FAIL（预期，未暂存）、ci `TOTAL_FAIL=0`；SELFTEST 849/849。
- 改后哈希（CN / EN）：ADR `8da6169e…ad0a` / `912c3670…edfc`；准则 `75fb5af0…5a11` / `5b8734e0…5794`；台账 `abc2a3a2…f7bf` / `24db30cd…bc4b`。
- 三份 diff 与当前 `git diff HEAD` 同源字节一致（未改动）。
- 证据包 `06-dispatch-receipts/` 现有 12 件回执（01-design、02-remediation、03-fact-check、05-pre-review-r1/r2、06-independent-scan-r1/r2/r3、07-final-review-sol-r1/r2/r3/r4）。
