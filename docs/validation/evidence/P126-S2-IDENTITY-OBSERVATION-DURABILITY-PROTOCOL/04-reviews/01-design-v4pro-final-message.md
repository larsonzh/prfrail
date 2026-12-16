判据输入已全部核对完毕（CONTRACTS 双语关键句、P124/P125 报告、P120/P111 先例、v106 快照、P126 台账段、ADR-044/045/049/051、准则 §2.2/§2.4/§5.2/§7.5/§7.7/§12.1/§12.4/§13.1.8，以及 `internal/` 五个生产实现锚点磁盘实读）。以下为 P126 ① 主案方案书（只读分析，不修改任何文件，不写文件）。

---

DESIGN: FINDINGS

**开头列明（需停点 1 裁定 / Medium+ 设计风险）**：
- **F-1（Medium）**：身份观测域 `:1` 升版与否——本方案推荐**不升版**（纯接入语义、不触向量与判据），但若裁定接入语义实质改变观测向量则必须升 `:2` 并重做 P120 资产，两项代价悬殊，须用户裁定。
- **F-2（Medium）**：`:243` Windows 升级路径新增句的措辞守恒——若措辞不当会被读作「Windows 已 proven / 可豁免 AT-23」，本方案给出带四重否定保险的拟句，须用户确认措辞强度。
- **F-3（Medium）**：①-对照 `Kimi K3.1 Pro (copilot)` 在 §2.2 白名单闭集**之外**（§2.4「凡未列入 §2.2 者一律不得调用」；黑名单全称 ID 为 `kimi-k3`，K3.1 Pro 非同 ID 但同样不受白名单覆盖）——起跑消息已按 §1.7.4 临时授权预声明，但须停点 1 同轮**再确认**并落 OB-162 + ① 例外块独立留痕。
- **F-4（Low）**：生产选择面边界句必须写死「实现落地前保持 `current`、绝不静默切换/静默降级」，防契约-实现脱节。

---

## 1 三个解锁路径缺口的 CONTRACTS 修订形状（逐项：目标条款 / 拟改拟增句 / CN-EN / 理由 / 守恒边界 / fail-closed 语义）

### A. 身份观测域 `:1` 接入语义（缺口②：Step 6b 身份感知观测接入）

**目标条款**：`docs/CONTRACTS.md:231`（Shape 段协议先行句）、`:235`（身份观测域段尾句）、`:237`（ACL 供给叙述段）；EN 同位 `docs/CONTRACTS_EN.md:225/:229/:231`。四槽域 `:233` 整段**零改动**。

**修订 A1（`:231` 第三句微调，+1/-1）**：

- CN 现句：`身份观测域在契约中独立声明；其接入冻结锚装配与复验由后续子片协议先行定义，当前生产封存与复验仅按四槽域执行。`
- CN 拟改：`身份观测域在契约中独立声明；其接入冻结锚装配与复验由本节后续句协议先行定义，当前生产封存与复验仅按四槽域执行。`
- EN 现句（`:225` 尾）：`...wiring it into the frozen-anchor assembly and re-verification is protocol-first defined by a later sub-slice, and the production seal and re-verification currently run on the four-slot domain only.`
- EN 拟改：`...wiring it into the frozen-anchor assembly and re-verification is protocol-first defined by the sentences that follow in this section, and the production seal and re-verification currently run on the four-slot domain only.`
- 理由：本片即该「后续子片」，时点句需收口为指针句；「当前生产封存与复验仅按四槽域执行」逐字保留（实现未落地，仍真）。
- 守恒：本句其余全部逐字不动；Shape 闭集句、复验 fail-closed 句、「既有锚不迁移」、跨域不等式句不动。

**修订 A2（`:231` 段尾追加接入语义句，+3/-0）**：

- CN 拟增：`身份观测域接入冻结锚装配与复验的形态：装配期封存若在锚中携带身份观测摘要，则该摘要必须以本域重建并逐字节对证（与四槽域摘要各自独立重建、永不比较为相等）；不携带身份观测摘要的锚按未接入形态仅按四槽域对证，既有锚不迁移、不追溯补签。接入生效边界由生产选择面边界句与受管身份供给纪律句共同界定。`
- EN 拟增：`Wiring the identity-observation domain into the frozen-anchor assembly and re-verification takes this form: if an assembly-time seal carries an identity-observation digest in its anchor, that digest must be rebuilt under this domain and compared byte for byte (the four-slot digest is rebuilt independently, and the two are never compared as equal); an anchor without an identity-observation digest keeps the unwired form and is re-verified against the four-slot domain only, and existing anchors are not migrated or retroactively signed. The effective boundary of the wiring is bounded jointly by the production selection-surface sentence and the managed-identity provisioning-discipline sentence.`
- 理由：把「接入」定义成可判定的锚形态（携带 ⇒ 双域各自对证；缺失 ⇒ 旧语义），不做实现选择。
- fail-closed：携带却无法重建/对证不一致 ⇒ 拒绝；缺失不得读作「身份观测通过」，不得用四槽摘要冒充身份摘要。

**修订 A3（`:235` 段尾时点句微调，+1/-1）**：

- CN 现句：`……本片只声明本域、不产出本域摘要。`
- CN 拟改：`……本域在此声明；生产接入落地前不产出本域摘要，接入落地后的摘要义务由接入语义句定义。`
- EN 现句：`...this slice only declares this domain and produces no digest of it.`
- EN 拟改：`...This domain is declared here; no digest of it is produced before the production wiring lands, and the digest obligation after wiring is defined by the access-semantics sentence.`
- 理由：去「本片」时点性措辞（P120 已闭环，时点已过）；`kind` 闭集、平台半面、守恒句、appcontainer fail-closed 句**逐字不动**。

**修订 A4（受管令牌来源/生命周期，追加于 `:235` 段尾或 `:237` 段首，+2/-0）**：

- CN 拟增：`受管令牌来源与生命周期：身份观测所用受管令牌必须与 spawn 所用受管令牌同源同绑定（kind 与令牌一致，绑定不一致即 fail-closed）；观测令牌的派生与关闭遵循受管进程令牌生命周期纪律——用完即关、不跨 run 复用，派生失败绝不回落操作员令牌。`
- EN 拟增：`Managed-token source and lifecycle: the managed token used for identity observation must share the same source and binding as the token used for spawn (kind and token consistent; an inconsistent binding fails closed); the derivation and closure of observation tokens follow the managed-process token lifecycle discipline — closed after use, never reused across runs, and a failed derivation never falls back to the operator token.`
- 理由：P115 已实现 `CreateProcessAsUserW` 派生与 P123 深拷贝透传，此句把令牌纪律固化进契约（观测/spawn 同一身份绑定）。
- 守恒：`:235` 既有「kind 与令牌不一致即 fail-closed」「身份派生失败绝不回落操作员令牌」逐字保留，新句只做来源/生命周期补全，不重复定义既有判据。

**修订 A5（ACL 供给纪律追加句，`:237` 段尾，+2/-0）**：

- CN 拟增：`在受管身份下执行 ACL 供给时，供给目标 SID 为该受管身份 SID；供给完成后必须经身份观测域（而非仅四槽域）判定 REFUSED，方可作为该身份的准入证据。本句不改变本节既有恢复判定句与 fail-closed 句。`
- EN 拟增：`When ACL provisioning runs under a managed identity, the provisioned target SID is that managed identity's SID; after provisioning, the identity-observation domain (not only the four-slot domain) must still judge REFUSED before it may serve as admission evidence for that identity. This sentence changes neither the existing restoration-verdict sentence nor the fail-closed sentences of this section.`
- 理由：P116–P118 供给资产与 P124 反例① 揭示的缺口 = 供给纪律只覆盖四槽域口径；接入后受管主体的 deny 供给必须由身份域验收。
- 守恒：`:237` 既有「存在性 → DACL 存在性对等 → 显式 DACL（含 P/D: 段）全等」「完整 SDDL 差异降级记录」「空白或非法 SDDL 一律拒绝」「不入本段任何摘要域」逐字不动。

**A 类守恒汇总**：四槽域 `:2`（`:233`）整段零改动；`:235` 的域字节、闭集、平台半面、守恒（授 mutation right 仍 REFUSED）、appcontainer fail-closed 逐字不动；`:237` 判定句逐字不动；新增句全部为加法式或时点句微调，不删除任何 fail-closed 句。

### B. Windows 发布耐久升级路径（缺口③：`RecordRequest` 耐久门）

**目标条款**：`docs/CONTRACTS.md:241`（replay store 段）、`:243`（发布耐久等级与升级条件）、`:245`（C6 判定路径段）；EN 同位 `:235/:237/:239`。三态、判定单元、三要件、解锁边界、禁句全部逐字守恒，仅加法式追加「Windows 升级路径（协议前置清单）」。

**修订 B1（`:243` 段尾追加，+4/-0）**：

- CN 拟增：`**Windows 升级路径（协议前置清单）**：Windows 平台发布耐久等级的升级以生产实现所采用候选机制（当前契约形态 = C6 槽容器，出处本节 C6 判定路径）在覆盖目标部署环境的前提下的证据为准；升级前置 = (i) 本节的协议先行修订已完成并通过独立评审；(ii) 该（平台 × 前提）证据满足本节三要件（可复现注入或对照证据、区分力门、机制证据），允许集按附件 C 逐轮可复算且无真孤儿；(iii) 不存在可归属反例。任一前置不满足即保持 `unproven`，且 `unresolved` / `disproven` 一律按 `unproven` 行为执行；升级只改变该平台该前提覆盖部署环境内的 `RecordRequest` / launch-intent / 终局发布拒绝取值，不豁免 AT-23、不豁免独立评审与协议先行、不放宽 `first-dispatch` 之外的任何门禁。B3b 分级结论（C2 `proven`、其余 `unresolved`）不构成整体升级，也不改变本节既有判定单元与解锁边界句。`
- EN 拟增：`**Windows upgrade path (protocol prerequisite checklist)**: the upgrade of the Windows platform publication-durability tier rests on evidence from the candidate mechanism adopted by the production implementation (the current contract form is the C6 slot container; see this section's C6 Decision Path) under the premise covering the target deployment environment; upgrade prerequisites = (i) the protocol-first revision of this section is complete and has passed independent review; (ii) the evidence for that (platform × premise) satisfies the three requirements of this section (reproducible injection or control evidence, discrimination gate, mechanism evidence), with allowed sets recomputable round by round per Annex C and no true orphans; (iii) no attributable counterexample exists. Missing any prerequisite keeps `unproven`, and `unresolved` / `disproven` always behave as `unproven`; an upgrade changes only the value of the `RecordRequest` / launch-intent / terminal-publication refusals inside the deployment environment covered by that platform and premise, waives neither AT-23 nor independent review and protocol-first, and relaxes no gate beyond `first-dispatch`. The B3b tiered verdict (C2 `proven`, the rest `unresolved`) is not an overall upgrade and changes neither this section's existing unit of judgment nor its unlock-boundary sentence.`
- 理由：`:243` 已具备三态/判定单元/三要件/禁句/解锁边界/「平台等级升级必须协议先行修订本节、证据可追溯并通过独立评审」，缺口③缺的是「Windows 侧可执行的协议前置清单」——把升级路径从原则句落成可核验的前置闭集（协议先行 + 独立评审 + 三要件证据 + 无反例）。
- 守恒：**:243 既有全部句子逐字不动**，新句是段尾加法式追加；「判定单元 =（平台 × 前提 P）」「任何等级表述必须同时携带平台、前提与证据」「禁止永久耐久类句式」「不豁免 AT-23」等全部原样保留，新句不重复定义、只作清单。

**修订 B2（`:241` 段尾追加引用句，+1/-0）**：

- CN 拟增：`本段的 Windows 升级路径与前置清单见本节「发布耐久等级与升级条件」；任一升级前置达成前，Windows `RecordRequest` 的耐久门维持既有拒绝语义逐字不变。`
- EN 拟增：`The Windows upgrade path and its prerequisite checklist for this paragraph live in this section's "Publication-durability tiers and upgrade conditions"; until any upgrade prerequisite is met, the Windows `RecordRequest` durability gate keeps its existing refusal semantics verbatim.`
- 理由：`:241` 的「RecordRequest 返回 durability-unproven 错误、不创建 R、绝不返回 first-dispatch、零值不绕过」与「Windows 平台发布耐久等级仍为 unproven」（依据 B3b）逐字保留，新句只加升级路径指针。
- fail-closed：升级前置达成前的行为与今日逐字节相同；`:245`（C6 判定路径）零改动只引用。

**B 类守恒汇总**：`:241` unproven 拒绝句、C-without-R 孤儿句、convergence 句不动；`:243` 三态/三要件/禁句/解锁边界句不动；`:245` 整段与附件 C 允许集表零改动。

### C. 生产选择面边界（缺口①：CLI 旗标/配置边界）

**目标条款**：CONTRACTS 新增一小段（建议位置 = `:237` ACL 段之后），EN 同位。**不扩生产实现**。

**修订 C1（新段，+4/-0）**：

- CN 拟增：`**生产身份选择面边界**：生产入口装配的身份选择面在本契约中独立声明：可选择值必须属于身份观测域的 IdentityKind 闭集；默认与缺省 = `current`。选择面的实现与对外启用由后续实现子片承担；实现落地前生产构造保持 `current`、不得静默切换身份。任一非 `current` 选择以两条前置同时成立为生效边界：该平台 Step 6b 身份感知观测已接入（身份观测域接入语义句）且该（平台 × 前提）发布耐久等级为 `proven`（升级路径句）；任一前置不满足即拒绝该选择（fail-closed），绝不静默降级为 `current` 放行。本边界只声明契约形状，不扩生产实现，不改变身份观测域与四槽观测域的判据与生效边界，也不改变本节的平台等价口径。`
- EN 拟增：`**Production identity selection-surface boundary**: the identity selection surface of the production entry-point assembly is declared independently in this contract: a selectable value must belong to the IdentityKind closed set of the identity-observation domain; the default and the zero value is `current`. Implementing and externally enabling the surface is carried by later implementation sub-slices; until it lands, the production assembly keeps `current` and must never switch identity silently. Any non-`current` selection takes effect only when two prerequisites hold together: the platform's Step 6b identity-aware observation is wired (the identity-observation-domain access-semantics sentence) and the (platform × premise) publication-durability tier is `proven` (the upgrade-path sentence); if either fails, the selection is refused fail-closed and never silently downgraded to `current` and passed. This boundary declares contract shape only, extends no production implementation, changes neither the criteria and effective bounds of the identity-observation and four-slot observation domains, nor the platform-equivalence contract of this section.`
- 理由：P123 R-2 已接受「无选择面」缺口；本片把选择面边界写成契约形状（闭集取值、默认 current、双前置生效、fail-closed 拒绝），使 A/B/C 三缺口在契约层互锁（选择面 ⇒ 观测接入 + 耐久 proven）。与 A/B 捆绑、不单补。
- 守恒：`:228` VM 等价句逐字不动（新句只说「不改变本节的平台等价口径」，不引行号、不重述）；`current` 零值行为不变；不新增任何生产实现义务。

---

## 2 域版本与守恒裁定建议

| 裁定项 | 推荐 | 理由 | 风险标注 |
|---|---|---|---|
| 身份观测域 `:1` 是否升版 | **不升版（恒等）** | P126 只定义接入/接线/供给纪律，不改变该域四要素（域字节、观测向量、判据、证据形态）；升版将使 P120 已入库的 `:1` 域常量、11 条 fixtures、3 个钉住测试与 `semantic.js` 的 `identityWriteGuard` 规则全部失效，违背「既有锚不迁移」与改动面最小化 | **F-1（Medium）**：若停点 1 裁定接入语义实质改变观测向量（例如加槽），必须升 `:2` 并重做 P120 资产——本方案不推荐 |
| 四槽域 `:2` | **恒等，逐字不动** | `:233` 整段（域、四槽向量、`∅` 占位、跨版本摘要不等式）零改动 | 无 |
| 既有锚不迁移 | **逐字守恒** | `:231`「既有锚不迁移」句保留；A2 新句重申「不迁移、不追溯补签」 | 无 |
| 跨版本摘要不等式 | **逐字守恒** | `:233`「跨版本摘要不得比较为相等」保留；身份域将来若升版同理适用（无需预写） | 无 |
| fail-closed 句 | **逐字守恒** | 见下方清单 | 无 |

**必须原样保留的句子清单**（第 2 部分逐句核对）：`:231` Shape 闭集句与复验 fail-closed 句；`:235` 域字节句、闭集句、平台半面句、守恒句（授 mutation right 仍 REFUSED）、appcontainer fail-closed 句；`:237` 恢复判定句与 SDDL 拒绝句；`:241` unproven 拒绝句、孤儿句、convergence 句；`:243` 三态、判定单元、三要件、禁句、解锁边界句；`:245` 预建/激活/重开语义句；附件 C 允许集表整表。

**允许改写的句子清单**（仅 3 处，均为时点性/指针性措辞）：`:231`「后续子片」→「本节后续句」；`:235`「本片只声明本域、不产出本域摘要」→ 中性时点句；其余全部为段尾加法式追加。

---

## 3 双语等价与守恒计划

- **CN/EN 逐句等价**：第 1 节每个拟改/拟增句已同时给出 CN/EN 草案；② 落地时每对必须逐句对齐，语义同型、术语同表（`identity-observation domain` / `four-slot domain` / `publication-durability tier` / `selection surface` / `fail-closed` 等沿用既有 EN 术语）。
- **G3(a) 六形状**：CN/EN 对的行数（numstat 对称）、标题位置、加粗标记、竖线计数、空行位置、反引号计数六形状全真；本片修订面预估 CN = EN 各约 **+16/-2**（A1 +1/-1、A2 +3、A3 +1/-1、A4 +2、A5 +2、B1 +4、B2 +1、C1 +4 减去微调删除行），两侧严格相等。
- **G4b 新字预检改写规避**：新增中文句用字全部选白名单内常用字；预检若报 `unknown` 一律**改写规避**，**绝不扩 `tools/gates/cjk-newwords.txt` 白名单**（本片目标是零登记）。
- **G6-4 规避「数字 + 行」**：契约新句不写行数/文件数/聚合计数形态；条款间引用用术语指针（「本节后续句」「升级路径句」「接入语义句」），不嵌入行号；方案书内的行号引用采用既有 `:NNN` 冒号形态（台账先例）。
- **改动面最小化**：优先加法式追加（A2/A4/A5/B1/B2/C1 均为段尾追加）；仅 2 处时点句微调（A1/A3 单句内改词）；`:245`、附件 C、`:233` 零接触。
- **锚点漂移登记**：`:231/:235/:237/:241/:243` 修订后行号前移，P124/P125 冻结报告对旧行号的引用**不追改**（§11.1 历史不追溯）；P126 报告引用新行号并在报告 §1 登记漂移（P111/P114 先例口径）。

---

## 4 波及面与文档同步清单逐项核对

| 对象 | 处置 | 说明 |
|---|---|---|
| `docs/CONTRACTS{,_EN}.md` | ✅ 修订面 = 第 1 节 A/B/C 八处（CN `:231/:235/:237/:241/:243` + 新段；EN 同位 `:225/:229/:231/:235/:237` + 新段） | 每处附固化证据（hunk + 改前/改后 SHA256，§11.3 审计证据形态） |
| 报告对 `docs/validation/s2-identity-observation-durability-protocol{,_EN}.md` | ✅ 新增（双语镜像全等，含 §12 回填槽；纪律 W 同序同型） | ⑧a 产出 |
| 证据包 `docs/validation/evidence/P126-S2-IDENTITY-OBSERVATION-DURABILITY-PROTOCOL/` | ✅ 新增（MANIFEST + SHA256SUMS 同轮，G8-a/G8-b） | 含 `00-briefing.md`（13.1.10） |
| 台账 `docs/t027/REMAINING_SLICES{,_EN}.md` P126 段 | ✅ 状态更新（停点 1 后回写；完成记录 ⑧b） | 对 |
| `docs/DEV_PLAN{,_EN}.md` P1.9 | ✅ 追加 P126 条目 | 对 |
| 准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md` §12.4 | ✅ **OB-162 登记行 + 「同类额度例外处置记录」块 ① 例外行**；**不升版**（v1.96 不动；零规则语义变更） | ① 例外行字段 = 片号 P126 / 角色 ① / 例外形态 = 对照位白名单外模型临时授权（`Kimi K3.1 Pro (copilot)`）/ 同类第 1 例 / 去向 = 本块挂账 |
| `docs/ADR_REGISTER{,_EN}.md` | ⚠️ **仅当停点 1 裁定**；默认**不立 ADR** | 见第 8 节建议 |
| `schemas/**` | ✅ **零改动声明**（38 件磁盘实测不动）：本片无新 wire 记录、无新 store-local 记录、无 schema 字段变更 | 若 ③/⑤/⑦ 判定叙述句隐含可机检语义需 schema ⇒ **停报用户裁定** |
| `testdata/contracts/**`（fixtures 157） | ✅ **零改动**：不新增 `semantic.js` 规则、不新增判据，接入语义属叙述性协议句；判据落地留给后续实现片 | 同上停报条款 |
| `tools/gates/cjk-newwords.txt` | ✅ 按需；目标 = **改写规避、零登记** | 同上停报条款 |
| `tools/gates/g6-whitelist.txt` | ✅ 不动 | — |

**显式列不动清单**：门表 `docs/validation/s1-exit{,_EN}.md`、准则规则语义（v1.96；仅 §12.4 台账行）、`docs/SECURITY{,_EN}.md`、`schemas/**`、`testdata/contracts/**`、`tools/contracts/semantic.js`、`internal/**` 全部生产代码、`tools/gates/**` 判据本体、G5-b 闭集、`ci.yml` / workflows、README、`CHECKLIST_v100` 及更早快照、P112–P125 报告与证据包、sessbridge 仓库、`tmp/` 既有保留目录（P124）。

---

## 5 环境确认

- Windows 本机；**不开 VM、不开代理、探针 0**（本片 docs-only，零真实外部调用；`ai check` 等一律不跑）。
- 无提升腿：本片零测试代码改动；提升 dedicated 双腿 **UNCOVERED**，引用 P124 口径（`s2-sg8-revalidation-2.md` §5/§17：命令包已备、待用户执行回传），本片不重测、不写 PASS。
- ④ 本地验证 = 基线跑：`gofmt`/`go build ./...`/`go vet ./...`/`go test ./...`（零代码改动 ⇒ 基线一致）、npm contracts 4/0、SELFTEST **849/849**、⑨ 三作用域 `TOTAL_FAIL=0`。
- 工具链：本机 go1.27.0，`go.mod` 声明 go 1.22，按 P124 口径可 `GOTOOLCHAIN=go1.22.12` 复跑（按需）。

---

## 6 试点确认

- **ADR-051 双轨① 成立**（P109 试点五项指标全达标）⇒ 本准则视为通过试点；**试点顺延序列终结** ⇒ **P126 非试点、无顺延**：无需 `[PILOT]` 起跑、无需顺延登记；报告如实引 ADR-051（P120 先例口径）。

---

## 7 停点 1 五项候选的推荐 + 风险标注（不得自行决定）

**a. 契约修订面 + 双案采用裁定**
- **A 案（推荐）**：第 1 节八处修订面——身份域 `:1` 不升版 + 加法式接入语义；`:233/:245`/附件 C 零接触；改动面 CN=EN 约 +16/-2。
- **B 案（不推荐，供对照）**：身份域升 `:2` + 迁移 P120 资产（域常量、11 fixtures、3 钉住测试、semantic.js 规则全量重做）。代价 = 否定 P120 已入库语义、违背既有锚不迁移、成本数倍。
- 风险标注：A 案仅剩时点句改写两处（F-1 低）；B 案引入 F-1 高 + 波及 schemas 风险。

**b. 双语等价与守恒计划**：照第 3 节执行（numstat 对称、六形状、G4b 改写规避、G6-4 措辞规避、改动面最小化）。

**c. 波及面与文档同步清单**：照第 4 节执行（schemas/fixtures 零改动声明 + 停报条款）。

**d. 环境**：照第 5 节（Windows 本机、无 VM/代理、探针 0、提升腿 UNCOVERED 引 P124）。

**e. 试点 + 模型与轮次**：非试点、无顺延；模型与轮次照起跑消息额度口径披露执行——主控 `DeepSeek V4.1 Flash` Max 全程一档（起跑同轮授权，§13.1.8 不触发升级）；① 双案 2 读（主案 = 本方案，`DeepSeek V4 Pro`；对照案 = `Kimi K3.1 Pro (copilot)` 1 读）；⑤ 1+1；⑥ ≤3 必做；盲审 1（§7.7 身份语义必抽，`GPT-5.3-Codex` 常规档）；⑦ `GPT-6.2 Sol` Max 1+3 + `Gemini 4 Neon` Extra High 交叉 1（深水轮组合）；GLM ×3；②③⑧ 实派；**探针 0；不升档、不加轮**。
- **风险标注（F-3，Medium）**：`Kimi K3.1 Pro (copilot)` 不在 §2.2 白名单闭集（黑名单全称 ID 仅 `kimi-k3`，非同 ID，但 §2.4 兜底 = 凡未列入 §2.2 不得调用）⇒ 对照案 1 读依赖用户**同轮**临时授权（§1.7.4 五要素齐备：裁决人 = 用户；日期 = 2026-12-16；理由 = 双案对照独立性；依据 = 起跑消息原文；范围 = 仅本片 ①-对照 1 读；代价 = 不占 Copilot 预算额度另计），须登记 **OB-162 + ① 例外块**、明写「不得作为先例、不入白名单」。若用户不确认 ⇒ 只跑 ①-主案，对照案免执行并如实登记。

---

## 8 风险清单与停止条件命中检查；ADR 登记建议

**风险清单（Medium+ 显式标注）**：

| 编号 | 级别 | 内容 | 缓解 |
|---|---|---|---|
| R-1 | **Medium** | 域版本裁定（升 `:2` 将作废 P120 资产；不升则接入语义不得触及向量） | 推荐不升版；接入句严格限定为「携带/缺失/对证/不迁移」四形态，不写向量变化 |
| R-2 | **Medium** | `:243` 新增句被误读为「Windows 即将 proven / 可豁免 AT-23」 | B1 拟句内置四重否定保险（前置不满足保持 unproven、unresolved/disproven 按 unproven 执行、不豁免 AT-23、B3b 分级不构成整体升级）；`:243` 既有禁句逐字保留 |
| R-3 | **Medium** | ①-对照 `Kimi K3.1 Pro` 白名单闭集外 | 停点 1 同轮授权确认 + OB-162/① 例外块独立留痕；未确认则免执行 |
| R-4 | Low | 叙述句隐含可机检语义、③/⑦ 要求 fixtures/schema | 零改动声明 + 停报条款（若判定需动 ⇒ 停下报用户，不自扩） |
| R-5 | Low | `:231/:235` 时点句改写造成 P124/P125 冻结报告锚点漂移 | §11.1 不追改；P126 报告登记漂移 |
| R-6 | Low | 改动面超预估（numstat 不对称判红） | 每处修订 CN/EN 同轮同形落盘，⑨ 三作用域 + G3(a) 预检 |

**停止条件命中检查**：
- 本片为协议先行 docs-only；S-G8 维持 blocked、不宣称解锁、门表零改动（ADR-044(c)/ADR-045/ADR-049/ADR-051 硬边界均满足）。
- 无真实候选、无机器状态、无秘密/网络面；探针 0、无 VM/代理、无提升腿（UNCOVERED 引 P124）⇒ 无 §7.6/§13.1.19 面触发。
- 额度：① 双案 2 读、⑤ 1+1、⑥ ≤3、⑦ 1+3、盲审 +1、Neon 1、GLM ×3 均在起跑消息授权内；超限即停报（§7.5）。
- 停点 1 未裁定或 ①-对照授权未确认 ⇒ **停在停点 1**，不得自行继续（§1.7.5 停点代裁禁令）。

**ADR 登记建议**：
- 默认**不立 ADR**。留痕形态 = 报告 + 契约句自身 + **OB-162（§12.4）+ 「同类额度例外处置记录」块 ① 例外行**（不升版、只增不删）。
- 仅当停点 1 裁定出现以下任一情形才按 OB-37 元规则立 ADR（候选 ADR-052）：(i) 用户裁定域版本升 `:2`（含规则语义变更、超 §2.2 字面）；(ii) 用户希望把「域版本不升版」作为可引用决策记录长期留痕。两种情形均须四要素 + 「不得作为先例」标注 + 如实登记性质。

---

**方案书完。** 本回复为 ① 主案（`deep-reasoner` + `DeepSeek V4 Pro`）只读输出，未修改任何文件；对照案（`Kimi K3.1 Pro`）与双案采用裁定待主控编排与停点 1 用户裁决。