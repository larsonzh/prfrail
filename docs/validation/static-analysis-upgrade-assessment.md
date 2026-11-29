# P102 静态分析升级评估（STATIC-ANALYSIS-UPGRADE-ASSESSMENT）

日期：2026-11-29。切片标识：`STATIC-ANALYSIS-UPGRADE-ASSESSMENT`。分级 `[SLICE]`。类型：评估类（三合一）。

## 1. 结论摘要

- OB-61：不实施 AST 升级，维持文本级不变量与语义等价测试（semantic twin）。
- OB-99：接受 ⑧c 记录态收口为长期方案；AST 数据流分析前提不成立。
- OB-100：维持 §5.1 三段处置架；不立 `G9-d`。
- 本片不改任何规则条文与判据实现，只翻三项处置列状态词并加注记。

## 2. OB-61 论证

### 2.1 现状

- T-1（`internal/console/runtime_agent_e2e_test.go:1077`）以文本计数判「裸失败返回恰一次」与「`return fail(` 次数等于常量」。
- T-2（`internal/console/runtime_supervised_test.go:1380`）以 token 子串扫描判「AgentRunner 侧无 supervised 标记」。
- T-2 的注释已自述：这是词法检查，等价改写可以规避，属守卫作用而非不可能性证明。

### 2.2 失效面

- 合法重构会误红：把返回表达式抽成局部变量、别名、或把闭包外提，均改变文本计数而语义不变。
- 注释或字符串字面量可污染计数，使判据漏判。
- 运行期拼接 token 可规避词法扫描。
- T-1 的常量本身是提醒人工注意的守卫，不是证明。

### 2.3 两案

- 方案 A（AST 结构断言）：消灭格式与注释类噪声；但若不做类型解析，别名与间接调用仍可规避；要做对象级判定须引入类型检查，成本与 CI 环境耦合上升。
- 方案 B（不实施）：维持文本级判据，并依靠已存在的语义等价测试 `TestSupervisedPathNeverRoutesThroughAgentRunner` 承担最高价值不变量；该测试断言对象图与持久状态，不读源码。

### 2.4 结论与复活触发

- 结论：方案 B。理由为收益与成本之比不成立，且仓库已如实声明文本判据的边界。
- 复活触发：新增安全或授权类不变量且无语义等价测试；或出现实际未检出事件。

## 3. OB-99 两案对照

### 3.1 方案 A 前提不成立

- 时序违规的来源是运行期临时命令与 `tmp/` 内被忽略的脚本，二者都不进入 CI 输入。
- 静态分析仓库源码在原理上覆盖不到这些来源，属输入缺失而非判据强度不足。
- 跨语言数据流分析还需三套解析器与豁免清单，维护成本高。

### 3.2 方案 B 既有架子

- §5.1 三段处置架：自愈档、非自愈档、累计上界。
- ⑧c 的三项读数：临时目录递归计数、顶层名、未跟踪项清单。
- 报告异常处理章记录临时件计数，另有仓库外同命令建删自愈子款。

### 3.3 未覆盖面与复活触发

- 未覆盖面：临时写入在 ⑧c 前被自删且未申报，等价于信任加人工审查，如实声明。
- 本片不得声称 v1.39 已覆盖时序形态；该限定在处置列中原样保留。
- 复活触发：运行期命令日志可作为 CI 输入并被机械解析。

## 4. OB-100 论证

### 4.1 三候选形态均不成立

- 窄形态只用未跟踪项：覆盖不到 `tmp/` 根，因为该目录被忽略。
- 宽形态枚举被忽略项：白名单必然漂移，且在大仓中耗时。
- 精确形态要求活动切片标识：该信息不在仓内，门禁无法推出。
- 另有两项结构性障碍：判据在版本区间与 CI 作用域不可判；与 §5.1 处置会重复判定。

### 4.2 结论与触发

- 结论：维持 §5.1 三段处置架，不立 `G9-d`。
- 保留既有触发句：⑧c 后未跟踪项再次大于零则再评估，届时优先窄形态。

## 5. 停点 1 与落地

- 用户 2026-11-29 裁定四项全采：a 不实施 AST 升级；b 接受 ⑧c 记录态收口；c 不立 `G9-d`；d 确认 v1.87。
- 落地：§12.4 三项处置列翻「已处置（P102 评估）」并加注记与复活触发；v1.87 日志行改为记载裁定结果。
- 顺延：步骤 0 登记 OB-151（试点继续顺延第 28 次），四要素与不得作先例均已写入。

## 6. 审查链

- ②③：文档型退化，按裁定只做处置列翻转与注记。
- ⑤ 预审：两轮（r1 FINDINGS：2 High + 3 Medium + 3 Low；r2 FINDINGS：pack 元数据缺口 N-1 / N-2）；额度 1+1 用尽，缺口已机械闭合并交 ⑦ 确认。
- ⑥ 跳过：本片不触 `gate.js` 与 `selftest.js` 判据实现，经 ⑦ 确认（P72 先例）。
- ⑦ 独立终审：第 1 轮 PASS WITH FIXES（2 Low，无 Medium+）；⑥ 跳过已确认，N-1 / N-2 已闭合。
- 批量辅助：两批结构审计，摘要见证据包。

## 7. 门禁与验证

- 三作用域：树与索引两处本地实测 `TOTAL_FAIL=0`；CI 作用域读数在推送后的运行中观察并记入回执（§11.2）。
- 自测：`SELFTEST` 810/810 不变。
- 双语：准则对六形状全等；台账对改动行数对称。
- 编码与异常字：变更集内 `.md` 均为 BOM 与 LF；异常字差集为空。

## 8. 边界与未做

- 未改：§2.2、§2.4、§5.2 矩阵、§7.5 数值、§6.3 判据本体、§5.1 正文、G5-b 闭集。
- 未动：`tools/gates/**`、`internal/**`、`ci.yml`、契约、模式、夹具、工作流。
- 未做：不新增 ADR；不做 gitee；探针 0 次。

## 9. 提交与 CI

- 主提交：`cf4cdf4`（信息 `docs: close the P102 static-analysis upgrade assessment (v1.87)`）。
- CI run `46282697567`（head `cf4cdf4`）首跑双腿 success；两腿 `Gates` 实测：`SELFTEST: PASS 810/810`、`GATE REPORT scope=ci changed=18`、`TOTAL_FAIL=0`；包级 `ok` ubuntu 21 / windows 15、`FAIL` 0；dispatch 专用三作业 skipped（常态）。
- 本节由 CI 双绿后的 docs-only 提交补入（§11.2）；该回填提交自身的 run 只作观察记录、不为其新增提交。

```artifacts
docs/validation/static-analysis-upgrade-assessment.md	repo
docs/validation/static-analysis-upgrade-assessment_EN.md	repo
docs/DELIVERY_DIRECTIVE.md	repo
docs/DELIVERY_DIRECTIVE_EN.md	repo
docs/t027/REMAINING_SLICES.md	repo
docs/t027/REMAINING_SLICES_EN.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/00-briefing.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/input-list.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/freedom-list.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/01-arch/01-arch-assessment.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/02-stop1-candidates.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/03-ruling-stop1.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/MANIFEST.md	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/SHA256SUMS.txt	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/04-reviews/05-pre-review-r1.txt	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/04-reviews/05-pre-review-r2.txt	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/04-reviews/batch-1-glm.txt	repo
docs/validation/evidence/P102-STATIC-ANALYSIS-UPGRADE-ASSESSMENT/04-reviews/batch-2-glm.txt	repo
```
