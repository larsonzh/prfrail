# P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL ② 契约修订记录

- 日期：2026-12-16
- 范围：仅 `docs/CONTRACTS.md` 与 `docs/CONTRACTS_EN.md`（tmp 记录除外）
- 采用案：`tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/01-design/01-design-v4pro.md` §1 A1–A5 / B1–B2 / C1（停点 1 裁定采用）
- 守恒核对：`:233` 四槽域 `:2` 整段零改动；`:228` VM 等价句零改动；`:245` C6 判定路径整段零改动；既有锚不迁移句、跨版本摘要不等式句、fail-closed 句逐字保留（原行仅做同段追加或时点句微调，未删除任何既有 fail-closed 句）；身份观测域 `:1` 不升版。
- 完整统一 diff：同目录 `contracts.diff`（`git diff --unified=0 -- docs/CONTRACTS.md docs/CONTRACTS_EN.md`）。

## 1 改前 / 改后 SHA256（原始字节，含 BOM）

| 文件 | 改前 SHA256 | 改后 SHA256（§6 整改后时点；后续整改见 §7–§10，现行值见 §10） |
|---|---|---|
| `docs/CONTRACTS.md` | `79ae1dcebe8525b812c88af025259c20dc903e77c1a3b74d6ca6be14f3957d0b` | `ade96b69ca7be677feb8ac4d709705741ae7b19adb2ccb0db6e25f980ade9c44` |
| `docs/CONTRACTS_EN.md` | `6b4a6f56f50ba66c55f7c63e75fb24e33e6a825fcf137a4d5fdb9ed3bb24786e` | `4144b6c800f3a41b5ecd1db8f5e33d7448e00b04d20be11e3987f8f47b41e5e9` |

编码核验（改后）：两文件均 UTF-8 **with BOM**（BOM 计数 = 1）、LF（无 CRLF）。

## 2 逐处修订（A1–A5 / B1–B2 / C1）

### A1（CN `:231` / EN `:225`；hunk `@@ -231 +231 @@` / `@@ -225 +225 @@`）

- 改前（CN 句）：`身份观测域在契约中独立声明；其接入冻结锚装配与复验由后续子片协议先行定义，当前生产封存与复验仅按四槽域执行。`
- 改后（CN 句）：`身份观测域在契约中独立声明；其接入冻结锚装配与复验由本节后续句协议先行定义，当前生产封存与复验仅按四槽域执行。`
- 改前（EN 句）：`The identity-observation domain is declared independently in the contract; wiring it into the frozen-anchor assembly and re-verification is protocol-first defined by a later sub-slice, and the production seal and re-verification currently run on the four-slot domain only.`
- 改后（EN 句）：`The identity-observation domain is declared independently in the contract; wiring it into the frozen-anchor assembly and re-verification is protocol-first defined by the sentences that follow in this section, and the production seal and re-verification currently run on the four-slot domain only.`
- 统一 diff 片段（CN）：
  `@@ -231 +231 @@`
  `-……其接入冻结锚装配与复验由后续子片协议先行定义，当前生产封存与复验仅按四槽域执行。`
  `+……其接入冻结锚装配与复验由本节后续句协议先行定义，当前生产封存与复验仅按四槽域执行。<A2 同段追加>`

### A2（CN `:231` 段尾 / EN `:225` 段尾；与 A1 同一 hunk）

- 改前：无（段尾同段追加）。
- 改后（CN 追加句）：`身份观测域接入冻结锚装配与复验的形态：装配期封存若在锚中携带身份观测摘要，则该摘要必须以本域重建并逐字节对证（与四槽域摘要各自独立重建、永不比较为相等）；不携带身份观测摘要的锚按未接入形态仅按四槽域对证，既有锚不迁移、不追溯补签。接入生效边界由生产选择面边界句与受管身份供给纪律句共同界定。`
- 改后（EN 追加句）：`Wiring the identity-observation domain into the frozen-anchor assembly and re-verification takes this form: if an assembly-time seal carries an identity-observation digest in its anchor, that digest must be rebuilt under this domain and compared byte for byte (the four-slot digest is rebuilt independently, and the two are never compared as equal); an anchor without an identity-observation digest keeps the unwired form and is re-verified against the four-slot domain only, and existing anchors are not migrated or retroactively signed. The effective boundary of the wiring is bounded jointly by the production selection-surface sentence and the managed-identity provisioning-discipline sentence.`

### A3（CN `:235` 段尾句 / EN `:229`；hunk `@@ -235 +235 @@` / `@@ -229 +229 @@`）

- 改前（CN 句）：`本片只声明本域、不产出本域摘要。`
- 改后（CN 句）：`本域在此声明；生产接入落地前不产出本域摘要，接入落地后的摘要义务由接入语义句定义。`
- 改前（EN 句）：`this slice only declares this domain and produces no digest of it.`
- 改后（EN 句）：`This domain is declared here; no digest of it is produced before the production wiring lands, and the digest obligation after wiring is defined by the access-semantics sentence.`
- 统一 diff 片段（CN）：
  `@@ -235 +235 @@`
  `-……本片只声明本域、不产出本域摘要。`
  `+……本域在此声明；生产接入落地前不产出本域摘要，接入落地后的摘要义务由接入语义句定义。<A4 同段追加>`

### A4（CN `:235` 段尾 / EN `:229` 段尾；与 A3 同一 hunk）

- 改前：无（段尾同段追加）。
- 改后（CN 追加句）：`受管令牌来源与生命周期：身份观测所用受管令牌必须与 spawn 所用受管令牌同源同绑定（kind 与令牌一致，绑定不一致即 fail-closed）；观测令牌的派生与关闭遵循受管进程令牌生命周期纪律——用完即关、不跨 run 复用，派生失败绝不回落操作员令牌。`
- 改后（EN 追加句）：`Managed-token source and lifecycle: the managed token used for identity observation must share the same source and binding as the token used for spawn (kind and token consistent; an inconsistent binding fails closed); the derivation and closure of observation tokens follow the managed-process token lifecycle discipline — closed after use, never reused across runs, and a failed derivation never falls back to the operator token.`

### A5（CN `:237` 段尾 / EN `:231` 段尾；hunk `@@ -237 +237,3 @@` / `@@ -231 +231,3 @@`）

- 改前：无（段尾同段追加）。
- 改后（CN 追加句）：`在受管身份下执行 ACL 供给时，供给目标 SID 为该受管身份 SID；供给完成后必须经身份观测域（而非仅四槽域）判定 REFUSED，方可作为该身份的准入证据。本句不改变本节既有恢复判定句与 fail-closed 句。`
- 改后（EN 追加句）：`When ACL provisioning runs under a managed identity, the provisioned target SID is that managed identity's SID; after provisioning, the identity-observation domain (not only the four-slot domain) must still judge REFUSED before it may serve as admission evidence for that identity. This sentence changes neither the existing restoration-verdict sentence nor the fail-closed sentences of this section.`

### C1（新增段；CN `:239`（插入于 `:237` 段后，空行 `:238`/`:240`）/ EN `:233`（插入于 `:231` 段后，空行 `:232`/`:234`）；与 A5 同一 hunk）

- 改前：无（新增独立段落，前后各一个空行）。
- 改后（CN 新段）：
  `**生产身份选择面边界**：生产入口装配的身份选择面在本契约中独立声明：可选择值必须属于身份观测域的 IdentityKind 闭集；默认与缺省 = `current`。选择面的实现与对外启用由后续实现子片承担；实现落地前生产构造保持 `current`、不得静默切换身份。任一非 `current` 选择以两条前置同时成立为生效边界：该平台 Step 6b 身份感知观测已接入（身份观测域接入语义句）且该（平台 × 前提）发布耐久等级为 `proven`（升级路径句）；任一前置不满足即拒绝该选择（fail-closed），绝不静默降级为 `current` 放行。本边界只声明契约形状，不扩生产实现，不改变身份观测域与四槽观测域的判据与生效边界，也不改变本节的平台等价口径。`
- 改后（EN 新段）：
  `**Production identity selection-surface boundary**: the identity selection surface of the production entry-point assembly is declared independently in this contract: a selectable value must belong to the IdentityKind closed set of the identity-observation domain; the default and the zero value is `current`. Implementing and externally enabling the surface is carried by later implementation sub-slices; until it lands, the production assembly keeps `current` and must never switch identity silently. Any non-`current` selection takes effect only when two prerequisites hold together: the platform's Step 6b identity-aware observation is wired (the identity-observation-domain access-semantics sentence) and the (platform × premise) publication-durability tier is `proven` (the upgrade-path sentence); if either fails, the selection is refused fail-closed and never silently downgraded to `current` and passed. This boundary declares contract shape only, extends no production implementation, changes neither the criteria and effective bounds of the identity-observation and four-slot observation domains, nor the platform-equivalence contract of this section.`
- 统一 diff 片段（CN）：
  `@@ -237 +237,3 @@`
  `-……不入本段任何摘要域。`
  `+……不入本段任何摘要域。<A5 同段追加>`
  `+`
  `+**生产身份选择面边界**：……`

### B2（CN `:241` 段尾 / EN `:235` 段尾；hunk `@@ -241 +243 @@` / `@@ -235 +237 @@`）

- 改前：无（段尾同段追加）。
- 改后（CN 追加句）：`本段的 Windows 升级路径与前置清单见本节「发布耐久等级与升级条件」；任一升级前置达成前，Windows `RecordRequest` 的耐久门维持既有拒绝语义逐字不变。`
- 改后（EN 追加句）：`The Windows upgrade path and its prerequisite checklist for this paragraph live in this section's "Publication-durability tiers and upgrade conditions"; until any upgrade prerequisite is met, the Windows `RecordRequest` durability gate keeps its existing refusal semantics verbatim.`

### B1（CN `:243` 段尾 / EN `:237` 段尾；hunk `@@ -243 +245 @@` / `@@ -237 +239 @@`）

- 改前：无（段尾同段追加）。
- 改后（CN 追加句）：`**Windows 升级路径（协议前置清单）**：Windows 平台发布耐久等级的升级以生产实现所采用候选机制（当前契约形态 = C6 槽容器，出处本节 C6 判定路径）在覆盖目标部署环境的前提下的证据为准；升级前置 = (i) 本节的协议先行修订已完成并通过独立评审；(ii) 该（平台 × 前提）证据满足本节三要件（可复现注入或对照证据、区分力门、机制证据），允许集按附件 C 逐轮可复算且无真孤儿；(iii) 不存在可归属反例。任一前置不满足即保持 `unproven`，且 `unresolved` / `disproven` 一律按 `unproven` 行为执行；升级只改变该平台该前提覆盖部署环境内的 `RecordRequest` / launch-intent / 终局发布拒绝取值，不豁免 AT-23、不豁免独立评审与协议先行、不放宽 `first-dispatch` 之外的任何门禁。B3b 分级结论（C2 `proven`、其余 `unresolved`）不构成整体升级，也不改变本节既有判定单元与解锁边界句。`
- 改后（EN 追加句）：`**Windows upgrade path (protocol prerequisite checklist)**: the upgrade of the Windows platform publication-durability tier rests on evidence from the candidate mechanism adopted by the production implementation (the current contract form is the C6 slot container; see this section's C6 Decision Path) under the premise covering the target deployment environment; upgrade prerequisites = (i) the protocol-first revision of this section is complete and has passed independent review; (ii) the evidence for that (platform × premise) satisfies the three requirements of this section (reproducible injection or control evidence, discrimination gate, mechanism evidence), with allowed sets recomputable round by round per Annex C and no true orphans; (iii) no attributable counterexample exists. Missing any prerequisite keeps `unproven`, and `unresolved` / `disproven` always behave as `unproven`; an upgrade changes only the value of the `RecordRequest` / launch-intent / terminal-publication refusals inside the deployment environment covered by that platform and premise, waives neither AT-23 nor independent review and protocol-first, and relaxes no gate beyond `first-dispatch`. The B3b tiered verdict (C2 `proven`, the rest `unresolved`) is not an overall upgrade and changes neither this section's existing unit of judgment nor its unlock-boundary sentence.`

## 3 `git diff --numstat -- docs/CONTRACTS.md docs/CONTRACTS_EN.md`

```
7	5	docs/CONTRACTS.md
7	5	docs/CONTRACTS_EN.md
```

两文件 added/deleted 完全相等（+7/-5）。

## 4 门禁输出（`--scope=tree`）

### G3-a

```
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G3-a
PASS  G3(a) symmetry + mirror parity :: docs/CONTRACTS.md +7/-5 vs _EN +7/-5 OK || docs/t027/REMAINING_SLICES.md +17/-0 vs _EN +17/-0 OK ;; docs/CONTRACTS.md {"lines":false,"head":false,"bold":true,"bars":true,"blank":true,"backticks":false} ;; docs/t027/REMAINING_SLICES.md {"lines":false,"head":false,"bold":false,"bars":false,"blank":false,"backticks":false}
TOTAL_FAIL=0
```

（说明：`docs/t027/REMAINING_SLICES{,_EN}.md` 的改动为进入本片前工作树中已存在的主控修改，非本 ② 产出；本 ② 未触碰该两文件。CONTRACTS 对的有界修订面形状一致：新增段/句的加粗数、竖线数、空行数与反引号数相等；整文件既有历史差异不在本片修订面内。）

### G4a

```
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G4a
PASS  G4a BOM+LF :: 4 file(s) OK
TOTAL_FAIL=0
```

### G4b

```
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G4b
INFO  G4b-cache G4b cache :: hit c117acbdebea corpus=1513
PASS  G4b CJK diff minus whitelist :: newCjk=510 unknown=[] (whitelist=65 whitelist-source=worktree)
TOTAL_FAIL=0
```

## 5 调整 / 纠偏登记

- 无门禁驱动改写（G4b 首次运行即 `unknown=[]`，未扩 `tools/gates/cjk-newwords.txt` 白名单）。
- 插入方式：全部采用同段落行内追加（A2/A4/A5/B1/B2）或时点句微调（A1/A3），C1 以「空行 + 新段落 + 空行」插入于 ACL 段之后；因此 CN/EN hunk 结构与 numstat 天然对称。
- 无 G6-4 措辞（未写入任何「数字 + 行」形式）。
- 未改 `schemas/`、fixtures、生产代码、准则、ADR、台账；未 commit / push。

## 6 Low 整改记录（③ 测试非阻塞整改）

- 日期：2026-12-16
- 范围：仅 `docs/CONTRACTS.md` 与 `docs/CONTRACTS_EN.md`（本记录与 `contracts.diff` 同步更新）；不 commit / push。
- Low-1 A4 位置对齐「段尾」：CN `:235` / EN `:229` 中「受管令牌来源与生命周期」句（EN `Managed-token source and lifecycle:` 句）从 A3 改后句之后、「闭集定义…」/`The closed set…` 句之前，移到同一段落末尾（「…不可观测）的 kind。」/`…in the S2 phase.` 之后）；句文本逐字未改。CN 顺序变为：…接入落地后的摘要义务由接入语义句定义。→ 闭集定义…kind。→ 受管令牌来源与生命周期…操作员令牌。；EN 顺序变为：…access-semantics sentence. → The closed set…in the S2 phase. → Managed-token source and lifecycle…operator token.
- Low-2 EN 语法修正：
  - EN `:229`：`four-slot-domain evidence); This domain is declared here;` → `four-slot-domain evidence); this domain is declared here;`（分号后小写）。
  - EN `:233`（C1 新段）：`the default and the zero value is` → `the default and the zero value are`（`current` 字面不变）。
- 硬约束核验：CN `:233`（四槽域 `:2` 段）、CN `:228`（VM 等价句）、CN `:245` / 现行 `:247`（C6 判定路径）零改动；本整改仅动 CN `:235` 与 EN `:229`/`:233`（均为本片既有修订行）。
- `git diff --numstat`（仍严格对称）：

```
7	5	docs/CONTRACTS.md
7	5	docs/CONTRACTS_EN.md
```

- SHA256（原始字节，含 BOM；Low 整改前 → Low 整改后）：

| 文件 | Low 整改前（原「改后」） | Low 整改后（现行） |
|---|---|---|
| `docs/CONTRACTS.md` | `7618aed3d3b9cdc5c3f9cb887a478a22ffabe9f45309404297aeb86944e53945` | `ade96b69ca7be677feb8ac4d709705741ae7b19adb2ccb0db6e25f980ade9c44` |
| `docs/CONTRACTS_EN.md` | `2072f33f2395b0c296949073d0f22eb6440b76c22d7e21f24ed9e2f079b913f9` | `4144b6c800f3a41b5ecd1db8f5e33d7448e00b04d20be11e3987f8f47b41e5e9` |

编码核验（改后）：两文件均 UTF-8 with BOM（BOM 计数 = 1）、LF（无 CRLF）；`contracts.diff` 已重新生成（UTF-8 without BOM + LF，`@@` hunk：CN `:231`/`:235`/`:237`/`:241`/`:243`，EN `:225`/`:229`/`:231`/`:235`/`:237`）。

### Low 整改后门禁（`--scope=tree`）

#### G3-a

```
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G3-a
PASS  G3(a) symmetry + mirror parity :: docs/CONTRACTS.md +7/-5 vs _EN +7/-5 OK || docs/t027/REMAINING_SLICES.md +17/-0 vs _EN +17/-0 OK ;; docs/CONTRACTS.md {"lines":false,"head":false,"bold":true,"bars":true,"blank":true,"backticks":false} ;; docs/t027/REMAINING_SLICES.md {"lines":false,"head":false,"bold":false,"bars":false,"blank":false,"backticks":false}
TOTAL_FAIL=0
```

#### G4a

```
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G4a
PASS  G4a BOM+LF :: 4 file(s) OK
TOTAL_FAIL=0
```

#### G4b

```
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G4b
INFO  G4b-cache G4b cache :: hit c117acbdebea corpus=1513
PASS  G4b CJK diff minus whitelist :: newCjk=510 unknown=[] (whitelist=65 whitelist-source=worktree)
TOTAL_FAIL=0
```

- 未引入 G6-4 措辞（未写入任何「数字 + 行」形式）。


## 7 ⑥ r1 Medium 整改记录（C1 三条前置）

- 日期：2026-12-16
- 来源：⑥ 独立扫描 r1（`tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/06-independent-scan-r1.md`）1 条 Medium（CN/EN 同一处）。
- 问题：C1「生产身份选择面边界」段（CN `:239` / EN `:233`）仅列两条前置（Step 6b 接入 + 发布耐久 `proven`），未显式纳入 A5 的受管身份 ACL 供给纪律与身份观测域 `REFUSED` 判定前置；与 A2「接入生效边界由生产选择面边界句与受管身份供给纪律句共同界定」存在交叉缺口。
- 整改：将 C1 的「两条前置」改为「三条前置」，在 Step 6b 接入与发布耐久 `proven` 之间新增第三前置「受管身份 ACL 供给纪律已生效且供给完成后经身份观测域判定 REFUSED（受管身份供给纪律句）」；CN/EN 逐句镜像，其余文字（IdentityKind 闭集、默认 `current`、fail-closed、绝不静默降级、契约形状声明、不改变两域判据与平台等价口径）逐字保留。
  - CN 改后句：任一非 `current` 选择以三条前置同时成立为生效边界：该平台 Step 6b 身份感知观测已接入（身份观测域接入语义句）、受管身份 ACL 供给纪律已生效且供给完成后经身份观测域判定 REFUSED（受管身份供给纪律句）且该（平台 × 前提）发布耐久等级为 `proven`（升级路径句）；任一前置不满足即拒绝该选择（fail-closed），绝不静默降级为 `current` 放行。
  - EN 改后句：Any non-`current` selection takes effect only when three prerequisites hold together: the platform's Step 6b identity-aware observation is wired (the identity-observation-domain access-semantics sentence), the managed-identity ACL provisioning discipline is effective and, after provisioning, the identity-observation domain judges REFUSED (the managed-identity provisioning-discipline sentence), and the (platform × premise) publication-durability tier is `proven` (the upgrade-path sentence); if any fails, the selection is refused fail-closed and never silently downgraded to `current` and passed.
- 范围核验：仅动 CN `:239` 与 EN `:233` 两处本片既有修订行；A1–A5 / B1–B2 / `:228` / `:235` / `:245` / `:247` 及既有 fail-closed 句零改动。
- `git diff --numstat`（仍严格对称）：

```
7	5	docs/CONTRACTS.md
7	5	docs/CONTRACTS_EN.md
```

- SHA256（原始字节，含 BOM；r1 整改前 → 整改后）：

| 文件 | r1 整改前 | r1 整改后（现行） |
|---|---|---|
| `docs/CONTRACTS.md` | `ade96b69ca7be677feb8ac4d709705741ae7b19adb2ccb0db6e25f980ade9c44` | `15233654d29f90fd0c594bc836759aeb9af0799ef2e1abce30817f4a2616d423` |
| `docs/CONTRACTS_EN.md` | `4144b6c800f3a41b5ecd1db8f5e33d7448e00b04d20be11e3987f8f47b41e5e9` | `9a3e97cf167a673401e23999e1bf0f649e5ac6a147fd74332c65ac92ea38c890` |

编码核验（改后）：两文件均 UTF-8 with BOM（BOM 计数 = 1）、LF（无 CRLF）；`contracts.diff` 已重新生成（UTF-8 without BOM + LF）。

### r1 整改后门禁（`--scope=tree`）

#### G3-a

```
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G3-a
PASS  G3(a) symmetry + mirror parity :: docs/CONTRACTS.md +7/-5 vs _EN +7/-5 OK || docs/t027/REMAINING_SLICES.md +17/-0 vs _EN +17/-0 OK ;; docs/CONTRACTS.md {"lines":false,"head":false,"bold":true,"bars":true,"blank":true,"backticks":false} ;; docs/t027/REMAINING_SLICES.md {"lines":false,"head":false,"bold":false,"bars":false,"blank":false,"backticks":false}
TOTAL_FAIL=0
```

#### G4a

```
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G4a
PASS  G4a BOM+LF :: 4 file(s) OK
TOTAL_FAIL=0
```

#### G4b

```
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G4b
INFO  G4b-cache G4b cache :: hit c117acbdebea corpus=1513
PASS  G4b CJK diff minus whitelist :: newCjk=509 unknown=[] (whitelist=65 whitelist-source=worktree)
TOTAL_FAIL=0
```

- 未引入未知 CJK 字（`unknown=[]`），未写入任何 G6-4「数字 + 行」措辞，未扩白名单。

## 8 ⑦ r1 整改记录（2 High + 1 Medium）

- 日期：2026-12-17
- 来源：⑦ 终审 r1（`tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-final-review-sol-r1.md`）发现 2 High + 2 Medium；本 ② 处置其中 2 High + 1 Medium（契约文本修订）。第 4 条 Medium（快照仅 `tree` 三作用域证据缺项）为证据缺项，由主控在 ⑨ / 重审快照补齐，不在契约中改。
- 修订点（CN/EN 逐句镜像）：
  - **High-1 A5**（CN `:237` / EN `:231`）：把「供给完成后必须经身份观测域（而非仅四槽域）判定 REFUSED，方可作为该身份的准入证据。」改为「仅当以同一绑定的受管令牌完成身份观测域（而非仅四槽域）观测，并证明受保护对象上的适用 mutation rights 均被拒绝（未残留可写权限），才可作为该身份的准入证据；观测因发现 mutation right 判 REFUSED 时不得作为准入证据（仍仅供拒绝证据携带）。」EN 同步为 `only when the identity-observation domain (not only the four-slot domain) has been observed with the same bound managed token and it is proven that all applicable mutation rights on the protected objects are denied (no writable permission remains) may the result serve as admission evidence for that identity; an observation that judges REFUSED because it finds a mutation right must not serve as admission evidence (it remains refusal evidence only).`
  - **High-1 C1**（CN `:239` / EN `:233`）：第二前置措辞由「供给完成后经身份观测域判定 REFUSED（受管身份供给纪律句）」改为「供给完成后经身份观测域按准入判据证明适用 mutation rights 均被拒绝（受管身份供给纪律句）」；EN 同步为 `after provisioning, the identity-observation domain proves that all applicable mutation rights are denied under the admission criterion (the managed-identity provisioning-discipline sentence)`。
  - **High-2 A2**（CN `:231` / EN `:225`）：把「不携带身份观测摘要的锚按未接入形态仅按四槽域对证，既有锚不迁移、不追溯补签。」改为「只有能独立确认本次装配未接入身份观测域时，才可仅按四槽域对证；本次适用接入时必须封存身份观测摘要，复验时摘要缺失、不可重建、不一致或无法确认接入状态，一律失败关闭（fail-closed）；既有锚不迁移、不追溯补签。」EN 同步为 `only when it can be independently confirmed that this assembly does not wire the identity-observation domain may re-verification rely on the four-slot domain alone; when wiring applies to this assembly, the identity-observation digest must be sealed, and a missing, unreconstructable, mismatched, or unconfirmable wiring-state digest fails closed at re-verification; existing anchors are not migrated or retroactively signed.`
  - **Medium-3 B2**（CN `:243` / EN `:237`）：把「任一升级前置达成前」改为「在全部升级前置均满足之前」；EN `until any upgrade prerequisite is met` 改为 `until all upgrade prerequisites are met`。不改 B1 或既有门禁。
- 守恒核验：其余 A1/A3/A4/B1、CN `:228`、`:233`、`:247`（原 `:245`）及既有 fail-closed 句零改动；`git diff --unified=0` hunk 仅 CN `:231`/`:235`/`:237`/`:241→243`/`:243→245`、EN `:225`/`:229`/`:231`/`:235→237`/`:237→239`；身份观测域仍 `:1`、四槽域 `:2` 恒等。
- `git diff --numstat`（仍严格对称）：

```
7	5	docs/CONTRACTS.md
7	5	docs/CONTRACTS_EN.md
```

- SHA256（原始字节，含 BOM；r1 整改前 → 整改后）：

| 文件 | r1 整改前 | r1 整改后（现行） |
|---|---|---|
| `docs/CONTRACTS.md` | `15233654d29f90fd0c594bc836759aeb9af0799ef2e1abce30817f4a2616d423` | `3b4de767e884756cd578caec904021aaee5b45c6a2f6ce295c403453c8a7465c` |
| `docs/CONTRACTS_EN.md` | `9a3e97cf167a673401e23999e1bf0f649e5ac6a147fd74332c65ac92ea38c890` | `3bfc88d8febbbea9d2f6f23ba1784b3b9a8dfaffa5c5ba1148004e40704624af` |

编码核验（改后）：两文件均 UTF-8 with BOM（BOM 计数 = 1）、LF（无 CRLF）；`contracts.diff` 已重新生成（UTF-8 without BOM + LF，46,638 bytes）。

### ⑦ r1 整改后门禁（`--scope=tree`）

#### G3-a

```
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G3-a
PASS  G3(a) symmetry + mirror parity :: docs/CONTRACTS.md +7/-5 vs _EN +7/-5 OK || docs/t027/REMAINING_SLICES.md +17/-0 vs _EN +17/-0 OK ;; docs/CONTRACTS.md {"lines":false,"head":false,"bold":true,"bars":true,"blank":true,"backticks":false} ;; docs/t027/REMAINING_SLICES.md {"lines":false,"head":false,"bold":false,"bars":false,"blank":false,"backticks":false}
TOTAL_FAIL=0
```

#### G4a

```
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G4a
PASS  G4a BOM+LF :: 4 file(s) OK
TOTAL_FAIL=0
```

#### G4b

```
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G4b
INFO  G4b-cache G4b cache :: hit c117acbdebea corpus=1513
PASS  G4b CJK diff minus whitelist :: newCjk=511 unknown=[] (whitelist=65 whitelist-source=worktree)
TOTAL_FAIL=0
```

- 未引入未知 CJK 字（`unknown=[]`），未写入任何 G6-4「数字 + 行」措辞，未扩白名单。
- 未改 `schemas/`、fixtures、生产代码、准则、ADR、台账；未 commit / push。

## 9 ⑦ r2 整改记录（1 Medium + 1 Low）

- 日期：2026-12-17
- 来源：⑦ 复审 r2（`tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-re-review-sol-r2.md`）1 Medium（High-2 未完全闭合）+ 1 Low（A5 缺时序限定）。
- 整改点（CN/EN 逐句镜像）：
  - **Medium（A2 未完全闭合，EN `:225`）**：EN 句原把「无法确认接入状态」写成 `unconfirmable wiring-state digest` 并挂在 `when wiring applies` 之下，语义弱于 CN。EN 改为：`when wiring applies to this assembly, the identity-observation digest must be sealed; at re-verification a missing, unreconstructable, or mismatched digest, or an unconfirmable wiring state, fails closed in all cases (fail-closed); existing anchors are not migrated or retroactively signed.`（「接入状态无法确认」脱离「本次适用接入」前提，为无条件 fail-closed）。CN 句原文已是无条件列表（「复验时摘要缺失、不可重建、不一致或无法确认接入状态，一律失败关闭（fail-closed）」），逐字核对表达同一语义，**未改 CN A2**。
  - **Low（A5 时序限定，CN `:237` / EN `:231`）**：CN 在「供给目标 SID 为该受管身份 SID；」后补「供给完成后，」；EN 在「the provisioned target SID is that managed identity's SID;」后补 `after provisioning, `。其余文字逐字未改。
- 守恒核验：A1/A3/A4/B1/B2/C1 既有内容、CN `:228`、`:233`、`:247` 及既有 fail-closed 句零改动；CN 仅动 `:237` 一处、EN 仅动 `:225` 与 `:231` 两处，均为本片既有修订行；身份观测域仍 `:1`、四槽域 `:2` 恒等。
- `git diff --numstat`（仍严格对称）：

```
7	5	docs/CONTRACTS.md
7	5	docs/CONTRACTS_EN.md
```

- SHA256（原始字节，含 BOM；r2 整改前 → 整改后）：

| 文件 | r2 整改前（§8 时点） | r2 整改后（§9 时点） |
|---|---|---|
| `docs/CONTRACTS.md` | `3b4de767e884756cd578caec904021aaee5b45c6a2f6ce295c403453c8a7465c` | `04e75092ed64f160570c6fe9823b1dfffa2ff436ac0ef798f2067c675157bf6f` |
| `docs/CONTRACTS_EN.md` | `3bfc88d8febbbea9d2f6f23ba1784b3b9a8dfaffa5c5ba1148004e40704624af` | `367ba8b2559e5035d614d8ab3d00dbcbbe6a0d44ee60dcdbe20befa734addc79` |

编码核验（改后）：两文件均 UTF-8 with BOM（BOM 计数 = 1）、LF（无 CRLF）；`contracts.diff` 已重新生成（UTF-8 without BOM + LF，46,706 bytes）。

### ⑦ r2 整改后门禁（`--scope=tree`）

#### G3-a

```
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G3-a
PASS  G3(a) symmetry + mirror parity :: docs/CONTRACTS.md +7/-5 vs _EN +7/-5 OK || docs/t027/REMAINING_SLICES.md +17/-0 vs _EN +17/-0 OK ;; docs/CONTRACTS.md {"lines":false,"head":false,"bold":true,"bars":true,"blank":true,"backticks":false} ;; docs/t027/REMAINING_SLICES.md {"lines":false,"head":false,"bold":false,"bars":false,"blank":false,"backticks":false}
TOTAL_FAIL=0
```

#### G4a

```
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G4a
PASS  G4a BOM+LF :: 4 file(s) OK
TOTAL_FAIL=0
```

#### G4b

```
GATE REPORT scope=tree repo=D:\LZProjects\prfrail changed=4 check=G4b
INFO  G4b-cache G4b cache :: hit c117acbdebea corpus=1513
PASS  G4b CJK diff minus whitelist :: newCjk=511 unknown=[] (whitelist=65 whitelist-source=worktree)
TOTAL_FAIL=0
```

- 未引入未知 CJK 字（`unknown=[]`），未写入任何 G6-4「数字 + 行」措辞，未扩白名单。
- 未改 `schemas/`、fixtures、生产代码、准则、ADR、台账；未 commit / push。

## 10 ⑦ r3 整改记录（2 High + 2 Medium）

- 日期：2026-12-17
- 来源：⑦ 复审 r3（`tmp/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/04-reviews/07-re-review-sol-r3.md`）2 High + 2 Medium；本 ② 处置其中 2 High（契约文本修订）；第 3 条 Medium（⑨ 最终取证）与第 4 条 Medium（⑧ 回执缺项）为取证项，由 ⑨ / ⑧ 处置，不在契约中改。
- 整改点（CN/EN 逐句镜像）：
  - **High｜A2 三态区分**（CN `:231` / EN `:225`）：把接入形态句改为三态区分：一、确认未接入（历史旧锚）仅按既有四槽域规则复验，不得因缺少身份观测摘要被误拒；二、已接入且已确认必须封存身份观测摘要，复验时摘要缺失、不可重建或不一致一律失败关闭（fail-closed）；三、已接入未确认或接入状态无法确认，无论摘要是否存在一律失败关闭（fail-closed）。EN 同步为三态枚举（`confirmed unwired (legacy anchors)` / `wired and confirmed` / `wired but unconfirmed, or wiring state unconfirmable`）。
  - **High｜B1 记录类覆盖边界**（CN `:245` / EN `:239`）：升级句由「升级只改变该平台该前提覆盖部署环境内的 `RecordRequest` / launch-intent / 终局发布拒绝取值」改为「升级只解除该证据所覆盖记录类对应的拒绝（记录类覆盖边界：C6 证据仅覆盖 R/C 槽记录类；其他记录类须各自证据覆盖，不得由 C6 证据外推；升级前置清单不将其他记录类列入升级后拒绝取值）」，不改判定单元、不放宽门禁；EN 同步为 `record-class coverage boundary: C6 evidence covers R/C slot record classes only; other record classes require their own evidence coverage and must not be extrapolated from C6 evidence`。
- 守恒核验：A1/A3/A4/A5/B2/C1 既有内容、CN `:228`、`:233`、`:247` 及既有 fail-closed 句零改动；身份观测域仍 `:1`、四槽域 `:2` 恒等。
- `git diff --numstat`（仍严格对称）：

```
7	5	docs/CONTRACTS.md
7	5	docs/CONTRACTS_EN.md
```

- SHA256（原始字节，含 BOM；r3 整改前 → r3 整改后现行）：

| 文件 | r3 整改前（§9 时点） | r3 整改后（现行） |
|---|---|---|
| `docs/CONTRACTS.md` | `04e75092ed64f160570c6fe9823b1dfffa2ff436ac0ef798f2067c675157bf6f` | `35213e9be1c9bc6392fd39936facc3616ab872916badab48c96b1c267dad7e39` |
| `docs/CONTRACTS_EN.md` | `367ba8b2559e5035d614d8ab3d00dbcbbe6a0d44ee60dcdbe20befa734addc79` | `e37bd9e03998295c9a8422650cbc0a3aabef17eb8efff427d13aff1dd0b49f06` |

- 编码核验（改后）：两文件均 UTF-8 with BOM（BOM 计数 = 1）、LF（无 CRLF）。
- 门禁：由 ⑨ 在最终变更集上复取（`05-gates/gate-final-{tree,index}.txt`）。
- 未改 `schemas/`、fixtures、生产代码、准则、ADR、台账；未 commit / push。

IMPLEMENT: DONE
