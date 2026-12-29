# P148 停点 1 五项候选（S2-IDENTITY-CLOSURE-PROTOCOL）

- 时点：2026-12-29 · 主控：DeepSeek V4.1 Flash (deepseek)，Max 档（全程一档）
- 性质：**停点 1 = 真实停点**（待用户裁定；代裁禁令 = 任何自动回复不构成裁定）
- 方案书：`tmp/P148-S2-IDENTITY-CLOSURE-PROTOCOL/01-plan/01-proposal-r1.md`（① r1 评审完成并已处置，见方案书 §9 与回执 01）
- 切片：P148 `S2-IDENTITY-CLOSURE-PROTOCOL` · 协议修订类 docs-only · M · 中高风险（触契约语义 + identity/closure 身份语义）

## a 方案书（修订案 A/B/C + 推荐与风险标注 + 验收断言清单 + ⑦ 锁定复核 + 盲审 §7.7 判定回执）

**选项摘要：**

- **选项 A（主控推荐）—— 槽容器扩展（照 P137 S1 体例，五名闭集全量入槽）**：`launch-identity` 与 `terminal-closure` 迁入 C6 预建槽容器；接缝范围句按「停下升级用户裁决」出口落地（迁移范围由 P137 裁 L/T + 本片裁 identity/closure = 五名闭集全体）；C6 定义句 / 预建全集（六槽 / requestId）/ 槽容器格式 / 证据门槛映射 / 记录类覆盖边界句 / 附件 C 表头注记同步扩展；五名闭集句、R2 兜底句、附件 C 表体逐字守恒；零生产代码、零解析器接线、不宣称解锁。
- **选项 B —— 保留禁迁 + 另立 plain-link 机制证据口径**：重开 P136 机制 D 结论；B3b 下 plain-link 起点即 unresolved；机制双轨、需新装置；不确定性最高。
- **选项 C —— 维持禁迁、不修订（登记型收口）**：按停止条件⑦；不改 CONTRACTS；identity/closure 恒拒恒 unproven；解锁链不推进。

**主控推荐**：选项 A。理由：与 P136 机制 D 同向（槽机制为契约唯一承认机制）；与 P137→P138→P139→P141 路径同构；经接缝范围句出口正式裁决演进、不重开 P136 机制 D / P140 G1 五名闭集本体 / P141 三门粒度重映射结论；最小改动。

**风险标注（详见方案书 §3）**：

- RA-1 `launchId` 派生规则入契约（`launch-<requestId>` + `ValidID`，与 `agentRunnerLaunchID` 一致）。
- RA-2 `prebuild-set.jsonl` 全集 4 槽→6 槽的旧 run 重开兼容；旧 plain 格式 identity/closure 文件与新槽文件同路径的槽化迁移口径（移交接线片 + 呈列停点）。
- RA-3 读取路径改槽头判定属接线片契约面。
- RA-4 空槽（payloadLen 恒 0）恒 absent、不判 corruption。
- RA-5 附件 C 五类槽各自独立复算、不得跨格或跨类合并。
- RA-6 只改契约不产证据：identity/closure 仍恒 unproven；S-G8 / S-G1 不变。
- RA-7 N=5 统计分辨率限制（45.1% 单侧上界）照录。
- RA-8 「四槽观测域」= 写保护观测域观察向量（与 replay 槽数无关、本修订不改）。

**可机械核验验收断言**：A-1…A-8（详见方案书 §5：numstat 对称 / 改动行 SHA256 基线 / 零生产代码等禁用路径改动 / SELFTEST 849/849 不变 / 冻结件 SHA256 恒等 / 三作用域 TOTAL_FAIL=0 + G3(a)+G4a+G4b unknown=[]+G6-4 零命中+G8-a/G8-b+git diff --check+镜像六形状 / 零门解锁宣称 + 门表零 diff / 守恒句逐字核验）。

**⑦ 锁定复核**：`independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 1 终审 + 2 复审 + `Gemini 4 Neon (copilot)` Extra High 交叉 1（§5.2 组合条款、双腿同环）；如实标注低于 M 档行 1+4 字面（实际 1+2 + Neon 交叉 1）、沿 P145/P146 同型低配、不得作先例；**停点 1 e 可同轮另裁 1+4 满额**；另见 e 项 High-1 计数裁定。

**盲审 §7.7 判定回执（逐词）**：三触发词 = 所有权 / 停机 / 身份——**所有权不成立**（不涉所有权语义）；**停机不成立**（`terminal-closure` 为结算终局发布闭合、不涉进程停机语义；不修改停机证据 / 进程回收语义）；**身份成立**（本片修订 identity/closure 记录类协议语义，直接触及「身份」语义）⇒ **必抽 1**（Codex 常规档 `GPT-5.3-Codex (copilot)`、⑦ 前、不附清单、另计 +1）；必抽盲审不计入按比例分子。

## b 双语等价与守恒计划

- 报告对 `docs/validation/p148-s2-identity-closure-protocol{,_EN}.md`：双语镜像、逐行同形、六形状全等（行数 / 标题 / `**` / `|` / 空行 / 反引号）。
- CONTRACTS 对：CN/EN 逐句等价、`git diff --numstat` 增删行数对称（A-1）；守恒清单见方案书 §4.8（五名闭集句 / R2 兜底句 / 附件 C 表体逐字不动，diff 中为纯上下文）。
- 规避：G3(a.1) 对称；G6-4 避免「数字 + 行」措辞；G4b 新字预检改写规避、绝不扩白名单；G4a 编码（`.md` BOM+LF；`.txt`/`.json` 无 BOM+LF）。
- 改动行 SHA256 基线：落地前/后各记 CONTRACTS CN/EN SHA256（A-2）。

## c 波及面与文档同步清单（§七 全清单 + ADR-074 预登记位）

- 必改：报告对；证据包（MANIFEST + SHA256SUMS 同轮）；CONTRACTS 对；台账 P148 段（候选转正 + 状态行 + 完成记录；解锁链候选段更新为「第一环已启动」）；`docs/DEV_PLAN{,_EN}.md` P1.9 追加 P148 条目；`docs/ADR_REGISTER{,_EN}.md` ADR-074（本片立项 + 停点 1 裁定 + ② 升级条款 / K3.1 对照如触发）；`tools/gates/cjk-newwords.txt` 按需（unknown 即停报）。
- 可能改（停点 1 呈列裁定，预判零改动）：`docs/DELIVERY_DIRECTIVE{,_EN}.md`（预判零改动）；`docs/validation/s1-exit{,_EN}.md` 门表（预判零改动、越界停报）；`docs/INSTALLATION{,_EN}.md` / `docs/OPERATIONS{,_EN}.md` / `docs/SECURITY{,_EN}.md` / `docs/PRODUCT_REQUIREMENTS{,_EN}.md`（预判零改动）；`docs/ARCHITECTURE{,_EN}.md` / `docs/BUSINESS_WORKFLOWS{,_EN}.md`（若连带架构/流程语义 ⇒ 停报）。
- 不动（显式列全）：准则 v1.100、门表、`tools/gates/**` 判据本体、`internal/**` 全部、schemas（38）/ fixtures（17）、P36 与 v126 及更早快照（冻结）、P125–P147 报告对与证据包（冻结不追改）、README、DOCUMENTATION_PLAN{,_EN}、S1_SUPPORT_MATRIX / RELEASE_NOTES、sessbridge、tmp 工作集（只读复用）、`.github`。
- 后续链节登记（本片不启动）：identity/closure 证据生产片 + 解析器接线片 + S-G8 复验 + S-G1 重评（台账候选登记位照录）。
- ADR-074 预登记位：ADR max 73，下一可用 = ADR-074（本片立项 + 停点 1 裁定 + ② 升级条款 / K3.1 对照如触发，比照 ADR-061/063–073 先例）。

## d 环境确认

- Windows 本机；不开 Ubuntu VM、不开网络代理（`GOOS=linux go vet` 对向覆盖编译面，CI ubuntu 腿含 Race 腿补真实测试）；探针 0。
- ⑨ = 三作用域 TOTAL_FAIL=0 + SELFTEST 849/849 + gofmt / build / vet / linux vet / `go test ./...` + contracts 4/4（`node --test`）+ 双语六形状 + numstat 对称 + G4b unknown=[]。

## e 轮次确认

- 主控 = `DeepSeek V4.1 Flash (deepseek)` Max 全程一档（漂移安全阀 = 连续 ≥2 次行为漂移 ⇒ 停报用户升 V4 Pro）。
- ① = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 主 1+1（r1 = 方案书评审已完成；r2 = 停点整改后复核；单案不双打；Sol 不出场 ① 位）。
- ② = `prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 预判不派（docs-only，主控承担，照 P137/P140 先例）+ 升级条款（仅当 ⑦ 复审额度用尽且残余缺陷敞口较大且停点裁定需派 ② 时，Flash 临时升级为 `DeepSeek V4 Pro (deepseek)`；下不为例、须 ADR-074 登记、回执如实标注、不得作先例）。
- ③ = `prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 必派 ≥1（G7-g）。
- ⑤ = `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` 1+1。
- ⑥ = `independent-reviewer` + `MAI Code 2 Flash (copilot)` ≤3 必做。
- 盲审 = 必抽 1（见 a；Codex 常规档、⑦ 前、不附清单）。
- ⑦ = `independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 1 终审 + 2 复审 + `Gemini 4 Neon (copilot)` Extra High 交叉 1（§5.2 组合条款、双腿同环排期；触契约语义 ⇒ 深度档）。
- ⑧ = `prfrail-documenter` + `DeepSeek V4.1 Flash (deepseek)` 实派。
- 批量辅助 = `deep-reasoner` + `GLM-5.3-Flash (glm)` ×3 实派（batch1 修订案与既有契约一致性、batch2 报告对双语镜像比对、batch3 台账 / DEV_PLAN / ADR 一致性；未派如实登记）。
- 探针 = 0。

**e 项待裁定子项（含 ① r1 两条 High 的处置）：**

1. **K3.1 双案对照**：`Kimi K3.1 Pro (copilot)` ① 对照位 1 读。预设推荐 = 启用；须用户停点 1 裁定确认后方可出场。合规口径（若启用）：按 §1.7.4 五要素新临时授权 + OB-83 模板独立登记（OB 或 ADR-074）；不得以 P126 为先例（OB-162 载明「不得作为先例」）、须全新授权登记并如实标注「不得作先例、不入白名单」；同类计数 = ① 双案对照 v1.100 新窗口第 1 例（P126/P128 挂账条目已随 P129 销项、不计数；被突破条款 = §7.5 ① 行，§12.4 同类额度例外处置块口径）⇒ 未达 §1.7.4 ⑤ 阈值、临时授权可行。备注：近期 P132/P133/P137/P138/P147 均裁定 K3.1 Pro 不派（每片独立、不构成本片约束）。
2. **⑦ 低配复核（High-1 转呈）**：预设 = Sol Max 1 终审 + 2 复审 + Neon Extra High 交叉 1（低于 M 档行 1+4 字面，沿 P145/P146 同型低配、不得作先例）。① r1 指出：ADR-071 / ADR-072 载有 P145 / P146 的 OB-37 同型低配登记；若按 §1.7.4 (i) 合并 ADR 登记表计为同类第 1 / 2 例，则 P148 低配即第 3 例、达 §1.7.4 ⑤ 阈值 ⇒ 不得再以临时授权处置（须立项 §7.5 修订片或同轮裁满额 1+4）。主控核：`docs/DELIVERY_DIRECTIVE.md` §12.4 同类额度例外处置块无 P145 / P146 条目、ADR 内亦未记「同类第 N 例」计数 ⇒ 计数成立与否由用户裁定。**用户可同轮另裁为 1+4 满额**（消除例外）。
3. 盲审必抽 1 已按 §7.7 判定（见 a）；GLM ×3 实派；探针 0。

## 主控推荐与风险标注汇总

- 推荐：a = 采纳 **选项 A**（槽容器扩展）；b / c / d = 照采；e = 照采（K3.1 对照裁量见 e-1；⑦ 低配 vs 1+4 满额裁量见 e-2）。
- 风险标注：选项 A 的 RA-1…RA-8（见 a）；不代裁。
