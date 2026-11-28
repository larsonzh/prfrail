# P100 `GATES-HYGIENE` ① 架构师方案书（只读产出）

**行号口径声明**：以下行号以本机当前工作区为准；v83 快照号在括注内标注（快照后 §12.4 补登 OB-148 行、台账增 P100 段 ⇒ 下游行号已漂移）。实施时以 grep 实读为准。

---

## A. OB-105 修法方案书

**现状事实**（`tools/gates/gate.js`）：
- `CRITERIA` = 18 键、`RUN_ORDER` = 18 项（:30-77）；`listCriteria()` 打印表头「criteria (id \| label \| **DELIVERY_DIRECTIVE 6.3** label \| status)」+ 18 键 + **手工追加** base 行（`section 6.1`，:220-226）——表头自述已限定其枚举面为 §6.3 判据，base 行与表头自述**自身冲突**。
- `selectCriteria()`（:204-211）只遍历 `CRITERIA` ⇒ `--check=base` 命中空集 ⇒ exit 2 + `unknown criterion id: base` + 枚举表（含 base 行）（:295-297）。
- `runBaseGates()` 仅 `--all && !--skip-base` 调用（:284），产出 4 条 id=`base` 记录。
- USAGE 单行（:76-77），`--help` 输出即 USAGE；`module.exports = { run, main, CRITERIA, RUN_ORDER, listCriteria, runCriteriaConcurrent }`（:345）。
- OB-105 原文（`docs/DELIVERY_DIRECTIVE.md:1224`）：`--list` 列 base 为第 19 个 id，`--check=base` exit 2；「入口自述与入口行为不一致，调用方无法据 `--list` 枚举可单独选取的判据」。状态「观察中」。

**三候选**：

| 候选 | 改动点 | 评估 |
|---|---|---|
| A 摘除 | `listCriteria()` 删手工 base 行（1 行） | 面收窄，`--list`=18 项 6.3 判据，与表头自述一致 |
| B 支持 | `selectCriteria` 特判 `base` 并路由到 `runBaseGates`（或 base 入 `CRITERIA`）；涉及 scope 无关性、4 条记录渲染、缓存路径 | 面扩大；「四件套组合」入「单判据选取」语义，连带缓存/退出码契约扩大解释，入口改动最大 |
| C 仅标注 | base 行尾部加注「仅随 --all 执行」 | 1 行改，但 `--list` 仍枚举不可单独选取项，OB-105 现象本体未消 |

**推荐 A**。理由：① 对齐方向应取**面收窄**——`--list` 表头自述「6.3 label」，base 属 §6.1 四件套组合、非 6.3 单一判据，本就不该列；② base 的入口存在性已由 USAGE（`--all [--skip-base]`）与 §6.3 脚本化状态段（`docs/DELIVERY_DIRECTIVE.md:701`「以及 §6.1 四条基础门禁」）承担，摘除不丢信息；③ 改动仅 1 行、不触 `selectCriteria`/`runBaseGates`/缓存/退出码语义，判据本体零改动天然满足；④ B 引入新选取面，与「M 档入口卫生」定位不符；⑤ C 不满足 P100 目标①「id 集对齐」字面。

**具体改动点**：`gate.js` `listCriteria()` 内删除 `lines.push('  base | …')` 一行（:224）；其余函数不动；导出门面可不动（`listCriteria` 已导出，selftest 直接调用）。

**A/B 判定不变证据方案**（先例口径：P88「同输入 A/B 五对逐字节」、P96「冷热逐字节」、P90「`--skip-base` 只省 base 四条、其余逐字不变」）：
1. 同工作区状态，改前（HEAD v1.84）与改后分别跑：`--all --scope=tree`（含 base 四条）→ stdout **逐字节**；
2. `--all --skip-base --scope=tree`、`--scope=index` → stdout 逐字节（P90 口径）；
3. 对 `RUN_ORDER` 全 18 键各跑 `--check=<ID> --scope=tree` → stdout 逐字节（含 `GATE REPORT` 头、`check=` 字段）；
4. `--check=base` 改前改后均 exit 2、stderr 含 `unknown criterion id: base`；其错误枚举表删去 base 行 = **有意变化面**；
5. `--list` 由 19 行变 18 行（表头不变）= **唯一有意变化面**，明示于报告。
捕获件：A/B 两侧 stdout 落 `tmp/P100-GATES-HYGIENE/ab/`，sha256 比对；耗时不入捕获件（P88 教训）。

**selftest 新断言草案**（组织 = `check(name, ok, detail)`（`selftest.js:236`）；CLI 经 `gateApi()`（:67-68）+ `GATE.main([…])`，T90 已有先例（:5631-5636）；断言起 T166）：
- **T166**：`GATE.listCriteria()` 输出解析出的 id 列集合 == `Object.keys(GATE.CRITERIA)` 集合（18 项）且不含 `base`；表头行不变（「--list 枚举集 = CRITERIA 键集」）；
- **T167**：对 `CRITERIA` 每一键，`GATE.main(['node','gate','--check='+key])` 的 `code !== 2` 且 stdout 含 `check=`（「--list 枚举集 ⊆ --check 可选取集」逐项证明；18 次 main 同步判据下成本可接受）；
- **T168**：`GATE.main(['node','gate','--check=base'])` → `code === 2`、`error` 含 `unknown criterion id: base`、且 error 内枚举表**不含**以 `base ` 起始的行（把「base 不可 --check」钉为契约，即「base 口径固化」）；
- **T169**（可选）：`--check=base` 的 error 枚举表 == `GATE.listCriteria()` 输出（未知 id 列表与 `--list` 同源，防二次漂移）。
预计新增 **3–4 条** ⇒ SELFTEST **806 → 809 或 810**（最终以停点 1 采定为准；P94 先例 757→770）。既有 T1–T165 逐字不动。

**--help / §6.1 表述**：USAGE 与 §6.1 均无「base 可 `--check`」表述 ⇒ **无需同步**。若停点 1 要求在 §6.3 脚本化状态段补「base 仅随 `--all` 执行、不可 `--check` 单独选取」一句 ⇒ 属**准则措辞变更，交停点 1 裁定**（本方案默认不补，由 T168 + OB-105 处置注记固化）。未核：仓库内是否有文档引用「--list 列 19 项」字面（除 OB-105 行外）。

## B. 表格修复方案

**B1. DD :2328（快照号）= 当前 :2329**（CN 与 EN 同位；`grep Measure-Object` 实核）——C.0al 附注行 code span 内 `-Force | Measure-Object` 的 `|` 未转义 ⇒ GFM 渲染 3 格。修法：该处 `|` → `\|`（仅此一处；行内其余 `|` 为表格分隔符）。G1-a 口径不受影响：`g1a.js:26` 判定 = `split('\\|').join('').includes('||')`；修复后该行作为变更行被扫，剔除转义后无相邻 `||` ⇒ 不假红，且单元格数正确（2 格 = 表头 2 格）——与 §6.3 G1-a 第 2 条「统计前先剔除转义」同构。

**B2. DR-9 行**：CN 当前 = :2692（快照号 :2670）；EN 当前 = :2679（快照号 :2657）。表头 5 列 = 编号/载体/症状/证据（两次 run）/处置计划；现行为 3 格（编号 + 载体 + 其余全挤第 3 格）。**逐字拆分清单（切点全部取自原文既有子串，只插 ` | `，不增删内容字）**：

CN：
- 格1：`**DR-9**`
- 格2：`测试：\`internal/console\`（**本片新增**的正向全链腿，非既有缺陷包）`
- 格3：`` `TestAgentRunnerAssemblyFullChain` **首跑红 1 次** `` 起，至 `由 Ubuntu CI 腿首次执行正向全链时暴露。` 止（整句保留，不撕裂）
- 格4：**空**（原行无「两次 run」证据列文字 ⇒ 置空，不新增文字；结构上为 ` | | `）
- 格5：`**处置 = 本片修复**（…fail-closed）。**边界依据 = 准则 §6.4 边界①「新测试名 / 新失败类型 ⇒ 必须单独登记」**；不另立 OB。`
- 机械变换（两处）：切点1 = `非既有缺陷包）` 后插 ` | `；切点2 = `暴露。**处置` → `暴露。 | | **处置`。

EN：
- 格1：`**DR-9**`
- 格2：`test: \`internal/console\` (**added by this slice**, not a pre-existing defect package)`
- 格3：`` `TestAgentRunnerAssemblyFullChain` **first-run red, once** `` 起，至 `the Ubuntu CI leg exposed it on the first execution of the positive full chain.` 止
- 格4：空；格5：`**Disposition = fixed in this slice** …`；`**Boundary basis = directive §6.4 rule ① …**`；`no separate OB is opened.`
- 变换：切点1 同 CN 同位；切点2 = `full chain.**Disposition` → `full chain. | | **Disposition`。

**内容保全核验**：修复行删除全部 `|` 字符后 == 原行删除全部 `|` 字符后（逐字节）⇒ 内容字零增删的机械证明；再加「切点串在原行出现次数 == 1」断言。

**双语镜像与 numstat 对称预期**：CN/EN 同构修复、切点同位；`git diff --numstat` 预期 4 行改动（DD{,_EN} 各 +1/−1、REMAINING_SLICES{,_EN} 各 +1/−1），行数对称，G3(a.1) 六形状中英全等，G1-a/G3/G4 变更行扫描过绿。

## C. G1-a 盲区结论 + 登记位 + 升版判定

**盲区分析**（对照 §6.3 G1-a 原文，`docs/DELIVERY_DIRECTIVE.md:714-715`）：
1. **作用域**：面① 明文限定「本次变更集新增/修改的行」「历史行不追溯」（同 G3/G4 口径）——两处缺陷均为历史行（C.0al 附注与 DR-9 行均非本片变更）⇒ 直接排除；
2. **形态**：面① 只抓剔除转义后的 `||`（空单元格）——:2329 的裸 `|` 两侧是空格（`-Force | Measure-Object`），不构成 `||`；DR-9 行 3 格行内无任何 `||` ⇒ 形态不匹配；
3. **实现缺口**：面②「逐表格块比对列数（剔除转义）」**未脚本化**——`lib/criteria/g1a.js` 全文仅实现面①，全 `tools/gates/` 无列数/表头比对代码（`g8.js` 的 5 格检查属 G8 MANIFEST 域，与 G1-a 无关）⇒ 单元格数 vs 表头列数从未被判定。此为「判据文本第 2 条 vs 实现漂移」的既有观察项。

结论：三因叠加（历史行 × 非 `||` 形态 × 面②未实现）。

**登记位建议**（本片不修判据本体，符合边界）：
- **首选**：OB-105 处置列（§12.4:1224）翻「已处置」时**同格注记**盲区结论与「G1-a 第 2 条未脚本化」观察项；报告 §8 同步。理由：与 OB-105 同域（入口/判据面），闭合顺带登记最省、不占新号。
- **备选**：若停点 1 认为需独立跟踪 ⇒ OB-148 邻位补登 **OB-149**（`G1-a 第 2 条（逐表格块列数比对）未实现`，首状态词 `待议`），范式照 OB-119/OB-128（现象 + 范围 + 处置三列）。
- **未来立片**（仅建议，本片不做）：`GATES-G1A-COLUMN-COUNT`——一句话范围 = 按 §6.3 G1-a 第 2 条把「变更行作用域 + 剔除转义 + 表头列数基准」脚本化并配 T 系列双语夹具。

**升版判定**：建议 **升 v1.85 = MINOR**。理由：① DD 正文实际字节变更（:2329 转义 = 正文格式修复；§12.4 OB-105 处置翻转 + 注记 = 台账）；② 仓库惯例 = 任何 §12.4/正文字节变更配 §0.3 版本行（v1.4 表格拆行、v1.14–1.16 台账补登、v1.73–1.80 工具片均升版）；③ 不触规则语义/判据本体/角色集/流水线结构 ⇒ 非 MAJOR。若停点 1 裁定「格式修复 + 台账注记可不升版」，则维持 v1.84、改动记入 P100 完成记录——**最终由停点 1 裁定**。

**未核项**：`--check=base` 在 stderr 路径的逐字节比对细节（本方案按 T90 先例走 `GATE.main` 返回的 `error` 键）；仓库内除 OB-105 外是否有「--list 19 项」字面依赖。
