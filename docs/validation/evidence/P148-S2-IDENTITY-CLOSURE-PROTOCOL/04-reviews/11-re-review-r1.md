# 归档件 — ⑦ r2 复审 #1（independent-reviewer / GPT-6.2 Sol Max）（逐字转录）

- 档案：`04-reviews/11-re-review-r1.md`；回执：`06-dispatch-receipts/11-role7-r2.md`
- 来源：会话日志 `transcripts/4689b71f-….jsonl` 第 3799 行（assistant.message，逐字转录、未改写）
- 说明：本件为评审轮次的原样输出；结论行与严重度口径以本件为准。

---

最终日志的 G4a 明确排除了 17 个证据路径，不能用来证明两份 freedom-list 的编码。复审会把这类未独立复算的读数单列，并指出仍未闭环的激活措辞和验收时点。**编号清单**
1. **M-1 激活语义：未闭环。** [CN](docs/CONTRACTS.md#L247) / [EN](docs/CONTRACTS_EN.md#L241) 的新增条件彼此对应，也符合生产事实：[旧构建只预建 R/C/L/T 四槽](internal/adapters/agent_runner_replay_store_c6_enable.go#L218)，仍可置 `slotsActive=true`，两类新增记录仍走普通读取。但同段发布、读取总则仍写成槽路径一旦激活，五类就全部走槽。四槽 store 是反例。
2. **M-2 自由度清单：原缺项已整改，另有登记问题。** [固定路径件](docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL-freedom-list.md)和[包内件](docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/freedom-list.md)可见正文一致，均为 10 条、5 列；F-9/F-10 分别对应修订 8/9。回执记 `2,482 bytes`，未独立比对字节。双语台账仍把包内副本登记为落盘路径。
3. **M-3 A-5/A-6：未闭环。** [§10](docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/01-plan/01-proposal-r1.md#L203) 已补工作树与 index 的 SHA256 比对、各作用域覆盖清单，以及实际 CI 的 P148 提交绑定与包级 `ok <pkg>` 要求。但[步骤 0 输入清单](docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/input-list.md#L26)仅列冻结范围，没有逐路径清单，且 `P125–P147` 与 A-5 点名的 9 片口径不同。A-6 也未分开提交前本地 `scope=ci` 与提交后实际 CI；步骤 0 的 CI 日志只覆盖 v126 的 2 个文件。
4. **M-4 A-8：口径已妥善整改。** [归档补丁](docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/02-contract/contracts.diff)新旧两侧匹配五名闭集句、R2 兜底句及 P137 `terminals/` 句，双语共 6 处；附件 C 的 5 个数据行无增删。修订 8 的可见性句仍在双语补丁中。未独立对 `HEAD` 重算整段字节。
5. **M-5 S-G1：已妥善整改。** [P143 §3.3](docs/validation/p143-s2-sg1-reassessment.md#L49)确为重评触发条件和证据要求；[§3.2](docs/validation/p143-s2-sg1-reassessment.md#L37)单列真实启动、准入证据、计费记录，不以 S-G8 的 P1/P2/P3 代入。
6. **Low-1 台账时态：已妥善整改。** [CN](docs/t027/REMAINING_SLICES.md#L3878)「按草案执行（核验时点在 ⑨）」与 [EN](docs/t027/REMAINING_SLICES_EN.md#L3865)「to be executed as drafted (verified at ⑨)」对应。已有日志中 G3(a)、G1(e)、G6-1 均 PASS，G6-1 扫描 66 行。
7. **修订 9 数值：文本核对一致，原始字节未复算。** 归档补丁共 16 条增删行，契约各 `4/4`；最终 tree 日志也记录 ADR 各 `1/0`、台账各 `27/1`。[修订记录](docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/02-contract/contract-revision-record.md#L11)登记的 SHA256 与预期一致：CN `7ad45be38b9edd994b57a882d84fa1e3565b64a61d0657bba8daaafa81835dc5`，EN `9a8d26efc00c01c5a90f2e59888c6693f0ce9cdeb0e44b9a3a95ba267b2dc28d`。补丁回执记 `101,303 bytes`，摘要前缀与预期 `835901874cc0da6a6c03a7893fbd126f76c03945313319a4ee1a1e9828df9221` 一致；未独立验证完整摘要或与 live diff 同字节。
8. **修订与授权登记：已更新。** 修订记录 §1 有盲审及 ⑦ r1 整改注记，§2 有修订 9，§4 有 ADR 说明。[ADR-074 CN](docs/ADR_REGISTER.md#L85) / [EN](docs/ADR_REGISTER_EN.md#L86)均补记修订 9，且各为四列、闭合。停点裁定未授权本片迁移旧 plain 文件、接生产实现或解锁门禁。
9. **越界：最终状态未独立核验。** [③ 报告](docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/03-verify/tester-report.md#L32)的早期读数为 8 个文档修改、12 个证据新增，无禁改路径，cached 为空，`git diff --check` 零输出；不能替代修订 9 后的三项 Git 核验。
10. **门禁：已有最终日志仅 G8-a 失败。** [tree 日志](tmp/P148-S2-IDENTITY-CLOSURE-PROTOCOL/04-measured/gate-tree-after-finalfix.txt)显示 `changed=25`、`TOTAL_FAIL=1`，唯一 FAIL 是 ⑧a 封包前的 G8-a；G1-a、G3(a)、G4a、G4b（`newCjk=621 unknown=[]`）、G6-4、G8-d、G9 均 PASS。G8-b 为 INFO，不是 PASS。本轮未重跑。
11. **编码：证据件未闭环。** G4a 的 25 路径中有 17 个证据路径被排除，包括固定路径 freedom-list。③ 的旧时点编码检查不能证明修订 9 后的交付件全部为 BOM+LF。

**发现清单**
Medium | [docs/CONTRACTS.md:247](docs/CONTRACTS.md#L247) | 旧四槽激活仍可触发“五类均走槽”的总则读法，与修订 9 冲突 | CN/EN 同步限定：预建、发布可见性和读取按实际激活的记录类适用，旧构建只激活四槽，新两类须六槽预建成功。  
Medium | [01-proposal-r1.md:203](docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/01-plan/01-proposal-r1.md#L203) | A-5 引用的冻结范围未形成可重放的逐路径清单，且与 §5 范围不一致 | 绑定步骤 0 提交和排序后的完整路径清单，再逐件比较基线、工作树及 index 字节。  
Medium | [01-proposal-r1.md:203](docs/validation/evidence/P148-S2-IDENTITY-CLOSURE-PROTOCOL/01-plan/01-proposal-r1.md#L203) | A-6 用提交后的实际 CI 定义 `ci`，未保留[准则要求的提交前三作用域全绿](docs/DELIVERY_DIRECTIVE.md#L1409) | 分列提交前本地三作用域与提交后 P148 CI 回填；无法覆盖候选时标待验，不以 v126 读数替代。  
Low | [REMAINING_SLICES.md:3872](docs/t027/REMAINING_SLICES.md#L3872) | CN/EN 台账仍把包内件写成自由度清单的正式落盘路径 | 两侧改指 §1.7.3 根级固定路径，包内件注明为审查副本。

**总体结论：** 3 Medium、1 Low。本轮未修改文件；审查模式仅允许读取与搜索，最终 Git、门禁重跑及原始字节断言仍需由具备执行权限的角色补验。

RE-REVIEW: FINDINGS
