CROSS-REVIEW: FINDINGS

## 结论摘要

基于独立输入包与工作区磁盘实读，对 P137（`S2-LT-DURABILITY-CONTRACT-AMENDMENT`）六维度复核结论如下：

1. **停点 1 裁定与边界合规（部分有缺口）**：停点 1 采纳的 S1（L/T 纳入 C6 预建槽容器）六处主体改动已落地，`launch-identity`、`terminal-closure` 及其它 store-local 记录维持禁迁句，C6 接缝范围句「停下升级用户裁决」已落地。额外三处一致性修正（[docs/CONTRACTS.md](docs/CONTRACTS.md#L243) 的 A-1、[docs/CONTRACTS.md](docs/CONTRACTS.md#L247) 的 C6 定义、[docs/CONTRACTS.md](docs/CONTRACTS.md#L245) 的按记录类分别判定限定）均属停点 1 裁定 a.1 的机械推论且已在 [docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contract-revision-record.md](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contract-revision-record.md) 如实披露，不构成越界扩域；但协议文本自身仍存在三处中级语义/一致性缺口（N-1 至 N-3）及证据包两份 `.md` 编码硬规则违规（N-4）。
2. **机制、允许集表、三要件映射与覆盖边界**：S1 单轨选型自洽；附件 C 采用「表头扩展、不复制表体、按 L/T/R-C 独立复算」方向正确，但未定义表体 `{dispatched-unknown}` 对 L/T 槽的映射（N-1）；覆盖边界句及「按记录类分别判定」有效消除了 C6 定义扩域后对已取证 R/C 的误伤，但 Change 3 末句缺少槽路径激活前提（N-2），Change 4 存在自指代词与英文术语漂移（N-5）。
3. **守恒句、双语等价与对称性（通过，附 1 项低级瑕疵）**：
   - 核对 SHA256：CN `a81864cf9ac133a7405261471c965978182ad7101601a0365d3e5dde8f9a7529`、EN `17a0d46c88d38b603f87cd73263e6a4ca75879f2ba014f7af8b8c2182f35db47`，[docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contracts.diff](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contracts.diff) 与当前 `git diff HEAD` 逐字节全等（83,603 B）。
   - `git diff --numstat` 全部双语对严格对称：[docs/CONTRACTS.md](docs/CONTRACTS.md) / [docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md) 各 `+4/-4`；[docs/ADR_REGISTER.md](docs/ADR_REGISTER.md) / [docs/ADR_REGISTER_EN.md](docs/ADR_REGISTER_EN.md) 各 `+1/-0`；[docs/DEV_PLAN.md](docs/DEV_PLAN.md) / [docs/DEV_PLAN_EN.md](docs/DEV_PLAN_EN.md) 各 `+2/-0`；[docs/t027/REMAINING_SLICES.md](docs/t027/REMAINING_SLICES.md) / [docs/t027/REMAINING_SLICES_EN.md](docs/t027/REMAINING_SLICES_EN.md) 各 `+29/-1`。
   - 全部守恒句（三要件本体、解锁边界、`unresolved`/`disproven` 按 `unproven` 执行、禁止句式、B3b 分级句、C2 前提 P′ 括注纪律、`（平台等级分层）`、`（非 Windows 零影响）`、launch/terminal 既有段落、附件 C 表体与规则句）经逐字比对 100% 未改。CN/EN 整体逐句等价，仅 Change 4 存在 1 处术语直译与反引号不对称（N-5）。
4. **红线与零触面（通过）**：零等级升级或 S-G1/S-G8 解锁宣称；准则（[docs/DELIVERY_DIRECTIVE.md](docs/DELIVERY_DIRECTIVE.md) v1.99）、门表（[docs/validation/s1-exit.md](docs/validation/s1-exit.md) 及 `_EN`）、`schemas/`、`testdata/`（157 fixtures）、`tools/gates/**`、`internal/`、`cmd/` 及姊妹仓 `sessbridge` 均为零改动。
5. **与 P136 / B3b / C2 纪律一致性（通过）**：与 P136 机制 D（plain link 不构成契约承认机制、L/T 恒 `unproven`、解析器零改动）、B3b 分级结论及 C2 前提 P′ 完整括注纪律一致，新增文本中未出现任何截断式 `C2 proven`。

发现汇总：Critical 0 / High 0 / **Medium 4（N-1..N-4）** / **Low 2（N-5..N-6）**。

---

## 发现清单

### N-1 | Medium | 附件 C 表体 `{dispatched-unknown}` 对 L/T 槽缺少恢复态映射定义
- **定位**：[docs/CONTRACTS.md](docs/CONTRACTS.md#L310-L322)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L298-L310)（及三时点句 [docs/CONTRACTS.md](docs/CONTRACTS.md#L247) / [docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L241)）
- **证据**：附件 C 表头新增「本表对 L/T 槽逐切点适用（允许集不变）」，但表体 `slot-header-written` / `slot-header-synced` 的允许集字面均为 `{dispatched-unknown}` / `{absent, dispatched-unknown}`。按 [docs/CONTRACTS.md](docs/CONTRACTS.md#L259) 与现有 C6 复算器实现 [tools/p134-rig/Get-P134Verdict.ps1](tools/p134-rig/Get-P134Verdict.ps1#L310-L328)，`dispatched-unknown` 是仅 R 已发布时的 replay-store 态（`unknown-block`）；L 槽与 T 槽在发布**之前** R 已存在，replay 态本来就是 `dispatched-unknown`，且 L/T 自身提交后并不产生新的 `dispatched-unknown` 态（对应的是单槽已提交 / `present-complete`）。字面写「允许集不变」而未声明单槽映射，会使 B1 前置 (ii)「允许集按附件 C 逐轮可复算」在后续 P139 验收器侧产生歧义；同句前括注也仍仅称「R 槽与 C 槽各自适用」。
- **建议**：不改、不复制表体；仅在附件 C 表头追加句内补一句单槽态映射（CN/EN 同步）：说明表内 `dispatched-unknown` 在 L/T 槽轮次中对应「该单槽头已提交（`payloadLen>0` / 已发布态）」，`absent` 对应「该单槽未提交或空槽」，不与 replay-store 级 R-only 态混同。

### N-2 | Medium | Change 3 末句缺少「槽路径激活」前提限定，与激活语义及非 Windows 零影响句字面冲突
- **定位**：[docs/CONTRACTS.md](docs/CONTRACTS.md#L247)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L241)（`（槽容器格式）`段末）
- **证据**：CN 写「L/T 记录的读取方按槽头 payloadLen 判定已发布，不按目录项创建判定。」EN 写「readers of L/T records decide publication by the in-slot header payloadLen, never by directory-entry creation.」该句主语为泛称「L/T 记录的读取方」且用了绝对否定「never / 不按」，未限定「仅在槽路径已激活的 store 中」。与同段 `（激活语义）`（「构建携带实现但未预建成功的 store（含未调用预建的非生产入口）维持普通记录路径逐字不变」）、`（非 Windows 零影响）`（「Unix 路径与既有 proven 实例不受本条款任何影响」）以及 [docs/CONTRACTS.md](docs/CONTRACTS.md#L243)（「未激活的平台与激活前的实现维持本段既有口径逐字不变」）存在字面冲突。
- **建议**：在 CN/EN 该句前补齐激活前提限定（如「槽路径激活后，L/T 槽的读取方按槽头 payloadLen 判定已发布，不按目录项创建判定；未激活 store 与非 Windows 路径维持既有普通记录读取不变」/ `When the slot path is activated, readers of L/T slots decide publication by the in-slot header payloadLen rather than by directory-entry creation; non-activated stores and non-Windows paths keep ordinary record reading unchanged`）。

### N-3 | Medium | L257 / L263「以同样规则发布」跨段指代与禁迁句冲突，且 `terminals/` 缺构造引导与路径安全契约句
- **定位**：[docs/CONTRACTS.md](docs/CONTRACTS.md#L249)、[docs/CONTRACTS.md](docs/CONTRACTS.md#L257)、[docs/CONTRACTS.md](docs/CONTRACTS.md#L261)、[docs/CONTRACTS.md](docs/CONTRACTS.md#L263)（EN 对应 [docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L243)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L251)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L255)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L257)）
- **证据**：
  1. [docs/CONTRACTS.md](docs/CONTRACTS.md#L257) 要求先发布 `launches/intent.<requestId>.jsonl`，随后「spawn 成功后必须**以同样规则发布** `launches/identity.<launchId>.jsonl`」；[docs/CONTRACTS.md](docs/CONTRACTS.md#L263) 要求先发布 `terminals/terminal-intent.<requestId>.jsonl`，「最后**以同样规则发布** `terminals/terminal-closure.<requestId>.jsonl`」。在 [docs/CONTRACTS.md](docs/CONTRACTS.md#L243) 已将 L/T 纳入槽容器激活覆盖、同时 [docs/CONTRACTS.md](docs/CONTRACTS.md#L247) 显式禁止 `launch-identity` 与 `terminal-closure` 迁入槽容器之后，这两处「以同样规则发布」（`under the same rules`）产生指代歧义（易被读成 identity/closure 也随 intent 切入槽容器），且两段未像 [docs/CONTRACTS.md](docs/CONTRACTS.md#L243) 那样指向 C6 激活覆盖条件。将此类契约句括注延后到代码接线片 P138（见 [docs/t027/REMAINING_SLICES.md](docs/t027/REMAINING_SLICES.md#L3558) 的 F-3）也与「协议先行」存在张力。
  2. [docs/CONTRACTS.md](docs/CONTRACTS.md#L249) 与 [docs/CONTRACTS.md](docs/CONTRACTS.md#L261) 显式规定生产构造器创建/确认并复检 `requests/`、`completions/`、`launches/`（含 symlink/reparse 与 `ownership.json` 缺失非空即 corruption），但 `terminals/` 至今无对应契约句；本次将 T 槽（`terminals/terminal-intent.<requestId>.jsonl`）纳入首次派发前 `PrebuildReplaySlots` 预建全集后，契约隐含依赖 `terminals/` 在预建前已完成同等引导与路径安全校验却未在协议中声明。
- **建议**：在不动 L257/L263 `unproven` 守恒句的前提下，在本片（或明确登记为 P138 代码前的协议先行前置步骤）澄清：激活 C6 槽路径时仅 L/T（`intent`/`terminal-intent`）走槽头提交，而 `launch-identity` / `terminal-closure` 仍按普通 no-replace 发布（不迁入槽容器）；并补齐 `terminals/` 与 `launches/` 同等的构造器引导、symlink/reparse 复检与所有权纪律句。

### N-4 | Medium | P137 证据包内两份核心 Markdown 文件违反编码硬规则（无 BOM + CRLF）
- **定位**：[docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-stop1/02-stop1-ruling.md](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-stop1/02-stop1-ruling.md)、[docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contract-revision-record.md](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/02-contract/contract-revision-record.md)
- **证据**：按 [docs/CODING_CONVENTIONS.md](docs/CODING_CONVENTIONS.md#L1-L25) 硬规则，所有入库 `.md` 必须为 UTF-8 **with BOM** + **LF**。实测上述两份待入库证据 `.md` 文件均为 `BOM=false` 且含 CRLF（分别为 40 处与 63 处 CRLF），将在 ⑨ 触发 G4a 门禁失败。（注：[docs/CONTRACTS.md](docs/CONTRACTS.md)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md) 及其余 6 个已改仓库 `.md` 均已通过 `BOM=true, CRLF=0` 核验。）
- **建议**：在 ⑧a / ⑨ 前对证据包内全部 `.md` 做无语义修改的编码规范化（UTF-8 with BOM + LF），并在生成 `SHA256SUMS.txt` 前复检全包编码。

### N-5 | Low | Change 4「按本句逐项适用」指代自指、EN `measured caliber` 术语失真及反引号不对称
- **定位**：[docs/CONTRACTS.md](docs/CONTRACTS.md#L247)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L241)（`（L/T 槽取证映射）` / `(L/T slot evidence mapping)`）
- **证据**：
  1. 与 [docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/01-plan/01-proposal-r1.md](docs/validation/evidence/P137-S2-LT-DURABILITY-CONTRACT-AMENDMENT/01-plan/01-proposal-r1.md) 草案不同，实际落地将该句独立为新括注小节 `（L/T 槽取证映射）`；句首仍写「L/T 槽取证按**本句**逐项适用」/ `applies this sentence item by item`，字面指代自身而非前一小节 `（逐项取证）`（且前小节含 `disproven` 句，本小节仅写 `unresolved`）。
  2. 草案 EN 原为 `measured payload size` 且带 `(b)`/`(c)` 与 `within one gate`，实际 EN 改写为 `measured caliber`（中文「口径」生硬直译，偏离载荷字节尺寸语义）。
  3. 反引号不对称：CN 为 `L/T 恒 unproven 拒绝维持`（无反引号），EN 为 ``constant-`unproven` rejection``（有反引号），致 L247/L241 新增反引号数为 CN +6 vs EN +8。
- **建议**：将「按本句」改为「按前款（逐项取证）」/ `applies the preceding (item-by-item evidence) clause`；EN `measured caliber` 改回 `measured payload size`（并补 `within one gate`）；CN 补 `` `unproven` `` 反引号对齐双语格式。

### N-6 | Low | 契约溯源锚与反外推边界可进一步收紧（含 P138 `prebuild-set.jsonl` 兼容提示）
- **定位**：[docs/CONTRACTS.md](docs/CONTRACTS.md#L245)、[docs/CONTRACTS.md](docs/CONTRACTS.md#L247)（EN 对应 [docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L239)、[docs/CONTRACTS_EN.md](docs/CONTRACTS_EN.md#L241)）
- **证据**：
  1. Change 1 写「由用户停点 1 裁定为 L/T 两项」/ `ruled by the user at stop point 1 as L/T only`，未标注切片号/日期/ADR（同段其它裁定均带 `2026-11-04` 锚），长期阅读时「停点 1」指代不明。
  2. 停点 1 连带裁定 a.4（R4：P136 五十轮 plain link 证据不得外推为 L/T 槽证据）已入 [docs/ADR_REGISTER.md](docs/ADR_REGISTER.md#L75)（ADR-064）与 [docs/t027/REMAINING_SLICES.md](docs/t027/REMAINING_SLICES.md#L3556)，在 [docs/CONTRACTS.md](docs/CONTRACTS.md#L247) 中仅通过注入点与「L/T 槽取证完成前」隐含表达；同时 [docs/CONTRACTS.md](docs/CONTRACTS.md#L245) 显式禁 R/C↔L/T 互推，对 L↔T 互推仅靠「各记录类须各自证据覆盖」涵盖。
  3. 预建全集扩至 4 槽/requestId 后，既有仅含 2 槽的旧 `prebuild-set.jsonl`（[docs/t027/REMAINING_SLICES.md](docs/t027/REMAINING_SLICES.md#L3558) 已记为 P138 输入 F-4）在重开时会因缺失 L/T 槽触发 corruption fail-closed，属安全默认但需在 P138 明确版本/字段演化口径。
- **建议**：Change 1 补 `（P137，2026-12-24，ADR-064）` 溯源锚；按需在覆盖边界句显式写出「R/C、L、T 三类互不外推，非槽路径（如 plain link）观测不得折抵槽取证」；F-4 保持在 P138 候选输入与报告开放风险中显式承接。
