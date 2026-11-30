# P103 — 探针模型来源卫生与 G1-a 列数判据（工具片）

> 切片：`GATES-AGENTPROBE-HYGIENE`（P103）；分级 `[SLICE]`；规模 M。日期：2026-11-30。起跑 HEAD = `f62f06a`；准则 v1.87 → **v1.88**（MINOR）。主控 = `DeepSeek V4 Pro (deepseek)` High（停点 1 裁定档位，**不得作先例**）。本报告为 CN 权威版，`_EN` 为严格同位镜像。
> 事实源：`tools/agent-probe/Invoke-AgentProbe.ps1`、`tools/agent-probe/Invoke-CandidateProbe.ps1`、`tools/agent-probe/Test-AgentProbe.ps1`、`tools/agent-probe/Test-CandidateProbe.ps1`、`tools/gates/lib/criteria/g1a.js`、`tools/gates/selftest.js`、`docs/DELIVERY_DIRECTIVE.md` §6.3、`docs/t027/REMAINING_SLICES.md` 已知缺陷表。
> 编码：UTF-8 with BOM + LF。

## 1. 变更概要

- 三项交付：① OB-150——两探针 `-Model` 改显式必填（无默认），`auto`/空白/控制字符（`[\x00-\x1F\x7F]`）fail-closed，`--model`（两脚本）与 `COPILOT_MODEL`（AgentProbe deepseek 分支）单点同源，任何进程启动前（含 `--version` / `--help` 采样）经 `Invoke-WithoutModelEnv` 隔离模型环境变量（`[NullString]::Value` 保真）；② GATES-G1A-COLUMN-COUNT——`g1a.js` 按 §6.3 G1-a 第 2 条脚本化列数判据；③ 步骤 0 完成 OB-152 登记（试点回退路径第 29 次顺延）。
- 守护增量：SELFTEST 810 → **820**（T170–T179 共十条）；⑦ 整改期间 T178/T179 内扩夹具，未改变条数。
- 顺带交付：台账增 P103 段；准则升 MINOR v1.88。
- 停点 1 五项裁定（2026-11-30，**不得作先例**）全采：a 采方案 A；b 按设计；c 升 MINOR v1.88；d OB-152 确认立案；e 模型档位（⑦ = `GPT-6.2 Sol (copilot)` Max 1 终审 + 3 复审 + `Gemini 4 Neon (copilot)` Extra High 交叉 1；⑥ = `MAI Code 2 Flash (copilot)` 1 必做 ≤3；⑤ = `DeepSeek V4 Pro` 1+1；GLM ≥2；盲审不抽；探针 0）。
- 行为面变化两处且均有意：两探针 `-Model` 由可省默认变为必填，缺失即 fail-closed（探针为仓内工具，调用点已同步）；`g1a.js` 新判据只走「追加 finding」路径，第 1 条判据的 `||` 循环、PASS detail 字面常量与 HEAD 逐字节相同。

## 2. 执行流水线

| 环节 | 角色 / 载体 | 状态 | 备注 |
|---|---|---|---|
| 步骤 0 | 主控 | 完成 | 锚点全符；OB-152 登记；台账立 P103 段 |
| ① 设计 | `deep-reasoner` + `DeepSeek V4 Pro (deepseek)` | 完成 | 方案 A；停点 1 候选与裁定件 |
| ② 实现 | 主控执行（`prfrail-implementer` + `DeepSeek V4.1 Flash (deepseek)` 档位，主控代执） | 完成 | 4 探针文件 + `g1a.js` + `selftest.js` + 准则包 + 台账 |
| ③ 测试 | 主控执行（`prfrail-tester` + `DeepSeek V4.1 Flash (deepseek)` 档位） | 完成 | 正反例与运行期桩捕获全绿 |
| ④ 门禁 | 主控 | 完成 | 三作用域 `TOTAL_FAIL=0`；SELFTEST 820/820 |
| ⑤ 预审 | `deep-reasoner` + `DeepSeek V4 Pro` | 完成 | r1 `PRE-REVIEW: PASS`（4 Low）→ 修 Low1/Low2 → r2 `PASS`（0/0/0） |
| ⑥ 扫描 | `independent-reviewer` + `MAI Code 2 Flash (copilot)` | 完成 | 3/3；r1 `SCAN: FINDINGS`（3 Medium）→ r2 `PASS` → r3 机械收口 `PASS` |
| ⑦ 终审 | `independent-reviewer` + `GPT-6.2 Sol (copilot)`（1 终审 + 3 复审）+ `independent-reviewer` + `Gemini 4 Neon (copilot)`（交叉 1） | 完成 | 4/4 + 1/1；r1–r4 与 Neon 交叉均 `FINDINGS`，全项整改清零 |
| ⑧a 报告 | `prfrail-documenter` + `DeepSeek V4.1 Flash` | 完成 | 本报告对（CN 权威） |
| ⑨ 验证 | 主控 | 完成 | 三作用域 + SELFTEST + 探针测试 + A/B + G8，见 §5 |
| ⑧b / ⑧c / ⑩ | `prfrail-documenter` + `DeepSeek V4.1 Flash` / 主控 | 完成 / 完成 / 已提交已推送 | 主提交 `3be3b75`；CI run `46399673543` 双腿 success（本行回填） |

## 3. 三项交付与结果

### 3.1 OB-150：探针模型来源卫生

- 必填化：两探针 `-Model` 改为显式必填、不设默认值；缺失即 fail-closed，不再静默回退到任何隐含模型。
- 输入校验：`auto`、纯空白、以及含控制字符（`[\x00-\x1F\x7F]`）的取值一律拒绝并给出明确错误，不进入任何分支。
- 单点同源：`--model`（两脚本）与 `COPILOT_MODEL`（AgentProbe deepseek 分支）经同一解析函数产出唯一模型值，不做二次解析、不留第二真相源。
- 环境隔离：任何子进程启动前（含 `--version` / `--help` 这类采样调用）先经 `Invoke-WithoutModelEnv` 移除模型相关环境变量，并以 `[NullString]::Value` 保真「未设置」语义（区别于空串）。
- 守护：T170–T179 共十条新增断言覆盖必填、fail-closed 字面、单点同源、环境隔离与采样路径；T178/T179 在 ⑦ 整改期间内扩夹具，条数不变。

### 3.2 GATES-G1A-COLUMN-COUNT：G1-a 列数判据脚本化

- 依据 §6.3 G1-a 第 2 条实现，与第 1 条**合并为单条记录**输出，第 1 条的 `||` 循环与 PASS detail 字面常量逐字节不变。
- 块基准：优先取分隔行（3 个及以上连字符，允许对齐冒号），否则取块首行。
- 围栏状态机：异标记不闭合；闭合长度须 ≥ 开栏长度；开栏 ≤3 缩进有效；闭合行带文字视为不闭合；反引号信息串禁止内含反引号。
- 作用域：仅判本片变更行（`addedLineNumbers`），历史存量行不在视野；末尾空白段剔除后再计列。
- 语义等价：新判据只走「追加 finding」路径，不改变既有记录的形态与判据本体。

### 3.3 OB-152 登记

- 步骤 0 完成 OB-152 登记，四要素齐备并标注「不得作先例」；试点回退路径继续顺延，本片为第 29 次。
- 首状态与建议立片名见台账 P103 段与 `docs/t027/REMAINING_SLICES.md` 已知缺陷表。

## 4. 审查链

- ⑤ 预审（`deep-reasoner` + `DeepSeek V4 Pro`，1+1）：r1 `PRE-REVIEW: PASS`，附 4 条 Low；修 Low1/Low2 后 r2 `PASS`（0/0/0）。原文归档 `04-reviews/05-pre-review-r1.txt`、`05-pre-review-r2.txt`。
- ⑥ 独立扫描（`independent-reviewer` + `MAI Code 2 Flash (copilot)`，3/3）：r1 `SCAN: FINDINGS`，3 条 Medium（分隔行基准、围栏状态机、argv–env 同源）；整改后 r2 `PASS`（0/0/0）；r3 机械收口 `PASS`。原文归档 `04-reviews/06-scan-r1.txt`、`06-scan-r2.txt`、`06-scan-r3.txt`。
- ⑦ 终审（`independent-reviewer` + `GPT-6.2 Sol (copilot)`，4/4 = 1 终审 + 3 复审）：
  - r1 `FINAL-REVIEW: FINDINGS`：1 High + 5 Medium + 2 Low（环境继承、行号指控、闭栏带文字、T175–T178 变异、NUL、输入清单）。
  - r2 `FINDINGS`：1 High + 6 Medium + 1 Low（NUL、`NullString`、反引号假开栏、T179 变异、env 捕获、输入清单计数）。
  - r3 `FINDINGS`：4 Medium + 1 Low（tilde 信息串、NUL 同进程、父环境断言、版本捕获件、计数）。
  - r4 `FINDINGS`：2 Medium（隔离保真落盘、闭栏 NBSP）。
  - 原文归档 `04-reviews/07-final-r1.txt` … `07-final-r4.txt`。
- ⑦ 交叉（`independent-reviewer` + `Gemini 4 Neon (copilot)`，1/1）：`CROSS-REVIEW: FINDINGS`，2 Medium + 1 Low（T179 逗号陷阱、sepRe 不可证伪、EN 漏译）；整改后随 ⑥ r3 机械收口闭环。原文归档 `04-reviews/07-neon-cross.txt`。
- 终态：⑤ 0/0/0、⑥ 0/0/0，⑦ Sol 链与 Neon 交叉全部整改清零（机械闭环由 ⑥ r3 承担）。
- 批量辅助 GLM（`GLM-5.3-Flash (glm)`，2/2，串行）：原文归档 `04-reviews/batch-1-glm.txt`、`batch-2-glm.txt`。
- 两项指控经核实不成立，如实登记于 §8：`ctx.js parseHunkAdditions` 跳过 `+++` 正文的指控不成立（跳过的是 diff 头，与 g1/g2/g4b 同源行号语义，index 卫生由 G5-f 把关）；BATCH-2「A/B 归一化不等」不成立（复核方正则转义假象，主控确定性自证归一化后相等）。

## 5. 门禁读数

| 项 | 读数 | 命令 / 复算口径 |
|---|---|---|
| SELFTEST | `PASS 820/820`（本片增十条） | `node tools/gates/gate.js --selftest` |
| 三作用域 | tree / index / ci 均 `TOTAL_FAIL=0` | `node tools/gates/gate.js --all --skip-base --scope=tree`（`index`、`ci` 同式三跑） |
| 构建与静态检查 | `go build ./...`、`go vet ./...`、`go test ./...` 全绿 | 仓库根执行三命令 |
| 探针测试 | `Test-AgentProbe` exit 0；`Test-CandidateProbe` `checks=52 failures=0` | 两 Test 脚本直跑（一次环境性 flake 见 §8） |
| 采样隔离证据 | `stub-model-env.txt`、`stub-model-env-version.txt` 均证明未继承 `COPILOT_MODEL` 等三变量 | CandidateProbe 桩捕获件 |
| A/B | 归一化后逐字节相等；唯一差异为 A 运行期 `g1a.js` 等同 HEAD 导致的变更文件计数 15 vs 16 | 证据包 `05-ab/A-run.txt`（旧 `g1a.js` × 当前树）vs `05-ab/B-run.txt`（新 `g1a.js` × 当前树），归一化口径见 `05-ab/ab-compare.txt` |
| 判据语义等价 | 第 1 条（竖线拼接）循环与 PASS detail 与 HEAD 逐字节相同 | `git show HEAD:tools/gates/lib/criteria/g1a.js` 对照工作树 |
| 双语增量对称 | DD 5/3 与 5/3；REM 22/0 与 22/0 | `git diff --cached --numstat` |
| CI 双腿 | `success`；两腿 `SELFTEST: PASS 820/820`、`changed=35`、`TOTAL_FAIL=0` | run `46399673543`（head `3be3b75`）；`gh run view --log` 逐行提取 |
| 证据包 G8 | MANIFEST = 载荷 = SHA256SUMS；十条载荷、四条哈希逐条复算全等 | `SHA256SUMS.txt` 逐条复算 |

## 6. 审查结论原文

- 本片原文全文不重复内嵌，逐字归档于 `04-reviews/` 对应文件名；下栏仅摘录各链路的终结结论行，全文以归档件为准。

```sixstage
## Section A
P103 staged change set reviewed; review originals archived under 04-reviews/; slice boundary unchanged.

## Section B
(no findings remain; every finding of the 5/6/7 chains was remediated and mechanically re-verified)

## Section C
(mechanical close-out: the (6) r3 scan re-verified the last remediation round and returned PASS)

## Section D
Verification: SELFTEST PASS 820/820; tree/index/ci scopes TOTAL_FAIL=0; go build/vet/test green; both Test-*.ps1 green; A/B outputs byte-identical after normalization; bilingual numstat symmetric.

## Section E
Known limitations: fence state-machine edge shapes beyond the fixtures remain the responsibility of 5/6/7; the ci scope covers committed history only; evidence-tree .md files follow the BOM-less P102 convention.
INDEPENDENT SCAN: PASS
```

## 7. 成本与计量

- ① 1 次（`DeepSeek V4 Pro`）；⑤ 2/2（`DeepSeek V4 Pro`）；⑥ 3/3（`MAI Code 2 Flash`）。
- ⑦ `GPT-6.2 Sol (copilot)` 4/4（1 终审 + 3 复审）+ `Gemini 4 Neon (copilot)` 交叉 1/1。
- 批量辅助 GLM 2/2（`GLM-5.3-Flash (glm)`，串行）。
- ⑧a / ⑧b 各 1（`DeepSeek V4.1 Flash`）。
- **R = 0；§5.1 临时件 D = 1；探针 0。**

## 8. 偏离与异常

- ① `Test-CandidateProbe` 的 reparse 断言出现一次环境性 flake，复跑即绿；观察级，不改变结论。
- ② `Test-AgentProbe.ps1` 在 ⑦ 整改期间出现一次编辑器脏缓冲，导致磁盘与内存不一致；主控按磁盘锚点精确修复并回读核验，交付以磁盘为准。
- ③ ⑦ r2 指控的两项经核实不成立（`ctx.js parseHunkAdditions` 跳过 `+++` 正文、BATCH-2「A/B 归一化不等」），见 §4 末条。
- ④ 证据包 `.md` 采用无 BOM 惯例（同 P102 先例，证据树受作用域排除）。
- ⑤ ⑩ 前终验时主控把门禁输出重定向文件误写仓库根（`tmp-check1..7.txt`，应落 `tmp/`），引发 tree/index 瞬红；随即清除并改为系统 TEMP 输出，三作用域复跑全绿。如实登记 **D = 1**（§5.1 临时件纪律，不计 R）。
| DR-20 | `Test-CandidateProbe` reparse 断言（junction 环境性 flake）首跑红一次、立即复跑全绿 | 按 DR 边界①登记（新测试名 ⇒ 单独登记）；不阻断 P103；**观察中**：再现同一断言串即重开 / 升格修复片 |
- 以上五条均为如实登记项，前四条不计入 D（同 P100 口径），第⑤条计 D = 1。

## 9. 明确未执行事项

- 未触 `docs/DELIVERY_DIRECTIVE.md` §2.4 正文、`CONTRACTS`、schema、`internal/**`、`ci.yml`、`workflows`、fixtures、`CopilotCli.ps1`、`appcontainer-b2`、G5-b 闭集与模型白名单。
- 未新增 ADR；未推进其余非终态 OB 的处置；试点第 30 次顺延待下一片步骤 0 登记。
- 主提交 `3be3b75` 已按用户授权提交并推 origin（未做 gitee）；CI run `46399673543` 双腿 success；本回填提交自身 run 仅观察（§11.2）。

## 10. artifacts

```artifacts
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/00-briefing.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/input-list.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/freedom-list.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/01-arch/01-arch-design.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/02-stop1-candidates.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/03-ruling-stop1.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/05-pre-review-r1.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/05-pre-review-r2.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/06-scan-r1.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/06-scan-r2.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/06-scan-r3.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/07-final-r1.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/07-final-r2.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/07-final-r3.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/07-final-r4.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/07-neon-cross.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/batch-1-glm.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/04-reviews/batch-2-glm.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/05-ab/A-run.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/05-ab/B-run.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/05-ab/ab-compare.txt	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/MANIFEST.md	repo
docs/validation/evidence/P103-GATES-AGENTPROBE-HYGIENE/SHA256SUMS.txt	repo
docs/validation/gates-agentprobe-hygiene.md	repo
docs/validation/gates-agentprobe-hygiene_EN.md	repo
tools/agent-probe/Invoke-AgentProbe.ps1	repo
tools/agent-probe/Invoke-CandidateProbe.ps1	repo
tools/agent-probe/Test-AgentProbe.ps1	repo
tools/agent-probe/Test-CandidateProbe.ps1	repo
tools/gates/lib/criteria/g1a.js	repo
tools/gates/selftest.js	repo
```
