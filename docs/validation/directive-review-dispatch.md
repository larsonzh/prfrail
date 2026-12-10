# P119 验证报告 — `DIRECTIVE-REVIEW-DISPATCH`

- 切片：P119（`DIRECTIVE-REVIEW-DISPATCH`）；日期：2026-12-10；类型：治理片；规模 M-L；风险：低-中。
- 主控：`DeepSeek V4 Pro (deepseek)` High（全程一档，用户裁定定死）。
- 停点：停点 1 由用户十二项一次性裁定（2026-12-10）；⑩ 停点报授权不提交。
- 结论：六项义务全部落盘（§7.5 修订触发段 + 三条派单纪律 + §1.7.5 停点代裁禁令 + 审计形态证据规则 + DEV_PLAN 产品任务口径与 P1.9 + OB-158 与同类额度例外处置块）；G7-g 判据落地（SELFTEST 820→849）；审查链 ⑤ 1+1 / ⑥ 3 / ⑦ 1+1 全部收口。

## 1 变更概要

| 组 | 文件 | 内容 |
|---|---|---|
| 准则 | `docs/DELIVERY_DIRECTIVE{,_EN}.md` | v1.96：§1.7.5 停点代裁禁令；§1.8.2 产品任务登记口径句；§6.3 新增 G7-g；§7.5 修订触发段；§11.3 派单表五列 / 缺件结构缺陷判 / 子代理结果正文落盘 / 审计形态证据规则；§12.4 OB-158 与同类额度例外处置块与抽查判定行；§13 三处指针；§0.3 表尾 v1.96 条目；附录 C.0bh |
| 产品计划 | `docs/DEV_PLAN{,_EN}.md` | P1.9 S2 受管执行主线（五子片清单）+ §3 需求映射表十二行 |
| 台账 | `docs/t027/REMAINING_SLICES{,_EN}.md` | P119 段全字段 + 状态行 |
| 判据实现 | `tools/gates/lib/criteria/g7.js`、`tools/gates/selftest.js` | G7-g 四态判据 + g7gProbe + T180–T189 + 五枚变异针 |
| 报告与证据 | 本报告对 + 证据包 + 自由度清单 | 见 §17 |

## 2 执行流水线

| 步骤 | 角色 | 状态 | 备注 |
|---|---|---|---|
| 0 | 主控 | ✅ | 基线核对 + 关键节精读 + 五片事实提取 + OB 定号（OB-158）+ 盲审判定（不抽） |
| ① | `deep-reasoner` + V4 Pro | ✅ | 方案书 DESIGN: DONE；停点 1 十二项裁定采定 |
| ② | 主控（双语修订 + 判据实现） | ✅ | 准则 CN/EN + G7-g 实现 + DEV_PLAN + 台账 |
| ③ | `prfrail-tester` + Flash ×2 | ✅ | 初测 836 断言 → ⑦ 整改刷新 849 断言（G7-g 首判自证） |
| ④ | 主控 | ✅ | gofmt/build/vet/test + gate 全绿 |
| ⑤ | `deep-reasoner` + V4 Pro 1+1 | ✅ | r1 FINDINGS → 整改 → r2 RE-PREVIEW: PASS |
| ⑥ | `independent-reviewer` + MAI ≤3 | ✅ | r1/r2 FINDINGS → 整改 → r3 INDEPENDENT SCAN: PASS |
| ⑦ | `independent-reviewer` + Codex 1+1 | ✅ | r1 FINDINGS → 整改（T189 + ③ 刷新）→ r2 RE-REVIEW: PASS |
| ⑧a/⑨/⑧b/⑧c | 主控 | ✅ | 报告对 + 证据包 + 三作用域 + 台账回写 + 清理 |
| ⑩ | 主控 | 停点 | 报授权，未提交 |

## 3 异常与兜底记录

- **D-1（偏离，如实登记）**：步骤 0 遗漏 `00-briefing.md` 落盘（§13.1.10「起跑消息即工件」硬义务），由用户 2026-12-10 点名指出；处置 = ⑨ 前自愈补落（起跑消息逐字原文，BOM+LF）+ 并入证据包 MANIFEST 条目与 SHA256SUMS + 本登记；口径参照 G8-a 中态先例——⑨ 前补齐 + 如实登记，不虚报 ⇒ **记 D = 1**。
- **batch4 取消（如实登记）**：⑧a 数字核对由主控以确定性脚本完成（哈希/字节数/条目数），GLM batch4 不再实派；实派 GLM = 3 批。
- ⑥/⑦ 各轮整改均按 §5.3 原位重跑该环至无 Medium+；主控兜底介入 = 0 ⇒ **R = 0**。
- 整改轮事实：⑤ F-1（口径句双侧重复）已删重复副本；⑥ r1-1..r1-6（豁免依据人工核验措辞 / 五列行 / 围栏感知 / selftest 锁定 / P1.9 不追溯句 / 读数物化）逐条闭合；⑦ r1-1（围栏标题）/r1-2（③ 快照刷新）/r1-3（双语别名声明）逐条闭合。
- **⑩ 回执载体误标更正（如实登记，非 D 项）**：上一轮 ⑩ 回执将 ⑤/⑦ 载体误写为 `quick-verifier` / `expert-arbiter`。机械读取会话 transcript 全部 13 次派单：① `deep-reasoner`×1、③ `prfrail-tester`×2、⑤ `deep-reasoner`×2、⑥ `independent-reviewer`×3、⑦ `independent-reviewer`×2、GLM `deep-reasoner`×3，模型逐一对齐 §2.2 ⇒ **无载体偏离、无独立性降级**，不触发 §13.3.18 的 D 项与影响评估件；§12 偏移已按机械读取实填。

## 4 环境与档位

| 角色 | 模型 | 档位 | 说明 |
|---|---|---|---|
| 主控 | `DeepSeek V4 Pro (deepseek)` | High | 全程一档，用户裁定定死，未改档 |
| ①⑤ | `DeepSeek V4 Pro (deepseek)` | 载体档 | 只读载体 |
| ②③⑧ | `DeepSeek V4.1 Flash (deepseek)` | 载体档 | ②⑧ 由主控编排承担 |
| ⑥ | `MAI Code 2 Flash (copilot)` | 载体默认 | 3 读 |
| ⑦ | `GPT-5.3-Codex (copilot)` | Extra High | 常规档 1+1（额度 1+3 余 2） |
| GLM | `GLM-5.3-Flash (glm)` | 载体档 | 批量辅助 3 批 |
| 环境 | Ubuntu VM 不开、网络代理不开、探针 0 | — | 全程未开启 |

## 5 审查结论摘要

- **⑤ 预审（V4 Pro 1+1）**：r1 `PRE-REVIEW: FINDINGS`（1 Medium + 3 Low + 3 OBS）→ 整改 → r2 `RE-PREVIEW: PASS`（0 Medium+）。
- **⑥ 独立扫描（MAI 3 读）**：r1 `INDEPENDENT SCAN: FINDINGS`（1 High + 3 Medium + 2 Low）→ r2 `INDEPENDENT SCAN: FINDINGS`（2 项未闭）→ 整改 → r3 `INDEPENDENT SCAN: PASS`。回执逐字见证据包 `04-reviews/06-scan-*`。
- **⑦ 终审（Codex 1+1）**：r1 `FINAL REVIEW: FINDINGS`（2 Medium + 1 Low）→ 整改（围栏标题状态机 + T189、③ 快照刷新、双语别名声明）→ r2 `RE-REVIEW: PASS`（三闭合、无新 Medium+）。额度 1+3 余 2 未用。
- ⑥ 最终消息逐字转录如下。

```sixstage
## Section A
核验范围仅限 r2 剩余两项，无外部清单混入。

## Section B
- `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/06-scan/selftest.txt` L839 逐字引文：`ok   T187 G7-g negative: a two-cell ③ row fails (the five-column requirement)`；闭合。
- `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/06-scan/selftest.txt` L843 逐字引文：`ok   T188 G7-g negative: a fenced example dispatch table does not count and the new report fails`；闭合。
- `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/06-scan/selftest.txt` L850 末行逐字引文：`SELFTEST: PASS 845/845`；闭合。

## Section C
- `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/06-scan/gate-tree.txt` L29 逐字引文：`PASS  G6-4 expiring literal :: no expiring literal on added lines (scanned 170) whitelist-source=worktree`；闭合。
- `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/06-scan/gate-tree.txt` L47 末行逐字引文：`TOTAL_FAIL=0`；闭合。
- `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/06-scan/impl-diff.txt` L1 至 L703 内容为 8 个 P119 文件的现行 diff，含 CN/EN 准则、DEV_PLAN、台账及 G7-g/selftest。末行 L949 逐字引文：`const stale = MUTATION_LOG.filter((m) => !m.applied);`；整改后快照闭合。

## Section D
- `docs/DELIVERY_DIRECTIVE.md` L144 引文片段：`SELFTEST 820→845`；闭合。
- `docs/DELIVERY_DIRECTIVE_EN.md` L144 引文片段：`SELFTEST 820→845`；闭合。
- 最新读数是 `845/845`，故 `820→845` 为 820 基线到 845 现值的一致递增，未仍停在陈旧值。
- G6-4 无形态风险：`tools/gates/lib/criteria/g6.js` L113-L117 仅匹配行比例、行数、文件数与合计数；`820→845` 不匹配该模式；载体也实证为 G6-4 PASS。

## Section E
r1-4 两项与 r1-6 均闭合，无残余 Medium+。

INDEPENDENT SCAN: PASS
```

## 6 ⑧a 自查（四条，均有）

| 条 | 有/无 | 证据路径 |
|---|---|---|
| ① 成本表机械审计 | 有 | §12 派单表 + 计量表（R7.1 字段：role/model/stage/startedAt/reason/retryOf；transcript 偏移 ⑩ 回执机械读取 stdout 附证） |
| ② 「已处置」file:line | 有 | §3 整改轮事实 + 证据包 `04-reviews/` 各轮回执逐条 |
| ③ 旧口径 grep | 有 | 无旧口径改写：报告与准则同步 v1.96；§0.3 行 `SELFTEST 820→849`（演进 820→845→849，见 §9） |
| ④ ⑥/⑦ 每轮 Info/Low 落入报告 | 有 | ⑤ L-1/L-2/L-3 与 OBS-1/2/3、⑥ Low r1-6、⑦ Low r1-3 处置均载 §3 与 §5 |

## 7 A-NN 编号完整性

本报告不使用 `A-NN` 编号引用。

## 8 审查输入包摘要

- **⑥ 输入**（06-scan）：`impl-diff.txt` / `impl-stat.txt` / `porcelain.txt` / `gate-tree.txt` / `selftest.txt` + ① 方案书 + ③ 测试报告 + 准则正文路径；未附 ⑤ 发现清单（盲隔离 ✓）。
- **⑦ r1 输入**（07-final）：同上四件重物化 + ① 方案书 + ③ 测试报告 + 准则与判据源码路径；未附 ⑤/⑥ 清单（§7.3 锚定硬隔离 ✓）。
- **⑦ r2 收窄输入**：整改 diff + 前轮发现 + 机械读数 + `stop1-ruling.md`（停点裁定原文附件）。
- **消毒**：输入包不含 IP、用户名、主机名、SSH 路径、凭据、token。
- **盲审**：不抽——必抽三触发词（所有权/停机/身份）不成立；按比例窗口按「最近已收尾 30 片」口径、P113–P118 已满一窗、P119 为下一窗首片（理由已登记 §12.4 表尾块）。

## 9 可证伪性（机械检查 + 变异检验）

- **SELFTEST**：`SELFTEST: PASS 849/849`（820→849；T180–T189 覆盖四态、豁免与历史通道、空理由、五列、围栏表、围栏标题）。
- **变异检验**：五枚 load-bearing 变异针（carrier 相等 / 豁免分支 / 五列守卫 / 围栏跳过 / 围栏标题跳过），逐枚删除守卫 ⇒ 对应断言转红，恢复后 byte-identical。
- **G7-g 真文件四态自测**（③ 报告 V5）：`docs/validation/g7g-probe-tmp.md` 建删 8 形态全符合预期、残留 0。

## 10 门禁结果

| 作用域 | 结论 |
|---|---|
| tree | `TOTAL_FAIL=0`（⑨ 重跑终值） |
| index | `TOTAL_FAIL=0`（⑨ 精确暂存后） |
| ci | `TOTAL_FAIL=0`（⑨） |
| SELFTEST | `SELFTEST: PASS 849/849` |
| 基础四门 | gofmt / build / vet / test 全绿（④） |
| 双语 | G3(a) 三对对称；准则对六形状全 true；G4b newCjk 差集空；G6-5 无未解析 |

## 11 ⑧c 收尾清洁记录

- `tmp/P119-DIRECTIVE-REVIEW-DISPATCH/` 各子目录（01-proposal/03-tester/06-scan/07-final）在 ⑧c 清理；⑩ 前执行「tmp 递归计数 + 顶层名 + porcelain」三连回读。
- 证据包与报告对在仓库内、不入 tmp。

## 12 成本与计量 + 派单表

### 派单表

| 环节 | agentName | 限定名 | 结论 | transcript 偏移 |
|---|---|---|---|---|
| ① 架构 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | DESIGN: DONE | 241 |
| ③ 测试 | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | TEST: DONE（836 断言初测） | 1000 |
| ③ 测试（⑦ 整改刷新） | `prfrail-tester` | `DeepSeek V4.1 Flash (deepseek)` | TEST: DONE（849 断言终值） | 1904 |
| ⑤ 预审 | `deep-reasoner` | `DeepSeek V4 Pro (deepseek)` | r1 FINDINGS → r2 RE-PREVIEW: PASS | 1163 / 1313 |
| ⑥ 扫描 | `independent-reviewer` | `MAI Code 2 Flash (copilot)` | r1/r2 FINDINGS → r3 INDEPENDENT SCAN: PASS | 1377 / 1526 / 1627 |
| ⑦ 终审 | `independent-reviewer` | `GPT-5.3-Codex (copilot)` | r1 FINDINGS → r2 RE-REVIEW: PASS | 1741 / 2055 |
| GLM 批量 | `deep-reasoner` | `GLM-5.3-Flash (glm)` | batch1/2/3 核对完成（batch4 取消，见 §3） | 240 / 242 / 243 |

> transcript 偏移列已按 ⑩ 前机械读取 stdout 实填（会话 transcript 行号；`agentName`/`model` 逐字核对，13 次派单全部符合 §2.2）。

### 计量（R7.1 单一真值源口径）

| 项 | 实得 |
|---|---|
| ① 架构 | ×1 |
| ③ 测试 | ×2（初测 + ⑦ 整改刷新） |
| ⑤ 预审 | ×2（1+1） |
| ⑥ 独立扫描 | ×3（r1/r2/r3） |
| ⑦ 终审 | ×2（1 终审 + 1 复审；额度 1+3 余 2 未用） |
| GLM 批量辅助 | ×3/4（batch1/2/3 实派；batch4 未派，见 §3） |
| 探针 | 0 |

## 13 明确未执行事项

- v100 快照（用户已裁：P119 完全闭环后单独生成、另行点名，不并入本片）。
- README / CONTRACTS / S-G 门表 / sessbridge：零改动（边界）。
- commit / push：未执行（⑩ 停点报授权；须同轮显式授权）。
- ⑦ 额度余 2 未用（不结转、不扩散）。

## 14 先例禁用核对

- 本片登记对象含「不得作为先例」条款（OB-157 处置列、OB-158 条目、§7.8.4 的 OB-37 元规则）：本片是**执行**这些条款（登记与处置），非以先例援引。
- §1.7.5 停点代裁禁令「不溯既往」：P117 D-1 已按 §11.1 登记、不回改。
- 停点 1 十二项裁定均标注一次性、不推广。

## 15 下一步建议

- **v100 快照**（用户点名）：附段 A 销项 + P116 ⑥ 更正注记（CHECKLIST_v99 附段 A「⑥ +1」照录笔误）。
- **S2 子片 3 `S2-IDENTITY-EVIDENCE`**（待点名）：契约修订，⑦ 保留 `gpt-5.3-codex`。
- 档位建议：主控 `DeepSeek V4 Pro` High；⑦ 治理片 Codex 常规档 1+3；①②③⑤⑥⑧ 按 §2.2 白名单。

## 16 停点裁定记录

停点 1 十二项裁定（用户 2026-12-10，一次性；逐字原文见审查输入包 `stop1-ruling.md`）：

1. P116 ⑥ 歧义：采口径 A——以台账「⑥ 三读」为准，v99 附段 A「⑥ +1」为照录笔误；v100 附段 A 加更正注记，不追改 v99。
2. G7-g 判定读取面：全文读派单表小节（同 G7-f ABSENCE 先例）。
3. G7-g 豁免形态：`- ③ 豁免：<非空理由>` + `- ③ 历史豁免：` 通道，仿 SIXSTAGE_SKIP/HIST_RE；空理由前置。
4. 派单表统一小节：五列（环节 / agentName / 限定名 / 结论 / transcript 偏移）写入 §11.3 结构链。
5. 停点代裁禁令：落点 §1.7.5；自本片起即时适用、不溯既往；§13.1.15 指针同步。
6. 审计形态证据规则：记录态（不设 G7-h；路径存在性由 G7-b 承担）。
7. P1.9 REQ 映射：同步追加 §3 需求映射表十二行。
8. P115–P118 去向：采 (a) §12.4 表尾「同类额度例外处置记录」块；P116 条目写「⑥ 三读（额度内，无例外）」。
9. OB-158：认可四要素与「同类第 4 例」；计数链第 6–8 例标「待核」。
10. 版本包：v1.96 结构认可；§0.3 行措辞按方案书草案执行。
11. ⑦ 档位：Codex 常规档、治理片行 1+3；盲审不抽（理由随 §12.4 记录块登记）。
12. G7-g 自举：本片 ③ 必须实派 `prfrail-tester`（G7-g 首判自证）；报告派单表按五列新形态落盘。

## 17 artifacts 围栏

以下为本片归档条目清单（路径 + 归属，TAB 分隔）。

```artifacts
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/DEV_PLAN.md	repo
docs/DEV_PLAN_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/directive-review-dispatch.md	repo
docs/validation/directive-review-dispatch_EN.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH-freedom-list.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/00-briefing.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/01-proposal/01-proposal.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/03-tester/03-tester-report.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/04-reviews/05-prereview-r1.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/04-reviews/05-prereview-r2.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/04-reviews/06-scan-r1.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/04-reviews/06-scan-r2.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/04-reviews/06-scan-r3.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/04-reviews/07-final-r1.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/04-reviews/07-final-r2.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/MANIFEST.md	repo
docs/validation/evidence/P119-DIRECTIVE-REVIEW-DISPATCH/SHA256SUMS.txt	repo
tools/gates/lib/criteria/g7.js	repo
tools/gates/selftest.js	repo
```

## 18 §11.2 回填（docs-only 提交，CI 证据补全）

- 主提交 commit：`f134e3078a042bc4c017068fd23647f7a04e22f7`（`feat: P119 DIRECTIVE-REVIEW-DISPATCH v1.96 (G7-g + dispatch disciplines + OB-158)`）。
- CI run：`48527607747`（push → `main`；双腿 `Go ubuntu-latest` / `Go windows-latest` 均 success）。
- 双腿门禁读数：`GATE REPORT scope=ci changed=23` → `TOTAL_FAIL=0`；`SELFTEST: PASS 849/849`（双腿一致）。
- 包级 `ok` 证据：ubuntu 腿 21 条（Test 15 条 + Race 6 条）、windows 腿 15 条（仅 Test，无 Race 步）；两腿 `ok` 包集为 `examples/whois-shadow`、`internal/{adapters,applier,chain,console,evidence,gates,guard,release,repair,snapshot,taskdef,tickets}`、`tools/agent-probe/enforcement-proxy`、`tools/agent-stub`。
- 本回填提交自身的 CI run 只作观察记录、不再追加提交（§11.2 台账完成行口径）。
