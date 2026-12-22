# P135 停点 1 五项候选（待用户裁定）

- 切片：`S2-REAL-DISPATCH-PILOT`（P135）；日期：2026-12-22；主控：`DeepSeek V4.1 Flash (deepseek)` Max 全程一档。
- 依据：① 实现方案书 `docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/01-plan/01-proposal-r1.md`（`deep-reasoner` + `DeepSeek V4 Pro (deepseek)`，1 读）；起跑消息「〇 切片标识与停点 1」五项候选。
- 纪律：本节只给「候选摘要 + 推荐 + 风险标注」；**不得自行裁定**（§1.7.5 停点代裁禁令）；等用户真实裁定后进入 ②。

## a 方案书 + 试点指标（§12.1：单轨形态 / 观察期 / 通过判据）+ ⑦ 锁定复核

- **内容摘要**：
  1. 生产选择面启用形态再裁定（核心）：三前置在 `windows && c6slot` 构建 + 状态在位 + 卷前提满足时可同时为真 ⇒ ADR-053 a-i「三前置恒假」前提失效、ADR-052 ③「不引入 CLI 旗标」须冲突消解。提案三案：A1（推荐）= `cli.go` `run` 新增显式 opt-in 旗标（建议 `--agent-identity dedicated:<account>`，复用 C1 闭集词汇 + 主体绑定）填入 `AgentRunnerCLIOptions.Identity`，门禁 / guard / adapters / 调用点零改动；A2 = `cli.go` 零改动、另立 `-tags c6slot` 试点入口；A3 = 仅测试缝。默认构建恒拒绝、零值缺省 = current 逐字节守恒。
  2. 受管身份真实 run 计划：`go build -tags c6slot` + ② 准入状态（`pfrail-agent`、dedicated、主体绑定）+ SeBatchLogonRight + 派生特权（是否需提升腿 = d 裁定点）+ 全链（permit Claimed 线性化 → R `first-dispatch` → launch 双回执 → Step 6b `:1` 域同源观测 → terminal-intent → Settle → C → closure → completed 六事实互异）。
  3. 成对回滚：复用 P116 唯一 ACL 写入路径 + 四槽 deny 矩阵；成对 apply/revert、restoral zero-difference、基线零差异、残留零四类、回退态 = S1 现拒绝态（默认构建守恒）。
  4. 试点指标（§12.1 单轨 `[PILOT]`）：自捕获率 ≥ 3/4、返工 ③ ≤ 2、返工 ④ ≤ 2、⑦ 无效轮次 0、R 兜底 ≤ 3、用户发现遗漏 0；观察窗口 = 步骤 0 起跑至 ⑦ 终审闭环；分母固定 = 我方 + 审查方 + 用户（按条计、同根因合并）；硬边界句「试点通过不代表 S2 其余门禁（S-G8 等）通过」逐字入报告与台账。
  5. 机械验收断言 B-1..B-8 与可证伪判据 H-1..H-6（反外推 launch/terminal/linux 恒 unproven、默认构建 fail-closed）。
- **7 锁定复核**：`independent-reviewer` + `GPT-6.2 Sol (copilot)` Max 深度档高风险行 1+4（1 终审 + 4 复审，第 2、3 次收窄输入，第 4 次只核第 3 次 Medium+ 闭合路径）+ `Gemini 4 Neon (copilot)` Extra High 交叉 1 同环（§5.2 组合条款、深水轮必配；起跑消息已授权，不重开除非用户另裁）。
- **推荐**：采纳 ① 方案书整包，选择面形态取 A1（`cli.go` 新增显式 opt-in 旗标）；试点按 D 节单轨 `[PILOT]` 指标锁定。
- **风险标注**：
  - 选择面形态 A1 终结 `cli.go` 连续零改动记录（须在 ADR-062 如实登记为「裁定使然」）；若维持零改动则只能退 A2/A3、S-G1 复验输入口径降级（中 / 高，须 a 确认）。
  - 提升腿需求未定（派生特权依赖）——d 裁定；未裁定前不进 ②。
  - 「真实计费」口径：探针 0 + 离线 pinned CLI 时 usage.json 与结算金额来自本地 stub 运行，是否满足 P122 §4「计费记录」口径须 e 一并裁定（中）。
  - 机器状态在位性、usage/settlement 生产调用链现状须 ③ 磁盘复核（中）。

## b 双语等价与守恒计划（G6-4 / G4b 规避）

- 报告对 `docs/validation/p135-s2-real-dispatch-pilot{,_EN}.md` 同序同型、逐行镜像（六形状全等 + numstat 对称）；台账 P135 段对、DEV_PLAN P1.9 条目对、ADR-062 对同轮双语。
- G6-4：新增行禁止「数字 + 行」措辞；G4b：新字先预检、自有散文改写规避、不扩白名单；unknown 即停报。
- 脚本注释 / 输出英文（脚本国际化偏好）；证据包内载荷为机器产物，编码按仓库规则。
- **推荐**：采纳。
- **风险标注**：低（P132 / P133 / P134 先例成熟）。

## c 波及面与文档同步清单

- 必改：报告对；证据包 `docs/validation/evidence/P135-S2-REAL-DISPATCH-PILOT/`（`MANIFEST.md` + `SHA256SUMS.txt` 同轮）；台账 P135 段（状态行 + 完成记录）；`docs/DEV_PLAN{,_EN}.md` P1.9 追加 P135 条目（§1.8.2）；ADR 按需 ADR-062（体例 ADR-052：生产选择面启用形态重裁 + c6slot 决策 + `[PILOT]` 裁定；若触发 ② 升级条款另按 ADR-054/061 比照登记）；生产选择面代码（`internal/console/cli.go` 等，仅停点 1 裁定面）；`tools/gates/cjk-newwords.txt`（按需）。
- 门表 `docs/validation/s1-exit{,_EN}.md` 零改动声明（固定 SHA256 / 字节 / LF 复算五证据）。
- 显式不动：准则 v1.99、CONTRACTS、schemas / fixtures（157）、`tools/gates/**` 判据本体、`README.md`、`INSTALLATION{,_EN}.md`、`OPERATIONS{,_EN}.md`、`ARCHITECTURE` / `BUSINESS_WORKFLOWS`（若连带波及 ⇒ 停报）、`SECURITY`（若连带信任边界 ⇒ 停报）、`docs/t027/CHECKLIST_v114{,_EN}.md` 及更早快照、P124–P134 报告对与证据包、sessbridge。
- **推荐**：采纳。
- **风险标注**：低；ADR 编号顺延 ADR-062（ADR max 61 起）。

## d 环境确认

- Windows 本机、真实候选 dispatch 执行面、探针 0、不开 Ubuntu VM、不开网络代理（A7 / P134 先例）。
- **是否需提升腿由用户裁定**（提升腿由用户本人执行）：派生特权（SeAssignPrimaryTokenPrivilege / SeIncreaseQuotaPrivilege 等）与 ACL 施加面决定 CLI 会话是否须提升；〇.5 机器状态（准入文件在位、SeBatchLogonRight、BYOK 链）由 ③ 在磁盘复核。
- **推荐**：确认；提升腿需求提请用户裁定（据提案 §G-2：若 CLI 需派生特权则需提升腿，执行人 = 用户）。
- **风险标注**：中——若状态文件实际不在位 ⇒ ② 回假、试点无法过门禁；提升腿未确认前不进 ②。

## e 试点与轮次确认

- `[PILOT]` 单轨指标锁定（§12.1 五项 + 观察窗口 + 通过判据，见 a 节 D 表）；⑦ 锁定（Sol Max 深度档高风险 1+4 + Neon 交叉 1）；c6slot 构建口径确认（ruling 1 = c6slot，默认构建 fail-closed 不动）。
- 试点通过 ≠ S-G8 解锁（ADR-051 硬边界句）；通过后默认构建是否启用 c6slot 另行裁定、不随本片。
- 探针 0；审查链固定（起跑消息二），不得中途升档、不得加轮（② 整改角色临时升级为唯一预授权例外）。
- **推荐**：确认（`[PILOT]` 单轨落锁 + c6slot 构建口径确认）；「真实计费」口径提请一并裁定（见 a 节风险标注）。
- **风险标注**：低-中；「真实计费」口径若不满足 P122 §4，可能需用户另裁试点范围（不得静默扩实现）。
