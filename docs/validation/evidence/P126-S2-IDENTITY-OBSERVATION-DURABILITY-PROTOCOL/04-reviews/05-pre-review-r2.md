复审材料已全部核对完毕（磁盘原文、修订记录、contracts.diff、快照、准则 §11.1/§11.3/§13.1.18），并以只读命令独立复核磁盘真相。以下为 ⑤ 预审复审 r2 结论。

---

## P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL · ⑤ 预审复审 r2

### 1. 复审重点逐项核验（磁盘原文为准）

**① A2 接入语义（聚焦点 1）— 达标**
- CN `:231`：「只有能独立确认本次装配未接入身份观测域时，才可仅按四槽域对证；本次适用接入时必须封存身份观测摘要，复验时摘要缺失、不可重建、不一致或无法确认接入状态，一律失败关闭（fail-closed）；既有锚不迁移、不追溯补签。」✓
- EN `:225`：「only when it can be independently confirmed … may re-verification rely on the four-slot domain alone; when wiring applies …, the identity-observation digest must be sealed, and a missing, unreconstructable, mismatched, or unconfirmable wiring-state digest fails closed at re-verification; existing anchors are not migrated or retroactively signed.」✓
- ⑦ High-2 指出的「缺失摘要回退四槽域」绕过缺口已闭合：四槽域唯一路径必须独立确认未接入；适用接入时封存为义务，缺失/不可重建/不一致/无法确认一律 fail-closed。

**② A5/C1 REFUSED 语义（聚焦点 2）— 达标**
- A5 CN `:237`：「仅当以同一绑定的受管令牌完成身份观测域（而非仅四槽域）观测，并证明受保护对象上的适用 mutation rights 均被拒绝（未残留可写权限），才可作为该身份的准入证据；观测因发现 mutation right 判 REFUSED 时不得作为准入证据（仍仅供拒绝证据携带）。」✓
- A5 EN `:231`：同型镜像（same bound managed token / all applicable mutation rights are denied / REFUSED-because-found-mutation-right must not serve as admission evidence）✓
- C1 第二前置 CN：「受管身份 ACL 供给纪律已生效且供给完成后经身份观测域按准入判据证明适用 mutation rights 均被拒绝（受管身份供给纪律句）」；EN：「…under the admission criterion (the managed-identity provisioning-discipline sentence)」✓ 已引用准入判据。
- 语义自洽：准入证据条件从「判 REFUSED」收窄为「证明无残留可写权限」，并把「因发现 mutation right 判 REFUSED」显式排除在准入证据之外，与 `:235` 既有「拒绝证据携带」句同向、无冲突。

**③ B2 措辞（聚焦点 3）— 达标**
- CN `:243`：「在全部升级前置均满足之前，Windows `RecordRequest` 的耐久门维持既有拒绝语义逐字不变。」✓
- EN `:237`：「until all upgrade prerequisites are met, the Windows `RecordRequest` durability gate keeps its existing refusal semantics verbatim.」✓
- 旧措辞（「任一升级前置达成前」/「until any upgrade prerequisite is met」）已确认全文件清零，门禁释放时点与「全部前置」正确绑定。

**④ 等价性与守恒（聚焦点 4）— 达标**
- numstat：CN = EN = **+7/-5**（磁盘实读 git diff --numstat）✓ 对称。
- hunk 清单：CN 5 处（`:231`/`:235`/`:237,+3`/`:241→243`/`:243→245`）、EN 5 处镜像（`:225`/`:229`/`:231,+3`/`:235→237`/`:237→239`）✓ 无多余 hunk、无新增漂移。
- 守恒句逐行比对（current vs HEAD）：CN `:228`（VM 等价句段）**True**、`:233`（四槽域 `:2` 整段）**True**、`:247`（= HEAD `:245` C6 判定路径）**True** ✓ 零改动。
- 既有 fail-closed 句与「既有锚不迁移」「跨版本摘要不得比较为相等」「当前生产封存与复验仅按四槽域执行」均在改后行内逐字保留；B1 四重否定保险（保持 `unproven`／`unresolved`/`disproven` 按 `unproven` 执行／不豁免 AT-23／B3b 分级不构成整体升级）完整在位。
- SHA256 与快照 r4 一致（CN `3b4de767…7465c`、EN `3bfc88d8…04624af`，字节数 100605/120489）；两文件均 UTF-8 **with BOM + LF**（CRLF=0）✓。
- 树/CI 门禁 `TOTAL_FAIL=0`；G4b `unknown=[]`（未扩白名单）；fixtures 157 与 schemas 零改动（porcelain 仅 4 个 M 文件，REMAINING_SLICES 对系主控既有改动、非 ② 产出，与修订记录 §4 口径一致）。

### 2. 发现分级

| # | 级别 | 发现 |
|---|---|---|
| 1 | Info | CN A2 第四失败例「无法确认接入状态」与 EN「unconfirmable wiring-state digest」构造不对称（CN 口径略宽、同为 fail-closed），语义无削弱。 |
| 2 | Info | C1「准入判据」/「admission criterion」为指针性术语：A5 以条件句定义准入证据条件但未字面出现该词；指向明确、无歧义，CN/EN 成对一致。 |
| 3 | Info | A1 保留句「当前生产封存与复验仅按四槽域执行」与 A2 条件句的相容性依赖 A3「生产接入落地前」前提；当前一致，接入落地后由 A2 接管。 |
| 4 | Info | index 作用域门禁未在复审时点声明（未暂存），快照已注明由 ⑨ 补齐，属证据时序而非文本缺陷。 |

无 Critical / High / Medium / Low 发现。

### 3. 结论

三处 ⑦ r1 整改（A2 接入确认/缺失拒绝、A5+C1 准入判据、B2 全量前置措辞）均已按复审要求正确落盘，CN/EN 逐句等价、numstat 对称、守恒句与既有 fail-closed 句零改动、无新增漂移。修订记录中的三级整改链（③ Low → ⑥ r1 Medium → ⑦ r1 High）与磁盘当前状态自洽。

PRE-REVIEW: PASS
