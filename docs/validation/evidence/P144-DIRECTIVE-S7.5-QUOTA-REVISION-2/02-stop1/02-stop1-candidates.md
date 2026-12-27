# P144 停点 1 五项候选（主控汇总 · 只给推荐 + 风险标注，不得自行裁定）

> 性质：停点 1 真实停点候选回执；全部结论待用户 2026-12-27 裁定。① 修订方案书原文见 `01-plan/01-proposal-r1.md`（① = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)`；回执 `tmp/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/06-dispatch-receipts/01-design.json`，`startedAt` = 2026-12-27T16:38:53+08:00）。本文件不复制方案书全文，仅汇总候选、推荐与风险标注，并附主控对磁盘事实的补充核对。

## 候选 a：修订方案书（§7.5 修订方向选型 + 修订草案全文 CN/EN + 可机械核验验收断言 + 升版号方案 + §12.4 挂账销项清单 + ⑦ 锁定复核）

- **推荐**：候选 **A —— §7.5「⑦ · M 档」行 1+2 → 1+4**（第 3 次复审只核上一轮 Medium+ 闭合路径、第 4 次复审只核第 3 次复审 Medium+ 闭合路径；收窄口径同 L 档行 v1.98；第 3 次复审以第 2 次复审仍余 Medium+ 为适用前提、第 4 次以第 3 次仍余 Medium+ 为适用前提）；配套：§7.5 修订依据段追加 v1.100 校准段 + 修订触发段尾句补第二例触发链闭环（§1.7.4 (ii) 窗口自 v1.100 整条归零重计）+ §12.4 挂账销项条目（P133 r4/r5 + P134 r4/r5 四条保留不删、不计数）+ §12.4 按比例抽查记录块 P144 判定行（不抽）+ 附录 C.0bl + 头部/§0.3 v1.100 + ADR-070。备选 A′（1+3）/ B（拆行）/ C（不改数值、仅补注，登记型）/ D（维持现状）均已呈列，不推荐。
- **实证依据**：v1.98 归零后新窗口 4 例（P133 r4/r5 = 第 1/2 例（ADR-060）；P134 r4/r5 = 第 3/4 例（OB-165/OB-166））**全部为 M 档中高风险实现片**在 1+2 用尽后的「残余 Medium+ 闭合路径」收窄复审（与 P129 论证的「第 5 读残余 Medium+ 闭合路径读并入额度」同型；P129 升的是 L/治理/高风险行，未覆盖 M 档行）。
- **升版号方案**：v1.99 → **v1.100（MINOR）**；依据 §0.2（MINOR = 规则增补，本片无角色集/流水线结构变更 ⇒ 非 MAJOR）；G1-b 正则已源码核实支持三位 MINOR（`tools/gates/lib/criteria/g1b.js:29,38`）；备选 v2.0 不推荐（§0.2 裁决注记「自 v2.0 起严格按定义」）。
- **可机械核验验收断言**（方案书 §5 的 V-1–V-10）：① §7.5 M 档行「1（终审）+ 4（复审）」与 §0.3 v1.100 行逐字对应、头部版本 = §0.3 最新行 = v1.100（`--check=G1`）；② SELFTEST 849/849 不变；③ `tools/gates/**` 判据本体零改动（SHA256 基线核对）；④ 门表 / CONTRACTS / INSTALLATION / schemas / fixtures（157）零改动（基线 SHA256 + diff 为空）；⑤ 准则对 CN/EN numstat 对称 + 六形状全等 + G3(a.1)；⑥ G4b `unknown=[]`（白名单 65 不变）；⑦ G6-4 零命中；⑧ §12.4 挂账销项：P134 既有条目保留不删、P144 销项条目点名四条；⑨ 抽查块 P144 判定行（不抽）在位；⑩ 附录 C.0bl + 台账 P144 段转正 + ADR-070 + 报告对落盘。
- **§12.4 挂账销项清单**：P134 r4 条目（OB-165）/ P134 r5 条目（OB-166）**保留不删**、由 P144 销项条目统一点名；P133 r4/r5 块内无独立条目（仅 P134 条目引述 + ADR-060）⇒ 销项条目**显式点名**（依据 = ADR-060 + P133 报告）；历史条目（P97–P118、P124–P128、同类计数链、P129 销项行、「待修订挂账」行）全部不动。
- **口径差异（记录态，不代裁）**：ADR-063 ⑤ / ADR-064 / ADR-065 与 v120 快照另称 P136 r4 / P137 r4 / P139 r5「额度例外」未入挂账块逐行账（历史照录口径）；按起跑消息以挂账块逐行核对为准 = 4 例，不追改、不纳入本销项计数；若用户裁定补登 P136/P137/P139 条目 ⇒ 另开授权。
- **⑦ 锁定复核（预设，用户可同轮另裁）**：主读 = `independent-reviewer` + `GPT-6.2 Sol (copilot)` **Max**、**1 终审 + 2 复审**（第 2 次复审收窄输入；方案书 §11 明确：预设低于治理片行 1+4 字面 2 轮，系用户 2026-12-27 裁定、预算背景 = 本月 Copilot Max 已用 99%、**如实标注、不得作先例**；P130 先例 = 治理片行实际用 1+2 余 2；若 2 次复审后仍余 Medium+ ⇒ 按 §7.8.3 额度用尽停报升级，不得援引未用满的 1+4）+ 交叉 = `independent-reviewer` + `Gemini 4 Neon (copilot)` **Extra High** 交叉 1（§5.2 组合条款、双腿同环排期）。
- **风险标注**：**中高**（规则数值语义变更；M 档为主力档；升额不保证收敛——P133 r5 仍 FINDINGS、P134 r5 后靠 fix8 + ③⑤ 复核闭合）；候选 B 与 P129 停点 1「不选拆行」裁定理由冲突；候选 C/D 与修订触发段「不得再以临时授权处置」张力最大、且按停止条件 ⑦ 降为登记型收口；`tools/gates/**` SHA256 基线缺口由 ③ 前补录 HEAD 哈希清单补记（方案书 R-1）。

## 候选 b：双语等价与守恒计划

- **推荐**：采纳方案书 §7：CN 权威、EN 严格同位逐句镜像；准则对 CN/EN numstat 严格对称 + 六形状（行数/标题行号/加粗/竖线/空行/反引号）全等 + G3(a.1)；G6-4 规避（不新增过期字面量；「SELFTEST 849/849 不变」照录 P129/P130 先例形态）；G4b 规避（新字预检、unknown 即停报、**绝不扩白名单**、65 不变）；G6-5/G2 规避（§ 引用可解析、无占位）；G6-7（切片名在 §0.3 与 C.0bl 标题逐字出现）。
- **风险标注**：§7.5 表行与 §12.4 新增行会改变「竖线数 / 加粗数」⇒ CN/EN 必须同增同减（逐行 `**`/`|`/空行等价）；EN 独有句须 CN 配平反引号（OB-73 教训）；语义漂移由 ③/⑤/⑦ 人工核验。

## 候选 c：波及面与文档同步清单（含 COD-1 冲突项）

- **推荐**：按起跑消息 §七 全清单 + 方案书 §8：准则 `docs/DELIVERY_DIRECTIVE{,_EN}.md`（§7.5 M 档行 + 修订依据段 + 触发段尾句 + §0.3 行 + 附录 C.0bl + §12.4 挂账销项 + 抽查块 P144 判定行 + 版本行 v1.100）；报告对 `docs/validation/p144-directive-s7.5-quota-revision-2{,_EN}.md`（含 §12 回填槽）；证据包 `docs/validation/evidence/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/`（MANIFEST + SHA256SUMS 同轮）；台账 `docs/t027/REMAINING_SLICES{,_EN}.md` P144 段；`docs/ADR_REGISTER{,_EN}.md` ADR-070（本片立项 + 停点 1 裁定 + ② 升级条款如触发）；`tools/gates/cjk-newwords.txt` 按需。**显式不动**：门表 s1-exit、CONTRACTS、INSTALLATION、schemas 与 fixtures（157）、`tools/gates/**` 判据本体、生产代码 `internal/**`、v120 及更早快照（冻结）、P125–P143 报告对与证据包（冻结不追改）、README、OPERATIONS、ARCHITECTURE / BUSINESS_WORKFLOWS（连带波及 ⇒ 停报）、SECURITY（连带信任边界 ⇒ 停报）、DOCUMENTATION_PLAN{,_EN}（本片不动——v121 快照片届时更新指针）、S1_SUPPORT_MATRIX / RELEASE_NOTES、sessbridge、tmp/P135-S2-REAL-DISPATCH-PILOT（工作集只读复用）、.github（含 copilot-instructions）。
- **COD-1（起跑消息 ↔ 准则冲突；步骤 0 已登记）**：起跑消息 §四 / §七 要求「DEV_PLAN P1.9 P144 行 / 追加 P144 条目」，准则 §1.8.2 明写「准则治理片不登记 DEV_PLAN（§11.2 的 OB-12 域划分不变）」、§11.2 OB-12「准则治理切片的权威台账 = 附录 C.0–C.0x，不回写 DEV_PLAN」、P129（同型 §7.5 修订治理片）先例未回写 ⇒ 按起跑消息首段「有冲突以准则为准」取准则口径：**步骤 0 不写 DEV_PLAN**。**推荐**：停点 1 确认维持不写；**风险标注**：若用户裁定改写 DEV_PLAN ⇒ 须同轮显式授权 + 在 ADR-070 内登记 OB-12 冲突（不得自行决定）。

## 候选 d：环境确认

- **推荐**：确认 Windows 本机、不开 Ubuntu VM、不开网络代理、探针 0；`GOOS=linux go vet` 对向覆盖编译面 + CI ubuntu 腿（含 Race 腿）补真实测试；⑨ = 三作用域 `TOTAL_FAIL=0` + SELFTEST 849 起 + gofmt/build/vet/linux vet/`go test ./...` + `go test -tags c6slot` + npm contracts（157）+ 双语六形状 + numstat 对称 + G4b `unknown=[]`。
- **风险标注**：本片零生产代码改动 ⇒ 构建面聚焦照旧；提交前无真实 CI 两腿证据（⑩ 授权后观测）；Linux 仅编译面（承继 P124 §5 ④ 平台等价口径、无跨主机等价声称）。

## 候选 e：轮次确认

- **推荐**：确认起跑消息固定的模型与审查链：主控 Flash Max 全程一档；① V4 Pro 1+1（已用 1 读，余 1 = 停点整改后复核）；② `prfrail-implementer` + Flash **默认不派**（治理片零实现，P129/P130 先例）+ 升级条款（仅当 ⑦ 复审额度用尽且残余问题缺口较大且裁定需派 ② 时 Flash → V4 Pro，须 ADR-070、下不为例、不得作先例）；③ `prfrail-tester` + Flash 必派 ≥1（G7-g）；⑤ `deep-reasoner` + V4 Pro 1+1；⑥ `independent-reviewer` + MAI Code 2 Flash ≤3 必做；**盲审 = §7.7 步骤 0 判定 = 不抽**（三触发词不成立；窗口自 P135 起、P135–P143 均必抽不计入分子；P144 为窗口第 1 片 < 4）；⑦ Sol Max 1 终审 + 2 复审（第 2 次复审收窄输入）+ Neon Extra High 交叉 1 同环（预设，低于治理片行 1+4 字面，如实标注、不得作先例；用户可另裁 1+4）；⑧ `prfrail-documenter` + Flash 实派；GLM ×3 实派；探针 0；K3.1 Pro 不派；全档不得加轮（② 升级条款唯一例外且须 ADR-070 登记）。
- **风险标注**：全档不加轮 ⇒ 审查链连续 FINDINGS 触及额度时正确动作 = 停下升级（§7.8），不得自行加轮；⑦ 取档的历史对照须如实标注、不得作先例。

## 主控补充核对（磁盘事实，供停点 1 裁定参考）

1. 步骤 0 锚点已实测核对：HEAD = origin/main = `d2683e6`；porcelain 0（起跑前）；准则 v1.99；SELFTEST 849/849；三作用域 `TOTAL_FAIL=0`（index changed=0 / tree changed=0 / ci changed=4 = 步骤 0 实测值）；滚动窗口 v118=303 / v119=327 / v120=341（no-tail）；ADR 69 / OB 167 / DR 23 / 顺延 33；P143 报告对 no-tail = 378（起跑消息锚点 377，漂移 +1 已登记——`d2683e6` §11.2 回填净增 1 行）/ P142 = 509 / P141 = 470；c6slot 构建证据 3 条；sessbridge 零改动；tmp 顶层（起跑前）`.gitkeep` + `gates-cache/` + `P135-S2-REAL-DISPATCH-PILOT/`。
2. 基线 SHA256 实读：门表 CN `0786414927be3685b725f4c49ad1c7ad2ae6b88a3f21850954abd62f5e20a4fc` / EN `6cf72dca8dc4eb633ef07e4136e4df0bbc245a2330287dbe13708851b4339c8a`；CONTRACTS CN `31d7b59f219288cb10be0b60f10f231c6a1935f415815ed6ce29d9340a0ec23d` / EN `d5f3a69b103f447a83e51143a6b0bed464d44c3ce7694efe9bd993bc3024088d`（均与 P143 零改动参照同值）；准则改前 CN `6d50b10687169fb53d4ee50811cf745f722822699d39f8d4695752d2346aee49` / EN `c43125f927f6891ed27331429d198bdb146901ada1ae3e13f622a8708d13b427`（v1.99）。
3. ① 方案书关键事实抽核：挂账块逐行 = v1.98 归零后新窗口 4 例（P134 r4/r5 两条目 + P133 r4/r5 经 P134 条目引述与 ADR-060 点名）；ADR max = 69（下一可用 = ADR-070）；附录 C 现末位 = C.0bk（下一 = C.0bl）；G1-b 正则支持 `v1.100`（`tools/gates/lib/criteria/g1b.js:29,38`）；窗口自 P135 起（P131–P134 补登注记 ④）。
4. 步骤 0 后门禁预检（tree 作用域、未暂存）：G1-a PASS、G3(a) 对称（台账 CN/EN 各 `+24/-0`）、G4b `unknown=[]`（白名单 65 不变）、G6-4 PASS；仅 G8-a 因证据包 `MANIFEST.md` / `SHA256SUMS.txt` 未到 ⑧a/⑨ 阶段为预期红态（非本阶段缺陷）。
5. §7.7 判定行：`⑬ P144 判定（2026-12-27）：不抽` —— 待本片准则修订时随 §12.4 按比例抽查记录块落盘（CN/EN 对称）。
6. ① 回执已落盘：`tmp/P144-DIRECTIVE-S7.5-QUOTA-REVISION-2/06-dispatch-receipts/01-design.json`（OB-161 六字段，`startedAt` = 2026-12-27T16:38:53+08:00，`retryOf` = null）。
