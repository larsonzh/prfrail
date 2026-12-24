TEST: PASS WITH FINDINGS

## 一、必核项核验表

| 项 | 结论 | 证据 |
|---|---|---|
| 1 六处改动逐项落地、与草案语义一致 | **PASS**（含 2 处非逐字差异，见 F-1） | 1 改动 1 的 CN 全文与草案逐字匹配（匹配 1 次）；EN 的 “(seam scope) Only R/C and L/T…” 匹配 1 次。2 改动 2 的 CN 整句、EN 整句分别匹配 1 次，位置在「不得分批。」/「must not batch it.」之后、「预建失败语义」之前（次序核验 ORDER-OK）。3 改动 3 的 CN/EN 槽路径句匹配 1 次（路径 `launches/intent.<requestId>.jsonl`、`terminals/terminal-intent.<requestId>.jsonl` 与 `CONTRACTS.md:257/:263`、`internal/adapters/agent_runner_replay_store_terminals.go:264` 一致）。4 改动 4 的 CN/EN 已落地（`CN:247`、`EN:241`），形式为「（L/T 槽取证映射）…按本句逐项适用：…；…；…，变异臂…」；草案中的「逐项映射——」「(b)」「(c)」标签已压缩，语义等价。5 改动 5 已落地：以括注「（记录类覆盖边界：经本修订扩展后…」，与保留的「升级只解除该证据所覆盖记录类对应的拒绝」组合）；草案中的整句替换句「本句不改变平台级 unproven 默认态与三态口径」未写入，但同段既有句已承载该义（`CN:245`/`EN:239`）。6 改动 6 的 CN 注记句、EN 注记句均匹配 1 次（`CN:310`、`EN:298`）。旧句清零：「仅 R/C 记录采用槽容器」「Only R/C records use the slot container」「仅 R/C 记录文件」「R/C record files only」均出现 0 次。 |
| 2 A-1 一致性修正 | **PASS**（披露充分；授权归属见 F-6） | 该修正为最小替换：CN「该平台**仅 R/C 记录文件**」→「该平台**R/C 与 L/T 记录文件**」（新串 1 次／旧串 0 次）；EN「**R/C record files only**」→「**R/C and L/T record files**」（新串 1 次／旧串 0 次）。句内其余逐字未动（句子级 diff 仅此一段）。`contract-revision-record.md §3` 明示这是第六处清单之外的机械一致性修正，并给出回退路径。 |
| 3 守恒句未改 | **PASS** | `git diff --numstat`：CN 与 EN 均为 `4/4`，且各自恰改 4 行（CN `243/245/247/310`，EN `237/239/241/298`）。逐行分词比对：CN `245` 仅「记录类覆盖边界」括注变化；CN `247` 仅「接缝范围」句替换＋四处追加；其余句零变动。守恒句出现次数核验均正常（CN/EN）：三要件本体（`(a) 可复现注入或对照证据` 2 次）、`unresolved`/`disproven` 按 `unproven` 行为执行（1）、C2 的 P′ 完整括注（1）、`（仲裁协议）`（1）、`（失败重试）`（1）、`（前置条件）`（1）、`（平台等级分层）`（1）、`（非 Windows 零影响）`（1）、`（三时点）`（1）、`（未提交中间态…）`（1）、`launch-intent 与 R 同规则`（1）、终局「结算之前拒绝」（1）、附件 C 表头表体（1）；`launch 回执段`（`:257`）与`终局发布段`（`:263`）不在 diff 内。 |
| 4 CN/EN 等价与 numstat 对称 | **PASS**（标点差异见 F-5） | 两文件 `+4/-4` 对称；四个改动点语义镜像：1、2、3、4、5、6 的 CN/EN 句一一对应，改动 4/5 的压缩形式两侧一致。 |
| 5 越界检查 | **PASS** | `git status --porcelain`：只有 `docs/CONTRACTS.md`、`docs/CONTRACTS_EN.md`、`docs/ADR_REGISTER{,_EN}.md`、`docs/DEV_PLAN{,_EN}.md`、`docs/t027/REMAINING_SLICES{,_EN}.md` 修改，另有未跟踪证据包目录 `docs/validation/evidence/P137-…/`；`schemas/`、`internal/`、`tools/`、`docs/DELIVERY_DIRECTIVE.md`（准则 v1.99）、`p136/…`、`t027-b3b-…` 均零修改。新句无任何等级升级/门解锁宣称，并写明「L/T 槽取证完成前 L/T 恒 unproven 拒绝维持」。 |
| 6 残余歧义 | **PASS WITH FINDINGS** | 见 F-2～F-5、F-7。空槽 absent 口径无冲突：新句「已预建但从未发布（payloadLen 恒 0）的 L/T 槽恒读作 absent，不判 corruption」与既有「未提交中间态 ⇒ absent」及「分配记录已持久化而槽缺失 = corruption」自洽。 |
| 7 锚点定位 | **PASS** | 程序定位与记录一致：CN `243`（A-1）、`245`（覆盖边界）、`247`（接缝、预建全集、槽格式、取证映射）、`310`（附件 C 注记）；EN `237/239/241/298`，逐行匹配无误。 |

## 二、发现清单

- **F-1｜Low**：改动 4/5 未逐字遵循草案（改动 4 压缩 `(b)(c)` 标签与连接符；改动 5 采用最小括注替换，省略草案尾句）。语义等价、双语镜像一致，但与停点 1 裁定 a「六处改动照 01-proposal-r1.md 草案全文执行」字面有差。建议：由 ⑦ 明确接受该压缩形式，或在修订记录登记「草案压缩，语义等价」。
- **F-2｜Low**：C6 定义句仍写「每 requestId 的 **R/C** 记录文件作为槽文件在首次派发前预建」（`CN:247`/`EN:241`），附件 C 表头括注仍为「R 槽与 C 槽各自适用」（`CN:310`/`EN:298`）。扩展义由追加句承担，定义面未闭环。建议：后续修订统一定义句，或补一句「定义句中的 R/C 经本修订扩展为 R/C 与 L/T」。
- **F-3｜Low**：`CONTRACTS.md:257/:263`（EN `:251/:257`）的 L/T 协议段仍写「必须先以 **no-replace 单调发布** `launches/intent…`/`terminals/terminal-intent…`」，没有激活条件括注；A-1 的槽头可见性句位于 replay store 段，且「维持本段既有口径逐字不变」限定「本段」。激活后存在口径张力（契约实义已由 A-1 的「L/T 记录文件发布可见性以槽内头标志提交为准」覆盖，但作用域措辞不够明确）。建议：在 L/T 两段补「激活槽实现时按 C6 槽内头标志判定」。
- **F-4｜Low**：`prebuild-set.jsonl` 的 L/T 条目字段/路径表示未定义（仅写「预建全集持久化记录与重开核验覆盖 L/T 槽路径，口径与 R/C 槽相同」）。对 P138 实现存在约定空白，建议在接线片或后续修订明确字段形态。
- **F-5｜Low**：EN 附件 C 注记缺句号：CN「…不属于任何 cut）。本表…」，EN「…belongs to no cut) This table…」（`EN:298`）。建议补句号以保持逐句等价。
- **F-6｜Low（程序）**：A-1 为第七处、在六处清单之外；披露充分（修订记录 §3）且与裁定 a.1 的迁移范围一致。建议 ⑦ 复核明确其授权归属。
- **F-7｜Low**：`launches/`、`terminals/` 同目录混存槽文件（intent）与普通文件（identity/closure），契约未写「读取方按精确路径匹配、互不影响」。方案书开放风险 3 未在契约层闭环，建议补一句。

## 三、结论摘要

六处修订与 A-1 一致性修正均已在 `docs/CONTRACTS.md` / `docs/CONTRACTS_EN.md` 落地：改动 1 逐字匹配，改动 2/3/6 逐字匹配，改动 4/5 语义等价（压缩表述）。守恒句逐字未改，仅 8 行（CN/EN 各 4 行）变动；numstat 对称 `+4/-4`；锚点 CN `:243/:245/:247/:310` ↔ EN `:237/:239/:241/:298` 如实；无越界修改（无等级升级宣称、门表/准则/schemas/fixtures/代码/tools 均零改动）。残余问题均为 Low 级措辞、定义面与标点问题，不构成契约事实错误或阻断。

TEST: DONE
